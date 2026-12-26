# VaultCertsViewer alerting

Two independent alerting paths: a built-in webhook for teams without a
Prometheus/Alertmanager stack, and Prometheus metrics + Alertmanager rules
for teams that already have one. Use either, or both.

## Built-in webhook notifications

Set a webhook URL (Settings → Notifications in the admin panel, or
`notifications.webhook_url` in `settings.json`) and the server POSTs an
alert whenever a certificate crosses the warning or critical expiration
threshold — no browser tab needs to be open.
**Send a test** in the admin panel checks a URL before you save it.

### Services

Each service expects its own message body. Choose it in the admin panel, or
with `webhook_format` (main webhook) and `format` (routed webhooks):

| Service | Value | Webhook URL |
| --- | --- | --- |
| Slack | `slack` | Incoming webhook. Detected on `hooks.slack.com`. |
| Discord | `discord` | Channel webhook. Detected on `discord.com`. |
| Microsoft Teams | `teams` | From the Workflows app. Never detected: any Power Automate flow can use the same hosts. |
| Mattermost | `mattermost` | Incoming webhook |
| Rocket.Chat | `rocketchat` | Incoming integration |
| Matrix | `matrix` | Generic webhook of the [Hookshot](https://matrix-org.github.io/matrix-hookshot/latest/setup/webhooks.html) bridge. Matrix has no webhooks of its own. |
| ntfy | `ntfy` | Topic URL. Detected on `ntfy.sh`; choose it for your own server. |
| Anything else | `json` | Receives the generic JSON below. |

With no value, the service is detected from the URL, and an unknown URL gets
the generic JSON. Messages list up to 10 certificates with their expiry date,
vault and mount: those not alerted yet first, then the soonest to expire.

### Generic JSON

```json
{
  "text": "3 certificate(s) expiring within 7 days or fewer (critical)",
  "tier": "critical",
  "warning_count": 5,
  "critical_count": 3,
  "thresholds": { "warning_days": 30, "critical_days": 7 },
  "certificates": [
    { "id": "vault-main|pki:3f-a1", "common_name": "api.example.com", "expires_at": "2027-01-05T12:00:00Z" }
  ]
}
```

`certificates` holds every certificate of the current tier. A test message has
`"tier": "test"` and no certificates.

- **Cadence**: checked once on startup, then every 15 minutes.
- **No repeats**: one alert when certificates enter the warning window, then
  one for each certificate that becomes critical, even while another is still
  critical. Certificates that turn critical in the same check share one alert,
  whose counts cover every certificate. Nothing repeats while the situation
  stays the same. Once no certificate is in the warning window any more, the
  next one alerts again. State is kept in memory: a restart alerts again.
- **Failure handling**: a failed delivery (timeout, non-2xx, DNS failure) is
  retried immediately (3 attempts with backoff), then logged and retried on
  the next check; it never affects the rest of the app.
- **Treat the URL as a secret**: many providers (Slack, Discord) embed an
  auth token in the webhook path. The admin API masks it the same way it
  masks Vault tokens — blank on every read, and a blank/masked value on save
  preserves the stored URL rather than clearing it.

## Routed webhooks (multiple endpoints, severity filter)

`notifications.webhooks` adds routed targets alongside the legacy
`notifications.webhook_url` (which behaves as an all-tiers target; a URL
listed in both places delivers once):

```json
"notifications": {
  "webhook_url": "",
  "webhooks": [
    { "url": "https://ntfy.example.com/pki", "levels": ["critical"], "format": "ntfy" },
    { "url": "https://hooks.example.com/all-tiers" }
  ]
}
```

- `levels` gates delivery to `"warning"` and/or `"critical"`; empty means
  all tiers. Unknown levels are rejected at save time. A `["warning"]` target
  is alerted even while other certificates are critical, and lists only the
  certificates in the warning window.
- Tracking of sent alerts and immediate retries are per target: one failing
  endpoint does not delay or suppress the others, and only the failed one
  is retried on the next check.
- Routed URLs get the same secret treatment as the legacy URL (masked on
  read, blank/masked on save preserves the stored URL positionally; send an
  explicitly empty list to clear all routed targets).

## Prometheus and Alertmanager

If you are using AlertManager, you can create alerts based on these metrics.

Recommended approach:

- Prefer the aggregated metrics (`vcv_certificates_expiring_soon_count`, `vcv_certificates_total`) for alerting.
- Use the per-certificate metric only for debugging / drill-down (it is disabled by default because it can be high-cardinality).

Example alert rules (multi-vault friendly):

```yaml
- alert: VCVExporterScrapeFailed
  expr: vcv_certificate_exporter_last_scrape_success == 0
  for: 5m
  labels:
    severity: critical
  annotations:
    summary: "VCV exporter scrape failed"
    description: "The exporter could not list certificates on the last scrape."

- alert: VCVVaultDown_Global
  expr: vcv_vault_connected{vault_id="__all__"} == 0
  for: 5m
  labels:
    severity: critical
  annotations:
    summary: "At least one Vault is down"
    description: "The exporter cannot connect to one or more Vault instances."

- alert: VCVVaultDown
  expr: vcv_vault_connected{vault_id!="__all__"} == 0
  for: 5m
  labels:
    severity: critical
  annotations:
    summary: "Vault down ({{ $labels.vault_id }})"
    description: "The exporter cannot connect to Vault '{{ $labels.vault_id }}'."

- alert: VCVVaultListingError
  expr: vcv_vault_list_certificates_error{vault_id!="__all__"} == 1
  for: 5m
  labels:
    severity: critical
  annotations:
    summary: "Cannot list certificates ({{ $labels.vault_id }})"
    description: "Listing certificates failed for Vault '{{ $labels.vault_id }}'."

- alert: VCVPartialScrape
  expr: vcv_certificates_partial_scrape{vault_id="__all__"} == 1
  for: 5m
  labels:
    severity: warning
  annotations:
    summary: "VCV partial scrape"
    description: "At least one Vault failed during listing; aggregated counts may be incomplete."

- alert: VCVStaleInventory
  expr: time() - vcv_certificates_last_fetch_timestamp_seconds > 3600
  for: 10m
  labels:
    severity: warning
  annotations:
    summary: "VCV inventory is stale"
    description: "The exporter has not refreshed certificates for more than 1 hour."

- alert: VCVExpiringSoonCritical
  expr: sum by (vault_id, pki) (vcv_certificates_expiring_soon_count{level="critical"}) > 0
  labels:
    severity: critical
  annotations:
    summary: "Certificates expiring soon (critical)"
    description: "{{ $value }} certificates are expiring within the critical threshold (vault={{ $labels.vault_id }}, pki={{ $labels.pki }})."

- alert: VCVExpiringSoonWarning
  expr: sum by (vault_id, pki) (vcv_certificates_expiring_soon_count{level="warning"}) > 0
  labels:
    severity: warning
  annotations:
    summary: "Certificates expiring soon (warning)"
    description: "{{ $value }} certificates are expiring within the warning threshold (vault={{ $labels.vault_id }}, pki={{ $labels.pki }})."
```
