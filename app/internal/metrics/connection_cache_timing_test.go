package metrics

import (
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

// A slow vault check that consumes the whole TTL must still leave the snapshot
// fresh for the scrapes queued behind it: the snapshot is stamped after the
// checks finish, not when they start.
func TestCollector_SlowCheckSnapshotStampedAfterCheck(t *testing.T) {
	start := time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC)
	clock := start
	overall := new(vault.MockClient)
	overall.On("CheckConnection", mock.Anything).Return(nil)
	overall.On("ListCertificates", mock.Anything).Return([]certs.Certificate{}, nil)
	mockVault := new(vault.MockClient)
	mockVault.On("ListCertificates", mock.Anything).Return([]certs.Certificate{}, nil)
	mockVault.On("CheckConnection", mock.Anything).Run(func(mock.Arguments) {
		clock = clock.Add(scrapeConnectionCacheTTL)
	}).Return(nil)
	vaultInstances := []config.VaultInstance{{ID: "vault-a"}}
	statusClients := map[string]vault.Client{"vault-a": mockVault}
	raw := NewCertificateCollectorWithVaults(overall, statusClients, config.ExpirationThresholds{Critical: 7, Warning: 30}, config.MetricsConfig{}, vaultInstances, nil)
	collector, ok := raw.(*certificateCollector)
	require.True(t, ok)
	collector.now = func() time.Time { return clock }

	testutil.CollectAndCount(collector)
	afterFirst := countConnectionChecks(mockVault)
	require.Greater(t, afterFirst, 0)

	testutil.CollectAndCount(collector)
	assert.Equal(t, afterFirst, countConnectionChecks(mockVault), "scrape queued behind a slow check must reuse its snapshot")
}
