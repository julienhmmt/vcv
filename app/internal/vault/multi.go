package vault

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"vcv/internal/certs"
	"vcv/internal/config"
	"vcv/internal/logger"
)

const (
	// errMissingVaultClient is the format used when an operation targets a
	// vault ID that has no registered client.
	errMissingVaultClient = "missing vault client for %s"
	// errInvalidCertID is returned when a certificate ID cannot be parsed.
	errInvalidCertID = "invalid certificate id"
)

type multiClient struct {
	orderedVaultIDs []string
	clientsByVault  map[string]Client
	registry        *Registry
}

// NewMultiClient creates a Client that fans out to multiple vault instances.
// If a non-nil Registry is provided, only vaults currently enabled in the
// registry will be queried; otherwise all vaults are used.
func NewMultiClient(vaultInstances []config.VaultInstance, clientsByVault map[string]Client, registry *Registry) Client {
	ordered := make([]string, 0, len(vaultInstances))
	seen := make(map[string]struct{}, len(vaultInstances))
	for _, instance := range vaultInstances {
		vaultID := strings.TrimSpace(instance.ID)
		if vaultID == "" {
			continue
		}
		if _, ok := clientsByVault[vaultID]; !ok {
			continue
		}
		if _, ok := seen[vaultID]; ok {
			continue
		}
		seen[vaultID] = struct{}{}
		ordered = append(ordered, vaultID)
	}
	if len(ordered) == 0 {
		for vaultID := range clientsByVault {
			if strings.TrimSpace(vaultID) == "" {
				continue
			}
			ordered = append(ordered, vaultID)
		}
		sort.Strings(ordered)
	}
	return &multiClient{orderedVaultIDs: ordered, clientsByVault: clientsByVault, registry: registry}
}

// activeVaultIDs returns the subset of orderedVaultIDs that are currently
// enabled according to the registry. If no registry is set, all IDs are returned.
func (c *multiClient) activeVaultIDs() []string {
	if c.registry == nil {
		return c.orderedVaultIDs
	}
	active := make([]string, 0, len(c.orderedVaultIDs))
	for _, id := range c.orderedVaultIDs {
		if c.registry.IsEnabled(id) {
			active = append(active, id)
		}
	}
	return active
}

func (c *multiClient) CheckConnection(ctx context.Context) error {
	active := c.activeVaultIDs()
	if len(active) == 0 {
		logger.Get().Debug().Msg("no vault instances configured for connection check")
		return ErrVaultNotConfigured
	}

	logger.Get().Debug().
		Strs("vault_ids", active).
		Int("vault_count", len(active)).
		Msg("checking connection to vault instances")

	for _, vaultID := range active {
		client := c.clientsByVault[vaultID]
		if client == nil {
			logger.Get().Error().
				Str("vault_id", vaultID).
				Msg("missing vault client for connection check")
			return fmt.Errorf(errMissingVaultClient, vaultID)
		}

		logger.Get().Debug().
			Str("vault_id", vaultID).
			Msg("checking connection to vault instance")

		if err := client.CheckConnection(ctx); err != nil {
			logger.Get().Error().
				Str("vault_id", vaultID).
				Err(err).
				Msg("failed to connect to vault instance")
			return err
		}

		logger.Get().Debug().
			Str("vault_id", vaultID).
			Msg("successfully connected to vault instance")
	}

	logger.Get().Debug().Msg("all vault instances connected successfully")
	return nil
}

// enabledClient returns the client for vaultID, refusing vaults the registry has disabled.
func (c *multiClient) enabledClient(vaultID string) (Client, error) {
	client := c.clientsByVault[vaultID]
	if client == nil || (c.registry != nil && !c.registry.IsEnabled(vaultID)) {
		return nil, fmt.Errorf(errMissingVaultClient, vaultID)
	}
	return client, nil
}

