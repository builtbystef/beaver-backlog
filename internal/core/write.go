package core

import (
	"errors"
	"os"
	"path/filepath"
)

// writeAtomic writes data to a .tmp-<random> file in dir and renames it
// over target, so readers never see a half-written task.
//
//nolint:unused // used by Create and Save once implemented
func writeAtomic(dir, target string, data []byte) error {
	f, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	_, werr := f.Write(data)
	cerr := f.Close()
	if err := errors.Join(werr, cerr); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, filepath.Join(dir, target)); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// Create assigns an ID, applies defaults, and writes a new task file.
func (b *Backlog) Create(t *Task) error {
	// TODO: defaults, collision-checked NewID, Slug, Encode, writeAtomic.
	return errors.New("create: not implemented")
}

// Save writes a changed task, bumping updated and renaming the file when
// the title changed. A task that did not change is left untouched. If
// expectVersion is non-empty and the file on disk differs, it returns
// ErrStale.
func (b *Backlog) Save(t *Task, expectVersion string) error {
	// TODO
	return errors.New("save: not implemented")
}

// Delete removes a task file, honoring expectVersion like Save.
func (b *Backlog) Delete(t *Task, expectVersion string) error {
	// TODO
	return errors.New("delete: not implemented")
}

// ErrStale means the file changed on disk since it was read.
var ErrStale = errors.New("changed on disk, reload")
