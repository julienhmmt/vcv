# Commands, settings and releases

[Agent guide](../../AGENTS.md) · Paths start at the repository root.

## Commands

All project commands run via Make. Run `make help` for targets.

```bash
# Everything CI runs (golangci-lint, race tests, frontend check/lint/test) - run before pushing
make check

# Development: build frontend + Go binary + docker image, start dev stack
make dev

# Lint (go fmt + go vet)
make go-lint

# Full lint (golangci-lint, same checks/version as CI) - slower, run before pushing
make go-lint-full

# Go unit tests offline (no Vault), with coverage
make test-offline

# Go tests against the dev docker-compose stack
make test-dev

# Direct Go tests
cd app && go test ./...
cd app && go test ./internal/handlers/... -run TestFunctionName

# Frontend (Svelte): install, Vite dev server, build, type-check, tests
make web-install         # pnpm install
make web-dev             # pnpm dev (proxies /api to :52000)
make web-build           # pnpm build → app/web/dist (required before go build / docker)
make web-check           # svelte-check + tsc
make web-lint            # eslint --max-warnings=0
make web-test            # vitest run
make web-test-coverage   # vitest + coverage

# Playwright e2e against the lean seeded stack (docker-compose.e2e.yml, app on :52001)
make e2e-install         # playwright install chromium
make e2e-up              # docker compose -f docker-compose.e2e.yml -p vcv-e2e up -d --build
make e2e-run             # playwright test (specs: app/web/frontend/e2e/)
make e2e-down            # stop the e2e stack
make e2e                 # install + up + wait-for-seeds + run + down

# Playwright e2e through real reverse proxies: nginx :53001, Caddy :53002,
# Traefik :53003 + host-rewrite :53004, HAProxy :53005, NPM :443 (vcv.localhost).
# They are part of docker-compose.dev.yml; configs in dev/proxies/.
make proxy-up            # start the dev stack behind all six proxies
make proxy-run           # playwright test -c playwright.proxies.config.ts (specs: e2e-proxies/)
make proxy-e2e           # proxy-up + wait-for-seeds (via nginx) + proxy-run

# SonarQube (shared server in ~/git/gh/sonarqube, 2 projects: vcv-server, vcv-web)
make sonar              # Coverage + lint + scan both (starts the server if needed)
make sonar-up           # Start the shared server on http://localhost:9000
make sonar-coverage     # Generate the Go coverage report for app/
make sonar-lint         # ESLint on app/web/frontend (incl. .svelte) → SonarQube
make sonar-scan-server  # Scan server (Go) only
make sonar-scan-web     # Scan web (Svelte + ESLint import) only
make sonar-query CMD="summary"   # Also: projects, issues <key>, metrics <key>, gate <key>
make sonar-down         # Stop the shared server

# Multi-arch docker images push
VCV_TAG=1.10.0 make docker-build
```

- Frontend source: `app/web/frontend/` (Vite + pnpm).
- `make web-build` writes `app/web/dist`, embedded via `go:embed` in `app/web/web.go`. Always rebuild before `go build` or the binary serves a stale/empty UI.
- Dev stack: 4 Vault instances (8200–8203: 1.21.4, 2.0.4, 2.1.2, 2.2.2) and 3 OpenBao (1337–1339: 2.5.5, 2.6.5, 2.7.2); containers are named after the version (`vault-2.1`, `openbao-2.6`). App at `http://localhost:52000` (direct, for `make web-dev`), plus six reverse proxies on 53001–53005 and 443 (Nginx Proxy Manager, `https://vcv.localhost`) — `settings.dev.json` sets `trust_proxy: true` for them.
- `make web-dev` alone needs a running Go backend for real API data; `make dev` is heavier (image rebuild).

## Configuration

Copy `settings.example.json` → `settings.json` (or `settings.dev.json` for local). Key fields:

| Field | Notes |
| --- | --- |
| `app.env` | `"dev"` / `"prod"` (affects defaults, secure cookies, logging defaults — not rate-limit enablement) |
| `app.port` | Default `52000` |
| `app.logging` | `level`, `format`, `output`, `file_path` |
| `vaults[]` | `id`, `address`, `token`, `pki_mounts`, `display_name`, TLS fields, `enabled` |
| `certificates.expiration_thresholds` | `critical` / `warning` days (default 7 / 30); UI loads via `/api/config` |
| `admin.password` | bcrypt hash to enable admin |
| `metrics.per_certificate` | Default false (high cardinality) |
| `metrics.enhanced_metrics` | Optional richer collectors |
| `cors.allowed_origins` / `allow_credentials` | Browser cross-origin |

TLS: prefer `tls_ca_cert_base64`; `tls_insecure: true` only for labs (runtime warns).

Edit **examples** (`settings.example.json`, `settings.enhanced-metrics.example.json`) for repo changes — not local files that hold real tokens.

## CI / Release

`.github/workflows/`:

- **`go.yml`** — golangci-lint (pinned) + build/test with race + coverage gate; plus a web job (`pnpm check` + `pnpm test`)
- **`lint.yml`** — repo-wide linting
- **`e2e.yml`** — Playwright smoke suite against the seeded e2e stack
- **`security.yml`** — Trivy filesystem and config scans (HIGH/CRITICAL fail the build)
- **`release.yml`** — on tag: GoReleaser `~> v2` builds frontend (pnpm), embeds dist, cross-compiles `vcv` (`./cmd/server`), publishes archives + Docker (`.goreleaser.yaml`)

Release: push a semver tag (e.g. `1.10.0`); GoReleaser does the rest. Only `version.Version` is injected via `-ldflags` (`-X vcv/internal/version.Version=...`); commit/build-time metadata is intentionally omitted.
