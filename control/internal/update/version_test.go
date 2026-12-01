package update

import "testing"

func TestParse(t *testing.T) {
	cases := []struct {
		in   string
		want [3]int
		ok   bool
	}{
		{"1.2.3", [3]int{1, 2, 3}, true},
		{"v1.2.3", [3]int{1, 2, 3}, true},
		{"  v10.20.30 \n", [3]int{10, 20, 30}, true},
		{"0.0.0", [3]int{0, 0, 0}, true},
		{"1.2", [3]int{}, false},
		{"1.2.3.4", [3]int{}, false},
		{"1.2.3-rc.1", [3]int{}, false}, // pre-releases are not compared
		{"1.2.x", [3]int{}, false},
		{"1.-2.3", [3]int{}, false},
		{"vv1.2.3", [3]int{}, false},
		{"", [3]int{}, false},
	}
	for _, c := range cases {
		got, ok := parse(c.in)
		if ok != c.ok {
			t.Errorf("parse(%q) ok = %v, want %v", c.in, ok, c.ok)
			continue
		}
		if ok && got != c.want {
			t.Errorf("parse(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestLess(t *testing.T) {
	cases := []struct {
		a, b [3]int
		want bool
	}{
		{[3]int{1, 2, 3}, [3]int{1, 2, 4}, true},
		{[3]int{1, 2, 4}, [3]int{1, 2, 3}, false},
		{[3]int{1, 2, 3}, [3]int{1, 2, 3}, false},  // equal is not less
		{[3]int{1, 9, 9}, [3]int{2, 0, 0}, true},   // the major wins over a larger minor and patch
		{[3]int{1, 10, 0}, [3]int{1, 9, 0}, false}, // numeric, not textual: 10 > 9
		{[3]int{1, 2, 10}, [3]int{1, 2, 9}, false},
		{[3]int{0, 0, 0}, [3]int{0, 0, 1}, true},
	}
	for _, c := range cases {
		if got := less(c.a, c.b); got != c.want {
			t.Errorf("less(%v, %v) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}
