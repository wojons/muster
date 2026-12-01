package monitoring

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// skipOnWindowsForPosixModes records the platform fact once: Go's Windows
// filesystem reports 0666 for any writable file regardless of the Chmod call,
// so exact POSIX-mode assertions cannot hold there. The 0644 record is a POSIX
// textfile-collector property (node_exporter reads the file by mode); on
// Windows the collector's ACL decides, and the mode repair itself is a no-op.
func skipOnWindowsForPosixModes(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("POSIX file modes are not reported on Windows (Stat reports 0666); mode assertions are a POSIX-only property")
	}
}

func TestMCPTextfileWriter_AtomicPublish(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "muster_mcp.prom")
	metrics := NewMusterMetrics("test", "v", "commit")
	metrics.RecordMCPTool("listPets", "success", "none", 0)
	writer := NewMCPTextfileWriter(metrics.MCPRegistry(), path)

	if err := writer.Write(); err != nil {
		t.Fatalf("first write: %v", err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read first output: %v", err)
	}
	text := string(before)
	for _, want := range []string{
		"# HELP muster_mcp_tool_executions_total",
		"# TYPE muster_mcp_tool_executions_total counter",
		"# TYPE muster_mcp_tool_duration_seconds histogram",
		"# TYPE muster_mcp_active_sessions gauge",
		`muster_mcp_tool_executions_total{error_class="none",product="muster",status="success",tool="listPets"} 1`,
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("first output lacks %q:\n%s", want, text)
		}
	}
	// The textfile carries ONLY the MCP families: a daemon_up=0 line here would
	// read as "the daemon is down" on a dashboard that never asked this binary.
	if strings.Contains(text, "muster_daemon_up") {
		t.Fatalf("textfile leaked daemon families:\n%s", text)
	}

	metrics.RecordMCPTool("listPets", "error", "validation", 0)
	if err := writer.Write(); err != nil {
		t.Fatalf("second write: %v", err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read second output: %v", err)
	}
	if string(after) == text {
		t.Fatal("destination was not replaced with updated metrics")
	}
	if !strings.Contains(string(after), `error_class="validation",product="muster",status="error",tool="listPets"} 1`) {
		t.Fatalf("second output lacks the error series:\n%s", after)
	}
	leftover, err := filepath.Glob(filepath.Join(dir, ".muster_mcp-*.prom.tmp"))
	if err != nil {
		t.Fatalf("glob temporary files: %v", err)
	}
	if len(leftover) != 0 {
		t.Fatalf("temporary files remain after publish: %v", leftover)
	}
}

func TestNormalizeMCPErrorClass_ClosedEnum(t *testing.T) {
	for _, class := range []string{"auth", "upstream", "validation", "internal"} {
		if got := NormalizeMCPErrorClass(class); got != class {
			t.Errorf("NormalizeMCPErrorClass(%q) = %q", class, got)
		}
	}
	if got := NormalizeMCPErrorClass(`raw upstream: secret=do-not-label`); got != "internal" {
		t.Fatalf("unknown error class = %q, want internal", got)
	}
}

func TestMCPTextfilePath_EnvPrecedence(t *testing.T) {
	t.Setenv(textfileDirEnv, "/tmp/collector")
	t.Setenv(mcpTextfilePathEnv, "")
	if got := MCPTextfilePath(); got != filepath.Join("/tmp/collector", "muster_mcp.prom") {
		t.Fatalf("dir-derived path = %q", got)
	}
	t.Setenv(mcpTextfilePathEnv, "/tmp/exact.prom")
	if got := MCPTextfilePath(); got != "/tmp/exact.prom" {
		t.Fatalf("exact override = %q", got)
	}
}

func TestCLITextfilePath_EnvPrecedence(t *testing.T) {
	t.Setenv(textfileDirEnv, "/tmp/collector")
	t.Setenv(cliTextfilePathEnv, "")
	if got := CLITextfilePath(); got != filepath.Join("/tmp/collector", "muster_cli.prom") {
		t.Fatalf("dir-derived path = %q", got)
	}
	t.Setenv(cliTextfilePathEnv, "/tmp/exact-cli.prom")
	if got := CLITextfilePath(); got != "/tmp/exact-cli.prom" {
		t.Fatalf("exact override = %q", got)
	}
}

// TestCLITextfilePath_UnsetEnvOptsOut pins the DF-066 opt-in rule: with both
// MUSTER_CLI_METRICS_PATH and MUSTER_TEXTFILE_DIR unset, the CLI completion
// record has NO default destination — an empty path means "publish nothing",
// never the /var/lib/node_exporter/textfile default. t.Setenv(x, "") sets the
// variable to the empty string, which every guard treats exactly like unset
// (`!= ""` before use), so this exercises the production decision path.
func TestCLITextfilePath_UnsetEnvOptsOut(t *testing.T) {
	t.Setenv(cliTextfilePathEnv, "")
	t.Setenv(textfileDirEnv, "")
	if got := CLITextfilePath(); got != "" {
		t.Fatalf("CLITextfilePath with both env vars unset = %q, want \"\" (opt-out)", got)
	}
}

