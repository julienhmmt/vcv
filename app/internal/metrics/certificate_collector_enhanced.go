package metrics

import (
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"vcv/internal/certs"
)

// ageBucketNames lists the certificate age buckets in emission order.
var ageBucketNames = []string{"0-30d", "30-90d", "90-180d", "180-365d", "1y+"}

// sanBucketNames lists the SAN count buckets in emission order.
var sanBucketNames = []string{"0", "1-5", "6-10", "11+"}

// keyTypeKey uniquely identifies a key algorithm and size pair without string packing.
type keyTypeKey struct {
	algorithm string
	keySize   string
}

// sortedStringKeys returns sorted keys from a string-keyed map.
func sortedStringKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// sortedKeyTypeKeys returns keyTypeKey entries sorted by algorithm, then keySize.
func sortedKeyTypeKeys(m map[keyTypeKey]int) []keyTypeKey {
	keys := make([]keyTypeKey, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].algorithm != keys[j].algorithm {
			return keys[i].algorithm < keys[j].algorithm
		}
		return keys[i].keySize < keys[j].keySize
	})
	return keys
}

// matchesPattern checks if value matches a glob pattern where '*' matches any
// sequence of runes (including '/') and '?' matches any single rune.
func matchesPattern(pattern, value string) bool {
	p := []rune(pattern)
	v := []rune(value)
	pi, vi := 0, 0
	starIdx, matchIdx := -1, 0
	for vi < len(v) {
		switch {
		case pi < len(p) && (p[pi] == '?' || p[pi] == v[vi]):
			pi++
			vi++
		case pi < len(p) && p[pi] == '*':
			starIdx = pi
			matchIdx = vi
			pi++
		case starIdx != -1:
			pi = starIdx + 1
			matchIdx++
			vi = matchIdx
		default:
			return false
		}
	}
	for pi < len(p) && p[pi] == '*' {
		pi++
	}
	return pi == len(p)
}

// sanBucketLabel classifies a SAN count into a SAN bucket name.
func sanBucketLabel(sanCount int) string {
	switch {
	case sanCount == 0:
		return "0"
	case sanCount <= 5:
		return "1-5"
	case sanCount <= 10:
		return "6-10"
	default:
		return "11+"
	}
}

// emitIssuerMetrics emits metrics grouped by certificate issuer CN.
func (collector *certificateCollector) emitIssuerMetrics(ch chan<- prometheus.Metric, certificates []certs.Certificate) {
	issuerCounts := make(map[string]map[string]map[string]int)
	allIssuers := make(map[string]int)
	for _, certificate := range certificates {
		vaultID, pki := extractVaultIDAndPKI(certificate.ID)
		issuer := extractIssuerCN(certificate)
		incCounter3(issuerCounts, vaultID, pki, issuer)
		allIssuers[issuer]++
	}
	for _, vaultID := range sortedStringKeys(issuerCounts) {
		for _, pki := range sortedStringKeys(issuerCounts[vaultID]) {
			for _, issuer := range sortedStringKeys(issuerCounts[vaultID][pki]) {
				ch <- prometheus.MustNewConstMetric(certsByIssuerDesc, prometheus.GaugeValue, float64(issuerCounts[vaultID][pki][issuer]), vaultID, pki, issuer)
			}
		}
	}
	for _, issuer := range sortedStringKeys(allIssuers) {
		ch <- prometheus.MustNewConstMetric(certsByIssuerDesc, prometheus.GaugeValue, float64(allIssuers[issuer]), allLabelValue, allLabelValue, issuer)
	}
}

