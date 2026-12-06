import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { certDisplayName, certExpiryLabel, type TranslateFn } from '$lib/utils/cert-label'
import type { Certificate } from '$lib/types'

/** English fallback translator that interpolates `{name}` placeholders. */
const en: TranslateFn = (key, fallback = key, params) =>
  Object.entries(params ?? {}).reduce(
    (acc, [name, value]) => acc.replaceAll(`{${name}}`, String(value)),
    fallback,
  )

function expiresInDays(days: number): string {
  return new Date(Date.now() + days * 86_400_000).toISOString()
}

function cert(overrides: Partial<Certificate> = {}): Certificate {
  return {
    id: 'v|m:1',
    serialNumber: 'aa:bb',
    commonName: 'web.example.com',
    sans: ['web.example.com', 'api.example.com'],
    certType: 'machine',
    createdAt: '2024-01-01T00:00:00Z',
    expiresAt: '2999-01-01T00:00:00Z',
    revoked: false,
    ...overrides,
  }
}

describe('certDisplayName', () => {
  it('returns the common name when present', () => {
    expect(certDisplayName(cert(), 'unnamed')).toBe('web.example.com')
  })

  it('falls back to the first SAN when common name is empty', () => {
    expect(certDisplayName(cert({ commonName: '', sans: ['api.example.com'] }), 'unnamed')).toBe('api.example.com')
  })

  it('falls back to the serial number when common name and SANs are empty', () => {
    expect(certDisplayName(cert({ commonName: '', sans: [], serialNumber: 'aa:bb' }), 'unnamed')).toBe('aa:bb')
  })

  it('falls back to the provided string when everything else is empty', () => {
    expect(certDisplayName(cert({ commonName: '', sans: [], serialNumber: '' }), 'unnamed')).toBe('unnamed')
  })

  it('treats a whitespace-only common name as empty', () => {
    expect(certDisplayName(cert({ commonName: '   ', sans: ['api.example.com'] }), 'unnamed')).toBe('api.example.com')
  })
})

describe('certExpiryLabel', () => {
  // Pin the clock to UTC midnight so the fractional-day offsets below land on the calendar days named in each case.
  beforeEach(() => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-06-17T00:00:00Z'))
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('shows 1d, not Expires today, for the 23:00Z to next-day 22:00Z case', () => {
    vi.setSystemTime(new Date('2026-12-06T23:00:00Z'))
    expect(certExpiryLabel(cert({ expiresAt: '2026-12-07T22:00:00Z' }), en)).toBe('1d')
  })

  const cases: { name: string; offsetDays: number; expected: string }[] = [
    { name: 'compact days ahead while valid', offsetDays: 5.5, expected: '5d' },
    { name: 'descriptive when expiring today', offsetDays: 0.5, expected: 'Expires today' },
    { name: 'singular when expired one day ago', offsetDays: -0.5, expected: 'Expired 1 day ago' },
    { name: 'plural when expired several days ago', offsetDays: -4.5, expected: 'Expired 5 days ago' },
  ]

  for (const { name, offsetDays, expected } of cases) {
    it(name, () => {
      expect(certExpiryLabel(cert({ expiresAt: expiresInDays(offsetDays) }), en)).toBe(expected)
    })
  }

  it('shows the unknown label for a malformed expiresAt instead of NaN days', () => {
    expect(certExpiryLabel(cert({ expiresAt: 'not-a-date' }), en)).toBe('Unknown')
  })

  it('uses the translator for localized output', () => {
    const fr: TranslateFn = (key, fallback = key, params) =>
      ({ daysRemainingShort: '{days}j', expiringToday: "Expire aujourd'hui", expiredDays: 'Expiré depuis {days} jours', expiredDaysSingular: 'Expiré depuis {days} jour' })[key]
        ?.replace('{days}', String(params?.days ?? '')) ?? fallback
    expect(certExpiryLabel(cert({ expiresAt: expiresInDays(3.5) }), fr)).toBe('3j')
    expect(certExpiryLabel(cert({ expiresAt: expiresInDays(-0.5) }), fr)).toBe('Expiré depuis 1 jour')
  })
})
