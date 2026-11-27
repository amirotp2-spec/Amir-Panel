# Amir Panel

**A production-grade, self-hosted management panel for Xray-core** — VLESS / VMess / Trojan inbounds, clients, subscriptions, QR codes, live traffic statistics, multi-node support, routing, backups and audit logging.

Dark premium UI · Persian (RTL, default) + English (LTR) · Go + React + SQLite/PostgreSQL · Docker-ready

> **سازنده: Amir** — the footer of every page carries this signature.

---

## Overview

Amir Panel is a full management layer over one or more **Xray-core** servers. Every value you see in the UI comes from the panel's relational database or from the real Xray instance — there are no simulated statistics, no placeholder buttons and no fake connection states. When Xray is unreachable, the panel says so instead of pretending.

Key facts:

| | |
|---|---|
| Backend | Go 1.26+, stdlib `net/http` (Go 1.22+ routing), zero CGO |
| Database | SQLite (default, embedded) or PostgreSQL (optional) |
| Migrations | Versioned, applied automatically at start-up |
| Frontend | React 18 + TypeScript + Vite + Tailwind CSS, RTL/LTR aware |
| Xray | Managed via rendered `config.json` + binary validation + restart, stats over gRPC |
| Auth | Argon2id password hashing, server-side sessions, CSRF, rate limiting, audit log |
| License | MIT |

## Features

- **Dashboard** — total/online/offline nodes, total/active/expired/disabled/quota clients, total/today up+down traffic, active connections (real socket count of the local Xray process), CPU/RAM of the local host, 14-day traffic chart, node health list, expiration overview, recent activity — all from the database and live Xray data.
- **Nodes** — register local or remote Xray hosts; per-node status, latency, Xray version, OS/arch, CPU/RAM, uptime, connection test, config apply and `config.json` download for remote nodes.
- **Inbounds** — VLESS / VMess / Trojan with TCP, WebSocket, gRPC, HTTP/2, mKCP and HTTPUpgrade transports; none / TLS / Reality security (incl. one-click X25519 keypair generation); sniffing; per-inbound enable/disable, duplicate, structural + binary validation, apply.
- **Clients** — UUID (auto-generated), traffic quota, expiration, enable/disable, reset traffic, extend expiry, per-client status badges: *Active / Expiring Soon / Expired / Disabled / Limit Reached*.
- **Configuration generator** — real share links built from the actual node/inbound/client rows: `vless://`, base64 `vmess://`, `trojan://` with Reality parameters (public key derived from the stored private key); copy, download, QR.
- **Subscriptions** — secret tokens per client, live-generated base64 subscription responses with standard `Subscription-Userinfo` / `Profile-Update-Interval` headers, token rotation and revocation.
- **QR generator** — configuration QR and subscription QR, preview + PNG download.
- **Traffic** — integrates the Xray stats API (`QueryStats` with reset); per-client daily/weekly/monthly aggregation, top clients, per-inbound totals, node totals. **Quota and expiration policies are enforced**: when a client reaches its limit or expires, the backend disables it and reloads the running configuration.
- **Multi-node** — every inbound/client/rule belongs to a node; a global node filter applies across the UI and the dashboard aggregates across nodes.
- **Routing & Outbounds** — full rule builder (domain/IP/protocol/inbound/port/network matchers with priorities) and custom outbound definitions; rules referencing unknown outbounds are rejected; built-in `direct`/`blocked`/`api` outbounds always exist.
- **Backups** — one-click `.tar.gz` (SQL dump + Xray config + manifest), download, restore **with automatic pre-restore safety backup**, retention policy.
- **Logs** — structured audit log of every security- or data-relevant action plus the live Xray process log.
- **Settings** — language, session TTL, subscription base URL, traffic interval, quota/expiration policies, Xray log level, backup retention, system information (versions, OS, arch, DB type, Xray status).
- **Security** — Argon2id, HttpOnly `SameSite=Strict` session cookies, per-request CSRF tokens, login rate limiting, security headers + CSP, parameterized SQL everywhere, no secrets in code.

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                      Browser (SPA)                          │
│   React 18 + TS + Tailwind — dark UI, fa (RTL) / en (LTR)   │
└────────────▲────────────────────────────────────────────────┘
             │ REST + JSON (session cookie + CSRF header)
