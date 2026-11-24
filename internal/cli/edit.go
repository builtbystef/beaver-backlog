package cli

import "github.com/spf13/cobra"

func newEdit() *cobra.Command {
	var (
		title, body, status, priority, assignee, parent string
		label, unlabel, blockedBy, unblock              []string
	)
	cmd := &cobra.Command{
		Use:   "edit <id> [flags]",
		Short: "Change fields; with no flags, open $EDITOR",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			// Use cmd.Flags().Changed to tell "--assignee ''" (clear) from unset.
			return errNotImplemented
		},
	}
	f := cmd.Flags()
	f.StringVar(&title, "title", "", "new title (renames the file)")
	f.StringVar(&body, "body", "", `new body; "-" reads stdin`)
	f.StringVar(&status, "status", "", "todo, in-progress, done, canceled")
	f.StringVar(&priority, "priority", "", "low, medium, high, critical")
	f.StringVar(&assignee, "assignee", "", `assignee; "" clears`)
	f.StringVar(&parent, "parent", "", `parent task id; "" clears`)
	f.StringArrayVar(&label, "label", nil, "add a label (repeatable)")
	f.StringArrayVar(&unlabel, "unlabel", nil, "remove a label (repeatable)")
	f.StringArrayVar(&blockedBy, "blocked-by", nil, "add a blocking task id (repeatable)")
	f.StringArrayVar(&unblock, "unblock", nil, "remove a blocking task id (repeatable)")
	return cmd
}
