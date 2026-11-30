package traffic

import (
	"testing"
	"time"
)

func TestRange(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  time.Duration
	}{
		{name: "five_minutes", input: "5m", want: 5 * time.Minute},
		{name: "one_hour", input: "1h", want: time.Hour},
		{name: "six_hours", input: "6h", want: 6 * time.Hour},
		{name: "twenty_four_hours", input: "24h", want: 24 * time.Hour},
		{name: "fifteen_minutes_default", input: "15m", want: 15 * time.Minute},
		{name: "empty_default", input: "", want: 15 * time.Minute},
		{name: "unrecognized_default", input: "7d", want: 15 * time.Minute},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Range(tt.input); got != tt.want {
				t.Errorf("Range(%q) = %s, want %s", tt.input, got, tt.want)
			}
		})
	}
}

func TestStatusMatch(t *testing.T) {
	tests := []struct {
		name   string
		code   int
		filter string
		want   bool
	}{
		{name: "exact_match", code: 404, filter: "404", want: true},
		{name: "exact_mismatch", code: 200, filter: "201", want: false},
		{name: "four_xx_match", code: 404, filter: "4xx", want: true},
		{name: "four_xx_rejects_five_hundred", code: 500, filter: "4xx", want: false},
		{name: "five_xx_match", code: 503, filter: "5xx", want: true},
		{name: "invalid_text", code: 404, filter: "abc", want: false},
		{name: "uppercase_four_xx_does_not_match", code: 404, filter: "4XX", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := statusMatch(tt.code, tt.filter); got != tt.want {
				t.Errorf("statusMatch(%d, %q) = %t, want %t", tt.code, tt.filter, got, tt.want)
			}
		})
	}
}

func TestMaskIP(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "ipv4", input: "192.0.2.57", want: "192.0.2.0"},
		{name: "ipv6", input: "2001:db8:1234:5678::1", want: "2001:db8:1234::/48"},
		{name: "ipv4_mapped_ipv6", input: "::ffff:192.0.2.57", want: "192.0.2.0"},
		{name: "invalid_text_unchanged", input: "not-an-ip", want: "not-an-ip"},
		{name: "empty_string_unchanged", input: "", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := MaskIP(tt.input); got != tt.want {
				t.Errorf("MaskIP(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
