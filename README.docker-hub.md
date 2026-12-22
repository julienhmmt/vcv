# VaultCertsViewer 🔐

> Canonical docs: `README.md` (EN) + `README.fr.md` (FR) in this repo. This Docker Hub copy is a deployment-focused mirror — if they diverge, the repo READMEs win.

VaultCertsViewer (vcv) is a lightweight web UI that lists and inspects certificates stored in one or more HashiCorp Vault or OpenBao PKI mounts, especially their expiration dates and SANs.

OpenBao compatible: VCV works seamlessly with both HashiCorp Vault and OpenBao, as they share the same PKI API. Tested with OpenBao 2.4+ and Vault 1.20+ (as of 02/2026).

## ✨ What it does

- Discovers all certificates in Vault/OpenBao PKI mounts and shows them in a searchable, filterable table with server-side pagination (25/50/100/all)
- Multi-Vault support: connect to multiple Vault/OpenBao instances simultaneously
- Multi-PKI engine support with modal selector to choose which mounts to display
- Shows common names (CN), SANs, and certificate details with creation/expiration dates
- Status overview bar with clickable filter chips (valid/warning/critical/expired/revoked), plus filters by certificate type and days-to-expiry range
- Highlights certificates expiring soon with configurable thresholds (default: 7/30 days)
- Saved filter views and shareable URLs: filters, sort, page and the open certificate (`?cert=`) live in the query string
- Command palette for quick actions, row copy actions, keyboard navigation, compact row density
- Certificate detail modal with a navigable signing chain; rendered as a sheet on mobile
- Real-time Vault connection status with header indicator
- Multi-language support (en, fr, es, de, it) and dark/light theme
- Admin panel for web-based configuration management (optional, bcrypt-protected) with audit log
- Expiry webhooks for Discord, Matrix, Mattermost, Microsoft Teams, ntfy, Rocket.Chat, Slack or generic JSON, with routed targets per severity
- Prometheus metrics endpoint with enhanced metrics and per-certificate options
- OpenAPI spec served at `/api/openapi.json`
- Security hardened: rate limiting (300 req/min), CSRF protection, security headers

## 🚀 Quick start

### Hashicorp Vault

Option 1: Explicit mounts (recommended for production):

```bash
vault policy write vcv - <<'EOF'
path "pki/certs"    { capabilities = ["list"] }
path "pki/certs/*"  { capabilities = ["read","list"] }
path "pki2/certs"   { capabilities = ["list"] }
path "pki2/certs/*" { capabilities = ["read","list"] }
path "sys/health"   { capabilities = ["read"] }
EOF

vault write auth/token/roles/vcv allowed_policies="vcv" orphan=true period="24h"
vault token create -role="vcv" -policy="vcv" -period="24h" -renewable=true
```

Option 2: Wildcard pattern (for dynamic environments). `+` matches any one-segment mount; `*` only works at the end of a path:

```bash
vault policy write vcv - <<'EOF'
path "+/certs"       { capabilities = ["list"] }
path "+/certs/*"     { capabilities = ["read","list"] }
path "sys/health"    { capabilities = ["read"] }
EOF

vault write auth/token/roles/vcv allowed_policies="vcv" orphan=true period="24h"
vault token create -role="vcv" -policy="vcv" -period="24h" -renewable=true
```

### OpenBao

Option 1: Explicit mounts (recommended for production):

```bash
bao policy write vcv - <<'EOF'
path "pki/certs"    { capabilities = ["list"] }
path "pki/certs/*"  { capabilities = ["read","list"] }
path "pki2/certs"   { capabilities = ["list"] }
path "pki2/certs/*" { capabilities = ["read","list"] }
path "sys/health"   { capabilities = ["read"] }
EOF

bao write auth/token/roles/vcv allowed_policies="vcv" orphan=true period="24h"
bao token create -role="vcv" -policy="vcv" -period="24h" -renewable=true
```

Option 2: Wildcard pattern (for dynamic environments). `+` matches any one-segment mount; `*` only works at the end of a path:

```bash
bao policy write vcv - <<'EOF'
path "+/certs"       { capabilities = ["list"] }
path "+/certs/*"     { capabilities = ["read","list"] }
path "sys/health"    { capabilities = ["read"] }
EOF

bao write auth/token/roles/vcv allowed_policies="vcv" orphan=true period="24h"
bao token create -role="vcv" -policy="vcv" -period="24h" -renewable=true
```

## 📋 Configuration

Create a `settings.json` file:

```json
{
  "app": {
    "env": "prod",
    "port": 52000,
    "logging": {
      "level": "info",
      "format": "json",
      "output": "stdout"
    }
  },
  "certificates": {
    "expiration_thresholds": {
      "critical": 7,
      "warning": 30
    }
  },
  "metrics": {
    "per_certificate": false,
    "enhanced_metrics": true
  },
  "cors": {
    "enabled": false,
    "allowed_origins": []
  },
  "vaults": [
    {
      "id": "main",
      "enabled": true,
      "display_name": "Main Vault",
      "address": "https://vault.example.com:8200",
      "token": "s.REPLACE_ME",
      "pki_mounts": ["pki", "pki2"],
      "tls_insecure": false
    }
  ]
}
```

