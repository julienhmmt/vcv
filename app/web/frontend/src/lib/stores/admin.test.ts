import { describe, it, expect, vi, beforeEach } from 'vitest'
import type { SettingsFile, VaultInstance } from '$lib/types'

const {
  adminSession,
  adminLogin,
  adminLogout,
  adminGetSettings,
  adminPutSettings,
  adminAddVault,
  adminDeleteVault,
  adminInvalidateCache,
  ApiError,
} = vi.hoisted(() => {
  class ApiError extends Error {
    status: number
    constructor(status: number, message: string) {
      super(message)
      this.status = status
      this.name = 'ApiError'
    }
  }
  return {
    adminSession: vi.fn(),
    adminLogin: vi.fn(),
    adminLogout: vi.fn(),
    adminGetSettings: vi.fn(),
    adminPutSettings: vi.fn(),
    adminAddVault: vi.fn(),
    adminDeleteVault: vi.fn(),
    adminInvalidateCache: vi.fn(),
    ApiError,
  }
})

vi.mock('$lib/api', () => ({
  api: {
    adminSession,
    adminLogin,
    adminLogout,
    adminGetSettings,
    adminPutSettings,
    adminAddVault,
    adminDeleteVault,
    adminInvalidateCache,
  },
  ApiError,
}))

import { createAdminStore, mapVaultsForPut } from '$lib/stores/admin.svelte'
import type { I18nStore } from '$lib/stores/i18n.svelte'

const i18n = {
  t: (_key: string, fallback?: string) => fallback ?? _key,
} as unknown as I18nStore

function sampleSettings(vaults: VaultInstance[]): SettingsFile {
  return {
    app: { env: 'dev', port: 52000 },
    certificates: { expiration_thresholds: { critical: 7, warning: 30 } },
    metrics: {},
    cors: {},
    vaults,
  }
}

function sampleVault(overrides: Partial<VaultInstance> = {}): VaultInstance {
  return {
    id: 'vault1',
    address: 'https://vault.example',
    pki_mounts: ['pki'],
    ...overrides,
  }
}

beforeEach(() => {
  adminSession.mockReset()
  adminLogin.mockReset()
  adminLogout.mockReset()
  adminGetSettings.mockReset()
  adminPutSettings.mockReset()
  adminAddVault.mockReset()
  adminDeleteVault.mockReset()
  adminInvalidateCache.mockReset()
})

describe('mapVaultsForPut', () => {
  it('blanks undefined, empty, and whitespace-only tokens', () => {
    const vaults = [
      sampleVault({ token: undefined }),
      sampleVault({ id: 'v2', token: '' }),
      sampleVault({ id: 'v3', token: '   ' }),
    ]
    expect(mapVaultsForPut(vaults).map((v) => v.token)).toEqual(['', '', ''])
  })

  it('forwards a non-empty typed token', () => {
    const vaults = [sampleVault({ token: 'test-token-value' })]
    expect(mapVaultsForPut(vaults)[0]?.token).toBe('test-token-value')
  })
})

