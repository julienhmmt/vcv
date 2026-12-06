import { describe, expect, it } from 'vitest'
import {
  INVENTORY_MIN_REFRESH_MS,
  INVENTORY_INTERVAL_MULTIPLIER,
  shouldRefetchInventory,
  type InventoryRefreshInput,
} from './inventory-refresh'

const NOW = 10_000_000
const FRESH = { lastInventoryAt: NOW - 1_000, hasInventoryError: false, inventoryEmpty: false }

function input(overrides: Partial<InventoryRefreshInput>): InventoryRefreshInput {
  return { trigger: 'auto', now: NOW, intervalSec: 10, ...FRESH, ...overrides }
}

describe('shouldRefetchInventory', () => {
  it('always fetches on initial load', () => {
    expect(shouldRefetchInventory(input({ trigger: 'initial' }))).toBe(true)
  })

  it('always fetches on manual refresh', () => {
    expect(shouldRefetchInventory(input({ trigger: 'manual' }))).toBe(true)
  })

  it('fetches on auto when no inventory has ever been fetched', () => {
    expect(shouldRefetchInventory(input({ lastInventoryAt: null }))).toBe(true)
  })

  it('skips on auto while the last fetch is within the cadence window', () => {
    // 10s interval x 5 = 50s, floored to 5 min, so 4 min since last fetch is still inside.
    expect(shouldRefetchInventory(input({ lastInventoryAt: NOW - 4 * 60_000 }))).toBe(false)
  })

  it('fetches on auto once the last fetch is older than the cadence window', () => {
    expect(shouldRefetchInventory(input({ lastInventoryAt: NOW - 6 * 60_000 }))).toBe(true)
  })

  it('uses the interval multiple when it exceeds the 5 minute floor', () => {
    // 60s interval x 5 = 300s = 5 min; 10 min since last fetch is outside the window.
    const longInterval = { intervalSec: 60 }
    expect(shouldRefetchInventory(input({ ...longInterval, lastInventoryAt: NOW - 4 * 60_000 }))).toBe(false)
    expect(shouldRefetchInventory(input({ ...longInterval, lastInventoryAt: NOW - 10 * 60_000 }))).toBe(true)
  })

  it('fetches on auto when the previous inventory fetch failed', () => {
    expect(shouldRefetchInventory(input({ hasInventoryError: true }))).toBe(true)
  })

  it('fetches on auto when the inventory is empty', () => {
    expect(shouldRefetchInventory(input({ inventoryEmpty: true }))).toBe(true)
  })

  it('exposes the cadence constants used by the window', () => {
    expect(INVENTORY_INTERVAL_MULTIPLIER).toBe(5)
    expect(INVENTORY_MIN_REFRESH_MS).toBe(5 * 60_000)
  })
})
