package cli

import (
	"testing"
)

func TestCommandsRegistered(t *testing.T) {
	root := NewRoot("test")
	for _, name := range []string{
		"init", "add", "ls", "show", "edit", "start", "done",
		"cancel", "reopen", "rm", "doctor", "serve",
	} {
		if cmd, _, err := root.Find([]string{name}); err != nil || cmd.Name() != name {
			t.Errorf("command %q not registered", name)
		}
	}
}
