package autoban

import (
	"reflect"
	"testing"
)

func TestEncodeNets(t *testing.T) {
	for _, c := range []struct {
		name string
		in   []string
		want []string
	}{
		{"ipv4", []string{"127.0.0.0/8"}, []string{"7f000000/8"}},
		{"ipv4 host bits are masked", []string{"10.0.0.5/8"}, []string{"0a000000/8"}},
		{"ipv4 single host", []string{"192.0.2.7/32"}, []string{"c0000207/32"}},
		{"ipv6 loopback", []string{"::1/128"}, []string{"00000000000000000000000000000001/128"}},
		{"ipv6 network", []string{"2001:db8::/32"}, []string{"20010db8000000000000000000000000/32"}},
		{"ipv6 host bits are masked", []string{"2001:db8::5/32"}, []string{"20010db8000000000000000000000000/32"}},
		{"ipv4-mapped drops the 96 bit prefix", []string{"::ffff:192.0.2.0/120"}, []string{"c0000200/24"}},
		{"ipv4-mapped single host", []string{"::ffff:192.0.2.7/128"}, []string{"c0000207/32"}},
		{"order is kept and duplicates are not removed", []string{"10.0.0.0/8", "::1/128", "10.0.0.0/8"},
			[]string{"0a000000/8", "00000000000000000000000000000001/128", "0a000000/8"}},
		{"invalid entries are skipped", []string{"garbage", "", "192.0.2.7", "127.0.0.0/8", "10.0.0.0/33"}, []string{"7f000000/8"}},
		{"only invalid entries", []string{"garbage", "", "192.0.2.7"}, []string{}},
		{"nil input", nil, []string{}},
	} {
		got := EncodeNets(c.in)
		if got == nil {
			t.Errorf("%s: EncodeNets(%q) = nil, want a non-nil slice", c.name, c.in)
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: EncodeNets(%q) = %q, want %q", c.name, c.in, got, c.want)
		}
	}
}
