# VaultCertsViewer — Technical overview

This document describes the technical structure of VaultCertsViewer (vcv), a single Go binary that embeds a compiled Svelte SPA to browse certificates from one or more HashiCorp Vault or OpenBao PKI mounts.

## Architecture

- **Backend**: Go + chi router, Vault/OpenBao client (`github.com/hashicorp/vault/api`), zerolog-based logging.
- **Frontend**: Svelte 5 + TypeScript + Vite + Tailwind + bits-ui (built into `app/web/dist`, embedded via `go:embed`).
- **Binary layout**: `app/cmd/server` embeds the Vite build; a single executable serves both the JSON API and static SPA.
- **Security**: Rate limiting (always on), CSRF protection for cookie-bearing state changes, security headers, request ID tracking, body size limits.
- **OpenBao compatibility**: Uses the Vault client library, which works with both HashiCorp Vault and OpenBao.

## Directory layout (app/)

- `cmd/server/main.go` — entrypoint, router, middleware, static file serving, graceful shutdown.
- `internal/cache/` — simple in-memory TTL cache (used by Vault client).
- `internal/config/` — settings-file configuration loading with expiration threshold support.
- `internal/errors/` — custom error types and helpers.
- `internal/handlers/` — HTTP handlers (`certs`, `i18n`, `health`, `ready`, `admin`, `admin_audit`, `config`, `static`, `openapi`).
- `internal/httputil/` — HTTP utility functions for client IP extraction (rate limiting).
- `internal/i18n/` — Internationalization message bundles.
- `internal/logger/` — zerolog initialization and structured helpers.
- `internal/metrics/` — Prometheus collectors.
- `internal/notify/` — expiry webhook notifier (routed targets, one alert per new critical certificate).
- `internal/docs/` — embedded admin docs (`ADMIN.md`), rendered to HTML.
- `internal/middleware/` — request ID, HTTP logging, panic recovery, CORS, security headers, rate limiting, CSRF, body limit.
- `internal/vault/` — Vault client implementations with multi-vault registry.
- `internal/version/` — build version info (injected via ldflags).
- `web/` — embedded frontend (`dist/` from Vite build).

## API surface

| Endpoint                  | Method  | Description                                              |
|---------------------------|---------|----------------------------------------------------------|
| `/`                       | GET     | SPA shell (`index.html`)                                 |
| `/admin`                  | GET     | Admin SPA shell (`admin.html`)                           |
| `/assets/*`               | GET     | Hashed static assets                                     |
| `/api/certs`              | GET     | List certificates (search/filter/sort/page; ETag/304)    |
| `/api/certs/{id}/details` | GET     | Detailed certificate view                                |
| `/api/certs/{id}/pem`     | GET     | PEM content (JSON)                                       |
| `/api/certs/{id}/ca`      | GET     | CA that signed the certificate (404 if not in Vault)     |
| `/api/config`             | GET     | Public application configuration (thresholds, mounts)    |
| `/api/openapi.json`       | GET     | OpenAPI 3.0 spec for this API (versioned with the build) |
| `/api/health`             | GET     | Liveness probe                                           |
| `/api/i18n`               | GET     | UI translations (`?lang=`)                               |
| `/api/ready`              | GET     | Readiness probe                                          |
| `/api/status`             | GET     | Vault connection status (per vault; sanitized errors)    |
| `/api/version`            | GET     | Application version info                                 |
| `/metrics`                | GET     | Prometheus metrics                                       |
| `/api/admin/session`      | GET     | Admin session status                                     |
| `/api/admin/login`        | POST    | Admin login (JSON)                                       |
| `/api/admin/logout`       | POST    | Admin logout (JSON)                                      |
| `/api/admin/settings`     | GET/PUT | Admin settings (JSON, requires auth)                     |
| `/api/admin/docs`         | GET     | Admin documentation HTML (requires auth)                 |
| `/api/admin/webhook/test` | POST    | Send a test webhook message (requires auth)              |
| `/api/admin/vault/{id}`   | DELETE  | Remove a Vault instance (requires auth)                  |
| `/api/cache/invalidate`   | POST    | Invalidate the certificate cache (requires auth)         |

`/api/certs` supports exact, case-sensitive `issuer` (issuer CN) and `key_algorithm` filters, plus positive integer `key_size` (bits). These filters apply before pagination and totals. Without paging params, it returns at most 1000 items (`page_size` defaults to 1000); `page_size=all` is uncapped.

## Configuration (settings.json)

Configuration **requires** a settings JSON file. There is no Vault env-var-only config path.

Recommended deployment pattern:

- Mount a `settings.json` file into the container under `/app/config/settings.json` (or provide one of the candidate paths below).
- If you enable the Admin panel, the settings file must be writable so changes can be persisted.

### Resolution order

Configuration is loaded from the first file found in this order (see `settingsCandidates()` in `internal/config`):