// emitKeyTypeMetrics emits metrics grouped by key algorithm and size, including weak key detection.
func (collector *certificateCollector) emitKeyTypeMetrics(ch chan<- prometheus.Metric, certificates []certs.Certificate) {
	keyTypeCounts := make(map[string]map[string]map[keyTypeKey]int)
	weakKeyCounts := make(map[string]map[string]int)
	allKeyTypes := make(map[keyTypeKey]int)
	allWeakKeys := 0
	for _, certificate := range certificates {
		vaultID, pki := extractVaultIDAndPKI(certificate.ID)
		algorithm, keySize := extractKeyInfo(certificate)
		key := keyTypeKey{algorithm: algorithm, keySize: keySize}
		if keyTypeCounts[vaultID] == nil {
			keyTypeCounts[vaultID] = make(map[string]map[keyTypeKey]int)
		}
		if keyTypeCounts[vaultID][pki] == nil {
			keyTypeCounts[vaultID][pki] = make(map[keyTypeKey]int)
		}
		keyTypeCounts[vaultID][pki][key]++
		allKeyTypes[key]++
		if isWeakKey(algorithm, keySize) {
			incCounter2(weakKeyCounts, vaultID, pki)
			allWeakKeys++
		}
	}
	for _, vaultID := range sortedStringKeys(keyTypeCounts) {
		for _, pki := range sortedStringKeys(keyTypeCounts[vaultID]) {
			for _, key := range sortedKeyTypeKeys(keyTypeCounts[vaultID][pki]) {
				ch <- prometheus.MustNewConstMetric(certsByKeyTypeDesc, prometheus.GaugeValue, float64(keyTypeCounts[vaultID][pki][key]), vaultID, pki, key.algorithm, key.keySize)
			}
			ch <- prometheus.MustNewConstMetric(weakKeysDesc, prometheus.GaugeValue, float64(counter2At(weakKeyCounts, vaultID, pki)), vaultID, pki)
		}
	}
	for _, key := range sortedKeyTypeKeys(allKeyTypes) {
		ch <- prometheus.MustNewConstMetric(certsByKeyTypeDesc, prometheus.GaugeValue, float64(allKeyTypes[key]), allLabelValue, allLabelValue, key.algorithm, key.keySize)
	}
	ch <- prometheus.MustNewConstMetric(weakKeysDesc, prometheus.GaugeValue, float64(allWeakKeys), allLabelValue, allLabelValue)
}

// emitSANMetrics emits metrics related to Subject Alternative Names.
func (collector *certificateCollector) emitSANMetrics(ch chan<- prometheus.Metric, certificates []certs.Certificate) {
	sanCounts := make(map[string]map[string]int)
	sanBuckets := make(map[string]map[string]map[string]int)
	allWithSans := 0
	allSanBuckets := make(map[string]int, len(sanBucketNames))
	for _, certificate := range certificates {
		vaultID, pki := extractVaultIDAndPKI(certificate.ID)
		sanCount := len(certificate.Sans)
		if sanCount > 0 {
			incCounter2(sanCounts, vaultID, pki)
			allWithSans++
		}
		bucket := sanBucketLabel(sanCount)
		incCounter3(sanBuckets, vaultID, pki, bucket)
		allSanBuckets[bucket]++
	}
	for _, vaultID := range sortedStringKeys(sanBuckets) {
		for _, pki := range sortedStringKeys(sanBuckets[vaultID]) {
			ch <- prometheus.MustNewConstMetric(certsWithSansDesc, prometheus.GaugeValue, float64(counter2At(sanCounts, vaultID, pki)), vaultID, pki)
			for _, bucket := range sanBucketNames {
				ch <- prometheus.MustNewConstMetric(sanCountBucketDesc, prometheus.GaugeValue, float64(sanBuckets[vaultID][pki][bucket]), vaultID, pki, bucket)
			}
		}
	}
	ch <- prometheus.MustNewConstMetric(certsWithSansDesc, prometheus.GaugeValue, float64(allWithSans), allLabelValue, allLabelValue)
	for _, bucket := range sanBucketNames {
		ch <- prometheus.MustNewConstMetric(sanCountBucketDesc, prometheus.GaugeValue, float64(allSanBuckets[bucket]), allLabelValue, allLabelValue, bucket)
	}
}

