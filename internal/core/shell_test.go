package core

import "testing"

func TestShellQuote(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"/usr/local/bin/redit-local": "/usr/local/bin/redit-local",
		"/Users/u/My Tools/redit":    "'/Users/u/My Tools/redit'",
		"/etc/it's":                  `'/etc/it'\''s'`,
		"":                           "''",
	} {
		if got := ShellQuote(in); got != want {
			t.Errorf("ShellQuote(%q) = %q, want %q", in, got, want)
		}
	}
}
