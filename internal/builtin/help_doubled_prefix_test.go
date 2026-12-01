package builtin

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
	"github.com/wojons/muster/pkg/cmdstore"
	"github.com/wojons/muster/pkg/config"
	"github.com/wojons/muster/pkg/generator"
)

// doubledBinaryNameToken is the exact defect this file guards against
// (QA-MUSTER-037): every help example must begin with the binary name exactly
// once, so copying an example verbatim produces a command the CLI recognizes
// instead of failing with `unknown command "openapi-cli"`. The sweep covers
// every help surface (root, auth, request, and the whole built-in tree,
// persisted/generated command help) and every docs page plus README.md.
const doubledBinaryNameToken = "openapi-cli openapi-cli"

// collectCommandHelpText renders Help() for cmd and recursively for every
// descendant, concatenating exactly what a user would read from --help on
// each surface.
func collectCommandHelpText(t *testing.T, cmd *cobra.Command) string {
	t.Helper()
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	require.NoError(t, cmd.Help(), "rendering help for %s", cmd.CommandPath())
	text := buf.String() + "\n"
	for _, sub := range cmd.Commands() {
		text += collectCommandHelpText(t, sub)
	}
	return text
}

// assertNoDoubledBinaryName fails the test when the doubled prefix appears in
// surface, printing every offending line so the fix site is obvious.
func assertNoDoubledBinaryName(t *testing.T, text, surface string) {
	t.Helper()
	if !strings.Contains(text, doubledBinaryNameToken) {
		return
	}
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, doubledBinaryNameToken) {
			lines = append(lines, line)
		}
	}
	t.Fatalf("doubled binary-name prefix %q shipped in %s:\n%s",
		doubledBinaryNameToken, surface, strings.Join(lines, "\n"))
}

// TestBuiltinHelp_NoDoubledBinaryNamePrefix walks the entire built-in command
// tree (root help, auth --help, request --help, and every other command's
// help) and fails if any rendered help text contains the doubled token.
func TestBuiltinHelp_NoDoubledBinaryNamePrefix(t *testing.T) {
	// Sandbox the ambient store location so NewRootCommand can never load
	// the invoking user's real generated commands (DF-013 class; DF-028).
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	root := NewRootCommand(&config.Config{Version: "test"})
	help := collectCommandHelpText(t, root)
	require.NotEmpty(t, help, "built-in help corpus must not be empty")

	// Anchor: the auth --help example line the row fixed must render with a
	// single binary-name prefix, proving the swept surface is real.
	authCmd, _, err := root.Find([]string{"auth"})
	require.NoError(t, err)
	require.NotNil(t, authCmd)
	authHelp := collectCommandHelpText(t, authCmd)
	require.Contains(t, authHelp, "openapi-cli <resource> <op> --auth myapi",
		"auth --help must show the corrected single-prefix example")

	assertNoDoubledBinaryName(t, help, "built-in help surfaces")
}

// TestGeneratedHelp_NoDoubledBinaryNamePrefix generates commands from the
// fixture spec, persists them through the store exactly like `generate` does,
// reloads them like a fresh CLI start, and sweeps every generated command's
// rendered help for the doubled token.
func TestGeneratedHelp_NoDoubledBinaryNamePrefix(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	specJSON := []byte(taskForgeNoIDSpecJSON)
	loader := openapi3.NewLoader()
	doc, err := loader.LoadFromData(specJSON)
	require.NoError(t, err)

	gen, err := generator.NewGenerator(generator.Config{
		AppName: "openapi-cli",
		BaseURL: "https://api.example.com",
	})
	require.NoError(t, err)

	commands, err := gen.GenerateCommands(doc)
	require.NoError(t, err)

	metadata, err := commandsToMetadata(commands, "spec.json", "https://api.example.com", doc, specJSON, false)
	require.NoError(t, err)

	store := cmdstore.NewCommandStore()
	require.NoError(t, store.Save(&cmdstore.StoredData{
		Commands: metadata.Commands,
		BaseURL:  "http://localhost:9801",
	}))

	l := cmdstore.NewLoader(store, "http://localhost:9801")
	loaded, err := l.LoadCommands()
	require.NoError(t, err)
	require.NotEmpty(t, loaded, "generated command corpus must not be empty")

	for _, cmd := range loaded {
		help := collectCommandHelpText(t, cmd)
		assertNoDoubledBinaryName(t, help, "generated command "+cmd.Name())
	}
}

// TestDocsAndReadme_NoDoubledBinaryNamePrefix sweeps README.md and every file
// under docs/ for the doubled token, matching the grep gate
// `grep -rc 'openapi-cli openapi-cli' README.md docs` the row pins.
func TestDocsAndReadme_NoDoubledBinaryNamePrefix(t *testing.T) {
	root := repoRootDir(t)
	checked := 0
	for _, target := range []string{
		filepath.Join(root, "README.md"),
		filepath.Join(root, "docs"),
	} {
		err := filepath.Walk(target, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if info.IsDir() {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			checked++
			rel, err := filepath.Rel(root, path)
			if err != nil {
				rel = path
			}
			assertNoDoubledBinaryName(t, string(data), "docs page "+rel)
			return nil
		})
		require.NoError(t, err)
	}
	require.Greater(t, checked, 0, "docs corpus must not be empty")
}
