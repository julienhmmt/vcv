# Changelog

<!-- markdownlint-configure-file {"MD024": {"siblings_only": true}} -->

All notable changes to VaultCertsViewer (vcv) are documented here.
This project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed

- Each HTTP request is logged once, with its real duration. The extra success lines, with their `count`, `mounts` and `serial_number` fields, are gone: update any log query that relies on them.
- The top-level `pkiMounts` of `/api/config` follows the first Vault enabled at runtime instead of the one enabled at startup.
- The multi-replica warning only appears when `VCV_REPLICAS`, `REPLICA_COUNT` or `REPLICAS` declares more than one replica, no longer on every Kubernetes, Nomad, Fly or Knative deployment.
- No CORS origin is allowed by default in dev either. Set `cors.allowed_origins` to allow one.

### Removed

- `POST /api/admin/vault`, which only returned a blank vault. The admin page creates it itself.

### Fixed

- A webhook limited to the `warning` level is alerted even while another certificate is critical. It received nothing until now.
- The clear button of the source selector is translated for screen readers.
- The Vault policy in `app/README.md` allows listing revoked certificates, without which the inventory stayed empty.
- The metrics reference no longer documents environment variables that VCV never reads.

## [1.12.0] - 2026-12-22

### Added

- Expiry webhooks speak the format of Discord, Matrix (Hookshot), Mattermost, Microsoft Teams, ntfy, Rocket.Chat and Slack, and list the certificates with their expiry date, vault and mount. The generic JSON gains a `certificates` field.
- The admin page can send a test message to a webhook before saving it.

### Changed

- Redesigned the admin page: vaults come first as compact rows with their status and on/off switch, settings are grouped in panels, and language and theme can be changed from the header.
- Polished the dashboard: controls share one height, filters use two columns on mobile, and cards and rows no longer repeat a SAN identical to the common name.

### Fixed

- Editing a vault ID no longer loses focus at each keystroke, and a duplicate ID no longer breaks the vault list.
- The PKI mounts and CORS fields keep commas and the caret position while typing.
- Warning and critical text meets AA contrast on tinted backgrounds in the light theme.
- The admin webhook help no longer says that a blank URL disables alerts: a blank URL keeps the stored one.
- The dashboard shows dashes instead of zeros until the first inventory load completes.
- The certificate type is translated in the certificate details, and the emblem no longer shows a check mark for an expired or revoked certificate.
- Expiry counts, dates and alerts meet AA contrast in the light theme.

## [1.11.0] - 2026-12-16

### Added

