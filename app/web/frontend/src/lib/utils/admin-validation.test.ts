import { describe, it, expect } from 'vitest'
import { isHttpURL, validateAdminSettings } from './admin-validation'
import type { SettingsFile, VaultInstance } from '$lib/types'

function settings(critical = 7, warning = 30, vaults: VaultInstance[] = []): SettingsFile {
  return {
    app: { env: 'dev', port: 52000 },
    certificates: { expiration_thresholds: { critical, warning } },
    metrics: {},
    cors: {},
    notifications: {},
    vaults,
  }
}
const stored = (id: string): VaultInstance => ({ id, original_id: id, address: 'https://v.example:8200' })

describe('isHttpURL', () => {
  it.each([
    ['https://hooks.example.com/x', true],
    ['http://localhost:8200', true],
    ['ftp://example.com', false],
    ['example.com', false],
    ['', false],
    ['https://', false],
  ])('%s -> %s', (raw, expected) => expect(isHttpURL(raw)).toBe(expected))
})

describe('validateAdminSettings thresholds', () => {
  const run = (c: number, w: number) => validateAdminSettings(settings(c, w), '', []).threshold
  it('accepts a normal pair', () => expect(run(7, 30)).toBeNull())
  it('rejects critical >= warning', () => expect(run(30, 30)).toBe('order'))
  it('rejects negatives and fractions', () => {
    expect(run(-1, 30)).toBe('range')
    expect(run(7, 2.5)).toBe('range')
  })
  it('treats 0 as the server default before comparing', () => {
    expect(run(0, 0)).toBeNull()
    expect(run(0, 5)).toBe('order')
    expect(run(40, 0)).toBe('order')
  })
})

describe('validateAdminSettings webhooks', () => {
  it('flags a malformed main URL but allows blank', () => {
    expect(validateAdminSettings(settings(), 'nope', []).webhookURL).toBe(true)
    expect(validateAdminSettings(settings(), '  ', []).webhookURL).toBe(false)
  })
  it('allows a blank row only when it maps to a stored one', () => {
    const issues = validateAdminSettings(settings(), '', [
      { url: '', originalIndex: 0 },
      { url: '' },
      { url: 'https://ok.example' },
      { url: 'bad' },
    ])
    expect(issues.webhookRows).toEqual([1, 3])
  })
})

describe('validateAdminSettings vaults', () => {
  it('flags missing id, duplicates, bad address and a missing new token', () => {
    const issues = validateAdminSettings(
      settings(7, 30, [
        stored('a'),
        { ...stored('a'), original_id: 'a2' },
        { id: '', address: 'vault' },
      ]),
      '',
      [],
    )
    expect(issues.vaults[0]).toEqual({ id: 'idDuplicate' })
    expect(issues.vaults[1]).toEqual({ id: 'idDuplicate' })
    expect(issues.vaults[2]).toEqual({ id: 'idRequired', address: 'addressInvalid', token: 'tokenRequired' })
    expect(issues.count).toBe(5)
  })
  it('is clean for stored vaults with blank (masked) tokens', () => {
    expect(validateAdminSettings(settings(7, 30, [stored('a')]), '', []).count).toBe(0)
  })
})
