<script lang="ts">
  import { Button } from '$lib/components/ui/button'
  import { api } from '$lib/api'
  import { getI18n } from '$lib/stores/i18n.svelte'
  import type { WebhookFormat, WebhookTestRequest } from '$lib/types'

  interface Props {
    /** Webhook as currently edited; the test uses it without saving. */
    webhook: WebhookTestRequest
    /** Accessible name of the webhook these controls belong to. */
    name: string
    testable: boolean
    onFormatChange: (format: WebhookFormat) => void
  }

  const { webhook, name, testable, onFormatChange }: Props = $props()

  const i18n = getI18n()

  const services: { format: WebhookFormat; label: string }[] = [
    { format: 'discord', label: 'Discord' },
    { format: 'matrix', label: 'Matrix (Hookshot)' },
    { format: 'mattermost', label: 'Mattermost' },
    { format: 'teams', label: 'Microsoft Teams' },
    { format: 'ntfy', label: 'ntfy' },
    { format: 'rocketchat', label: 'Rocket.Chat' },
    { format: 'slack', label: 'Slack' },
  ]

  const key = $derived(JSON.stringify(webhook))
  let testing = $state(false)
  // The result belongs to the webhook it was run for: any edit hides it.
  let result = $state<{ key: string; ok: boolean; text: string } | null>(null)
  const shown = $derived(result?.key === key ? result : null)

  async function test(): Promise<void> {
    const tested = key
    testing = true
    result = null
    try {
      const { delivered, status } = await api.adminTestWebhook(webhook)
      let text = i18n.t('adminWebhookTestSent', 'Test message sent.')
      if (!delivered) {
        text = status
          ? i18n.t('adminWebhookTestRefused', 'The service refused the message (status {status}).', { status: String(status) })
          : i18n.t('adminWebhookTestNoAnswer', 'No answer from this URL.')
      }
      result = { key: tested, ok: delivered, text }
    } catch {
      result = { key: tested, ok: false, text: i18n.t('adminWebhookTestFailed', 'The test could not be run.') }
    } finally {
      testing = false
    }
  }
</script>

<div class="ws-controls">
  <select
    class="vcv-select ws-select"
    aria-label="{name}: {i18n.t('adminWebhookService', 'Service')}"
    value={webhook.format}
    onchange={(event) => onFormatChange((event.target as HTMLSelectElement).value as WebhookFormat)}
  >
    <option value="">{i18n.t('adminWebhookServiceAuto', 'Detect from the URL')}</option>
    {#each services as service (service.format)}
      <option value={service.format}>{service.label}</option>
    {/each}
    <option value="json">{i18n.t('adminWebhookServiceJSON', 'Generic JSON')}</option>
  </select>
  <Button variant="outline" disabled={!testable || testing} onclick={() => void test()}>
    {testing ? i18n.t('adminWebhookTesting', 'Sending…') : i18n.t('adminWebhookTest', 'Send a test')}
  </Button>
  <p class={['ws-result', shown && !shown.ok && 'ws-result--error']} role="status">{shown?.text ?? ''}</p>
</div>

<style>
  .ws-controls {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.5rem;
  }

  .ws-select {
    flex: 0 1 14rem;
    min-width: 0;
    /* Same height as the button beside it. */
    height: 2rem;
    min-height: 2rem;
    padding-block: 0;
  }

  .ws-result {
    margin: 0;
    font-size: 0.8125rem;
    color: var(--vcv-color-muted);
  }

  .ws-result:empty {
    display: none;
  }

  .ws-result--error {
    font-weight: 500;
    color: var(--vcv-status-critical-text);
  }
</style>
