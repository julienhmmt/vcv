<script lang="ts">
  import { onMount } from 'svelte'
  import AdminLogin from '$lib/components/admin/AdminLogin.svelte'
  import AdminPanel from '$lib/components/admin/AdminPanel.svelte'
  import { Button } from '$lib/components/ui/button'
  import { createAdminStore } from '$lib/stores/admin.svelte'
  import { createThemeStore } from '$lib/stores/theme.svelte'
  import { createI18nStore, setI18nContext } from '$lib/stores/i18n.svelte'

  const i18n = setI18nContext(createI18nStore())
  const admin = createAdminStore(i18n)
  const theme = createThemeStore()

  // Hold the first paint until the session and translations are known, so a
  // signed-in admin never sees the login form flash by.
  let booting = $state(true)

  onMount(async () => {
    await Promise.all([admin.checkSession(), i18n.ready])
    booting = false
    if (admin.authenticated) {
      await admin.loadSettings()
    }
  })

  async function handleLogin(username: string, password: string): Promise<void> {
    const ok = await admin.login(username, password)
    if (ok) {
      await admin.loadSettings()
    }
  }
</script>

{#if booting}
  <div class="adm-boot" aria-busy="true">
    <span class="sr-only">{i18n.t('labelLoading', 'Loading…')}</span>
  </div>
{:else if !admin.authenticated}
  <AdminLogin loading={admin.loading} error={admin.error} onSubmit={handleLogin} />
{:else if admin.settings}
  <AdminPanel
    settings={admin.settings}
    statuses={admin.vaultStatuses}
    loading={admin.loading}
    error={admin.error}
    successMessage={admin.successMessage}
    restartRequired={admin.restartRequired}
    onSave={(next) => void admin.saveSettings(next)}
    onInvalidateCache={() => void admin.invalidateCache()}
    onLogout={() => void admin.logout()}
    onEdit={() => admin.clearMessages()}
    dark={theme.theme === 'dark'}
    onToggleTheme={theme.toggle}
    lang={i18n.lang}
    onLangChange={(code) => void i18n.setLang(code)}
  />
{:else if admin.error}
  <div class="adm-boot adm-boot-error" role="alert">
    <p>{admin.error}</p>
    <div class="adm-boot-actions">
      <Button type="button" onclick={() => void admin.loadSettings()} disabled={admin.loading}>
        {i18n.t('buttonRetry', 'Retry')}
      </Button>
      <Button type="button" variant="ghost" onclick={() => void admin.logout()}>
        {i18n.t('adminLogout', 'Sign out')}
      </Button>
    </div>
  </div>
{:else}
  <div class="adm-boot">
    <span>{i18n.t('labelLoading', 'Loading…')}</span>
  </div>
{/if}

<style>
  :global(html) {
    scroll-behavior: smooth;
  }

  .adm-boot {
    display: flex;
    align-items: center;
    justify-content: center;
    min-height: 100svh;
    font-size: 0.875rem;
    color: var(--vcv-color-muted);
    background: var(--vcv-color-bg);
  }

  .adm-boot-error {
    flex-direction: column;
    gap: 1rem;
    padding: 1.5rem;
    text-align: center;
    color: var(--vcv-status-critical-text);
  }

  .adm-boot-error p {
    max-width: 40ch;
    margin: 0;
    overflow-wrap: anywhere;
  }

  .adm-boot-actions {
    display: flex;
    gap: 0.5rem;
  }
</style>
