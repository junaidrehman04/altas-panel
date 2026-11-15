package dnsmgmt

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"time"
)

const (
	settingDNSEnabled    = "dns.service_enabled"
	settingDNSApplyError = "dns.apply_error"
)

// Service orchestrates DNS CRUD and CoreDNS apply.
type Service struct {
	store  *Store
	engine *Engine
	db     *sql.DB
	mu     sync.Mutex
	last   string
}

func NewService(db *sql.DB, engine *Engine) *Service {
	return &Service{store: NewStore(db), engine: engine, db: db}
}

func (s *Service) Store() *Store { return s.store }

func (s *Service) Status(ctx context.Context) (ServiceStatus, error) {
	domains, records, err := s.store.Counts(ctx)
	if err != nil {
		return ServiceStatus{}, err
	}
	enabled, _ := s.getSetting(ctx, settingDNSEnabled)
	applyErr, _ := s.getSetting(ctx, settingDNSApplyError)
	st := ServiceStatus{
		Enabled:       enabled == "1",
		Unit:          s.engine.Unit,
		Root:          s.engine.Root,
		Binary:        s.engine.BinaryPath(),
		BinaryFound:   s.engine.BinaryFound(),
		UnitActive:    s.engine.UnitActive(ctx),
		ListeningHint: "UDP/TCP 53 (host install)",
		ApplyError:    applyErr,
		DomainCount:   domains,
		RecordCount:   records,
	}
	if !st.BinaryFound {
		st.Note = "CoreDNS binary not found. Install it under the configured path on a systemd host, then enable DNS."
	} else if !st.Enabled {
		st.Note = "Authoritative DNS is off. Enable it after configuring nameservers."
	} else if !st.UnitActive {
		st.Note = "DNS is enabled in the panel but the altas-dns unit is not active."
	}
	return st, nil
}

func (s *Service) Apply(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	domains, recs, sets, err := s.store.ExportSnapshot(ctx)
	if err != nil {
		return err
	}
	if err := s.engine.WriteAll(domains, recs, sets); err != nil {
		_ = s.setSetting(ctx, settingDNSApplyError, err.Error())
		return err
	}
	enabled, _ := s.getSetting(ctx, settingDNSEnabled)
	if enabled == "1" {
		if err := s.engine.Reload(ctx); err != nil {
			// Fall back to start if reload fails (unit may be inactive).
			if startErr := s.engine.EnableUnit(ctx); startErr != nil {
				msg := err.Error() + "; " + startErr.Error()
				_ = s.setSetting(ctx, settingDNSApplyError, msg)
				s.last = msg
				return fmt.Errorf("%w", err)
			}
		}
	}
	_ = s.setSetting(ctx, settingDNSApplyError, "")
	s.last = ""
	return nil
}

func (s *Service) Enable(ctx context.Context) (ServiceStatus, error) {
	if err := s.engine.EnsureRoot(); err != nil {
		return ServiceStatus{}, err
	}
	if !s.engine.BinaryFound() {
		return ServiceStatus{}, fmt.Errorf("%w: CoreDNS binary not found at %s", ErrValidation, s.engine.BinaryPath())
	}
	if err := s.Apply(ctx); err != nil {
		// still mark intent? No — only enable after a successful write.
		return ServiceStatus{}, err
	}
	if err := s.engine.EnableUnit(ctx); err != nil {
		_ = s.setSetting(ctx, settingDNSApplyError, err.Error())
		return ServiceStatus{}, err
	}
	_ = s.setSetting(ctx, settingDNSEnabled, "1")
	_ = s.setSetting(ctx, settingDNSApplyError, "")
	return s.Status(ctx)
}

func (s *Service) Disable(ctx context.Context) (ServiceStatus, error) {
	_ = s.setSetting(ctx, settingDNSEnabled, "0")
	if err := s.engine.DisableUnit(ctx); err != nil {
		_ = s.setSetting(ctx, settingDNSApplyError, err.Error())
		// Still return status; unit may be absent in Compose.
	} else {
		_ = s.setSetting(ctx, settingDNSApplyError, "")
	}
	return s.Status(ctx)
}

func (s *Service) Reload(ctx context.Context) (ServiceStatus, error) {
	if err := s.Apply(ctx); err != nil {
		return ServiceStatus{}, err
	}
	return s.Status(ctx)
}

func (s *Service) AfterMutate(ctx context.Context) {
	_ = s.Apply(ctx)
}

func (s *Service) getSetting(ctx context.Context, key string) (string, error) {
	var value string
	err := s.db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, key).Scan(&value)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return value, err
}

func (s *Service) setSetting(ctx context.Context, key, value string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		key, value, now)
	return err
}
