<p align="center">
  <img src="docs/images/altas-logo.svg" alt="Altas Panel" width="72" height="72" />
</p>

<h1 align="center">Altas Panel</h1>

<p align="center">
  <strong>Lightweight open-source server control &amp; monitoring for Linux</strong>
</p>

<p align="center">
  Self-hosted control plane for small VPS hosts and large dedicated servers.<br />
  True host metrics from <code>/proc</code>. One binary. MIT licensed.
</p>

<p align="center">
  <a href="https://altaspanel.tech/"><strong>Website</strong></a>
  ·
  <a href="https://github.com/junaidrehman04/altas-panel/releases/latest"><strong>Latest Release</strong></a>
  ·
  <a href="https://github.com/junaidrehman04/altas-panel/blob/main/CHANGELOG.md"><strong>Changelog</strong></a>
  ·
  <a href="#installation--deployment"><strong>Install</strong></a>
  ·
  <a href="#contributing"><strong>Contribute</strong></a>
</p>

<p align="center">
  <a href="https://github.com/junaidrehman04/altas-panel/actions/workflows/ci.yml"><img src="https://github.com/junaidrehman04/altas-panel/actions/workflows/ci.yml/badge.svg" alt="CI" /></a>
  <a href="https://github.com/junaidrehman04/altas-panel/releases/latest"><img src="https://img.shields.io/github/v/release/junaidrehman04/altas-panel?style=flat-square&amp;label=release" alt="Latest release" /></a>
  <a href="https://github.com/junaidrehman04/altas-panel/stargazers"><img src="https://img.shields.io/github/stars/junaidrehman04/altas-panel?style=flat-square" alt="Stars" /></a>
  <a href="https://github.com/junaidrehman04/altas-panel/network/members"><img src="https://img.shields.io/github/forks/junaidrehman04/altas-panel?style=flat-square" alt="Forks" /></a>
  <a href="https://github.com/junaidrehman04/altas-panel/issues"><img src="https://img.shields.io/github/issues/junaidrehman04/altas-panel?style=flat-square" alt="Issues" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/junaidrehman04/altas-panel?style=flat-square" alt="MIT License" /></a>
  <a href="go.mod"><img src="https://img.shields.io/github/go-mod/go-version/junaidrehman04/altas-panel?style=flat-square" alt="Go version" /></a>
  <a href="https://altaspanel.tech/"><img src="https://img.shields.io/badge/website-altaspanel.tech-0ea5e9?style=flat-square" alt="Website" /></a>
</p>

---

## Table of contents

