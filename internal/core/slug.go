package core

import "strings"

// MaxSlugLength caps the slug part of a filename.
const MaxSlugLength = 60

// Slug derives a filename slug from a title: lowercase ASCII words joined
// by "-". A title with no ASCII letters or digits yields "task".
func Slug(title string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(title) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			b.WriteRune(r)
			dash = false
		} else {
			dash = true
		}
	}
	s := b.String()
	if len(s) > MaxSlugLength {
		s = strings.TrimRight(s[:MaxSlugLength], "-")
	}
	if s == "" {
		return "task"
	}
	return s
}
