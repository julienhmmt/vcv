import { api, ApiError } from '$lib/api'
import type { I18nStore } from '$lib/stores/i18n.svelte'
import type { AdminVaultStatus, SettingsFile, VaultInstance } from '$lib/types'

/**
 * Prepare vaults for PUT /api/admin/settings.
 * Blank tokens so the backend keeps existing secrets (mergeVaultTokens).
 */
export function mapVaultsForPut(vaults: VaultInstance[]): VaultInstance[] {
  return vaults.map((v) => ({
    ...v,
    token: v.token && v.token.trim() !== '' ? v.token : '',
  }))
}

export interface AdminStore {
  readonly authenticated: boolean
  readonly settings: SettingsFile | null
  readonly vaultStatuses: AdminVaultStatus[]
  readonly loading: boolean
  readonly error: string | null
  readonly successMessage: string | null
  readonly restartRequired: boolean
  checkSession(): Promise<void>
  login(username: string, password: string): Promise<boolean>
  logout(): Promise<void>
  loadSettings(): Promise<void>
  saveSettings(settings: SettingsFile): Promise<boolean>
  addVault(): Promise<VaultInstance | null>
  invalidateCache(): Promise<void>
  clearMessages(): void
}

export function createAdminStore(i18n: I18nStore): AdminStore {
  let authenticated = $state(false)
  let settings = $state<SettingsFile | null>(null)
  let vaultStatuses = $state<AdminVaultStatus[]>([])
  let loading = $state(false)
  let error = $state<string | null>(null)
  let successMessage = $state<string | null>(null)
  // Set by a settings save that changed startup-only config; cleared on the next load.
  let restartRequired = $state(false)

  function loginError(err: unknown): string {
    if (err instanceof ApiError && err.status === 401) {
      return i18n.t('adminErrInvalidCredentials', 'Wrong username or password.')
    }
    if (err instanceof ApiError && err.status === 429) {
      return i18n.t('adminErrTooManyAttempts', 'Too many attempts. Try again in a few minutes.')
    }
    return i18n.t('adminErrLogin', 'Login failed')
  }

  // A 401 outside the login call means the session expired; fall back to the
  // sign-in screen with an explanation instead of failing every later action.
  function applyError(err: unknown, fallback: string): void {
    if (err instanceof ApiError && err.status === 401) {
      authenticated = false
      settings = null
      vaultStatuses = []
      error = i18n.t('adminSessionExpired', 'Your session expired. Sign in again.')
      return
    }
    error = err instanceof ApiError ? err.message : fallback
  }

  async function checkSession(): Promise<void> {
    try {
      const response = await api.adminSession()
      authenticated = response.authenticated
    } catch {
      authenticated = false
    }
  }

  async function login(username: string, password: string): Promise<boolean> {
    loading = true
    error = null
    try {
      const response = await api.adminLogin(username, password)
      authenticated = response.authenticated
      return authenticated
    } catch (err: unknown) {
      authenticated = false
      error = loginError(err)
      return false
    } finally {
      loading = false
    }
  }

  async function logout(): Promise<void> {
    try {
      await api.adminLogout()
      authenticated = false
      settings = null
      vaultStatuses = []
      restartRequired = false
      error = null
    } catch (err: unknown) {
      // Keep local session until server logout succeeds so a failed CSRF/network
      // call does not leave the user believing they are signed out.
      applyError(err, i18n.t('adminLogoutFailed', 'Logout failed'))
    }
  }

  async function loadSettings(): Promise<void> {
    loading = true
    error = null
    try {
      const response = await api.adminGetSettings()
      settings = {
        ...response.settings,
        vaults: response.settings.vaults.map((v) => ({ ...v, original_id: v.id })),
      }
      vaultStatuses = response.vault_statuses
      restartRequired = false
    } catch (err: unknown) {
      applyError(err, i18n.t('adminErrLoadSettings', 'Failed to load settings'))
    } finally {
      loading = false
    }
  }

  async function saveSettings(next: SettingsFile): Promise<boolean> {
    loading = true
    error = null
    successMessage = null
    try {
      // Never re-send stored tokens. The backend preserves the existing token
      // when the incoming token is empty (mergeVaultTokens), so only forward a
      // token the admin actually typed into the field.
      const toSend: SettingsFile = {
        ...next,
        vaults: mapVaultsForPut(next.vaults),
      }
      const response = await api.adminPutSettings(toSend)
      settings = {
        ...response.settings,
        vaults: response.settings.vaults.map((v) => ({ ...v, original_id: v.id })),
      }
      vaultStatuses = response.vault_statuses
      restartRequired = response.restart_required === true
      successMessage = i18n.t('adminSettingsSaved', 'Settings saved')
      return true
    } catch (err: unknown) {
      applyError(err, i18n.t('adminErrSaveSettings', 'Failed to save settings'))
      return false
    } finally {
      loading = false
    }
  }

  // Returns a blank vault for the caller to add to its unsaved working copy.
  // Never touches `settings`, so pending admin edits survive. Nothing is
  // persisted until the admin saves.
  async function addVault(): Promise<VaultInstance | null> {
    error = null
    try {
      const response = await api.adminAddVault()
      return response.vault
    } catch (err: unknown) {
      applyError(err, i18n.t('adminErrAddVault', 'Failed to add vault'))
      return null
    }
  }

  async function invalidateCache(): Promise<void> {
    error = null
    successMessage = null
    try {
      await api.adminInvalidateCache()
      successMessage = i18n.t('cacheInvalidated', 'Cache invalidated')
    } catch (err: unknown) {
      applyError(err, i18n.t('cacheInvalidateFailed', 'Failed to invalidate cache'))
    }
  }

  function clearMessages(): void {
    error = null
    successMessage = null
  }

  return {
    get authenticated() {
      return authenticated
    },
    get settings() {
      return settings
    },
    get vaultStatuses() {
      return vaultStatuses
    },
    get loading() {
      return loading
    },
    get error() {
      return error
    },
    get successMessage() {
      return successMessage
    },
    get restartRequired() {
      return restartRequired
    },
    checkSession,
    login,
    logout,
    loadSettings,
    saveSettings,
    addVault,
    invalidateCache,
    clearMessages,
  }
}