- `settings.dev.json`
- `settings.prod.json`
- `settings.json`
- `./settings.json`
- `/app/config/settings.json`

### Schema overview

- `app.env`, `app.port`
- `app.logging.level`, `app.logging.format`, `app.logging.output`, `app.logging.file_path`
- `app.trust_proxy`, `app.trusted_auth_header` (see *Reverse proxy* below)
- `cors.allowed_origins`, `cors.allow_credentials` (no origin is allowed by default, in dev as in prod; the Vite dev server proxies `/api`, so it needs none)
- `certificates.expiration_thresholds.critical`, `certificates.expiration_thresholds.warning`
- `metrics.per_certificate` (default **false**; prefer aggregate vault|pki|status metrics. When true, emits per-series labels for `certificate_id` and `common_name` — lab only; startup scrape logs a Warn. Per-cert `status` is only valid|revoked|expired, not warning/critical tiers), `metrics.enhanced_metrics`
- `metrics.pinned_certificates` (certificate ids tracked explicitly; restart required)
- `notifications.webhook_url` (optional; empty disables). POSTs an alert when a certificate crosses the warning or critical threshold — see `ALERTING.md`.
- `notifications.webhook_format` (optional): service that receives the alert (`slack`, `discord`, `teams`, `mattermost`, `rocketchat`, `matrix`, `ntfy`, `json`); empty detects it from the URL.
- `notifications.webhooks[]` (routed targets: `url`, optional `levels` and `format`, per-target retry)
- `vaults[]`: list of Vault instances
  - `address`, `token`
  - `pki_mounts` (source of truth; recommended)
  - `pki_mount` (deprecated singular alias; accepted on read when `pki_mounts` is empty)
  - `tls_insecure` (default false; prefer CA material — see security notes)
  - `tls_ca_cert_base64` (preferred; base64-encoded PEM CA bundle)
  - `tls_ca_cert` (file path to a PEM CA bundle)
  - `tls_ca_path` (directory containing CA certs)
  - `tls_server_name` (SNI override)

Precedence rules for TLS material:

- If `tls_ca_cert_base64` is set, it is used and `tls_ca_cert` / `tls_ca_path` are ignored.
- Otherwise, `tls_ca_cert` / `tls_ca_path` are used (if set).

### Multi-Vault model

The configuration supports defining multiple Vault instances (`vaults[]`).

- The first enabled Vault instance becomes the primary Vault. The top-level `pkiMounts` of `/api/config` lists its mounts and follows runtime toggles.
- Disabled vaults remain initialized so they can be toggled at runtime via the admin panel.
- `PUT /api/admin/settings` returns `restart_required: true` when a saved field is only read at startup (expiration thresholds, metrics options, CORS, vault connection settings and display name). A new vault needs a real token (masked or blank is rejected), and changing a vault address requires a new token.
- The admin password hash is masked in the settings API.

### Production TLS expectations

- Set `tls_insecure` to `false` in production and provide CA material (`tls_ca_cert_base64` preferred).
- Use a least-privilege Vault token (list/read PKI certs only — not issue/sign/revoke). VCV renews a renewable token by itself (`auth/token/renew-self`, granted by the `default` policy) once less than half of its lifetime is left.
- `tls_insecure: true` is only for throwaway lab use; the runtime emits a warning when it is enabled.

### Logging initialization note

`cmd/server` passes `app.logging` from `settings.json` to `logger.InitWithOptions`. The environment variables `LOG_OUTPUT`, `LOG_FORMAT` and `LOG_FILE_PATH` take precedence when set. They are unrelated to Vault connectivity.

## Security & deployment assumptions

vcv is designed for **private networks**. Do not expose the listen port to the public internet without additional controls.

### Trust boundary

| Surface | Auth | Notes |
| --- | --- | --- |
| `/api/certs*`, `/api/status`, `/api/config`, `/api/health`, `/api/ready`, `/api/version`, `/api/i18n` | Unauthenticated | Intentional for internal inventory UI and probes |
| `/metrics` | Unauthenticated | Scrape only from private Prometheus / mesh |
| Static SPA `/`, `/admin`, `/assets/*` | Unauthenticated | Admin *API* still requires session |
| `/api/admin/*` | Session cookie (`vcv_admin_session`) | bcrypt password in settings; disabled if password missing/invalid |

`/api/status` includes `admin_api_enabled` (bool): whether the admin API was registered at process start (valid bcrypt `admin.password`). When false, inventory APIs still run; `/api/ready` stays green (policy B — do not fail readiness solely because admin is off). Startup logs still explain why admin was skipped.

`/api/status` already embeds the build `version`, so new clients should prefer it over the standalone `/api/version` endpoint (kept for probes and back-compat; served with `Cache-Control: no-store`).

### What PEMs are

`GET /api/certs/{id}/pem` returns **public** X.509 certificates as stored in Vault PKI. Private keys are never retrieved. Certificate inventories are still sensitive in many organizations.

### Recommended controls

