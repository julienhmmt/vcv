package vault

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"vcv/internal/logger"
)

const (
	// renewMaxWait bounds the time between two token checks, so a token
	// replaced or shortened on the Vault side is noticed within the hour.
	renewMaxWait = time.Hour
	// renewMinWait avoids hammering Vault for very short-lived tokens.
	renewMinWait = 10 * time.Second
	// renewRetryWait is used after a failure and while a vault is disabled.
	renewRetryWait = time.Minute
	// renewTimeout bounds one lookup + renew round trip.
	renewTimeout = 30 * time.Second
)

// tokenRenewer is implemented by clients that hold a renewable token.
type tokenRenewer interface {
	// renewToken renews the token once less than half of its lifetime is left.
	// It returns how long to wait before the next check.
	renewToken(ctx context.Context) (time.Duration, error)
}

// StartTokenRenewal keeps the token of every enabled vault alive until ctx
// ends. The README recommends periodic tokens (period=24h), which Vault and
// OpenBao revoke at the end of the period unless something renews them.
func StartTokenRenewal(ctx context.Context, clients map[string]Client, registry *Registry) {
	for vaultID, client := range clients {
		renewer, ok := client.(tokenRenewer)
		if !ok {
			continue
		}
		go renewLoop(ctx, vaultID, renewer, registry)
	}
}

func renewLoop(ctx context.Context, vaultID string, renewer tokenRenewer, registry *Registry) {
	for {
		wait := renewRetryWait
		if registry == nil || registry.IsEnabled(vaultID) {
			next, err := renewToken(ctx, renewer)
			switch {
			case ctx.Err() != nil:
				return
			case err != nil:
				logger.Get().Warn().Str("vault_id", vaultID).Err(err).Msg("vault token renewal failed, will retry")
			default:
				wait = next
			}
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func renewToken(ctx context.Context, renewer tokenRenewer) (time.Duration, error) {
	ctx, cancel := context.WithTimeout(ctx, renewTimeout)
	defer cancel()
	return renewer.renewToken(ctx)
}

func (c *realClient) renewToken(ctx context.Context) (time.Duration, error) {
	self, err := c.client.Auth().Token().LookupSelfWithContext(ctx)
	if err != nil {
		return 0, fmt.Errorf("token lookup failed: %w", err)
	}
	ttl, err := self.TokenTTL()
	if err != nil {
		return 0, fmt.Errorf("token lookup returned an invalid ttl: %w", err)
	}
	renewable, err := self.TokenIsRenewable()
	if err != nil {
		return 0, fmt.Errorf("token lookup returned an invalid renewable flag: %w", err)
	}
	// A zero TTL means the token never expires (root tokens).
	if !renewable || ttl <= 0 {
		return renewMaxWait, nil
	}
	if ttl > tokenLifetime(self.Data)/2 {
		return nextRenewCheck(ttl), nil
	}
	renewed, err := c.client.Auth().Token().RenewSelfWithContext(ctx, 0)
	if err != nil {
		return 0, fmt.Errorf("token renewal failed: %w", err)
	}
	if renewedTTL, ttlErr := renewed.TokenTTL(); ttlErr == nil && renewedTTL > 0 {
		ttl = renewedTTL
	}
	logger.Get().Info().Str("vault_addr", c.addr).Dur("ttl", ttl).Msg("vault token renewed")
	return nextRenewCheck(ttl), nil
}

// tokenLifetime is the full lifetime a renewal restores: the period of a
// periodic token, otherwise the TTL it was created with.
func tokenLifetime(data map[string]any) time.Duration {
	for _, key := range []string{"period", "creation_ttl"} {
		number, ok := data[key].(json.Number)
		if !ok {
			continue
		}
		if seconds, err := number.Int64(); err == nil && seconds > 0 {
			return time.Duration(seconds) * time.Second
		}
	}
	return 0
}

// nextRenewCheck schedules the next check well before ttl runs out.
func nextRenewCheck(ttl time.Duration) time.Duration {
	return min(max(ttl/4, renewMinWait), renewMaxWait)
}
