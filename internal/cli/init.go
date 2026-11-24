package cli

import "github.com/spf13/cobra"

func newInit() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Create backlog/ and write the AGENTS.md pointer",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return errNotImplemented
		},
	}
}
