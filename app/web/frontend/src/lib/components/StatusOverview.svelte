<script lang="ts">
  import { statusIcon } from '$lib/utils/cert-icons'
  import type { CertStatus } from '$lib/types'

  type StatusKey = 'valid' | 'warning' | 'critical' | 'expired' | 'revoked'

  interface Counts {
    valid: number
    warning: number
    critical: number
    expired: number
    revoked: number
  }

  interface Props {
    counts: Counts
    meta: Record<StatusKey, { label: string; desc: string }>
    statusFilters: StatusKey[]
    regionLabel: string
    onSelect: (key: StatusKey) => void
    /** True when the counts could not be loaded; shows a dash instead of a misleading 0. */
    unavailable?: boolean
  }

  const { counts, meta, statusFilters, regionLabel, onSelect, unavailable = false }: Props = $props()

  // Ascending severity. Revoked is an orthogonal state and sits last.
  const ORDER: StatusKey[] = ['valid', 'warning', 'critical', 'expired', 'revoked']
  // Only the time-bounded statuses carry a threshold worth surfacing inline.
  const WITH_DESC: StatusKey[] = ['warning', 'critical']

  const total = $derived(ORDER.reduce((sum, key) => sum + counts[key], 0))
  const share = (key: StatusKey): number => (unavailable || total === 0 ? 0 : (counts[key] / total) * 100)
</script>

<section class="vcv-overview" aria-label={regionLabel}>
  <!-- Proportion of the inventory per status; the chips below are the controls. -->
  <div class="vcv-posture" aria-hidden="true">
    {#if unavailable || total === 0}
      <span class="vcv-posture-seg vcv-posture-empty"></span>
    {:else}
      {#each ORDER as key (key)}
        {#if share(key) > 0}
          <span class={['vcv-posture-seg', `vcv-stat-${key}`, statusFilters.length > 0 && !statusFilters.includes(key) && 'vcv-posture-dim']} style:flex-grow={counts[key]}></span>
        {/if}
      {/each}
    {/if}
  </div>
  <div class="vcv-overview-stats" role="group" aria-label={regionLabel}>
    {#each ORDER as key (key)}
      {const Icon = $derived(statusIcon(key as CertStatus))}
      <button
        type="button"
        class={['vcv-stat', `vcv-stat-${key}`, statusFilters.includes(key) && 'vcv-stat-active']}
        aria-pressed={statusFilters.includes(key)}
        onclick={() => onSelect(key)}
      >
        <Icon class="vcv-stat-icon h-4 w-4" aria-hidden="true" />
        <span class="vcv-stat-text">
          <span class="vcv-stat-label">{meta[key].label}</span>
          {#if WITH_DESC.includes(key)}
            <span class="vcv-stat-desc">{meta[key].desc}</span>
          {/if}
        </span>
        <span class="vcv-stat-count">{unavailable ? '–' : counts[key]}</span>
      </button>
    {/each}
  </div>
</section>
