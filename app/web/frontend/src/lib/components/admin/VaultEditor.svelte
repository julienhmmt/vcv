<script lang="ts">
  import ChevronDown from '@lucide/svelte/icons/chevron-down'
  import CircleAlert from '@lucide/svelte/icons/circle-alert'
  import CircleCheck from '@lucide/svelte/icons/circle-check'
  import CircleDashed from '@lucide/svelte/icons/circle-dashed'
  import CircleSlash from '@lucide/svelte/icons/circle-slash'
  import Trash from '@lucide/svelte/icons/trash-2'
  import { untrack, type Component } from 'svelte'
  import { getI18n } from '$lib/stores/i18n.svelte'
  import { Button } from '$lib/components/ui/button'
  import { Input } from '$lib/components/ui/input'
  import { Label } from '$lib/components/ui/label'
  import ListInput from './ListInput.svelte'
  import ToggleSwitch from './ToggleSwitch.svelte'
  import type { AdminVaultStatus, VaultInstance } from '$lib/types'
  import type { VaultIssues } from '$lib/utils/admin-validation'

  interface Props {
    vault: VaultInstance
    /** The same vault as last saved; absent for one that was just added. */
    saved?: VaultInstance
    status?: AdminVaultStatus
    issues?: VaultIssues
    onChange: (next: VaultInstance) => void
    onRemove: () => void
  }

  const { vault, saved, status, issues, onChange, onRemove }: Props = $props()
  const i18n = getI18n()
  const uid = $props.id()

  // Stored vaults start as one scannable row; a new one opens because it has fields to fill in.
  let expanded = $state(untrack(() => vault.original_id === undefined))
  // The real token is never sent to the browser (the backend masks it), so the
  // field starts empty and only forwards a value the admin actually types.
  let tokenInput = $state(untrack(() => vault.token ?? ''))

  // After a save the server returns a masked (empty) token; reset the input
  // so the password field doesn't show stale typed text.
  $effect(() => {
    if (!vault.token) tokenInput = ''
  })

  const CONNECTION_FIELDS = ['address', 'tls_server_name', 'tls_ca_cert', 'tls_ca_cert_base64', 'tls_ca_path'] as const
  // Changing any connection setting needs the token entered again.
  const connectionChanged = $derived.by(() => {
    if (!saved) return false
    const before = saved
    return (
      Boolean(vault.tls_insecure) !== Boolean(before.tls_insecure) ||
      CONNECTION_FIELDS.some((field) => (vault[field] ?? '').trim() !== (before[field] ?? '').trim())
    )
  })

  function update<K extends keyof VaultInstance>(field: K, value: VaultInstance[K]): void {
    onChange({ ...vault, [field]: value })
  }

  function updateMounts(mounts: string[]): void {
    onChange({
      ...vault,
      pki_mounts: mounts,
      pki_mount: mounts[0] ?? vault.pki_mount ?? 'pki',
    })
  }

  const enabled = $derived(vault.enabled !== false)

  type StatusKind = 'connected' | 'disconnected' | 'disabled' | 'unknown'

  const kind = $derived.by((): StatusKind => {
    if (!enabled) return 'disabled'
    if (!status?.enabled) return 'unknown'
    return status.connected ? 'connected' : 'disconnected'
  })

  const statusLabels = $derived<Record<StatusKind, string>>({
    connected: i18n.t('adminVaultConnected', 'Connected'),
    disconnected: i18n.t('adminVaultDisconnected', 'Disconnected'),
    disabled: i18n.t('adminVaultDisabled', 'Disabled'),
    unknown: i18n.t('adminVaultUnknown', 'Unknown'),
  })

  const statusIcons: Record<StatusKind, Component> = {
    connected: CircleCheck,
    disconnected: CircleAlert,
    disabled: CircleSlash,
    unknown: CircleDashed,
  }

  const StatusIcon = $derived(statusIcons[kind])
  const vaultLabel = $derived(vault.display_name || vault.id || i18n.t('adminVaultNew', 'New vault'))
  const mounts = $derived(vault.pki_mounts ?? [])
</script>

