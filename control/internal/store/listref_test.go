package store

import (
	"maps"
	"testing"
)

func TestListRef(t *testing.T) {
	cases := []struct {
		v  string
		id int64
		ok bool
	}{
		{"list:7", 7, true},
		{"list:1234", 1234, true},
		{"list:0", 0, false},
		{"list:-3", 0, false},
		{"list:", 0, false},
		{"list:abc", 0, false},
		{"list:7x", 0, false},
		{"LIST:7", 0, false},
		{"lists:7", 0, false},
		{"10.0.0.0/8", 0, false},
		{"", 0, false},
	}
	for _, c := range cases {
		id, ok := ListRef(c.v)
		if ok != c.ok || (c.ok && id != c.id) {
			t.Errorf("ListRef(%q) = (%d, %v), want (%d, %v)", c.v, id, ok, c.id, c.ok)
		}
	}
}

func TestListUsage(t *testing.T) {
	rule := func(groups ...[]Condition) SecurityRule {
		return SecurityRule{Expression: Expression{Groups: groups}}
	}
	ipIn := func(values ...string) Condition {
		return Condition{Field: "ip.src", Operator: "in", Value: values}
	}
	cases := []struct {
		name  string
		rules []SecurityRule
		want  map[int64]int
	}{
		{"no rules", nil, map[int64]int{}},
		{"two rules share a list", []SecurityRule{
			rule([]Condition{ipIn("list:1")}),
			rule([]Condition{ipIn("list:1")}),
		}, map[int64]int{1: 2}},
		{"one rule names a list in two groups", []SecurityRule{
			rule([]Condition{ipIn("list:2")}, []Condition{ipIn("list:2")}),
		}, map[int64]int{2: 1}},
		{"one condition names a list twice", []SecurityRule{
			rule([]Condition{ipIn("list:3", "list:3")}),
		}, map[int64]int{3: 1}},
		{"plain values and bad references are not counted", []SecurityRule{
			rule([]Condition{ipIn("203.0.113.0/24", "list:x", "list:0", "LIST:4")}),
		}, map[int64]int{}},
		{"several lists across rules", []SecurityRule{
			rule([]Condition{ipIn("list:1", "198.51.100.7")}, []Condition{{Field: "http.user_agent", Operator: "in", Value: []string{"list:5"}}}),
			rule([]Condition{ipIn("list:5")}),
		}, map[int64]int{1: 1, 5: 2}},
	}
	for _, c := range cases {
		if got := ListUsage(c.rules); !maps.Equal(got, c.want) {
			t.Errorf("%s: ListUsage = %v, want %v", c.name, got, c.want)
		}
	}
}
