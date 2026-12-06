package metrics

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"vcv/internal/certs"
)

// A certificate with 7.5 days left must be treated the same way by the UI
// status, the webhook counter and the metrics helper (floor semantics).
func TestExpiryDayRounding_ConsistentAcrossHelpers(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cert := certs.Certificate{ID: "half-day", ExpiresAt: now.Add(7*24*time.Hour + 12*time.Hour)}

	assert.Equal(t, certs.StatusCritical, certs.StatusAt(cert, 7, 30, now))

	warning, critical := certs.CountExpiring([]certs.Certificate{cert}, 30, 7, now)
	assert.Equal(t, 1, warning)
	assert.Equal(t, 1, critical)

	assert.Equal(t, 7, daysUntil(cert.ExpiresAt, now))
}
