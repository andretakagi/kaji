# Internal CA support for 1.8

Status: implemented. Validation results are recorded below.

## Goal and behavior

Let users select Caddy's built-in local CA per domain or subdomain, with public and internal services on the same instance.

- Add a Certificate source selector: `Automatic` or `Internal CA`.
- Automatic preserves existing Caddy issuer selection, including imported policies. It does not promise public certificates for names Caddy already treats as local.
- Internal CA selects Caddy's default `local` CA for that hostname, without ACME credentials or internet access.
- Existing hosts default to Automatic. New subdomains start with their parent's current selection, stored independently. Later parent changes do not change existing subdomains.
- Paths share the hostname's certificate. Do not add this choice to path overrides or DomainToggles.
- Keep Force HTTPS and global Auto HTTPS separate. Explain when Auto HTTPS is off; do not silently change it.
- Offer an explicit Download root certificate action in Settings > HTTPS. Explain that each client device/browser must trust that root.
- Kaji does not install trust. Caddy's own configured trust-install behavior remains unchanged.
- Use Caddy's default lifetimes and renewal. Custom CAs, manual certificates, mTLS, and CA rotation are outside this feature.

## Current integration points

| Area | Verified behavior | Required change |
| --- | --- | --- |
| `internal/config/config.go` | Domain and Subdomain hold hostname state | Store certificate source on each |
| `internal/caddy/sync.go` | Sync captures and restores live Caddy config on failure | Include managed TLS policies in that transaction |
| `internal/api/handle_domains.go` | `mutateAndSync` serializes mutations and rolls back app state | Validate and apply source through existing CRUD |
| `internal/caddy/settings.go` | ACME email replaces catch-all issuers; DNS edits use reduced typed policies | Preserve internal issuers and unknown fields |
| `internal/caddy/caddyfile.go` | Generates one site block per hostname | Emit site-level `tls internal` |
| `internal/export/import.go` | Full restore converts stored domains and syncs Caddy | Carry source through conversion and restore |
| `internal/api/handle_export.go` | Caddyfile import loads adapted JSON without reconstructing app domains | Preserve imported policy behavior |
| `internal/export/export.go` | ZIP contains config, Caddyfile, and snapshots | Preserve configuration and explain CA storage is separate |
| `frontend/src/components/HttpsSettingsSection.tsx` | Saving with HTTPS on requires an ACME email | Allow internal-only use and add root download |

## Design

### Model and request contract

Use a named certificate-source type with `automatic` and `internal` values. Add `certificate_source` to Domain and Subdomain, outside Rule and DomainToggles.

Missing or empty stored values normalize to Automatic. Domain creation defaults to Automatic; omitted subdomain selection copies its parent's current value. Update requests distinguish omission from an explicit value: omission preserves the stored value, so older clients cannot reset it during unrelated edits. Reject invalid explicit values, including null, before mutation, including during config load and backup/snapshot restore.

Extend the existing `Before: "1.8.0"` migration with `setDefault` on each domain and subdomain. Preserve existing values and make the migration idempotent. Keep application versions and the Unreleased heading unchanged.

### TLS policy reconciliation

```mermaid
flowchart TD
	A[Hostname edit] --> B[Validate source]
	B --> C[mutateAndSync]
	C --> D[Capture app and Caddy state]
	D --> E[Stage new and retiring TLS policies]
	E --> F[Apply routes and existing sync work]
	F --> I[Remove retired TLS policies]
	I --> G[Persist successful state]
	E -->|Failure| H[Restore previous app and Caddy state]
	F -->|Failure| H
	I -->|Failure| H
```

Add `internal/caddy/tls.go` and `internal/caddy/tls_test.go` for policy parsing and reconciliation.

