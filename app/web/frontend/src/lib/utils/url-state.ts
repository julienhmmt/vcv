import type { CertStatus } from '$lib/types'
import type { CertTypeFilter, SortDirection, SortKey } from '$lib/utils/cert-filter'

/** Serializable view state synced to the URL query string. */
export interface UrlState {
  search: string
  statusFilters: CertStatus[]
  certTypeFilter: CertTypeFilter
  mountFilter: string[] | null
  sortKey: SortKey
  sortDir: SortDirection
  pageSize: number | 'all'
  pageIndex: number
  /** Open certificate in the detail dialog; null = dialog closed. */
  certId: string | null
  /** Inclusive days-to-expiry range; null = unbounded. */
  minDays: number | null
  maxDays: number | null
  issuer: string
  keyAlgorithm: string
  keySize: number | null
}

export const VALID_STATUS: ReadonlySet<CertStatus> = new Set(['valid', 'warning', 'critical', 'expired', 'revoked'])
const VALID_CERT_TYPE: ReadonlySet<CertTypeFilter> = new Set(['all', 'machine', 'user', 'both', 'unknown'])
export const VALID_SORT_KEY: ReadonlySet<SortKey> = new Set(['commonName', 'expiresAt', 'vault', 'pki'])
const VALID_SORT_DIR: ReadonlySet<SortDirection> = new Set(['asc', 'desc'])
const VALID_PAGE_SIZE: ReadonlySet<number> = new Set([25, 50, 100])

/** Decode a URI component, returning the input unchanged when it is malformed (e.g. a lone `%`). */
function safeDecode(s: string): string {
  try {
    return decodeURIComponent(s)
  } catch {
    return s
  }
}

/** Read view state from the current URL, falling back to `defaults` for absent/invalid params. */
export function parseUrlState(defaults: UrlState, searchString = globalThis.location.search): UrlState {
  const params = new URLSearchParams(searchString)

  const statusRaw = (params.get('status') ?? '').split(',').filter(Boolean)
  const statusFilters = statusRaw.filter((s): s is CertStatus => VALID_STATUS.has(s as CertStatus))

  const certType = params.get('type')
  const certTypeFilter = VALID_CERT_TYPE.has(certType as CertTypeFilter)
    ? (certType as CertTypeFilter)
    : defaults.certTypeFilter

  const mountsRaw = params.get('mounts')
  const mountFilter =
    mountsRaw === null ? defaults.mountFilter : mountsRaw.split(',').map(safeDecode).filter(Boolean)

  const sortKey = params.get('sort')
  const sortDir = params.get('dir')

  const sizeRaw = params.get('size')
  let pageSize: number | 'all' = defaults.pageSize
  if (sizeRaw === 'all') pageSize = 'all'
  else if (sizeRaw !== null && VALID_PAGE_SIZE.has(Number(sizeRaw))) pageSize = Number(sizeRaw)

  const pageRaw = Number(params.get('page'))
  const pageIndex = Number.isInteger(pageRaw) && pageRaw > 0 ? pageRaw - 1 : defaults.pageIndex

  const certRaw = params.get('cert')

  const parseDays = (raw: string | null): number | null => {
    if (raw === null) return null
    const days = Number(raw)
    return Number.isInteger(days) && days >= 0 ? days : null
  }
  const rawKeySize = params.get('key_size')
  const parsedKeySize = rawKeySize && /^[1-9]\d*$/.test(rawKeySize) ? Number(rawKeySize) : null
  const keySize = parsedKeySize !== null && Number.isSafeInteger(parsedKeySize) ? parsedKeySize : null

  return {
    search: params.get('q') ?? defaults.search,
    statusFilters: statusFilters.length > 0 ? statusFilters : defaults.statusFilters,
    certTypeFilter,
    mountFilter,
    sortKey: VALID_SORT_KEY.has(sortKey as SortKey) ? (sortKey as SortKey) : defaults.sortKey,
    sortDir: VALID_SORT_DIR.has(sortDir as SortDirection) ? (sortDir as SortDirection) : defaults.sortDir,
    pageSize,
    pageIndex,
    certId: certRaw || null,
    minDays: parseDays(params.get('min_days')),
    maxDays: parseDays(params.get('max_days')),
    issuer: params.get('issuer') ?? defaults.issuer,
    keyAlgorithm: params.get('key_algorithm') ?? defaults.keyAlgorithm,
    keySize,
  }
}

/** Build a query string from view state, omitting params left at their default. */
export function serializeUrlState(state: UrlState, defaults: UrlState): string {
  const params = new URLSearchParams()

  if (state.search) params.set('q', state.search)
  if (state.statusFilters.length > 0) params.set('status', state.statusFilters.join(','))
  if (state.certTypeFilter !== defaults.certTypeFilter) params.set('type', state.certTypeFilter)
  if (state.mountFilter !== null) params.set('mounts', state.mountFilter.map(encodeURIComponent).join(','))
  if (state.sortKey !== defaults.sortKey) params.set('sort', state.sortKey)
  if (state.sortDir !== defaults.sortDir) params.set('dir', state.sortDir)
  if (state.pageSize !== defaults.pageSize) params.set('size', String(state.pageSize))
  if (state.pageIndex > 0) params.set('page', String(state.pageIndex + 1))
  if (state.certId) params.set('cert', state.certId)
  if (state.minDays !== null) params.set('min_days', String(state.minDays))
  if (state.maxDays !== null) params.set('max_days', String(state.maxDays))
  if (state.issuer) params.set('issuer', state.issuer)
  if (state.keyAlgorithm) params.set('key_algorithm', state.keyAlgorithm)
  if (state.keySize !== null) params.set('key_size', String(state.keySize))

  return params.toString()
}

/** Replace the URL query string in place without adding a history entry. */
export function writeUrlState(state: UrlState, defaults: UrlState): void {
  const query = serializeUrlState(state, defaults)
  const url = query ? `${globalThis.location.pathname}?${query}` : globalThis.location.pathname
  globalThis.history.replaceState(globalThis.history.state, '', url)
}
