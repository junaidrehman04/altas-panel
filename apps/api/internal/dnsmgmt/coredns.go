package dnsmgmt

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/junaidrehman04/altas/apps/api/internal/security"
)

// Engine writes CoreDNS zone files and reloads the systemd unit.
type Engine struct {
	Root   string
	Unit   string
	Bin    string
	Allow  *security.Allowlist
}

func NewEngine(root, unit, bin string) (*Engine, error) {
	root = strings.TrimSpace(root)
	if root == "" {
		root = "/var/lib/altas/dns"
	}
	if unit == "" {
		unit = "altas-dns"
	}
	allow, err := security.NewAllowlist("systemctl")
	if err != nil {
		return nil, err
	}
	return &Engine{Root: root, Unit: unit, Bin: strings.TrimSpace(bin), Allow: allow}, nil
}

// EnsureRoot creates the DNS jail root and zones directory.
func (e *Engine) EnsureRoot() error {
	if err := os.MkdirAll(filepath.Join(e.Root, "zones"), 0o755); err != nil {
		return fmt.Errorf("create dns root: %w", err)
	}
	return nil
}

func (e *Engine) jail() (*security.Jail, error) {
	if err := e.EnsureRoot(); err != nil {
		return nil, err
	}
	return security.OpenJail(e.Root)
}

// WriteAll regenerates Corefile and all active zone files atomically.
func (e *Engine) WriteAll(domains []Domain, records map[string][]Record, sets map[string]NameserverSet) error {
	jail, err := e.jail()
	if err != nil {
		return err
	}
	serial := time.Now().UTC().Unix()

	// Remove stale zone files then rewrite.
	zonesDir, err := jail.Resolve("zones")
	if err != nil {
		return err
	}
	entries, _ := os.ReadDir(zonesDir)
	for _, ent := range entries {
		if ent.IsDir() || !strings.HasSuffix(ent.Name(), ".zone") {
			continue
		}
		_ = os.Remove(filepath.Join(zonesDir, ent.Name()))
	}

	wanted := map[string]struct{}{}
	for _, d := range domains {
		if d.Status != "active" {
			continue
		}
		ns, ok := sets[d.NameserverSetID]
		if !ok {
			continue
		}
		body := RenderZone(d, records[d.ID], ns, serial)
		name := zoneFileName(d.Name)
		wanted[name] = struct{}{}
		path, err := jail.Resolve(filepath.Join("zones", name))
		if err != nil {
			return err
		}
		if err := atomicWrite(path, []byte(body), 0o644); err != nil {
			return err
		}
	}

	core := RenderCorefile(domains, e.Root)
	corePath, err := jail.Resolve("Corefile")
	if err != nil {
		return err
	}
	if err := atomicWrite(corePath, []byte(core), 0o644); err != nil {
		return err
	}
	_ = wanted
	return nil
}

func atomicWrite(path string, body []byte, mode os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".altas-dns-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()
	if _, err := tmp.Write(body); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}

// Reload asks systemd to reload the DNS unit. Missing unit returns a soft error string.
func (e *Engine) Reload(ctx context.Context) error {
	return e.runSystemctl(ctx, "reload", e.Unit)
}

func (e *Engine) runSystemctl(ctx context.Context, args ...string) error {
	argv := append([]string{"systemctl"}, args...)
	cmd, err := e.Allow.Command(ctx, argv...)
	if err != nil {
		return err
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("systemctl %s: %w (%s)", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return nil
}

// EnableUnit enables and starts the DNS unit.
func (e *Engine) EnableUnit(ctx context.Context) error {
	if err := e.runSystemctl(ctx, "enable", e.Unit); err != nil {
		return err
	}
	return e.runSystemctl(ctx, "start", e.Unit)
}

// DisableUnit stops and disables the DNS unit.
func (e *Engine) DisableUnit(ctx context.Context) error {
	_ = e.runSystemctl(ctx, "stop", e.Unit)
	return e.runSystemctl(ctx, "disable", e.Unit)
}

// UnitActive reports whether systemd considers the unit active.
func (e *Engine) UnitActive(ctx context.Context) bool {
	cmd, err := e.Allow.Command(ctx, "systemctl", "is-active", e.Unit)
	if err != nil {
		return false
	}
	out, runErr := cmd.CombinedOutput()
	return runErr == nil && strings.TrimSpace(string(out)) == "active"
}

// BinaryPath returns the configured or default CoreDNS binary path.
func (e *Engine) BinaryPath() string {
	if e.Bin != "" {
		return e.Bin
	}
	return "/usr/local/lib/altas/coredns"
}

// BinaryFound reports whether the CoreDNS binary exists.
func (e *Engine) BinaryFound() bool {
	info, err := os.Stat(e.BinaryPath())
	return err == nil && !info.IsDir()
}
