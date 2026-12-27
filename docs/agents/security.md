# Product invariants and security

[Agent guide](../../AGENTS.md) · Paths start at the repository root.

## Invariants (do / don’t)

### Do

- SPA + JSON API only; all HTTP from the UI goes through `src/lib/api.ts`.
- UI strings via `t(key, fallback?, params?)`; source of truth is `internal/i18n`.
- Prefer Make targets (`make web-test`, `make test-offline`, …) over ad-hoc paths.
- Table-driven Go tests; Vitest + colocated `*.test.ts` on the frontend.
- Expiration thresholds from `/api/config` / the `config` store — never hardcode 7/30 in UI logic.
- Encode cert IDs in paths (`encodeURIComponent`); composite IDs are parsed carefully (see `parseCertID` / backend handlers).
- Treat partial vault failure as normal: `GET /api/certs` envelope has `certificates` + `errors[]`.
- Keep seeded CNs/SANs DNS-safe (`vault-dev-init.sh` / `openbao-dev-init.sh` map `_` → `-`): Vault 2.x rejects SAN labels containing `_`, and failed seeds are silent (`|| true`).
- **Use graphify memory** (`graphify-frontend/`, `graphify-backend/`, `graphify-full/`) before broad code archaeology — see [Knowledge graphs (graphify)](graphify.md#knowledge-graphs-graphify).

### Don’t

- Reintroduce HTMX, server-side templates, or `/ui/*` HTML routes.
- Hardcode user-visible English (or any language) in Svelte components.
- Add authentication to public cert/status/metrics/config/i18n/health/ready/version unless product explicitly asks (threat model is private-network ACL).
- Log, return, or commit cleartext Vault tokens. Admin settings **mask** tokens (`***`); preserve stored token on PUT when the field is blank/masked.
- Use npm or yarn — **pnpm only** under `app/web/frontend/`.
- Edit `app/web/dist` by hand (build output; re-embed via `make web-build`).
- Skip middleware (CSRF, RateLimit, BodyLimit) on new state-changing routes that use cookies.
- Fetch private keys from Vault — PEM endpoints return public X.509 only.
- Gate product work on SvelteKit migration without reopening `plans/DECISION-sveltekit.md` with the user.

## Security rules

| Surface | Auth | Notes |
| --- | --- | --- |
| `/api/certs*`, `/api/status`, `/api/config`, probes, `/api/i18n`, `/api/version` | None | Intentional for private networks |
| `/metrics` | None | Scrape only on private networks |
| Static `/`, `/admin`, `/assets/*` | None | Admin **API** still needs session |
| `/api/admin/*` | Session cookie | bcrypt password; disabled if hash missing/invalid |

Hard rules for agents:

1. **Mask vault tokens** in admin GET settings; on PUT/rename, preserve stored token when client sends blank or masked value.
2. **Never** put cleartext tokens in logs, API responses, examples committed to git, or screenshots docs.
3. **Sanitize** public status/error strings.
4. **PEM** = public certificates only; no private key retrieval.
5. **CSRF**: unsafe methods with cookies require same-origin Origin/Referer (existing middleware).
6. **TLS to Vault**: examples and prod guidance prefer CA material; `tls_insecure: true` is lab-only (runtime warns).
7. Do not “fix” public cert/metrics by adding app-level auth without an explicit product decision and a dedicated plan.

Deep threat-model write-up: `app/README.md` → *Security & deployment assumptions*.
