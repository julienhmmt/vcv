// Package notify delivers outbound webhook alerts when certificate expiry
// crosses into the warning or critical threshold, independent of anyone
// having the dashboard open. See internal/certs.CountExpiring for the
// threshold math (shared with the Prometheus collector).
package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"vcv/internal/certs"
	"vcv/internal/config"
	"vcv/internal/logger"
	"vcv/internal/vault"
)

// CertLister lists all certificates the notifier should evaluate. Satisfied
// by vault.Client.
type CertLister interface {
	ListCertificates(ctx context.Context) ([]certs.Certificate, error)
}

// SettingsLoader returns the current app configuration, read fresh from
// disk. Satisfied by config.Load - passing it directly means a webhook URL
// or threshold edit via the admin panel takes effect on the next Check
// without a restart.
type SettingsLoader func() (config.Config, error)

type tier int

const (
	tierNone tier = iota
	tierWarning
	tierCritical
)

func (t tier) String() string {
	switch t {
	case tierCritical:
		return "critical"
	case tierWarning:
		return "warning"
	default:
		return "none"
	}
}

func currentTier(warning, critical int) tier {
	if critical > 0 {
		return tierCritical
	}
	if warning > 0 {
		return tierWarning
	}
	return tierNone
}

const httpTimeout = 10 * time.Second

// errWebhookDeliveryFailed is logged verbatim - it must never wrap the raw
// transport error, since Go's http.Client embeds the full request URL
// (which may carry a secret, e.g. a Slack webhook path) in that error text.
var errWebhookDeliveryFailed = errors.New("webhook request failed")

// Notifier polls certificate expiry state and POSTs a webhook when the
// overall tier increases, and whenever a certificate not alerted yet becomes
// critical. The tier semantics mirror the frontend's
// expiry-notify.ts: escalate-only, no repeat alerts at the same tier, and a
// drop re-arms the tiers above it. An empty state (tierNone)
// means the first Check after startup always notifies if a tier is active,
// matching the frontend's "always notify on initial load" behavior.
type Notifier struct {
	certs    CertLister
	settings SettingsLoader
	client   *http.Client
	now      func() time.Time
	sleep    func(time.Duration)

	mu     sync.Mutex
	states map[string]*targetState
}

// targetState is what a target has already been told.
type targetState struct {
	tier tier
	// critical holds the expiry of each critical certificate already alerted,
	// by ID. Entries leave when the certificate expires, not when it is missing
	// from a listing, since it may only be unreadable this round.
	critical map[string]time.Time
}

// needsAlert reports whether the tier rose or a new certificate is critical.
func (s *targetState) needsAlert(current tier, critical []certs.Certificate) bool {
	return current > s.tier || slices.ContainsFunc(critical, func(certificate certs.Certificate) bool {
		_, alerted := s.critical[certificate.ID]
		return !alerted
	})
}

// record remembers a delivered alert.
func (s *targetState) record(current tier, critical []certs.Certificate) {
	s.tier = current
	for _, certificate := range critical {
		s.critical[certificate.ID] = certificate.ExpiresAt
	}
}

// deliveryAttempts bounds immediate retries per target per check; a target
// still failing afterwards is retried on the next check via per-target
// tier state.
const deliveryAttempts = 3

// deliveryBackoff waits between immediate retries (indexed by attempt-1).
var deliveryBackoff = []time.Duration{time.Second, 2 * time.Second}

// New builds a Notifier. certLister and settingsLoader are read on every
// Check call so admin edits (webhook URL, thresholds) apply live.
func New(certLister CertLister, settingsLoader SettingsLoader) *Notifier {
	return &Notifier{
		certs:    certLister,
		settings: settingsLoader,
		client:   &http.Client{Timeout: httpTimeout},
		now:      time.Now,
		sleep:    time.Sleep,
		states:   make(map[string]*targetState),
	}
}

// resolveTargets merges the legacy webhook URL (all tiers) with routed
// targets; the first occurrence of a URL wins so legacy configuration
// cannot double-deliver.
func resolveTargets(settings config.Config) []config.WebhookTarget {
	seen := make(map[string]struct{})
	var targets []config.WebhookTarget
	if legacy := strings.TrimSpace(settings.Notifications.WebhookURL); legacy != "" {
		seen[legacy] = struct{}{}
		targets = append(targets, config.WebhookTarget{URL: legacy})
	}
	for _, target := range settings.Notifications.Webhooks {
		if target.URL == "" {
			continue
		}
		if _, ok := seen[target.URL]; ok {
			continue
		}
		seen[target.URL] = struct{}{}
		targets = append(targets, target)
	}
	return targets
}

// wantsTier reports whether the target subscribes to the current tier.
// Empty levels mean all tiers; unknown level names never match.
func wantsTier(target config.WebhookTarget, current tier) bool {
	if len(target.Levels) == 0 {
		return true
	}
	for _, level := range target.Levels {
		if level == current.String() {
			return true
		}
	}
	return false
}

