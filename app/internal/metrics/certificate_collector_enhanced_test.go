package metrics

import (
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"vcv/internal/certs"
)

type recordedMetric struct {
	desc   string
	labels map[string]string
	value  float64
}

func drainMetrics(t *testing.T, ch chan prometheus.Metric) []recordedMetric {
	t.Helper()
	close(ch)
	var out []recordedMetric
	for m := range ch {
		var pb dto.Metric
		require.NoError(t, m.Write(&pb))
		labels := make(map[string]string, len(pb.GetLabel()))
		for _, lp := range pb.GetLabel() {
			labels[lp.GetName()] = lp.GetValue()
		}
		out = append(out, recordedMetric{
			desc:   m.Desc().String(),
			labels: labels,
			value:  pb.GetGauge().GetValue(),
		})
	}
	return out
}

func findMetricValue(t *testing.T, metrics []recordedMetric, descSubstring string, wantLabels map[string]string) (float64, bool) {
	t.Helper()
	for _, m := range metrics {
		if descSubstring != "" && !assert.ObjectsAreEqual(true, containsSubstring(m.desc, descSubstring)) {
			continue
		}
		if len(m.labels) != len(wantLabels) {
			continue
		}
		match := true
		for k, v := range wantLabels {
			if m.labels[k] != v {
				match = false
				break
			}
		}
		if match {
			return m.value, true
		}
	}
	return 0, false
}

func containsSubstring(s, substr string) bool {
	return len(substr) == 0 || (len(s) >= len(substr) && indexString(s, substr) >= 0)
}

