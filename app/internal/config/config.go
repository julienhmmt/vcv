package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Environment represents the application environment.
type Environment string

const (
	EnvDev  Environment = "dev"
	EnvProd Environment = "prod"
)

// Config holds application configuration.
type Config struct {
	Env          Environment
	Port         string
	LogLevel     string
	LogFormat    string
	LogOutput    string
	LogFilePath  string
	SettingsPath string
	// TrustProxy enables honoring X-Forwarded-For / X-Forwarded-Host / X-Forwarded-Proto
	// for client IP (rate limits) and CSRF target origin. Enable only behind a reverse
	// proxy that overwrites those headers; default false (fail-closed).
	TrustProxy bool
	// TrustedAuthHeader names the request header carrying the reverse-proxy
	// authenticated identity (e.g. X-Forwarded-User from OAuth2-Proxy) for
	// audit logging. Honored only when TrustProxy is true; empty disables.
	TrustedAuthHeader string
	CORS              CORSConfig
	// Vault is deprecated; prefer Vaults / AllVaults. Kept for legacy logging and helpers.
	Vault                VaultConfig
	Vaults               []VaultInstance
	AllVaults            []VaultInstance
	ExpirationThresholds ExpirationThresholds
	Metrics              MetricsConfig
	Notifications        NotificationsConfig
}

// CORSConfig holds CORS-specific configuration.
type CORSConfig struct {
	AllowedOrigins   []string
	AllowCredentials bool
}

type VaultConfig struct {
	Addr            string
	PKIMounts       []string
	ReadToken       string
	TLSCACertBase64 string
	TLSCACert       string
	TLSCAPath       string
	TLSServerName   string
	TLSInsecure     bool
}

// ExpirationThresholds holds certificate expiration alert thresholds (in days).
type ExpirationThresholds struct {
	Critical int `json:"critical"`
	Warning  int `json:"warning"`
}

// MetricsConfig holds metrics collection configuration.
type MetricsConfig struct {
	PerCertificate     bool     `json:"per_certificate"`
	EnhancedMetrics    bool     `json:"enhanced_metrics"`
	PinnedCertificates []string `json:"pinned_certificates"`
}

// NotificationsConfig holds outbound alert delivery configuration.
type NotificationsConfig struct {
	// WebhookURL receives a JSON POST when a certificate crosses into the
	// warning or critical expiration window. Empty disables webhook delivery.
	WebhookURL string
	// WebhookFormat is the body format sent to WebhookURL (see WebhookFormats).
	WebhookFormat string
	// Webhooks adds routed targets alongside the legacy WebhookURL. Each
	// target carries its own severity filter; all matching targets are
	// fanned out to on escalation with per-target retry.
	Webhooks []WebhookTarget
}

// Webhook body formats. Auto detects the service from the URL and falls back
// to the generic JSON body.
const (
	WebhookFormatAuto       = ""
	WebhookFormatJSON       = "json"
	WebhookFormatSlack      = "slack"
	WebhookFormatDiscord    = "discord"
	WebhookFormatTeams      = "teams"
	WebhookFormatMattermost = "mattermost"
	WebhookFormatRocketChat = "rocketchat"
	WebhookFormatMatrix     = "matrix"
	WebhookFormatNtfy       = "ntfy"
)

// ValidWebhookFormat reports whether format is one the notifier can send.
func ValidWebhookFormat(format string) bool {
	switch format {
	case WebhookFormatAuto, WebhookFormatJSON, WebhookFormatSlack, WebhookFormatDiscord, WebhookFormatTeams,
		WebhookFormatMattermost, WebhookFormatRocketChat, WebhookFormatMatrix, WebhookFormatNtfy:
		return true
	default:
		return false
	}
}

// NormalizeWebhookFormat trims and lowercases a configured format.
func NormalizeWebhookFormat(format string) string {
	return strings.ToLower(strings.TrimSpace(format))
}

// WebhookTarget is one routable notification endpoint.
type WebhookTarget struct {
	// URL is the endpoint receiving the JSON POST. May embed an auth
	// token in its path (Slack-style) and is treated as a secret.
	URL string `json:"url"`
	// Levels gates delivery to a subset of severity tiers
	// ("warning", "critical"). Empty means all tiers.
	Levels []string `json:"levels,omitempty"`
	// Format is the body format; empty detects the service from the URL.
	Format string `json:"format,omitempty"`
	// OriginalIndex is the stored position this target was masked from on
	// admin GET; a blank URL on PUT restores the URL at that index. Never
	// persisted (merge rebuilds targets without it).
	OriginalIndex *int `json:"original_index,omitempty"`
}

