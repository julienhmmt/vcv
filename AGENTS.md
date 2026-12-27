# VaultCertsViewer

A Go binary embeds a Svelte 5 SPA for read-only Vault and OpenBao PKI inventory.
Keep these rules and the linked guides current. Read only the sections relevant to the task.

For VCV Obsidian notes use `.claude/skills/obsidian-vault/SKILL.md`. Read only the relevant project checklist, even when automatic skill listing is off.

## Before editing

- Branch from main before editing. One logical change per branch. Never commit on main, push without a request or rewrite shared history. Check the [Git workflow](docs/agents/workflow.md#git-workflow-mandatory) before committing.
- For nontrivial work, query the matching [Graphify layer](docs/agents/graphify.md) before broad searches when present. Use graphify-frontend for UI, graphify-backend for Go and graphify-full across HTTP. Read the layer report, check active plans in `plans/README.md` if present and verify findings in source. Rebuild affected graphs after structural changes. Keep graphs local.
- Pick the matching [project skill](docs/agents/workflow.md#app-skills) in `.claude/skills/` for API, UI, copy, admin settings, Go tests, security or debugging. Follow its checks.

## Implementation

- Read [architecture and conventions](docs/agents/implementation.md) for the layer being changed. JSON API only, via `src/lib/api.ts`. No HTMX, server templates or SvelteKit migration. Use pnpm only in `app/web/frontend/`. Never edit embedded `app/web/dist` manually.
- Translate UI copy through `t()` and `internal/i18n` in all five languages. Use config thresholds, encode composite IDs and handle partial vault errors.
- Check [invariants and security](docs/agents/security.md) before changing contracts, handlers, config or middleware. Keep inventory and metrics public on private networks. Admin APIs require sessions. Preserve CSRF, rate and body limits. Mask tokens, preserve blank or masked updates, sanitize public errors and never expose secrets or fetch private keys.
- Prefer Make targets. See [commands, config and CI](docs/agents/operations.md) for local stacks, proxies and releases. Run the [verification matrix](docs/agents/workflow.md#verification-matrix) for the change before reporting success.