<div class="ve-item">
  <div class="ve-summary">
    <button
      type="button"
      class="ve-summary-main"
      aria-expanded={expanded}
      aria-controls="ve-body-{uid}"
      onclick={() => (expanded = !expanded)}
    >
      <ChevronDown class="ve-chevron {expanded ? 've-chevron--open' : ''}" aria-hidden="true" />
      <span class="ve-summary-info">
        <span class="ve-summary-id">{vaultLabel}</span>
        {#if vault.address}<span class="ve-summary-addr">{vault.address}</span>{/if}
      </span>
      {#if mounts.length > 0}
        <span class="ve-summary-mounts" title={mounts.join(', ')}>{mounts.join(', ')}</span>
      {/if}
    </button>
    <span class="ve-status ve-status--{kind}">
      <StatusIcon class="h-4 w-4" aria-hidden="true" />
      {statusLabels[kind]}
    </span>
    <ToggleSwitch
      name="ve-enabled-{uid}"
      label="{i18n.t('adminVaultEnabled', 'Enabled')}: {vaultLabel}"
      checked={enabled}
      onCheckedChange={(checked) => update('enabled', checked)}
    />
  </div>

  {#if issues && !expanded}
    <button type="button" class="adm-error ve-collapsed-error" onclick={() => (expanded = true)}>
      {i18n.t('adminFixErrors', 'Fix {count} highlighted fields to save.', { count: String(Object.keys(issues).length) })}
    </button>
  {/if}

  {#if expanded}
    <div class="ve-body" id="ve-body-{uid}">
      <div class="ve-grid">
        <div class="adm-field">
          <Label class="adm-label" for="ve-name-{uid}">{i18n.t('adminVaultDisplayName', 'Display name')}</Label>
          <Input
            id="ve-name-{uid}"
            type="text"
            value={vault.display_name ?? ''}
            oninput={(event) => update('display_name', (event.target as HTMLInputElement).value)}
          />
        </div>
        <div class="adm-field">
          <Label class="adm-label" for="ve-id-{uid}">{i18n.t('adminVaultID', 'ID')}</Label>
          <Input
            id="ve-id-{uid}"
            type="text"
            autocapitalize="off"
            spellcheck={false}
            value={vault.id}
            aria-invalid={Boolean(issues?.id)}
            aria-describedby={issues?.id ? `ve-id-error-${uid}` : undefined}
            oninput={(event) => update('id', (event.target as HTMLInputElement).value)}
          />
          {#if issues?.id}
            <p id="ve-id-error-{uid}" class="adm-error" role="alert">
              {issues.id === 'idDuplicate'
                ? i18n.t('adminErrVaultIDDuplicate', 'Another vault already uses this ID.')
                : i18n.t('adminErrVaultIDRequired', 'ID is required.')}
            </p>
          {/if}
        </div>

        <div class="adm-field">
          <Label class="adm-label" for="ve-addr-{uid}">{i18n.t('adminVaultAddress', 'Address')}</Label>
          <Input
            id="ve-addr-{uid}"
            type="text"
            inputmode="url"
            autocapitalize="off"
            spellcheck={false}
            value={vault.address}
            aria-invalid={Boolean(issues?.address)}
            aria-describedby={issues?.address ? `ve-addr-error-${uid}` : undefined}
            placeholder="https://vault.example.com"
            oninput={(event) => update('address', (event.target as HTMLInputElement).value)}
          />
          {#if issues?.address}
            <p id="ve-addr-error-{uid}" class="adm-error" role="alert">{i18n.t('adminErrVaultAddress', 'Enter a full http(s) address.')}</p>
          {/if}
        </div>
        <div class="adm-field">
          <Label class="adm-label" for="ve-token-{uid}">{i18n.t('adminVaultToken', 'Token')}</Label>
          <Input
            id="ve-token-{uid}"
            type="password"
            autocomplete="new-password"
            value={tokenInput}
            aria-invalid={Boolean(issues?.token)}
            aria-describedby="ve-token-hint-{uid}"
            oninput={(event) => {
              tokenInput = (event.target as HTMLInputElement).value
              update('token', tokenInput)
            }}
          />
          {#if issues?.token}
            <p id="ve-token-hint-{uid}" class="adm-error" role="alert">{i18n.t('adminErrVaultTokenRequired', 'A token is required for a new vault.')}</p>
          {:else if connectionChanged && !tokenInput}
            <p id="ve-token-hint-{uid}" class="adm-hint adm-hint--warn" role="status">{i18n.t('adminTokenRequiredOnAddressChange', 'Enter the token again when you change the address or TLS settings.')}</p>
          {:else if saved}
            <p id="ve-token-hint-{uid}" class="adm-hint">{i18n.t('adminVaultTokenHint', 'Leave blank to keep the stored token.')}</p>
          {/if}
        </div>

        <div class="adm-field ve-full">
          <Label class="adm-label" for="ve-mounts-{uid}">{i18n.t('adminVaultPKIMounts', 'PKI mounts')}</Label>
          <ListInput
            id="ve-mounts-{uid}"
            values={mounts}
            placeholder="pki, pki_int"
            aria-describedby="ve-mounts-hint-{uid}"
            onChange={updateMounts}
          />
          <p id="ve-mounts-hint-{uid}" class="adm-hint">{i18n.t('adminVaultPKIMountsHint', 'Comma-separated. First mount is the default.')}</p>
        </div>
      </div>

      <details class="ve-tls">
        <summary class="ve-tls-summary">
          <ChevronDown class="ve-chevron" aria-hidden="true" />
          {i18n.t('adminVaultTLSOptions', 'TLS options')}
        </summary>
        <div class="ve-tls-body">
          <p class="adm-hint">{i18n.t('adminVaultTLSTip', 'Provide the CA as base64 or as a file or directory path. Base64 takes precedence.')}</p>
          <div class="ve-grid">
            <div class="adm-field ve-full">
              <Label class="adm-label" for="ve-tls-ca-b64-{uid}">{i18n.t('adminVaultTLSCABase64', 'CA cert (base64)')}</Label>
              <Input
                id="ve-tls-ca-b64-{uid}"
                class="font-mono"
                type="text"
                spellcheck={false}
                value={vault.tls_ca_cert_base64 ?? ''}
                oninput={(event) => update('tls_ca_cert_base64', (event.target as HTMLInputElement).value)}
              />
            </div>
            <div class="adm-field">
              <Label class="adm-label" for="ve-tls-ca-{uid}">{i18n.t('adminVaultTLSCAFile', 'CA cert file path')}</Label>
              <Input
                id="ve-tls-ca-{uid}"
                type="text"
                spellcheck={false}
                value={vault.tls_ca_cert ?? ''}
                oninput={(event) => update('tls_ca_cert', (event.target as HTMLInputElement).value)}
              />
            </div>
            <div class="adm-field">
              <Label class="adm-label" for="ve-tls-capath-{uid}">{i18n.t('adminVaultTLSCAPath', 'CA directory path')}</Label>
              <Input
                id="ve-tls-capath-{uid}"
                type="text"
                spellcheck={false}
                value={vault.tls_ca_path ?? ''}
                oninput={(event) => update('tls_ca_path', (event.target as HTMLInputElement).value)}
              />
            </div>
            <div class="adm-field">
              <Label class="adm-label" for="ve-tls-sni-{uid}">{i18n.t('adminVaultTLSServerName', 'SNI server name')}</Label>
              <Input
                id="ve-tls-sni-{uid}"
                type="text"
                spellcheck={false}
                value={vault.tls_server_name ?? ''}
                oninput={(event) => update('tls_server_name', (event.target as HTMLInputElement).value)}
              />
            </div>
          </div>
          <label class="ve-insecure">
            <ToggleSwitch
              name="ve-tls-insecure-{uid}"
              checked={vault.tls_insecure ?? false}
              onCheckedChange={(checked) => update('tls_insecure', checked)}
            />
            <span>{i18n.t('adminVaultTLSInsecure', 'Skip TLS verification')}</span>
          </label>
          {#if vault.tls_insecure}
            <p class="adm-hint adm-hint--warn" role="status">{i18n.t('adminVaultTLSInsecureWarn', 'The vault certificate is not checked. Use this in development only.')}</p>
          {/if}
        </div>
      </details>

      <div class="ve-footer">
        <Button type="button" variant="destructive" size="sm" aria-label="{i18n.t('adminVaultRemove', 'Remove vault')}: {vaultLabel}" onclick={onRemove}>
          <Trash aria-hidden="true" />
          {i18n.t('adminVaultRemove', 'Remove vault')}
        </Button>
      </div>
    </div>
  {/if}
</div>

<style>
  .ve-item + :global(.ve-item) {
    border-top: 1px solid var(--vcv-color-border);
  }

  .ve-summary {
    display: flex;
    align-items: center;
    gap: 1rem;
    padding-right: 1.25rem;
    transition: background-color 0.15s ease-out;
  }

  .ve-summary:hover {
    background: var(--vcv-color-surface-muted);
  }

  .ve-summary-main {
    display: flex;
    flex: 1;
    align-items: center;
    gap: 0.75rem;
    min-width: 0;
    padding: 0.875rem 0 0.875rem 1.25rem;
    border: 0;
    background: none;
    color: inherit;
    font: inherit;
    text-align: left;
    cursor: pointer;
  }

  .ve-summary-main:focus-visible {
    outline-offset: -2px;
  }

  .ve-item :global(.ve-chevron) {
    width: 1rem;
    height: 1rem;
    flex-shrink: 0;
    color: var(--vcv-color-muted);
    transform: rotate(-90deg);
    transition: transform 0.18s ease-out;
  }

  .ve-item :global(.ve-chevron--open),
  .ve-tls[open] > .ve-tls-summary :global(.ve-chevron) {
    transform: none;
  }

  .ve-summary-info {
    display: flex;
    flex: 1 1 14rem;
    flex-direction: column;
    min-width: 0;
  }

  .ve-summary-id {
    font-size: 0.875rem;
    font-weight: 600;
    color: var(--vcv-color-text-strong);
  }

  .ve-summary-id,
  .ve-summary-addr,
  .ve-summary-mounts {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .ve-summary-addr,
  .ve-summary-mounts {
    font-size: 0.8125rem;
    color: var(--vcv-color-muted);
  }

  .ve-summary-mounts {
    flex: 0 0 14rem;
  }

  /* Healthy stays quiet; only a broken connection gets a filled badge. */
  .ve-status {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: flex-end;
    gap: 0.375rem;
    min-width: 7.25rem;
    font-size: 0.8125rem;
    font-weight: 500;
    color: var(--vcv-color-muted);
  }

  .ve-status--connected :global(svg) {
    color: var(--vcv-status-valid-text);
  }

  .ve-status--disconnected {
    padding: 0.125rem 0.5rem;
    border: 1px solid var(--vcv-color-danger-border);
    border-radius: var(--vcv-radius-md);
    background: var(--vcv-color-danger-surface-soft);
    color: var(--vcv-color-danger-text);
  }

  .ve-collapsed-error {
    display: block;
    width: 100%;
    padding: 0 1.25rem 0.75rem 3rem;
    border: 0;
    background: none;
    text-align: left;
    cursor: pointer;
  }

  .ve-collapsed-error:hover {
    text-decoration: underline;
    text-underline-offset: 2px;
  }

  .ve-body {
    display: flex;
    flex-direction: column;
    gap: 1.25rem;
    padding: 0.5rem 1.25rem 1.25rem 3rem;
  }

  .ve-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 1rem 1.25rem;
    align-items: start;
  }

  .ve-full {
    grid-column: 1 / -1;
  }

  .ve-tls-summary {
    display: inline-flex;
    align-items: center;
    gap: 0.375rem;
    min-height: 1.75rem;
    margin-left: -0.25rem;
    padding-right: 0.5rem;
    border-radius: var(--vcv-radius-sm);
    font-size: 0.8125rem;
    font-weight: 500;
    color: var(--vcv-color-text);
    list-style: none;
    cursor: pointer;
  }

  .ve-tls-summary::-webkit-details-marker {
    display: none;
  }

  .ve-tls-summary:hover {
    color: var(--vcv-color-text-strong);
  }

  .ve-tls-body {
    display: flex;
    flex-direction: column;
    gap: 1rem;
    padding-top: 0.75rem;
  }

  .ve-insecure {
    display: inline-flex;
    align-items: center;
    align-self: flex-start;
    gap: 0.625rem;
    font-size: 0.8125rem;
    color: var(--vcv-color-text);
    cursor: pointer;
  }

  .ve-footer {
    display: flex;
    justify-content: flex-end;
  }

  @media (width <= 900px) {
    .ve-summary-mounts {
      display: none;
    }
  }

  @media (width <= 640px) {
    .ve-summary {
      flex-wrap: wrap;
      gap: 0 1rem;
      padding: 0 1rem 0.75rem 2.75rem;
    }

    .ve-summary-main {
      flex-basis: 100%;
      margin-left: -1.75rem;
      padding: 0.75rem 0 0.5rem;
    }

    .ve-status {
      min-width: 0;
      margin-right: auto;
    }

    .ve-body {
      padding: 0.5rem 1rem 1rem;
    }

    .ve-collapsed-error {
      padding: 0 1rem 0.75rem 2.75rem;
    }

    .ve-grid {
      grid-template-columns: minmax(0, 1fr);
    }
  }
</style>