func (c *multiClient) GetCertificateDetails(ctx context.Context, serialNumber string) (certs.DetailedCertificate, error) {
	vaultID, mountSerial, err := parseCompositeCertificateID(c.orderedVaultIDs, serialNumber)
	if err != nil {
		return certs.DetailedCertificate{}, err
	}
	client, err := c.enabledClient(vaultID)
	if err != nil {
		return certs.DetailedCertificate{}, err
	}
	details, err := client.GetCertificateDetails(ctx, mountSerial)
	if err != nil {
		return certs.DetailedCertificate{}, err
	}
	details.ID = fmt.Sprintf("%s|%s", vaultID, mountSerial)
	return details, nil
}

func (c *multiClient) GetCertificatePEM(ctx context.Context, serialNumber string) (certs.PEMResponse, error) {
	vaultID, mountSerial, err := parseCompositeCertificateID(c.orderedVaultIDs, serialNumber)
	if err != nil {
		return certs.PEMResponse{}, err
	}
	client, err := c.enabledClient(vaultID)
	if err != nil {
		return certs.PEMResponse{}, err
	}
	return client.GetCertificatePEM(ctx, mountSerial)
}

func (c *multiClient) GetIntermediateCA(ctx context.Context, certificateID string) (certs.DetailedCertificate, error) {
	vaultID, mountSerial, err := parseCompositeCertificateID(c.orderedVaultIDs, certificateID)
	if err != nil {
		return certs.DetailedCertificate{}, err
	}
	client, err := c.enabledClient(vaultID)
	if err != nil {
		return certs.DetailedCertificate{}, err
	}
	details, err := client.GetIntermediateCA(ctx, mountSerial)
	if err != nil {
		return certs.DetailedCertificate{}, err
	}
	details.ID = fmt.Sprintf("%s|%s", vaultID, details.ID)
	return details, nil
}

// uniqueClients returns each client once, even when several vault IDs share it.
func (c *multiClient) uniqueClients() map[Client]struct{} {
	unique := make(map[Client]struct{})
	for _, client := range c.clientsByVault {
		if client == nil {
			continue
		}
		unique[client] = struct{}{}
	}
	return unique
}

func (c *multiClient) InvalidateCache() {
	for client := range c.uniqueClients() {
		client.InvalidateCache()
	}
}

// mergeByVault flattens per-vault listings into one sorted inventory and
// returns the failed vaults apart, logging each failure.
func mergeByVault(results []ListCertificatesByVaultResult) ([]certs.Certificate, []ListCertificatesByVaultResult) {
	all := make([]certs.Certificate, 0)
	failed := make([]ListCertificatesByVaultResult, 0)
	for _, result := range results {
		if result.ListError != nil {
			logger.Get().Error().
				Str("vault_id", result.VaultID).
				Err(result.ListError).
				Msg("failed to fetch certificates from vault instance")
			failed = append(failed, result)
			continue
		}
		all = append(all, result.Certificates...)
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].CommonName != all[j].CommonName {
			return all[i].CommonName < all[j].CommonName
		}
		return all[i].ID < all[j].ID
	})
	return all, failed
}

// ListCertificates merges the certificates of every active vault. It fails
// only when no vault could be listed.
func (c *multiClient) ListCertificates(ctx context.Context) ([]certs.Certificate, error) {
	results := c.ListCertificatesByVault(ctx)
	if len(results) == 0 {
		return []certs.Certificate{}, ErrVaultNotConfigured
	}
	all, failed := mergeByVault(results)
	if len(failed) == len(results) {
		return []certs.Certificate{}, failed[len(failed)-1].ListError
	}
	return all, nil
}

// ListCertificatesEnvelope mirrors ListCertificates but returns the full set
// of per-vault errors alongside successful certificates. Used by the HTTP
// handler to expose partial-success state to the frontend.
func (c *multiClient) ListCertificatesEnvelope(ctx context.Context) ([]certs.Certificate, []VaultError) {
	all, failed := mergeByVault(c.ListCertificatesByVault(ctx))
	errs := make([]VaultError, 0, len(failed))
	for _, result := range failed {
		errs = append(errs, VaultError{VaultID: result.VaultID, Message: PublicErrorMessage(result.ListError)})
	}
	sort.Slice(errs, func(i, j int) bool { return errs[i].VaultID < errs[j].VaultID })
	return all, errs
}

