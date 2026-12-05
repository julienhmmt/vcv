<script lang="ts">
  import { onMount, untrack } from 'svelte'
  import ShieldCheck from '@lucide/svelte/icons/shield-check'
  import BookOpen from '@lucide/svelte/icons/book-open'
  import RefreshCw from '@lucide/svelte/icons/refresh-cw'
  import LogOut from '@lucide/svelte/icons/log-out'
  import Clock from '@lucide/svelte/icons/clock'
  import Activity from '@lucide/svelte/icons/activity'
  import Globe from '@lucide/svelte/icons/globe'
  import Bell from '@lucide/svelte/icons/bell'
  import Server from '@lucide/svelte/icons/server'
  import { Button } from '$lib/components/ui/button'
  import { Input } from '$lib/components/ui/input'
  import { Label } from '$lib/components/ui/label'
  import VaultEditor from './VaultEditor.svelte'
  import AdminDocsModal from './AdminDocsModal.svelte'
  import ToggleSwitch from './ToggleSwitch.svelte'
  import { getI18n } from '$lib/stores/i18n.svelte'
  import { validateAdminSettings } from '$lib/utils/admin-validation'
  import type { AdminVaultStatus, SettingsFile, VaultInstance, WebhookTarget } from '$lib/types'

  interface Props {
    settings: SettingsFile
    statuses: AdminVaultStatus[]
    loading: boolean
    error: string | null
    successMessage: string | null
    restartRequired?: boolean
    onSave: (next: SettingsFile) => void
    onAddVault: () => Promise<VaultInstance | null>
    onInvalidateCache: () => void
    onLogout: () => void
    /** Called when the admin edits after feedback was shown, so stale messages clear. */
    onEdit?: () => void
  }

  const {
    settings,
    statuses,
    loading,
    error,
    successMessage,
    restartRequired = false,
    onSave,
    onAddVault,
    onInvalidateCache,
    onLogout,
    onEdit,
  }: Props = $props()

  const i18n = getI18n()

  let working = $state<SettingsFile>(untrack(() => $state.snapshot(settings)))
  let lastSyncedRef: SettingsFile | null = null
  // The server always returns a masked (empty) webhook URL, same as vault tokens.
  // Track the input separately so a successful save doesn't leave a stale value.
  let webhookInput = $state(untrack(() => settings.notifications?.webhook_url ?? ''))
  // Routed webhooks, one editable row each. Server-masked URLs arrive blank;
  // a blank URL on save preserves the stored one at original_index (backend).
  interface WebhookRow {
    url: string
    warning: boolean
    critical: boolean
    originalIndex?: number
  }
  function toRow(target: WebhookTarget): WebhookRow {
    const levels = target.levels ?? []
    return {
      url: target.url ?? '',
      warning: levels.length === 0 || levels.includes('warning'),
      critical: levels.length === 0 || levels.includes('critical'),
      originalIndex: target.original_index,
    }
  }
  function toTarget(row: WebhookRow): WebhookTarget {
    const levels: string[] = []
    if (row.warning) levels.push('warning')
    if (row.critical) levels.push('critical')
    // Both on or both off means all tiers (server treats empty as all).
    return {
      url: row.url,
      ...(levels.length === 2 || levels.length === 0 ? {} : { levels }),
      ...(row.originalIndex === undefined ? {} : { original_index: row.originalIndex }),
    }
  }
  let webhookRows = $state<WebhookRow[]>(untrack(() => (settings.notifications?.webhooks ?? []).map(toRow)))

  // Serialized copy of `working` as last loaded or saved; any difference means unsaved edits.
  let baseline = untrack(() => JSON.stringify(working))
  const dirty = $derived(JSON.stringify(working) !== baseline)
  // A vault removed since the last load; the inline Undo notice restores it.
  let removedVault = $state<{ vault: VaultInstance; index: number } | null>(null)

  function loadFrom(source: SettingsFile): void {
    working = $state.snapshot(source)
    webhookInput = source.notifications?.webhook_url ?? ''
    webhookRows = (source.notifications?.webhooks ?? []).map(toRow)
    removedVault = null
    baseline = JSON.stringify(working)
  }

  $effect(() => {
    if (settings !== lastSyncedRef) {
      lastSyncedRef = settings
      loadFrom(settings)
    }
  })

  function discard(): void {
    loadFrom(settings)
  }

  const statusById = $derived.by(() => {
    // eslint-disable-next-line svelte/prefer-svelte-reactivity -- local to this derivation, rebuilt on each run
    const map = new Map<string, AdminVaultStatus>()
    for (const status of statuses) map.set(status.id, status)
    return map
  })

  function updateVault(index: number, next: VaultInstance): void {
    const vaults = [...working.vaults]
    vaults[index] = next
    working = { ...working, vaults }
  }

  // Add and remove edit only the unsaved working copy; Save persists the list.
  async function addVault(): Promise<void> {
    if (addingVault) return
    addingVault = true
    try {
      const vault = await onAddVault()
      if (vault) working = { ...working, vaults: [...working.vaults, vault] }
    } finally {
      addingVault = false
    }
  }

  function removeVault(index: number): void {
    removedVault = { vault: working.vaults[index], index }
    working = { ...working, vaults: working.vaults.filter((_, i) => i !== index) }
  }

  function undoRemoveVault(): void {
    if (!removedVault) return
    const vaults = [...working.vaults]
    vaults.splice(Math.min(removedVault.index, vaults.length), 0, removedVault.vault)
    working = { ...working, vaults }
    removedVault = null
  }

  const corsText = $derived((working.cors.allowed_origins ?? []).join(', '))

  function updateWebhookURL(value: string): void {
    webhookInput = value
    working = { ...working, notifications: { ...working.notifications, webhook_url: value } }
  }

  function syncWebhookRows(rows: WebhookRow[]): void {
    webhookRows = rows
    working = { ...working, notifications: { ...working.notifications, webhooks: rows.map(toTarget) } }
  }

  function addWebhookRow(): void {
    syncWebhookRows([...webhookRows, { url: '', warning: true, critical: true }])
  }

  function updateWebhookRow(index: number, patch: Partial<WebhookRow>): void {
    syncWebhookRows(webhookRows.map((row, i) => (i === index ? { ...row, ...patch } : row)))
  }

  function removeWebhookRow(index: number): void {
    syncWebhookRows(webhookRows.filter((_, i) => i !== index))
  }

  function updateCors(value: string): void {
    working = {
      ...working,
      cors: {
        ...working.cors,
        allowed_origins: value
          .split(',')
          .map((part) => part.trim())
          .filter(Boolean),
      },
    }
  }

  function updateThreshold(field: 'critical' | 'warning', value: number): void {
    if (Number.isNaN(value)) return
    working = {
      ...working,
      certificates: {
        ...working.certificates,
        expiration_thresholds: { ...working.certificates.expiration_thresholds, [field]: value },
      },
    }
  }

  function updateMetric(field: 'per_certificate' | 'enhanced_metrics', value: boolean): void {
    working = { ...working, metrics: { ...working.metrics, [field]: value } }
  }

  const issues = $derived(
    validateAdminSettings(
      working,
      webhookInput,
      webhookRows.map((row) => ({ url: row.url, originalIndex: row.originalIndex })),
    ),
  )
  const canSave = $derived(!loading && issues.count === 0)

  // Feedback describes the last action; drop it once the admin starts a new edit.
  $effect(() => {
    if (dirty) untrack(() => onEdit?.())
  })

  // Browsers show their own leave-page prompt while edits are unsaved.
  function onBeforeUnload(event: BeforeUnloadEvent): void {
    if (dirty) event.preventDefault()
  }

  let addingVault = false

  function submit(event: SubmitEvent): void {
    event.preventDefault()
    if (canSave) onSave(working)
  }

  function onWindowKeydown(event: KeyboardEvent): void {
    if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 's') {
      event.preventDefault()
      if (dirty && canSave) onSave(working)
    }
  }

  let docsOpen = $state(false)

  function openDocs(): void {
    docsOpen = true
  }

  let activeSection = $state('thresholds')

  onMount(() => {
    if (typeof IntersectionObserver === 'undefined') return
    const sections = Array.from(document.querySelectorAll<HTMLElement>('.adm-section'))
    const observer = new IntersectionObserver(
      (entries) => {
        const visible = entries.filter((entry) => entry.isIntersecting)
        if (visible.length > 0) activeSection = visible[0].target.id
      },
      { rootMargin: '-20% 0px -70% 0px' },
    )
    sections.forEach((section) => observer.observe(section))
    return () => observer.disconnect()
  })

  const navItems = $derived([
    { id: 'thresholds', label: i18n.t('adminNavThresholds', 'Thresholds'), icon: Clock },
    { id: 'metrics', label: i18n.t('adminNavMetrics', 'Metrics'), icon: Activity },
    { id: 'cors', label: i18n.t('adminNavCors', 'CORS'), icon: Globe },
    { id: 'notifications', label: i18n.t('adminNavNotifications', 'Notifications'), icon: Bell },
    { id: 'vaults', label: i18n.t('adminNavVaults', 'Vaults'), icon: Server },
  ])
