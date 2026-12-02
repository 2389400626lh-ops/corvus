package compiler

import (
	"reflect"
	"testing"
)

func TestEncodeNets(t *testing.T) {
	for _, c := range []struct {
		name string
		in   []string
		want []string
		bad  bool
	}{
		{"ipv4", []string{"127.0.0.0/8"}, []string{"7f000000/8"}, false},
		{"ipv4 host bits are masked", []string{"10.0.0.5/8"}, []string{"0a000000/8"}, false},
		{"bare ipv4 becomes a /32", []string{"192.0.2.7"}, []string{"c0000207/32"}, false},
		{"bare ipv6 becomes a /128", []string{"::1"}, []string{"00000000000000000000000000000001/128"}, false},
		{"ipv6 network", []string{"2001:db8::/32"}, []string{"20010db8000000000000000000000000/32"}, false},
		{"ipv6 host bits are masked", []string{"2001:db8::5/32"}, []string{"20010db8000000000000000000000000/32"}, false},
		{"ipv4-mapped network", []string{"::ffff:192.0.2.0/120"}, []string{"c0000200/24"}, false},
		{"bare ipv4-mapped address", []string{"::ffff:192.0.2.7"}, []string{"c0000207/32"}, false},
		{"very broad ipv4-mapped network is dropped", []string{"::ffff:0.0.0.0/96"}, []string{}, false},
		{"broad ipv4-mapped network is dropped, others stay", []string{"::ffff:0.0.0.0/96", "192.0.2.0/24"}, []string{"c0000200/24"}, false},
		{"duplicates are dropped", []string{"192.0.2.7", "192.0.2.7/32", "::ffff:192.0.2.7", "10.0.0.0/8"},
			[]string{"c0000207/32", "0a000000/8"}, false},
		{"blank entries are dropped", []string{"", "  ", "192.0.2.0/24", " "}, []string{"c0000200/24"}, false},
		{"entries are trimmed", []string{" 192.0.2.7 "}, []string{"c0000207/32"}, false},
		{"nil input", nil, []string{}, false},
		{"not an address", []string{"nope"}, nil, true},
		{"bad prefix length", []string{"192.0.2.0/33"}, nil, true},
		{"one bad entry fails the whole list", []string{"192.0.2.0/24", "nope"}, nil, true},
	} {
		got, err := encodeNets(c.in)
		if (err != nil) != c.bad {
			t.Errorf("%s: encodeNets(%q) error = %v, want error: %v", c.name, c.in, err, c.bad)
			continue
		}
		if c.bad {
			if got != nil {
				t.Errorf("%s: encodeNets(%q) = %q with an error, want nil", c.name, c.in, got)
			}
			continue
		}
		if got == nil {
			t.Errorf("%s: encodeNets(%q) = nil, want a non-nil slice", c.name, c.in)
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: encodeNets(%q) = %q, want %q", c.name, c.in, got, c.want)
		}
	}
}
