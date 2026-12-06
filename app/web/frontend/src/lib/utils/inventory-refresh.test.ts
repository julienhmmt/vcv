import { describe, expect, it } from 'vitest'
import { refetchesInventory } from './inventory-refresh'

describe('refetchesInventory', () => {
  it('refetches the full inventory on the initial load', () => {
    expect(refetchesInventory('initial')).toBe(true)
  })

  it('refetches the full inventory on an explicit manual refresh', () => {
    expect(refetchesInventory('manual')).toBe(true)
  })

  it('skips the full inventory on auto-refresh ticks', () => {
    expect(refetchesInventory('auto')).toBe(false)
  })
})
