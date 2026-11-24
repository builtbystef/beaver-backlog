package cli

import (
	"github.com/spf13/cobra"

	"github.com/builtbystef/beaver-backlog/internal/server"
	"github.com/builtbystef/beaver-backlog/web"
)

func newServe() *cobra.Command {
	var opts server.Options
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Run the local web UI",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			// TODO: core.Find, then server.Run(cmd.Context(), b, opts).
			opts.Static = web.Dist()
			return errNotImplemented
		},
	}
	cmd.Flags().IntVar(&opts.Port, "port", 0, "port to listen on (default 4242, or the next free one)")
	cmd.Flags().BoolVar(&opts.Open, "open", false, "open the browser")
	return cmd
}
