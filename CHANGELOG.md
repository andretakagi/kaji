# Changelog

All notable changes to Kaji are documented in this file.

## [1.8.0] - 2026-12-28

### Changed
- Bundled Caddy updated to 2.11.9.
- Reverse proxy upstream configuration now starts with a mode selector: Single Upstream or Load Balancer. Single mode shows one upstream field. Load Balancer mode shows a strategy dropdown and a unified upstream list instead of a separate primary upstream with additional upstreams buried under a toggle.

### Added
- Internal CA certificate selection per domain and subdomain, with a public root certificate download in Settings > HTTPS for trusting internal services.
- Path editors offer Keep prefix and Strip prefix controls for sending requests to services hosted under a subpath.
- Six more load balancing policies: Weighted Round Robin (set a per-upstream weight), Client IP Hash, URI Hash, Query Parameter, Header Field, and Cookie (sticky sessions with an optional signing secret). Query, Header, and Cookie policies take a key naming the parameter, header, or cookie to route on.
- HTTP method matching on paths. Select which methods (GET, POST, PUT, etc.) a path should match using toggle chips in the path editor. Defaults to all methods when none are selected.
- Max request body size setting. Configurable per domain, subdomain, or path through the toggles panel. Accepts human-readable sizes like 10MB or 500KB. Prevents oversized uploads from exhausting server resources.
- Error handler type for domain routes, returning a configurable status code that triggers handle_errors processing.
- Custom error pages per domain and subdomain. Map status codes (individual, ranges like 4xx/5xx, or comma-separated) to custom response bodies with configurable content types.
- Domain-level request headers. New toggle group alongside response headers with presets for X-Forwarded-For, X-Real-IP, X-Forwarded-Proto, X-Forwarded-Host, and X-Request-ID. Supports basic mode with presets and advanced mode with per-header set/add/delete/replace operations.
- Header Up and Header Down sections in reverse proxy configuration. Header Up controls headers sent to the upstream (Host Override, Authorization). Header Down controls headers returned from the upstream (Strip Server, Strip X-Powered-By). Both support basic and advanced modes.
- Per-header operation selector in advanced header mode. Each row can be set, add, delete, or replace (where applicable). Delete hides the value field, replace shows inline search and replacement fields.
- Deferred header application toggle in advanced mode for response headers and header down contexts.
- URI rewriting per domain, subdomain, or path rule. Change the request path before the handler runs by stripping and prepending a prefix, applying regex replacements, or replacing the whole path, and set, add, rename, or delete query parameters. Available for reverse proxy, file server, and redirect rules.
- Trusted proxies setting. Declare IP ranges trusted to set client identity headers (X-Forwarded-For, X-Forwarded-Proto). Required when behind Cloudflare, a load balancer, or another reverse proxy. Includes presets for Cloudflare and private networks.
- Client IP matcher for IP filtering. When behind a reverse proxy with trusted proxies configured, IP filtering can match against the real client IP instead of the proxy's IP.
- Forward auth support. Delegate authentication to an external service (Authelia, Authentik, or custom) before proxying requests. Configure the provider and URL globally in Settings, then enable per domain, subdomain, or path with a three-way auth selector (Off / Basic Auth / Forward Auth). Identity headers from the auth service are forwarded to upstreams automatically based on the selected provider preset.
- Custom HTTP and HTTPS ports. Change Caddy's listening ports from the Advanced section in Settings.
- Health checks for reverse proxy upstreams. Configure active checks (URI, interval, timeout, expected status and body) and passive checks (fail duration, max fails, unhealthy status and latency) per reverse proxy.
- Upstream health indicators. Domain cards show a live status dot for each reverse proxy upstream.
- Log skip rules. Exclude requests from a sink's access log by path, path regex, header, remote IP, or client IP, with a basic condition builder and an advanced raw matcher mode.
- Log category toggles on the Default Log card (previously "Caddy System Log"), controlling which Caddy log categories are written.