func indexString(s, substr string) int {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

func requireMetricValue(t *testing.T, metrics []recordedMetric, descSubstring string, wantLabels map[string]string, want float64) {
	t.Helper()
	got, ok := findMetricValue(t, metrics, descSubstring, wantLabels)
	require.True(t, ok, "metric %q with labels %v not found", descSubstring, wantLabels)
	assert.Equal(t, want, got, "metric %q with labels %v", descSubstring, wantLabels)
}

func TestExtractIssuerCN_UsesIssuerField(t *testing.T) {
	got := extractIssuerCN(certs.Certificate{CommonName: "app.example.com", IssuerCN: "Internal Intermediate CA"})
	assert.Equal(t, "Internal Intermediate CA", got)
	assert.Equal(t, "unknown", extractIssuerCN(certs.Certificate{CommonName: "app.example.com"}))
}

func TestExtractKeyInfo_UsesCertificateFields(t *testing.T) {
	algo, size := extractKeyInfo(certs.Certificate{KeyAlgorithm: "RSA", KeySize: 1024})
	assert.Equal(t, "RSA", algo)
	assert.Equal(t, "1024", size)
	assert.True(t, isWeakKey(algo, size))
	algo, size = extractKeyInfo(certs.Certificate{})
	assert.Equal(t, "unknown", algo)
	assert.Equal(t, "0", size)
}

func TestEmitKeyTypeMetrics_WeakRSA1024(t *testing.T) {
	collector := &certificateCollector{enhancedMetrics: true}
	ch := make(chan prometheus.Metric, 16)
	certificates := []certs.Certificate{{
		ID:           "vault-a|pki:aa:bb",
		CommonName:   "weak.example.com",
		KeyAlgorithm: "RSA",
		KeySize:      1024,
		ExpiresAt:    time.Now().Add(30 * 24 * time.Hour),
	}}
	collector.emitKeyTypeMetrics(ch, certificates)
	close(ch)
	metricCount := 0
	for range ch {
		metricCount++
	}
	assert.GreaterOrEqual(t, metricCount, 1)
	assert.True(t, isWeakKey("RSA", "1024"))
}

func TestEmitIssuerMetrics_UsesIssuerCN(t *testing.T) {
	collector := &certificateCollector{enhancedMetrics: true}
	ch := make(chan prometheus.Metric, 8)
	certificates := []certs.Certificate{{
		ID:         "vault-a|pki:aa:bb",
		CommonName: "app.example.com",
		IssuerCN:   "My Issuer CA",
		ExpiresAt:  time.Now().Add(30 * 24 * time.Hour),
	}}
	collector.emitIssuerMetrics(ch, certificates)
	close(ch)
	count := 0
	for range ch {
		count++
	}
	assert.GreaterOrEqual(t, count, 1)
}

func TestIsWeakKey(t *testing.T) {
	tests := []struct {
		algorithm string
		keySize   string
		weak      bool
	}{
		{"RSA", "512", true},
		{"RSA", "768", true},
		{"RSA", "1536", true},
		{"RSA", "2047", true},
		{"rsa", "1024", true},
		{"RSA", "2048", false},
		{"RSA", "4096", false},
		{"RSA", "0", false},
		{"RSA", "unknown", false},
		{"DSA", "0", true},
		{"dsa", "2048", true},
		{"ECDSA", "224", true},
		{"ecdsa", "224", true},
		{"ECDSA", "192", true},
		{"ECDSA", "0", false},
		{"ECDSA", "256", false},
		{"ECDSA", "384", false},
		{"Ed25519", "256", false},
	}
	for _, tt := range tests {
		t.Run(tt.algorithm+"_"+tt.keySize, func(t *testing.T) {
			assert.Equal(t, tt.weak, isWeakKey(tt.algorithm, tt.keySize))
		})
	}
}

func TestMatchesPattern_SlashAgnosticGlob(t *testing.T) {
	tests := []struct {
		pattern string
		value   string
		want    bool
	}{
		{"", "", true},
		{"", "a", false},
		{"*", "", true},
		{"*", "vault-a|team/sub/pki:aa:bb", true},
		{"vault-a|team/*:aa*", "vault-a|team/pki:aa:bb", true},
		{"vault-a|team/*:aa*", "vault-a|team/sub/pki:aa:bb", true},
		{"vault-a|team/?/pki:aa", "vault-a|team/x/pki:aa", true},
		{"vault-a|team/?/pki:aa", "vault-a|team/xy/pki:aa", false},
		{"a?c", "a/c", true},
		{"*.example.com", "sub.example.com", true},
		{"*.example.com", "a/b.example.com", true},
		{"*.example.com", "example.org", false},
	}
	for _, tt := range tests {
		t.Run(tt.pattern+"__"+tt.value, func(t *testing.T) {
			assert.Equal(t, tt.want, matchesPattern(tt.pattern, tt.value))
		})
	}
}

func TestEmitKeyTypeMetrics_UnderscoreAlgorithmAndAllAggregate(t *testing.T) {
	collector := &certificateCollector{enhancedMetrics: true}
	ch := make(chan prometheus.Metric, 32)
	certificates := []certs.Certificate{
		{ID: "vault-a|pki:1", KeyAlgorithm: "RSA_PSS", KeySize: 2048},
		{ID: "vault-b|pki:2", KeyAlgorithm: "RSA_PSS", KeySize: 2048},
		{ID: "vault-b|pki:3", KeyAlgorithm: "ECDSA", KeySize: 224},
	}

	collector.emitKeyTypeMetrics(ch, certificates)
	recorded := drainMetrics(t, ch)

	requireMetricValue(t, recorded, "vcv_certificates_by_key_type_total", map[string]string{
		"vault_id": "vault-a", "pki": "pki", "algorithm": "RSA_PSS", "key_size": "2048",
	}, 1)
	requireMetricValue(t, recorded, "vcv_certificates_by_key_type_total", map[string]string{
		"vault_id": "__all__", "pki": "__all__", "algorithm": "RSA_PSS", "key_size": "2048",
	}, 2)
	requireMetricValue(t, recorded, "vcv_certificates_by_key_type_total", map[string]string{
		"vault_id": "__all__", "pki": "__all__", "algorithm": "ECDSA", "key_size": "224",
	}, 1)
	requireMetricValue(t, recorded, "vcv_certificates_weak_keys_total", map[string]string{
		"vault_id": "vault-a", "pki": "pki",
	}, 0)
	requireMetricValue(t, recorded, "vcv_certificates_weak_keys_total", map[string]string{
		"vault_id": "vault-b", "pki": "pki",
	}, 1)
	requireMetricValue(t, recorded, "vcv_certificates_weak_keys_total", map[string]string{
		"vault_id": "__all__", "pki": "__all__",
	}, 1)
}

func TestEmitIssuerMetrics_AllAggregate(t *testing.T) {
	collector := &certificateCollector{enhancedMetrics: true}
	ch := make(chan prometheus.Metric, 16)
	certificates := []certs.Certificate{
		{ID: "vault-a|pki:1", IssuerCN: "Root CA"},
		{ID: "vault-b|pki:2", IssuerCN: "Root CA"},
		{ID: "vault-b|pki:3", IssuerCN: "Sub CA"},
	}

	collector.emitIssuerMetrics(ch, certificates)
	recorded := drainMetrics(t, ch)

	requireMetricValue(t, recorded, "vcv_certificates_by_issuer_total", map[string]string{
		"vault_id": "__all__", "pki": "__all__", "issuer_cn": "Root CA",
	}, 2)
	requireMetricValue(t, recorded, "vcv_certificates_by_issuer_total", map[string]string{
		"vault_id": "__all__", "pki": "__all__", "issuer_cn": "Sub CA",
	}, 1)
}

func TestEmitSANMetrics_AllAggregate(t *testing.T) {
	collector := &certificateCollector{enhancedMetrics: true}
	ch := make(chan prometheus.Metric, 32)
	certificates := []certs.Certificate{
		{ID: "vault-a|pki:1", Sans: nil},
		{ID: "vault-b|pki:2", Sans: []string{"a.example.com", "b.example.com"}},
	}

	collector.emitSANMetrics(ch, certificates)
	recorded := drainMetrics(t, ch)

	requireMetricValue(t, recorded, "vcv_certificates_with_sans_total", map[string]string{
		"vault_id": "__all__", "pki": "__all__",
	}, 1)
	requireMetricValue(t, recorded, "vcv_certificates_san_count_bucket", map[string]string{
		"vault_id": "__all__", "pki": "__all__", "bucket": "0",
	}, 1)
	requireMetricValue(t, recorded, "vcv_certificates_san_count_bucket", map[string]string{
		"vault_id": "__all__", "pki": "__all__", "bucket": "1-5",
	}, 1)
	requireMetricValue(t, recorded, "vcv_certificates_san_count_bucket", map[string]string{
		"vault_id": "__all__", "pki": "__all__", "bucket": "6-10",
	}, 0)
	requireMetricValue(t, recorded, "vcv_certificates_san_count_bucket", map[string]string{
		"vault_id": "__all__", "pki": "__all__", "bucket": "11+",
	}, 0)
}

func TestEmitAgeMetrics_SkipsFutureCreatedAtAndEmitsZeroAndAllAggregate(t *testing.T) {
	now := time.Date(2026, 4, 1, 12, 0, 0, 0, time.UTC)
	collector := &certificateCollector{enhancedMetrics: true}
	ch := make(chan prometheus.Metric, 64)
	certificates := []certs.Certificate{
		// CreatedAt 12 hours in the future (< 24h) must be skipped, not bucketed into 0-30d.
		{ID: "vault-future|pki:1", CreatedAt: now.Add(12 * time.Hour)},
		// Valid cert aged 10 days.
		{ID: "vault-ok|pki:2", CreatedAt: now.Add(-10 * 24 * time.Hour)},
	}

	collector.emitAgeMetrics(ch, certificates, now)
	recorded := drainMetrics(t, ch)

	// vault-future still emits zero-value series instead of disappearing.
	requireMetricValue(t, recorded, "vcv_certificates_age_bucket", map[string]string{
		"vault_id": "vault-future", "pki": "pki", "bucket": "0-30d",
	}, 0)
	requireMetricValue(t, recorded, "vcv_certificates_age_bucket", map[string]string{
		"vault_id": "vault-ok", "pki": "pki", "bucket": "0-30d",
	}, 1)
	// __all__ aggregate counts only the valid cert.
	requireMetricValue(t, recorded, "vcv_certificates_age_bucket", map[string]string{
		"vault_id": "__all__", "pki": "__all__", "bucket": "0-30d",
	}, 1)
	requireMetricValue(t, recorded, "vcv_certificates_age_bucket", map[string]string{
		"vault_id": "__all__", "pki": "__all__", "bucket": "1y+",
	}, 0)
}

func TestEmitRenewalMetrics_ZeroSeriesForOldCertsAndAllAggregate(t *testing.T) {
	now := time.Date(2026, 4, 1, 12, 0, 0, 0, time.UTC)
	collector := &certificateCollector{enhancedMetrics: true}
	ch := make(chan prometheus.Metric, 32)
	certificates := []certs.Certificate{
		// All certs in vault-old are >30d old; mount must still emit 0 series.
		{ID: "vault-old|pki:1", CreatedAt: now.Add(-60 * 24 * time.Hour)},
		// Recent cert in vault-new.
		{ID: "vault-new|pki:2", CreatedAt: now.Add(-2 * time.Hour)},
	}

	collector.emitRenewalMetrics(ch, certificates, now)
	recorded := drainMetrics(t, ch)

	requireMetricValue(t, recorded, "vcv_certificates_issued_last_24h", map[string]string{
		"vault_id": "vault-old", "pki": "pki",
	}, 0)
	requireMetricValue(t, recorded, "vcv_certificates_issued_last_7d", map[string]string{
		"vault_id": "vault-old", "pki": "pki",
	}, 0)
	requireMetricValue(t, recorded, "vcv_certificates_issued_last_30d", map[string]string{
		"vault_id": "vault-old", "pki": "pki",
	}, 0)
	requireMetricValue(t, recorded, "vcv_certificates_issued_last_24h", map[string]string{
		"vault_id": "__all__", "pki": "__all__",
	}, 1)
	requireMetricValue(t, recorded, "vcv_certificates_issued_last_7d", map[string]string{
		"vault_id": "__all__", "pki": "__all__",
	}, 1)
	requireMetricValue(t, recorded, "vcv_certificates_issued_last_30d", map[string]string{
		"vault_id": "__all__", "pki": "__all__",
	}, 1)
}
