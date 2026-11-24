package cli

import "github.com/spf13/cobra"

func newRm() *cobra.Command {
	return &cobra.Command{
		Use:   "rm <id>",
		Short: "Delete the task file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			// TODO: warn about tasks still naming the ID in parent/blocked_by.
			return errNotImplemented
		},
	}
}
