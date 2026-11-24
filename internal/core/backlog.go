package core

import (
	"errors"
	"os"
	"path/filepath"
)

// DirName is the backlog directory at the project root.
const DirName = "backlog"

// ErrNotFound is returned when no backlog directory exists at or above
// the starting directory.
var ErrNotFound = errors.New("no backlog found, run beaver-backlog init")

// Backlog is a located backlog directory.
type Backlog struct {
	Dir string // absolute path of backlog/
}

// Find walks up from start looking for a backlog directory, like git.
func Find(start string) (*Backlog, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return nil, err
	}
	for {
		candidate := filepath.Join(dir, DirName)
		if fi, err := os.Stat(candidate); err == nil && fi.IsDir() {
			return &Backlog{Dir: candidate}, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return nil, ErrNotFound
		}
		dir = parent
	}
}

// Init creates backlog/ with its README under root and appends the agent
// pointer to AGENTS.md. Running it again changes nothing.
func Init(root string) error {
	// TODO: create backlog/README.md, append AGENTS.md pointer idempotently.
	return errors.New("init: not implemented")
}

// Load reads every task file. Files that fail to parse are returned as
// problems instead of aborting the load.
func (b *Backlog) Load() ([]*Task, []Problem, error) {
	// TODO: list dir, skip dotfiles, match TaskFilename, parse each.
	return nil, nil, errors.New("load: not implemented")
}

// Resolve finds the single task whose ID starts with prefix.
func Resolve(tasks []*Task, prefix string) (*Task, error) {
	// TODO: unambiguous prefix match.
	return nil, errors.New("resolve: not implemented")
}
