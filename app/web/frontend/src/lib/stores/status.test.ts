import { describe, it, expect, vi, beforeEach } from 'vitest'
import type { I18nStore } from '$lib/stores/i18n.svelte'

const { status } = vi.hoisted(() => ({ status: vi.fn() }))

vi.mock('$lib/api', () => ({
  api: { status },
  ApiError: class extends Error {},
}))

import { createStatusStore } from '$lib/stores/status.svelte'

const i18n = {
  t: (key: string, fallback?: string) => `translated:${key}:${fallback ?? ''}`,
} as unknown as I18nStore

describe('createStatusStore refresh errors', () => {
  beforeEach(() => {
    status.mockReset()
  })

  it('translates a non-API failure through i18n', async () => {
    status.mockRejectedValue(new TypeError('network down'))
    const store = createStatusStore(i18n)
    await store.refresh()
    expect(store.error).toBe('translated:statusLoadFailed:Failed to fetch status')
    expect(store.status).toBeNull()
  })
})
