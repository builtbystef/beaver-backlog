package core

import "testing"

func TestNewID(t *testing.T) {
	for range 1000 {
		id := NewID()
		if !TaskFilename.MatchString(id + "-x.md") {
			t.Fatalf("NewID() = %q, does not match the task pattern", id)
		}
	}
}

func TestTaskFilename(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{"m4qd-fix-login.md", true},
		{"2345-task.md", true},
		{"spec-auth.md", true}, // matches by accident; doctor reports it
		{"README.md", false},
		{"abc-short.md", false},
		{"m4qo-has-o.md", false},
		{".tmp-123456", false},
		{"m4qd-.md", false},
	}
	for _, tt := range tests {
		if got := TaskFilename.MatchString(tt.name); got != tt.want {
			t.Errorf("TaskFilename(%q) = %v, want %v", tt.name, got, tt.want)
		}
	}
}