- Use subject-specific policies with stable `@id` values prefixed `kaji_tls_`, derived from the domain/subdomain ID. Select issuer `internal` and CA `local`.
- Include only enabled hosts with active routes, including hosts whose root handler is None but paths are active. Follow existing parent-disable semantics.
- Caddy applies the first matching policy. Place managed exact-host policies before broader policies, preserving unrelated policy order and raw fields.
- Stage the target policies while retaining the previous policies for hosts whose routes will be removed. Remove those retiring policies after route updates succeed. Create missing parent objects without replacing sibling TLS/PKI settings.
- Rename changes the subject. Disable, delete, or return to Automatic removes only Kaji-owned policies. Do not delete certificates or CA files.
- Preserve imported policies. Reuse compatible local-CA policies. Reject an explicit Internal CA selection that overlaps an incompatible subject-specific imported policy, with an actionable error. Cover exact and wildcard overlaps.
- Run reconciliation even when the route diff is empty. Install internal policies before adding routes to avoid initiating ACME for a new internal host.
- Include policy writes in the existing rollback boundary. Serialize ACME/DNS policy edits with reconciliation so concurrent saves cannot overwrite one another.
- Preserve internal-only catch-all policies during ACME settings edits. Report ambiguous imported catch-alls rather than replacing them or appending a conflicting catch-all.

Before implementing reconciliation, verify `@id`, policy order, duplicate subjects, wildcard conflicts, and issuer changes with a cached certificate against isolated Caddy 2.11.9. Record observations. Do not promise immediate certificate replacement or solve it by deleting stored certificates. Revise the design first if cached certificate selection prevents the proposed behavior.

### Trust and backup behavior

Use Caddy's `/pki/ca/local/certificates` endpoint to obtain the public chain. Parse it with Go's standard library and return only the root CA certificate, without assuming chain order. Reject malformed, oversized, or rootless responses.

Register a fixed local-root download endpoint behind the app's existing auth middleware. Use the configured Caddy client, its timeouts, and existing frontend request/download patterns. Accept no filesystem path or arbitrary CA ID. Fetch only on a download click: Caddy documents that this endpoint can provision the default CA if absent.

Backup ZIPs preserve certificate configuration, not Caddy's CA identity. Restoring onto a fresh Caddy data directory creates a different CA. Document that retaining client trust requires separately preserving Caddy's data storage. Never include CA private material in the download.

## Implementation sequence

1. **Model, migration, API.** Update `internal/config/config.go`, `internal/api/handle_domains.go`, `internal/api/handle_subdomains.go`, `internal/api/validate.go`, sync types, and `internal/export/import.go`. Extend `internal/export/migrate_v1_8_0.go`. Test defaults, invalid values, omitted updates, subdomain independence, and migration preservation.

2. **Policy sync and settings.** Implement the TLS reconciler and connect it to `SyncDomains`. Update `internal/caddy/settings.go` to change only the intended ACME fields while preserving other issuer/policy data. Test mixed hosts, missing TLS config, imported policies, wildcard conflicts, path-only hosts, rename, disable/re-enable, delete, unchanged-route sync, concurrency, and rollback after failures at each stage.

3. **Persistence and round-trips.** Update `internal/caddy/caddyfile.go` to inspect effective host policies and emit one `tls internal` per supported local-CA site. Do not flatten unsupported custom issuers into plain `tls internal`. Cover generated Caddyfile adaptation/import, both setup and Settings full-backup restore, snapshot restore, and restart persistence. Preserve recognized internal source in `main.go`'s existing live-domain migration path. Do not expand this into a general Caddyfile importer rewrite.

4. **Root download.** Add the Caddy client method in `tls.go`, the handler in `internal/api/handle_certs.go`, and registration in `internal/api/handlers.go`. Test app authentication, unavailable Caddy, bad responses, chain order, and public-root-only output.

5. **Frontend.** Update `frontend/src/types/domain.ts`, `frontend/src/types/caddy.ts` where needed, `frontend/src/validate.ts`, `frontend/src/api.ts`, and `frontend/src/hooks/useDomain.ts`. Add `frontend/src/components/CertificateSourceField.tsx`. Connect it to `RuleCard.tsx`, `DomainCard.tsx`, `SubdomainForm.tsx`, and the wizard's types, draft state, request builder, root/subdomain editors, and `WizardReview.tsx`. Include source in dirty tracking and summaries. Show it for hostname cards even with no root handler; exclude path cards. Disable controls while saving and preserve drafts on failure.

6. **HTTPS settings.** Add root download and trust guidance to `HttpsSettingsSection.tsx`. Remove its blanket ACME-email requirement when HTTPS is on; keep validation for nonempty email and edited Cloudflare settings. Clarify `Setup.tsx` copy so internal-only users can proceed without external credentials. Check dark/light themes, phones, keyboard use, and download retries. Add no external assets or runtime network dependencies.