type SettingsFile struct {
	App           AppSettings          `json:"app"`
	Admin         AdminSettings        `json:"admin"`
	Certificates  CertificateSettings  `json:"certificates"`
	Metrics       MetricsSettings      `json:"metrics"`
	CORS          CORSSettings         `json:"cors"`
	Notifications NotificationSettings `json:"notifications"`
	Vaults        []VaultInstance      `json:"vaults"`
}

type AppSettings struct {
	Env               string          `json:"env"`
	Logging           LoggingSettings `json:"logging"`
	Port              int             `json:"port"`
	TrustProxy        bool            `json:"trust_proxy"`
	TrustedAuthHeader string          `json:"trusted_auth_header"`
}

type LoggingSettings struct {
	Level    string `json:"level"`
	Format   string `json:"format"`
	Output   string `json:"output"`
	FilePath string `json:"file_path"`
}

type CORSSettings struct {
	AllowedOrigins   []string `json:"allowed_origins"`
	AllowCredentials bool     `json:"allow_credentials"`
}

type CertificateSettings struct {
	ExpirationThresholds ExpirationThresholds `json:"expiration_thresholds"`
}

type MetricsSettings struct {
	PerCertificate     *bool    `json:"per_certificate"`
	EnhancedMetrics    *bool    `json:"enhanced_metrics"`
	PinnedCertificates []string `json:"pinned_certificates"`
}

type NotificationSettings struct {
	WebhookURL string `json:"webhook_url"`
	// WebhookFormat is the body format sent to WebhookURL. A nil value in an
	// admin PUT keeps the stored one.
	WebhookFormat *string         `json:"webhook_format,omitempty"`
	Webhooks      []WebhookTarget `json:"webhooks,omitempty"`
	// WebhookURLSet exists only in the admin API, where WebhookURL is masked:
	// GET answers true when a URL is stored, and an explicit false on PUT
	// removes it. It is never persisted.
	WebhookURLSet *bool `json:"webhook_url_set,omitempty"`
}

type AdminSettings struct {
	Password string `json:"password,omitempty"`
}

// Load reads configuration from settings file only.
func Load() (Config, error) {
	settings, settingsPath, settingsErr := loadSettingsFile()
	if settingsErr != nil {
		return Config{}, fmt.Errorf("failed to load settings file: %w", settingsErr)
	}
	if settings == nil {
		return Config{}, fmt.Errorf("no settings file found")
	}

	cfg := buildConfigFromSettings(*settings)
	cfg.SettingsPath = settingsPath
	allVaults, allNormalizeErr := NormalizeAllVaultInstances(settings.Vaults)
	if allNormalizeErr != nil {
		return Config{}, fmt.Errorf("invalid settings file %s: %w", settingsPath, allNormalizeErr)
	}
	cfg.AllVaults = allVaults
	vaults, normalizeErr := normalizeVaultInstances(settings.Vaults)
	if normalizeErr != nil {
		return Config{}, fmt.Errorf("invalid settings file %s: %w", settingsPath, normalizeErr)
	}
	cfg.Vaults = vaults
	if len(vaults) > 0 {
		cfg.Vault = convertVaultInstanceToLegacy(vaults[0])
	}

	return cfg, nil
}

// settingsCandidates returns the ordered list of settings file paths to try.
func settingsCandidates() []string {
	return []string{"settings.dev.json", "settings.prod.json", "settings.json", "./settings.json", "/app/config/settings.json"}
}

func loadSettingsFile() (*SettingsFile, string, error) {
	for _, candidate := range settingsCandidates() {
		absPath, absErr := filepath.Abs(candidate)
		if absErr != nil {
			continue
		}
		if _, statErr := os.Stat(absPath); statErr != nil {
			continue
		}
		data, readErr := os.ReadFile(absPath)
		if readErr != nil {
			return nil, absPath, readErr
		}
		var settings SettingsFile
		if err := json.Unmarshal(data, &settings); err != nil {
			return nil, absPath, err
		}
		return &settings, absPath, nil
	}
	return nil, "", os.ErrNotExist
}

