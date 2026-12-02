package builtin

import (
	"fmt"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

// REVIEW-MUSTER-17: the generate summary must state the number of commands
// REGISTERED — the count of leaf operations — and must not label the
// generator's top-level resource groups as "Registered command".
func TestGenerateRegistrationSummaryStatesCommandTotal_REVIEWMUSTER17(t *testing.T) {
	// The generator's tree shape: top-level entries are resource GROUPS;
	// the registered commands are their leaf operations. One group is
	// nested, so the total is exercised at depth as well.
	health := &cobra.Command{Use: "health"}
	health.AddCommand(&cobra.Command{Use: "list-health"})

	projects := &cobra.Command{Use: "projects"}
	projects.AddCommand(
		&cobra.Command{Use: "list-projects"},
		&cobra.Command{Use: "create-project"},
		&cobra.Command{Use: "get-project"},
	)

	tasks := &cobra.Command{Use: "tasks"}
	admin := &cobra.Command{Use: "admin"}
	admin.AddCommand(&cobra.Command{Use: "purge-tasks"}, &cobra.Command{Use: "reindex-tasks"})
	tasks.AddCommand(&cobra.Command{Use: "list-tasks"}, admin)

	commands := []*cobra.Command{health, projects, tasks}
	summary := generateRegistrationSummary(commands)

	// The total is the number of leaf operations across the whole tree,
	// counted exactly once: 1 + 3 + (1 + 2) = 7 — not 3 (the group count)
	// and not a double count of the nested leaves.
	require.Equal(t, 7, len(flattenLeafCommands(commands)))
	require.Contains(t, summary, "✓ Success! 7 commands registered and persisted")

	// Group lines are labeled as groups, so the 3 group lines cannot be
	// mistaken for the registered command count.
	require.Contains(t, summary, "✓ Registered command group: health")
	require.Contains(t, summary, "✓ Registered command group: projects")
	require.Contains(t, summary, "✓ Registered command group: tasks")
	require.NotContains(t, summary, "✓ Registered command: health")
	require.NotContains(t, summary, "✓ Registered command: projects")

	// Exactly one success line carries the total; the preview does not
	// restate a competing count.
	require.Equal(t, 1, strings.Count(summary, "commands registered and persisted"))

	// Every registered leaf is listed in the preview (under the cap).
	for _, name := range []string{
		"list-health",
		"list-projects", "create-project", "get-project",
		"list-tasks", "purge-tasks", "reindex-tasks",
	} {
		require.Contains(t, summary, "  - "+name+"\n")
	}
}

// The preview caps at 10 names and reports the remainder, without changing
// the stated total.
func TestGenerateRegistrationSummaryPreviewCap_REVIEWMUSTER17(t *testing.T) {
	group := &cobra.Command{Use: "things"}
	for i := 0; i < 12; i++ {
		group.AddCommand(&cobra.Command{Use: fmt.Sprintf("op-%02d", i)})
	}

	summary := generateRegistrationSummary([]*cobra.Command{group})

	require.Contains(t, summary, "✓ Success! 12 commands registered and persisted")
	require.Contains(t, summary, "... and 2 more")
	require.Contains(t, summary, "  - op-00\n")
	require.Contains(t, summary, "  - op-09\n")
	require.NotContains(t, summary, "  - op-10\n")
}