func TestMCPTextfileWriter_NilRegistry(t *testing.T) {
	writer := NewMCPTextfileWriter(nil, filepath.Join(t.TempDir(), "metrics.prom"))
	if err := writer.Write(); err == nil {
		t.Fatal("nil registry write unexpectedly succeeded")
	}
}

func TestMCPTextfileWriter_PublishedModeIsWorldReadable(t *testing.T) {
	skipOnWindowsForPosixModes(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "muster_mcp.prom")
	metrics := NewMusterMetrics("test", "v", "commit")
	metrics.RecordMCPTool("listPets", "success", "none", 0)
	t.Setenv(textfileModeEnv, "") // exercise the default 0644 path

	if err := NewMCPTextfileWriter(metrics.MCPRegistry(), path).Write(); err != nil {
		t.Fatalf("write: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat published record: %v", err)
	}
	mode := info.Mode()
	// node_exporter runs as a different uid than the muster binaries: a 0600
	// record is silently invisible to the textfile collector (DF-065). Group
	// and other must each carry at least the read bit, and the default is a
	// plain 0644.
	if mode.Perm() != 0o644 {
		t.Fatalf("published record mode = %o, want 644", mode.Perm())
	}
	if mode&0o044 == 0 {
		t.Fatalf("published record mode %o is not readable by group/other", mode.Perm())
	}
}

func TestMCPTextfileWriter_RepairsPreExisting0600Record(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "muster_cli.prom")
	// A record left at 0600 by an older muster binary: the next publish must
	// replace it with a world-readable one, not preserve the restrictive mode.
	if err := os.WriteFile(path, []byte("# stale record\n"), 0o600); err != nil {
		t.Fatalf("seed stale record: %v", err)
	}
	metrics := NewMusterMetrics("test", "v", "commit")
	metrics.RecordMCPTool("getPet", "success", "none", 0)

	if err := NewMCPTextfileWriter(metrics.MCPRegistry(), path).Write(); err != nil {
		t.Fatalf("write over stale record: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat repaired record: %v", err)
	}
	if info.Mode()&0o044 == 0 {
		t.Fatalf("pre-existing 0600 record not repaired: mode = %o", info.Mode().Perm())
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read repaired record: %v", err)
	}
	if !strings.Contains(string(raw), "muster_mcp_tool_executions_total") {
		t.Fatalf("repaired record lacks fresh metrics:\n%s", raw)
	}
	if strings.Contains(string(raw), "stale record") {
		t.Fatalf("stale content survived the publish:\n%s", raw)
	}
}

func TestMCPTextfileWriter_TextfileModeOverride(t *testing.T) {
	skipOnWindowsForPosixModes(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "muster_mcp.prom")
	metrics := NewMusterMetrics("test", "v", "commit")
	metrics.RecordMCPTool("listPets", "success", "none", 0)

	t.Setenv(textfileModeEnv, "0640")
	if err := NewMCPTextfileWriter(metrics.MCPRegistry(), path).Write(); err != nil {
		t.Fatalf("write with override: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if got := info.Mode().Perm(); got != 0o640 {
		t.Fatalf("MUSTER_TEXTFILE_MODE=0640 produced mode %o, want 640", got)
	}
	if mode := info.Mode().Perm(); mode&0o022 != 0 {
		t.Fatalf("MUSTER_TEXTFILE_MODE=0640 must keep group/other write-free: mode = %o", mode)
	}

	// An unparsable override must not publish an unreadable record: it falls
	// back to the world-readable default instead.
	t.Setenv(textfileModeEnv, "not-octal")
	if err := NewMCPTextfileWriter(metrics.MCPRegistry(), path).Write(); err != nil {
		t.Fatalf("write with invalid override: %v", err)
	}
	info, err = os.Stat(path)
	if err != nil {
		t.Fatalf("stat after invalid override: %v", err)
	}
	if got := info.Mode().Perm(); got != 0o644 {
		t.Fatalf("invalid override produced mode %o, want fallback 644", got)
	}
}

func TestRecordMCPTool_SuccessCarriesNoErrorClass(t *testing.T) {
	metrics := NewMusterMetrics("test", "v", "commit")
	// A caller that passes a class on success must not create an error series:
	// "success" + error_class="auth" would answer "which tool is failing" wrong.
	metrics.RecordMCPTool("getPet", "success", "auth", 0)
	metrics.RecordMCPTool("getPet", "weird-status", "not-in-enum", 0)

	dir := t.TempDir()
	path := filepath.Join(dir, "muster_mcp.prom")
	if err := NewMCPTextfileWriter(metrics.MCPRegistry(), path).Write(); err != nil {
		t.Fatalf("write: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	text := string(raw)
	if !strings.Contains(text, `error_class="none",product="muster",status="success",tool="getPet"} 1`) {
		t.Fatalf("success series not normalized to error_class=none:\n%s", text)
	}
	if !strings.Contains(text, `error_class="internal",product="muster",status="error",tool="getPet"} 1`) {
		t.Fatalf("unknown status/class not folded into the closed enum:\n%s", text)
	}
}
