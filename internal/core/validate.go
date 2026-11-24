package core

// Severity of a doctor finding.
type Severity int

const (
	SeverityWarning Severity = iota
	SeverityError
)

// Problem is one doctor finding, or a file a reader had to skip.
type Problem struct {
	Severity Severity
	File     string // filename within backlog/
	Message  string
}

// Doctor runs every check over the backlog and returns all findings.
func (b *Backlog) Doctor() ([]Problem, error) {
	// TODO: parse errors, required fields, enums, duplicate IDs, dangling
	// references, nested parents, blocked_by cycles, slug drift, closed
	// blockers, stray files.
	return nil, nil
}

// Blocked reports whether any blocked_by ID names an existing open task.
func Blocked(t *Task, byID map[string]*Task) bool {
	for _, id := range t.BlockedBy {
		if dep, ok := byID[id]; ok && !dep.Status.Closed() {
			return true
		}
	}
	return false
}
