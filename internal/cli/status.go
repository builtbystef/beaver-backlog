package cli

import "github.com/spf13/cobra"

// newStatus builds start, done, cancel and reopen.
func newStatus(name, short string) *cobra.Command {
	return &cobra.Command{
		Use:   name + " <id>",
		Short: short,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			// TODO: warn on start of a blocked task and done of a parent
			// with open subtasks.
			return errNotImplemented
		},
	}
}
