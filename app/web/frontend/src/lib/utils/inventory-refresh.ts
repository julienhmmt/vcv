/** What triggered a certificate load: first mount, manual refresh button, or auto-refresh tick. */
export type LoadTrigger = 'initial' | 'manual' | 'auto'

/** Auto-refresh re-downloads the full inventory at most once per this many auto intervals... */
export const INVENTORY_INTERVAL_MULTIPLIER = 5
/** ...and never more often than this floor, so short auto intervals stay cheap. */
export const INVENTORY_MIN_REFRESH_MS = 5 * 60_000

export interface InventoryRefreshInput {
  trigger: LoadTrigger
  /** Epoch ms of the last successful inventory fetch, or null if none yet. */
  lastInventoryAt: number | null
  /** Epoch ms of the current load; injected so the window is testable. */
  now: number
  /** Auto-refresh interval in seconds (only meaningful for the 'auto' trigger). */
  intervalSec: number
  /** True when the last inventory fetch failed; auto ticks must retry it. */
  hasInventoryError: boolean
  /** True when the inventory holds no certificates; auto ticks retry it too. */
  inventoryEmpty: boolean
}

/**
 * Whether a load should re-download the full inventory. Initial and manual loads
 * always do. Auto ticks skip it inside the cadence window, but refetch once the
 * last success is stale or the last attempt left the inventory broken or empty.
 */
export function shouldRefetchInventory(input: InventoryRefreshInput): boolean {
  if (input.trigger !== 'auto') return true
  if (input.hasInventoryError || input.inventoryEmpty) return true
  if (input.lastInventoryAt === null) return true
  const windowMs = Math.max(input.intervalSec * 1000 * INVENTORY_INTERVAL_MULTIPLIER, INVENTORY_MIN_REFRESH_MS)
  return input.now - input.lastInventoryAt >= windowMs
}