### Fixed
- Restarting immediately after a configuration change preserves the latest routing settings.
- Full backups preserve custom internal issuer settings even when Caddyfile export cannot represent them.
- Internal CA policies preserve imported exact-host settings when adding wildcard hosts and avoid duplicate policies for shared hostnames.
- HTTPS settings show load errors and offer retry while keeping the root certificate download available.
- Domain creation locks navigation and review edits while the request is pending.
- Changing ACME email or DNS challenge settings preserves other issuer settings and internal CA policies.
- Wizard review labels and badges wrap on narrow phone screens.
- Caddyfile export writes one site block per domain or subdomain. Path rules export as matched `handle` blocks in the order Caddy applies them, instead of separate site blocks that lost their paths and that Caddy rejects as duplicates. Log skip rules no longer export as empty reverse proxies.
- Caddyfile export quotes static response bodies that contain quotes or backslashes.
- Turning off the access log for a path stops logging its requests. Previously the path was still logged under its domain's log.
- Caddyfile export redirects to HTTPS only the rules that have Force HTTPS on, instead of the whole domain when any one rule had it.
- Backup import review lists each domain, subdomain, and path once, with paths labeled, and shows the backup's domain and path counts instead of an empty disabled-domains count.
- Advanced header rows give the header value its own full-width line on phones instead of squeezing it to a few characters.
- Handler and method selectors wrap to fit narrow screens instead of widening the page.
- Older background requests no longer replace newer edits or results from a different log filter.
- Confirmation buttons prevent duplicate actions, respect disabled controls, and stay open after a failed action so it can be retried.
- Import confirmation keeps keyboard focus inside the dialog, supports Escape, and returns focus when dismissed.
- API key settings show loading and retry states instead of treating a failed status request as an absent key.
- Domain creation review cards display their intended backgrounds and borders in both themes.
- Dropdown controls show their arrows with enough space for the selected value.
- Compact form inputs use the same spacing and text size as their neighboring controls.
- Failed domain creation keeps the draft open so it can be corrected or retried.
- Keyboard navigation skips controls inside collapsed cards.
- Bottom navigation fits narrow phone screens without clipping Settings.
- Temporary loading errors clear automatically when polling succeeds again.
- Theme selectors match the displayed theme. New browsers consistently start in dark mode.
- Disabling a domain, subdomain, rule, or path now removes its live route from Caddy.
- Path routes take precedence over their domain's default handler, including after edits. More specific prefixes take precedence over broader prefixes.
- Clearing an IP whitelist that protects an enabled route is rejected instead of opening the service to everyone.
- Failed route edits restore the previous app and Caddy configuration instead of leaving partially applied changes.
- Invalid or unreadable app configuration stops startup instead of silently disabling authentication. Config saves replace the file atomically.
- Imports that change Caddy's admin settings are rejected before loading, preventing loss of management access.
- Docker health checks work when password authentication is enabled.
- Live log streams stay connected beyond the server's normal response timeout.
- Log viewer connection indicator stayed stuck on "Reconnecting..." after a transient disconnect on an idle proxy. The stream was actually reconnecting, but the status only cleared when a new log line arrived.
- Handler picker in the rule editor showed a plain dropdown instead of the pill toggle used everywhere else.

## [1.7.0] - 2026-04-27

### Added
- New handler types alongside reverse proxy:
  - File server for serving static directories, with optional directory browsing.
  - Redirect with configurable status code, target URL, and preserve-path option.
  - Static response for returning fixed responses with custom status, headers, and body.
- Subdomains as first-class entities. Each subdomain has its own primary handler, paths, toggles, and enable state, and can be configured independently from its parent domain.
- Custom request and response headers per route, in basic and advanced modes with per-header overrides.
- Multi-step domain creation wizard with toggles, root rule, optional subdomains, per-target paths, and a review step before applying.
- Domain rule toggle. The Domain card now has its own enable switch alongside the domain wrapper toggle, so the root rule can be turned off without affecting subdomains or paths.
- Parent-lock cascade. When a domain is disabled, its subdomain and path toggles lock so they can't be flipped while the parent is off, making the on/off state of every route obvious at a glance.

### Changed
- "Routes" renamed to "Domains" throughout the UI, terminology, and config schema.
- Domain routing now follows a clearer model. Each domain and subdomain has a single primary handler, and additional path matchers live alongside it as their own list. Existing configs migrate automatically on upgrade.
- Failed Caddy mutations now roll back the in-memory app config instead of leaving it out of sync with Caddy.

### Fixed
- Path form override toggles did not refresh when the target domain changed.
- Subdomain sync emitted duplicate path groups in the domain card view.
- Domain creation could fail with a duplicate root rule in some cases.

## [1.6.0] - 2026-04-15

### Added
- Full backup and restore - export entire system state as a ZIP and import on another instance, with version-aware migration and automatic rollback on failure
- Snapshots now capture full system state (Caddy config, app settings, Kaji version) instead of just Caddy JSON. Legacy snapshots are detected and still work.
- Import review step in setup wizard showing routes and settings before applying
- Caddyfile import during setup pre-fills ACME email and global toggles from the backup

