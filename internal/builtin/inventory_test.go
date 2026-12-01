package builtin

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojons/muster/pkg/config"
)

// TestInventoryCommand_FutureUseMappingContract keeps the shipped help and
// docs honest: `inventory` only records a host-to-file mapping for future
// use, and no current Muster command resolves a host through the inventory
// store (REVIEW-MUSTER-24; same honesty pattern as
// TestWebhookCommand_InventoryOnlyContract).
func TestInventoryCommand_FutureUseMappingContract(t *testing.T) {
	cmd := newInventoryCommand(&config.Config{ConfigDir: t.TempDir()})
	assert.Contains(t, cmd.Long, "for future use")
	assert.Contains(t, cmd.Long, "no current Muster command resolves a host through the inventory")
	assert.NotContains(t, cmd.Long, "used by discover and generate")

	readText := func(t *testing.T, path string) string {
		t.Helper()
		data, err := os.ReadFile(path)
		require.NoError(t, err)
		return string(data)
	}

	readme := readText(t, filepath.Join("..", "..", "README.md"))
	assert.Contains(t, readme, "only record a host-to-file mapping")
	assert.Contains(t, readme, "for future use")
	assert.NotContains(t, readme, "resolved through the inventory by discover and generate")
}
