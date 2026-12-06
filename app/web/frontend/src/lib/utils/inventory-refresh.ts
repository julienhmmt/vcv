/** What triggered a certificate load: first mount, manual refresh button, or auto-refresh tick. */
export type LoadTrigger = 'initial' | 'manual' | 'auto'

/**
 * Whether a load should re-download the full inventory. Auto-refresh ticks only
 * refresh the visible page; mount scope changes are handled by their own effect.
 */
export function refetchesInventory(trigger: LoadTrigger): boolean {
  return trigger !== 'auto'
}
