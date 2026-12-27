# VaultCertsViewer 🔐

![GitHub Release](https://img.shields.io/github/v/release/julienhmmt/vcv?display_name=release&style=for-the-badge) ![GitHub License](https://img.shields.io/github/license/julienhmmt/vcv?style=for-the-badge)

VaultCertsViewer (vcv) is a lightweight web UI that lists and inspects certificates stored in one or more HashiCorp Vault or OpenBao PKI mounts, especially their expiration dates and SANs.

VaultCertsViewer can simultaneously monitor multiple PKI engines through a single interface, with a modal selector to choose which mounts to display. With its `settings.json` file configuration, VCV can connect to multiple Vault/OpenBao instances and PKI mounts.

**OpenBao compatible**: VCV works seamlessly with both HashiCorp Vault and OpenBao, as they share the same PKI API. Tested with OpenBao 2.4+ and Vault 1.20+ (as of 02/2026).

![Light mode](img/VaultCertsViewer-1.12.0-light.png)

## ✨ What it does?

- Discovers all certificates in one or more Vault/OpenBao PKI mounts and shows them in a searchable, filterable table.
- Multi-Vault support: connect to multiple Vault/OpenBao instances simultaneously.
- Multi-PKI engine support: enable or disable which PKI engines to display.
- Shows common names (CN) and SANs, their creation and **expiration** dates, and their status (valid / expired / revoked).
- Highlights certificates expiring soon with configurable thresholds (default: 7 days critical, 30 days warning).
- Status overview bar with clickable filter chips (valid / warning / critical / expired / revoked), plus filters by certificate type and days-to-expiry range.
- Saved filter views (up to 10, stored in the browser) and shareable URLs: filters, sort, page and the open certificate (`?cert=`) live in the query string.
- Command palette for quick actions (refresh, export, sources), row copy actions (name, serial), keyboard row navigation, and a compact row density.
- Certificate detail modal with a navigable signing chain; rendered as a sheet on mobile.
- UI language (en, fr, es, de, it) and theme (light/dark) selectors.
- Admin panel: web-based configuration management (optional, bcrypt-protected).
- Expiry webhooks for Discord, Matrix, Mattermost, Microsoft Teams, ntfy, Rocket.Chat, Slack or generic JSON, with routed targets per severity. See [ALERTING.md](ALERTING.md).
- Prometheus metrics: see [PROMETHEUS_METRICS.md](PROMETHEUS_METRICS.md).

## 🎯 Why it exists?

The native Vault/OpenBao UI is heavy and not convenient for quickly checking certificate expirations and details.

VaultCertsViewer gives platform and security teams a fast, **read-only** view of the Vault/OpenBao certificates inventory with only the essential information.

**Deployment note:** cert and metrics APIs are intentionally unauthenticated for private-network use. See [Security & deployment assumptions](app/README.md#security--deployment-assumptions) in `app/README.md`.

## 👥 Who should use it?

- Teams operating Vault/OpenBao PKI who need visibility on their certificates.
- Operators who want a ready-to-use browser view of their certificates.

## Pictures of the app

### Light mode

Main page:

![Main page](img/VaultCertsViewer-1.12.0-light.png)

Admin login:

![Admin login](img/VaultCertsViewer-1.12.0-login.png)

Admin panel:

![Admin panel](img/VaultCertsViewer-1.12.0-admin.png)

### Dark mode

Main page:

![Main page](img/VaultCertsViewer-1.12.0-dark.png)

## Certificate detail modal

![Certificate detail](img/VaultCertsViewer-1.12.0-detail-cert.png)

Signing authority (intermediate/root CA) view, one click away:

![Signing authority view](img/VaultCertsViewer-1.12.0-detail-cert-ca.png)

## Certificate sources selector

Choose which Vault/OpenBao instances and PKI mounts to display:

![Certificate sources selector](img/VaultCertsViewer-1.12.0-sources.png)

## 🚀 How to deploy and use for Hashicorp Vault

In Hashicorp Vault, create a read-only role and token for the API to reach the target PKI engines. For multiple mounts, you can either specify each mount explicitly or use wildcard patterns:

```bash
# Option 1: Explicit mounts (recommended for production). Replace 'pki' and 'pki2' with your actual mount names.
vault policy write vcv - <<'EOF'
path "pki/certs"    { capabilities = ["list"] }
path "pki/certs/*"  { capabilities = ["read","list"] }
path "pki2/certs"   { capabilities = ["list"] }
path "pki2/certs/*" { capabilities = ["read","list"] }
path "sys/health"   { capabilities = ["read"] }
EOF

# Option 2: Wildcard pattern (for dynamic environments). '+' matches any one-segment mount; '*' only works at the end of a path.
vault policy write vcv - <<'EOF'
path "+/certs"       { capabilities = ["list"] }
path "+/certs/*"     { capabilities = ["read","list"] }
path "sys/health"     { capabilities = ["read"] }
EOF

vault write auth/token/roles/vcv allowed_policies="vcv" orphan=true period="24h"
vault token create -role="vcv" -policy="vcv" -period="24h" -renewable=true
```

This dedicated token limits permissions to certificate listing/reading and is used in the `settings.json` file. VCV renews it automatically once half of its period has elapsed, through the `default` policy that every token gets.

## 🚀 How to deploy and use for OpenBao

In OpenBao, create a read-only role and token for the API to reach the target PKI engines. The commands are similar to Vault but use the `bao` CLI:

```bash
# Option 1: Explicit mounts (recommended for production). Replace 'pki' and 'pki2' with your actual mount names.
bao policy write vcv - <<'EOF'
path "pki/certs"    { capabilities = ["list"] }
path "pki/certs/*"  { capabilities = ["read","list"] }
path "pki2/certs"   { capabilities = ["list"] }
path "pki2/certs/*" { capabilities = ["read","list"] }
path "sys/health"   { capabilities = ["read"] }
EOF

# Option 2: Wildcard pattern (for dynamic environments). '+' matches any one-segment mount; '*' only works at the end of a path.
bao policy write vcv - <<'EOF'
path "+/certs"       { capabilities = ["list"] }
path "+/certs/*"     { capabilities = ["read","list"] }
path "sys/health"     { capabilities = ["read"] }
EOF

bao write auth/token/roles/vcv allowed_policies="vcv" orphan=true period="24h"
bao token create -role="vcv" -policy="vcv" -period="24h" -renewable=true
```

This dedicated token limits permissions to certificate listing/reading and is used in the `settings.json` file. VCV renews it automatically once half of its period has elapsed, through the `default` policy that every token gets.

## 🧩 Multi-PKI engine support

VaultCertsViewer can monitor multiple PKI engines simultaneously through a single web interface:

- **Mount selection**: Click the "Certificates sources" button in the header to open a modal showing all available PKI engines
- **Real-time counts**: Each mount displays a badge showing the number of certificates it contains
- **Flexible configuration**: Specify mounts using comma-separated values in `settings.json` (e.g., `pki,pki2,pki-prod`) or via the admin interface.
- **Multi-Vault support**: Connect to multiple Vault/OpenBao instances simultaneously via `settings.json`
- **Dashboard**: All selected mounts are aggregated in the same table, dashboard, and metrics
- **Server-side search**: Filtering as you type (debounced); search, filter, sort and paging run on `/api/certs`
- **Status filtering**: Click the status overview chips to filter by valid/warning/critical/expired/revoked
- **Expiry range**: Filter by minimum/maximum days to expiry
- **Partitioning**: Visualize certificate partitioning by expiration date
- **Pagination**: Configurable page size (25/50/100/all) with first/last and page-jump controls
- **Sort options**: Sort by vault, PKI mount, common name or expiration date

### 🐳 docker-compose

The recommended way to configure vcv is via a `settings.json` file.

1. Copy the example file and edit it:

```bash
cp settings.example.json settings.json
```

1. Mount it into the container under `/app/settings.json` and start:

```bash
docker compose up -d
```

If you set `app.logging.output` to `file` or `both`, you must mount a writable log path:

```bash
-v "$(pwd)/logs:/var/log/app:rw"
```

### 🐳 docker run

Start the container with this command:

```bash
docker run -d \
  -v "$(pwd)/settings.json:/app/settings.json:rw" \
  -v "$(pwd)/logs:/var/log/app:rw" \
  --cap-drop=ALL --read-only --security-opt no-new-privileges:true \
  -p 52000:52000 jhmmt/vcv:1.12.0
```

## 🔐 Vault/OpenBao TLS configuration

VCV supports configuring Vault/OpenBao TLS verification and custom CA bundles through `settings.json`.

Per Vault or OpenBao instance (`vaults[]`), you can configure:

- **`tls_ca_cert_base64`**: base64-encoded PEM CA bundle (preferred)
- **`tls_ca_cert`**: file path to a PEM CA bundle
- **`tls_ca_path`**: directory containing CA certs
- **`tls_server_name`**: TLS SNI server name override
- **`tls_insecure`**: disables TLS verification (development only)

Precedence rules:

- If `tls_ca_cert_base64` is set, it is used and `tls_ca_cert` / `tls_ca_path` are ignored.
- Otherwise, `tls_ca_cert` / `tls_ca_path` are used (if set).

Notes:

- Base64 is not encryption. Treat your `settings.json` as sensitive.
- The base64 value must encode the PEM bytes (one or multiple `-----BEGIN CERTIFICATE-----` blocks). Both standard and raw base64 encodings are accepted.
- To encode a certificate with base64: `cat path-to-cert.pem | base64 | tr -d '\n'`

## 🔀 Behind a reverse proxy

vcv speaks plain HTTP and expects a proxy in front to terminate TLS (nginx,
Caddy, Traefik, HAProxy, a Kubernetes ingress, an API gateway).

**Set `app.trust_proxy: true` in `settings.json`** when a proxy sits in front:

```json
{ "app": { "trust_proxy": true } }
```

With it, the CSRF target origin and the rate-limit keys are built from
`X-Forwarded-Host`, `X-Forwarded-Proto` and `X-Forwarded-For`. Without it,
every admin `POST`/`PUT`/`DELETE` through a proxy is rejected with **403**: the
browser says `https://vcv.example.com`, the app sees `http://` and the two
origins never match.

What each proxy must send:

| Proxy | Required |
| --- | --- |
| nginx | `proxy_set_header Host $http_host;` + `X-Forwarded-Host $http_host;` + `X-Forwarded-Proto $scheme;` |
| Caddy | nothing, `reverse_proxy` sets all three |
| Traefik | nothing, same |
| HAProxy | `http-request set-header X-Forwarded-Host %[req.hdr(Host)]` before any `Host` rewrite |
| Nginx Proxy Manager | terminate on **443**: it forwards `Host` without the port and no `X-Forwarded-Host` |

```nginx
location / {
  proxy_pass http://vcv:52000;
  proxy_set_header Host              $http_host;
  proxy_set_header X-Forwarded-Host  $http_host;
  proxy_set_header X-Forwarded-Proto $scheme;
  proxy_set_header X-Forwarded-For   $proxy_add_x_forwarded_for;
}
```

Things that bite:

- Enable `trust_proxy` only when the proxy **overwrites** those headers. If
  clients can reach vcv directly while it is `true`, they can spoof their
  address (rate-limit buckets) and skew the CSRF origin check.
- One hop only: the right-most `X-Forwarded-For` entry is used, so a chain
  (CDN -> load balancer -> ingress) needs the last proxy to overwrite, not
  append.
- Serve vcv at the **root**: the SPA calls `/api/...` with absolute paths, so a
  sub-path deployment (`/vcv/`) breaks. Strip the prefix at the proxy.
- Probes go through the proxy too: `/api/health` (liveness) and `/api/ready`
  (readiness). Both are exempt from rate limiting.

Working configs for every proxy above live in `dev/proxies/`, and
`make proxy-e2e` runs a Playwright suite through all of them.

## 🛠️ Administration panel

An administration panel lets you configure some settings of the application. It is accessible via the `/admin` route and is protected by a password. To enable the administration panel, you must include an `admin` section in your `settings.json` file with a bcrypt password hash.

The following settings can be configured in the administration panel:

- Certificate expiration thresholds
- CORS (no other origin allowed by default)
- Vault/OpenBao instances (address, port, token, TLS, PKI mounts)
- Metrics options (`per_certificate`, `enhanced_metrics`, pinned certificates)
- Notifications (webhook URL and service, routed `webhooks[]` with severity levels)

Saving shows whether a restart is needed: changes to thresholds, metrics options, CORS origins, and vault connection settings or display names only apply after a restart. Secrets (Vault tokens, webhook URLs, the admin password hash) are masked in the settings API; leave a masked field unchanged to keep the stored value. A new vault, or a vault whose address changes, needs a fresh token.

The `admin.password` field must contain a **bcrypt hash** (prefix `$2a$`, `$2b$`, or `$2y$`).

If the field is missing or not a bcrypt hash, the admin API is disabled and nobody can sign in on `/admin`.

## ⏱️ Certificate expiration thresholds

By default, VaultCertsViewer alerts on certificates expiring within **7 days** (critical) and **30 days** (warning). You can customize these thresholds in `settings.json` under `certificates.expiration_thresholds`.

```json
"certificates": {
  "expiration_thresholds": {
    "critical": 14,
    "warning": 60
  }
}
```

These values control:

- The color coding in the certificate table (red for critical, yellow for warning)
- The "expiring soon" count in the dashboard

## 🌍 Translations

The UI is localized in English, French, Spanish, German, and Italian. Language is selectable in the header or via `?lang=xx`.

## 📊 Export metrics to Prometheus

Metrics are exposed at `/metrics` endpoint. Expiration thresholds are configurable via `settings.json` and exposed as metrics.

**Core metrics:**

- vcv_certificates_total{vault_id, pki, status}
- vcv_certificates_expired_count
- vcv_certificates_expiring_soon_count{vault_id, pki, level} - Uses configured thresholds
- vcv_expiration_threshold_critical_days - Configured critical threshold
- vcv_expiration_threshold_warning_days - Configured warning threshold
- vcv_certificates_expiry_bucket{vault_id, pki, bucket} - Certificate distribution by time range
- vcv_vault_connected{vault_id}
- vcv_vault_list_certificates_success{vault_id}
- vcv_vault_list_certificates_error{vault_id}
- vcv_vault_list_certificates_duration_seconds{vault_id}
- vcv_certificates_partial_scrape{vault_id}
- vcv_vaults_configured
- vcv_pki_mounts_configured{vault_id}
- vcv_cache_size
- vcv_certificates_last_fetch_timestamp_seconds
- vcv_certificate_exporter_last_scrape_success
- vcv_certificate_exporter_last_scrape_duration_seconds

**Per-certificate metrics** (high cardinality, disabled by default):

- vcv_certificate_expiry_timestamp_seconds{certificate_id, common_name, status, vault_id, pki}
- vcv_certificate_days_until_expiry{certificate_id, common_name, status, vault_id, pki}

**Enhanced metrics** (default on, `metrics.enhanced_metrics`): certificate counts by issuer, by key type and size, weak-key count, SAN counts and buckets, age buckets, and issuance in the last 24h/7d/30d. Full reference: [PROMETHEUS_METRICS.md](PROMETHEUS_METRICS.md).

**Pinned certificate metrics**: set `metrics.pinned_certificates` to track specific certificate ids explicitly.

**Configuration:**

Enhanced metrics can be configured via `settings.json` file or the admin panel:

```json
{
  "metrics": {
    "per_certificate": false,
    "enhanced_metrics": true
  }
}
```

Complete metrics reference: [Complete metrics reference](PROMETHEUS_METRICS.md).

Example of metrics can be found in [METRICS_EXAMPLE.txt](METRICS_EXAMPLE.txt).

To scrape metrics, add this to your Prometheus configuration (example with VCV running on port 52000):

```yaml
scrape_configs:
  - job_name: vcv
    static_configs:
      - targets: ["<your-vcv-host>:52000"]
    metrics_path: /metrics
```

Do not forget to update the `targets` with your VCV host and port.

## 🛎️ Alerting with AlertManager

See [ALERTING.md](ALERTING.md) for alerting configuration.

### Security Features

- **Rate limiting**: Always on (300 requests/minute, exempting `/api/health`, `/api/ready`, `/metrics` and `/assets/*`); admin sign-in allows 5 failed attempts per 3 minutes per client IP (successful logins are not counted)
- **Audit log**: Admin sign-ins, settings saves, vault removals and cache invalidations are logged with client IP and outcome
- **CSRF protection**: Unsafe methods carrying cookies require a same-origin `Origin` or `Referer` (no tokens; cookieless clients such as automation are still allowed)
- **Security headers**: Includes HSTS, X-Frame-Options, X-Content-Type-Options, CSP
- **Request logging**: One log line per HTTP request, with its duration and a unique ID for correlation
- **Several replicas**: Admin sessions live in process memory. Use sticky sessions, and set `VCV_REPLICAS` to the replica count to get a reminder in the startup logs
- **Body size limits**: 1MB maximum request body size

## 🔎 More details

- Technical documentation: [app/README.md](app/README.md)
- API reference: `/api/openapi.json` on a running instance
- Changelog: [CHANGELOG.md](CHANGELOG.md)
- French overview: [README.fr.md](README.fr.md)
- Docker hub: [jhmmt/vcv](https://hub.docker.com/r/jhmmt/vcv)
- Source code: [github.com/julienhmmt/vcv](https://github.com/julienhmmt/vcv)
