// Mirrors Go JSON shapes from app/internal/certs and app/cmd/server/main.go.

export interface Certificate {
  id: string
  serialNumber: string
  commonName: string
  sans: string[]
  certType: string
  createdAt: string
  expiresAt: string
  revoked: boolean
  issuerCN?: string
  keyAlgorithm?: string
  keySize?: number
}

export interface DetailedCertificate extends Certificate {
  issuer: string
  subject: string
  keyAlgorithm: string
  keySize: number
  fingerprintSHA1: string
  fingerprintSHA256: string
  usage: string[]
  pem: string
  caType: 'intermediate' | 'root' | ''
}

export interface VaultListError {
  vaultId: string
  message: string
}

export interface CertStatusCounts {
  valid: number
  warning: number
  critical: number
  expired: number
  revoked: number
  total: number
}

export interface CertificatesEnvelope {
  certificates: Certificate[]
  errors: VaultListError[]
  total: number
  page: number
  page_size: number
  total_pages: number
  counts: CertStatusCounts
}

export interface PemResponse {
  serialNumber: string
  pem: string
}

export interface VaultStatusEntry {
  id: string
  display_name: string
  connected: boolean
  error?: string
}

export interface StatusResponse {
  version: string
  vault_connected: boolean
  vault_error?: string
  vaults: VaultStatusEntry[]
}

export type CertStatus = 'valid' | 'expired' | 'revoked' | 'critical' | 'warning'

export interface ExpirationThresholds {
  critical: number
  warning: number
}

export interface VaultInstance {
  id: string
  original_id?: string
  address: string
  token?: string
  pki_mount?: string
  pki_mounts?: string[]
  display_name?: string
  tls_insecure?: boolean
  tls_ca_cert?: string
  tls_ca_cert_base64?: string
  tls_ca_path?: string
  tls_server_name?: string
  enabled?: boolean | null
}

export interface CertificateSettings {
  expiration_thresholds: ExpirationThresholds
}

export interface MetricsSettings {
  per_certificate?: boolean | null
  enhanced_metrics?: boolean | null
  pinned_certificates?: string[]
}

export interface CORSSettings {
  allowed_origins?: string[]
  allow_credentials?: boolean
}

/** Body format of a webhook; empty detects the service from the URL. */
export type WebhookFormat =
  | ''
  | 'json'
  | 'slack'
  | 'discord'
  | 'teams'
  | 'mattermost'
  | 'rocketchat'
  | 'matrix'
  | 'ntfy'

/** Webhook to test; a blank URL means the stored one (original_index for a routed webhook). */
export interface WebhookTestRequest {
  url: string
  format: WebhookFormat
  original_index?: number
}

export interface WebhookTestResponse {
  delivered: boolean
  /** Answer of the service when it refused; absent when it could not be reached. */
  status?: number
}

export interface WebhookTarget {
  url: string
  levels?: string[]
  format?: WebhookFormat
  /** Stored position stamped by the server on GET; lets a blank (masked) URL keep its own stored value on PUT. */
  original_index?: number
}

export interface NotificationSettings {
  webhook_url?: string
  /** true when a URL is stored (the URL itself is masked); send false to remove it. */
  webhook_url_set?: boolean
  webhook_format?: WebhookFormat
  webhooks?: WebhookTarget[]
}

export interface AppSettings {
  env: string
  port: number
}

export interface AdminSettings {
  password?: string
}

export interface SettingsFile {
  app: AppSettings
  admin?: AdminSettings
  certificates: CertificateSettings
  metrics: MetricsSettings
  cors: CORSSettings
  notifications?: NotificationSettings
  vaults: VaultInstance[]
}

export interface AdminVaultStatus {
  id: string
  enabled: boolean
  connected: boolean
}

export interface AdminSettingsResponse {
  settings: SettingsFile
  vault_statuses: AdminVaultStatus[]
  restart_required?: boolean
}

export interface I18nResponse {
  language: string
  messages: Record<string, string>
}

export interface AdminSessionResponse {
  authenticated: boolean
}

export interface AdminDocsResponse {
  html: string
}

export interface AdminVaultAddedResponse {
  key: string
  vault: VaultInstance
}

/** Public config from GET /api/config (no secrets). */
export interface PublicConfigResponse {
  expirationThresholds: ExpirationThresholds
  metrics?: { per_certificate?: boolean; enhanced_metrics?: boolean }
  pkiMounts?: string[]
  vaults?: { id: string; displayName: string; pkiMounts: string[] }[]
}