// emitAgeMetrics emits metrics about certificate age (time since issuance).
func (collector *certificateCollector) emitAgeMetrics(ch chan<- prometheus.Metric, certificates []certs.Certificate, now time.Time) {
	ageBuckets := make(map[string]map[string]map[string]int)
	allAgeBuckets := make(map[string]int, len(ageBucketNames))
	for _, certificate := range certificates {
		vaultID, pki := extractVaultIDAndPKI(certificate.ID)
		if ageBuckets[vaultID] == nil {
			ageBuckets[vaultID] = make(map[string]map[string]int)
		}
		if ageBuckets[vaultID][pki] == nil {
			ageBuckets[vaultID][pki] = make(map[string]int)
		}
		if certificate.CreatedAt.IsZero() {
			continue
		}
		ageDuration := now.Sub(certificate.CreatedAt)
		if ageDuration < 0 {
			continue
		}
		ageDays := int(ageDuration.Hours() / 24)
		bucket := ageBucketLabel(ageDays)
		ageBuckets[vaultID][pki][bucket]++
		allAgeBuckets[bucket]++
	}
	for _, vaultID := range sortedStringKeys(ageBuckets) {
		for _, pki := range sortedStringKeys(ageBuckets[vaultID]) {
			for _, bucket := range ageBucketNames {
				ch <- prometheus.MustNewConstMetric(ageBucketDesc, prometheus.GaugeValue, float64(ageBuckets[vaultID][pki][bucket]), vaultID, pki, bucket)
			}
		}
	}
	for _, bucket := range ageBucketNames {
		ch <- prometheus.MustNewConstMetric(ageBucketDesc, prometheus.GaugeValue, float64(allAgeBuckets[bucket]), allLabelValue, allLabelValue, bucket)
	}
}

// ageBucketLabel classifies a certificate age in days into an age bucket name.
func ageBucketLabel(ageDays int) string {
	switch {
	case ageDays <= 30:
		return "0-30d"
	case ageDays <= 90:
		return "30-90d"
	case ageDays <= 180:
		return "90-180d"
	case ageDays <= 365:
		return "180-365d"
	default:
		return "1y+"
	}
}

// emitRenewalMetrics emits metrics about certificate renewal rates.
func (collector *certificateCollector) emitRenewalMetrics(ch chan<- prometheus.Metric, certificates []certs.Certificate, now time.Time) {
	seenMounts := make(map[string]map[string]struct{})
	issued24h := make(map[string]map[string]int)
	issued7d := make(map[string]map[string]int)
	issued30d := make(map[string]map[string]int)
	all24h, all7d, all30d := 0, 0, 0
	for _, certificate := range certificates {
		vaultID, pki := extractVaultIDAndPKI(certificate.ID)
		if seenMounts[vaultID] == nil {
			seenMounts[vaultID] = make(map[string]struct{})
		}
		seenMounts[vaultID][pki] = struct{}{}
		if certificate.CreatedAt.IsZero() {
			continue
		}
		ageDuration := now.Sub(certificate.CreatedAt)
		if ageDuration < 0 {
			continue
		}
		if ageDuration <= 24*time.Hour {
			incCounter2(issued24h, vaultID, pki)
			all24h++
		}
		if ageDuration <= 7*24*time.Hour {
			incCounter2(issued7d, vaultID, pki)
			all7d++
		}
		if ageDuration <= 30*24*time.Hour {
			incCounter2(issued30d, vaultID, pki)
			all30d++
		}
	}
	for _, vaultID := range sortedStringKeys(seenMounts) {
		for _, pki := range sortedStringKeys(seenMounts[vaultID]) {
			ch <- prometheus.MustNewConstMetric(issuedLast24hDesc, prometheus.GaugeValue, float64(counter2At(issued24h, vaultID, pki)), vaultID, pki)
			ch <- prometheus.MustNewConstMetric(issuedLast7dDesc, prometheus.GaugeValue, float64(counter2At(issued7d, vaultID, pki)), vaultID, pki)
			ch <- prometheus.MustNewConstMetric(issuedLast30dDesc, prometheus.GaugeValue, float64(counter2At(issued30d, vaultID, pki)), vaultID, pki)
		}
	}
	ch <- prometheus.MustNewConstMetric(issuedLast24hDesc, prometheus.GaugeValue, float64(all24h), allLabelValue, allLabelValue)
	ch <- prometheus.MustNewConstMetric(issuedLast7dDesc, prometheus.GaugeValue, float64(all7d), allLabelValue, allLabelValue)
	ch <- prometheus.MustNewConstMetric(issuedLast30dDesc, prometheus.GaugeValue, float64(all30d), allLabelValue, allLabelValue)
}