- [Project overview](#project-overview)
- [Why Altas Panel?](#why-altas-panel)
- [Screenshots](#screenshots)
- [Features](#features)
- [Architecture](#architecture)
- [Technology stack](#technology-stack)
- [System requirements](#system-requirements)
- [Installation & deployment](#installation--deployment)
- [Configuration](#configuration)
- [First-time setup](#first-time-setup)
- [Monitoring architecture](#monitoring-architecture)
- [Security](#security)
- [Roadmap](#roadmap)
- [Development](#development)
- [Contributing](#contributing)
- [Community & support](#community--support)
- [License & acknowledgements](#license--acknowledgements)

---

## Project overview

| | |
| --- | --- |
| **Repository** | [junaidrehman04/altas-panel](https://github.com/junaidrehman04/altas-panel) |
| **Website** | [altaspanel.tech](https://altaspanel.tech/) |
| **Latest stable release** | [v0.3.0](https://github.com/junaidrehman04/altas-panel/releases/tag/v0.3.0) (published 11 Nov 2026) |
| **License** | [MIT](LICENSE) |
| **Primary language** | Go |
| **Default branch** | `main` |
| **CI** | [GitHub Actions](https://github.com/junaidrehman04/altas-panel/actions/workflows/ci.yml) |

Live counters (stars, forks, issues, release tag) update from GitHub via the badges above.

Altas Panel is a **self-hosted, open-source server control and monitoring panel** for Linux infrastructure. It is built to stay small enough for a constrained VPS while remaining useful on a large dedicated host — same control plane, same binary.

It exists because many panels are heavy, opaque about memory, or tied to a vendor’s cloud. Altas reads **true host state from `/proc`**, keeps the monitoring path lean, and leaves RAM for the workloads you actually run.

**Who it is for**

- Operators running Linux VPS or dedicated servers
- DevOps and SRE engineers who want host truth without a heavy observability stack
- Self-hosters who prefer an independently installable, MIT-licensed panel
- Contributors interested in Go + React infrastructure tooling

---

## Why Altas Panel?

- **Lightweight by design** — Panel API targets roughly 15–40 MB idle; the one-shot monitoring agent targets under 20 MB resident. Host RAM stays available for applications.
- **True Linux metrics** — Reads `/proc` so filesystem cache is not reported as “memory full.”
- **Honest empty states** — Missing sources (GeoIP, IPMI, access logs, etc.) stay empty. The UI does not invent data.
- **One production binary** — Release builds embed the React UI in the Go API. systemd hosts run a single service.
- **Secure defaults for a host panel** — First registered account becomes admin; public registration then closes. Passwords use Argon2id. TOTP is real.
- **Self-hosted** — Install from source, Docker Compose, or the official systemd installer. No dependency on a centralized hosting provider to operate the panel.
- **Open source** — MIT license. Inspect, fork, and extend.

This release monitors the **local host** and can manage domains/DNS with optional live CoreDNS. Multi-server, SSL, mail, and AI Server Doctor remain on the roadmap.

---

## Screenshots

Panel UI from a live host (v0.2.0 shell; monitoring layout unchanged in v0.3.0). Empty panels mean that host has no source for that signal.

### Sign-in & authenticator

| Light | Dark |
| --- | --- |
| ![Sign in, light](docs/images/v020/app-login-light.png) | ![Sign in, dark](docs/images/v020/app-login-dark.png) |
| ![Authenticator, light](docs/images/v020/app-2fa-light.png) | ![Authenticator, dark](docs/images/v020/app-2fa-dark.png) |

### Edge Traffic

| Light | Dark |
| --- | --- |
| ![Edge overview, light](docs/images/v020/app-edge-overview-light.png) | ![Edge overview, dark](docs/images/v020/app-edge-overview-dark.png) |

### Projects & APM

| Light | Dark |
| --- | --- |
| ![Projects overview, light](docs/images/v020/app-apm-overview-light.png) | ![Projects overview, dark](docs/images/v020/app-apm-overview-dark.png) |

### Hardware

| Light | Dark |
| --- | --- |
| ![Hardware overview, light](docs/images/v020/app-hardware-overview-light.png) | ![Hardware overview, dark](docs/images/v020/app-hardware-overview-dark.png) |

### Command palette & notifications

| | |
| --- | --- |
| ![Command palette, dark](docs/images/v020/app-palette-dark.png) | ![Notifications, dark](docs/images/v020/app-notifications-dark.png) |

Product-direction images under `docs/images/` (domains, mail) show future product surfaces. They are **not** screens in the current release.

---

## Features

### Authentication & security

| Capability | Status |
| --- | --- |
| Accounts, sessions, password reset | Shipped |
| First account = admin; public registration then closed | Shipped |
| TOTP enrollment, recovery codes, six-digit challenge, 15-minute lockout | Shipped |
| 14-day “keep me signed in” or 12-hour browser session | Shipped |
| Argon2id password hashing; opaque `HttpOnly` session cookies | Shipped |
| WebAuthn / security-key UI | UI only — does **not** sign anyone in |
| Path jail and command allowlist | Shipped |
| Report-only malware hook (no auto-delete; ClamAV not executed) | Shipped |

### Monitoring & dashboard

| Capability | Status |
| --- | --- |
| Edge Traffic, Projects & APM, Hardware shells | Shipped |
| Light / dark themes, command palette, keyboard shortcuts | Shipped |
| True-state host metrics from `/proc` (CPU, memory composition, disk, network, per-core) | Shipped |
| History windows: 1h, 6h, 24h, 7d, 30d | Shipped |
| Panel request analytics (requests, visitors, bytes, errors, p95, paths) | Shipped |
| Notifications from host thresholds and sign-in events | Shipped |
| GeoLite2 country map/table when `MAXMIND_LICENSE_KEY` is set | Shipped (empty without key/DB) |
| Optional Combined access-log tail (`ALTAS_ACCESS_LOG`) | Shipped, off by default |
| Listening sockets, deleted-open files, mdstat, NVMe sysfs, crontab / mail log when readable | Shipped |
| IPMI, SMART wear, firewall rules, traffic classes, per-IP tables, queues, SQL, object cache | Empty until a real source exists |

### Infrastructure & packaging

| Capability | Status |
| --- | --- |
| Official installer (`scripts/install.sh`) + systemd unit | Shipped |
| Linux **amd64** and **arm64** release binaries + tarballs + `SHA256SUMS` | Shipped |
| Auto-update from GitHub Releases (admin-enabled; SHA256 required) | Shipped |
| Read-only Docker / Compose inventory when probe + socket enabled | Shipped (read-only) |
| Stack registry: Docker Compose, Laravel, Next.js (list only) | Shipped |
| One-shot metrics agent (`apps/api/cmd/agent`) | Shipped |
| Container create / start / stop from templates | Planned |
| File manager | Planned |
| Multi-server host picker | Planned (local host only today) |
| Multi-domain + DNS records + custom nameservers + CoreDNS authoritative DNS | Shipped |
| SSL certificates, mail suite, AI Server Doctor | Planned |

---

## Architecture

Monorepo layout:

| Path | Role |
| --- | --- |
| `apps/api` | Go API, SQLite, metrics, auth, updates, embedded UI for releases |
| `apps/web` | React + TypeScript + Vite + Tailwind UI |
| `scripts/` | Host installer and release build |
| `docs/architecture/` | Design notes for monitoring, analytics, and auto-update |
| `.github/workflows/` | CI and release publishing |

```mermaid
flowchart LR
  Browser["Browser"]
  UI["React UI<br/>apps/web"]
  API["Go API<br/>Chi · apps/api"]
  Auth["Auth<br/>Argon2id · sessions · TOTP"]
  DB[("SQLite<br/>modernc")]
  Proc["Linux /proc · /sys"]
  Workers["Background workers<br/>metrics · GeoIP · updates"]
  Geo["GeoLite2-Country<br/>optional"]
  Docker["Docker socket<br/>optional · read-only"]

  Browser --> UI
  UI -->|"/api"| API
  API --> Auth
  API --> DB
  API --> Proc
  API --> Workers
  Workers --> DB
  Workers --> Geo
  API -.-> Docker
```

**Production release binary:** the web build is embedded via `go:embed` and served by the API process (API + UI in one systemd unit).

**Docker Compose:** separate `api` and `web` (nginx) services; UI on `127.0.0.1:8088`, API on `127.0.0.1:8080`.

Design references:

- [docs/architecture/phase-1-stacks-monitoring.md](docs/architecture/phase-1-stacks-monitoring.md)
- [docs/architecture/analytics-metrics.md](docs/architecture/analytics-metrics.md)
- [docs/architecture/auto-update.md](docs/architecture/auto-update.md)
- [docs/architecture/domains-dns.md](docs/architecture/domains-dns.md)

---

## Technology stack

| Layer | Technology |
| --- | --- |
| Backend | Go 1.22, [Chi](https://github.com/go-chi/chi) v5 |
| Database | SQLite via [`modernc.org/sqlite`](https://pkg.go.dev/modernc.org/sqlite) (pure Go, no CGO) |
| Auth crypto | Argon2id, sessions, TOTP (`golang.org/x/crypto`) |
| GeoIP | MaxMind GeoLite2-Country (optional) |
| Frontend | React 19, TypeScript, Vite 8, Tailwind CSS 4, React Router 7 |
| Packaging | Docker Compose, Linux systemd, embedded web assets in release binaries |
| Architectures | `linux/amd64`, `linux/arm64` |

Language mix in the repository (GitHub Languages API): Go, TypeScript, CSS, Shell, Dockerfile, HTML.

---

## System requirements

Verified from project tooling and release artifacts — not invented hardware minimums:

| Requirement | Detail |
| --- | --- |
| **OS** | Linux (official installer targets systemd) |
| **CPU architecture** | `amd64` or `arm64` (published release assets) |
| **Production install** | Root for installer; runtime user `altas` created by `scripts/install.sh` |
| **From source** | Go **1.22+**, Node.js **22+** |
| **Docker Compose** | Docker Engine + Compose plugin (`docker compose`) |
| **Storage** | SQLite database directory (Compose volume `altas-data`, or `/var/lib/altas` on host install) |
| **Optional** | MaxMind GeoLite2 license key; Docker socket for read-only inventory; Combined access log path |

---

## Installation & deployment

### Latest release downloads

**Current stable:** [v0.3.0](https://github.com/junaidrehman04/altas-panel/releases/tag/v0.3.0)

| Asset | Link |
| --- | --- |
| Linux amd64 binary | [altas-panel-linux-amd64](https://github.com/junaidrehman04/altas-panel/releases/download/v0.3.0/altas-panel-linux-amd64) |
| Linux amd64 tarball | [altas-panel-linux-amd64.tar.gz](https://github.com/junaidrehman04/altas-panel/releases/download/v0.3.0/altas-panel-linux-amd64.tar.gz) |
| Linux arm64 binary | [altas-panel-linux-arm64](https://github.com/junaidrehman04/altas-panel/releases/download/v0.3.0/altas-panel-linux-arm64) |
| Linux arm64 tarball | [altas-panel-linux-arm64.tar.gz](https://github.com/junaidrehman04/altas-panel/releases/download/v0.3.0/altas-panel-linux-arm64.tar.gz) |
| Installer | [install.sh](https://github.com/junaidrehman04/altas-panel/releases/download/v0.3.0/install.sh) |
| Checksums | [SHA256SUMS](https://github.com/junaidrehman04/altas-panel/releases/download/v0.3.0/SHA256SUMS) |

Release notes: [v0.3.0](https://github.com/junaidrehman04/altas-panel/releases/tag/v0.3.0) · Full history: [CHANGELOG.md](CHANGELOG.md)

### Official host installer (recommended on systemd)

```bash
curl -fsSL https://get.altaspanel.tech | sudo bash
```

[`get.altaspanel.tech`](https://get.altaspanel.tech) serves the stable installer. The same script lives in-repo as [`scripts/install.sh`](scripts/install.sh) and is attached to each GitHub Release.

The installer downloads release artifacts from GitHub, verifies `SHA256SUMS`, creates the `altas` system user, data directory `/var/lib/altas`, env file `/etc/altas/altas.env`, and the `altas-panel` systemd unit. Re-running upgrades the binary and keeps the database and env file.

```bash
sudo bash scripts/install.sh --version v0.3.0
sudo bash scripts/install.sh --uninstall
sudo bash scripts/install.sh --uninstall --purge
```

After install, open the printed URL. The first account you register becomes the admin. Auto-update stays **off** until an admin enables it from the command palette.

### Docker Compose

Builds the API and web images and binds them to localhost only:

```bash
docker compose up --build
```

| Service | URL |
| --- | --- |
| Web UI | http://127.0.0.1:8088 |
| API | http://127.0.0.1:8080 |

SQLite lives in the `altas-data` volume. Host `/proc` and `/` are mounted read-only so metrics describe the machine. The Docker socket is **not** mounted by default. Leave auto-update off under Compose; `docker compose restart api` restarts the container image — it does not replace it.

Dev containers (Go + Vite):

```bash
docker compose -f docker-compose.dev.yml up --build
```

Web app: http://127.0.0.1:5173

### From source

```bash
# Terminal 1 — API
cd apps/api
go run ./cmd/server
# → http://127.0.0.1:8080

# Terminal 2 — Web
cd apps/web
npm install
npm run dev
# → http://127.0.0.1:5173  (proxies /api to the Go process)
```

### Releasing (maintainers)

```bash
git tag v0.3.0
git push origin v0.3.0
```

`.github/workflows/release.yml` builds the web UI, embeds it, cross-compiles amd64/arm64 binaries, publishes tarballs, `SHA256SUMS`, and `install.sh`.

---

## Configuration

The API reads process environment variables directly (it does not auto-load `.env`). See [`.env.example`](.env.example).

| Variable | Default | Purpose |
| --- | --- | --- |
| `ALTAS_ADDR` | `:8080` | Listen address |
| `ALTAS_DB` | `data/altas.db` | SQLite path |
| `ALTAS_ENV` | `development` | `production` stops printing password-reset URLs |
| `ALTAS_WEB_ORIGIN` | `http://127.0.0.1:5173` | Origin used in logged reset links |
| `ALTAS_SESSION_TTL` | `168h` | Session lifetime when the client omits `remember` |
| `ALTAS_ORG` | empty | Sidebar label; empty uses the host name |
| `ALTAS_RESET_TTL` | `1h` | Password-reset token lifetime |
| `ALTAS_HOST_PROC` | `/proc` | Proc tree for host metrics |
| `ALTAS_HOST_ROOT` | `/` | Prefix for disk mount points |
| `ALTAS_PROJECTS_ROOT` | `/var/lib/altas/projects` | Future project jail (not written yet) |
| `ALTAS_DOCKER_PROBE` | off | Enable read-only Compose inventory |
| `ALTAS_DOCKER_SOCKET` | empty | Optional Docker socket path |
| `ALTAS_UPDATE_*` | see `.env.example` | GitHub release checks / auto-update |
| `ALTAS_METRICS_INTERVAL` | `15s` | Host history sample interval |
| `MAXMIND_LICENSE_KEY` | empty | GeoLite2 download; leave empty to keep the map empty |
| `ALTAS_GEOIP_DB` | empty / beside DB when key set | Absolute path to Country database |
| `ALTAS_ACCESS_LOG` | empty | Optional Combined access log to tail |

### GeoIP setup

1. Create a free GeoLite2 key at [MaxMind](https://www.maxmind.com/en/geolite2/signup).
2. Set `MAXMIND_LICENSE_KEY` on the server (Compose reads it from the shell or a `.env` next to `docker-compose.yml`).
3. Optionally set `ALTAS_GEOIP_DB` to an absolute path.

On start, a missing database is downloaded, checked against MaxMind’s SHA256 when available, and opened to confirm it is a Country database. Weekly refresh keeps the previous file on failure. Do not commit license keys or `.mmdb` files.

This product includes GeoLite2 data created by MaxMind, available from https://www.maxmind.com.

---

## First-time setup

1. Install via installer, Compose, or source (above).
2. Open the UI URL printed by the installer, or http://127.0.0.1:8088 / http://127.0.0.1:5173.
3. Create the first account — that user becomes **admin**. Public registration then closes (`403` on further register attempts).
4. Optionally enroll TOTP from account security settings.
5. Optionally set `MAXMIND_LICENSE_KEY` for the Edge country map.
6. On systemd installs, enable auto-update from the command palette (**Updates**) only after you understand the [auto-update design](docs/architecture/auto-update.md).

**Password reset (no mail in this release):** with `ALTAS_ENV=development`, a forgot-password request prints a one-time reset URL to API stdout. Use `ALTAS_ENV=production` when you do not want reset URLs in the log.

Keyboard: `G` then `E` / `A` / `H` jumps Edge / APM / Hardware. `Ctrl/Cmd+K` opens the command palette.

---

## Monitoring architecture

- **Source of truth:** Linux `/proc` (and related host paths under `ALTAS_HOST_ROOT`), not a sidecar that guesses application memory.
- **Memory composition:** application RAM is separated from buffer/cache so a warm page cache is not shown as a full box.
- **Sampling:** background worker writes host history to SQLite at `ALTAS_METRICS_INTERVAL` (default 15s; values outside 5s–5m fall back to 15s).
- **Ranges:** UI history for 1h, 6h, 24h, 7d, 30d.
- **Analytics:** request rollups from panel traffic (privacy-conscious truncation; see [analytics-metrics.md](docs/architecture/analytics-metrics.md)).
- **GeoIP worker:** optional download + weekly refresh of GeoLite2-Country.
- **Update worker:** scheduled GitHub release checks only after an admin enables auto-update.
- **Agent:** `apps/api/cmd/agent` emits a one-shot JSON host reading using the same metrics package.

---

## Security

| Control | Behavior |
| --- | --- |
| Registration gate | First user is admin; then public registration closes |
| Passwords | Argon2id (19 MiB, 2 iterations, 1 lane) |
| Sessions | Opaque id in `altas_session` cookie (`HttpOnly`, `SameSite=Lax`, `Secure` on HTTPS); DB stores SHA-256 of the id |
| Logout / reset | Logout revokes the session; successful password reset revokes all sessions for the account |
| TOTP | Real enrollment + challenge; five failures lock sign-in for 15 minutes |
| WebAuthn | Tab is present; **authentication is not implemented** |
| Compose | API drops privileges after preparing the data volume; `no-new-privileges`; Docker socket off by default |
| Updates | SHA256 from `SHA256SUMS` required; optional Ed25519 when `ALTAS_UPDATE_PUBKEY` is set (project key not pinned yet) |
| Jail | Path jail + command allowlist for constrained host operations |
| Malware hook | Report-only; no automatic deletion |

There are no third-party security certifications claimed for this project. Treat it as self-hosted infrastructure software: keep the panel off the public internet when possible, use HTTPS at the reverse proxy, enable TOTP, and review `/etc/altas/altas.env` permissions on host installs.

---

## Roadmap

Status reflects the repository and [CHANGELOG](CHANGELOG.md) as of the latest verified release (**v0.3.0**).

### Shipped

- [x] Local-host monitoring shell (Edge, Projects & APM, Hardware, Domains)
- [x] Accounts, sessions, password reset, TOTP
- [x] `/proc` metrics + SQLite history + panel analytics
- [x] Optional GeoLite2 country map
- [x] Official installer, systemd unit, amd64/arm64 releases, SHA256 verification
- [x] Admin-gated auto-update from GitHub Releases
- [x] Read-only Docker / Compose inventory (opt-in)
- [x] CI (`go test`, web build) and release automation

### In progress / partial

- [ ] WebAuthn / security-key sign-in (UI present, not functional)
- [ ] Ed25519 project signing key pinned in releases (optional pubkey env exists; not project-pinned yet)
- [ ] Deeper hardware signals where host sources exist (empty placeholders remain for IPMI, SMART wear, etc.)

### Planned

- [ ] Multi-server management / host picker
- [x] Domain management, DNS records, custom nameservers, CoreDNS authoritative DNS
- [ ] SSL certificate management
- [ ] Email hosting and mail management (DKIM / SPF / DMARC)
- [ ] AI-powered Server Doctor
- [ ] File manager
- [ ] Docker container lifecycle management (create / start / stop from templates)
- [ ] Full malware scanning beyond the report-only hook
- [ ] Expanded website and application deployment beyond the stack registry list
- [ ] External access-log ingest beyond the optional file tail

Track ideas and bugs in [GitHub Issues](https://github.com/junaidrehman04/altas-panel/issues).

---

## Development

### Prerequisites

- Go 1.22 or newer
- Node.js 22 or newer
- Git

### Setup

```bash
git clone https://github.com/junaidrehman04/altas-panel.git
cd altas-panel
```

Run API and web as in [From source](#from-source).

### Checks

From the repository root:

```bash
go test ./...
cd apps/web && npm ci && npm run build
```

Format Go with `gofmt` before committing. Do not commit SQLite databases (`data/altas.db` is created at runtime).

### Layout (selected)

```text
apps/api/cmd/server          API process
apps/api/cmd/agent           One-shot host metrics reader
apps/api/internal/auth       Passwords, sessions, reset, first-admin gate
apps/api/internal/httpapi    Chi routes
apps/api/internal/db         SQLite schema
apps/api/internal/metrics    /proc summaries and history
apps/api/internal/analytics  Request rollups, optional log tail
apps/api/internal/geoip      GeoLite2 download and refresh
apps/api/internal/update     Release check, checksum, install, rollback
apps/api/internal/webui      Embedded panel UI (release builds)
apps/web                     Vite + React + Tailwind shell
scripts/install.sh           Official host installer
scripts/build-release.sh     Release artifact pipeline
```

The Go module lives at the repository root so `go test ./...` covers the API. `cd apps/api && go run ./cmd/server` still runs the server.

---

## Contributing

Contributions are welcome from developers worldwide.

1. Read [CONTRIBUTING.md](CONTRIBUTING.md).
2. Open an [issue](https://github.com/junaidrehman04/altas-panel/issues) for bugs or proposals when the change is substantial.
3. Fork, branch, and open a [pull request](https://github.com/junaidrehman04/altas-panel/pulls) against `main`.
4. Keep the panel light — do not add a Prometheus stack or other heavy monitoring dependencies; do not store raw client addresses.

Current focus (see CONTRIBUTING): fixes to auth, metrics, analytics rollups, the jail, and Compose files. Do not add container lifecycle UI, a file manager, or a deleting malware scanner unless a release opens that work.

```bash
# Useful links
# Issues:  https://github.com/junaidrehman04/altas-panel/issues
# PRs:     https://github.com/junaidrehman04/altas-panel/pulls
# Releases:https://github.com/junaidrehman04/altas-panel/releases
```

If this project is useful, starring the repository helps others discover it.

---

## Community & support

| Resource | Link |
| --- | --- |
| Website | https://altaspanel.tech/ |
| Repository | https://github.com/junaidrehman04/altas-panel |
| Issues | https://github.com/junaidrehman04/altas-panel/issues |
| Pull requests | https://github.com/junaidrehman04/altas-panel/pulls |
| Releases | https://github.com/junaidrehman04/altas-panel/releases |
| Architecture docs | [docs/architecture/](docs/architecture/) |
| Changelog | [CHANGELOG.md](CHANGELOG.md) |

GitHub Discussions are not enabled on this repository yet.

### Maintainers & contributors

- **Maintainer:** [Muhammad Junaid Rehman Siddiqui](https://github.com/junaidrehman04) ([@junaidrehman04](https://github.com/junaidrehman04))
- **Contributors:** [graphs/contributors](https://github.com/junaidrehman04/altas-panel/graphs/contributors)

<p align="center">
  <a href="https://github.com/junaidrehman04/altas-panel/graphs/contributors">
    <img src="https://contrib.rocks/image?repo=junaidrehman04/altas-panel" alt="Contributors" />
  </a>
</p>

### Support development

GitHub Sponsors and `.github/FUNDING.yml` are **not configured** for this repository at the time of writing. When sponsorship is enabled, links will appear here.

Until then, the most helpful support is starring the repo, filing clear issues, and contributing fixes.

---

## License & acknowledgements

- **License:** [MIT](LICENSE) — Copyright (c) 2026 Muhammad Junaid Rehman Siddiqui
- **GeoLite2:** This product includes GeoLite2 data created by MaxMind, available from https://www.maxmind.com
- **Stack:** Thanks to the maintainers of Go, Chi, modernc SQLite, React, Vite, Tailwind, and MaxMind’s GeoLite2 program

---

<p align="center">
  <sub>
    Altas Panel — a lightweight, independently installable foundation for self-hosted Linux server management.<br />
    Built for operators who want host truth without a heavy control plane.
  </sub>
</p>
