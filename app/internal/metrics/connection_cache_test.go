package metrics

import (
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"vcv/internal/certs"
	"vcv/internal/config"
	"vcv/internal/vault"
)

func TestCollector_ConnectionChecksCachedWithinTTL(t *testing.T) {
	now := time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC)
	mockVault := new(vault.MockClient)
	mockVault.On("ListCertificates", mock.Anything).Return([]certs.Certificate{}, nil)
	mockVault.On("CheckConnection", mock.Anything).Return(nil)
	vaultInstances := []config.VaultInstance{{ID: "vault-a"}}
	statusClients := map[string]vault.Client{"vault-a": mockVault}
	multiClient := vault.NewMultiClient(vaultInstances, statusClients, nil)
	raw := NewCertificateCollectorWithVaults(multiClient, statusClients, config.ExpirationThresholds{Critical: 7, Warning: 30}, config.MetricsConfig{}, vaultInstances, nil)
	collector, ok := raw.(*certificateCollector)
	require.True(t, ok)
	clock := now
	collector.now = func() time.Time { return clock }

	testutil.CollectAndCount(collector)
	afterFirst := countConnectionChecks(mockVault)
	require.Greater(t, afterFirst, 0)

	testutil.CollectAndCount(collector)
	assert.Equal(t, afterFirst, countConnectionChecks(mockVault), "second scrape within TTL must reuse cached checks")

	clock = now.Add(time.Minute)
	testutil.CollectAndCount(collector)
	assert.Greater(t, countConnectionChecks(mockVault), afterFirst, "scrape after TTL must re-check vaults")
}

func countConnectionChecks(client *vault.MockClient) int {
	count := 0
	for _, call := range client.Calls {
		if call.Method == "CheckConnection" {
			count++
		}
	}
	return count
}

func TestCollector_DisabledVaultHasNoConnectionSeries(t *testing.T) {
	up, off := new(vault.MockClient), new(vault.MockClient)
	up.On("ListCertificates", mock.Anything).Return([]certs.Certificate{}, nil)
	up.On("CheckConnection", mock.Anything).Return(nil)
	disabled := false
	instances := []config.VaultInstance{{ID: "vault-a"}, {ID: "vault-off", Enabled: &disabled}}
	registry := vault.NewRegistry(instances)
	statusClients := map[string]vault.Client{"vault-a": up, "vault-off": off}
	multiClient := vault.NewMultiClient(instances, statusClients, registry)
	collector := NewCertificateCollectorWithVaults(multiClient, statusClients, config.ExpirationThresholds{Critical: 7, Warning: 30}, config.MetricsConfig{}, instances, registry)

	expected := `
# HELP vcv_vault_connected Vault connection status (1=connected,0=disconnected)
# TYPE vcv_vault_connected gauge
vcv_vault_connected{vault_id="__all__"} 1
vcv_vault_connected{vault_id="vault-a"} 1
`
	require.NoError(t, testutil.CollectAndCompare(collector, strings.NewReader(expected), "vcv_vault_connected"))
	off.AssertNotCalled(t, "CheckConnection", mock.Anything)
}
