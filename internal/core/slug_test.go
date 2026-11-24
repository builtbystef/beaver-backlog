package core

import (
	"strings"
	"testing"
)

func TestSlug(t *testing.T) {
	tests := []struct{ title, want string }{
		{"Fix login timeout on slow connections", "fix-login-timeout-on-slow-connections"},
		{"  Leading & trailing!  ", "leading-trailing"},
		{"Café crème", "caf-cr-me"},
		{"日本語", "task"},
		{"🚀", "task"},
		{strings.Repeat("a", 70), strings.Repeat("a", 60)},
		{strings.Repeat("a", 59) + " b", strings.Repeat("a", 59)},
	}
	for _, tt := range tests {
		if got := Slug(tt.title); got != tt.want {
			t.Errorf("Slug(%q) = %q, want %q", tt.title, got, tt.want)
		}
	}
}
