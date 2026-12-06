import type { Certificate, CertStatus, ExpirationThresholds } from '$lib/types'

export const DEFAULT_THRESHOLDS: ExpirationThresholds = {
  critical: 7,
  warning: 30,
}

export function daysUntilExpiry(cert: Certificate, now: Date = new Date()): number {
  const expires = new Date(cert.expiresAt).getTime()
  if (!Number.isFinite(expires)) return Number.NaN
  return Math.floor((expires - now.getTime()) / (1000 * 60 * 60 * 24))
}

/** UTC midnight of the calendar day containing `date` (same zone formatDate uses). */
function utcDayStart(date: Date): number {
  return Date.UTC(date.getUTCFullYear(), date.getUTCMonth(), date.getUTCDate())
}

/**
 * Display-only day count for labels and countdowns: UTC calendar-day difference, so
 * "Expires today" and "1d" match the date shown. Expired or unknown expiry keeps the
 * elapsed-floor value. Tiers and filters must keep using daysUntilExpiry (matches the server).
 */
export function calendarDaysUntilExpiry(cert: Certificate, now: Date = new Date()): number {
  const elapsed = daysUntilExpiry(cert, now)
  if (Number.isNaN(elapsed) || elapsed < 0) return elapsed
  return (utcDayStart(new Date(cert.expiresAt)) - utcDayStart(now)) / (1000 * 60 * 60 * 24)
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