</script>

<svelte:window onkeydown={onWindowKeydown} onbeforeunload={onBeforeUnload} />

<div class="adm-layout">
  <!-- Top bar -->
  <header class="adm-topbar">
    <div class="vcv-header-bar adm-topbar-bar">
      <div class="vcv-header-brand">
        <span class="vcv-brand-mark" aria-hidden="true">
          <ShieldCheck class="h-5 w-5" />
        </span>
        <div class="vcv-brand-text">
          <h1 class="vcv-title">VCV Admin</h1>
          <p class="vcv-title-subtitle">{i18n.t('adminTitle', 'Settings')}</p>
        </div>
      </div>
      <nav class="vcv-header-actions">
        <a href="/" class="adm-action-link">{i18n.t('adminBackToVCV', 'Back to VCV')}</a>
        <button type="button" class="vcv-button vcv-button-icon" title={i18n.t('adminDocsTitle', 'Documentation')} aria-label={i18n.t('adminDocsTitle', 'Documentation')} onclick={openDocs}>
          <BookOpen class="h-4 w-4" />
        </button>
        <button type="button" class="vcv-button vcv-button-icon" title={i18n.t('adminInvalidateCache', 'Flush cache')} aria-label={i18n.t('adminInvalidateCache', 'Flush cache')} onclick={onInvalidateCache}>
          <RefreshCw class="h-4 w-4" />
        </button>
        <span class="adm-actions-sep" aria-hidden="true"></span>
        <button type="button" class="vcv-button vcv-button-icon" title={i18n.t('adminLogout', 'Sign out')} aria-label={i18n.t('adminLogout', 'Sign out')} onclick={onLogout}>
          <LogOut class="h-4 w-4" />
        </button>
      </nav>
    </div>
  </header>

  <!-- Body: nav + content -->
  <div class="adm-body">
    <!-- Sticky left nav -->
    <aside class="adm-sidenav">
      {#each navItems as item (item.id)}
        {@const Icon = item.icon}
        <a href="#{item.id}" class="adm-sidenav-item" aria-current={activeSection === item.id ? 'location' : undefined}>
          <Icon class="h-3.5 w-3.5" aria-hidden="true" />
          {item.label}
        </a>
      {/each}
    </aside>

    <!-- Scrollable settings form -->
    <form class="adm-content" onsubmit={submit}>

      <!-- Section: Thresholds -->
      <section class="adm-section" id="thresholds">
        <div class="adm-section-head">
          <h2 class="adm-section-title"><Clock class="h-3.5 w-3.5" aria-hidden="true" />{i18n.t('adminThresholdsTitle', 'Expiration thresholds')}</h2>
          <p class="adm-section-hint">{i18n.t('adminThresholdsHint', 'Days before a certificate is flagged.')}</p>
        </div>
        <div class="adm-grid adm-grid--2">
          <div class="adm-field">
            <Label class="adm-label">{i18n.t('adminCriticalThreshold', 'Critical (days)')}</Label>
            <Input
              type="number"
              min="1"
              max="3650"
              aria-invalid={issues.threshold !== null}
              aria-describedby={issues.threshold ? 'adm-threshold-error' : undefined}
              value={working.certificates.expiration_thresholds.critical}
              oninput={(event) => updateThreshold('critical', Number((event.target as HTMLInputElement).value))}
            />
          </div>
          <div class="adm-field">
            <Label class="adm-label">{i18n.t('adminWarningThreshold', 'Warning (days)')}</Label>
            <Input
              type="number"
              min="1"
              max="3650"
              aria-invalid={issues.threshold !== null}
              aria-describedby={issues.threshold ? 'adm-threshold-error' : undefined}
              value={working.certificates.expiration_thresholds.warning}
              oninput={(event) => updateThreshold('warning', Number((event.target as HTMLInputElement).value))}
            />
          </div>
        </div>
        {#if issues.threshold}
          <p id="adm-threshold-error" class="adm-field-error" role="alert">
            {issues.threshold === 'order'
              ? i18n.t('adminThresholdOrder', 'Critical must be lower than warning.')
              : i18n.t('adminErrThresholdRange', 'Enter a whole number of days, 0 or more.')}
          </p>
        {/if}
      </section>

      <hr class="adm-divider" />

      <!-- Section: Metrics -->
      <section class="adm-section" id="metrics">
        <div class="adm-section-head">
          <h2 class="adm-section-title"><Activity class="h-3.5 w-3.5" aria-hidden="true" />{i18n.t('adminMetrics', 'Metrics')}</h2>
          <p class="adm-section-hint">{i18n.t('adminMetricsHint', 'Prometheus scrape configuration.')}</p>
        </div>
        <div class="adm-toggles">
          <label class="adm-toggle">
            <ToggleSwitch
              name="metrics_per_certificate"
              checked={working.metrics.per_certificate ?? false}
              onCheckedChange={(checked) => updateMetric('per_certificate', checked)}
            />
            <div class="adm-toggle-body">
              <span class="adm-toggle-label">{i18n.t('adminMetricsPerCertificate', 'Per-certificate metrics')}</span>
              <span class="adm-toggle-desc">{i18n.t('adminMetricsPerCertificateDesc', 'High cardinality. Enable only if Prometheus is configured for it.')}</span>
            </div>
          </label>
          <label class="adm-toggle">
            <ToggleSwitch
              name="metrics_enhanced"
              checked={working.metrics.enhanced_metrics ?? true}
              onCheckedChange={(checked) => updateMetric('enhanced_metrics', checked)}
            />
            <div class="adm-toggle-body">
              <span class="adm-toggle-label">{i18n.t('adminMetricsEnhanced', 'Enhanced metrics')}</span>
              <span class="adm-toggle-desc">{i18n.t('adminMetricsEnhancedDesc', 'Additional gauges and histograms beyond the base set.')}</span>
            </div>
          </label>
        </div>
      </section>

      <hr class="adm-divider" />

      <!-- Section: CORS -->
      <section class="adm-section" id="cors">
        <div class="adm-section-head">
          <h2 class="adm-section-title" id="adm-cors-title"><Globe class="h-3.5 w-3.5" aria-hidden="true" />{i18n.t('adminCORSOrigins', 'CORS origins')}</h2>
          <p class="adm-section-hint">{i18n.t('adminCORSOriginsHint', 'Comma-separated list of allowed origins.')}</p>
        </div>
        <div class="adm-field">
          <Input
            aria-labelledby="adm-cors-title"
            value={corsText}
            placeholder="https://app.example.com, https://other.example.com"
            oninput={(event) => updateCors((event.target as HTMLInputElement).value)}
          />
        </div>
      </section>

      <hr class="adm-divider" />

      <!-- Section: Notifications -->
      <section class="adm-section" id="notifications">
        <div class="adm-section-head">
          <h2 class="adm-section-title" id="adm-webhook-title"><Bell class="h-3.5 w-3.5" aria-hidden="true" />{i18n.t('adminWebhookURL', 'Webhook URL')}</h2>
          <p class="adm-section-hint">{i18n.t('adminWebhookURLHint', 'POSTed a JSON alert when a certificate crosses the warning or critical threshold. Leave blank to disable.')}</p>
        </div>
        <div class="adm-field">
          <Input
            aria-labelledby="adm-webhook-title"
            value={webhookInput}
            placeholder={i18n.t('adminWebhookURLPlaceholder', 'Enter a new webhook URL to replace the stored one')}
            aria-invalid={issues.webhookURL}
            aria-describedby={issues.webhookURL ? 'adm-webhook-error' : undefined}
            oninput={(event) => updateWebhookURL((event.target as HTMLInputElement).value)}
          />
          {#if issues.webhookURL}
            <p id="adm-webhook-error" class="adm-field-error" role="alert">{i18n.t('adminErrWebhookURL', 'Enter a full http(s) URL.')}</p>
          {/if}
        </div>
        <div class="adm-subsection">
          <h3 class="adm-subsection-title">{i18n.t('adminRoutedWebhooks', 'Routed webhooks')}</h3>
          <p class="adm-section-hint">{i18n.t('adminRoutedWebhooksHint', 'Extra endpoints, each with its own warning/critical filter. URLs stay masked like the main one; blank keeps the stored URL.')}</p>
          {#each webhookRows as row, index (index)}
            <div class="adm-webhook-row">
              <Input
                value={row.url}
                aria-invalid={issues.webhookRows.includes(index)}
                placeholder={i18n.t('adminRoutedWebhookURLPlaceholder', 'https://hooks.example.com/...')}
                aria-label={i18n.t('adminRoutedWebhookN', 'Routed webhook {n}', { n: String(index + 1) })}
                oninput={(event) => updateWebhookRow(index, { url: (event.target as HTMLInputElement).value })}
              />
              <label class="adm-check">
                <input
                  type="checkbox"
                  checked={row.warning}
                  onchange={(event) => updateWebhookRow(index, { warning: (event.target as HTMLInputElement).checked })}
                />
                {i18n.t('statusLabelWarning', 'Warning')}
              </label>
              <label class="adm-check">
                <input
                  type="checkbox"
                  checked={row.critical}
                  onchange={(event) => updateWebhookRow(index, { critical: (event.target as HTMLInputElement).checked })}
                />
                {i18n.t('statusLabelCritical', 'Critical')}
              </label>
              <Button type="button" variant="ghost" size="sm" onclick={() => removeWebhookRow(index)}>
                {i18n.t('adminRemoveWebhook', 'Remove')}
              </Button>
            </div>
            {#if issues.webhookRows.includes(index)}
              <p class="adm-field-error" role="alert">{i18n.t('adminErrWebhookURL', 'Enter a full http(s) URL.')}</p>
            {/if}
          {/each}
          <Button type="button" variant="outline" size="sm" onclick={addWebhookRow}>
            {i18n.t('adminAddWebhook', '+ Add webhook')}
          </Button>
        </div>
      </section>

      <hr class="adm-divider" />

      <!-- Section: Vaults -->
      <section class="adm-section" id="vaults">
        <div class="adm-section-head">
          <div class="adm-section-head-row">
            <div>
              <h2 class="adm-section-title"><Server class="h-3.5 w-3.5" aria-hidden="true" />{i18n.t('adminVaults', 'Vaults')}</h2>
              <p class="adm-section-hint">{i18n.t('adminVaultsHint', 'Vault and OpenBao instances to read from.')}</p>
            </div>
            <Button type="button" variant="outline" size="sm" onclick={addVault}>
              {i18n.t('adminAddVault', '+ Add vault')}
            </Button>
          </div>
        </div>
        <div class="adm-vault-list">
          {#each working.vaults as vault, index (vault.id || index)}
            <VaultEditor
              {vault}
              status={statusById.get(vault.id)}
              issues={issues.vaults[index]}
              onChange={(next) => updateVault(index, next)}
              onRemove={() => removeVault(index)}
            />
          {/each}
          {#if working.vaults.length === 0}
            <p class="adm-empty">{i18n.t('adminVaultsEmpty', 'No vaults configured.')}</p>
          {/if}
        </div>
      </section>

      <p class="adm-footer-note">{i18n.t('adminRestartNote', '')}</p>

      <!-- Sticky action bar: edits, feedback and Save stay in view together -->
      <div class="adm-actionbar">
        <ul class="adm-status" aria-live="polite">
          {#if error}
            <li class="adm-status-item adm-status-item--error" role="alert">{error}</li>
          {/if}
          {#if issues.count > 0}
            <li class="adm-status-item adm-status-item--error">
              {i18n.t('adminFixErrors', 'Fix {count} highlighted fields to save.', { count: String(issues.count) })}
            </li>
          {/if}
          {#if removedVault}
            <li class="adm-status-item">
              {i18n.t('adminVaultRemoved', 'Removed {name}.', { name: removedVault.vault.display_name || removedVault.vault.id })}
              <button type="button" class="adm-undo" onclick={undoRemoveVault}>{i18n.t('adminUndo', 'Undo')}</button>
            </li>
          {/if}
          {#if dirty}
            <li class="adm-status-item adm-status-item--dirty">{i18n.t('adminUnsavedChanges', 'Unsaved changes')}</li>
          {/if}
          {#if successMessage}
            <li class="adm-status-item adm-status-item--success">{successMessage}</li>
          {/if}
          {#if restartRequired}
            <li class="adm-status-item adm-status-item--warning">{i18n.t('adminRestartRequired', 'Restart vcv to apply these changes')}</li>
          {/if}
        </ul>
        <div class="adm-actionbar-buttons">
          <Button type="button" variant="ghost" disabled={!dirty || loading} onclick={discard}>
            {i18n.t('adminDiscard', 'Discard')}
          </Button>
          <Button type="submit" disabled={!canSave || !dirty}>
            {loading ? i18n.t('adminSaving', 'Saving…') : i18n.t('adminSaveSettings', 'Save settings')}
          </Button>
        </div>
      </div>

    </form>
  </div>
</div>

<AdminDocsModal open={docsOpen} onOpenChange={(open) => (docsOpen = open)} />

<style>
  /* Layout */
  .adm-layout {
    --adm-topbar-h: 3.75rem;
    display: flex;
    flex-direction: column;
    min-height: 100svh;
    background: var(--vcv-color-bg);
    color: var(--vcv-color-text);
  }

  /* Top bar */
  .adm-topbar {
    border-bottom: 1px solid var(--vcv-color-border);
    background: var(--vcv-color-surface);
    flex-shrink: 0;
    position: sticky;
    top: 0;
    z-index: 20;
  }

  .adm-topbar-bar {
    padding: 0.625rem 1.5rem;
    max-width: none;
    min-height: var(--adm-topbar-h);
  }

  .adm-actions-sep {
    width: 1px;
    height: 1.25rem;
    margin: 0 0.25rem;
    background: var(--vcv-color-border-strong);
  }

  .adm-action-link {
    padding: 0.25rem 0.6rem;
    font-size: 0.75rem;
    color: var(--vcv-color-muted);
    text-decoration: none;
    border-radius: var(--vcv-radius-sm);
    background: none;
    border: none;
    cursor: pointer;
    transition: color 0.12s, background 0.12s;
  }

  .adm-action-link:hover {
    color: var(--vcv-color-text);
    background: var(--vcv-color-bg-hover);
  }

  /* Body */
  .adm-body {
    display: flex;
    flex: 1;
    min-height: 0;
  }

  /* Sidenav */
  .adm-sidenav {
    width: 11rem;
    flex-shrink: 0;
    padding: 2rem 1rem 2rem 1.5rem;
    display: flex;
    flex-direction: column;
    gap: 0.125rem;
    position: sticky;
    top: var(--adm-topbar-h);
    height: calc(100svh - var(--adm-topbar-h));
    overflow-y: auto;
    border-right: 1px solid var(--vcv-color-border);
    background: var(--vcv-color-surface);
  }

  .adm-sidenav-item {
    display: block;
    overflow-wrap: anywhere;
    padding: 0.35rem 0.6rem;
    font-size: 0.8125rem;
    color: var(--vcv-color-muted);
    text-decoration: none;
    border-radius: var(--vcv-radius-sm);
    transition: color 0.12s, background 0.12s;
  }

  .adm-sidenav-item:hover {
    color: var(--vcv-color-text);
    background: var(--vcv-color-bg-hover);
  }

  .adm-sidenav-item[aria-current='location'] {
    color: var(--vcv-color-text-strong);
    background: var(--vcv-color-bg-hover);
    font-weight: 600;
  }

  /* Content */
  .adm-content {
    flex: 1;
    padding: 2.5rem 2.5rem 4rem;
    max-width: 48rem;
  }

  /* Section */
  .adm-section {
    display: flex;
    flex-direction: column;
    gap: 1.25rem;
    scroll-margin-top: calc(var(--adm-topbar-h) + 1rem);
  }

  .adm-section-head {
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
  }

  .adm-section-head-row {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 1rem;
  }

  .adm-section-title {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    font-size: 1.125rem;
    font-weight: 600;
    color: var(--vcv-color-text-strong);
    margin: 0;
  }

  .adm-section-title :global(svg) {
    color: var(--vcv-color-muted);
    flex-shrink: 0;
  }

  .adm-section-hint {
    font-size: 0.8125rem;
    color: var(--vcv-color-muted);
    margin: 0;
  }

  .adm-divider {
    border: none;
    border-top: 1px solid var(--vcv-color-border);
    margin: 2rem 0;
  }

  /* Grid */
  .adm-grid {
    display: grid;
    gap: 1rem;
  }

  .adm-grid--2 {
    grid-template-columns: repeat(2, 1fr);
  }

  @media (max-width: 640px) {
    .adm-grid--2 {
      grid-template-columns: 1fr;
    }
  }

  /* Field */
  .adm-field {
    display: flex;
    flex-direction: column;
    gap: 0.375rem;
  }

  /* Routed webhooks */
  .adm-subsection {
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
    margin-top: 1rem;
  }

  .adm-subsection-title {
    font-size: 0.875rem;
    font-weight: 600;
    color: var(--vcv-color-text-strong);
    margin: 0;
  }

  .adm-webhook-row {
    display: grid;
    grid-template-columns: 1fr auto auto auto;
    gap: 0.75rem;
    align-items: center;
  }

  @media (max-width: 640px) {
    .adm-webhook-row {
      grid-template-columns: 1fr;
    }
  }

  .adm-check {
    display: inline-flex;
    align-items: center;
    gap: 0.375rem;
    font-size: 0.875rem;
    white-space: nowrap;
    cursor: pointer;
  }

  :global(.adm-label) {
    font-size: 0.75rem;
    font-weight: 500;
    letter-spacing: 0.03em;
    text-transform: uppercase;
    color: var(--vcv-color-muted);
  }

  /* Toggles */
  .adm-toggles {
    display: flex;
    flex-direction: column;
    gap: 0;
    border: 1px solid var(--vcv-color-border);
    border-radius: var(--vcv-radius-md);
    overflow: hidden;
  }

  .adm-toggle {
    display: flex;
    align-items: flex-start;
    gap: 0.75rem;
    padding: 0.875rem 1rem;
    cursor: pointer;
    transition: background 0.1s;
    border-bottom: 1px solid var(--vcv-color-border);
  }

  .adm-toggle:last-child {
    border-bottom: none;
  }

  .adm-toggle:hover {
    background: var(--vcv-color-bg-hover);
  }

  .adm-toggle :global(.tgl-switch) {
    margin-top: 0.1rem;
    flex-shrink: 0;
  }

  .adm-toggle-body {
    display: flex;
    flex-direction: column;
    gap: 0.1rem;
  }

  .adm-toggle-label {
    font-size: 0.8125rem;
    font-weight: 500;
    color: var(--vcv-color-text);
  }

  .adm-toggle-desc {
    font-size: 0.75rem;
    color: var(--vcv-color-muted);
  }

  /* Vault list */
  .adm-vault-list {
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
  }

  .adm-empty {
    font-size: 0.8125rem;
    color: var(--vcv-color-muted);
    padding: 1.5rem;
    text-align: center;
    border: 1px dashed var(--vcv-color-border);
    border-radius: var(--vcv-radius-md);
    margin: 0;
  }

  /* Footer */
  .adm-footer-note {
    font-size: 0.75rem;
    color: var(--vcv-color-muted);
    margin: 2rem 0 0;
  }

  .adm-field-error {
    font-size: 0.8125rem;
    font-weight: 500;
    color: var(--vcv-status-critical-text);
    margin: 0;
  }

  /* Sticky action bar */
  .adm-actionbar {
    position: sticky;
    bottom: 0;
    z-index: 15;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    margin: 1.5rem -2.5rem -4rem;
    padding: 0.75rem 2.5rem;
    background: var(--vcv-color-surface);
    border-top: 1px solid var(--vcv-color-border);
  }

  .adm-status {
    min-width: 0;
    overflow-wrap: anywhere;
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.25rem 1rem;
    list-style: none;
    margin: 0;
    padding: 0;
    min-height: 1.5rem;
    font-size: 0.8125rem;
  }

  .adm-status-item {
    color: var(--vcv-color-muted);
  }

  .adm-status-item--error {
    color: var(--vcv-status-critical-text);
    font-weight: 500;
  }

  .adm-status-item--warning {
    color: var(--vcv-status-warning-text);
    font-weight: 500;
  }

  .adm-status-item--success {
    color: var(--vcv-status-valid-text);
    font-weight: 500;
  }

  .adm-status-item--dirty {
    color: var(--vcv-color-text-strong);
    font-weight: 500;
  }

  .adm-undo {
    margin-left: 0.5rem;
    padding: 0.25rem 0.5rem;
    background: none;
    border: 0;
    border-radius: var(--vcv-radius-sm);
    color: var(--vcv-status-valid-text);
    font: inherit;
    font-weight: 600;
    text-decoration: underline;
    cursor: pointer;
  }

  .adm-actionbar-buttons {
    display: flex;
    flex-shrink: 0;
    gap: 0.5rem;
  }

  /* Responsive: turn the sidenav into a horizontal scroll bar below md */
  @media (max-width: 768px) {
    .adm-body {
      flex-direction: column;
    }

    .adm-sidenav {
      position: sticky;
      top: var(--adm-topbar-h);
      z-index: 10;
      width: auto;
      height: auto;
      flex-direction: row;
      gap: 0.25rem;
      padding: 0.5rem 1rem;
      overflow-x: auto;
      overflow-y: hidden;
      border-right: none;
      border-bottom: 1px solid var(--vcv-color-border);
    }

    .adm-sidenav-item {
      white-space: nowrap;
      flex-shrink: 0;
    }

    .adm-content {
      padding: 1.5rem 1rem 3rem;
      max-width: none;
    }

    .adm-actionbar {
      margin: 1.5rem -1rem -3rem;
      padding: 0.75rem 1rem;
      flex-wrap: wrap;
    }
  }
</style>
