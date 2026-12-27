# Git, checks and project skills

[Agent guide](../../AGENTS.md) · Paths start at the repository root.

## Git workflow (mandatory)

- **Never commit to the default branch** (`main`). Always create a feature branch first.
- **One branch per logical step or commit.** Do not pile unrelated changes onto an existing branch or commit multiple independent fixes in one commit on `main`.
- Before any commit:
  1. Confirm current branch is **not** `main` (`git branch --show-current`).
  2. If on `main` (or another protected/shared base), create a branch:

     ```bash
     git checkout main
     git pull --ff-only
     git checkout -b <type>/<short-description>
     ```

  3. Use conventional branch names, e.g. `fix/...`, `feat/...`, `refactor/...`, `docs/...`, `chore/...`.
- Prefer small, reviewable PRs: one concern per branch (docs-only, one bugfix, one feature slice).
- Do **not** push unless the user asks. Do **not** force-push or rewrite history on shared branches.
- Commit message: conventional commits when possible (`fix:`, `feat:`, `docs:`, …); focus on why.
- Scopes already used in history: `fix(web):`, `fix(backend):`, `fix(ui):`, `refactor(web):`, `chore(app):`, `docs:`.
- Do not mix unrelated frontend and backend hardening in one PR unless the user asks.
- Do not commit: `coverage.out`, `/vcv` binary, `vcv.log`, real `settings.json` / tokens, `node_modules`, hand-edited `app/web/dist/*` (except `.gitkeep`), `dev/proxies/certs/` (generated dev PKI).

## Verification matrix

| Change type | Minimum verification |
| --- | --- |
| UI string / i18n | Key present in all langs; `make web-check` |
| Frontend logic / components | `make web-test` and `make web-check` |
| Go package (handlers, vault, middleware, config, metrics) | `cd app && go test ./internal/<pkg>/...` then `make test-offline` or `make go-lint` |
| Admin session / CSRF / rate limit | Tests under `internal/handlers` + `internal/middleware` |
| Reverse proxy / `trust_proxy` / forwarded headers | `make proxy-e2e` (six proxies, Playwright; needs host port 443 free) |
| Config schema / settings examples | Ensure examples have no real secrets; related config tests |
| Full local stack | `make dev` (optional; slow — image rebuild) |

“Done” means the relevant checks above are green, not only that files were edited.

## App skills

Task-specific checklists live in `.claude/skills/<name>/SKILL.md` (Claude Code auto-loads them by `description`; other harnesses read the file directly):

| Skill | Use when |
| --- | --- |
| `vcv-add-api-endpoint` | adding or changing a JSON API route, end to end |
| `vcv-frontend-ui-change` | Svelte component, store, or util work |
| `vcv-i18n-string` | any user-visible copy change (five languages) |
| `vcv-admin-settings-field` | admin settings gains or changes a field |
| `vcv-high-coverage-tests` | adding Go coverage or fixing a Go test |
| `vcv-security-check` | before shipping handler/middleware/config changes |
| `vcv-debug-investigate` | investigating a bug, regression, or flaky test |
| `impeccable` | designing, auditing or polishing the UI (vendored from pbakaus/impeccable, do not edit) |

Follow the skill's verification steps. Keep the skills and this file in sync when workflows drift; see `.claude/skills/README.md` for how to write one.

## Agent habits for this repo

1. Branch off `main` before edits; never commit on `main`. One branch per step.
2. **Query graphify first** when the folders exist (frontend / backend / full) — then read code at the cited paths. Prefer graph + plans over blind multi-package search.
3. Prefer Make targets over ad-hoc `pnpm`/`go` paths when a target exists.
4. Run the verification matrix for the change type before calling the work done.
5. Keep UI strings in `internal/i18n` + frontend `t()` usage in sync (all five languages).
6. Do not reintroduce HTMX or server-side templates.
7. Do not expose secrets in logs, settings examples, or commits; mask admin tokens.
8. When architecture or agent process drifts, update this file (and `app/README.md` for deep detail) on a docs branch.
9. Honor intentional non-goals (public inventory APIs, in-memory admin sessions) unless the user reopens them.
10. After large structural changes, rebuild the affected graphify layer (and full if cross-stack) when practical — do not leave the graph permanently stale for the next agent.
