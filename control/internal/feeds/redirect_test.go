package feeds

import (
	"net/http"
	"net/url"
	"testing"
)

func TestSameSet(t *testing.T) {
	cases := []struct {
		name string
		a, b []string
		want bool
	}{
		{"both empty", nil, nil, true},
		{"nil and empty", nil, []string{}, true},
		{"same order", []string{"a", "b"}, []string{"a", "b"}, true},
		{"other order", []string{"b", "a", "c"}, []string{"c", "a", "b"}, true},
		{"different length", []string{"a"}, []string{"a", "b"}, false},
		{"different member", []string{"a", "b"}, []string{"a", "c"}, false},
		{"duplicates count", []string{"a", "a", "b"}, []string{"a", "b", "b"}, false},
	}
	for _, c := range cases {
		if got := sameSet(c.a, c.b); got != c.want {
			t.Errorf("%s: sameSet(%v, %v) = %v, want %v", c.name, c.a, c.b, got, c.want)
		}
	}
	a, b := []string{"z", "a"}, []string{"a", "z"}
	sameSet(a, b)
	if a[0] != "z" || b[0] != "a" {
		t.Errorf("sameSet reordered its arguments: %v %v", a, b)
	}
}

func TestCheckRedirect(t *testing.T) {
	req := func(raw string) *http.Request {
		u, err := url.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		return &http.Request{URL: u}
	}
	via := func(n int) []*http.Request { return make([]*http.Request, n) }

	if err := checkRedirect(req("https://example.com/list.txt"), via(1)); err != nil {
		t.Errorf("a public https redirect was refused: %v", err)
	}
	if err := checkRedirect(req("https://example.com/list.txt"), via(4)); err != nil {
		t.Errorf("the 4th redirect was refused: %v", err)
	}
	if err := checkRedirect(req("https://example.com/list.txt"), via(5)); err == nil {
		t.Error("the 5th redirect was allowed")
	}
	for _, raw := range []string{
		"http://example.com/list.txt",  // downgrade to http
		"https://localhost/list.txt",   // loopback name
		"https://127.0.0.1/list.txt",   // loopback address
		"https://10.0.0.5/list.txt",    // private address
		"https://user:pw@example.com/", // credentials
	} {
		if err := checkRedirect(req(raw), via(1)); err == nil {
			t.Errorf("redirect to %s was allowed", raw)
		}
	}
}