// ListCertificatesByVault lists every active vault in parallel (one slow
// vault must not serialize a metrics scrape) and returns results in vault order.
func (c *multiClient) ListCertificatesByVault(ctx context.Context) []ListCertificatesByVaultResult {
	active := c.activeVaultIDs()
	if len(active) == 0 {
		logger.Get().Debug().Msg("no vault instances configured for certificate listing")
		return []ListCertificatesByVaultResult{}
	}
	logger.Get().Debug().
		Strs("vault_ids", active).
		Int("vault_count", len(active)).
		Msg("listing certificates from all vault instances")
	results := make([]ListCertificatesByVaultResult, len(active))
	var wg sync.WaitGroup
	for i, vaultID := range active {
		client := c.clientsByVault[vaultID]
		if client == nil {
			results[i] = ListCertificatesByVaultResult{VaultID: vaultID, Certificates: []certs.Certificate{}, Duration: 0, ListError: fmt.Errorf(errMissingVaultClient, vaultID)}
			continue
		}
		wg.Add(1)
		go func(idx int, id string, cl Client) {
			defer wg.Done()
			results[idx] = listVaultWithDuration(ctx, id, cl)
		}(i, vaultID, client)
	}
	wg.Wait()
	logger.Get().Debug().
		Int("total_vaults", len(active)).
		Msg("completed certificate listing from all vault instances")
	return results
}

// listVaultWithDuration lists one vault, timing the call and prefixing IDs
// with the vault ID.
func listVaultWithDuration(ctx context.Context, vaultID string, client Client) ListCertificatesByVaultResult {
	logger.Get().Debug().
		Str("vault_id", vaultID).
		Msg("fetching certificates from vault instance")
	start := time.Now()
	certificates, err := client.ListCertificates(ctx)
	duration := time.Since(start)
	if err != nil {
		return ListCertificatesByVaultResult{VaultID: vaultID, Certificates: []certs.Certificate{}, Duration: duration, ListError: err}
	}
	logger.Get().Debug().
		Str("vault_id", vaultID).
		Int("certificate_count", len(certificates)).
		Msg("successfully fetched certificates from vault instance")
	prefixed := make([]certs.Certificate, 0, len(certificates))
	for _, certificate := range certificates {
		value := certificate
		value.ID = fmt.Sprintf("%s|%s", vaultID, certificate.ID)
		prefixed = append(prefixed, value)
	}
	return ListCertificatesByVaultResult{VaultID: vaultID, Certificates: prefixed, Duration: duration, ListError: nil}
}

func (c *multiClient) CacheSize() int {
	total := 0
	for client := range c.uniqueClients() {
		if sizer, ok := client.(CacheSizer); ok {
			total += sizer.CacheSize()
		}
	}
	return total
}

func (c *multiClient) Shutdown() {
	for client := range c.uniqueClients() {
		client.Shutdown()
	}
}

func parseCompositeCertificateID(orderedVaultIDs []string, value string) (string, string, error) {
	parts := strings.SplitN(value, "|", 2)
	if len(parts) == 2 {
		vaultID := strings.TrimSpace(parts[0])
		mountSerial := strings.TrimSpace(parts[1])
		if vaultID == "" || mountSerial == "" {
			return "", "", errors.New(errInvalidCertID)
		}
		return vaultID, mountSerial, nil
	}
	if len(orderedVaultIDs) == 0 {
		return "", "", errors.New(errInvalidCertID)
	}
	mountSerial := strings.TrimSpace(value)
	if mountSerial == "" {
		return "", "", errors.New(errInvalidCertID)
	}
	return orderedVaultIDs[0], mountSerial, nil
}