- Filter certificates by issuer common name, public key algorithm and exact key size in bits. Combine these filters in the inventory, saved views, shared URLs and exports (#299).
- Use the optional `issuer`, `key_algorithm` and `key_size` parameters on `GET /api/certs` to filter results before pagination (#299).

### Changed

- Updated Go and frontend dependencies, including the Svelte plugin for Vite, and upgraded the Node.js setup action in CI (#296, #297, #298).

## [1.10.0] - 2026-12-06

### Added

- Status overview bar with clickable filter chips, days-to-expiry range filter (#247), saved filter views (#251), `?cert=` deep links (#240), certificate type and compact row density (#241), row copy actions and keyboard navigation (#252), command palette actions (#246), first/last and page jump in pagination (#244), navigable signing chain (#248), mobile detail sheet (#249).
- Reworked admin save flow with restart-required reporting for pinned certificates, CORS and vault display names (#274).
- Routed webhook targets with severity filter and per-target retry (#157).
- Admin audit log for security events: sign-in, sign-out, settings saves, vault removals, cache invalidations (#154). Trusted reverse-proxy identity header recorded in the audit log (`app.trusted_auth_header`, #155).
- Server-side search, filter, sort and pagination for `/api/certs` (#150), used by the certificate table (#151), which is virtualized beyond 100 rows (#153).
- Curated OpenAPI spec served at `/api/openapi.json` (#146).
- Warning when admin sessions may flap across replicas (#145).
- Playwright e2e smoke suite on a seeded Vault stack in CI (#164).
- Playwright suite that runs vcv behind nginx, Caddy, Traefik, HAProxy and Nginx Proxy Manager (`make proxy-e2e`), covering `X-Forwarded-Host`/`-Proto` handling and CSRF on admin writes (#239).
- README section on running behind a reverse proxy: `app.trust_proxy`, the headers each proxy must send, and the 403 symptom when they are missing (#239).

### Changed

- `/api/certs` supports conditional GET via ETag (#149).
- Certificates within a mount are fetched concurrently (#148).
- Go requirement raised to 1.27.4 (#187).
- Documentation aligned with the code (#144, #165).
- Dev compose stack now runs Vault 1.21.4, 2.0.4, 2.1.2, 2.2.2 and OpenBao 2.5.5, 2.6.5, 2.7.2; containers are named after their version (`vault-2.1`, `openbao-2.6`). The e2e stack runs Vault 2.2.2 + OpenBao 2.7.2.
- Dev/e2e seed scripts emit DNS-safe CNs and SANs (mount `pki_dev` → `pki-dev`), since Vault 2.x rejects SAN labels containing `_`.
- Dev compose stack starts six reverse proxies (53001–53005, 443) in front of the app; `settings.dev.json` sets `app.trust_proxy: true` (#239).

### Fixed

- `/api/certs` without paging params is capped at 1000 items; `page_size=all` stays uncapped (#289). Auto-refresh no longer refetches the full inventory every tick (#288).
- Admin login limiter counts only failed attempts (#280); rate limiter expiry scans throttled (#290); admin password hash masked in the settings API (#279); a masked or blank token is rejected for a new vault (#275).
- Expiry day rounding uses floor everywhere (#276, #287); concurrent cold listings are deduplicated (#278).
- Partial certificate inventories are never cached (#183).
- Cert listings whose only skips are unparsable serials are cached (#282); Vault connection checks are cached (#281); the concurrency slot is acquired before spawning a goroutine (#277).
- Frontend: expiry toast re-notifies when a tier re-enters critical (#273); `certId` decoded once in URL state (#284); malformed `expiresAt` shows an unknown label (#285); saved view snapshots validated (#286); expiry label shows calendar days (#287).
- Masked webhook URLs are restored by original index on save (#184).
- `/metrics` scrape time is bounded against slow or hung Vaults (#186).

### Security

- Per-vault errors are sanitized in the public `/api/certs` envelope (#185).
- `/api/version` hardened; unused frontend version client removed (#147).
- Supply-chain hardening for releases and dependency scanning, including Trivy in CI (#156).

### Dependencies

- Dependencies updated (Dependabot bumps across Go and the web frontend).

## [1.9.1] - 2026-09-03

Maintenance release. No user-facing behavior change; refreshes dependencies and
internal code quality. Safe in-place upgrade from 1.9.

### Changed

- Bumped version to 1.9.1 across deployment files, READMEs, and `version.go`.

### Dependencies

- `github.com/go-chi/chi/v5` 5.3.1 → 5.3.2
- `github.com/stretchr/testify` (latest)
- `github.com/prometheus/procfs` 0.21.1 → 0.22.0
- `github.com/prometheus/common` 0.70.1 → 0.71.0
- `github.com/prometheus/client_model` 0.6.2 → 0.6.3
- `github.com/mattn/go-isatty` 0.0.22 → 0.0.24
- `github.com/yuin/goldmark` 1.8.5 → 1.8.6
- `golang.org/x/crypto` 0.54.0 → 0.56.0
- `golang.org/x/net` 0.57.0 → 0.58.0
- `google.golang.org/protobuf` 1.36.11 → 1.36.12
- `go` directive 1.25.4 → 1.26.0 (aligns with Dockerfile `golang:1.26.4-alpine`)
- `bits-ui` 2.18.1 → 2.19.0
- `svelte` 5.56.8 → 5.57.0
- `svelte-sonner` 1.1.1 → 1.2.1
- `vite` 8.1.5 → 8.2.2
- `@lucide/svelte`, `@types/node`, `tailwind-variants`, `jsdom`,
  `@testing-library/jest-dom`, `svelte-check`, `@sveltejs/vite-plugin-svelte`
  bumped to latest.

### Internal

- Resolved SonarQube Go findings (S3776 cognitive complexity, S1192 string
  duplication, S1186 empty functions, S107 function length) in
  `internal/vault/multi.go` and `internal/vault/real.go`.
- Resolved SonarQube web findings in Svelte components and utils.
- Added local SonarQube analysis service (Go + web projects) for development
  use only; not shipped in the binary.
- Fixed `make go-update` target: `go get -u all` → `go get -u ./...` to avoid
  failures upgrading transitive test deps (e.g. `prometheus/procfs` removing
  `internal/util`).

## [1.9]

- Expiry timeline component showing upcoming certificate expirations.
- Sortable certificate table column headers.
- Web reliability fixes.
- Admin login, certificate sources selector, and signing authority (CA) view.
