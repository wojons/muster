package monitoring

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/common/expfmt"
)

const (
	mcpTextfilePathEnv = "MUSTER_MCP_METRICS_PATH"
	cliTextfilePathEnv = "MUSTER_CLI_METRICS_PATH"
	textfileDirEnv     = "MUSTER_TEXTFILE_DIR"
	textfileModeEnv    = "MUSTER_TEXTFILE_MODE"
	defaultTextfile    = "/var/lib/node_exporter/textfile/muster_mcp.prom"
)

// defaultTextfileMode makes published records readable by the textfile
// collector: node_exporter typically runs as a different uid than the muster
// binaries, so a 0600 record is silently invisible to it (DF-065).
const defaultTextfileMode os.FileMode = 0o644

// textfileMode returns the permission bits for published textfile records.
// MUSTER_TEXTFILE_MODE overrides the default 0644 with an octal mode string
// (e.g. "0640" to keep group-only readability). An unset or unparsable value
// falls back to 0644: the safe failure direction is readable, not invisible.
func textfileMode() os.FileMode {
	if raw := os.Getenv(textfileModeEnv); raw != "" {
		if parsed, err := strconv.ParseUint(raw, 8, 32); err == nil {
			return os.FileMode(parsed) & os.ModePerm
		}
	}
	return defaultTextfileMode
}

// MCPTextfilePath returns the configured node_exporter textfile path. An exact
// path override wins; otherwise the configured collector directory is used.
func MCPTextfilePath() string {
	if path := os.Getenv(mcpTextfilePathEnv); path != "" {
		return path
	}
	if dir := os.Getenv(textfileDirEnv); dir != "" {
		return filepath.Join(dir, "muster_mcp.prom")
	}
	return defaultTextfile
}

// CLITextfilePath returns the configured node_exporter textfile path for the
// openapi-cli completion record (OBS-MUSTER-5). An exact path override wins;
// otherwise the shared collector directory is used with the CLI's own file
// name.
//
// Unlike the MCP record, the CLI completion record is OPT-IN (DF-066): when
// neither MUSTER_CLI_METRICS_PATH nor MUSTER_TEXTFILE_DIR is set it returns
// "", meaning "no collector configured — publish nothing". The CLI is a
// short-lived process that runs on every host (CI, developer laptops,
// containers), so it must not default to /var/lib/node_exporter/textfile:
// a stock host would see root silently create that directory and non-root
// users see a stderr warning on EVERY invocation. Callers treat "" as a
// no-op and skip the publish entirely.
func CLITextfilePath() string {
	if path := os.Getenv(cliTextfilePathEnv); path != "" {
		return path
	}
	if dir := os.Getenv(textfileDirEnv); dir != "" {
		return filepath.Join(dir, "muster_cli.prom")
	}
	return ""
}

// MCPTextfileWriter atomically publishes one explicit Prometheus registry.
type MCPTextfileWriter struct {
	registry prometheus.Gatherer
	path     string
	mu       sync.Mutex
}

// NewMCPTextfileWriter creates a writer for the supplied registry and path.
func NewMCPTextfileWriter(registry prometheus.Gatherer, path string) *MCPTextfileWriter {
	return &MCPTextfileWriter{registry: registry, path: path}
}

// Path returns the destination path.
func (w *MCPTextfileWriter) Path() string {
	if w == nil {
		return ""
	}
	return w.path
}

// Write publishes a complete exposition by writing a same-directory temporary
// file and renaming it over the destination. Readers therefore see either the
// old complete scrape or the new complete scrape, never a torn file.
func (w *MCPTextfileWriter) Write() error {
	if w == nil || w.registry == nil {
		return fmt.Errorf("mcp textfile: nil writer or registry")
	}
	w.mu.Lock()
	defer w.mu.Unlock()

	dir := filepath.Dir(w.path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("mcp textfile: create directory: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".muster_mcp-*.prom.tmp")
	if err != nil {
		return fmt.Errorf("mcp textfile: create temporary file: %w", err)
	}
	tmpPath := tmp.Name()
	removeTemp := true
	defer func() {
		_ = tmp.Close()
		if removeTemp {
			_ = os.Remove(tmpPath)
		}
	}()

	// os.CreateTemp creates 0600. The record must be readable by the
	// node_exporter process, which typically runs as a different uid, so
	// widen the mode before the rename publishes it (DF-065). The rename
	// replaces the destination inode, which also upgrades any pre-existing
	// 0600 record left by older muster binaries on the next publish.
	mode := textfileMode()
	if err := tmp.Chmod(mode); err != nil {
		return fmt.Errorf("mcp textfile: set mode %o on temporary file: %w", mode, err)
	}

	encoder := expfmt.NewEncoder(tmp, expfmt.NewFormat(expfmt.TypeTextPlain))
	families, err := w.registry.Gather()
	if err == nil {
		for _, family := range families {
			if err = encoder.Encode(family); err != nil {
				break
			}
		}
	}
	if err != nil {
		return fmt.Errorf("mcp textfile: encode metrics: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		return fmt.Errorf("mcp textfile: sync temporary file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("mcp textfile: close temporary file: %w", err)
	}
	if err := os.Rename(tmpPath, w.path); err != nil {
		return fmt.Errorf("mcp textfile: publish: %w", err)
	}
	removeTemp = false
	return nil
}

// Run periodically republishes metrics until ctx is cancelled. A failed write
// is reported to onError, but does not stop the MCP protocol loop.
func (w *MCPTextfileWriter) Run(ctx context.Context, interval time.Duration, onError func(error)) {
	if interval <= 0 {
		interval = 15 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := w.Write(); err != nil && onError != nil {
				onError(err)
			}
		}
	}
}
