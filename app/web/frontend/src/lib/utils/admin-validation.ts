import type { SettingsFile } from '$lib/types'

// Client-side mirror of validateSettings in internal/handlers/admin.go, so a
// rejected save is explained next to the field instead of after a round trip.

const DEFAULT_CRITICAL = 7
const DEFAULT_WARNING = 30

export type ThresholdIssue = 'range' | 'order'
export type VaultIssue = 'idRequired' | 'idDuplicate' | 'addressInvalid' | 'tokenRequired'

export interface VaultIssues {
  id?: 'idRequired' | 'idDuplicate'
  address?: 'addressInvalid'
  token?: 'tokenRequired'
}

export interface AdminIssues {
  threshold: ThresholdIssue | null
  webhookURL: boolean
  /** Row indexes of routed webhooks whose URL is unusable. */
  webhookRows: number[]
  /** Issues per vault index; absent entries are valid. */
  vaults: Record<number, VaultIssues>
  /** Number of highlighted fields, for the "fix N fields" summary. */
  count: number
}

export function isHttpURL(raw: string): boolean {
  try {
    const parsed = new URL(raw.trim())
    return (parsed.protocol === 'http:' || parsed.protocol === 'https:') && parsed.host !== ''
  } catch {
    return false
  }
}

function thresholdIssue(critical: number, warning: number): ThresholdIssue | null {
  const whole = (n: number): boolean => Number.isInteger(n) && n >= 0
  if (!whole(critical) || !whole(warning)) return 'range'
  // 0 means "unset": the server falls back to its defaults before comparing.
  const effectiveCritical = critical === 0 ? DEFAULT_CRITICAL : critical
  const effectiveWarning = warning === 0 ? DEFAULT_WARNING : warning
  return effectiveCritical >= effectiveWarning ? 'order' : null
}

export function validateAdminSettings(
  settings: SettingsFile,
  webhookURL: string,
  webhookRowURLs: { url: string; originalIndex?: number }[],
): AdminIssues {
  const { critical, warning } = settings.certificates.expiration_thresholds
  const threshold = thresholdIssue(critical, warning)

  const webhookURLBad = webhookURL.trim() !== '' && !isHttpURL(webhookURL)
  // A blank row URL is fine only when it points at a stored (masked) one.
  const webhookRows = webhookRowURLs.flatMap((row, index) => {
    const blank = row.url.trim() === ''
    const ok = blank ? row.originalIndex !== undefined : isHttpURL(row.url)
    return ok ? [] : [index]
  })

  const idCounts = new Map<string, number>()
  for (const vault of settings.vaults) {
    const id = vault.id.trim()
    if (id !== '') idCounts.set(id, (idCounts.get(id) ?? 0) + 1)
  }
  const vaults: Record<number, VaultIssues> = {}
  let vaultCount = 0
  settings.vaults.forEach((vault, index) => {
    const issues: VaultIssues = {}
    const id = vault.id.trim()
    if (id === '') issues.id = 'idRequired'
    else if ((idCounts.get(id) ?? 0) > 1) issues.id = 'idDuplicate'
    if (!isHttpURL(vault.address)) issues.address = 'addressInvalid'
    // Stored vaults keep their token when blank; only new ones must supply it.
    if (vault.original_id === undefined && (vault.token ?? '').trim() === '') issues.token = 'tokenRequired'
    const found = Object.keys(issues).length
    if (found > 0) {
      vaults[index] = issues
      vaultCount += found
    }
  })

  const count = (threshold ? 1 : 0) + (webhookURLBad ? 1 : 0) + webhookRows.length + vaultCount
  return { threshold, webhookURL: webhookURLBad, webhookRows, vaults, count }
}
