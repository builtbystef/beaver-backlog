package cli

import "github.com/spf13/cobra"

func newShow() *cobra.Command {
	return &cobra.Command{
		Use:   "show <id>",
		Short: "Print the task file verbatim",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return errNotImplemented
		},
	}
}