// isPinnedCertificate reports whether the certificate matches any pinned
// pattern by common name, ID, or SAN.
func isPinnedCertificate(pinnedPatterns map[string]bool, certificate certs.Certificate) bool {
	values := []string{
		strings.ToLower(strings.TrimSpace(certificate.CommonName)),
		strings.ToLower(strings.TrimSpace(certificate.ID)),
	}
	for _, san := range certificate.Sans {
		values = append(values, strings.ToLower(strings.TrimSpace(san)))
	}
	for pattern := range pinnedPatterns {
		for _, value := range values {
			if matchesPattern(pattern, value) {
				return true
			}
		}
	}
	return false
}

// emitPinnedCertificateMetrics emits per-certificate metrics only for pinned certificates.
func (collector *certificateCollector) emitPinnedCertificateMetrics(ch chan<- prometheus.Metric, certificates []certs.Certificate, now time.Time) {
	if len(collector.pinnedCertificates) == 0 {
		return
	}
	pinnedMap := make(map[string]bool)
	for _, pinned := range collector.pinnedCertificates {
		pinnedMap[strings.ToLower(strings.TrimSpace(pinned))] = true
	}
	for _, certificate := range certificates {
		if !isPinnedCertificate(pinnedMap, certificate) || certificate.ExpiresAt.IsZero() {
			continue
		}
		vaultID, pki := extractVaultIDAndPKI(certificate.ID)
		status := collector.statusLabel(certificate, now)
		expiryTimestamp := float64(certificate.ExpiresAt.Unix())
		daysRemaining := float64(daysUntil(certificate.ExpiresAt.UTC(), now.UTC()))
		ch <- prometheus.MustNewConstMetric(pinnedCertExpiryDesc, prometheus.GaugeValue, expiryTimestamp, certificate.ID, certificate.CommonName, status, vaultID, pki)
		ch <- prometheus.MustNewConstMetric(pinnedCertDaysDesc, prometheus.GaugeValue, daysRemaining, certificate.ID, certificate.CommonName, status, vaultID, pki)
	}
}

// extractIssuerCN returns the issuer Common Name from list-time certificate fields.
func extractIssuerCN(certificate certs.Certificate) string {
	issuerCN := strings.TrimSpace(certificate.IssuerCN)
	if issuerCN != "" {
		return issuerCN
	}
	return "unknown"
}

// extractKeyInfo returns key algorithm and size labels from list-time certificate fields.
func extractKeyInfo(certificate certs.Certificate) (string, string) {
	algorithm := strings.TrimSpace(certificate.KeyAlgorithm)
	if algorithm == "" {
		algorithm = "unknown"
	}
	return algorithm, certs.KeySizeLabel(certificate.KeySize)
}

// isWeakKey determines if a key is considered weak based on algorithm and size.
func isWeakKey(algorithm string, keySize string) bool {
	switch strings.ToUpper(algorithm) {
	case "RSA":
		bits, err := strconv.Atoi(keySize)
		return err == nil && bits > 0 && bits < 2048
	case "ECDSA":
		bits, err := strconv.Atoi(keySize)
		return err == nil && bits > 0 && bits < 256
	case "DSA":
		return true
	default:
		return false
	}
}
