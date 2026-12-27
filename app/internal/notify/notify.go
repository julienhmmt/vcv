// Package notify delivers outbound webhook alerts when certificate expiry
// crosses into the warning or critical threshold, independent of anyone
// having the dashboard open. See internal/certs.CountExpiring for the
// threshold math (shared with the Prometheus collector).
package notify

import (
	"context"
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

// certificatesByTier groups the expiring certificates by their own tier.
func certificatesByTier(certificates []certs.Certificate, thresholds config.ExpirationThresholds, now time.Time) map[tier][]certs.Certificate {
	byTier := make(map[tier][]certs.Certificate)
	for _, certificate := range certificates {
		switch certs.StatusAt(certificate, thresholds.Critical, thresholds.Warning, now) {
		case certs.StatusCritical:
			byTier[tierCritical] = append(byTier[tierCritical], certificate)
		case certs.StatusWarning:
			byTier[tierWarning] = append(byTier[tierWarning], certificate)
		}
	}
	return byTier
}

// targetTier returns the highest tier with certificates that the target
// subscribes to, so a warning-only target still hears about warnings while
// another certificate is critical.
func targetTier(target config.WebhookTarget, byTier map[tier][]certs.Certificate) tier {
	for _, candidate := range []tier{tierCritical, tierWarning} {
		if len(byTier[candidate]) > 0 && wantsTier(target, candidate) {
			return candidate
		}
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

// newFirst orders certificates for a message, which may not list them all:
// those not alerted yet, then the soonest to expire.
func (s *targetState) newFirst(certificates []certs.Certificate) []certs.Certificate {
	return slices.SortedStableFunc(slices.Values(certificates), func(a, b certs.Certificate) int {
		_, alertedA := s.critical[a.ID]
		_, alertedB := s.critical[b.ID]
		if alertedA != alertedB {
			if alertedA {
				return 1
			}
			return -1
		}
		return a.ExpiresAt.Compare(b.ExpiresAt)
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
		targets = append(targets, config.WebhookTarget{URL: legacy, Format: settings.Notifications.WebhookFormat})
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

// wantsTier reports whether the target subscribes to a tier.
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

// Check lists certificates, computes the expiry tier of each target, and delivers a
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
	byTier := certificatesByTier(certificates, thresholds, now)

	n.mu.Lock()
	defer n.mu.Unlock()

	for _, state := range n.states {
		maps.DeleteFunc(state.critical, func(_ string, expiresAt time.Time) bool { return expiresAt.Before(now) })
	}
	for _, target := range targets {
		current := targetTier(target, byTier)
		state, ok := n.states[target.URL]
		if !ok {
			state = &targetState{critical: make(map[string]time.Time)}
			n.states[target.URL] = state
		}
		// On a partial listing a missing certificate may just be unreadable this
		// round, so keep the dedup state instead of lowering it.
		if failedVaults == 0 {
			state.tier = min(state.tier, current)
		}
		if current == tierNone {
			continue
		}
		var criticalCertificates []certs.Certificate
		if current == tierCritical {
			criticalCertificates = byTier[tierCritical]
		}
		if !state.needsAlert(current, criticalCertificates) {
			continue
		}
		if deliverErr := n.deliverWithRetry(ctx, target, newMessage(current, warning, critical, thresholds, state.newFirst(byTier[current]))); deliverErr != nil {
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
func (n *Notifier) deliverWithRetry(ctx context.Context, target config.WebhookTarget, msg message) error {
	var err error
	for attempt := 0; attempt < deliveryAttempts; attempt++ {
		if attempt > 0 {
			n.sleep(deliveryBackoff[attempt-1])
		}
		if err = deliver(ctx, n.client, target.URL, target.Format, msg); err == nil {
			return nil
		}
	}
	return err
}

func newMessage(current tier, warning, critical int, thresholds config.ExpirationThresholds, certificates []certs.Certificate) message {
	days := thresholds.Warning
	if current == tierCritical {
		days = thresholds.Critical
	}
	return message{
		tier:         current.String(),
		summary:      fmt.Sprintf("%d certificate(s) expiring within %d days or fewer (%s)", len(certificates), days, current),
		warning:      warning,
		critical:     critical,
		thresholds:   thresholds,
		certificates: certificates,
	}
}

// deliver sends the message once. The returned error never contains the
// webhook URL.
func deliver(ctx context.Context, client *http.Client, webhookURL, format string, msg message) error {
	req, err := newWebhookRequest(ctx, webhookURL, format, msg)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return errWebhookDeliveryFailed
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= 300 {
		return &StatusError{Status: resp.StatusCode}
	}
	return nil
}

// StatusError reports a webhook that answered with a non-2xx status.
type StatusError struct {
	Status int
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("webhook returned status %d", e.Status)
}

// SendTest sends one test message, without retry or effect on the alerts
// already sent.
func SendTest(ctx context.Context, webhookURL, format string) error {
	return deliver(ctx, &http.Client{Timeout: httpTimeout}, webhookURL, format, message{
		tier:    "test",
		summary: "Test message from VaultCertsViewer: this webhook works.",
	})
}
