// Package main holds the RELEASE-042 release-notes renderer tests.
//
// scripts/release-notes.sh is the deterministic release-notes renderer. It
// used to end with an unconditional "None known at publication time."
// sentence (RELEASE-042), which printed a no-issues claim even while the
// board carried open, release-relevant findings. The renderer now sources a
// "## Known issues" section from a findings TSV (by default
// scripts/release-notes-known-issues.tsv; override the location with the
// RELEASE_NOTES_FINDINGS environment variable) and fails closed — exits
// nonzero, no stdout — when that source is missing or empty.
//
// These tests drive the script through exec.Command and pin both
// directions:
//
//  1. positive: a supplied open finding is rendered inside the Known issues
//     section together with its tracking identifier, impact and workaround;
//  2. negative: an empty findings source makes the renderer exit nonzero
//     and print no no-issues placeholder on stdout.
//
// The renderer's existing fail-closed exit codes (2/4/5) are untouched; the
// findings-source failure adds exit 6 (missing/empty) and 7 (malformed
// line).
package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	releaseNotesScript = "../../scripts/release-notes.sh"
	findingsEnvVar     = "RELEASE_NOTES_FINDINGS"
	// releaseRange is a range with feat/fix commits in this repository, so
	// the renderer passes its own fail-closed body checks and any failure
	// is attributable to the findings source under test.
	releaseRange = "v0.2.0..HEAD"
	// noIssuesPlaceholder is the retired unconditional sentence: it must
	// never reach stdout again (RELEASE-042).
	noIssuesPlaceholder = "None known at publication time."
)

// runReleaseNotes invokes scripts/release-notes.sh with RELEASE_NOTES_FINDINGS
// pointed at findingsPath and returns its separate stdout and stderr streams.
// The script resolves its inputs relative to the working directory, so the
// command runs from this package's directory (inside the repository).
func runReleaseNotes(t *testing.T, findingsPath string) (stdout, stderr string, err error) {
	t.Helper()

	cmd := exec.Command("bash", releaseNotesScript, releaseRange)
	cmd.Env = append(os.Environ(), findingsEnvVar+"="+findingsPath)
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err = cmd.Run()
	return outBuf.String(), errBuf.String(), err
}

// writeFindings writes content to a fresh temporary findings file.
func writeFindings(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "findings.tsv")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write findings file: %v", err)
	}
	return path
}

// TestReleaseNotes_RendersSuppliedFinding pins the positive direction: an
// open finding in the findings source renders inside the "## Known issues"
// section with its tracking identifier, user-visible impact and workaround.
func TestReleaseNotes_RendersSuppliedFinding(t *testing.T) {
	const (
		id         = "TEST-TRACK-001"
		impact     = "The foo command drops bar state on restart."
		workaround = "Pass --persist-bar until the fix lands."
	)
	findings := writeFindings(t, "# measured open finding\n"+id+"\t"+impact+"\t"+workaround+"\n")

	stdout, stderr, err := runReleaseNotes(t, findings)
	if err != nil {
		t.Fatalf("release-notes.sh exited nonzero with a supplied finding: %v\nstdout:\n%s\nstderr:\n%s", err, stdout, stderr)
	}

	section := stdout[strings.Index(stdout, "## Known issues"):]
	if !strings.Contains(stdout, "## Known issues") {
		t.Fatalf("stdout has no Known issues heading:\n%s", stdout)
	}
	if !strings.Contains(section, id) {
		t.Errorf("Known issues section does not carry tracking identifier %q:\n%s", id, section)
	}
	if !strings.Contains(section, impact) {
		t.Errorf("Known issues section does not carry the finding impact:\n%s", section)
	}
	if !strings.Contains(section, "Workaround: "+workaround) {
		t.Errorf("Known issues section does not carry the workaround:\n%s", section)
	}
	if strings.Contains(stdout, noIssuesPlaceholder) {
		t.Errorf("stdout still contains the unconditional no-issues placeholder:\n%s", stdout)
	}
}

// TestReleaseNotes_EmptyFindingsSourceFailsClosed pins the negative
// direction: an empty findings source makes the renderer exit nonzero with
// nothing on stdout — in particular no no-issues placeholder claim.
func TestReleaseNotes_EmptyFindingsSourceFailsClosed(t *testing.T) {
	findings := writeFindings(t, "# no measured entries\n\n")

	stdout, stderr, err := runReleaseNotes(t, findings)
	if err == nil {
		t.Fatalf("release-notes.sh exited 0 with an empty findings source; want nonzero\nstdout:\n%s", stdout)
	}
	exitErr, ok := err.(*exec.ExitError)
	if !ok {
		t.Fatalf("error is not an exit status: %v", err)
	}
	if exitErr.ExitCode() == 0 {
		t.Fatalf("renderer exit code = 0, want nonzero")
	}
	if stdout != "" {
		t.Errorf("renderer wrote to stdout despite failing closed:\n%s", stdout)
	}
	if strings.Contains(stdout, noIssuesPlaceholder) {
		t.Errorf("stdout printed the unconditional no-issues placeholder:\n%s", stdout)
	}
	if !strings.Contains(stderr, "no measured entries") {
		t.Errorf("stderr does not explain the fail-closed refusal:\n%s", stderr)
	}
}

// TestReleaseNotes_MissingFindingsSourceFailsClosed pins the same fail-closed
// contract for a source path that does not exist.
func TestReleaseNotes_MissingFindingsSourceFailsClosed(t *testing.T) {
	stdout, _, err := runReleaseNotes(t, filepath.Join(t.TempDir(), "does-not-exist.tsv"))
	if err == nil {
		t.Fatalf("release-notes.sh exited 0 with a missing findings source; want nonzero\nstdout:\n%s", stdout)
	}
	if strings.Contains(stdout, noIssuesPlaceholder) {
		t.Errorf("stdout printed the unconditional no-issues placeholder:\n%s", stdout)
	}
	if stdout != "" {
		t.Errorf("renderer wrote to stdout despite failing closed:\n%s", stdout)
	}
}

// TestReleaseNotes_RepoSourceRendersMeasuredEntries pins the shipped state:
// the repository's own findings source renders measured entries carrying
// tracking identifiers while the board holds open findings, and never the
// retired placeholder.
func TestReleaseNotes_RepoSourceRendersMeasuredEntries(t *testing.T) {
	stdout, stderr, err := runReleaseNotes(t, "../../scripts/release-notes-known-issues.tsv")
	if err != nil {
		t.Fatalf("release-notes.sh failed with the repository findings source: %v\nstdout:\n%s\nstderr:\n%s", err, stdout, stderr)
	}
	if !strings.Contains(stdout, "## Known issues") {
		t.Fatalf("stdout has no Known issues heading:\n%s", stdout)
	}
	if strings.Contains(stdout, noIssuesPlaceholder) {
		t.Errorf("stdout contains the retired unconditional no-issues placeholder:\n%s", stdout)
	}
	// Every shipped entry must carry a tracking identifier and a workaround.
	section := stdout[strings.Index(stdout, "## Known issues"):]
	for _, id := range []string{"QA-MUSTER-069", "RELEASE-040"} {
		if !strings.Contains(section, id) {
			t.Errorf("Known issues section is missing measured open finding %q", id)
		}
	}
	if !strings.Contains(section, "Workaround:") {
		t.Errorf("Known issues entries do not carry workarounds:\n%s", section)
	}
}
