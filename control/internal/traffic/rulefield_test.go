package traffic

import "testing"

func TestParseRule(t *testing.T) {
	for _, tc := range []struct {
		in     string
		id     int64
		action string
		ok     bool
	}{
		{"12:block", 12, "block", true},
		{"7:challenge_pass", 7, "challenge_pass", true},
		{":block", 0, "", false},
		{"0:block", 0, "", false},
		{"-1:block", 0, "", false},
		{"abc:block", 0, "", false},
		{"ua:challenge", 0, "", false},
		{"login:failed", 0, "", false},
		{"12", 0, "", false}, // no colon
		{"", 0, "", false},
	} {
		id, action, ok := parseRule(tc.in)
		if id != tc.id || action != tc.action || ok != tc.ok {
			t.Errorf("parseRule(%q) = (%d, %q, %v), want (%d, %q, %v)",
				tc.in, id, action, ok, tc.id, tc.action, tc.ok)
		}
	}
}

func TestRuleAction(t *testing.T) {
	for _, tc := range []struct {
		in     string
		action string
		ok     bool
	}{
		{"ua:challenge", "challenge", true},
		{"ua:challenge_pass", "challenge_pass", true},
		{"ua:challenge_fail", "challenge_fail", true},
		{"5:challenge", "challenge", true},
		{"5:allow", "allow", true},
		{"ua:", "", false}, // under-attack prefix with no action
		{"login:failed", "", false},
		{"x:block", "", false},
		{"0:block", "", false},
		{"", "", false},
	} {
		action, ok := ruleAction(tc.in)
		if action != tc.action || ok != tc.ok {
			t.Errorf("ruleAction(%q) = (%q, %v), want (%q, %v)", tc.in, action, ok, tc.action, tc.ok)
		}
	}
}

func TestLoginKind(t *testing.T) {
	for in, want := range map[string]string{
		"login:required":  "login_required",
		"login:succeeded": "login_succeeded",
		"login:failed":    "login_failed",
		"login:limited":   "login_limited",
		"login:totp":      "login_totp",
		"login:enroll":    "login_enroll",
	} {
		if got, ok := loginKind(in); !ok || got != want {
			t.Errorf("loginKind(%q) = (%q, %v), want (%q, true)", in, got, ok, want)
		}
	}
	// Every outcome in the table is reachable through the log field.
	for outcome, want := range loginKinds {
		if got, ok := loginKind(LoginRule + ":" + outcome); !ok || got != want {
			t.Errorf("loginKind(%q) = (%q, %v), want (%q, true)", LoginRule+":"+outcome, got, ok, want)
		}
	}
	for _, in := range []string{
		"login:other",
		"login:",
		"login",
		"5:block",
		"ua:challenge",
		"Login:failed", // the prefix is case-sensitive
		"",
	} {
		if got, ok := loginKind(in); ok || got != "" {
			t.Errorf("loginKind(%q) = (%q, %v), want (\"\", false)", in, got, ok)
		}
	}
}
