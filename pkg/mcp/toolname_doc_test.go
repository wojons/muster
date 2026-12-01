package mcp

// REVIEW-MUSTER-16: docs/api/mcp-protocol.md must state the tool-naming rule
// the shipped code actually implements, and the CLI/MCP stem mapping it
// documents must match what the two surfaces produce for the same spec.
// These tests bind the doc to the code: if the naming code or the doc
// drifts, they fail.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/wojons/muster/pkg/generator"
)

// mcpProtocolDocPath is the doc under test, relative to this package's dir.
var mcpProtocolDocPath = filepath.Join("..", "..", "docs", "api", "mcp-protocol.md")

// docRuleStrings are the exact sentences in docs/api/mcp-protocol.md that
// state the naming rules implemented by assignToolNames (operationId
// verbatim; sanitized <method>_<path> otherwise; no tag prefix; charset
// sanitization and truncation), the CLI kebab mapping, and name
// preservation. Rewording or dropping any of them must be a conscious
// doc+test change, not an accidental drift.
var docRuleStrings = []string{
	// Rule 1: operationId verbatim, no tag prefix.
	"the tool name is the `operationId` **verbatim**",
	"**no tag prefix**",
	// Rule 2: sanitized <method>_<path> when no operationId (DF-033 rule).
	"the tool name is the sanitized",
	"`<method>_<path>` stem",
	// Rule 3: charset sanitization + truncation, recovery annotation.
	"every character outside\n   `[a-zA-Z0-9_-]` becomes `_`",
	"truncated to 128 characters",
	"`muster/tool-name-template`",
	// CLI/MCP stem mapping: same stem, kebab-cased on the CLI side.
	"the same stem **kebab-cased**",
	// Preservation: shipped names unchanged; rename requires an alias.
	"no shipped tool or command name is renamed by this",
	"keep working via an alias",
}

func readMCPProtocolDoc(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(mcpProtocolDocPath)
	if err != nil {
		t.Fatalf("read %s: %v", mcpProtocolDocPath, err)
	}
	// Windows checkouts may carry CRLF line endings (git autocrlf); the rule
	// needles span newlines, so normalize before matching on every OS.
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}

// kebabCaseCLIName mirrors pkg/generator's normalizeOperationID, the CLI-side
// spelling of the shared stem: insert '-' before each uppercase rune (except
// the first) and lowercase everything.
func kebabCaseCLIName(id string) string {
	var b strings.Builder
	for i, r := range id {
		if i > 0 && r >= 'A' && r <= 'Z' {
			b.WriteRune('-')
		}
		b.WriteRune(r)
	}
	return strings.ToLower(b.String())
}

// cliCommandNamesByOperation walks the cobra tree generator.GenerateCommands
// built and returns "METHOD path" -> leaf command name, pairing each leaf
// back to its operation via the generator's annotations (DF-007), never via
// name inference.
func cliCommandNamesByOperation(t *testing.T, groups []*cobra.Command) map[string]string {
	t.Helper()
	byOp := make(map[string]string)
	for _, group := range groups {
		for _, leaf := range group.Commands() {
			method := leaf.Annotations[generator.AnnotationOperationMethod]
			path := leaf.Annotations[generator.AnnotationOperationPath]
			if method == "" || path == "" {
				t.Fatalf("CLI leaf %q carries no operation annotations; the pairing would rely on name inference", leaf.Name())
			}
			key := method + " " + path
			if prev, ok := byOp[key]; ok {
				t.Fatalf("two CLI leaves map to %s: %q and %q", key, prev, leaf.Name())
			}
			byOp[key] = leaf.Name()
		}
	}
	return byOp
}

// TestDoc_MCPNamingRuleStringsStayInSync asserts the doc states the shipped
// naming rule. This is the "grep asserts the shipped rule string" leg of the
// acceptance criteria.
func TestDoc_MCPNamingRuleStringsStayInSync(t *testing.T) {
	doc := readMCPProtocolDoc(t)
	for _, rule := range docRuleStrings {
		if !strings.Contains(doc, rule) {
			t.Errorf("docs/api/mcp-protocol.md no longer states the shipped rule %q; update the doc and this test together", rule)
		}
	}
	// The scheme the row found documented — <tag>_<operationId> — is produced
	// by no code path, so the doc must not state it any more.
	for _, stale := range []string{"`<tag>_<operationId>`", "pet_find", "pet_add", "store_inventory"} {
		if strings.Contains(doc, stale) {
			t.Errorf("docs/api/mcp-protocol.md still documents the unimplemented naming scheme %q", stale)
		}
	}
}

