import type { Certificate, CertStatus, ExpirationThresholds } from '$lib/types'

export const DEFAULT_THRESHOLDS: ExpirationThresholds = {
  critical: 7,
  warning: 30,
}

const MS_PER_DAY = 1000 * 60 * 60 * 24

/** UTC midnight of the calendar day containing `date` (same zone formatDate uses). */
function utcDayStart(date: Date): number {
  return Date.UTC(date.getUTCFullYear(), date.getUTCMonth(), date.getUTCDate())
}

/**
 * Whole calendar days (UTC) until expiry. Already-expired certs keep the elapsed-time
 * count so an expiry earlier today still reads as expired, not "expires today".
 */
export function daysUntilExpiry(cert: Certificate, now: Date = new Date()): number {
  const expires = new Date(cert.expiresAt)
  if (!Number.isFinite(expires.getTime())) return Number.NaN
  if (expires.getTime() <= now.getTime()) {
    return Math.floor((expires.getTime() - now.getTime()) / MS_PER_DAY)
  }
  return (utcDayStart(expires) - utcDayStart(now)) / MS_PER_DAY
}

export function certStatus(
  cert: Certificate,
  thresholds: ExpirationThresholds = DEFAULT_THRESHOLDS,
  now: Date = new Date(),
): CertStatus {
  if (cert.revoked) return 'revoked'
  const days = daysUntilExpiry(cert, now)
  // Unknown expiry is treated as expired for safety (NaN never compares as < or <=).
  if (!Number.isFinite(days)) return 'expired'
  if (days < 0) return 'expired'
  if (days <= thresholds.critical) return 'critical'
  if (days <= thresholds.warning) return 'warning'
  return 'valid'
}

export function statusBadgeClass(status: CertStatus): string {
  switch (status) {
    case 'valid':
      return 'vcv-badge vcv-badge-valid'
    case 'warning':
      return 'vcv-badge vcv-badge-warning'
    case 'critical':
      return 'vcv-badge vcv-badge-critical'
    case 'expired':
      return 'vcv-badge vcv-badge-expired'
    case 'revoked':
      return 'vcv-badge vcv-badge-revoked'
  }
}

export function rowClassForStatus(status: CertStatus): string {
  return `vcv-row-${status}`
}

export interface CertParts {
  vault: string
  mount: string
  mountKey: string
}

export function parseCertID(id: string): CertParts {
  const parts = id.split('|')
  if (parts.length === 2) {
    const mountName = parts[1].split(':')[0]?.trim() ?? ''
    return { vault: parts[0], mount: mountName, mountKey: `${parts[0]}|${mountName}` }
  }
  const mountName = id.split(':')[0]?.trim() ?? ''
  return { vault: '', mount: mountName, mountKey: mountName }
}
