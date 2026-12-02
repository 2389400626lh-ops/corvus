package api

import (
	"strings"
	"testing"
)

func TestEmailOK(t *testing.T) {
	const domain = "@example.com"
	longest := strings.Repeat("a", 254-len(domain)) + domain // 254 characters
	cases := []struct {
		e  string
		ok bool
	}{
		{"ops@example.com", true},
		{"first.last+tag@sub.example.co.uk", true},
		{"a@b@example.com", true}, // the last @ counts
		{"a@b.c", true},           // shortest: three characters after the @
		{longest, true},
		{"a@.co", true}, // accepted today: the dot may follow the @
		{"o@bc.", true}, // accepted today: the dot may be last
		{"", false},
		{"example.com", false},
		{"@example.com", false},
		{"ops@example", false},
		{"a.b@example", false}, // a dot before the last @ does not count
		{"ops@", false},
		{"a@.c", false}, // only two characters after the @
		{"ops @example.com", false},
		{"ops@example.com\n", false},
		{"ops@example.com\r", false},
		{"ops\t@example.com", false},
		{"a" + longest, false}, // 255 characters
	}
	for _, c := range cases {
		if got := emailOK(c.e); got != c.ok {
			t.Errorf("emailOK(%q) = %v, want %v", c.e, got, c.ok)
		}
	}
}