func buildConfigFromSettings(settings SettingsFile) Config {
	envValue := strings.TrimSpace(settings.App.Env)
	if envValue == "" {
		envValue = "dev"
	}
	env := parseEnv(envValue)
	port := "52000"
	if settings.App.Port > 0 {
		port = strconv.Itoa(settings.App.Port)
	}
	logLevel := strings.TrimSpace(settings.App.Logging.Level)
	if logLevel == "" {
		logLevel = defaultLogLevel(env)
	}
	logFormat := strings.TrimSpace(settings.App.Logging.Format)
	if logFormat == "" {
		logFormat = defaultLogFormat(env)
	}
	logOutput := strings.TrimSpace(settings.App.Logging.Output)
	if logOutput == "" {
		logOutput = "stdout"
	}
	logFilePath := strings.TrimSpace(settings.App.Logging.FilePath)
	cors := loadCORSConfig(env)
	if len(settings.CORS.AllowedOrigins) > 0 {
		cors.AllowedOrigins = settings.CORS.AllowedOrigins
		cors.AllowCredentials = settings.CORS.AllowCredentials
	}
	expirations := ExpirationThresholds{Critical: 7, Warning: 30}
	if settings.Certificates.ExpirationThresholds.Critical > 0 {
		expirations.Critical = settings.Certificates.ExpirationThresholds.Critical
	}
	if settings.Certificates.ExpirationThresholds.Warning > 0 {
		expirations.Warning = settings.Certificates.ExpirationThresholds.Warning
	}
	metrics := MetricsConfig{PerCertificate: false, EnhancedMetrics: true, PinnedCertificates: []string{}}
	// Check if metrics section exists in settings (non-nil pointers)
	if settings.Metrics.PerCertificate != nil {
		metrics.PerCertificate = *settings.Metrics.PerCertificate
	}
	if settings.Metrics.EnhancedMetrics != nil {
		metrics.EnhancedMetrics = *settings.Metrics.EnhancedMetrics
	}
	if len(settings.Metrics.PinnedCertificates) > 0 {
		metrics.PinnedCertificates = settings.Metrics.PinnedCertificates
	}
	// Otherwise, keep defaults (PerCertificate: false, EnhancedMetrics: true)
	notifications := NotificationsConfig{WebhookURL: strings.TrimSpace(settings.Notifications.WebhookURL)}
	if settings.Notifications.WebhookFormat != nil {
		notifications.WebhookFormat = NormalizeWebhookFormat(*settings.Notifications.WebhookFormat)
	}
	for _, target := range settings.Notifications.Webhooks {
		targetURL := strings.TrimSpace(target.URL)
		if targetURL == "" {
			continue
		}
		levels := make([]string, 0, len(target.Levels))
		for _, level := range target.Levels {
			if normalized := strings.ToLower(strings.TrimSpace(level)); normalized != "" {
				levels = append(levels, normalized)
			}
		}
		notifications.Webhooks = append(notifications.Webhooks, WebhookTarget{URL: targetURL, Levels: levels, Format: NormalizeWebhookFormat(target.Format)})
	}
	return Config{
		Env:                  env,
		Port:                 port,
		LogLevel:             logLevel,
		LogFormat:            logFormat,
		LogOutput:            logOutput,
		LogFilePath:          logFilePath,
		TrustProxy:           settings.App.TrustProxy,
		TrustedAuthHeader:    strings.TrimSpace(settings.App.TrustedAuthHeader),
		CORS:                 cors,
		Vault:                VaultConfig{},
		Vaults:               []VaultInstance{},
		ExpirationThresholds: expirations,
		Metrics:              metrics,
		Notifications:        notifications,
	}
}

func parseEnv(s string) Environment {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "prod", "production":
		return EnvProd
	default:
		return EnvDev
	}
}

func defaultLogLevel(env Environment) string {
	switch env {
	case EnvProd:
		return "info"
	default:
		return "debug"
	}
}

func defaultLogFormat(env Environment) string {
	switch env {
	case EnvProd:
		return "json"
	default:
		return "console"
	}
}

func loadCORSConfig(env Environment) CORSConfig {
	switch env {
	case EnvProd:
		return CORSConfig{
			AllowedOrigins:   []string{},
			AllowCredentials: true,
		}
	default:
		return CORSConfig{
			AllowedOrigins:   []string{"http://localhost:4321", "http://localhost:3000"},
			AllowCredentials: true,
		}
	}
}

func convertVaultInstanceToLegacy(instance VaultInstance) VaultConfig {
	pkiMounts := VaultPKIMounts(instance)
	return VaultConfig{
		Addr:            instance.Address,
		PKIMounts:       pkiMounts,
		ReadToken:       instance.Token,
		TLSCACertBase64: instance.TLSCACertBase64,
		TLSCACert:       instance.TLSCACert,
		TLSCAPath:       instance.TLSCAPath,
		TLSServerName:   instance.TLSServerName,
		TLSInsecure:     instance.TLSInsecure,
	}
}
