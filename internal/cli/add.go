package cli

import "github.com/spf13/cobra"

func newAdd() *cobra.Command {
	var (
		body, priority, assignee, parent, status string
		labels, blockedBy                        []string
	)
	cmd := &cobra.Command{
		Use:   `add "title"`,
		Short: "Create a task and print its id",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return errNotImplemented
		},
	}
	f := cmd.Flags()
	f.StringVar(&body, "body", "", `task body; "-" reads stdin`)
	f.StringVar(&priority, "priority", "", "low, medium, high, critical (default medium)")
	f.StringArrayVar(&labels, "label", nil, "label (repeatable)")
	f.StringVar(&assignee, "assignee", "", "human or agent name")
	f.StringVar(&parent, "parent", "", "parent task id")
	f.StringArrayVar(&blockedBy, "blocked-by", nil, "blocking task id (repeatable)")
	f.StringVar(&status, "status", "", "todo, in-progress, done, canceled (default todo)")
	return cmd
}
