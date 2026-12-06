import { describe, it, expect } from 'vitest'
import {
  daysUntilExpiry,
  calendarDaysUntilExpiry,
  certStatus,
  statusBadgeClass,
  rowClassForStatus,
  parseCertID,
} from '$lib/utils/cert-status'
import type { Certificate } from '$lib/types'

const NOW = new Date('2026-06-17T00:00:00Z')

function cert(expiresAt: string, revoked = false): Certificate {
  return {
    id: 'v|m:1',
    serialNumber: '1',
    commonName: 'c',
    sans: [],
    certType: 'machine',
    createdAt: '2024-01-01T00:00:00Z',
    expiresAt,
    revoked,
  }
}

describe('daysUntilExpiry', () => {
  it('counts whole days ahead and behind', () => {
    expect(daysUntilExpiry(cert('2026-06-27T00:00:00Z'), NOW)).toBe(10)
    expect(daysUntilExpiry(cert('2026-06-16T00:00:00Z'), NOW)).toBe(-1)
  })
})

describe('calendarDaysUntilExpiry', () => {
  it('counts UTC calendar days for an upcoming expiry the same day as the date shown', () => {
    // 23:00Z on 12-06 to 22:00Z on 12-07 is under 24h elapsed, but the expiry date is tomorrow.
    const late = new Date('2026-12-06T23:00:00Z')
    expect(calendarDaysUntilExpiry(cert('2026-12-07T22:00:00Z'), late)).toBe(1)
    expect(daysUntilExpiry(cert('2026-12-07T22:00:00Z'), late)).toBe(0)
  })

  it('reads Expires today (0) for a later same-day expiry', () => {
    const morning = new Date('2026-12-06T00:00:00Z')
    expect(calendarDaysUntilExpiry(cert('2026-12-06T12:00:00Z'), morning)).toBe(0)
  })

  it('keeps an expiry earlier the same day as expired (-1), not expiring today', () => {
    const afternoon = new Date('2026-12-06T23:00:00Z')
    expect(calendarDaysUntilExpiry(cert('2026-12-06T10:00:00Z'), afternoon)).toBe(-1)
    expect(certStatus(cert('2026-12-06T10:00:00Z'), undefined, afternoon)).toBe('expired')
  })

  it('returns NaN for an unparseable expiry', () => {
    expect(Number.isNaN(calendarDaysUntilExpiry(cert('not-a-date'), NOW))).toBe(true)
  })
})

describe('certStatus', () => {
  it('classifies by threshold with default 7/30', () => {
    expect(certStatus(cert('2026-09-01T00:00:00Z'), undefined, NOW)).toBe('valid') // >30d
    expect(certStatus(cert('2026-07-01T00:00:00Z'), undefined, NOW)).toBe('warning') // 14d
    expect(certStatus(cert('2026-06-20T00:00:00Z'), undefined, NOW)).toBe('critical') // 3d
    expect(certStatus(cert('2026-06-10T00:00:00Z'), undefined, NOW)).toBe('expired') // past
  })

  it('keeps the tier on elapsed days, matching server StatusAt, at 7d 1h', () => {
    // now 2026-12-06T23:00Z, expiry 2026-12-14T00:00Z: 7 elapsed days (critical), 8 calendar days in the label.
    const now = new Date('2026-12-06T23:00:00Z')
    const c = cert('2026-12-14T00:00:00Z')
    expect(daysUntilExpiry(c, now)).toBe(7)
    expect(calendarDaysUntilExpiry(c, now)).toBe(8)
    expect(certStatus(c, undefined, now)).toBe('critical')
  })

  it('revoked takes precedence over expiry', () => {
    expect(certStatus(cert('2026-09-01T00:00:00Z', true), undefined, NOW)).toBe('revoked')
  })

  it('treats the threshold boundary as inclusive', () => {
    expect(certStatus(cert('2026-06-24T00:00:00Z'), undefined, NOW)).toBe('critical') // exactly 7d
    expect(certStatus(cert('2026-07-17T00:00:00Z'), undefined, NOW)).toBe('warning') // exactly 30d
  })

  it('treats empty or unparseable expiresAt as expired', () => {
    expect(certStatus(cert(''), undefined, NOW)).toBe('expired')
    expect(certStatus(cert('not-a-date'), undefined, NOW)).toBe('expired')
    expect(Number.isNaN(daysUntilExpiry(cert(''), NOW))).toBe(true)
    expect(Number.isNaN(daysUntilExpiry(cert('not-a-date'), NOW))).toBe(true)
  })
})

describe('class helpers', () => {
  it('maps status to badge and row classes', () => {
    expect(statusBadgeClass('critical')).toBe('vcv-badge vcv-badge-critical')
    expect(rowClassForStatus('expired')).toBe('vcv-row-expired')
  })
})

describe('parseCertID', () => {
  it('splits vault|mount:serial', () => {
    expect(parseCertID('vault1|pki-int:0a:1b')).toEqual({
      vault: 'vault1',
      mount: 'pki-int',
      mountKey: 'vault1|pki-int',
    })
  })

  it('handles an id without a vault prefix', () => {
    expect(parseCertID('pki:serial')).toEqual({ vault: '', mount: 'pki', mountKey: 'pki' })
  })
})
