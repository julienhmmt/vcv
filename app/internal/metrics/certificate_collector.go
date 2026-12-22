package metrics

import (
	"context"
	"errors"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"vcv/internal/certs"
	"vcv/internal/config"
	"vcv/internal/logger"
	"vcv/internal/vault"
)

const allLabelValue string = "__all__"

// expiryBucketNames lists the expiry time buckets in emission order.
var expiryBucketNames = []string{"0-7d", "7-30d", "30-90d", "90d+", "expired", "revoked"}

// zeroExpiryBuckets returns a fresh counter map with every expiry bucket at 0.
func zeroExpiryBuckets() map[string]int {
	counts := make(map[string]int, len(expiryBucketNames))
	for _, bucket := range expiryBucketNames {
		counts[bucket] = 0
	}
	return counts
}

// incCounter2 increments a vaultID → pki counter, allocating intermediate maps.
func incCounter2(m map[string]map[string]int, vaultID string, pki string) {
	if m[vaultID] == nil {
		m[vaultID] = make(map[string]int)
	}
	m[vaultID][pki]++
}

// counter2At reads a vaultID → pki counter, returning 0 for missing keys.
func counter2At(m map[string]map[string]int, vaultID string, pki string) int {
	return m[vaultID][pki]
}

// incCounter3 increments a vaultID → pki → label counter, allocating intermediate maps.
func incCounter3(m map[string]map[string]map[string]int, vaultID string, pki string, label string) {
	if m[vaultID] == nil {
		m[vaultID] = make(map[string]map[string]int)
	}
	if m[vaultID][pki] == nil {
		m[vaultID][pki] = make(map[string]int)
	}
	m[vaultID][pki][label]++
}