### Changed
- Certificate status simplified to three tiers: expired, expiring, valid

### Fixed
- Settings page could enter an infinite render loop
- Global body size limit blocked backup imports over 1MB
- Caddyfile import could leave the admin URL out of sync

## [1.5.0] - 2026-04-14

### Added
- Loki log push - forward access logs to a Loki instance with configurable endpoint, labels, flush interval, and tenant ID
- Unified log viewer combining history and real-time streaming into a single view
- Log rotation detection so tailing recovers when Caddy rotates log files
- Contributing guide for early testers

### Fixed
- Loki endpoint URL auto-appends `/loki/api/v1/push` if omitted

## [1.4.0] - 2026-04-13

### Added
- Certificate deletion now shows which routes will be affected before confirming
- Log directory is configurable via `CADDY_LOG_DIR` environment variable

### Changed
- Setup wizard consolidated from 6 steps to 3

### Fixed
- Access log errors are now surfaced as warnings instead of being silently dropped
- Setup wizard no longer proceeds before Caddy is reachable
- DNS challenge setup errors were silently swallowed, making failures unrecoverable

## [1.3.0] - 2026-04-10

### Added
- IP whitelist/blacklist management with named lists, composable child lists, and recursive resolution. Per-route IP filtering toggle with cascade logic that rebuilds affected routes when lists change.
- Cloudflare DNS module (`caddy-dns/cloudflare`) for DNS-01 ACME challenges and wildcard certs. Toggle and API token configuration in Route Settings.
- Custom Caddy binaries with cloudflare module included in GitHub releases
- Light/dark mode toggle in Settings with localStorage persistence. Light theme uses an inverted purple/violet palette that preserves brand identity. Inline script prevents flash of wrong theme on load.
- Security policy with GitHub private vulnerability reporting

### Changed
- Upgraded Caddy from 2.9.1 to 2.11.2
- Docker image now includes the cloudflare DNS module (built via xcaddy)
- Multi-platform Docker images (linux/amd64 and linux/arm64)
- Upgraded base image to Alpine 3.23

### Fixed
- Log viewer could show partial lines when a log entry straddled a read boundary

## [1.2.3] - 2026-04-09

### Added
- GitHub Actions CI workflow for lint and build checks on push/PR
- Docker image build and push workflow for GHCR on version tags
- Release workflow for cross-compiled binaries on version tags

### Changed
- Split route, auth, settings, and log handlers into separate files for easier navigation

## [1.2.0] - 2026-04-09

### Added
- Config snapshots with auto-snapshot on changes
- Flexible named log sinks (replaces hardcoded kaji_access)
- Prometheus metrics toggles moved to logs page with descriptions

### Changed
- Simplified snapshots UI from branching timeline to flat card list
- Reworked snapshot store to linear history model
- Made kaji_access log permanent and toggleable instead of deleteable
- Consolidated HTTPS and ACME settings into route settings section
- Moved default logger from global toggles to log config UI
- Removed standalone log config creation from logs page
- Removed settings step from first-time setup wizard
- Snapshot settings Save button only appears when values changed
- Improved accessibility, input validation, overflow handling, and mobile layout

### Fixed
- Deleting disabled routes no longer fails silently
- Access log no longer shows disabled routes
- Confirm dialog no longer hidden when route card is collapsed
- Access log timestamps now use local time

## [1.1.0] - 2026-04-08

### Added
- Multiple upstream support for load balancing
- Access log domain tracking in log config UI

### Changed
- Reworked auth settings UI with inline confirmation flow
- Auth toggle now requires confirmation before disabling
- Updated favicon to use kanji character

### Fixed
- Setup wizard navigation state on completion
- Release download URL to use correct v1.0.0 tag
- README inaccuracies for ports, setup wizard, and load balancing strategy

## [1.0.0] - 2026-03-15

Initial release. Lightweight web GUI for managing Caddy reverse proxy.

- Route management with add, delete, enable/disable
- Global Caddy settings (auto HTTPS, HTTP-to-HTTPS redirects, debug mode, metrics)
- ACME email configuration
- Optional authentication with bcrypt password hashing and session cookies
- API key support for programmatic access
- Log viewer with filtering
- Setup wizard for first-time configuration
- Caddyfile import and export
- Docker and bare metal (systemd) deployment
- Fully offline/air-gapped -- all assets bundled