1. Network policy / VPN / private mesh only — do not bind publicly without an ACL edge.
2. Reverse proxy (Traefik, nginx, etc.) with IP allowlist or SSO in front of the entire app.
3. Scrape `/metrics` only from Prometheus on a private network; consider proxy auth for metrics.
4. Vault token: least-privilege policy, for example:

    ```hcl
    path "pki/certs"   { capabilities = ["list"] }
    path "pki/certs/*" { capabilities = ["read", "list"] }
    path "sys/health"  { capabilities = ["read"] }
    ```

    VCV lists `<mount>/certs` and `<mount>/certs/revoked`; without the second one the whole mount fails. It also reads `<mount>/cert/*`, `<mount>/issuers` and `<mount>/issuer/<id>/json`, which Vault and OpenBao serve without a policy. Certificate IDs are validated as hex serials before any Vault read, so a crafted ID cannot make the token read other paths.

5. Admin panel: set `admin.password` to a bcrypt hash to enable; omit the field
   (or use an invalid hash) to disable. Sessions are in-process memory (sticky
   sessions or external store needed for horizontal scale). At startup with
   admin enabled, the server logs a warning when `VCV_REPLICAS`,
   `REPLICA_COUNT` or `REPLICAS` declares more than one replica. VCV does not detect the
   replica count, so set one of them when you scale out.
6. TLS to Vault: `tls_insecure: false` plus CA material in production.

### Outbound webhook notifications

When `notifications.webhook_url` is configured, this is the app's only
outbound network call (everything else is inbound HTTP or reads from
Vault). The URL is operator-configured (the admin test
button also accepts one, behind the admin session), so it carries the same trust level as a Vault address or CORS origin — no
additional allowlisting beyond requiring an absolute `http`/`https` URL.
The admin API masks it like a Vault token (see `ALERTING.md`) since
provider-issued webhook URLs commonly embed an auth token in the path.

### App-layer controls already present

- Global rate limiting (always on; health/ready/metrics and `/assets/` exempt).
- Admin sign-in additionally limited to 5 failed attempts per 3 minutes per client IP (successful logins are not counted and clear the key).
- Admin audit log (`event_category=audit`): sign-in success/failure, sign-out, settings saves, vault removals, cache invalidations — each with client IP and outcome; passwords and tokens never logged.
- CSRF: unsafe methods with cookies require same-origin Origin/Referer (cookieless clients still allowed for automation).
- Security headers, body size limits, request IDs.
- Public `/api/status` error strings are sanitized (no raw Vault internals).

### Reverse proxy / `trust_proxy`

Rate limiting keys and CSRF target-origin construction honor `X-Forwarded-For`, `X-Forwarded-Host`, and `X-Forwarded-Proto` **only** when `app.trust_proxy` is `true` (default **`false`**).

Set `app.trust_proxy: true` **only** when a reverse proxy (nginx, Traefik, etc.) sits in front of vcv and **overwrites** client-supplied `X-Forwarded-*` headers with trusted values. If clients can reach vcv directly while this flag is true, they can spoof per-IP rate-limit buckets and skew CSRF origin checks.

Enable `trust_proxy` only behind exactly one reverse proxy that appends to `X-Forwarded-For`. vcv uses the right-most `X-Forwarded-For` entry, the one that proxy appended; the left-most entries are client-controlled. Multi-hop chains (CDN → load balancer → ingress) are not supported by this setting.

`app.trusted_auth_header` (default `""`, e.g. `"X-Forwarded-User"`) names the
request header carrying the reverse-proxy authenticated identity
(OAuth2-Proxy style) for the admin audit log. It is honored **only** when
`app.trust_proxy` is `true`; otherwise it is ignored with a startup warning,
since the header would be spoofable. This is a file-only operator setting
(not editable from the admin panel), like `trust_proxy` itself.

The dev stack (`docker-compose.dev.yml`) sets `trust_proxy: true` in
`settings.dev.json`: it runs nginx (:53001), Caddy (:53002), Traefik (:53003),
a Traefik that rewrites `Host` (:53004), HAProxy (:53005) and Nginx Proxy
Manager (:443) in front of the app, and `make proxy-e2e` checks all of them
with Playwright. A lab compose stack with no proxy in front should leave it
`false`.

## Logging

- Initialized in `cmd/server/main.go` via `internal/logger.InitWithOptions`.
- The logging middleware writes one `info` line per HTTP request (`HTTPEvent`) with `request_id`, status and `duration_ms`, plus a line at the start of the request at `debug` level.
- Handlers log only failures (`HTTPError`), with the same `request_id`; they do not log successes again. Panic recovery logs stack traces.
- At `debug` level, each Vault listing also logs its certificate count.
- Version info logged at startup.

## Internationalization

- Languages: en, fr, es, de, it.
- `/api/i18n` returns messages; the SPA selects language and interpolates keys via the i18n store.
- Backend message structs in `internal/i18n` are the source of truth for UI strings.
