<script lang="ts">
  import { onDestroy } from 'svelte'
  import { toast } from 'svelte-sonner'
  import Copy from '@lucide/svelte/icons/copy'
  import Hash from '@lucide/svelte/icons/hash'
  import Check from '@lucide/svelte/icons/check'
  import { getI18n } from '$lib/stores/i18n.svelte'
  import { copyToClipboard } from '$lib/utils/clipboard'

  interface Props {
    value: string
    /** Visible hint of what is copied: the name keeps the Copy glyph, the serial number gets #. */
    kind: 'name' | 'serial'
    /** Certificate the action belongs to; appended to the accessible name so rows are distinguishable. */
    subject?: string
  }

  const { value, kind, subject = '' }: Props = $props()
  const i18n = getI18n()

  const label = $derived(
    kind === 'name' ? i18n.t('labelCopyCommonName', 'Copy common name') : i18n.t('labelCopySerial', 'Copy serial number'),
  )
  const accessibleName = $derived(subject ? `${label}: ${subject}` : label)
  let done = $state(false)
  let timer: ReturnType<typeof setTimeout> | null = null

  async function copy(event: MouseEvent): Promise<void> {
    event.stopPropagation()
    if (!value) return
    if (!(await copyToClipboard(value))) {
      toast.error(i18n.t('copyFailed', 'Copy failed: clipboard unavailable'))
      return
    }
    toast.success(i18n.t('labelCopied', 'Copied!'))
    done = true
    if (timer) clearTimeout(timer)
    timer = setTimeout(() => (done = false), 1500)
  }

  onDestroy(() => {
    if (timer) clearTimeout(timer)
  })
</script>

<button type="button" class={['vcv-icon-action', done && 'vcv-icon-action-done']} aria-label={accessibleName} title={label} disabled={!value} onclick={copy}>
  {#if done}
    <Check class="h-3.5 w-3.5" aria-hidden="true" />
  {:else if kind === 'serial'}
    <Hash class="h-3.5 w-3.5" aria-hidden="true" />
  {:else}
    <Copy class="h-3.5 w-3.5" aria-hidden="true" />
  {/if}
</button>
