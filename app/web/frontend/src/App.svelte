<script lang="ts">
  import { onMount } from 'svelte'
  import { MediaQuery } from 'svelte/reactivity'
  import { toast } from 'svelte-sonner'
  import ShieldCheck from '@lucide/svelte/icons/shield-check'
  import RefreshCw from '@lucide/svelte/icons/refresh-cw'
  import Rows2 from '@lucide/svelte/icons/rows-2'
  import Rows3 from '@lucide/svelte/icons/rows-3'
  import ArrowUp from '@lucide/svelte/icons/arrow-up'
  import ArrowDown from '@lucide/svelte/icons/arrow-down'
  import { Toaster } from '$lib/components/ui/sonner'
  import * as Select from '$lib/components/ui/select'
  import VaultStatusPill from '$lib/components/VaultStatusPill.svelte'
  import ActiveFilters from '$lib/components/ActiveFilters.svelte'
  import ErrorBanner from '$lib/components/ErrorBanner.svelte'
  import FilterBar from '$lib/components/FilterBar.svelte'
  import StatusOverview from '$lib/components/StatusOverview.svelte'
  import ExpiryTimeline from '$lib/components/ExpiryTimeline.svelte'
  import CertTable from '$lib/components/CertTable.svelte'
  import CertMobileList from '$lib/components/CertMobileList.svelte'
  import PaginationBar from '$lib/components/PaginationBar.svelte'
  import { createCertsStore } from '$lib/stores/certs.svelte'
  import { createConfigStore } from '$lib/stores/config.svelte'
  import { createStatusStore } from '$lib/stores/status.svelte'
  import HeaderSettings from '$lib/components/HeaderSettings.svelte'
  import { createThemeStore } from '$lib/stores/theme.svelte'
  import { createDensityStore } from '$lib/stores/density.svelte'
  import { createSavedViewsStore, type ViewSnapshot } from '$lib/stores/saved-views.svelte'
  import { createI18nStore, setI18nContext } from '$lib/stores/i18n.svelte'
  import { parseCertID } from '$lib/utils/cert-status'
  import { api, type CertsQuery } from '$lib/api'
  import {
    matchesFilters,
    sortCerts,
    dashboardCounts,
    type CertTypeFilter,
    type SortDirection,
    type SortKey,
  } from '$lib/utils/cert-filter'
  import { parseUrlState, writeUrlState, type UrlState } from '$lib/utils/url-state'
  import { downloadExport, type ExportFormat } from '$lib/utils/export'
  import {
    expiryTier,
    nextNotifiedTier,
    shouldNotifyExpiry,
    type ExpiryTier,
  } from '$lib/utils/expiry-notify'
  import { shouldRefetchInventory, type LoadTrigger } from '$lib/utils/inventory-refresh'
  import type { Certificate, CertStatus } from '$lib/types'

  // Same breakpoint as the mobile card CSS (≤768px); only one certificate list is mounted.
  const isMobile = new MediaQuery('max-width: 768px')

  const i18n = setI18nContext(createI18nStore())
  const certs = createCertsStore(i18n)
  const config = createConfigStore(i18n)
  const status = createStatusStore(i18n)
  const theme = createThemeStore()
  const density = createDensityStore()
  const savedViews = createSavedViewsStore()
  const thresholds = $derived(config.thresholds)

  type StatusKey = 'valid' | 'warning' | 'critical' | 'expired' | 'revoked'
  const statusMeta = $derived<Record<StatusKey, { label: string; desc: string }>>({
    valid: { label: i18n.t('statusLabelValid', 'Valid'), desc: i18n.t('statusDescValid', 'All good') },
    warning: {
      label: i18n.t('statusLabelWarning', 'Warning'),
      desc: i18n.t('statusDescWarning', '≤ {days} days', { days: thresholds.warning }),
    },
    critical: {
      label: i18n.t('statusLabelCritical', 'Critical'),
      desc: i18n.t('statusDescCritical', '≤ {days} days', { days: thresholds.critical }),
    },
    expired: { label: i18n.t('statusLabelExpired', 'Expired'), desc: i18n.t('statusDescExpired', 'Past expiry') },
    revoked: { label: i18n.t('statusLabelRevoked', 'Revoked'), desc: i18n.t('statusDescRevoked', 'Revoked by CA') },
  })

  let search = $state('')
  /** Debounced search used by the filter pipeline (input stays snappy). */
  let searchForFilter = $state('')
  let statusFilters = $state<CertStatus[]>([])
  let certTypeFilter = $state<CertTypeFilter>('all')
  let mountFilter = $state<string[] | null>(null)
  let sortKey = $state<SortKey>('expiresAt')
  let sortDir = $state<SortDirection>('asc')
  let pageIndex = $state(0)
  let pageSize = $state<number | 'all'>(25)
  let minDays = $state<number | null>(null)
  let maxDays = $state<number | null>(null)
  let issuerFilter = $state('')
  let keyAlgorithmFilter = $state('')
  let keySizeFilter = $state<number | null>(null)

  const urlDefaults: UrlState = {
    search: '',
    statusFilters: [],
    certTypeFilter: 'all',
    mountFilter: null,
    sortKey: 'expiresAt',
    sortDir: 'asc',
    pageSize: 25,
    pageIndex: 0,
    certId: null,
    minDays: null,
    maxDays: null,
    issuer: '',
    keyAlgorithm: '',
    keySize: null,
  }

  let selected = $state<Certificate | null>(null)
  let certModalOpen = $state(false)
  let mountModalOpen = $state(false)
  let commandOpen = $state(false)
  let viewsOpen = $state(false)
  let initialLoad = $state(true)
  let dismissedFetchError = $state<string | null>(null)
  let lastUpdated = $state<Date | null>(null)
  // Opt-in certificate auto-refresh interval in seconds; 0 = off (default).
  let autoRefreshSec = $state(0)
  const AUTO_REFRESH_OPTIONS = [0, 30, 60, 300]
  /** Vault status poll cadence while the tab is visible. */
  const STATUS_POLL_MS = 10_000
  /** Shared debounce for search filtering and URL-state writes. */
  const DEBOUNCE_MS = 150
  /** Last expiry tier we toasted, so auto-refresh does not spam identical alerts. */
  let lastNotifiedTier = $state<ExpiryTier>('none')

  const totalPages = $derived(certs.totalPages)
  const safePage = $derived(Math.min(pageIndex, Math.max(0, totalPages - 1)))
  /** Table page query: 1-based page for the server; mounts omitted when null (= all). */
  function tableQuery(page: number): CertsQuery {
    return {
      ...(mountFilter ? { mounts: mountFilter } : {}),
      ...(searchForFilter ? { search: searchForFilter } : {}),
      ...(statusFilters.length > 0 ? { statuses: statusFilters } : {}),
      certType: certTypeFilter,
      sort: sortKey,
      order: sortDir,
      page: page + 1,
      pageSize,
      ...(minDays !== null ? { minDays } : {}),
      ...(maxDays !== null ? { maxDays } : {}),
      ...(issuerFilter ? { issuer: issuerFilter } : {}),
      ...(keyAlgorithmFilter ? { keyAlgorithm: keyAlgorithmFilter } : {}),
      ...(keySizeFilter !== null ? { keySize: keySizeFilter } : {}),
    }
  }
  /** Serialized table/inventory queries already fetched; effects skip re-fetching them. */
  let lastTableKey = $state('')
  let lastInventoryKey = $state('')
  function currentCounts() {
    return dashboardCounts(certs.inventory, thresholds)
  }
  const counts = $derived(currentCounts())
  const hasActiveFilters = $derived(
    !!search || statusFilters.length > 0 || certTypeFilter !== 'all' || mountFilter !== null || minDays !== null || maxDays !== null || !!issuerFilter || !!keyAlgorithmFilter || keySizeFilter !== null,
  )

  // Configured mounts come from /api/config so the selector lists every mount even
  // while the inventory is scoped to a subset; inventory keys cover legacy setups.
  const allMounts = $derived.by(() => {
    // eslint-disable-next-line svelte/prefer-svelte-reactivity -- local to this derivation, rebuilt on each run
    const set = new Set<string>(config.mountKeys)
    for (const cert of certs.inventory) {
      set.add(parseCertID(cert.id).mountKey)
    }
    return Array.from(set).sort()
  })
  const issuers = $derived(
    [...new Set([...certs.inventory.map((c) => c.issuerCN), issuerFilter].filter((v): v is string => !!v))].sort(),
  )
  const keyAlgorithms = $derived(
    [...new Set([...certs.inventory.map((c) => c.keyAlgorithm), keyAlgorithmFilter].filter((v): v is string => !!v))].sort(),
  )
  const keySizes = $derived(
    [...new Set([...certs.inventory.map((c) => c.keySize), keySizeFilter].filter((v): v is number => typeof v === 'number' && v > 0))].sort((a, b) => a - b),
  )
  const showVaultMount = $derived(allMounts.length > 1 || sortKey === 'vault' || sortKey === 'pki')
  // First-run guidance only after /api/status resolves, so it never flashes on load.
  const noVaultsConfigured = $derived(status.status !== null && status.status.vaults.length === 0)
  const noMountsConfigured = $derived(status.status !== null && !noVaultsConfigured && allMounts.length === 0)

  let urlHydrated = $state(false)

  // A dismissal covers one outage: once a load succeeds, the same message may show again.
  $effect(() => {
    if (!certs.error) dismissedFetchError = null
  })

  /** True only when the tab is visible; used to skip background polls. */
  function tabVisible(): boolean {
    return typeof document === 'undefined' || document.visibilityState === 'visible'
  }

  onMount(() => {
    const restored = parseUrlState(urlDefaults)
    search = restored.search
    searchForFilter = restored.search
    statusFilters = restored.statusFilters
    certTypeFilter = restored.certTypeFilter
    mountFilter = restored.mountFilter
    sortKey = restored.sortKey
    sortDir = restored.sortDir
    pageSize = restored.pageSize
    pageIndex = restored.pageIndex
    minDays = restored.minDays
    maxDays = restored.maxDays
    issuerFilter = restored.issuer
    keyAlgorithmFilter = restored.keyAlgorithm
    keySizeFilter = restored.keySize
    urlHydrated = true

    void (async () => {
      try {
        await Promise.all([i18n.ready, load('initial')])
      } catch {
        // Hard cert failure: ErrorBanner shows certs.error; avoid unhandled rejection.
      }
      if (restored.certId) await openDeepLinkedCert(restored.certId)
    })()
    const id = setInterval(() => {
      if (tabVisible()) void status.refresh()
    }, STATUS_POLL_MS)
    return () => clearInterval(id)
  })

  // Debounce search used for filtering; keep the input bound to `search` for snappy typing.
  // Status / type / mount filters stay immediate (discrete UI).
  $effect(() => {
    const q = search
    const id = setTimeout(() => {
      if (searchForFilter !== q) {
        searchForFilter = q
        pageIndex = 0
      }
    }, DEBOUNCE_MS)
    return () => clearTimeout(id)
  })

  // Opt-in certificate auto-refresh: re-poll on the chosen interval while not already loading.
  $effect(() => {
    if (autoRefreshSec <= 0) return
    const id = setInterval(() => {
      if (tabVisible() && !certs.loading) {
        void load('auto').catch(() => {
          // Hard cert failure: ErrorBanner shows certs.error.
        })
      }
    }, autoRefreshSec * 1000)
    return () => clearInterval(id)
  })

  // Server-driven table: refetch the page when any table input changes.
  // The serialized-query guard keeps the initial load() fetch from doubling.
  $effect(() => {
    const query = tableQuery(safePage)
    if (initialLoad) return
    const key = JSON.stringify(query)
    if (key === lastTableKey) return
    lastTableKey = key
    void certs.refreshTable(query).catch(() => {
      // Hard table failure: ErrorBanner shows certs.error.
    })
  })

  // Full inventory backing dashboard, timeline, palette, export, and mounts.
  // Refetches only when the mount scope changes; search/sort/page stay table-only.
  $effect(() => {
    const mounts = mountFilter
    if (initialLoad) return
    const key = JSON.stringify(mounts)
    if (key === lastInventoryKey) return
    lastInventoryKey = key
    void certs.refreshInventory(mounts).catch(() => {
      // Hard inventory failure: ErrorBanner shows certs.error.
    })
  })

  // Sync view state to the URL once initial state is restored, so links are shareable.
  // Debounced so rapid typing collapses into one replaceState call.
  $effect(() => {
    const snapshot: UrlState = {
      search,
      statusFilters,
      certTypeFilter,
      mountFilter,
      sortKey,
      sortDir,
      pageSize,
      pageIndex: safePage,
      certId: selected?.id ?? null,
      minDays,
      maxDays,
      issuer: issuerFilter,
      keyAlgorithm: keyAlgorithmFilter,
      keySize: keySizeFilter,
    }
    if (!urlHydrated) return
    // Read the reactive deps above; defer the history write so a burst of
    // keystrokes produces one replaceState instead of one per character.
    const id = setTimeout(() => writeUrlState(snapshot, urlDefaults), DEBOUNCE_MS)
    return () => clearTimeout(id)
  })

  async function load(trigger: LoadTrigger): Promise<void> {
    const initial = trigger === 'initial'
    // Always reload public config so admin threshold edits land without a full page reload.
    const tableQ = tableQuery(safePage)
    lastTableKey = JSON.stringify(tableQ)
    const fetchInventory = shouldRefetchInventory({
      trigger,
      lastInventoryAt: certs.inventoryFetchedAt,
      now: Date.now(),
      intervalSec: autoRefreshSec,
      hasInventoryError: certs.inventoryError !== null,
      inventoryEmpty: certs.inventory.length === 0,
    })
    if (fetchInventory) lastInventoryKey = JSON.stringify(mountFilter)
    const promises: Promise<void>[] = [
      certs.refreshTable(tableQ),
      ...(fetchInventory ? [certs.refreshInventory(mountFilter)] : []),
      status.refresh(),
      config.refresh(),
    ]
    if (initial) {
      try {
        await Promise.all(promises)
      } finally {
        initialLoad = false
      }
    } else {
      await Promise.all(promises)
    }
    // Config failure keeps last-good thresholds (config store). Cert hard-fail rejects for toast.
    if (certs.error) throw new Error(certs.error)
    lastUpdated = new Date()
    // Expiry counts come from the inventory; a tick that skipped it has nothing new to judge.
    if (fetchInventory) notifyExpiry(initial)
  }

  /**
   * Toast a single expiry summary after a load.
   * Initial load always notifies when tier ≠ none; later loads only when tier increases.
   */
  function notifyExpiry(isInitial: boolean): void {
    // Same algorithm as StatusOverview counts (avoid divergent threshold logic).
    const c = currentCounts()
    const tier = expiryTier(c)
    if (tier === 'none') {
      lastNotifiedTier = 'none'
      return
    }
    if (!shouldNotifyExpiry({ isInitial, tier, lastNotifiedTier })) {
      lastNotifiedTier = nextNotifiedTier({ tier, lastNotifiedTier })
      return
    }
    if (tier === 'critical') {
      toast.warning(
        i18n.t('notificationCritical', '{count} certificate(s) expiring within {threshold} days or fewer!', {
          count: c.critical,
          threshold: thresholds.critical,
        }),
        { duration: 5000 },
      )
    } else {
      toast(
        i18n.t('notificationWarning', '{count} certificate(s) expiring within {threshold} days or fewer', {
          count: c.warning,
          threshold: thresholds.warning,
        }),
        { duration: 5000 },
      )
    }
    lastNotifiedTier = tier
  }

  async function manualRefresh(): Promise<void> {
    const id = toast.loading(i18n.t('toastRefreshing', 'Refreshing…'))
    try {
      await load('manual')
      toast.success(i18n.t('loadSuccess', 'Certificates loaded'), { id })
    } catch {
      // The persistent ErrorBanner owns the failure message.
      toast.dismiss(id)
    }
  }

  function exportCerts(format: ExportFormat): void {
    // Same filter/sort pipeline the table used client-side, applied to the
    // full inventory so exports keep covering every match, not just the page.
    const scoped = sortCerts(
      certs.inventory.filter((cert) =>
        matchesFilters(
          cert,
          {
            search: searchForFilter,
            statuses: statusFilters,
            certType: certTypeFilter,
            mounts: mountFilter,
            minDays,
            maxDays,
            issuer: issuerFilter,
            keyAlgorithm: keyAlgorithmFilter,
            keySize: keySizeFilter,
          },
          thresholds,
        ),
      ),
      sortKey,
      sortDir,
    )
    if (scoped.length === 0) {
      toast.error(i18n.t('exportEmpty', 'Nothing to export'))
      return
    }
    downloadExport(scoped, format, thresholds)
    toast.success(i18n.t('exportSuccess', 'Exported {count} certificate(s)', { count: scoped.length }))
  }

  // Bumped after each export so the Select remounts and the same format can be picked again.
  let exportNonce = $state(0)
  function onExportSelect(value: string | undefined): void {
    if (!value) return
    exportCerts(value as ExportFormat)
    exportNonce++
  }

  const SORT_OPTIONS = $derived<{ key: SortKey; label: string }[]>([
    { key: 'expiresAt', label: i18n.t('columnExpiresAt', 'Expires') },
    { key: 'commonName', label: i18n.t('columnCommonName', 'Common Name') },
    { key: 'vault', label: i18n.t('labelVault', 'Vault') },
    { key: 'pki', label: i18n.t('labelPki', 'PKI') },
  ])
  const sortKeyLabel = $derived(SORT_OPTIONS.find((o) => o.key === sortKey)?.label ?? sortKey)
  const loadFailedEmpty = $derived(Boolean(certs.error) && certs.certificates.length === 0 && certs.inventory.length === 0)
  // Until the first response lands, a 0 would read as an empty inventory.
  const firstLoadPending = $derived(initialLoad && certs.inventory.length === 0)
  const resultCountText = $derived(
    loadFailedEmpty || firstLoadPending ? '' : i18n.t('dashboardResultCount', '{count} certificates', { count: certs.total }),
  )

  function setSortKey(key: SortKey): void {
    sortKey = key
    sortDir = 'asc'
  }

  function toggleSortDir(): void {
    sortDir = sortDir === 'asc' ? 'desc' : 'asc'
  }

  /** Column-header click: switch key with ascending default, or flip direction when re-clicked. */
  function onHeaderSort(key: SortKey): void {
    if (sortKey === key) {
      toggleSortDir()
    } else {
      setSortKey(key)
    }
  }

  function selectCert(cert: Certificate): void {
    selected = cert
    certModalOpen = true
  }

  /** Open a certificate from `?cert=`: use the loaded inventory when possible, else fetch it. */
  async function openDeepLinkedCert(id: string): Promise<void> {
    const local = certs.inventory.find((c) => c.id === id) ?? certs.certificates.find((c) => c.id === id)
    if (local) {
      selectCert(local)
      return
    }
    try {
      selectCert(await api.getCertificateDetails(id))
    } catch {
      // Stale shared link: leave the table untouched rather than toasting on load.
    }
  }

  function toggleStatus(next: CertStatus): void {
    statusFilters = statusFilters.includes(next)
      ? statusFilters.filter((s) => s !== next)
      : [...statusFilters, next]
    pageIndex = 0
  }

  function removeStatus(key: CertStatus): void {
    statusFilters = statusFilters.filter((s) => s !== key)
    pageIndex = 0
  }

  function currentSnapshot(): ViewSnapshot {
    return { search, statusFilters, certTypeFilter, mountFilter, sortKey, sortDir, pageSize, minDays, maxDays, issuer: issuerFilter, keyAlgorithm: keyAlgorithmFilter, keySize: keySizeFilter }
  }

  function applyView(snapshot: ViewSnapshot): void {
    search = snapshot.search
    searchForFilter = snapshot.search
    statusFilters = [...snapshot.statusFilters]
    certTypeFilter = snapshot.certTypeFilter
    mountFilter = snapshot.mountFilter ? [...snapshot.mountFilter] : null
    sortKey = snapshot.sortKey
    sortDir = snapshot.sortDir
    pageSize = snapshot.pageSize
    minDays = snapshot.minDays
    maxDays = snapshot.maxDays
    issuerFilter = snapshot.issuer
    keyAlgorithmFilter = snapshot.keyAlgorithm
    keySizeFilter = snapshot.keySize
    pageIndex = 0
  }

  function clearAllFilters(): void {
    search = ''
    searchForFilter = ''
    statusFilters = []
    certTypeFilter = 'all'
    mountFilter = null
    minDays = null
    maxDays = null
    issuerFilter = ''
    keyAlgorithmFilter = ''
    keySizeFilter = null
    pageIndex = 0
  }

  function pageInfoText(): string {
    if (certs.total === 0) return i18n.t('paginationResults', '{count} results', { count: 0 })
    if (pageSize === 'all') return i18n.t('paginationResults', '{count} results', { count: certs.total })
    const start = safePage * (pageSize as number) + 1
    const end = Math.min(start + (pageSize as number) - 1, certs.total)
    return i18n.t('paginationRange', '{start}–{end} of {total}', { start, end, total: certs.total })
  }

  function autoRefreshOptionLabel(seconds: number): string {
    if (seconds === 0) return i18n.t('autoRefreshOff', 'Off')
    if (seconds < 60) return `${seconds}s`
    return `${seconds / 60}m`
  }

  // A failed request with nothing to show: the table, counts and result text say so instead of reading as an empty inventory.

  const refreshing = $derived(certs.loading && !initialLoad && certs.certificates.length > 0)

  const lastUpdatedText = $derived(
    lastUpdated
      ? i18n.t('lastUpdatedLabel', 'Updated {time}', { time: lastUpdated.toLocaleTimeString() })
      : '',
  )

  function onSearchKeydown(event: KeyboardEvent): void {
    if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'k') {
      event.preventDefault()
      commandOpen = !commandOpen
      return
    }
    const dialogOpen = certModalOpen || mountModalOpen || commandOpen || viewsOpen
    if (event.key === '/' && !dialogOpen && document.activeElement?.tagName !== 'INPUT' && document.activeElement?.tagName !== 'TEXTAREA') {
      event.preventDefault()
      const el = document.getElementById('vcv-search') as HTMLInputElement | null
      el?.focus()
    }
  }

  // Toast vault connectivity transitions detected by the status poll.
  // eslint-disable-next-line svelte/prefer-svelte-reactivity -- scratch state; SvelteMap would make the effect depend on its own writes
  const prevConnected = new Map<string, boolean>()
  let statusSeeded = false
  $effect(() => {
    const vaults = status.status?.vaults
    if (!vaults) return
    for (const vault of vaults) {
      const was = prevConnected.get(vault.id)
      if (statusSeeded && was !== undefined && was !== vault.connected) {
        const name = vault.display_name || vault.id
        if (vault.connected) {
          toast.success(`${i18n.t('vaultConnectionRestored', 'Vault connection restored')}: ${name}`)
        } else {
          toast.error(`${i18n.t('vaultConnectionLost', 'Vault connection lost')}: ${name}`)
        }
      }
      prevConnected.set(vault.id, vault.connected)
    }
    statusSeeded = true
  })