7. **Validation and docs.** Add focused browser coverage in `frontend/tests/internal-ca.spec.ts`. Use isolated local Caddy to serve an internal hostname, download its public root, and verify TLS using that root without changing machine trust stores. Verify internal issuance with external networking unavailable. Use mixed-host fixtures to check ACME preservation without contacting a public CA. Add the feature to CHANGELOG Unreleased only after implementation, mark the idea implemented at completion, update `docs/issues.md` for real findings, and index new source/test files in `docs/script-refs.md`. Add trust and CA-storage backup guidance to `README.md`.

## Acceptance and completion

- Internal and Automatic hosts coexist; internal-only use needs no internet or ACME credentials.
- Existing hosts and imported policies retain their behavior unless explicitly changed.
- Failed changes restore both app and Caddy configuration.
- Rename, disable, delete, reload, restart, export/import, and snapshot restore retain the intended source without orphaned managed policies.
- Downloading the public root lets clients verify internal sites after trusting it; no CA private material is exposed.
- ACME/DNS settings edits preserve internal policies and unrelated fields.
- Frontend lint, type checks, build, and browser regressions pass. Go formatting, vet, tests, and race tests pass. Audit config fields against the 1.8.0 migration before pushing implementation commits.
- Keep the PR draft until implementation and validation are complete. Release publication is a separate action.

## References and verification limits

- [TLS directive](https://caddyserver.com/docs/caddyfile/directives/tls): internal issuer and trust requirements.
- [Automation policies](https://caddyserver.com/docs/json/apps/tls/automation/policies/): first-match selection and subject filtering.
- [Admin API](https://caddyserver.com/docs/api): JSON IDs and the local CA public-chain endpoint.
- [Local HTTPS](https://caddyserver.com/docs/automatic-https#local-https): certificate management and client trust.

The retrieved documentation is current, not a verified 2.11.9 snapshot. Compatibility was checked with an isolated Caddy 2.11.9 process. Duplicate exact subjects are rejected, exact policies before wildcards take precedence, policy IDs work, and switching between local issuers obtained a new certificate despite an existing cached certificate. Kaji does not delete stored certificates when changing sources.

## Implementation notes

- ACME email and DNS edits preserve raw issuer fields and share the sync lock with hostname policy updates. Policy conflicts return an actionable HTTP 409 response.
- Certificate source is stored independently on domains and subdomains. The existing 1.8.0 migration seeds omitted values. Application versions were not changed.
- Caddy configuration persists as JSON, retaining managed policy IDs. Caddyfile export emits `tls internal`; unsupported custom internal issuer options return an actionable error. Full ZIP backups retain the original JSON and include an explanatory notice in place of the Caddyfile.
- Certificate-only edits avoid a separate rule save. Wizard review titles and badges wrap on phones.
- The root download returns a parsed public root certificate only. No trust store installation or CA private storage export was added.
- Review fixes preserve imported exact-host policy precedence over managed wildcards, deduplicate shared hostnames, and reject malformed certificate blocks. HTTPS settings can retry failed loads without hiding root download. Wizard navigation and review edits stay locked during submission.

## Validation

- Focused Go tests cover creation defaults, omitted updates, invalid sources, independent subdomains, saved config reload, policy conflict rollback, setup and Settings backup restore, snapshot restore, and download authentication/errors.
- TLS tests cover policy lifecycle, imported policy compatibility, unknown issuer field preservation, bounded certificate parsing, and Caddyfile output.
- The optional `TestInternalCALive` test uses isolated storage and disables trust installation. It verifies HTTPS with the downloaded root, repeated sync, rename, disable/re-enable, Automatic selection, deletion, restore, process restart, and imported exact-host policy precedence over a managed wildcard.
- Caddy 2.11.9 passed that integration test with the Go race detector and an OS policy blocking outbound connections except loopback. A separate external TCP connection was rejected with `Operation not permitted`. Concurrent ACME settings and hostname sync retained both changes.
- Frontend Biome, type checking, all 36 browser tests, and the production build passed. Feature tests cover both themes at 320 px, source validation, independent subdomain choices, failed edits and reload, explicit root download/retry, failed HTTPS settings loads, pending wizard submission, and HTTPS saving without an ACME email.
- Go formatting, `go vet ./...`, `go test ./...`, and `go test -race ./...` passed. Failure tests cover staging, route updates, and final policy removal. Both new config fields have defaults in the existing 1.8.0 migration.
