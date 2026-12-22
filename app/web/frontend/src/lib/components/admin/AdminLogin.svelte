<script lang="ts">
  import ShieldCheck from '@lucide/svelte/icons/shield-check'
  import { Button } from '$lib/components/ui/button'
  import { Input } from '$lib/components/ui/input'
  import { Label } from '$lib/components/ui/label'
  import { getI18n } from '$lib/stores/i18n.svelte'

  interface Props {
    loading: boolean
    error: string | null
    onSubmit: (username: string, password: string) => void
  }

  const { loading, error, onSubmit }: Props = $props()
  const i18n = getI18n()

  let username = $state('')
  let password = $state('')

  function submit(event: SubmitEvent): void {
    event.preventDefault()
    if (loading) return
    onSubmit(username, password)
    password = ''
  }
</script>

<main class="admin-login-root">
  <div class="admin-login-card">
    <div class="admin-login-brand">
      <span class="vcv-brand-mark" aria-hidden="true">
        <ShieldCheck class="h-5 w-5" />
      </span>
      <h1 class="admin-login-title">{i18n.t('adminTitle', 'VaultCertsViewer Admin')}</h1>
    </div>

    <form class="admin-login-form" onsubmit={submit} autocomplete="on">
      <div class="admin-login-field">
        <Label for="username" class="admin-login-label">{i18n.t('adminUsername', 'Username')}</Label>
        <Input
          id="username"
          type="text"
          autocapitalize="off"
          spellcheck={false}
          bind:value={username}
          required
          autocomplete="username"
        />
      </div>

      <div class="admin-login-field">
        <Label for="password" class="admin-login-label">{i18n.t('adminPassword', 'Password')}</Label>
        <Input
          id="password"
          type="password"
          bind:value={password}
          required
          autocomplete="current-password"
        />
      </div>

      {#if error}
        <p class="admin-login-error" role="alert">{error}</p>
      {/if}

      <Button type="submit" size="lg" class="admin-login-submit" disabled={loading}>
        {loading ? i18n.t('adminSigningIn', 'Signing in…') : i18n.t('adminLogin', 'Sign In')}
      </Button>

    </form>
  </div>
  <a href="/" class="admin-login-back">{i18n.t('adminBackToVCV', 'Back to VCV')}</a>
</main>

<style>
  .admin-login-root {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 1.25rem;
    min-height: 100svh;
    padding: 2rem 1rem;
    background: var(--vcv-color-bg);
  }

  .admin-login-card {
    width: 100%;
    max-width: 24rem;
    padding: 2rem;
    border: 1px solid var(--vcv-color-border);
    border-radius: var(--vcv-radius-lg);
    background: var(--vcv-color-surface);
    box-shadow: var(--vcv-shadow-card);
  }

  .admin-login-brand {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    margin-bottom: 1.75rem;
  }

  .admin-login-title {
    margin: 0;
    font-size: 1.0625rem;
    font-weight: 600;
    line-height: 1.3;
    color: var(--vcv-color-text-strong);
  }

  .admin-login-form {
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }

  .admin-login-field {
    display: flex;
    flex-direction: column;
    gap: 0.375rem;
  }

  :global(.admin-login-label) {
    font-size: 0.8125rem;
    font-weight: 500;
    color: var(--vcv-color-text);
  }

  .admin-login-root :global([data-slot='input']) {
    height: 2.25rem;
  }

  .admin-login-error {
    margin: 0;
    padding: 0.5rem 0.75rem;
    border: 1px solid var(--vcv-color-danger-border);
    border-radius: var(--vcv-radius-md);
    background: var(--vcv-color-danger-surface-soft);
    font-size: 0.8125rem;
    color: var(--vcv-color-danger-text);
  }

  :global(.admin-login-submit) {
    width: 100%;
    margin-top: 0.5rem;
  }

  .admin-login-back {
    padding: 0.25rem 0.5rem;
    border-radius: var(--vcv-radius-sm);
    font-size: 0.8125rem;
    color: var(--vcv-color-muted);
    text-decoration: none;
  }

  .admin-login-back:hover {
    color: var(--vcv-color-text);
    text-decoration: underline;
    text-underline-offset: 2px;
  }

  @media (pointer: coarse) {
    .admin-login-root :global([data-slot='input']),
    .admin-login-root :global([data-slot='button']) {
      height: 2.75rem;
    }
  }
</style>
