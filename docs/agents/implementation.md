# Application architecture and conventions

[Agent guide](../../AGENTS.md) · Paths start at the repository root.

## Project Overview

VaultCertsViewer (vcv) is a lightweight web UI that lists and inspects certificates stored in HashiCorp Vault or OpenBao PKI mounts. It ships as a **single Go binary** that embeds a compiled Svelte 5 SPA.

Beyond listing, it:

- Classifies each certificate by inferred type (`machine` / `user` / `both` / `unknown`)
- Surfaces signing authority (intermediate/root CA) in the certificate detail modal
- Offers command palette (Cmd/Ctrl-K), CSV/JSON export, shareable URL filter state
- Mobile card list (≤768px), opt-in auto-refresh, expiry toasts (sonner), connectivity warnings
- Multi-vault / multi-PKI mount selection, dashboard status overview, pagination

Read-only inventory UI; cert and metrics APIs are intentionally unauthenticated for private networks (see `app/README.md` security section).

## Architecture

### Backend (`app/`)

| Path | Role |
| --- | --- |
| `cmd/server/main.go` | Entry: load config, Vault clients, chi router, graceful shutdown |
| `internal/cache/` | In-memory TTL cache (Vault client) |
| `internal/config/` | Settings-file loading, multi-vault, thresholds |
| `internal/certs/` | Certificate model + `InferCertType` |
| `internal/errors/` | Shared error types |
| `internal/handlers/` | HTTP handlers (certs, admin, admin_audit, i18n, health, ready, config, static, openapi) |
| `internal/httputil/` | Client IP helpers (rate limit) |
| `internal/i18n/` | Message bundles (en/fr/de/it/es) — source of truth for UI strings |
| `internal/logger/` | zerolog; `LOG_OUTPUT` / `LOG_FORMAT` / `LOG_FILE_PATH` |
| `internal/metrics/` | Prometheus collectors (private registry; enhanced optional) |
| `internal/notify/` | Expiry webhook notifier (started in `cmd/server/main.go`); routed targets, one alert per new critical certificate |
| `internal/docs/` | Embedded admin docs (`ADMIN.md`), rendered to HTML |
| `internal/middleware/` | RequestID, Logger, Recoverer, SecurityHeaders, CORS, RateLimit, BodyLimit, CSRF |
| `internal/vault/` | Client interface, real/multi/registry/disabled, status checks |
| `internal/version/` | Version via `-ldflags` |
| `web/` | Embedded Vite `dist/` |

- **Router middleware order** (always registered): RequestID → Logger → Recoverer → SecurityHeaders → CORS → **RateLimit (always on)** → BodyLimit → CSRFProtection. Rate limit exempts `/api/health`, `/api/ready`, `/metrics`, and `/assets/`.
- **Static**: `RegisterStaticRoutes` serves `/` → `dist/index.html`, `/admin` → `dist/admin.html`, hashed `/assets/*`. Client-rendered SPA; backend is JSON API only. Old HTMX `/ui/*` and `html/template` rendering are gone.
- **Vault clients**: `Client` interface, `NewClientFromConfig`, `NewMultiClient`, `NewRegistry` (runtime enable/disable). `DisabledClient` as fallback. Per-vault status via `CheckInstances`.
- **Config resolution** (first file found): `settings.dev.json` → `settings.prod.json` → `settings.json` → `./settings.json` → `/app/config/settings.json`. **No Vault env-var-only config path** — a settings file is required. `app.logging` comes from the file; `LOG_OUTPUT` / `LOG_FORMAT` / `LOG_FILE_PATH` override it when set.
- **Handler registration**: `RegisterStaticRoutes`, `RegisterCertRoutes`, `RegisterAdminRoutes`, `RegisterI18nRoutes`; health/ready/status/version/config/metrics wired in `main.go`.
- **Cert routes**: `GET /api/certs` (partial-success envelope), `/api/certs/{id}/details`, `/api/certs/{id}/ca`, `/api/certs/{id}/pem`. Optional `?mounts=` filter.
- **Admin API** (session cookie): `/api/admin/session`, `login`, `logout`, `docs`, `settings` GET/PUT, `POST /api/admin/vault`, `DELETE /api/admin/vault/{id}`; optional `POST /api/cache/invalidate`.
- **Certificate model**: `InferCertType` from ExtKeyUsage → `machine` / `user` / `both` / `unknown`. CA viewer uses `caType` intermediate/root on details.
- **Partial-success envelope**: `GET /api/certs` returns `certificates` + per-vault `errors []vault.VaultError` so one failed vault warns in UI instead of failing the whole list.
- **i18n**: `internal/i18n` Messages + maps; `GET /api/i18n?lang=`. Frontend uses `t(key, fallback?, params?)` only — do not hardcode UI strings.

### Frontend (`app/web/frontend/`)

