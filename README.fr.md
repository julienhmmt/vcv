# VaultCertsViewer 🔐

![GitHub Release](https://img.shields.io/github/v/release/julienhmmt/vcv?display_name=release&style=for-the-badge) ![GitHub License](https://img.shields.io/github/license/julienhmmt/vcv?style=for-the-badge)

VaultCertsViewer (vcv) est une interface web légère qui permet de lister et de consulter les certificats stockés dans un ou plusieurs coffres PKI HashiCorp Vault ou OpenBao. Elle affiche notamment les noms communs, les SAN et surtout les dates d'expiration des certificats.

VaultCertsViewer (vcv) peut surveiller simultanément plusieurs moteurs PKI via une seule interface, avec un sélecteur modal pour choisir les montages à afficher. Grâce au fichier de configuration `settings.json`, VCV peut se connecter à plusieurs instances Vault/OpenBao et montages PKI.

**Compatible avec OpenBao** : VCV fonctionne avec HashiCorp Vault et OpenBao, car ils partagent la même API PKI. Testé avec OpenBao 2.4+ et Vault 1.20+ (au 02/2026).

![Mode clair](img/VaultCertsViewer-1.12.0-light.png)

## ✨ Quelles sont les fonctionnalités ?

- Découvre tous les certificats d'un ou plusieurs moteurs PKI dans Vault/OpenBao et les affiche dans un tableau filtrable et recherchable.
- Support multi-Vault : connexion simultanée à plusieurs instances Vault/OpenBao.
- Support multi-moteurs PKI : activez ou désactivez les moteurs PKI désirés.
- Affichage des noms communs (CN) et des SANs des certificats, leurs dates de création et d'**expiration**, leur statut (valide / expiré / révoqué).
- Met en avant les certificats qui expirent bientôt avec des seuils configurables (par défaut : 7 jours critique, 30 jours avertissement).
- Barre de synthèse des statuts avec pastilles cliquables (valide / avertissement / critique / expiré / révoqué), plus filtres par type de certificat et par plage de jours avant expiration.
- Vues de filtres enregistrées (jusqu'à 10, stockées dans le navigateur) et URL partageables : filtres, tri, page et certificat ouvert (`?cert=`) sont dans l'URL.
- Palette de commandes (actualiser, exporter, sources), actions de copie par ligne (nom, numéro de série), navigation clavier et densité compacte.
- Détail du certificat avec navigation dans la chaîne de signature ; affiché en feuille sur mobile.
- Choix de la langue (en, fr, es, de, it) et du thème (clair/sombre).
- Panneau d'administration : gestion de la configuration via interface web (optionnel, protégé par bcrypt).
- Webhooks d'expiration pour Discord, Matrix, Mattermost, Microsoft Teams, ntfy, Rocket.Chat, Slack ou en JSON générique, avec cibles routées par sévérité. Voir [ALERTING.md](ALERTING.md).
- Métriques Prometheus : voir le document [PROMETHEUS_METRICS.md](PROMETHEUS_METRICS.md).

## 🎯 Pourquoi cet outil existe-t-il ?

L'interface de Vault/OpenBao est lourde et complexe pour consulter les certificats rapidement. Elle ne permet pas **facilement** de consulter les dates d'expiration et les détails des certificats.

VaultCertsViewer permet aux équipes plateforme et sécurité d'avoir une vue rapide et en **lecture seule** sur l'inventaire des certificats dans un ou plusieurs Vault/OpenBao avec les seules informations nécessaires.

## 👥 À qui s'adresse-t-il ?

- Aux equipes exploitant l'outil Vault/OpenBao qui ont besoin d'une visibilité rapide et en lecture seule sur les certificats.
- Aux opérateurs qui veulent une vue claire et simple dans leur navigateur.

## Images de l'application

### Mode clair

Page principale :

![Page principale](img/VaultCertsViewer-1.12.0-light.png)

Connexion admin :

![Connexion admin](img/VaultCertsViewer-1.12.0-login.png)

Page d'administration :

![Page d'administration](img/VaultCertsViewer-1.12.0-admin.png)

### Mode sombre

Page principale :

![Page principale](img/VaultCertsViewer-1.12.0-dark.png)

## Modal de détail d'un certificat

![Détail du certificat](img/VaultCertsViewer-1.12.0-detail-cert.png)

Autorité de signature (CA intermédiaire ou racine), en un clic :

![Vue de l'autorité de signature](img/VaultCertsViewer-1.12.0-detail-cert-ca.png)

## Sélecteur de sources de certificats

Choisissez les instances Vault/OpenBao et les montages PKI à afficher :

![Sélecteur de sources de certificats](img/VaultCertsViewer-1.12.0-sources.png)

## 🚀 Comment le déployer et l'utiliser pour Hashicorp Vault ?

Dans Hashicorp Vault, créez un rôle et un jeton en lecture seule pour l'API afin d'accéder aux certificats des moteurs PKI ciblés. Pour plusieurs montages, vous pouvez spécifier chaque montage explicitement ou utiliser des motifs génériques :

```bash
# Option 1 : Montages explicites (recommandé pour la production). Remplacez 'pki' et 'pki2' par vos montages réels.
vault policy write vcv - <<'EOF'
path "pki/certs"    { capabilities = ["list"] }
path "pki/certs/*"  { capabilities = ["read","list"] }
path "pki2/certs"   { capabilities = ["list"] }
path "pki2/certs/*" { capabilities = ["read","list"] }
path "sys/health"   { capabilities = ["read"] }
EOF

# Option 2 : Motif générique (pour environnements dynamiques). '+' couvre tout mount d'un seul segment ; '*' ne marche qu'en fin de chemin.
vault policy write vcv - <<'EOF'
path "+/certs"       { capabilities = ["list"] }
path "+/certs/*"     { capabilities = ["read","list"] }
path "sys/health"     { capabilities = ["read"] }
EOF

vault write auth/token/roles/vcv allowed_policies="vcv" orphan=true period="24h"
vault token create -role="vcv" -policy="vcv" -period="24h" -renewable=true
```

Ce jeton dédié limite les droits à la consultation des certificats et est utilisé dans le fichier `settings.json`. VCV le renouvelle automatiquement une fois la moitié de sa période écoulée, grâce à la policy `default` que reçoit chaque jeton.

## 🚀 Comment le déployer et l'utiliser pour OpenBao

Dans OpenBao, créez un rôle et un jeton en lecture seule pour l'API afin d'accéder aux certificats des moteurs PKI ciblés. Les commandes sont similaires à Vault mais utilisent la CLI `bao` :

```bash
# Option 1 : Montages explicites (recommandé pour la production). Remplacez 'pki' et 'pki2' par vos montages réels.
bao policy write vcv - <<'EOF'
path "pki/certs"    { capabilities = ["list"] }
path "pki/certs/*"  { capabilities = ["read","list"] }
path "pki2/certs"   { capabilities = ["list"] }
path "pki2/certs/*" { capabilities = ["read","list"] }
path "sys/health"   { capabilities = ["read"] }
EOF

# Option 2 : Motif générique (pour environnements dynamiques). '+' couvre tout mount d'un seul segment ; '*' ne marche qu'en fin de chemin.
bao policy write vcv - <<'EOF'
path "+/certs"       { capabilities = ["list"] }
path "+/certs/*"     { capabilities = ["read","list"] }
path "sys/health"     { capabilities = ["read"] }
EOF

bao write auth/token/roles/vcv allowed_policies="vcv" orphan=true period="24h"
bao token create -role="vcv" -policy="vcv" -period="24h" -renewable=true
```

Ce jeton dédié limite les droits à la consultation des certificats et est utilisé dans le fichier `settings.json`. VCV le renouvelle automatiquement une fois la moitié de sa période écoulée, grâce à la policy `default` que reçoit chaque jeton.

## 🧩 Support multi-moteurs PKI

VaultCertsViewer peut surveiller simultanément plusieurs moteurs PKI via une seule interface web :

- **Sélection des montages** : Cliquez sur le bouton "Sources des certificats" dans l'en-tête pour ouvrir une fenêtre montrant tous les montages disponibles
- **Comptages en temps réel** : Chaque montage affiche un badge indiquant le nombre de certificats qu'il contient
- **Configuration flexible** : Spécifiez les montages en utilisant des valeurs séparées par des virgules dans le fichier `settings.json` (par exemple, `pki,pki2,pki-prod`) ou via l'interface d'administration.
- **Support multi-Vault** : Connexion simultanée à plusieurs instances Vault/OpenBao via le fichier `settings.json`
- **Tableau de bord** : Tous les montages sélectionnés sont agrégés dans le même tableau, tableau de bord et métriques
- **Recherche côté serveur** : Filtrage pendant la saisie (avec délai) ; recherche, filtres, tri et pagination sont traités par `/api/certs`
- **Filtrage par statut** : Cliquez sur les pastilles de la barre de synthèse (valide/avertissement/critique/expiré/révoqué)
- **Plage d'expiration** : Filtre par nombre de jours minimum/maximum avant expiration
- **Pagination** : Taille de page configurable (25/50/100/tout) avec première/dernière page et saut de page
- **Répartition** : Visualisation de la répartition des certificats par statut
- **Pagination** : Taille de page configurable (25/50/100/tout) avec contrôles de navigation
- **Options de tri** : Tri par vault, moteur PKI, nom commun et date d'expiration

### 🐳 docker-compose

La manière recommandée de configurer vcv est via un fichier `settings.json`.

1. Copiez le fichier d'exemple et modifiez-le :

```bash
cp settings.example.json settings.json
```

1. Montez-le dans le conteneur sous `/app/settings.json` puis lancez :

```bash
docker compose up -d
```

Si vous avez configuré `app.logging.output` pour écrire les logs dans un fichier, vous devrez monter un répertoire en lecture/écriture, par exemple :

```bash
-v "$(pwd)/logs:/var/log/app:rw"
```

### 🐳 docker run

Lancez rapidement le container avec cette commande:

```bash
docker run -d \
  -v "$(pwd)/settings.json:/app/settings.json:rw" \
  -v "$(pwd)/logs:/var/log/app:rw" \
  --cap-drop=ALL --read-only --security-opt no-new-privileges:true \
  -p 52000:52000 jhmmt/vcv:1.12.0
```

## 🔐 Configuration TLS Vault/OpenBao

VCV supporte la configuration TLS de Vault/OpenBao via `settings.json`.

Par instance Vault ou OpenBao (`vaults[]`), vous pouvez configurer :

- **`tls_ca_cert_base64`** : bundle CA PEM encodé en base64 (recommandé)
- **`tls_ca_cert`** : chemin vers un fichier PEM (bundle CA)
- **`tls_ca_path`** : répertoire contenant des certificats CA
- **`tls_server_name`** : surcharge du nom serveur (SNI)
- **`tls_insecure`** : désactive la vérification TLS (uniquement en développement)

Règles de priorité :

- Si `tls_ca_cert_base64` est renseigné, il est utilisé et `tls_ca_cert` / `tls_ca_path` sont ignorés.
- Sinon, `tls_ca_cert` / `tls_ca_path` sont utilisés (s’ils sont renseignés).

Notes :

- Base64 n’est pas un chiffrement. Considérez `settings.json` comme sensible.
- La valeur base64 doit encoder les bytes PEM (un ou plusieurs blocs `-----BEGIN CERTIFICATE-----`). Les encodages base64 standard et « raw » sont acceptés.
- Pour encoder un certificat en base64 : `cat path-to-cert.pem | base64 | tr -d '\n'`.

## 🔀 Derrière un reverse proxy

vcv parle HTTP simple et attend qu'un proxy devant lui termine le TLS (nginx,
Caddy, Traefik, HAProxy, un ingress Kubernetes, une passerelle API).

**Activez `app.trust_proxy: true` dans `settings.json`** quand un proxy est
devant :

```json
{ "app": { "trust_proxy": true } }
```

L'origine CSRF et les clés de limitation de débit sont alors construites à
partir de `X-Forwarded-Host`, `X-Forwarded-Proto` et `X-Forwarded-For`. Sans
cette option, chaque `POST`/`PUT`/`DELETE` d'administration à travers un proxy
est rejeté en **403** : le navigateur annonce `https://vcv.example.com`,
l'application voit `http://` et les deux origines ne correspondent jamais.

Ce que chaque proxy doit envoyer :

| Proxy | Obligatoire |
| --- | --- |
| nginx | `proxy_set_header Host $http_host;` + `X-Forwarded-Host $http_host;` + `X-Forwarded-Proto $scheme;` |
| Caddy | rien, `reverse_proxy` positionne les trois |
| Traefik | rien, idem |
| HAProxy | `http-request set-header X-Forwarded-Host %[req.hdr(Host)]` avant toute réécriture de `Host` |
| Nginx Proxy Manager | terminer sur **443** : il transmet `Host` sans le port et sans `X-Forwarded-Host` |

```nginx
location / {
  proxy_pass http://vcv:52000;
  proxy_set_header Host              $http_host;
  proxy_set_header X-Forwarded-Host  $http_host;
  proxy_set_header X-Forwarded-Proto $scheme;
  proxy_set_header X-Forwarded-For   $proxy_add_x_forwarded_for;
}
```

Les pièges :

- N'activez `trust_proxy` que si le proxy **écrase** ces en-têtes. Si des
  clients atteignent vcv directement alors qu'il est à `true`, ils peuvent
  usurper leur adresse (clés de limitation de débit) et fausser le contrôle
  d'origine CSRF.
- Un seul saut : l'entrée la plus à droite de `X-Forwarded-For` est utilisée,
  donc une chaîne (CDN -> load balancer -> ingress) impose que le dernier proxy
  écrase l'en-tête au lieu de l'ajouter.
- Servez vcv à la **racine** : la SPA appelle `/api/...` en chemins absolus,
  un déploiement en sous-chemin (`/vcv/`) ne fonctionne pas. Retirez le préfixe
  au niveau du proxy.
- Les sondes passent aussi par le proxy : `/api/health` (liveness) et
  `/api/ready` (readiness), toutes deux exemptées de limitation de débit.

Des configurations prêtes à l'emploi pour chaque proxy sont dans `dev/proxies/`,
et `make proxy-e2e` lance une suite Playwright à travers toutes.

## 🛠️ Panneau d'administration

Un panneau d'administration permet de configurer plusieurs paramètres de l'application. Il est accessible via la route `/admin` et est protégé par un mot de passe. Pour activer le panneau d'administration, vous devez inclure une section `admin` dans votre fichier `settings.json` avec un hash de mot de passe bcrypt.

Les fonctionnalités du panneau d'administration sont les suivantes :

- Configuration des seuils d'expiration des certificats
- Configuration des CORS (aucune autre origine autorisée par défaut)
- Configuration des instances Vault/OpenBao (adresse, port, token, TLS, montages PKI à surveiller)
- Configuration des notifications (URL et service du webhook, `webhooks[]` routés avec niveaux de sévérité)

L'enregistrement indique si un redémarrage est nécessaire : les seuils, les options de métriques, les origines CORS, ainsi que la connexion et le nom d'affichage d'un Vault ne sont pris en compte qu'après redémarrage.
Les secrets (tokens Vault, URL de webhook, hash du mot de passe admin) sont masqués dans l'API de paramètres ; laissez un champ masqué inchangé pour conserver la valeur stockée.
Un nouveau Vault, ou un Vault dont l'adresse change, exige un nouveau token.

Le champ `admin.password` doit contenir une valeur **hash bcrypt** (préfixe `$2a$`, `$2b$` ou `$2y$`).

Si le champ est absent ou n'est pas un hash bcrypt, l'API d'administration est désactivée et personne ne peut se connecter sur `/admin`.

## ⏱️ Seuils d'expiration des certificats

Par défaut, VaultCertsViewer alerte sur les certificats expirant dans **7 jours** (critique) et **30 jours** (avertissement). Vous pouvez personnaliser ces seuils dans `settings.json` sous `certificates.expiration_thresholds`.

```json
"certificates": {
  "expiration_thresholds": {
    "critical": 14,
    "warning": 60
  }
}
```

Ces valeurs contrôlent :

- Le code couleur dans le tableau des certificats (rouge pour critique, jaune pour avertissement)
- Le nombre de certificats « expirant bientôt » dans le tableau de bord

## 🔔 Notifications par webhook

Lorsque `notifications.webhook_url` est configuré, VaultCertsViewer envoie une alerte à cette URL dès qu'un certificat franchit le seuil d'avertissement ou critique, même si personne n'a le tableau de bord ouvert.
Choisissez le service (Discord, Teams, ntfy, etc.) et envoyez un message de test depuis la page d'administration.
Vous pouvez aussi définir des cibles routées dans `notifications.webhooks[]`, avec des niveaux de sévérité.
Comme un token Vault, l'URL de webhook est masquée dans l'API d'administration, car les URL fournies par les services contiennent souvent un jeton dans le chemin.
Voir [ALERTING.md](ALERTING.md) pour le détail.

## 🌍 Multilingue

L'UI est localisée en _anglais_, _français_, _espagnol_, _allemand_ et _italien_. La langue se choisit dans l'en-tête via un bouton ou saisissant dans l'URL le composant `?lang=xx`.

## 📊 Exporter des métriques vers Prometheus

Les métriques sont exposées sur l’endpoint `/metrics`.

**Métriques principales:**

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

**Métriques par certificat** (haute cardinalité, désactivées par défaut):

- vcv_certificate_expiry_timestamp_seconds{certificate_id, common_name, status, vault_id, pki}
- vcv_certificate_days_until_expiry{certificate_id, common_name, status, vault_id, pki}

**Configuration avancée:**

Des métriques plus détaillées peuvent être activées dans le fichier `settings.json` ou via le panneau d'administration :

```json
{
  "metrics": {
    "per_certificate": false,
    "enhanced_metrics": true
  }
}
```

Documentation complète : [Documentation des métriques](PROMETHEUS_METRICS.md)

Exemple de résultat de métriques : [METRICS_EXAMPLE.txt](METRICS_EXAMPLE.txt)

Pour configurer le scraping côté Prometheus (exemple avec VCV exposant le port 52000) :

```yaml
scrape_configs:
  - job_name: vcv
    static_configs:
      - targets: ["<your-vcv-host>:52000"]
    metrics_path: /metrics
```

N'oubliez pas de changer l'adresse et le port selon votre configuration.

## 🛎️ Alertes avec AlertManager

Voir [ALERTING.md](ALERTING.md) pour la configuration des alertes.

### Fonctionnalités de sécurité

- **Limitation de débit** : Toujours active (300 requêtes/minute, exemptant `/api/health`, `/api/ready`, `/metrics` et `/assets/*`) ; la connexion admin autorise 5 échecs par tranche de 3 minutes et par IP cliente (les connexions réussies ne comptent pas)
- **Journal d'audit** : Connexions admin, enregistrements de paramètres, suppressions de Vault et invalidations de cache sont journalisés avec l'IP cliente et le résultat
- **Protection CSRF** : Les requêtes modifiant l'état et transportant des cookies doivent provenir de la même origine (contrôle de `Sec-Fetch-Site`, `Origin` ou `Referer`) ; aucun token n'est utilisé. Les clients sans cookie, comme l'automatisation, restent autorisés
- **En-têtes de sécurité** : Inclut HSTS, X-Frame-Options, X-Content-Type-Options, CSP
- **Logs des requêtes** : Une ligne de log par requête HTTP, avec sa durée et un ID unique pour la corrélation
- **Plusieurs réplicas** : Les sessions admin sont gardées en mémoire. Activez l'affinité de session (« sticky sessions ») et indiquez le nombre de réplicas dans `VCV_REPLICAS` pour obtenir un rappel dans les logs au démarrage
- **Limites de taille** : Taille maximale de corps de requête de 1 Mo

## 🔎 Pour aller plus loin

- Référence API : `/api/openapi.json` sur une instance en cours d'exécution
- Journal des modifications : [CHANGELOG.md](CHANGELOG.md)
- Documentation technique : [app/README.md](app/README.md)
- Version anglaise : [README.md](README.md)
- Docker Hub : [jhmmt/vcv](https://hub.docker.com/r/jhmmt/vcv)
- Code Source : [github.com/julienhmmt/vcv](https://github.com/julienhmmt/vcv)
