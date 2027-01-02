<script lang="ts">
  import { Popover } from 'bits-ui'
  import Activity from '@lucide/svelte/icons/activity'
  import CircleAlert from '@lucide/svelte/icons/circle-alert'
  import CircleCheck from '@lucide/svelte/icons/circle-check'
  import { getI18n } from '$lib/stores/i18n.svelte'
  import type { StatusResponse } from '$lib/types'

  interface Props {
    status: StatusResponse | null
    loading: boolean
    onRefresh: () => void
  }

  const { status, loading, onRefresh }: Props = $props()
  const i18n = getI18n()

  const summary = $derived.by(() => {
    if (!status)
      return { text: i18n.t('statusConnecting', 'connecting…'), cls: 'vcv-status-state-neutral', up: 0, total: 0 }
    const total = status.vaults.length
    const up = status.vaults.filter((v) => v.connected).length
    return {
      text:
        total === 0
          ? i18n.t('statusNoVaults', 'no vaults')
          : total === 1
            ? status.vaults[0].display_name || status.vaults[0].id
            : i18n.t('footerVaultSummary', '{up}/{total} vaults', { up, total }),
      cls: total === 0 ? 'vcv-status-state-neutral' : up === total ? 'vcv-status-state-ok' : 'vcv-status-state-error',
      up,
      total,
    }
  })
</script>

<Popover.Root>
  <Popover.Trigger
    class="vcv-vault-status-pill {summary.cls}"
    aria-label="{i18n.t('modalVaultStatusTitle', 'Vault status')}: {summary.text}"
  >
    <Activity class="h-3.5 w-3.5" aria-hidden="true" />
    <span>{summary.text}</span>
    {#if loading}<span class="vcv-pulse" aria-hidden="true">·</span>{/if}
  </Popover.Trigger>
  <Popover.Portal>
    <Popover.Content
      class="bg-popover text-popover-foreground ring-foreground/10 w-72 rounded-lg shadow-md ring-1 z-50 outline-hidden vcv-hover-card"
      sideOffset={8}
      align="end"
    >
      <div class="vcv-hover-card-head">
        <span class="vcv-hover-card-title">{i18n.t('mountStatsVaults', 'Vaults')}</span>
        <button type="button" class="vcv-button vcv-button-small vcv-button-ghost" onclick={onRefresh}>
          {i18n.t('buttonRefresh', 'Refresh')}
        </button>
      </div>
      {#if status?.vaults?.length}
        <ul class="vcv-hover-card-list">
          {#each status.vaults as vault (vault.id)}
            <li class="vcv-hover-card-row">
              {#if vault.connected}
                <CircleCheck class="h-4 w-4" style="color: var(--vcv-status-valid-text)" aria-hidden="true" />
              {:else}
                <CircleAlert class="h-4 w-4" style="color: var(--vcv-status-critical-text)" aria-hidden="true" />
              {/if}
              <div class="vcv-hover-card-info">
                <span class="vcv-hover-card-name">{vault.display_name || vault.id}</span>
                {#if !vault.connected && vault.error}
                  <span class="vcv-hover-card-error">{vault.error}</span>
                {/if}
              </div>
            </li>
          {/each}
        </ul>
      {:else}
        <p class="vcv-hover-card-empty">{i18n.t('statusNoVaultsConfigured', 'No vaults configured.')}</p>
      {/if}
    </Popover.Content>
  </Popover.Portal>
</Popover.Root>
