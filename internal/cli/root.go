// Package cli holds the Cobra commands. Each one is a thin layer over
// internal/core; output is human-readable only.
package cli

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

const workflow = `Beaver Backlog tracks work as markdown files in backlog/, one file per task.

Workflow:
  1. Find unblocked work:   beaver-backlog ls --unblocked
  2. Claim it:              beaver-backlog start <id>
  3. Do the work.
  4. Finish it:             beaver-backlog done <id>

Reference tasks by ID, never by file path; files are renamed when titles
change. The task body is free-form markdown you may edit directly. Status
is per checkout and is not a lock: when working in parallel, take only the
task ID you were given.`

// errNotImplemented marks scaffolded commands.
var errNotImplemented = errors.New("not implemented")

// NewRoot builds the root command.
func NewRoot(version string) *cobra.Command {
	root := &cobra.Command{
		Use:           "beaver-backlog",
		Short:         "A task tracker that lives inside the project it tracks",
		Long:          workflow,
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(
		newInit(),
		newAdd(),
		newLs(),
		newShow(),
		newEdit(),
		newStatus("start", "Set status to in-progress"),
		newStatus("done", "Set status to done"),
		newStatus("cancel", "Set status to canceled"),
		newStatus("reopen", "Set status to todo"),
		newRm(),
		newDoctor(),
		newServe(),
	)
	return root
}

// Execute runs the CLI and returns the process exit code.
func Execute(version string) int {
	if err := NewRoot(version).Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error: "+err.Error())
		return 1
	}
	return 0
}