// TestDoc_PetstoreMappingTableMatchesLiveCode converts the shipped demo
// petstore spec through BOTH surfaces — the MCP Converter (tools/list names)
// and the CLI generator (cobra command names) — and asserts that the doc's
// mapping table matches the live output row for row: same MCP name, same CLI
// command, and CLI name == kebab(MCP name) (the documented case transform).
func TestDoc_PetstoreMappingTableMatchesLiveCode(t *testing.T) {
	specYAML, err := os.ReadFile(filepath.Join("..", "..", "demo", "openapi-specs", "petstore.yaml"))
	if err != nil {
		t.Fatalf("read demo spec: %v", err)
	}
	doc := loadSpec(t, string(specYAML))

	mcpTools, _, err := NewConverter("").ConvertToTools(doc)
	if err != nil {
		t.Fatalf("ConvertToTools: %v", err)
	}
	if len(mcpTools) != 5 {
		t.Fatalf("expected 5 petstore MCP tools, got %d", len(mcpTools))
	}

	gen, err := generator.NewGenerator(generator.Config{AppName: "openapi-cli", BaseURL: "http://api.example.com"})
	if err != nil {
		t.Fatalf("NewGenerator: %v", err)
	}
	groups, err := gen.GenerateCommands(doc)
	if err != nil {
		t.Fatalf("GenerateCommands: %v", err)
	}
	cliNames := cliCommandNamesByOperation(t, groups)
	if len(cliNames) != 5 {
		t.Fatalf("expected 5 petstore CLI commands, got %d", len(cliNames))
	}

	docText := readMCPProtocolDoc(t)
	for _, tool := range mcpTools {
		// MCP name: operationId verbatim (petstore declares IDs everywhere).
		cliName, ok := cliNames[tool.Method+" "+tool.Path]
		if !ok {
			t.Fatalf("no CLI command for %s %s; CLI=%v", tool.Method, tool.Path, cliNames)
		}
		if want := kebabCaseCLIName(tool.Name); cliName != want {
			t.Errorf("%s %s: CLI command %q, want kebab(%q) = %q — CLI and MCP no longer share the stem modulo the documented transform",
				tool.Method, tool.Path, cliName, tool.Name, want)
		}
		// The doc's mapping-table row for this operation must carry exactly
		// these live names.
		opID := tool.Annotations[AnnotationToolNameTemplate]
		if opID == "" {
			opID = tool.Name // unsanitized operationId leaves no template
		}
		row := "| `" + opID + "` | " + tool.Method + " " + tool.Path +
			" | `" + tool.Name + "` | `openapi-cli " + cliName + "` | kebab-case of the same stem |"
		if !strings.Contains(docText, row) {
			t.Errorf("docs/api/mcp-protocol.md mapping table is missing or stale for row:\n%s", row)
		}
	}
}

// reviewMUSTER16Spec covers the no-operationId leg of the documented mapping:
// MCP derives the sanitized <method>_<path> stem while the CLI derives a
// CRUD-verb command from the path segments. The doc documents this divergence
// with exactly these names.
func reviewMUSTER16Spec() string {
	return `{
  "openapi": "3.0.0",
  "info": {"title": "REVIEW-MUSTER-16", "version": "1.0.0"},
  "servers": [{"url": "http://api.example.com"}],
  "paths": {
    "/tasks/{task_id}": {
      "parameters": [
        {"name": "task_id", "in": "path", "required": true, "schema": {"type": "string"}}
      ],
      "get": {"responses": {"200": {"description": "OK"}}}
    }
  }
}`
}

// TestDoc_NoOperationIDDivergenceRowMatchesLiveCode proves the doc's
// divergence row (GET /tasks/{task_id}, no operationId → MCP
// get_tasks_task_id vs CLI get-task) against the live naming code on both
// surfaces.
func TestDoc_NoOperationIDDivergenceRowMatchesLiveCode(t *testing.T) {
	doc := loadSpec(t, reviewMUSTER16Spec())

	mcpTools, _, err := NewConverter("").ConvertToTools(doc)
	if err != nil {
		t.Fatalf("ConvertToTools: %v", err)
	}
	if len(mcpTools) != 1 {
		t.Fatalf("expected 1 tool, got %d", len(mcpTools))
	}
	mcpName := mcpTools[0].Name
	if mcpName != "get_tasks_task_id" {
		t.Errorf("MCP tool name = %q, want the sanitized <method>_<path> stem %q", mcpName, "get_tasks_task_id")
	}

	gen, err := generator.NewGenerator(generator.Config{AppName: "openapi-cli", BaseURL: "http://api.example.com"})
	if err != nil {
		t.Fatalf("NewGenerator: %v", err)
	}
	groups, err := gen.GenerateCommands(doc)
	if err != nil {
		t.Fatalf("GenerateCommands: %v", err)
	}
	cliNames := cliCommandNamesByOperation(t, groups)
	cliName, ok := cliNames["GET /tasks/{task_id}"]
	if !ok {
		t.Fatalf("no CLI command for GET /tasks/{task_id}; got %v", cliNames)
	}
	if cliName != "get-task" {
		t.Errorf("CLI command = %q, want the documented divergence name %q", cliName, "get-task")
	}

	// And the doc must document exactly this divergent pair.
	docText := readMCPProtocolDoc(t)
	row := "| GET /tasks/{task_id}, no operationId | `get_tasks_task_id` | `get-task` |"
	if !strings.Contains(docText, row) {
		t.Errorf("docs/api/mcp-protocol.md divergence row is missing or stale, want:\n%s", row)
	}
}
