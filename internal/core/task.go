package core

import (
	"time"

	"go.yaml.in/yaml/v4"
)

// Status is a task's workflow state. "Blocked" is derived, not a status.
type Status string

const (
	StatusTodo       Status = "todo"
	StatusInProgress Status = "in-progress"
	StatusDone       Status = "done"
	StatusCanceled   Status = "canceled"
)

// Statuses lists every valid status in board column order.
var Statuses = []Status{StatusTodo, StatusInProgress, StatusDone, StatusCanceled}

// Closed reports whether the status no longer blocks other tasks.
func (s Status) Closed() bool { return s == StatusDone || s == StatusCanceled }

// Priority orders tasks; higher sorts first.
type Priority string

const (
	PriorityLow      Priority = "low"
	PriorityMedium   Priority = "medium"
	PriorityHigh     Priority = "high"
	PriorityCritical Priority = "critical"
)

// Priorities lists every valid priority from lowest to highest.
var Priorities = []Priority{PriorityLow, PriorityMedium, PriorityHigh, PriorityCritical}

// Task is one parsed task file.
type Task struct {
	ID   string // from the filename, never from frontmatter
	Path string // absolute path of the file on disk

	Title     string
	Status    Status
	Priority  Priority
	Labels    []string
	Assignee  string
	Parent    string
	BlockedBy []string
	Created   time.Time
	Updated   time.Time

	// Body is the markdown after the frontmatter, byte for byte.
	Body string

	// Version is the SHA-256 of the file bytes, used to reject stale writes.
	Version string

	// node is the decoded frontmatter mapping. Known fields are edited in
	// place on write so unknown keys keep their values, order and comments.
	node *yaml.Node //nolint:unused // read and written by Parse and Encode once implemented
}
