package cli

import "github.com/spf13/cobra"

func newLs() *cobra.Command {
	var (
		status, label, assignee, parent []string
		all, unblocked, long            bool
	)
	cmd := &cobra.Command{
		Use:   "ls [term]",
		Short: "List tasks",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return errNotImplemented
		},
	}
	f := cmd.Flags()
	f.StringArrayVar(&status, "status", nil, "only this status (repeatable)")
	f.StringArrayVar(&label, "label", nil, "only tasks with this label (repeatable)")
	f.StringArrayVar(&assignee, "assignee", nil, "only this assignee (repeatable)")
	f.StringArrayVar(&parent, "parent", nil, "only subtasks of this task")
	f.BoolVar(&unblocked, "unblocked", false, "only tasks that are not blocked")
	f.BoolVar(&all, "all", false, "include done and canceled tasks")
	f.BoolVarP(&long, "long", "l", false, "show labels and assignee")
	return cmd
}