┌────────────┴────────────────────────────────────────────────┐
│                  amir-panel (Go binary)                     │
│  ┌─────────┐ ┌──────────┐ ┌──────────┐ ┌─────────────────┐  │
│  │ API     │ │ Auth     │ │ Traffic  │ │ Xray manager    │  │
│  │ router  │ │ sessions │ │ collector│ │ render/validate │  │
│  │ CRUD    │ │ CSRF     │ │ quota &  │ │ apply/restart   │  │
│  └────▲────┘ └────▲─────┘ │ expiry   │ │ gRPC stats API  │  │
│       │           │       └────▲─────┘ └───────┬─────────┘  │
│  ┌────┴───────────┴────────────┴───────────────┴─────────┐  │
│  │        SQLite (default) or PostgreSQL                  │  │
│  │  admins sessions nodes inbounds clients subscriptions  │  │
│  │  traffic_daily outbounds routing_rules backups audit…  │  │
│  └────────────────────────────────────────────────────────┘  │
└──────────────────────────┬──────────────────────────────────┘
                           │ config.json + restart / gRPC (127.0.0.1)
                  ┌────────▼────────┐
                  │   Xray-core     │
                  └─────────────────┘
```

Three Xray management modes (`AP_XRAY_MANAGE`):

| mode | behaviour |
|---|---|
| `child` (default) | The panel starts, supervises and restarts the Xray process itself. Best for Docker and simple servers. |
| `external` | You run Xray (systemd, Docker…). The panel writes the validated config and executes your `AP_XRAY_RESTART_CMD` to reload. |
| `none` | The panel only renders and validates configurations; you install them yourself. |

For **remote nodes** the panel renders and validates the node's `config.json` (downloadable from the UI); you copy it to the server — the panel never scans or pushes to unregistered hosts.

## Requirements

- Docker + Docker Compose **or**
- Go ≥ 1.24 and Node.js ≥ 18 for a native build
- Xray-core binary (any recent release; `AP_XRAY_MANAGE=child|external` needs it, `none` does not)
- Linux x86_64 is the tested platform; the code is pure Go and should build anywhere Go runs (see *Supported platforms*)

## Installation (Docker — recommended)

```bash
git clone <this-repo> amir-panel && cd amir-panel
cp .env.example .env          # optional, defaults work out of the box
docker compose up -d --build
```

Open **http://localhost:8080** — the first visit is the initial-setup screen where you create the administrator account (no default password exists).

What the image does:

1. builds the frontend and backend in multi-stage builds,
2. on first start downloads the official Xray-core binary into the persisted `/data` volume (`AP_DOWNLOAD_XRAY=1`),
3. starts the panel with `AP_XRAY_MANAGE=child`, so it supervises Xray itself.

Publish inbound ports as you configure them in the UI, e.g. add `- "443:443"` to `docker-compose.yml`.

## Installation (native)

```bash
./install.sh                    # detect, build, install to /usr/local/bin/amir-panel
./install.sh --with-service     # additionally offer a systemd unit (asks first)
```

The installer detects OS, architecture, package manager and service manager. It is **non-destructive**: nothing is removed, and every install action is confirmed. Manual equivalent:

```bash
cd frontend && npm install && npm run build          # web/ dist
cd ../backend && CGO_ENABLED=0 go build -o amir-panel ./cmd/amir-panel
AP_DATA_DIR=/var/lib/amir-panel AP_WEB_DIR=../frontend/dist ./amir-panel
```

## First steps

1. **Initial setup** — open the panel; create the first admin (username 3–64 chars, password ≥ 8 chars; hashed with Argon2id).
2. **Create a node** — *Nodes → Add Node*. A local node ("Local server") already exists when the panel manages local Xray. Set the **public address** used in share links (domain or IP).
3. **Create an inbound** — *Inbounds → Add Inbound*: protocol, port, transport, security. For Reality, click *Generate Keypair*.
4. **Apply the configuration** — *Nodes → Apply Config* (or the ⚡ button on an inbound). The panel renders the full config, validates it (structural + `xray run -test` when the binary is present), backs up the previous file, writes it atomically and restarts Xray.
5. **Create a client** — *Clients → Add Client*; UUID is generated automatically; optionally set a traffic quota and expiry.
6. **Generate a configuration** — *Configurations* or the ⧉ button on a client: the real share link, VMess JSON, QR, copy and download.
7. **Share a subscription** — the client's subscription URL (`…/sub/<token>`) is live: it always reflects the current configuration, quota and expiry state.

## Updating

1. Create a backup in the UI (*Backups → Create Backup*) and download it.
2. Replace the application (new image / new binary). On start-up migrations run automatically; they are forward-only.
3. Restore an older backup only with a panel of the **same schema version** (shown in *Backups*); restore always creates a safety backup first.

Rollback: stop the panel, restore the downloaded backup's database dump into a fresh instance (or use the built-in restore on a matching version), restart.

## Backup & restore

*Backups* creates a `.tar.gz` containing `manifest.json` (app + schema version), `database.dump` (all tables, type-safe) and the current managed `xray/config.json`. Restore validates the manifest, refuses schema-version mismatches, and **always writes an automatic safety backup of the current state before replacing anything**.

## Security recommendations

- Serve the panel behind an HTTPS reverse proxy and set `AP_COOKIE_SECURE=true`.
- The panel must not be exposed publicly without auth — everything except `/healthz`, `/api/setup`, `/api/login`, `/api/me` and `/sub/<token>` requires a session + CSRF token.
- The Xray stats API inbound is rendered on `127.0.0.1` only and is never published by the panel.
- Rotate subscription tokens after sharing (Subscriptions → Rotate); revoked tokens return `404` immediately.
- Login is rate limited (burst 5, refill 1/min per IP); audit every sensitive action is written to *Logs*.
- Back up regularly; keep `data/` private (it contains the database).

## Supported platforms

- **Tested**: Linux x86_64 (Debian 13), Docker image based on Alpine 3.20, Xray-core v26.11.9.
- **Should work but not verified here**: Linux arm64 (pure-Go build; Xray arm64 asset provided in the Docker entrypoint), macOS (native Go/Node build).
- **Not supported**: Windows as a server platform is untested (no process-management code path was verified there).
- PostgreSQL mode compiles and its SQL is dialect-aware, but it was **not exercised against a live PostgreSQL server** in this environment — see *Limitations*.

## Limitations (documented honestly)

- One client = one identity (global unique `email`) = one subscription link. A user needing VLESS+VMess+Trojan simultaneously gets three client entries.
- Remote nodes are managed by generated-config download, not by an on-node agent; their health check requires the node's API port to be reachable (admin-configured).
- `active connections` and CPU/RAM are real only for the local node (`/proc` based); remote nodes show "—" unless metrics come from a future agent.
- `notify_only` quota/expiration policies only flag clients in the UI; the enforced default is `disable_client`.
- The Xray process log viewer is available in `child` mode only.

## Development

```bash
make backend      # go build ./cmd/amir-panel
make frontend     # npm install + vite build
make test         # go test ./... + vitest
make vet          # go vet
make run          # local dev run on :8080 (child-managed xray if present)
```

Backend tests cover authentication (Argon2id, sessions, rate limiting), migrations and constraints, config rendering/validation, share-link generation, the gRPC stats codec, and a full API integration suite (auth, CRUD, subscriptions, enforcement, backups, restore). Frontend tests cover i18n defaults/RTL, byte formatting, and client-status rules. Set `XRAY_TEST_BINARY=/path/to/xray` to additionally run the live gRPC stats test against a real Xray.

Project layout:

```
amir-panel/
├── backend/            # Go module
│   ├── cmd/amir-panel/ # entrypoint
│   └── internal/       # config, database, models, auth, audit, store,
│                       # xray (render/share/gRPC/process), traffic, api, app
├── frontend/           # Vite + React + TS + Tailwind
│   └── src/            # api/, i18n/, ui/, pages/, __tests__/
├── docker/entrypoint.sh
├── Dockerfile, docker-compose.yml, .env.example
├── install.sh, Makefile
└── README.md, API.md
```

## Troubleshooting

| symptom | cause / fix |
|---|---|
| "Xray binary not found" | set `AP_XRAY_BINARY` or install xray into `PATH`; in `none` mode features are disabled by design |
| Apply fails with a validation message | fix the reported problem (port conflicts, missing TLS certs, Reality fields); nothing was written — the old config is untouched |
| "stats API is not reachable yet" | the panel restarted Xray but could not query the API; check `AP_XRAY_API_PORT` conflicts and the Xray log (*Logs → Xray process log*) |
| Subscription returns 403 | client disabled, expired or over quota (the message says which); 404 = revoked/unknown token |
| Node shows offline | TCP test the API port; for remote nodes the API inbound must be explicitly exposed by you |
| Traffic not counted | the collector needs the stats API reachable; verify with *Nodes → Refresh info* |

—
**سازنده: Amir**
