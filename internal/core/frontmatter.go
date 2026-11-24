package core

import (
	"errors"

	"go.yaml.in/yaml/v4"
)

// dumpOptions normalize layout on every tool write. v4 wraps at 80
// columns by default; -1 disables wrapping.
var dumpOptions = []yaml.Option{yaml.WithIndent(2), yaml.WithLineWidth(-1)}

// Parse splits a task file into frontmatter and body and decodes the
// frontmatter into a Task. IDs are read as raw scalar text.
func Parse(id, path string, data []byte) (*Task, error) {
	// TODO: split on --- fences, decode into yaml.Node, read known fields.
	_ = dumpOptions
	return nil, errors.New("parse: not implemented")
}

// Encode writes the task's known fields into its frontmatter node, in
// schema order, and returns the full file: frontmatter plus the body
// untouched. IDs are always written double-quoted.
func Encode(t *Task) ([]byte, error) {
	// TODO: edit t.node in place, dump with dumpOptions, append body.
	return nil, errors.New("encode: not implemented")
}
