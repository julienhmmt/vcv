<script lang="ts">
  import { Popover } from 'bits-ui'
  import SlidersHorizontal from '@lucide/svelte/icons/sliders-horizontal'
  import Moon from '@lucide/svelte/icons/moon'
  import Sun from '@lucide/svelte/icons/sun'
  import { getI18n } from '$lib/stores/i18n.svelte'
  import { LANGUAGES } from '$lib/stores/i18n.svelte'

  interface Props {
    autoRefreshSec?: number
    /** Leave empty to hide the auto-refresh row (admin has no inventory to refresh). */
    autoRefreshOptions?: number[]
    autoRefreshLabel?: (seconds: number) => string
    onAutoRefreshChange?: (seconds: number) => void
    dark: boolean
    onToggleTheme: () => void
    lang: string
    onLangChange: (code: string) => void
  }

  const { autoRefreshSec = 0, autoRefreshOptions = [], autoRefreshLabel = String, onAutoRefreshChange, dark, onToggleTheme, lang, onLangChange }: Props = $props()
  const i18n = getI18n()
  const uid = $props.id()
</script>

<Popover.Root>
  <Popover.Trigger
    class="vcv-button vcv-button-icon"
    title={i18n.t('headerSettings', 'Display and refresh settings')}
    aria-label={i18n.t('headerSettings', 'Display and refresh settings')}
  >
    <SlidersHorizontal class="h-4 w-4" aria-hidden="true" />
  </Popover.Trigger>
  <Popover.Portal>
    <Popover.Content class="vcv-settings-menu" sideOffset={8} align="end">
      {#if autoRefreshOptions.length > 0}
        <div class="vcv-settings-row">
          <label class="vcv-settings-label" for="vcv-auto-refresh-{uid}">{i18n.t('autoRefreshLabel', 'Auto-refresh')}</label>
          <select
            id="vcv-auto-refresh-{uid}"
            class="vcv-select vcv-settings-select"
            value={String(autoRefreshSec)}
            onchange={(event) => onAutoRefreshChange?.(Number((event.target as HTMLSelectElement).value))}
          >
            {#each autoRefreshOptions as seconds (seconds)}
              <option value={String(seconds)}>{autoRefreshLabel(seconds)}</option>
            {/each}
          </select>
        </div>
      {/if}
      <div class="vcv-settings-row">
        <label class="vcv-settings-label" for="vcv-lang-{uid}">{i18n.t('labelLanguage', 'Language')}</label>
        <select
          id="vcv-lang-{uid}"
          class="vcv-select vcv-settings-select"
          value={lang}
          onchange={(event) => onLangChange((event.target as HTMLSelectElement).value)}
        >
          {#each LANGUAGES as language (language.code)}
            <option value={language.code}>{language.name}</option>
          {/each}
        </select>
      </div>
      <div class="vcv-settings-row">
        <span class="vcv-settings-label">{i18n.t('buttonToggleTheme', 'Toggle dark mode')}</span>
        <button type="button" class="vcv-button vcv-button-secondary vcv-settings-theme" aria-pressed={dark} aria-label={i18n.t('buttonToggleTheme', 'Toggle dark mode')} onclick={onToggleTheme}>
          {#if dark}<Sun class="h-4 w-4" aria-hidden="true" />{:else}<Moon class="h-4 w-4" aria-hidden="true" />{/if}
        </button>
      </div>
    </Popover.Content>
  </Popover.Portal>
</Popover.Root>