// unionKeys returns the sorted union of the key sets of the given maps.
func unionKeys[V any](maps ...map[string]V) []string {
	seen := make(map[string]struct{})
	for _, m := range maps {
		for key := range m {
			seen[key] = struct{}{}
		}
	}
	keys := make([]string, 0, len(seen))
	for key := range seen {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// expiryBucketLabel classifies days-until-expiry into an expiry bucket name.
func expiryBucketLabel(daysRemaining int) string {
	switch {
	case daysRemaining < 0:
		return "expired"
	case daysRemaining <= 7:
		return "0-7d"
	case daysRemaining <= 30:
		return "7-30d"
	case daysRemaining <= 90:
		return "30-90d"
	default:
		return "90d+"
	}
}

// scrapeListTimeout bounds the certificate listing of one scrape. It is
// generous so a cold inventory can still complete and warm the client cache
// even when Prometheus gives up on the scrape first.
const scrapeListTimeout = 60 * time.Second

// scrapeCheckTimeout bounds the Vault connection checks of one scrape (same
// budget as /api/status).
const scrapeCheckTimeout = 5 * time.Second

// scrapeConnectionCacheTTL reuses Vault connection checks across scrapes so a
// rate-limit-exempt /metrics endpoint cannot fan out to every vault per request.
const scrapeConnectionCacheTTL = 5 * time.Second

// connectionSnapshot is one round of Vault connection checks. Its slice is
// shared by every scrape inside the TTL and must not be mutated.
type connectionSnapshot struct {
	at         time.Time
	overallErr error
	statuses   []vault.InstanceStatus
}

// perCertificateCardinalityWarnThreshold logs an extra warn when inventory size exceeds this while per_certificate is on.
const perCertificateCardinalityWarnThreshold = 500

var (
	perCertWarnOnce            sync.Once
	perCertCountWarnOnce       sync.Once
	cacheSizeDesc              = prometheus.NewDesc("vcv_cache_size", "Number of items currently cached", nil, nil)
	certificatesLastFetchDesc  = prometheus.NewDesc("vcv_certificates_last_fetch_timestamp_seconds", "Timestamp of last successful certificates fetch", nil, nil)
	certificatesTotalDesc      = prometheus.NewDesc("vcv_certificates_total", "Total certificates grouped by status", []string{"vault_id", "pki", "status"}, nil)
	expiredCountDesc           = prometheus.NewDesc("vcv_certificates_expired_count", "Number of expired certificates", nil, nil)
	expiringSoonCountDesc      = prometheus.NewDesc("vcv_certificates_expiring_soon_count", "Number of certificates expiring soon within threshold window", []string{"vault_id", "pki", "level"}, nil)
	expiryTimestampDesc        = prometheus.NewDesc("vcv_certificate_expiry_timestamp_seconds", "Per-certificate expiration timestamp (high cardinality: certificate_id + common_name labels); status is valid|revoked|expired only", []string{"certificate_id", "common_name", "status", "vault_id", "pki"}, nil)
	daysUntilExpiryDesc        = prometheus.NewDesc("vcv_certificate_days_until_expiry", "Per-certificate days until expiry (high cardinality: certificate_id + common_name labels); status is valid|revoked|expired only", []string{"certificate_id", "common_name", "status", "vault_id", "pki"}, nil)
	expiryBucketDesc           = prometheus.NewDesc("vcv_certificates_expiry_bucket", "Number of certificates expiring in time bucket", []string{"vault_id", "pki", "bucket"}, nil)
	thresholdCriticalDesc      = prometheus.NewDesc("vcv_expiration_threshold_critical_days", "Configured critical expiration threshold in days", nil, nil)
	thresholdWarningDesc       = prometheus.NewDesc("vcv_expiration_threshold_warning_days", "Configured warning expiration threshold in days", nil, nil)
	lastScrapeDurationDesc     = prometheus.NewDesc("vcv_certificate_exporter_last_scrape_duration_seconds", "Duration of the last certificate scrape in seconds", nil, nil)
	lastScrapeSuccessDesc      = prometheus.NewDesc("vcv_certificate_exporter_last_scrape_success", "Whether the last scrape succeeded (1) or failed (0)", nil, nil)
	vaultConnectedDesc         = prometheus.NewDesc("vcv_vault_connected", "Vault connection status (1=connected,0=disconnected)", []string{"vault_id"}, nil)
	vaultListCertsSuccessDesc  = prometheus.NewDesc("vcv_vault_list_certificates_success", "Whether the last Vault certificate listing succeeded (1) or failed (0)", []string{"vault_id"}, nil)
	vaultListCertsDurationDesc = prometheus.NewDesc("vcv_vault_list_certificates_duration_seconds", "Duration of the last Vault certificate listing in seconds", []string{"vault_id"}, nil)
	vaultListCertsErrorDesc    = prometheus.NewDesc("vcv_vault_list_certificates_error", "Whether the last Vault certificate listing errored (1) or not (0)", []string{"vault_id"}, nil)
	partialScrapeDesc          = prometheus.NewDesc("vcv_certificates_partial_scrape", "Whether the last scrape was partial (1) due to per-vault errors", []string{"vault_id"}, nil)
	configuredVaultsDesc       = prometheus.NewDesc("vcv_vaults_configured", "Number of Vault instances configured", nil, nil)
	configuredMountsDesc       = prometheus.NewDesc("vcv_pki_mounts_configured", "Number of PKI mounts configured for a vault", []string{"vault_id"}, nil)
	certsByIssuerDesc          = prometheus.NewDesc("vcv_certificates_by_issuer_total", "Total certificates grouped by issuer CN", []string{"vault_id", "pki", "issuer_cn"}, nil)
	certsByKeyTypeDesc         = prometheus.NewDesc("vcv_certificates_by_key_type_total", "Total certificates grouped by key algorithm and size", []string{"vault_id", "pki", "algorithm", "key_size"}, nil)
	weakKeysDesc               = prometheus.NewDesc("vcv_certificates_weak_keys_total", "Number of certificates with weak cryptographic keys", []string{"vault_id", "pki"}, nil)
	certsWithSansDesc          = prometheus.NewDesc("vcv_certificates_with_sans_total", "Number of certificates with Subject Alternative Names", []string{"vault_id", "pki"}, nil)
	sanCountBucketDesc         = prometheus.NewDesc("vcv_certificates_san_count_bucket", "Number of certificates grouped by SAN count range", []string{"vault_id", "pki", "bucket"}, nil)
	ageBucketDesc              = prometheus.NewDesc("vcv_certificates_age_bucket", "Number of certificates grouped by age since issuance", []string{"vault_id", "pki", "bucket"}, nil)
	issuedLast24hDesc          = prometheus.NewDesc("vcv_certificates_issued_last_24h", "Number of certificates issued in the last 24 hours", []string{"vault_id", "pki"}, nil)
	issuedLast7dDesc           = prometheus.NewDesc("vcv_certificates_issued_last_7d", "Number of certificates issued in the last 7 days", []string{"vault_id", "pki"}, nil)
	issuedLast30dDesc          = prometheus.NewDesc("vcv_certificates_issued_last_30d", "Number of certificates issued in the last 30 days", []string{"vault_id", "pki"}, nil)
	pinnedCertExpiryDesc       = prometheus.NewDesc("vcv_pinned_certificate_expiry_timestamp_seconds", "Expiration timestamp for pinned certificates", []string{"certificate_id", "common_name", "status", "vault_id", "pki"}, nil)
	pinnedCertDaysDesc         = prometheus.NewDesc("vcv_pinned_certificate_days_until_expiry", "Days until expiry for pinned certificates", []string{"certificate_id", "common_name", "status", "vault_id", "pki"}, nil)
)

type certificateCollector struct {
	vaultClient        vault.Client
	statusClients      map[string]vault.Client
	thresholds         config.ExpirationThresholds
	perCertificate     bool
	enhancedMetrics    bool
	pinnedCertificates []string
	configuredVaults   []config.VaultInstance
	registry           *vault.Registry
	now                func() time.Time
	listTimeout        time.Duration
	checkTimeout       time.Duration
	connMu             sync.Mutex
	connSnap           *connectionSnapshot
}

// NewCertificateCollector returns a Prometheus collector exposing certificate inventory and expiry status.

func NewCertificateCollector(vaultClient vault.Client, statusClients map[string]vault.Client, thresholds config.ExpirationThresholds, metricsConfig config.MetricsConfig) prometheus.Collector {
	critical := thresholds.Critical
	if critical <= 0 {
		critical = 7
	}
	warning := thresholds.Warning
	if warning <= 0 {
		warning = 30
	}
	clients := statusClients
	if clients == nil {
		clients = map[string]vault.Client{}
	}
	return &certificateCollector{
		vaultClient:        vaultClient,
		statusClients:      clients,
		thresholds:         config.ExpirationThresholds{Critical: critical, Warning: warning},
		perCertificate:     metricsConfig.PerCertificate,
		enhancedMetrics:    metricsConfig.EnhancedMetrics,
		pinnedCertificates: metricsConfig.PinnedCertificates,
		configuredVaults:   []config.VaultInstance{},
		now:                time.Now,
		listTimeout:        scrapeListTimeout,
		checkTimeout:       scrapeCheckTimeout,
	}
}

// NewCertificateCollectorWithVaults also reports the configured vaults, and
// skips the connection check of vaults the registry has disabled.
func NewCertificateCollectorWithVaults(vaultClient vault.Client, statusClients map[string]vault.Client, thresholds config.ExpirationThresholds, metricsConfig config.MetricsConfig, vaults []config.VaultInstance, registry *vault.Registry) prometheus.Collector {
	collector := NewCertificateCollector(vaultClient, statusClients, thresholds, metricsConfig)
	typed, ok := collector.(*certificateCollector)
	if !ok {
		return collector
	}
	typed.configuredVaults = append([]config.VaultInstance{}, vaults...)
	typed.registry = registry
	return typed
}

func (collector *certificateCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- cacheSizeDesc
	ch <- certificatesLastFetchDesc
	ch <- certificatesTotalDesc
	ch <- expiredCountDesc
	ch <- expiringSoonCountDesc
	ch <- expiryTimestampDesc
	ch <- daysUntilExpiryDesc
	ch <- expiryBucketDesc
	ch <- thresholdCriticalDesc
	ch <- thresholdWarningDesc
	ch <- lastScrapeDurationDesc
	ch <- lastScrapeSuccessDesc
	ch <- vaultConnectedDesc
	ch <- vaultListCertsSuccessDesc
	ch <- vaultListCertsDurationDesc
	ch <- vaultListCertsErrorDesc
	ch <- partialScrapeDesc
	ch <- configuredVaultsDesc
	ch <- configuredMountsDesc
	ch <- certsByIssuerDesc
	ch <- certsByKeyTypeDesc
	ch <- weakKeysDesc
	ch <- certsWithSansDesc
	ch <- sanCountBucketDesc
	ch <- ageBucketDesc
	ch <- issuedLast24hDesc
	ch <- issuedLast7dDesc
	ch <- issuedLast30dDesc
	ch <- pinnedCertExpiryDesc
	ch <- pinnedCertDaysDesc
}

func (collector *certificateCollector) Collect(ch chan<- prometheus.Metric) {
	scrapeStart := time.Now()
	listCtx, cancelList := context.WithTimeout(context.Background(), collector.listTimeout)
	defer cancelList()
	certificates, listResults, err := collector.listCertificatesWithVaultResults(listCtx)
	scrapeDuration := time.Since(scrapeStart).Seconds()
	ch <- prometheus.MustNewConstMetric(lastScrapeDurationDesc, prometheus.GaugeValue, scrapeDuration)
	if err != nil {
		ch <- prometheus.MustNewConstMetric(lastScrapeSuccessDesc, prometheus.GaugeValue, 0)
		collector.emitConfigurationMetrics(ch)
		collector.emitVaultConnectionMetrics(ch)
		if len(listResults) == 0 {
			collector.emitVaultListingFailureMetrics(ch, scrapeDuration)
			return
		}
		collector.emitVaultListingMetrics(ch, listResults, scrapeDuration)
		return
	}
	ch <- prometheus.MustNewConstMetric(lastScrapeSuccessDesc, prometheus.GaugeValue, 1)
	now := collector.now()

	collector.emitConfigurationMetrics(ch)

	collector.emitVaultConnectionMetrics(ch)
	collector.emitVaultListingMetrics(ch, listResults, scrapeDuration)

	validCount, revokedCount, expiredCount := collector.countStatuses(certificates, now)
	warningSoonCount, criticalSoonCount := collector.countExpiringSoon(certificates, now)
	cacheSize := collector.getCacheSize()

	ch <- prometheus.MustNewConstMetric(cacheSizeDesc, prometheus.GaugeValue, float64(cacheSize))
	ch <- prometheus.MustNewConstMetric(certificatesLastFetchDesc, prometheus.GaugeValue, float64(now.Unix()))
	ch <- prometheus.MustNewConstMetric(certificatesTotalDesc, prometheus.GaugeValue, float64(validCount), allLabelValue, allLabelValue, "valid")
	ch <- prometheus.MustNewConstMetric(certificatesTotalDesc, prometheus.GaugeValue, float64(revokedCount), allLabelValue, allLabelValue, "revoked")
	ch <- prometheus.MustNewConstMetric(certificatesTotalDesc, prometheus.GaugeValue, float64(expiredCount), allLabelValue, allLabelValue, "expired")
	ch <- prometheus.MustNewConstMetric(expiredCountDesc, prometheus.GaugeValue, float64(expiredCount))
	ch <- prometheus.MustNewConstMetric(expiringSoonCountDesc, prometheus.GaugeValue, float64(warningSoonCount), allLabelValue, allLabelValue, "warning")
	ch <- prometheus.MustNewConstMetric(expiringSoonCountDesc, prometheus.GaugeValue, float64(criticalSoonCount), allLabelValue, allLabelValue, "critical")
	ch <- prometheus.MustNewConstMetric(thresholdCriticalDesc, prometheus.GaugeValue, float64(collector.thresholds.Critical))
	ch <- prometheus.MustNewConstMetric(thresholdWarningDesc, prometheus.GaugeValue, float64(collector.thresholds.Warning))
	collector.emitCertificateAggregationMetrics(ch, certificates, now)
	collector.emitPerCertificateMetrics(ch, certificates, now)
	if collector.enhancedMetrics {
		collector.emitEnhancedMetrics(ch, certificates, now)
		collector.emitIssuerMetrics(ch, certificates)
		collector.emitKeyTypeMetrics(ch, certificates)
		collector.emitSANMetrics(ch, certificates)
		collector.emitAgeMetrics(ch, certificates, now)
		collector.emitRenewalMetrics(ch, certificates, now)
	}
	collector.emitPinnedCertificateMetrics(ch, certificates, now)
}

func (collector *certificateCollector) listCertificatesWithVaultResults(ctx context.Context) ([]certs.Certificate, []vault.ListCertificatesByVaultResult, error) {
	if lister, ok := collector.vaultClient.(vault.CertificatesByVaultLister); ok {
		results := lister.ListCertificatesByVault(ctx)
		combined := make([]certs.Certificate, 0)
		anySuccess := false
		for _, result := range results {
			if result.ListError != nil {
				continue
			}
			anySuccess = true
			combined = append(combined, result.Certificates...)
		}
		if len(results) > 0 && !anySuccess {
			return []certs.Certificate{}, results, errors.New("all vault listings failed")
		}
		return combined, results, nil
	}
	certificates, err := collector.vaultClient.ListCertificates(ctx)
	return certificates, nil, err
}

// emitVaultConnectionMetrics runs the overall and per-vault connection checks
// concurrently under one deadline, so a hung Vault cannot stall the scrape.
func (collector *certificateCollector) emitVaultConnectionMetrics(ch chan<- prometheus.Metric) {
	snapshot := collector.connectionSnapshot()
	connectedOverall := 1.0
	if snapshot.overallErr != nil {
		connectedOverall = 0.0
	}
	ch <- prometheus.MustNewConstMetric(vaultConnectedDesc, prometheus.GaugeValue, connectedOverall, allLabelValue)
	for _, status := range snapshot.statuses {
		connected := 0.0
		if status.Connected {
			connected = 1.0
		}
		ch <- prometheus.MustNewConstMetric(vaultConnectedDesc, prometheus.GaugeValue, connected, status.ID)
	}
}

// connectionSnapshot returns the cached connection checks while they are
// younger than scrapeConnectionCacheTTL. The lock also single-flights
// concurrent scrapes so they share one round of checks.
func (collector *certificateCollector) connectionSnapshot() connectionSnapshot {
	collector.connMu.Lock()
	defer collector.connMu.Unlock()
	now := collector.now()
	if collector.connSnap != nil && now.Sub(collector.connSnap.at) < scrapeConnectionCacheTTL {
		return *collector.connSnap
	}
	snapshot := collector.checkVaultConnections()
	collector.connSnap = &snapshot
	return snapshot
}

// checkVaultConnections runs the overall and per-vault connection checks
// concurrently under one deadline, so a hung Vault cannot stall the scrape.
// Failed checks are cached too, so an outage is not re-probed on every scrape.
// The snapshot is stamped after the checks finish, so a slow check cannot
// expire its own snapshot before the queued scrapes read it.
func (collector *certificateCollector) checkVaultConnections() connectionSnapshot {
	ctx, cancel := context.WithTimeout(context.Background(), collector.checkTimeout)
	defer cancel()
	vaultIDs := make([]string, 0, len(collector.statusClients))
	for vaultID := range collector.statusClients {
		trimmed := strings.TrimSpace(vaultID)
		if trimmed == "" || (collector.registry != nil && !collector.registry.IsEnabled(trimmed)) {
			continue
		}
		vaultIDs = append(vaultIDs, trimmed)
	}
	sort.Strings(vaultIDs)
	overallErr := make(chan error, 1)
	go func() { overallErr <- collector.vaultClient.CheckConnection(ctx) }()
	statuses := vault.CheckInstances(ctx, vaultIDs, collector.statusClients, 0)
	overall := <-overallErr
	return connectionSnapshot{at: collector.now(), overallErr: overall, statuses: statuses}
}

func (collector *certificateCollector) countStatuses(certificates []certs.Certificate, now time.Time) (int, int, int) {
	validCount := 0
	revokedCount := 0
	expiredCount := 0
	for _, certificate := range certificates {
		status := collector.statusLabel(certificate, now)
		switch status {
		case "revoked":
			revokedCount++
		case "expired":
			expiredCount++
		default:
			validCount++
		}
	}
	return validCount, revokedCount, expiredCount
}

func (collector *certificateCollector) countExpiringSoon(certificates []certs.Certificate, now time.Time) (int, int) {
	return certs.CountExpiring(certificates, collector.thresholds.Warning, collector.thresholds.Critical, now)
}

func (collector *certificateCollector) getCacheSize() int {
	if sizer, ok := collector.vaultClient.(vault.CacheSizer); ok {
		return sizer.CacheSize()
	}
	return 0
}

func (collector *certificateCollector) emitConfigurationMetrics(ch chan<- prometheus.Metric) {
	configuredVaults := collector.configuredVaults
	if len(configuredVaults) == 0 {
		ch <- prometheus.MustNewConstMetric(configuredVaultsDesc, prometheus.GaugeValue, 0)
		ch <- prometheus.MustNewConstMetric(configuredMountsDesc, prometheus.GaugeValue, 0, allLabelValue)
		return
	}
	ch <- prometheus.MustNewConstMetric(configuredVaultsDesc, prometheus.GaugeValue, float64(len(configuredVaults)))
	totalMounts := 0
	for _, instance := range configuredVaults {
		vaultID := strings.TrimSpace(instance.ID)
		if vaultID == "" {
			continue
		}
		mountCount := 0
		for _, mount := range instance.PKIMounts {
			if strings.TrimSpace(mount) == "" {
				continue
			}
			mountCount++
		}
		totalMounts += mountCount
		ch <- prometheus.MustNewConstMetric(configuredMountsDesc, prometheus.GaugeValue, float64(mountCount), vaultID)
	}
	ch <- prometheus.MustNewConstMetric(configuredMountsDesc, prometheus.GaugeValue, float64(totalMounts), allLabelValue)
}

func (collector *certificateCollector) emitVaultListingMetrics(ch chan<- prometheus.Metric, listResults []vault.ListCertificatesByVaultResult, scrapeDuration float64) {
	ch <- prometheus.MustNewConstMetric(vaultListCertsDurationDesc, prometheus.GaugeValue, scrapeDuration, allLabelValue)
	if len(listResults) == 0 {
		ch <- prometheus.MustNewConstMetric(vaultListCertsSuccessDesc, prometheus.GaugeValue, 1, allLabelValue)
		ch <- prometheus.MustNewConstMetric(vaultListCertsErrorDesc, prometheus.GaugeValue, 0, allLabelValue)
		ch <- prometheus.MustNewConstMetric(partialScrapeDesc, prometheus.GaugeValue, 0, allLabelValue)
		return
	}
	sort.Slice(listResults, func(left int, right int) bool {
		return listResults[left].VaultID < listResults[right].VaultID
	})
	partial := 0.0
	for _, result := range listResults {
		vaultID := strings.TrimSpace(result.VaultID)
		if vaultID == "" {
			continue
		}
		duration := result.Duration.Seconds()
		success := 1.0
		errorValue := 0.0
		if result.ListError != nil {
			success = 0.0
			errorValue = 1.0
			partial = 1.0
		}
		ch <- prometheus.MustNewConstMetric(vaultListCertsSuccessDesc, prometheus.GaugeValue, success, vaultID)
		ch <- prometheus.MustNewConstMetric(vaultListCertsErrorDesc, prometheus.GaugeValue, errorValue, vaultID)
		ch <- prometheus.MustNewConstMetric(vaultListCertsDurationDesc, prometheus.GaugeValue, duration, vaultID)
	}
	allSuccess := 1.0
	allError := 0.0
	if partial > 0 {
		allSuccess = 0.0
		allError = 1.0
	}
	ch <- prometheus.MustNewConstMetric(vaultListCertsSuccessDesc, prometheus.GaugeValue, allSuccess, allLabelValue)
	ch <- prometheus.MustNewConstMetric(vaultListCertsErrorDesc, prometheus.GaugeValue, allError, allLabelValue)
	ch <- prometheus.MustNewConstMetric(partialScrapeDesc, prometheus.GaugeValue, partial, allLabelValue)
}

func (collector *certificateCollector) emitVaultListingFailureMetrics(ch chan<- prometheus.Metric, scrapeDuration float64) {
	ch <- prometheus.MustNewConstMetric(vaultListCertsDurationDesc, prometheus.GaugeValue, scrapeDuration, allLabelValue)
	ch <- prometheus.MustNewConstMetric(vaultListCertsSuccessDesc, prometheus.GaugeValue, 0, allLabelValue)
	ch <- prometheus.MustNewConstMetric(vaultListCertsErrorDesc, prometheus.GaugeValue, 1, allLabelValue)
	ch <- prometheus.MustNewConstMetric(partialScrapeDesc, prometheus.GaugeValue, 1, allLabelValue)
}

// tallyAggregation accumulates one certificate into the status totals and
// expiring-soon counters keyed by vault+PKI.
func (collector *certificateCollector) tallyAggregation(certificate certs.Certificate, now time.Time, totals map[string]map[string]int, soon map[string]map[string]int) {
	vaultID, pki := extractVaultIDAndPKI(certificate.ID)
	key := buildAggregationKey(vaultID, pki)
	status := collector.statusLabel(certificate, now)
	if totals[key] == nil {
		totals[key] = map[string]int{"valid": 0, "revoked": 0, "expired": 0}
	}
	totals[key][status] = totals[key][status] + 1
	if status != "valid" || certificate.ExpiresAt.IsZero() {
		return
	}
	daysRemaining := daysUntil(certificate.ExpiresAt.UTC(), now.UTC())
	if daysRemaining < 0 {
		return
	}
	if soon[key] == nil {
		soon[key] = map[string]int{"warning": 0, "critical": 0}
	}
	if collector.thresholds.Warning > 0 && daysRemaining <= collector.thresholds.Warning {
		soon[key]["warning"] = soon[key]["warning"] + 1
	}
	if collector.thresholds.Critical > 0 && daysRemaining <= collector.thresholds.Critical {
		soon[key]["critical"] = soon[key]["critical"] + 1
	}
}

func (collector *certificateCollector) emitCertificateAggregationMetrics(ch chan<- prometheus.Metric, certificates []certs.Certificate, now time.Time) {
	totals := make(map[string]map[string]int)
	soon := make(map[string]map[string]int)
	for _, certificate := range certificates {
		collector.tallyAggregation(certificate, now, totals, soon)
	}

	keys := make([]string, 0, len(totals))
	for key := range totals {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		vaultID, pki := splitAggregationKey(key)
		for _, status := range []string{"valid", "revoked", "expired"} {
			ch <- prometheus.MustNewConstMetric(certificatesTotalDesc, prometheus.GaugeValue, float64(totals[key][status]), vaultID, pki, status)
		}
		counts, ok := soon[key]
		if !ok {
			counts = map[string]int{"warning": 0, "critical": 0}
		}
		ch <- prometheus.MustNewConstMetric(expiringSoonCountDesc, prometheus.GaugeValue, float64(counts["warning"]), vaultID, pki, "warning")
		ch <- prometheus.MustNewConstMetric(expiringSoonCountDesc, prometheus.GaugeValue, float64(counts["critical"]), vaultID, pki, "critical")
	}
}

func (collector *certificateCollector) emitPerCertificateMetrics(ch chan<- prometheus.Metric, certificates []certs.Certificate, now time.Time) {
	if !collector.perCertificate {
		return
	}
	perCertWarnOnce.Do(func() {
		logger.Get().Warn().Msg("metrics.per_certificate is enabled: high Prometheus cardinality (certificate_id, common_name labels)")
	})
	if len(certificates) > perCertificateCardinalityWarnThreshold {
		perCertCountWarnOnce.Do(func() {
			logger.Get().Warn().
				Int("certificate_count", len(certificates)).
				Int("threshold", perCertificateCardinalityWarnThreshold).
				Msg("metrics.per_certificate inventory exceeds recommended size for per-series labels")
		})
	}
	emitEnhanced := collector.enhancedMetrics
	for _, certificate := range certificates {
		if certificate.ExpiresAt.IsZero() {
			continue
		}
		vaultID, pki := extractVaultIDAndPKI(certificate.ID)
		status := collector.statusLabel(certificate, now)
		expiryTimestamp := float64(certificate.ExpiresAt.Unix())
		ch <- prometheus.MustNewConstMetric(expiryTimestampDesc, prometheus.GaugeValue, expiryTimestamp, certificate.ID, certificate.CommonName, status, vaultID, pki)
		if emitEnhanced {
			daysRemaining := float64(daysUntil(certificate.ExpiresAt.UTC(), now.UTC()))
			ch <- prometheus.MustNewConstMetric(daysUntilExpiryDesc, prometheus.GaugeValue, daysRemaining, certificate.ID, certificate.CommonName, status, vaultID, pki)
		}
	}
}

func (collector *certificateCollector) statusLabel(certificate certs.Certificate, now time.Time) string {
	if certificate.Revoked {
		return "revoked"
	}
	if !certificate.ExpiresAt.IsZero() && certificate.ExpiresAt.Before(now) {
		return "expired"
	}
	return "valid"
}

func buildAggregationKey(vaultID string, pki string) string {
	return vaultID + "|" + pki
}

func splitAggregationKey(key string) (string, string) {
	parts := strings.SplitN(key, "|", 2)
	if len(parts) != 2 {
		return "", ""
	}
	return parts[0], parts[1]
}

func extractVaultIDAndPKI(certificateID string) (string, string) {
	trimmed := strings.TrimSpace(certificateID)
	if trimmed == "" {
		return "", ""
	}
	vaultID := allLabelValue
	mountSerial := trimmed
	if parts := strings.SplitN(trimmed, "|", 2); len(parts) == 2 {
		candidate := strings.TrimSpace(parts[0])
		if candidate != "" {
			vaultID = candidate
		}
		mountSerial = strings.TrimSpace(parts[1])
	}
	parts := strings.SplitN(mountSerial, ":", 2)
	if len(parts) < 2 {
		return vaultID, ""
	}
	return vaultID, strings.TrimSpace(parts[0])
}

func daysUntil(expiresAt time.Time, now time.Time) int {
	if expiresAt.IsZero() {
		return -1
	}
	diff := expiresAt.Sub(now)
	return int(math.Floor(diff.Hours() / 24))
}

// emitExpiryBuckets emits per vault+PKI bucket metrics followed by the
// aggregated all-vault totals.
func emitExpiryBuckets(ch chan<- prometheus.Metric, buckets map[string]map[string]map[string]int) {
	for _, vaultID := range sortedStringKeys(buckets) {
		for _, pki := range sortedStringKeys(buckets[vaultID]) {
			for _, bucket := range expiryBucketNames {
				ch <- prometheus.MustNewConstMetric(expiryBucketDesc, prometheus.GaugeValue, float64(buckets[vaultID][pki][bucket]), vaultID, pki, bucket)
			}
		}
	}
	allBuckets := zeroExpiryBuckets()
	for vaultID := range buckets {
		for pki := range buckets[vaultID] {
			for bucket, count := range buckets[vaultID][pki] {
				allBuckets[bucket] += count
			}
		}
	}
	for _, bucket := range expiryBucketNames {
		ch <- prometheus.MustNewConstMetric(expiryBucketDesc, prometheus.GaugeValue, float64(allBuckets[bucket]), allLabelValue, allLabelValue, bucket)
	}
}

func (collector *certificateCollector) emitEnhancedMetrics(ch chan<- prometheus.Metric, certificates []certs.Certificate, now time.Time) {
	buckets := make(map[string]map[string]map[string]int)
	for _, certificate := range certificates {
		vaultID, pki := extractVaultIDAndPKI(certificate.ID)
		if certificate.Revoked {
			incCounter3(buckets, vaultID, pki, "revoked")
			continue
		}
		if certificate.ExpiresAt.IsZero() {
			continue
		}
		incCounter3(buckets, vaultID, pki, expiryBucketLabel(daysUntil(certificate.ExpiresAt.UTC(), now.UTC())))
	}
	emitExpiryBuckets(ch, buckets)
}