</script>

<svelte:window onkeydown={onSearchKeydown} />

<Toaster richColors position="bottom-right" theme={theme.theme} />

<a href="#vcv-main-content" class="vcv-skip-link">{i18n.t('skipToContent', 'Skip to main content')}</a>

<div class="vcv-layout">
  <header class="vcv-header">
    <div class="vcv-header-bar">
      <div class="vcv-header-brand">
        <span class="vcv-brand-mark" aria-hidden="true">
          <ShieldCheck class="h-5 w-5" />
        </span>
        <div class="vcv-brand-text">
          <h1 class="vcv-title">
            VaultCertsViewer
            {#if status.status}<span class="vcv-title-version">v{status.status.version}</span>{/if}
          </h1>
          <p class="vcv-title-subtitle">{i18n.t('appSubtitle', 'Inspect certificates across Vault / OpenBao PKI mounts')}</p>
        </div>
      </div>
      <div class="vcv-header-actions">
        <VaultStatusPill status={status.status} loading={status.loading} onRefresh={() => void status.refresh()} />
        <button
          class="vcv-button vcv-button-icon"
          type="button"
          title={i18n.t('buttonRefresh', 'Refresh')}
          aria-label={i18n.t('buttonRefresh', 'Refresh')}
          onclick={manualRefresh}
          disabled={certs.loading}
        >
          <RefreshCw class="h-4 w-4 {certs.loading ? 'animate-spin' : ''}" />
        </button>
        {#if lastUpdatedText}
          <span class="vcv-last-updated" aria-live="polite">{lastUpdatedText}</span>
        {/if}
        <HeaderSettings
          {autoRefreshSec}
          autoRefreshOptions={AUTO_REFRESH_OPTIONS}
          autoRefreshLabel={autoRefreshOptionLabel}
          onAutoRefreshChange={(seconds) => (autoRefreshSec = seconds)}
          dark={theme.theme === 'dark'}
          onToggleTheme={theme.toggle}
          lang={i18n.lang}
          onLangChange={(code) => void i18n.setLang(code)}
        />
      </div>
    </div>

    <FilterBar
      {search}
      {certTypeFilter}
      {mountFilter}
      allMountsCount={allMounts.length}
      onSearchInput={(value) => {
        search = value
        pageIndex = 0
      }}
      onCertTypeChange={(next) => {
        certTypeFilter = next
        pageIndex = 0
      }}
      onOpenMountModal={() => (mountModalOpen = true)}
      issuer={issuerFilter}
      keyAlgorithm={keyAlgorithmFilter}
      keySize={keySizeFilter}
      {issuers}
      algorithms={keyAlgorithms}
      {keySizes}
      onIssuerChange={(v) => { issuerFilter = v; pageIndex = 0 }}
      onAlgorithmChange={(v) => { keyAlgorithmFilter = v; pageIndex = 0 }}
      onKeySizeChange={(v) => { keySizeFilter = v; pageIndex = 0 }}
    />
  </header>

  {#if certs.error && !loadFailedEmpty && certs.error !== dismissedFetchError}
    <ErrorBanner message={certs.error} onDismiss={() => (dismissedFetchError = certs.error)} />
  {/if}

  {#if certs.vaultErrors.length > 0}
    <div class="vcv-vault-error-banner" role="status" aria-live="polite">
      <strong>{i18n.t('vaultsUnreachable', '{count} vault(s) unreachable', { count: certs.vaultErrors.length })}</strong>
      {i18n.t('vaultsUnreachableHint', 'Showing partial results.')}
      <details>
        <summary>{i18n.t('buttonDetails', 'Details')}</summary>
        <ul>
          {#each certs.vaultErrors as vaultError (vaultError.vaultId)}
            <li><code>{vaultError.vaultId}</code>: {vaultError.message}</li>
          {/each}
        </ul>
      </details>
    </div>
  {/if}

  <main id="vcv-main-content">
    <StatusOverview
      counts={{ valid: counts.valid, warning: counts.warning, critical: counts.critical, expired: counts.expired, revoked: counts.revoked }}
      meta={statusMeta}
      {statusFilters}
      unavailable={loadFailedEmpty || firstLoadPending}
      regionLabel={i18n.t('dashboardOverviewLabel', 'Certificate status overview')}
      onSelect={toggleStatus}
    />

    <ExpiryTimeline
      certs={certs.inventory}
      {thresholds}
      {minDays}
      {maxDays}
      onSelect={(range) => {
        minDays = range?.minDays ?? null
        maxDays = range?.maxDays ?? null
        pageIndex = 0
      }}
    />

    <div class="vcv-results-bar">
      <div class="vcv-results-summary">
        <span class="vcv-results-count" aria-live="polite">{resultCountText}</span>
        <ActiveFilters
          {search}
          {statusFilters}
          {certTypeFilter}
          {mountFilter}
          {minDays}
          {maxDays}
          issuer={issuerFilter}
          keyAlgorithm={keyAlgorithmFilter}
          keySize={keySizeFilter}
          allMountsCount={allMounts.length}
          onClearSearch={() => {
            search = ''
            searchForFilter = ''
            pageIndex = 0
          }}
          onRemoveStatus={(status) => { removeStatus(status); pageIndex = 0 }}
          onClearCertType={() => { certTypeFilter = 'all'; pageIndex = 0 }}
          onClearMounts={() => { mountFilter = null; pageIndex = 0 }}
          onClearExpiry={() => {
            minDays = null
            maxDays = null
            pageIndex = 0
          }}
          onClearIssuer={() => { issuerFilter = ''; pageIndex = 0 }}
          onClearKeyAlgorithm={() => { keyAlgorithmFilter = ''; pageIndex = 0 }}
          onClearKeySize={() => { keySizeFilter = null; pageIndex = 0 }}
          onClearAll={clearAllFilters}
        />
      </div>
      <div class="vcv-results-actions">
        <button
          type="button"
          class="vcv-button vcv-button-secondary h-9"
          title={i18n.t('savedViewsTooltip', 'Save and reuse filter combinations')}
          onclick={() => (viewsOpen = true)}
        >
          {i18n.t('savedViewsButton', 'Views')}
        </button>
        {#if !isMobile.current}
          <button
            type="button"
            class="vcv-button vcv-button-icon"
            title={i18n.t('buttonDensity', 'Row density')}
            aria-label={i18n.t('buttonDensity', 'Row density')}
            aria-pressed={density.compact}
            onclick={density.toggle}
          >
            {#if density.compact}<Rows2 class="h-4 w-4" />{:else}<Rows3 class="h-4 w-4" />{/if}
          </button>
        {/if}
        {#if isMobile.current || showVaultMount}
        <div class="vcv-sort-control">
          <span id="vcv-sort-label" class="vcv-sort-control-label">{i18n.t('sortLabel', 'Sort')}</span>
          <Select.Root
            type="single"
            value={sortKey}
            onValueChange={(value) => value && setSortKey(value as SortKey)}
          >
            <Select.Trigger class="vcv-select vcv-sort-select h-9" aria-labelledby="vcv-sort-label">
              {sortKeyLabel}
            </Select.Trigger>
            <Select.Content>
              {#each SORT_OPTIONS as option (option.key)}
                <Select.Item value={option.key}>{option.label}</Select.Item>
              {/each}
            </Select.Content>
          </Select.Root>
          <button
            type="button"
            class="vcv-button vcv-button-icon vcv-sort-dir"
            data-direction={sortDir}
            aria-label={i18n.t('sortDirectionToggle', 'Toggle sort direction')}
            title={i18n.t('sortDirectionToggle', 'Toggle sort direction')}
            onclick={toggleSortDir}
          >
            {#if sortDir === 'asc'}<ArrowUp class="h-4 w-4" aria-hidden="true" />{:else}<ArrowDown class="h-4 w-4" aria-hidden="true" />{/if}
          </button>
        </div>
        {/if}
        {#key exportNonce}
          <Select.Root type="single" onValueChange={onExportSelect}>
            <Select.Trigger
              class="vcv-select vcv-export-select h-9"
              aria-label={i18n.t('buttonExport', 'Export')}
              disabled={certs.total === 0}
            >
              {i18n.t('buttonExport', 'Export')}
            </Select.Trigger>
            <Select.Content>
              <Select.Item value="csv">{i18n.t('exportCSV', 'Export CSV')}</Select.Item>
              <Select.Item value="json">{i18n.t('exportJSON', 'Export JSON')}</Select.Item>
            </Select.Content>
          </Select.Root>
        {/key}
      </div>
    </div>

    {#if isMobile.current}
      <CertMobileList
        certs={certs.certificates}
        loading={certs.loading}
        {initialLoad}
        hasInventory={certs.inventory.length > 0}
        {hasActiveFilters}
        {showVaultMount}
        {noVaultsConfigured}
        {noMountsConfigured}
        {refreshing}
        loadError={loadFailedEmpty ? certs.error : null}
        onRetry={() => void manualRefresh()}
        {statusMeta}
        {thresholds}
        onSelect={selectCert}
        onClearFilters={clearAllFilters}
      />
    {:else}
      <CertTable
        certs={certs.certificates}
        loading={certs.loading}
        {initialLoad}
        hasInventory={certs.inventory.length > 0}
        {hasActiveFilters}
        {showVaultMount}
        {noVaultsConfigured}
        {noMountsConfigured}
        {refreshing}
        loadError={loadFailedEmpty ? certs.error : null}
        onRetry={() => void manualRefresh()}
        compact={density.compact}
        {statusMeta}
        {thresholds}
        {sortKey}
        {sortDir}
        onSort={onHeaderSort}
        onSelect={selectCert}
        onClearFilters={clearAllFilters}
      />
    {/if}

    <PaginationBar
      {pageSize}
      {safePage}
      {totalPages}
      pageInfoText={firstLoadPending ? '' : pageInfoText()}
      onPageSizeChange={(size) => {
        pageSize = size
        pageIndex = 0
      }}
      onPrev={() => (pageIndex = Math.max(0, safePage - 1))}
      onNext={() => (pageIndex = Math.min(totalPages - 1, safePage + 1))}
      onFirst={() => (pageIndex = 0)}
      onLast={() => (pageIndex = Math.max(0, totalPages - 1))}
      onJump={(index) => (pageIndex = Math.max(0, Math.min(totalPages - 1, index)))}
    />
  </main>

  <footer class="vcv-footer" aria-label={i18n.t('footerLabel', 'Site information')}>
    <div class="vcv-footer-row">
      <nav class="vcv-footer-links">
        <a class="vcv-footer-link" href="https://github.com/julienhmmt/vcv" target="_blank" rel="noopener noreferrer">GitHub<span class="sr-only"> {i18n.t('opensInNewTab', '(opens in a new tab)')}</span></a>
        <span class="vcv-footer-sep" aria-hidden="true"></span>
        <a class="vcv-footer-link" href="https://github.com/julienhmmt/vcv/blob/main/LICENSE" target="_blank" rel="noopener noreferrer">{i18n.t('footerLicense', 'License')}<span class="sr-only"> {i18n.t('opensInNewTab', '(opens in a new tab)')}</span></a>
        <span class="vcv-footer-sep" aria-hidden="true"></span>
        <a class="vcv-footer-link" href="https://j.hommet.net/vcv" target="_blank" rel="noopener noreferrer">{i18n.t('footerMoreInfo', 'More info')}<span class="sr-only"> {i18n.t('opensInNewTab', '(opens in a new tab)')}</span></a>
      </nav>
    </div>
  </footer>
</div>

{#if certModalOpen}
  {#await import('$lib/components/CertDetailModal.svelte') then { default: CertDetailModal }}
    <CertDetailModal
      cert={selected}
      open={certModalOpen}
      onOpenChange={(value) => {
        certModalOpen = value
        if (!value) selected = null
      }}
      {thresholds}
    />
  {/await}
{/if}

{#if commandOpen}
  {#await import('$lib/components/CommandPalette.svelte') then { default: CommandPalette }}
    <CommandPalette
      open={commandOpen}
      onOpenChange={(value) => (commandOpen = value)}
      certs={certs.inventory}
      theme={theme.theme}
      onSelectCert={selectCert}
      onToggleStatus={toggleStatus}
      onToggleTheme={theme.toggle}
      onSetLang={(code) => void i18n.setLang(code)}
      onRefresh={() => void manualRefresh()}
      onExport={(format) => exportCerts(format)}
      onOpenSources={() => (mountModalOpen = true)}
    />
  {/await}
{/if}

{#if viewsOpen}
  {#await import('$lib/components/SavedViewsDialog.svelte') then { default: SavedViewsDialog }}
    <SavedViewsDialog
      open={viewsOpen}
      onOpenChange={(value) => (viewsOpen = value)}
      views={savedViews.views}
      current={currentSnapshot()}
      onSave={(name, snapshot) => {
        if (savedViews.save(name, snapshot)) {
          toast.warning(i18n.t('savedViewsEvicted', 'Saved view limit reached: the oldest view was removed.'))
        }
      }}
      onRemove={(id) => savedViews.remove(id)}
      onApply={applyView}
    />
  {/await}
{/if}

{#if mountModalOpen}
  {#await import('$lib/components/MountSelectorDialog.svelte') then { default: MountSelectorDialog }}
    <MountSelectorDialog
      open={mountModalOpen}
      onOpenChange={(value) => (mountModalOpen = value)}
      {allMounts}
      selected={mountFilter}
      onChange={(next) => {
        mountFilter = next
        pageIndex = 0
      }}
    />
  {/await}
{/if}