// Check lists certificates, computes the expiry tier, and delivers a
// webhook to every subscribed target that needs an alert. One check sends at
// most one alert per target, however many certificates it covers. All failures
// (settings load, cert list, delivery) are logged and swallowed - a broken
// webhook must never affect the rest of the app.
func (n *Notifier) Check(ctx context.Context) {
	settings, err := n.settings()
	if err != nil {
		logger.Get().Warn().Err(err).Msg("notify: failed to load settings")
		return
	}
	targets := resolveTargets(settings)
	if len(targets) == 0 {
		return
	}

	certificates, failedVaults, err := n.listCertificates(ctx)
	if err != nil {
		logger.Get().Warn().Err(err).Msg("notify: failed to list certificates")
		return
	}
	if failedVaults > 0 {
		logger.Get().Warn().Int("failed_vaults", failedVaults).Msg("notify: partial certificate listing")
	}

	thresholds := settings.ExpirationThresholds
	now := n.now()
	warning, critical := certs.CountExpiring(certificates, thresholds.Warning, thresholds.Critical, now)
	current := currentTier(warning, critical)

	n.mu.Lock()
	defer n.mu.Unlock()

	// On a partial listing a missing certificate may just be unreadable this
	// round, so keep the dedup state instead of lowering it.
	for _, state := range n.states {
		if failedVaults == 0 {
			state.tier = min(state.tier, current)
		}
		maps.DeleteFunc(state.critical, func(_ string, expiresAt time.Time) bool { return expiresAt.Before(now) })
	}
	if current == tierNone {
		return
	}
	var criticalCertificates []certs.Certificate
	for _, certificate := range certificates {
		if certs.StatusAt(certificate, thresholds.Critical, thresholds.Warning, now) == certs.StatusCritical {
			criticalCertificates = append(criticalCertificates, certificate)
		}
	}
	for _, target := range targets {
		if !wantsTier(target, current) {
			continue
		}
		state, ok := n.states[target.URL]
		if !ok {
			state = &targetState{critical: make(map[string]time.Time)}
			n.states[target.URL] = state
		}
		if !state.needsAlert(current, criticalCertificates) {
			continue
		}
		if deliverErr := n.deliverWithRetry(ctx, target.URL, current, warning, critical, thresholds); deliverErr != nil {
			logger.Get().Warn().Err(deliverErr).Str("tier", current.String()).Msg("notify: webhook delivery failed, will retry next check")
			continue
		}
		state.record(current, criticalCertificates)
	}
}

// listCertificates returns the certificates to evaluate and how many vaults
// failed to answer. Listers without per-vault errors report zero failures.
func (n *Notifier) listCertificates(ctx context.Context) ([]certs.Certificate, int, error) {
	if lister, ok := n.certs.(vault.CertificatesEnvelopeLister); ok {
		certificates, vaultErrs := lister.ListCertificatesEnvelope(ctx)
		return certificates, len(vaultErrs), nil
	}
	certificates, err := n.certs.ListCertificates(ctx)
	return certificates, 0, err
}

// deliverWithRetry attempts delivery up to deliveryAttempts times with
// backoff. The returned error never contains the webhook URL (see
// errWebhookDeliveryFailed).
func (n *Notifier) deliverWithRetry(ctx context.Context, webhookURL string, current tier, warning, critical int, thresholds config.ExpirationThresholds) error {
	var err error
	for attempt := 0; attempt < deliveryAttempts; attempt++ {
		if attempt > 0 {
			n.sleep(deliveryBackoff[attempt-1])
		}
		if err = n.deliver(ctx, webhookURL, current, warning, critical, thresholds); err == nil {
			return nil
		}
	}
	return err
}

type webhookPayload struct {
	// Text is a plain-language summary; Slack, Discord, and Mattermost all
	// render a top-level "text" field out of the box with no extra config.
	Text          string            `json:"text"`
	Tier          string            `json:"tier"`
	WarningCount  int               `json:"warning_count"`
	CriticalCount int               `json:"critical_count"`
	Thresholds    webhookThresholds `json:"thresholds"`
}

type webhookThresholds struct {
	WarningDays  int `json:"warning_days"`
	CriticalDays int `json:"critical_days"`
}

func (n *Notifier) deliver(ctx context.Context, webhookURL string, current tier, warning, critical int, thresholds config.ExpirationThresholds) error {
	count, days := warning, thresholds.Warning
	if current == tierCritical {
		count, days = critical, thresholds.Critical
	}
	payload := webhookPayload{
		Text:          fmt.Sprintf("%d certificate(s) expiring within %d days or fewer (%s)", count, days, current),
		Tier:          current.String(),
		WarningCount:  warning,
		CriticalCount: critical,
		Thresholds:    webhookThresholds{WarningDays: thresholds.Warning, CriticalDays: thresholds.Critical},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal webhook payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhookURL, bytes.NewReader(body))
	if err != nil {
		return errWebhookDeliveryFailed
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := n.client.Do(req)
	if err != nil {
		return errWebhookDeliveryFailed
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("webhook returned status %d", resp.StatusCode)
	}
	return nil
}