describe('createAdminStore', () => {
  it('checkSession sets authenticated from API true/false', async () => {
    const store = createAdminStore(i18n)
    adminSession.mockResolvedValueOnce({ authenticated: true })
    await store.checkSession()
    expect(store.authenticated).toBe(true)
    adminSession.mockResolvedValueOnce({ authenticated: false })
    await store.checkSession()
    expect(store.authenticated).toBe(false)
  })

  it('checkSession treats errors as unauthenticated', async () => {
    const store = createAdminStore(i18n)
    adminSession.mockRejectedValueOnce(new Error('network'))
    await store.checkSession()
    expect(store.authenticated).toBe(false)
  })

  it('login success authenticates; failure clears auth and sets error', async () => {
    const store = createAdminStore(i18n)
    adminLogin.mockResolvedValueOnce({ authenticated: true })
    expect(await store.login('admin', 'secret')).toBe(true)
    expect(store.authenticated).toBe(true)
    adminLogin.mockRejectedValueOnce(new ApiError(401, 'bad credentials'))
    expect(await store.login('admin', 'wrong')).toBe(false)
    expect(store.authenticated).toBe(false)
    expect(store.error).toBe('Wrong username or password.')
  })

  it('login reports the rate limit in the UI language', async () => {
    const store = createAdminStore(i18n)
    adminLogin.mockRejectedValueOnce(new ApiError(429, 'Too many attempts'))
    expect(await store.login('admin', 'wrong')).toBe(false)
    expect(store.error).toBe('Too many attempts. Try again in a few minutes.')
  })

  it('loadSettings stamps original_id on vaults', async () => {
    const store = createAdminStore(i18n)
    adminGetSettings.mockResolvedValueOnce({
      settings: sampleSettings([sampleVault({ id: 'primary' })]),
      vault_statuses: [{ id: 'primary', enabled: true, connected: true }],
    })
    await store.loadSettings()
    expect(store.settings?.vaults[0]).toMatchObject({ id: 'primary', original_id: 'primary' })
    expect(store.vaultStatuses).toEqual([{ id: 'primary', enabled: true, connected: true }])
  })

  it('saveSettings blanks empty tokens and forwards typed tokens', async () => {
    const store = createAdminStore(i18n)
    const next = sampleSettings([
      sampleVault({ id: 'a', token: undefined }),
      sampleVault({ id: 'b', token: '   ' }),
      sampleVault({ id: 'c', token: 'test-token-value' }),
    ])
    adminPutSettings.mockResolvedValueOnce({
      settings: sampleSettings([sampleVault({ id: 'a' }), sampleVault({ id: 'b' }), sampleVault({ id: 'c' })]),
      vault_statuses: [],
    })
    expect(await store.saveSettings(next)).toBe(true)
    expect(adminPutSettings).toHaveBeenCalledTimes(1)
    const sent = adminPutSettings.mock.calls[0]?.[0] as SettingsFile
    expect(sent.vaults.map((v) => v.token)).toEqual(['', '', 'test-token-value'])
    expect(store.successMessage).toBe('Settings saved')
  })

  it('saveSettings exposes restart_required and loadSettings clears it', async () => {
    const store = createAdminStore(i18n)
    const next = sampleSettings([sampleVault({ id: 'a' })])
    adminPutSettings.mockResolvedValueOnce({
      settings: next,
      vault_statuses: [],
      restart_required: true,
    })
    await store.saveSettings(next)
    expect(store.restartRequired).toBe(true)

    adminGetSettings.mockResolvedValueOnce({ settings: next, vault_statuses: [] })
    await store.loadSettings()
    expect(store.restartRequired).toBe(false)
  })

  it('logout clears authenticated state and settings', async () => {
    const store = createAdminStore(i18n)
    adminLogin.mockResolvedValueOnce({ authenticated: true })
    await store.login('admin', 'secret')
    adminGetSettings.mockResolvedValueOnce({
      settings: sampleSettings([sampleVault()]),
      vault_statuses: [],
    })
    await store.loadSettings()
    adminLogout.mockResolvedValueOnce(undefined)
    await store.logout()
    expect(store.authenticated).toBe(false)
    expect(store.settings).toBeNull()
    expect(store.vaultStatuses).toEqual([])
  })

  it('logout failure keeps authenticated and sets error', async () => {
    const store = createAdminStore(i18n)
    adminLogin.mockResolvedValueOnce({ authenticated: true })
    await store.login('admin', 'secret')
    adminGetSettings.mockResolvedValueOnce({
      settings: sampleSettings([sampleVault()]),
      vault_statuses: [],
    })
    await store.loadSettings()
    adminLogout.mockRejectedValueOnce(new ApiError(403, 'CSRF validation failed'))
    await store.logout()
    expect(store.authenticated).toBe(true)
    expect(store.settings).not.toBeNull()
    expect(store.error).toBe('CSRF validation failed')
  })

  it('invalidateCache sets successMessage on success', async () => {
    const store = createAdminStore(i18n)
    adminInvalidateCache.mockResolvedValueOnce(undefined)
    await store.invalidateCache()
    expect(store.successMessage).toBe('Cache invalidated')
    expect(store.error).toBeNull()
  })

  it('addVault returns the new vault and leaves settings untouched', async () => {
    const store = createAdminStore(i18n)
    adminGetSettings.mockResolvedValueOnce({ settings: sampleSettings([sampleVault()]), vault_statuses: [] })
    await store.loadSettings()
    const before = store.settings
    const added = sampleVault({ id: '', address: '' })
    adminAddVault.mockResolvedValueOnce({ key: 'k1', vault: added })
    expect(await store.addVault()).toEqual(added)
    expect(store.settings).toBe(before)
    expect(store.settings?.vaults).toHaveLength(1)
  })

  it('addVault returns null and sets the fallback error when the request fails', async () => {
    const store = createAdminStore(i18n)
    adminAddVault.mockRejectedValueOnce(new Error('boom'))
    expect(await store.addVault()).toBeNull()
    expect(store.error).toBe('Failed to add vault')
  })

  it('a 401 on save returns to sign-in with a session-expired message', async () => {
    adminPutSettings.mockRejectedValue(new ApiError(401, 'unauthorized'))
    const store = createAdminStore(i18n)
    await store.saveSettings(sampleSettings([]))
    expect(store.authenticated).toBe(false)
    expect(store.error).toBe('Your session expired. Sign in again.')
  })

  it('a 401 on login reports bad credentials, not an expired session', async () => {
    adminLogin.mockRejectedValue(new ApiError(401, 'bad credentials'))
    const store = createAdminStore(i18n)
    await store.login('a', 'b')
    expect(store.error).toBe('Wrong username or password.')
  })

  it('invalidateCache clears earlier feedback before reporting', async () => {
    adminInvalidateCache.mockRejectedValue(new ApiError(500, 'boom'))
    const store = createAdminStore(i18n)
    adminPutSettings.mockResolvedValue({ settings: sampleSettings([]), vault_statuses: [] })
    await store.saveSettings(sampleSettings([]))
    expect(store.successMessage).toBe('Settings saved')
    await store.invalidateCache()
    expect(store.successMessage).toBeNull()
    expect(store.error).toBe('boom')
  })
})
