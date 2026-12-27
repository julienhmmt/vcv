package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"vcv/internal/config"
	"vcv/internal/logger"
	"vcv/internal/middleware"
	"vcv/internal/vault"
)

// ConfigResponse holds the public configuration exposed to the frontend.
type ConfigResponse struct {
	ExpirationThresholds struct {
		Critical int `json:"critical"`
		Warning  int `json:"warning"`
	} `json:"expirationThresholds"`
	Metrics struct {
		PerCertificate  bool `json:"per_certificate"`
		EnhancedMetrics bool `json:"enhanced_metrics"`
	} `json:"metrics"`
	PKIMounts []string              `json:"pkiMounts"`
	Vaults    []VaultConfigResponse `json:"vaults"`
}

type VaultConfigResponse struct {
	ID          string   `json:"id"`
	DisplayName string   `json:"displayName"`
	PKIMounts   []string `json:"pkiMounts"`
}

// publicVaultPKIMounts returns mounts without injecting the default "pki" when unset.
// Used by the public config API so empty config stays empty in JSON.
func publicVaultPKIMounts(instance config.VaultInstance) []string {
	if len(instance.PKIMounts) > 0 {
		return instance.PKIMounts
	}
	if m := strings.TrimSpace(instance.PKIMount); m != "" {
		return []string{m}
	}
	return []string{}
}

// publicVaultResponses builds the visible vault list for the public config API.
func publicVaultResponses(cfg config.Config, vaultRegistry *vault.Registry) []VaultConfigResponse {
	allVaults := cfg.AllVaults
	if len(allVaults) == 0 {
		allVaults = cfg.Vaults
	}
	resp := make([]VaultConfigResponse, 0, len(allVaults))
	for _, instance := range allVaults {
		vaultID := instance.ID
		if vaultID == "" {
			continue
		}
		if vaultRegistry != nil && !vaultRegistry.IsEnabled(vaultID) {
			continue
		}
		displayName := instance.DisplayName
		if displayName == "" {
			displayName = vaultID
		}
		resp = append(resp, VaultConfigResponse{ID: vaultID, DisplayName: displayName, PKIMounts: publicVaultPKIMounts(instance)})
	}
	return resp
}

// GetConfig returns the application configuration.
func GetConfig(cfg config.Config, vaultRegistry *vault.Registry) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		requestID := middleware.GetRequestID(r.Context())

		resp := ConfigResponse{}
		resp.ExpirationThresholds.Critical = cfg.ExpirationThresholds.Critical
		resp.ExpirationThresholds.Warning = cfg.ExpirationThresholds.Warning
		resp.Metrics.PerCertificate = cfg.Metrics.PerCertificate
		resp.Metrics.EnhancedMetrics = cfg.Metrics.EnhancedMetrics
		resp.Vaults = publicVaultResponses(cfg, vaultRegistry)
		// Top-level PKIMounts is the legacy view: the mounts of the first enabled vault.
		resp.PKIMounts = []string{}
		if len(resp.Vaults) > 0 {
			resp.PKIMounts = resp.Vaults[0].PKIMounts
		}

		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(resp); err != nil {
			logger.HTTPError(r.Method, r.URL.Path, http.StatusInternalServerError, err).
				Str("request_id", requestID).
				Msg("failed to encode config response")
		}
	}
}
