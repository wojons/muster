package builtin

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// REVIEW-MUSTER-19: a scheme-less target (a bare path such as "/health")
// must fail with an error that names the recovery — a full http(s) URL is
// required, or use a generated command (openapi-cli generate) — instead of
// the bare `unsupported scheme ""` diagnostic that offered no way out.
func TestHandleRequest_SchemelessTargetNamesRecovery(t *testing.T) {
	t.Run("bare path /health", func(t *testing.T) {
		err := handleRequest(nil, "GET", "/health", nil, nil, "", false, 5*time.Second, "", "", "")
		require.Error(t, err, "scheme-less target must fail")

		msg := err.Error()
		assert.Contains(t, msg, "full http(s) URL is required",
			"error must name the full-URL recovery: %v", err)
		assert.Contains(t, msg, "openapi-cli generate",
			"error must name the generated-command recovery: %v", err)
	})

	t.Run("relative target without leading slash", func(t *testing.T) {
		err := handleRequest(nil, "GET", "health", nil, nil, "", false, 5*time.Second, "", "", "")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "full http(s) URL is required")
		assert.Contains(t, err.Error(), "openapi-cli generate")
	})

	t.Run("empty target", func(t *testing.T) {
		err := handleRequest(nil, "GET", "", nil, nil, "", false, 5*time.Second, "", "", "")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "full http(s) URL is required")
		assert.Contains(t, err.Error(), "openapi-cli generate")
	})

	t.Run("unsupported scheme keeps its own diagnostic", func(t *testing.T) {
		// A present-but-unsupported scheme is a different failure class and
		// still reports through validateURLScheme.
		err := handleRequest(nil, "GET", "ftp://example.com/path", nil, nil, "", false, 5*time.Second, "", "", "")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid URL scheme")
		assert.Contains(t, err.Error(), `"ftp"`)
	})
}
