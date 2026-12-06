package vault

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"vcv/internal/config"
)

func TestRegistry_Update(t *testing.T) {
	r := NewRegistry([]config.VaultInstance{
		{ID: "v1", Enabled: boolPtr(true)},
		{ID: "v2", Enabled: boolPtr(true)},
	})

	assert.True(t, r.IsEnabled("v1"))
	assert.True(t, r.IsEnabled("v2"))
	assert.False(t, r.IsEnabled("v3"))

	// Update to disable v2 and add v3
	r.Update([]config.VaultInstance{
		{ID: "v1", Enabled: boolPtr(true)},
		{ID: "v2", Enabled: boolPtr(false)},
		{ID: "v3", Enabled: boolPtr(true)},
	})

	assert.True(t, r.IsEnabled("v1"))
	assert.False(t, r.IsEnabled("v2"))
	assert.True(t, r.IsEnabled("v3"))

	// Update to empty
	r.Update([]config.VaultInstance{})
	assert.False(t, r.IsEnabled("v1"))
}

func TestRegistry_IsEnabled(t *testing.T) {
	r := NewRegistry([]config.VaultInstance{
		{ID: "v1", Enabled: boolPtr(true)},
		{ID: "v2", Enabled: boolPtr(false)},
	})

	assert.True(t, r.IsEnabled("v1"))
	assert.False(t, r.IsEnabled("v2"))
	assert.False(t, r.IsEnabled("nonexistent"))
	assert.False(t, r.IsEnabled(""))
}

func TestRegistry_ConcurrentAccess(t *testing.T) {
	r := NewRegistry([]config.VaultInstance{
		{ID: "v1", Enabled: boolPtr(true)},
	})

	// This should not panic due to race conditions
	for range 100 {
		go r.IsEnabled("v1")
		go r.Update([]config.VaultInstance{{ID: "v1", Enabled: boolPtr(true)}})
	}
}

func boolPtr(b bool) *bool {
	return &b
}
