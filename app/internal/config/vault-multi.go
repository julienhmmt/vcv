package config

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
)

const defaultPKIMount = "pki"

// VaultPKIMounts returns the runtime PKI mount list for a vault instance.
// PKIMounts is the source of truth; singular pki_mount is a deprecated alias
// used only when PKIMounts is empty.
func VaultPKIMounts(v VaultInstance) []string {
	if len(v.PKIMounts) > 0 {
		return v.PKIMounts
	}
	if m := strings.TrimSpace(v.PKIMount); m != "" {
		return []string{m}
	}
	return []string{defaultPKIMount}
}

// cleanPKIMounts trims spaces and surrounding slashes, then drops blank and
// repeated mounts. A repeated mount would list its certificates twice, which
// makes Prometheus reject the whole scrape.
func cleanPKIMounts(mounts []string) []string {
	cleaned := make([]string, 0, len(mounts))
	for _, mount := range mounts {
		mount = strings.Trim(strings.TrimSpace(mount), "/")
		if mount == "" || slices.Contains(cleaned, mount) {
			continue
		}
		cleaned = append(cleaned, mount)
	}
	return cleaned
}

type VaultInstance struct {
	ID              string   `json:"id"`
	OriginalID      string   `json:"original_id,omitempty"`
	Address         string   `json:"address"`
	Token           string   `json:"token"`
	PKIMount        string   `json:"pki_mount"`
	PKIMounts       []string `json:"pki_mounts,omitempty"`
	DisplayName     string   `json:"display_name"`
	TLSInsecure     bool     `json:"tls_insecure"`
	TLSCACertBase64 string   `json:"tls_ca_cert_base64,omitempty"`
	TLSCACert       string   `json:"tls_ca_cert,omitempty"`
	TLSCAPath       string   `json:"tls_ca_path,omitempty"`
	TLSServerName   string   `json:"tls_server_name,omitempty"`
	Enabled         *bool    `json:"enabled,omitempty"`
}

func normalizeVaultInstances(instances []VaultInstance) ([]VaultInstance, error) {
	normalized := make([]VaultInstance, 0, len(instances))
	seen := make(map[string]bool)
	for index, instance := range instances {
		if !IsVaultEnabled(instance) {
			continue
		}
		normalizedInstance, normalizeErr := normalizeVaultInstance(instance)
		if normalizeErr != nil {
			return nil, fmt.Errorf("vault %d: %w", index, normalizeErr)
		}
		if seen[normalizedInstance.ID] {
			return nil, fmt.Errorf("duplicate vault id: %s", normalizedInstance.ID)
		}
		seen[normalizedInstance.ID] = true
		normalized = append(normalized, normalizedInstance)
	}
	return normalized, nil
}

// NormalizeAllVaultInstances normalizes all vault instances including disabled ones.
// This is used to create clients for every vault so they can be toggled at runtime.
func NormalizeAllVaultInstances(instances []VaultInstance) ([]VaultInstance, error) {
	normalized := make([]VaultInstance, 0, len(instances))
	seen := make(map[string]bool)
	for index, instance := range instances {
		normalizedInstance, normalizeErr := normalizeVaultInstance(instance)
		if normalizeErr != nil {
			return nil, fmt.Errorf("vault %d: %w", index, normalizeErr)
		}
		if seen[normalizedInstance.ID] {
			return nil, fmt.Errorf("duplicate vault id: %s", normalizedInstance.ID)
		}
		seen[normalizedInstance.ID] = true
		normalized = append(normalized, normalizedInstance)
	}
	return normalized, nil
}

func normalizeVaultInstance(instance VaultInstance) (VaultInstance, error) {
	id := strings.TrimSpace(instance.ID)
	address := strings.TrimSpace(instance.Address)
	token := strings.TrimSpace(instance.Token)
	pkiMounts := cleanPKIMounts(instance.PKIMounts)
	displayName := strings.TrimSpace(instance.DisplayName)
	tlsCACertBase64 := strings.TrimSpace(instance.TLSCACertBase64)
	tlsCACert := strings.TrimSpace(instance.TLSCACert)
	tlsCAPath := strings.TrimSpace(instance.TLSCAPath)
	tlsServerName := strings.TrimSpace(instance.TLSServerName)
	if instance.Enabled == nil {
		value := true
		instance.Enabled = &value
	}
	if id == "" {
		id = deriveVaultID(address)
	}
	if id == "" {
		return VaultInstance{}, fmt.Errorf("vault id is empty")
	}
	if address == "" {
		return VaultInstance{}, fmt.Errorf("vault address is empty")
	}
	if _, parseErr := url.ParseRequestURI(address); parseErr != nil {
		return VaultInstance{}, fmt.Errorf("invalid vault address: %w", parseErr)
	}
	if token == "" {
		return VaultInstance{}, fmt.Errorf("vault token is empty")
	}
	// PKIMounts wins when non-empty; otherwise fall back to singular pki_mount.
	if len(pkiMounts) == 0 {
		pkiMounts = cleanPKIMounts([]string{instance.PKIMount})
	}
	if len(pkiMounts) == 0 {
		pkiMounts = []string{defaultPKIMount}
	}
	// Keep singular field mirrored for backward-compatible API responses.
	pkiMount := pkiMounts[0]
	if displayName == "" {
		displayName = id
	}
	return VaultInstance{
		ID:              id,
		Address:         address,
		Token:           token,
		PKIMount:        pkiMount,
		PKIMounts:       pkiMounts,
		DisplayName:     displayName,
		TLSInsecure:     instance.TLSInsecure,
		TLSCACertBase64: tlsCACertBase64,
		TLSCACert:       tlsCACert,
		TLSCAPath:       tlsCAPath,
		TLSServerName:   tlsServerName,
		Enabled:         instance.Enabled,
	}, nil
}

func IsVaultEnabled(instance VaultInstance) bool {
	if instance.Enabled == nil {
		return true
	}
	return *instance.Enabled
}

func deriveVaultID(address string) string {
	cleanAddress := strings.TrimSpace(address)
	cleanAddress = strings.TrimPrefix(cleanAddress, "https://")
	cleanAddress = strings.TrimPrefix(cleanAddress, "http://")
	cleanAddress = strings.TrimSuffix(cleanAddress, "/")
	cleanAddress = strings.ReplaceAll(cleanAddress, "/", "-")
	cleanAddress = strings.ReplaceAll(cleanAddress, ":", "-")
	cleanAddress = strings.ReplaceAll(cleanAddress, ".", "-")
	return strings.Trim(cleanAddress, "-")
}
