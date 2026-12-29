# 舵 Kaji

[![CI](https://github.com/andretakagi/kaji/actions/workflows/ci.yml/badge.svg)](https://github.com/andretakagi/kaji/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/github/license/andretakagi/kaji)](LICENSE)
[![Release](https://img.shields.io/github/v/release/andretakagi/kaji)](https://github.com/andretakagi/kaji/releases/latest)
[![GHCR](https://img.shields.io/badge/GHCR-ghcr.io%2Fandretakagi%2Fkaji-blue)](https://github.com/andretakagi/kaji/pkgs/container/kaji)

A lightweight web GUI for [Caddy](https://caddyserver.com). Point subdomains at ports. No YAML, no Caddyfile editing, no CLI.

Kaji gives you a clean dashboard for managing Caddy reverse proxy routes, TLS certificates, and logging - without editing config files. Single binary, works on bare metal or Docker.

## Features

- **Domain management** - Create, edit, delete, and enable/disable domains and subdomains with global auto HTTPS and ACME email configuration. Each domain or subdomain has a primary handler plus an optional list of path matchers for finer-grained routing.
- **Multiple handler types** - Reverse proxy (with load balancing and upstream health checks), file server with optional directory browsing, redirects, static responses, and errors with custom error pages.
- **Request routing** - Match paths by HTTP method, keep or strip path prefixes, rewrite paths and query parameters, and limit request body sizes.
- **Per-domain toggles** - Force HTTPS, gzip/zstd compression, security headers, CORS, custom request and response headers, TLS skip verify, basic or forward auth, access logging, and WebSocket passthrough.
- **IP allow/block lists** - Named whitelist and blacklist definitions with composable child lists. Cascade logic rebuilds affected domains when lists change.
- **Backup and restore** - Export your entire Kaji setup (Caddy config, app settings, snapshots) as a ZIP file. Import backups on another instance or restore after a fresh install. The setup wizard can also import a backup during first-run configuration. Version-aware migrations handle config changes between releases.
- **Config snapshots** - Automatic snapshots before config changes with manual snapshot support. Restore any previous state with one click.
- **Logs and metrics** - Filter by level, host, or status code. Paginated history and real-time streaming with configurable log sinks.
- **Prometheus metrics** - Per-host request metrics with toggleable metric endpoints.
- **Loki push** - Forward access logs to a Loki instance with configurable endpoint, labels, flush interval, and tenant ID.
- **Caddyfile import/export** - Import existing Caddyfile configs or export current config as a Caddyfile.
- **Cloudflare DNS** - Built-in `caddy-dns/cloudflare` module for DNS-01 ACME challenges. Supports wildcard certs and domains where HTTP-01 isn't viable.
- **Internal CA** - Choose Caddy's local CA per domain or subdomain for HTTPS on internal services. Download the public root certificate from Settings.
- **Auth and API keys** - Optional password auth with API key support for automation.
- **Single binary, Docker ready** - Go backend with embedded React frontend. Fully offline, no external CDN calls. Multi-arch Docker images for amd64 and arm64.

## Quick Start

### Binary

Download a pre-built binary from the [latest release](https://github.com/andretakagi/kaji/releases/latest), or:

```bash
wget https://github.com/andretakagi/kaji/releases/latest/download/kaji-linux-amd64
chmod +x kaji-linux-amd64
./kaji-linux-amd64
```

Open `http://localhost:8080` and follow the first-run setup.

### Docker

Save this as `docker-compose.yml` and run `docker compose up -d`:

```yaml
services:
  kaji:
    image: ghcr.io/andretakagi/kaji:latest
    restart: unless-stopped
    ports:
      - "80:80"       # Caddy HTTP (your proxied sites)
      - "443:443"     # Caddy HTTPS (your proxied sites)
      - "443:443/udp" # Caddy HTTP/3
      - "8080:8080"   # Kaji dashboard
    volumes:
      - kaji_caddy_data:/data              # TLS certs and Caddy state
      - kaji_caddy_config:/etc/caddy       # Caddy configuration
      - kaji_gui_config:/etc/caddy-gui     # Kaji config and snapshots
      - kaji_caddy_logs:/var/log/caddy     # Access and error logs
    read_only: true
    cap_drop:
      - ALL
    cap_add:
      - NET_BIND_SERVICE
    mem_limit: 512m
    tmpfs:
      - /tmp
    environment:
      - CADDY_GUI_MODE=docker
    healthcheck:
      test: ["CMD", "wget", "-q", "--spider", "http://localhost:8080/api/caddy/status"]
      interval: 30s
      timeout: 5s
      retries: 3
      start_period: 10s

volumes:
  kaji_caddy_data:
  kaji_caddy_config:
  kaji_gui_config:
  kaji_caddy_logs:
```

Open `http://localhost:8080` and follow the first-run setup.

## Configuration

### Upgrading to 1.8.0

Export a full backup before upgrading and back up Caddy's data storage separately.
Replace the binary or update the container image, then restart Kaji with the same
configuration and data storage. Kaji migrates older settings at startup. Keep the
pre-upgrade backup if you need to return to 1.7.0; older versions cannot import a
1.8.0 backup.

Basic authentication settings and proxy request headers are migrated automatically.
Existing domains and subdomains use **Automatic** certificate selection, preserving
Caddy's existing issuer policies. Internal CA is an explicit per-hostname choice.

### Runtime settings

Most settings (auth, Caddy admin URL, log sinks) are configured through the dashboard itself. The setup wizard handles initial configuration on first run.

These environment variables control runtime behavior:

| Variable | Default | Description |
|----------|---------|-------------|
| `CADDY_GUI_MODE` | auto-detect | Set to `docker` to use the built-in process manager instead of systemd. Auto-detected when running in Docker. |
| `KAJI_LISTEN_ADDR` | `:8080` | Address and port for the Kaji dashboard (e.g. `:9090` or `127.0.0.1:8080`). |
| `KAJI_CONFIG_PATH` | `/etc/caddy-gui/config.json` | Path to the Kaji config file. Useful for non-standard installs or development. |
| `CADDY_LOG_DIR` | `/var/log/caddy/` | Directory where Caddy writes log files. The dashboard displays filenames relative to this path and validates that log sinks write within it. |

### HTTPS for internal services

Choose **Internal CA** in a domain or subdomain's Certificate source field. Caddy
issues and renews these certificates locally, without ACME credentials or internet
access. Keep Auto HTTPS enabled in Settings > HTTPS. Force HTTPS controls redirects
separately. Paths use their hostname's certificate.

New subdomains start with their parent's current choice. Existing subdomains keep
their own choice when the parent changes. **Automatic** leaves certificate selection
to Caddy's existing policies, including its defaults for local names. Imported TLS
policies are preserved; an incompatible hostname policy must be changed before
selecting Internal CA.

In **Settings > HTTPS**, click **Download root certificate**, then install that
public root in each client device or browser that should trust the internal sites.
Kaji does not install trust on your behalf. Caddy retains its own trust-install
behavior. Downloading the root can initialize Caddy's default CA if it does not
exist yet. Only the public root is downloaded.

Kaji backups and snapshots preserve certificate settings, but do not contain Caddy's
CA storage. Back up Caddy's data storage separately to preserve the CA identity and
existing client trust. In the Compose example above, this is the `kaji_caddy_data`
volume mounted at `/data`. Restoring only the Kaji backup onto fresh Caddy storage
creates a new CA, whose root must be trusted again. Keep the separate storage backup
private because it contains CA private material.

Custom internal issuer options are preserved in full ZIP backups. If those options
cannot be exported as a Caddyfile, the ZIP includes an explanatory notice instead
of a Caddyfile. Restore the full ZIP to retain the original JSON configuration.

## Development

```bash
# Frontend dev server (terminal 1)
cd frontend && bun install && bun dev

# Go backend (terminal 2)
go run .
```

Frontend runs on `:5173` with API requests proxied to the Go backend on `:8080`.

### Frontend tests

Run `cd frontend && bun run test` with Chrome installed. The Playwright suite starts
its own local Vite server on port 4174 and mocks API responses, so it needs no live
Caddy instance. CI installs Chromium and runs the same suite. Browser automation is
a development dependency and is not included in the shipped application.

Coverage includes request ordering, confirmation failures and retries, import dialog
focus, API key status failures, wizard draft preservation and submitted handler
settings, theme selection, and narrow-screen navigation.

### Internal CA integration test

Set `KAJI_TEST_CADDY` to a local Caddy binary and run
`go test ./internal/caddy -run TestInternalCALive -count=1`. The test starts Caddy
on loopback ports with temporary storage and trust installation disabled. It checks
issuance, root-based TLS verification, policy lifecycle, and Caddyfile adaptation.
Outbound HTTP(S) uses an unreachable proxy during the test. This is not a full
network-isolation test.

### Styling

`frontend/src/styles/tokens.css` defines theme colors and shared spacing, typography,
radii, borders, shadows, motion, and stacking levels. Dark values live in `:root`;
light mode overrides the color roles under `[data-theme="light"]`.

Use semantic `--color-*` tokens and the shared scales in `App.css`. Keep static
styles in CSS classes instead of JSX `style` attributes. Component-specific
dimensions can stay local. Breakpoints remain literal media queries because CSS
custom properties cannot be used in media conditions. Fonts and icons stay bundled.

Keep shared selectors easy to override. Use `:where()` for exclusions and state
conditions that do not need extra specificity, and put state rules after their
base rules. Run `bunx @biomejs/biome check .` from `frontend/` to check the cascade.

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Backend | Go 1.27.5 (stdlib `net/http`) |
| Frontend | React 19.3.1 + TypeScript 7.1.2 (Vite 8.4.6) |
| Build runtime | Bun 1.5.0 in CI and Docker |
| Bundled proxy | Caddy 2.11.9 with Cloudflare DNS 0.2.4 |
| Container runtime | Alpine 3.25.1 |
| Styling | Vanilla CSS |
| Browser tests | Playwright 1.66.1 |
| Linting | Biome 2.6.12 (frontend), gofmt + go vet (backend) |

Docker and release builds pin fixes for Caddy's indirect dependencies:
`x/net` 0.65.0, `x/crypto` 0.62.0, `klauspost/compress` 1.20.2,
and OpenTelemetry SDK, SDK/log, and trace 1.48.0. Keep the `--replace`
arguments in `Dockerfile` and `.github/workflows/release.yml` in sync.

## License

[MIT](LICENSE)