- **Stack**: Svelte 5 (runes) + TypeScript + Vite, Tailwind v4, bits-ui (shadcn-svelte) under `src/lib/components/ui/`, `@lucide/svelte`, `svelte-sonner`. Package manager: **pnpm**.
- **Entry points**: `src/main.ts` → `App.svelte` (`/`); `src/admin.ts` → `Admin.svelte` (`/admin`). HTML shells: `src/index.html`, `src/admin.html`.
- **Stores** (`src/lib/stores/*.svelte.ts`): `certs`, `config` (expiration thresholds from `/api/config`), `status`, `theme`, `i18n`, `admin`. API wrapper: `lib/api.ts`. Types: `lib/types.ts`.
- **Domain components** (`src/lib/components/`):
  - `CertTable` / `CertMobileList` / `CertCard` / `CertStatusBadge` / `PaginationBar`
  - `CertDetailModal` (details + CA/signing authority + PEM copy)
  - `CertTypeSelect`, `CommandPalette`, `ActiveFilters`, `StatusOverview`
  - `MountSelectorDialog`, `VaultStatusPill`, `ErrorBanner`, `TableSkeleton`
  - Admin: `admin/AdminLogin`, `AdminPanel`, `VaultEditor`, `AdminDocsModal`
  - UI primitives under `ui/` (button, dialog, select, command, sonner Toaster, …)
- **Utils** (`src/lib/utils/`): `cert-filter`, `cert-status`, `cert-label`, `url-state`, `export`, `expiry-notify`, `config-thresholds`, clipboard, icons.
- **Tests**: Vitest + jsdom, colocated `*.test.ts`. Run `make web-test` / `make web-check`.
- **i18n**: `setI18nContext` / `getI18n`; every visible string via `t(...)`.

### Key patterns

- **Multi-vault**: All instances (including disabled) init at startup so admin can toggle without restart. First enabled vault is primary. Registry remains initialized for disabled vaults.
- **SPA + JSON API only**: no server-rendered HTML for app UI.
- **Embedded FS**: `app/web/dist` via `go:embed` in `app/web/web.go`.
- **Admin**: bcrypt `admin.password` in settings; disabled if missing/invalid. Sessions in-process memory (sticky sessions if scaled horizontally). Mutates writable settings file.
- **Private-network threat model**: unauthenticated cert/status/metrics APIs by design; put network ACL / reverse proxy in front for production. Documented in `app/README.md`.

## Code conventions

### Go

- Prefer table-driven tests; use `_test` package for black-box when practical; name `Test<Func>_<Scenario>`.
- Target high coverage (≥90%) for new or refactored packages; use `github.com/stretchr/testify/assert` and `testify/mock` for external boundaries (e.g. `vault.MockClient`).
- Pass `context.Context` into Vault I/O and long-running work.
- Match existing JSON error shapes in handlers (`error` field when clients expect it).
- Prometheus: register on the **private** registry from `main` — not the global default registry.
- Keep middleware order; rate limit is always on. Login may have tighter limits — follow existing admin patterns.
- Public `/api/status` errors must stay **sanitized** (stable strings, no raw Vault internals).
- Avoid logging secrets, tokens, full PEMs, or request bodies that may contain passwords.
- golangci-lint lives in `app/.golangci.yml` (errcheck, staticcheck, bodyclose, …).

### Frontend (Svelte 5)

- Use runes (`$state`, `$derived`, `$effect`, …). Do not introduce legacy Svelte stores for new state.
- Keep fetch/business logic in `lib/api.ts`, stores, or `lib/utils/*` — not large blocks inside markup.
- Modal/async: ignore stale responses when the open cert id or generation changes (see `CertDetailModal` pattern).
- Toasts: `svelte-sonner`; toaster theme follows the `theme` store.
- New controls: compose bits-ui / existing `ui/*` primitives before inventing styled one-offs.
- Thresholds and status tiers come from the `config` store / `/api/config`.
- `fetch` uses `credentials: 'same-origin'` (see `api.ts`) so admin cookies work.

### i18n checklist

When adding or changing user-visible copy:

1. Add the key to `internal/i18n` for **all** languages: en, fr, de, it, es.
2. Call `t('key', 'English fallback', params?)` in the component or store.
3. No bare user-visible string literals in Svelte (fallbacks in `t()` are OK).
4. Use the same interpolation style already used (`{x}` / `{{x}}`).
5. Drop unused keys — unreferenced messages are dead weight.

## Dependencies

- Frontend: **pnpm** only; prefer existing deps before adding new ones.
- Prefer dependency versions published at least ~7 days ago; avoid floating `latest`.
- Do not major-bump Svelte / Vite / bits-ui / Go toolchain inside a product bugfix unless the user asks.
- Go modules: use normal `go get` / `go mod tidy` under `app/`; `make go-update` exists but is broad — don’t run casually in a narrow fix.