## 🐳 Docker compose

```yaml
services:
  vcv:
    image: jhmmt/vcv:1.11.0
    container_name: vcv
    restart: unless-stopped
    ports:
      - "52000:52000"
    volumes:
      - ./settings.json:/app/settings.json:rw
```

```bash
docker compose up -d
```

## 🐳 Docker run

```bash
docker run -d \
  --name vcv \
  -v "$(pwd)/settings.json:/app/settings.json:rw" \
  --cap-drop=ALL --read-only --security-opt no-new-privileges:true \
  -p 52000:52000 jhmmt/vcv:1.11.0
```

## 🔐 TLS configuration

VCV supports custom CA bundles and TLS settings per Vault instance through `settings.json`:

- `tls_ca_cert_base64`: base64-encoded PEM CA bundle (preferred)
- `tls_ca_cert`: file path to PEM CA bundle
- `tls_ca_path`: directory containing CA certs
- `tls_server_name`: TLS SNI server name override
- `tls_insecure`: disable TLS verification (dev only)

Precedence: `tls_ca_cert_base64` overrides `tls_ca_cert`/`tls_ca_path`.

## 🔀 Behind a reverse proxy

VCV speaks plain HTTP and expects a proxy in front to terminate TLS. Set
`"trust_proxy": true` in the `app` section of `settings.json` when a proxy sits
in front, and make sure it forwards the original host and scheme:

```nginx
location / {
  proxy_pass http://vcv:52000;
  proxy_set_header Host              $http_host;
  proxy_set_header X-Forwarded-Host  $http_host;
  proxy_set_header X-Forwarded-Proto $scheme;
}
```

Without `trust_proxy` (or without those headers) every admin `POST`/`PUT`/`DELETE`
through the proxy is rejected with **403**. Caddy and Traefik send the headers by
default; HAProxy and Nginx Proxy Manager need them set explicitly. Serve VCV at
the root: the SPA calls `/api/...` with absolute paths, so a `/vcv/` sub-path
does not work. Full details, including a per-proxy table: see the
[main README](https://github.com/julienhmmt/vcv#-behind-a-reverse-proxy).

## 📊 Prometheus metrics

VCV exposes metrics at `/metrics` endpoint with comprehensive certificate monitoring:

**Key metrics:**

- `vcv_certificates_total{vault_id, pki, status}` - Certificate counts by status
- `vcv_certificates_expiring_soon_count{vault_id, pki, level}` - Expiring certificates
- `vcv_vault_connected{vault_id}` - Connection status
- `vcv_certificates_last_fetch_timestamp_seconds` - Last successful scrape

**Configuration:**

```json
"metrics": {
  "per_certificate": false,    // High cardinality metrics
  "enhanced_metrics": true     // Detailed bucket metrics
}
```

## 🎛️ Admin panel (optional)

To enable the administration panel, you have to edit the `settings.json` file and write the admin bcrypt hash password in the `admin.password` field.

```json
...
  "admin": {
    "password": "$2y$10$.changeme"
  },
...
```

Also, do not forget to make the `settings.json` file read-write, to be able to edit and save parameters.

```yaml
volumes:
  - ./settings.json:/app/settings.json:rw
```

## 🌍 Features

- **Multi-Vault support**: Connect to multiple Vault/OpenBao instances simultaneously
- **Multi-PKI engine**: Monitor multiple PKI mounts with modal selector and certificate counts
- **Server-side search/filter/sort**: Fast even with large inventories; table virtualized beyond 100 rows
- **Status filtering**: Clickable overview chips, certificate type and days-to-expiry range filters
- **Saved views & deep links**: Up to 10 saved filter views; shareable URLs including the open certificate
- **Pagination**: Configurable page sizes (25/50/100/all) with first/last and page jump
- **Sort options**: By vault, PKI mount, common name, creation/expiration dates
- **Real-time status**: Live Vault connection monitoring with header indicator
- **Expiry webhooks**: alerts on warning/critical threshold crossings, routed per severity
- **Internationalization**: 5 languages with URL parameter support (?lang=xx)
- **Configurable thresholds**: Custom expiration thresholds (critical/warning)
- **Admin panel**: Web-based configuration management (bcrypt-protected) with audit log
- **Prometheus metrics**: Built-in metrics endpoint with enhanced options
- **Read-only container**: Supports running with minimal privileges

## 📚 Documentation

Full documentation available on [GitHub](https://github.com/julienhmmt/vcv)

## 🏷️ Tags

- `jhmmt/vcv:1.11.0` - Latest stable release
- `jhmmt/vcv:latest` - Always latest version
- `jhmmt/vcv:beta` - Development build
