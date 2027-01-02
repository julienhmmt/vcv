<script lang="ts">
  import { tick, untrack } from 'svelte'
  import ShieldCheck from '@lucide/svelte/icons/shield-check'
  import ArrowLeft from '@lucide/svelte/icons/arrow-left'
  import Plus from '@lucide/svelte/icons/plus'
  import CircleAlert from '@lucide/svelte/icons/circle-alert'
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
  import HeaderSettings from '$lib/components/HeaderSettings.svelte'
  import ListInput from './ListInput.svelte'
  import VaultEditor from './VaultEditor.svelte'
  import WebhookService from './WebhookService.svelte'
  import ToggleSwitch from './ToggleSwitch.svelte'
  import { getI18n } from '$lib/stores/i18n.svelte'
  import { statusIcon } from '$lib/utils/cert-icons'
  import { isHttpURL, validateAdminSettings } from '$lib/utils/admin-validation'
  import type { AdminVaultStatus, SettingsFile, VaultInstance, WebhookFormat, WebhookTarget } from '$lib/types'

  interface Props {
    settings: SettingsFile
    statuses: AdminVaultStatus[]
    loading: boolean
    error: string | null
    successMessage: string | null
    restartRequired?: boolean
    onSave: (next: SettingsFile) => void
    onInvalidateCache: () => void
    onLogout: () => void
    /** Called when the admin edits after feedback was shown, so stale messages clear. */
    onEdit?: () => void
    dark?: boolean
    onToggleTheme?: () => void
    lang?: string
    onLangChange?: (code: string) => void
  }

  const {
    settings,
    statuses,
    loading,
    error,
    successMessage,
    restartRequired = false,
    onSave,
    onInvalidateCache,
    onLogout,
    onEdit,
    dark = false,
    onToggleTheme,
    lang = 'en',
    onLangChange,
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
    format: WebhookFormat
    originalIndex?: number
  }
  function toRow(target: WebhookTarget): WebhookRow {
    const levels = target.levels ?? []
    return {
      url: target.url ?? '',
      warning: levels.length === 0 || levels.includes('warning'),
      critical: levels.length === 0 || levels.includes('critical'),
      format: target.format ?? '',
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
      ...(row.format === '' ? {} : { format: row.format }),
      ...(row.originalIndex === undefined ? {} : { original_index: row.originalIndex }),
    }
  }
  let nextWebhookKey = 0
  let webhookRows = $state<WebhookRow[]>(untrack(() => (settings.notifications?.webhooks ?? []).map(toRow)))
  let webhookKeys = $state<number[]>(untrack(() => webhookRows.map(() => nextWebhookKey++)))

  // Serialized copy of `working` as last loaded or saved; any difference means unsaved edits.
  let baseline = untrack(() => JSON.stringify(working))
  const dirty = $derived(JSON.stringify(working) !== baseline)
  // A vault removed since the last load; the inline Undo notice restores it.
  let removedVault = $state<{ vault: VaultInstance; index: number; key: number } | null>(null)

  // Row identity, parallel to working.vaults. The vault ID can't serve as the
  // each-key: it is editable, so typing in it would remount the row (losing
  // focus), and a duplicate ID would crash the list.
  let nextVaultKey = 0
  let vaultKeys = $state<number[]>(untrack(() => working.vaults.map(() => nextVaultKey++)))
  const savedById = $derived(new Map(settings.vaults.map((vault) => [vault.id, vault])))

  function loadFrom(source: SettingsFile): void {
    // Rows that survive the reload keep their key, so open editors stay open.
    const keyById = new Map(working.vaults.map((vault, index) => [vault.id, vaultKeys[index]]))
    working = $state.snapshot(source)
    vaultKeys = working.vaults.map((vault) => keyById.get(vault.id) ?? nextVaultKey++)
    webhookInput = source.notifications?.webhook_url ?? ''
    webhookRows = (source.notifications?.webhooks ?? []).map(toRow)
    webhookKeys = webhookRows.map(() => nextWebhookKey++)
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
    const vault: VaultInstance = {
      id: '',
      address: '',
      token: '',
      pki_mount: 'pki',
      pki_mounts: ['pki'],
      display_name: '',
      tls_insecure: false,
      enabled: true,
    }
    vaultKeys = [...vaultKeys, nextVaultKey++]
    working = { ...working, vaults: [...working.vaults, vault] }
    // The new row can land below the fold; move there so it is never missed.
    await tick()
    const rows = document.querySelectorAll('.ve-item')
    rows[rows.length - 1]?.querySelector<HTMLInputElement>('.ve-body input')?.focus()
  }

  function removeVault(index: number): void {
    removedVault = { vault: working.vaults[index], index, key: vaultKeys[index] }
    vaultKeys = vaultKeys.filter((_, i) => i !== index)
    working = { ...working, vaults: working.vaults.filter((_, i) => i !== index) }
  }

  function undoRemoveVault(): void {
    if (!removedVault) return
    const vaults = [...working.vaults]
    const at = Math.min(removedVault.index, vaults.length)
    vaults.splice(at, 0, removedVault.vault)
    vaultKeys = vaultKeys.toSpliced(at, 0, removedVault.key)
    working = { ...working, vaults }
    removedVault = null
  }

  function updateWebhookURL(value: string): void {
    webhookInput = value
    working = { ...working, notifications: { ...working.notifications, webhook_url: value } }
  }

  const webhookStored = $derived(settings.notifications?.webhook_url_set === true)
  const webhookRemoved = $derived(webhookStored && working.notifications?.webhook_url_set === false)

  function setWebhookStored(stored: boolean): void {
    working = { ...working, notifications: { ...working.notifications, webhook_url_set: stored } }
  }

  const webhookFormat = $derived(working.notifications?.webhook_format ?? '')

  function updateWebhookFormat(format: WebhookFormat): void {
    working = { ...working, notifications: { ...working.notifications, webhook_format: format } }
  }

  // A blank field stands for the stored URL, when there is one.
  function canTestWebhook(url: string, stored: boolean): boolean {
    return url.trim() === '' ? stored : isHttpURL(url)
  }

  function syncWebhookRows(rows: WebhookRow[]): void {
    webhookRows = rows
    working = { ...working, notifications: { ...working.notifications, webhooks: rows.map(toTarget) } }
  }

  function addWebhookRow(): void {
    webhookKeys = [...webhookKeys, nextWebhookKey++]
    syncWebhookRows([...webhookRows, { url: '', warning: true, critical: true, format: '' }])
  }

  function updateWebhookRow(index: number, patch: Partial<WebhookRow>): void {
    syncWebhookRows(webhookRows.map((row, i) => (i === index ? { ...row, ...patch } : row)))
  }

  function removeWebhookRow(index: number): void {
    webhookKeys = webhookKeys.filter((_, i) => i !== index)
    syncWebhookRows(webhookRows.filter((_, i) => i !== index))
  }

  function updateCors(origins: string[]): void {
    working = { ...working, cors: { ...working.cors, allowed_origins: origins } }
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

  let activeSection = $state('vaults')
  // The last sections are too short to reach the top of the viewport, so a
  // clicked link stays current until the admin scrolls by hand.
  let pinned = false

  function pinSection(id: string): void {
    activeSection = id
    pinned = true
  }

  function unpin(): void {
    pinned = false
  }

  function onScroll(): void {
    if (pinned) return
    const sections = Array.from(document.querySelectorAll<HTMLElement>('.adm-section'))
    if (sections.length === 0) return
    const atBottom = window.innerHeight + window.scrollY >= document.documentElement.scrollHeight - 4
    const line = window.innerHeight * 0.3
    const passed = sections.filter((section) => section.getBoundingClientRect().top <= line)
    const current = atBottom && window.scrollY > 0 ? sections[sections.length - 1] : (passed[passed.length - 1] ?? sections[0])
    activeSection = current.id
  }

  const navItems = $derived([
    { id: 'vaults', label: i18n.t('adminNavVaults', 'Vaults'), icon: Server, invalid: Object.keys(issues.vaults).length > 0 },
    { id: 'thresholds', label: i18n.t('adminNavThresholds', 'Thresholds'), icon: Clock, invalid: issues.threshold !== null },
    { id: 'notifications', label: i18n.t('adminNavNotifications', 'Notifications'), icon: Bell, invalid: issues.webhookURL || issues.webhookRows.length > 0 },
    { id: 'metrics', label: i18n.t('adminNavMetrics', 'Metrics'), icon: Activity, invalid: false },
    { id: 'cors', label: i18n.t('adminNavCors', 'CORS'), icon: Globe, invalid: false },
  ])

  const thresholdRows = $derived([
    { field: 'warning' as const, label: i18n.t('adminWarningThreshold', 'Warning (days)') },
    { field: 'critical' as const, label: i18n.t('adminCriticalThreshold', 'Critical (days)') },
  ])
</script>

<svelte:window onkeydown={onWindowKeydown} onbeforeunload={onBeforeUnload} onscroll={onScroll} onwheel={unpin} ontouchmove={unpin} />

<div class="adm-layout">
  <header class="adm-topbar">
    <div class="adm-topbar-inner">
      <div class="adm-brand">
        <span class="vcv-brand-mark adm-brand-mark" aria-hidden="true">
          <ShieldCheck class="h-4 w-4" />
        </span>
        <h1 class="adm-brand-title">{i18n.t('adminTitle', 'VaultCertsViewer Admin')}</h1>
      </div>
      <nav class="adm-topbar-actions">
        <Button href="/" variant="ghost" aria-label={i18n.t('adminBackToVCV', 'Back to VCV')}>
          <ArrowLeft aria-hidden="true" />
          <span class="adm-action-text">{i18n.t('adminBackToVCV', 'Back to VCV')}</span>
        </Button>
        <Button variant="ghost" aria-label={i18n.t('adminDocsTitle', 'Documentation')} onclick={openDocs}>
          <BookOpen aria-hidden="true" />
          <span class="adm-action-text">{i18n.t('adminDocsTitle', 'Documentation')}</span>
        </Button>
        <Button variant="ghost" aria-label={i18n.t('adminInvalidateCache', 'Flush cache')} onclick={onInvalidateCache}>
          <RefreshCw aria-hidden="true" />
          <span class="adm-action-text">{i18n.t('adminInvalidateCache', 'Flush cache')}</span>
        </Button>
        {#if onToggleTheme && onLangChange}
          <HeaderSettings {dark} {onToggleTheme} {lang} {onLangChange} />
        {/if}
        <Button variant="outline" aria-label={i18n.t('adminLogout', 'Sign out')} onclick={onLogout}>
          <LogOut aria-hidden="true" />
          <span class="adm-action-text">{i18n.t('adminLogout', 'Sign out')}</span>
        </Button>
      </nav>
    </div>
  </header>

  <form class="adm-form" onsubmit={submit}>
    <div class="adm-body">
      <nav class="adm-sidenav" aria-label={i18n.t('adminTitle', 'VaultCertsViewer Admin')}>
        {#each navItems as item (item.id)}
          {const Icon = $derived(item.icon)}
          <a
            href="#{item.id}"
            class="adm-sidenav-item"
            aria-current={activeSection === item.id ? 'location' : undefined}
            onclick={() => pinSection(item.id)}
          >
            <Icon class="h-4 w-4" aria-hidden="true" />
            <span>{item.label}</span>
            {#if item.invalid}<CircleAlert class="h-4 w-4 adm-sidenav-alert" aria-hidden="true" />{/if}
          </a>
        {/each}
      </nav>

      <div class="adm-content">
        <section class="adm-section" id="vaults" aria-labelledby="adm-vaults-title">
          <div class="adm-section-head">
            <div>
              <h2 class="adm-section-title" id="adm-vaults-title">{i18n.t('adminVaults', 'Vaults')}</h2>
              <p class="adm-hint">{i18n.t('adminVaultsHint', 'Vault and OpenBao instances to read certificates from.')}</p>
            </div>
            <Button variant="outline" onclick={addVault}>
              <Plus aria-hidden="true" />
              {i18n.t('adminAddVault', 'Add vault')}
            </Button>
          </div>
          <div class="adm-panel">
            {#each working.vaults as vault, index (vaultKeys[index])}
              <VaultEditor
                {vault}
                saved={vault.original_id === undefined ? undefined : savedById.get(vault.original_id)}
                status={vault.original_id === undefined ? undefined : statusById.get(vault.original_id)}
                issues={issues.vaults[index]}
                onChange={(next) => updateVault(index, next)}
                onRemove={() => removeVault(index)}
              />
            {:else}
              <p class="adm-empty">{i18n.t('adminVaultsEmpty', 'No vaults configured.')}</p>
            {/each}
          </div>
        </section>

        <section class="adm-section" id="thresholds" aria-labelledby="adm-thresholds-title">
          <div class="adm-section-head">
            <div>
              <h2 class="adm-section-title" id="adm-thresholds-title">{i18n.t('adminThresholdsTitle', 'Expiration thresholds')}</h2>
              <p class="adm-hint">{i18n.t('adminThresholdsHint', 'Days before a certificate is flagged.')}</p>
            </div>
          </div>
          <div class="adm-panel">
            {#each thresholdRows as row (row.field)}
              {const Icon = $derived(statusIcon(row.field))}
              <div class="adm-row">
                <Label class="adm-row-label" for="adm-threshold-{row.field}">
                  <Icon class="h-4 w-4 adm-tone-{row.field}" aria-hidden="true" />
                  {row.label}
                </Label>
                <Input
                  id="adm-threshold-{row.field}"
                  class="adm-number"
                  type="number"
                  min="1"
                  max="3650"
                  aria-invalid={issues.threshold !== null}
                  aria-describedby={issues.threshold ? 'adm-threshold-error' : undefined}
                  value={working.certificates.expiration_thresholds[row.field]}
                  oninput={(event) => updateThreshold(row.field, Number((event.target as HTMLInputElement).value))}
                />
              </div>
            {/each}
            {#if issues.threshold}
              <p id="adm-threshold-error" class="adm-error adm-panel-error" role="alert">
                {issues.threshold === 'order'
                  ? i18n.t('adminThresholdOrder', 'Critical must be lower than warning.')
                  : i18n.t('adminErrThresholdRange', 'Enter a whole number of days, 0 or more.')}
              </p>
            {/if}
          </div>
        </section>

        <section class="adm-section" id="notifications" aria-labelledby="adm-notifications-title">
          <div class="adm-section-head">
            <h2 class="adm-section-title" id="adm-notifications-title">{i18n.t('adminNavNotifications', 'Notifications')}</h2>
          </div>
          <div class="adm-panel">
            <div class="adm-row adm-row--wide">
              <div class="adm-row-text">
                <Label class="adm-row-label" for="adm-webhook">{i18n.t('adminWebhookURL', 'Webhook URL')}</Label>
                <p class="adm-hint" id="adm-webhook-hint">{i18n.t('adminWebhookURLHint', 'Receives an alert when a certificate crosses the warning or critical threshold. Leave blank to keep the stored URL.')}</p>
              </div>
              <div class="adm-field">
                <Input
                  id="adm-webhook"
                  value={webhookInput}
                  inputmode="url"
                  autocapitalize="off"
                  spellcheck={false}
                  placeholder={i18n.t('adminWebhookURLPlaceholder', 'New webhook URL')}
                  aria-invalid={issues.webhookURL}
                  aria-describedby={issues.webhookURL ? 'adm-webhook-hint adm-webhook-error' : 'adm-webhook-hint'}
                  oninput={(event) => updateWebhookURL((event.target as HTMLInputElement).value)}
                />
                {#if issues.webhookURL}
                  <p id="adm-webhook-error" class="adm-error" role="alert">{i18n.t('adminErrWebhookURL', 'Enter a full http(s) URL.')}</p>
                {/if}
                {#if webhookStored && webhookInput.trim() === ''}
                  <div class="flex items-center justify-between gap-3">
                    <p class={['adm-hint', webhookRemoved && 'adm-hint--warn']} role="status">
                      {webhookRemoved
                        ? i18n.t('adminWebhookWillBeRemoved', 'The stored URL will be removed when you save.')
                        : i18n.t('adminWebhookStored', 'A URL is stored.')}
                    </p>
                    <Button variant="ghost" onclick={() => setWebhookStored(webhookRemoved)}>
                      {webhookRemoved ? i18n.t('adminUndo', 'Undo') : i18n.t('adminRemoveWebhook', 'Remove')}
                    </Button>
                  </div>
                {/if}
                <WebhookService
                  webhook={{ url: webhookInput.trim(), format: webhookFormat }}
                  name={i18n.t('adminWebhookURL', 'Webhook URL')}
                  testable={canTestWebhook(webhookInput, webhookStored && !webhookRemoved)}
                  onFormatChange={updateWebhookFormat}
                />
              </div>
            </div>

            <div class="adm-block">
              <div class="adm-row-text">
                <h3 class="adm-row-label">{i18n.t('adminRoutedWebhooks', 'Routed webhooks')}</h3>
                <p class="adm-hint">{i18n.t('adminRoutedWebhooksHint', 'Extra endpoints, each with its own warning/critical filter. URLs stay masked like the main one; blank keeps the stored URL.')}</p>
              </div>
              {#each webhookRows as row, index (webhookKeys[index])}
                <div class="adm-webhook-row">
                  <div class="adm-field">
                    <Input
                      value={row.url}
                      inputmode="url"
                      autocapitalize="off"
                      spellcheck={false}
                      aria-invalid={issues.webhookRows.includes(index)}
                      aria-describedby={issues.webhookRows.includes(index) ? `adm-webhook-error-${index}` : undefined}
                      placeholder={i18n.t('adminRoutedWebhookURLPlaceholder', 'https://hooks.example.com/...')}
                      aria-label={i18n.t('adminRoutedWebhookN', 'Routed webhook {n}', { n: String(index + 1) })}
                      oninput={(event) => updateWebhookRow(index, { url: (event.target as HTMLInputElement).value })}
                    />
                    {#if issues.webhookRows.includes(index)}
                      <p id="adm-webhook-error-{index}" class="adm-error" role="alert">{i18n.t('adminErrWebhookURL', 'Enter a full http(s) URL.')}</p>
                    {/if}
                    <WebhookService
                      webhook={{ url: row.url.trim(), format: row.format, original_index: row.originalIndex }}
                      name={i18n.t('adminRoutedWebhookN', 'Routed webhook {n}', { n: String(index + 1) })}
                      testable={canTestWebhook(row.url, row.originalIndex !== undefined)}
                      onFormatChange={(format) => updateWebhookRow(index, { format })}
                    />
                  </div>
                  <div class="adm-webhook-options">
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
                    <Button variant="ghost" onclick={() => removeWebhookRow(index)}>
                      {i18n.t('adminRemoveWebhook', 'Remove')}
                    </Button>
                  </div>
                </div>
              {/each}
              <Button class="self-start" variant="outline" onclick={addWebhookRow}>
                <Plus aria-hidden="true" />
                {i18n.t('adminAddWebhook', 'Add webhook')}
              </Button>
            </div>
          </div>
        </section>

        <section class="adm-section" id="metrics" aria-labelledby="adm-metrics-title">
          <div class="adm-section-head">
            <div>
              <h2 class="adm-section-title" id="adm-metrics-title">{i18n.t('adminMetrics', 'Metrics')}</h2>
              <p class="adm-hint">{i18n.t('adminMetricsHint', 'Prometheus scrape configuration.')}</p>
            </div>
          </div>
          <div class="adm-panel">
            <label class="adm-row adm-row--toggle">
              <span class="adm-row-text">
                <span class="adm-row-label">{i18n.t('adminMetricsPerCertificate', 'Per-certificate metrics')}</span>
                <span class="adm-hint">{i18n.t('adminMetricsPerCertificateDesc', 'High cardinality. Enable only if Prometheus is configured for it.')}</span>
              </span>
              <ToggleSwitch
                name="metrics_per_certificate"
                checked={working.metrics.per_certificate ?? false}
                onCheckedChange={(checked) => updateMetric('per_certificate', checked)}
              />
            </label>
            <label class="adm-row adm-row--toggle">
              <span class="adm-row-text">
                <span class="adm-row-label">{i18n.t('adminMetricsEnhanced', 'Enhanced metrics')}</span>
                <span class="adm-hint">{i18n.t('adminMetricsEnhancedDesc', 'Adds gauges and histograms that group certificates by time to expiry.')}</span>
              </span>
              <ToggleSwitch
                name="metrics_enhanced"
                checked={working.metrics.enhanced_metrics ?? true}
                onCheckedChange={(checked) => updateMetric('enhanced_metrics', checked)}
              />
            </label>
          </div>
        </section>

        <section class="adm-section" id="cors" aria-labelledby="adm-cors-title">
          <div class="adm-section-head">
            <h2 class="adm-section-title" id="adm-cors-title">{i18n.t('adminNavCors', 'CORS')}</h2>
          </div>
          <div class="adm-panel">
            <div class="adm-row adm-row--wide">
              <div class="adm-row-text">
                <Label class="adm-row-label" for="adm-cors">{i18n.t('adminCORSOrigins', 'Allowed origins')}</Label>
                <p class="adm-hint" id="adm-cors-hint">{i18n.t('adminCORSOriginsHint', 'Sites allowed to call the API from a browser, separated by commas.')}</p>
              </div>
              <ListInput
                id="adm-cors"
                values={working.cors.allowed_origins ?? []}
                placeholder="https://app.example.com"
                aria-describedby="adm-cors-hint"
                onChange={updateCors}
              />
            </div>
          </div>
        </section>

        <p class="adm-hint">{i18n.t('adminRestartNote', 'Changes are saved to the settings file. Some need a server restart.')}</p>
      </div>
    </div>

    <!-- Sticky action bar: edits, feedback and Save stay in view together -->
    <div class="adm-actionbar">
      <div class="adm-actionbar-inner">
        <ul class="adm-status" aria-live="polite">
          {#if error}
            <li class="adm-status--error" role="alert">{error}</li>
          {/if}
          {#if issues.count > 0}
            <li class="adm-status--error">
              {i18n.t('adminFixErrors', 'Fix {count} highlighted fields to save.', { count: String(issues.count) })}
            </li>
          {/if}
          {#if removedVault}
            <li>
              {i18n.t('adminVaultRemoved', 'Removed {name}.', { name: removedVault.vault.display_name || removedVault.vault.id })}
              <button type="button" class="adm-undo" onclick={undoRemoveVault}>{i18n.t('adminUndo', 'Undo')}</button>
            </li>
          {/if}
          {#if dirty}
            <li class="adm-status--dirty">{i18n.t('adminUnsavedChanges', 'Unsaved changes')}</li>
          {/if}
          {#if successMessage}
            <li class="adm-status--success">{successMessage}</li>
          {/if}
          {#if restartRequired}
            <li class="adm-status--warning">{i18n.t('adminRestartRequired', 'Restart vcv to apply these changes')}</li>
          {/if}
        </ul>
        <div class="adm-actionbar-buttons">
          <Button variant="ghost" size="lg" disabled={!dirty || loading} onclick={discard}>
            {i18n.t('adminDiscard', 'Discard')}
          </Button>
          <Button type="submit" size="lg" class="px-4" disabled={!canSave || !dirty}>
            {loading ? i18n.t('adminSaving', 'Saving…') : i18n.t('adminSaveSettings', 'Save settings')}
          </Button>
        </div>
      </div>
    </div>
  </form>
</div>

{#if docsOpen}
  {#await import('./AdminDocsModal.svelte') then { default: AdminDocsModal }}
    <AdminDocsModal open={docsOpen} onOpenChange={(open) => (docsOpen = open)} />
  {/await}
{/if}

<style>
  .adm-layout {
    --adm-topbar-h: 3.5rem;
    --adm-width: 70rem;

    min-height: 100svh;
    background: var(--vcv-color-bg);
    color: var(--vcv-color-text);
  }

  /* Top bar */
  .adm-topbar {
    position: sticky;
    top: 0;
    z-index: 20;
    border-bottom: 1px solid var(--vcv-color-border);
    background: var(--vcv-color-surface);
  }

  .adm-topbar-inner,
  .adm-body,
  .adm-actionbar-inner {
    width: 100%;
    max-width: var(--adm-width);
    margin: 0 auto;
    padding: 0 1.5rem;
  }

  .adm-topbar-inner {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    height: var(--adm-topbar-h);
  }

  .adm-brand {
    display: flex;
    align-items: center;
    gap: 0.625rem;
    min-width: 0;
  }

  .adm-brand-mark {
    width: 1.875rem;
    height: 1.875rem;
  }

  .adm-brand-title {
    margin: 0;
    overflow: hidden;
    font-size: 0.9375rem;
    font-weight: 600;
    color: var(--vcv-color-text-strong);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .adm-topbar-actions {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    gap: 0.25rem;
  }

  /* Body */
  .adm-form {
    display: flex;
    flex-direction: column;
    min-height: calc(100svh - var(--adm-topbar-h));
  }

  .adm-body {
    display: grid;
    flex: 1;
    grid-template-columns: 11rem minmax(0, 1fr);
    gap: 2.5rem;
    align-items: start;
    padding-top: 2rem;
    padding-bottom: 3rem;
  }

  .adm-sidenav {
    position: sticky;
    top: calc(var(--adm-topbar-h) + 2rem);
    display: flex;
    flex-direction: column;
    gap: 0.125rem;
  }

  .adm-sidenav-item {
    display: flex;
    align-items: center;
    gap: 0.625rem;
    min-height: 2.125rem;
    padding: 0.25rem 0.625rem;
    border-radius: var(--vcv-radius-md);
    font-size: 0.875rem;
    color: var(--vcv-color-muted);
    text-decoration: none;
    white-space: nowrap;
    transition:
      color 0.15s ease-out,
      background-color 0.15s ease-out;
  }

  .adm-sidenav-item:hover {
    color: var(--vcv-color-text);
    background: color-mix(in srgb, var(--vcv-color-text) 5%, transparent);
  }

  .adm-sidenav-item[aria-current='location'] {
    color: var(--vcv-color-text-strong);
    background: color-mix(in srgb, var(--vcv-color-text) 8%, transparent);
    font-weight: 600;
  }

  .adm-sidenav-item :global(svg) {
    flex-shrink: 0;
  }

  .adm-sidenav-item :global(.adm-sidenav-alert) {
    margin-left: auto;
    color: var(--vcv-status-critical-text);
  }

  .adm-content {
    display: flex;
    flex-direction: column;
    gap: 2.5rem;
    min-width: 0;
  }

  /* Section: heading on the page, one panel of divided rows below */
  .adm-section {
    scroll-margin-top: calc(var(--adm-topbar-h) + 2rem);
  }

  .adm-section-head {
    display: flex;
    align-items: flex-end;
    justify-content: space-between;
    gap: 1rem;
    margin-bottom: 0.75rem;
  }

  .adm-section-title {
    margin: 0;
    font-size: 1.0625rem;
    font-weight: 600;
    line-height: 1.4;
    color: var(--vcv-color-text-strong);
  }

  .adm-panel {
    overflow: hidden;
    border: 1px solid var(--vcv-color-border);
    border-radius: var(--vcv-radius-lg);
    background: var(--vcv-color-surface);
    box-shadow: var(--vcv-shadow-button);
  }

  .adm-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1.5rem;
    padding: 1rem 1.25rem;
  }

  .adm-row + .adm-row,
  .adm-row + .adm-block {
    border-top: 1px solid var(--vcv-color-border);
  }

  .adm-row--wide {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1.25fr);
    align-items: start;
  }

  .adm-row--toggle {
    cursor: pointer;
    transition: background-color 0.15s ease-out;
  }

  .adm-row--toggle:hover {
    background: var(--vcv-color-surface-muted);
  }

  .adm-block {
    display: flex;
    flex-direction: column;
    gap: 1rem;
    padding: 1rem 1.25rem 1.25rem;
  }

  .adm-row-text {
    display: flex;
    flex-direction: column;
    gap: 0.125rem;
    min-width: 0;
  }

  .adm-layout :global(.adm-row-label) {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    margin: 0;
    font-size: 0.875rem;
    font-weight: 500;
    line-height: 1.4;
    color: var(--vcv-color-text-strong);
  }

  .adm-layout :global(.adm-tone-warning) {
    color: var(--vcv-status-warning-text);
  }

  .adm-layout :global(.adm-tone-critical) {
    color: var(--vcv-status-critical-text);
  }

  .adm-layout :global(.adm-number) {
    width: 6.5rem;
    text-align: right;
    font-variant-numeric: tabular-nums;
    appearance: textfield;
  }

  .adm-layout :global(.adm-number::-webkit-inner-spin-button) {
    display: none;
  }

  /* Shared by VaultEditor */
  .adm-layout :global(.adm-field) {
    display: flex;
    flex-direction: column;
    gap: 0.375rem;
    min-width: 0;
  }

  .adm-layout :global(.adm-label) {
    font-size: 0.8125rem;
    font-weight: 500;
    color: var(--vcv-color-text);
  }

  .adm-layout :global(.adm-hint) {
    text-wrap: pretty;
    max-width: 70ch;
    margin: 0;
    font-size: 0.8125rem;
    font-weight: 400;
    line-height: 1.45;
    color: var(--vcv-color-muted);
  }

  .adm-layout :global(.adm-hint--warn) {
    font-weight: 500;
    color: var(--vcv-status-warning-text);
  }

  .adm-layout :global(.adm-error) {
    margin: 0;
    font-size: 0.8125rem;
    font-weight: 500;
    color: var(--vcv-status-critical-text);
  }

  .adm-panel-error {
    padding: 0 1.25rem 1rem;
    text-align: right;
  }

  .adm-empty {
    margin: 0;
    padding: 2rem 1.25rem;
    font-size: 0.875rem;
    color: var(--vcv-color-muted);
    text-align: center;
  }

  /* Routed webhooks */
  .adm-webhook-row {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    gap: 0.5rem 1rem;
    align-items: start;
  }

  .adm-webhook-options {
    display: flex;
    align-items: center;
    gap: 1rem;
    min-height: 2rem;
  }

  .adm-check {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    min-height: 1.5rem;
    font-size: 0.875rem;
    white-space: nowrap;
    cursor: pointer;
  }

  .adm-check input {
    width: 1rem;
    height: 1rem;
    margin: 0;
    accent-color: var(--vcv-color-primary-fill);
  }

  /* Sticky action bar */
  .adm-actionbar {
    position: sticky;
    bottom: 0;
    z-index: 15;
    border-top: 1px solid var(--vcv-color-border);
    background: var(--vcv-color-surface);
    padding-bottom: env(safe-area-inset-bottom);
  }

  .adm-actionbar-inner {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    min-height: 3.75rem;
  }

  .adm-status {
    display: flex;
    flex-wrap: wrap;
    gap: 0.125rem 1.25rem;
    min-width: 0;
    margin: 0;
    padding: 0.5rem 0;
    font-size: 0.875rem;
    color: var(--vcv-color-text);
    list-style: none;
    overflow-wrap: anywhere;
  }

  .adm-status--error {
    font-weight: 500;
    color: var(--vcv-status-critical-text);
  }

  .adm-status--warning {
    font-weight: 500;
    color: var(--vcv-status-warning-text);
  }

  .adm-status--success {
    font-weight: 500;
    color: var(--vcv-status-valid-text);
  }

  .adm-status--dirty {
    font-weight: 500;
    color: var(--vcv-color-text-strong);
  }

  .adm-undo {
    min-height: 1.5rem;
    margin-left: 0.25rem;
    padding: 0 0.25rem;
    border: 0;
    border-radius: var(--vcv-radius-sm);
    background: none;
    font: inherit;
    font-weight: 600;
    color: var(--vcv-status-valid-text);
    text-decoration: underline;
    text-underline-offset: 2px;
    cursor: pointer;
  }

  .adm-actionbar-buttons {
    display: flex;
    flex-shrink: 0;
    gap: 0.5rem;
    margin-left: auto;
  }

  @media (width <= 960px) {
    .adm-action-text {
      display: none;
    }
  }

  /* Tablet and phone: the section list becomes a scrolling strip under the top bar */
  @media (width <= 768px) {
    .adm-topbar-inner,
    .adm-actionbar-inner {
      padding: 0 1rem;
    }

    .adm-body {
      grid-template-columns: minmax(0, 1fr);
      gap: 1.5rem;
      padding: 0 1rem 2rem;
    }

    .adm-sidenav {
      top: var(--adm-topbar-h);
      z-index: 10;
      flex-direction: row;
      margin: 0 -1rem;
      padding: 0.5rem 1rem;
      overflow-x: auto;
      border-bottom: 1px solid var(--vcv-color-border);
      background: var(--vcv-color-surface);
    }

    .adm-sidenav-item {
      flex-shrink: 0;
    }

    .adm-section {
      scroll-margin-top: calc(var(--adm-topbar-h) + 4.25rem);
    }

    .adm-row {
      padding: 0.875rem 1rem;
    }

    .adm-block {
      padding: 0.875rem 1rem 1rem;
    }
  }

  @media (width <= 640px) {
    .adm-row--wide,
    .adm-webhook-row {
      grid-template-columns: minmax(0, 1fr);
      gap: 0.625rem;
    }

    .adm-webhook-options > :global([data-slot='button']) {
      margin-left: auto;
    }

    .adm-actionbar-inner {
      flex-wrap: wrap;
      gap: 0 1rem;
      padding-block: 0.625rem;
    }

    .adm-status {
      padding: 0 0 0.25rem;
    }
  }

  @media (pointer: coarse) {
    .adm-sidenav-item {
      min-height: 2.75rem;
    }

    .adm-layout :global([data-slot='button']),
    .adm-layout :global([data-slot='input']) {
      min-height: 2.75rem;
    }

    .adm-topbar-actions :global([data-slot='button']) {
      min-width: 2.75rem;
    }
  }
</style>
