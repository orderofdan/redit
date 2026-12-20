package local

import (
	"slices"
	"testing"
)

// A rule's program is the first that is a file of the paths the system lists
// for its file name, then of its usual places; when none is, its first usual
// place, and not found.
func TestRuleFind(t *testing.T) {
	t.Parallel()
	r := EditorRule{exe: "ed.exe", places: []string{"/usual/ed", "/other/ed"}}
	tests := []struct {
		name   string
		listed []string
		files  []string
		want   string
		found  bool
	}{
		{"listed", []string{"/listed/ed"}, []string{"/listed/ed", "/usual/ed"}, "/listed/ed", true},
		{"listed but gone", []string{"/listed/ed"}, []string{"/other/ed"}, "/other/ed", true},
		{"the usual place", nil, []string{"/usual/ed"}, "/usual/ed", true},
		{"not installed", []string{"/listed/ed"}, nil, "/usual/ed", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			listed := func(exe string) []string {
				if exe != "ed.exe" {
					t.Errorf("looked up %q", exe)
				}
				return tt.listed
			}
			isFile := func(path string) bool { return slices.Contains(tt.files, path) }
			if got, found := r.find(listed, isFile); got != tt.want || found != tt.found {
				t.Errorf("got %q, %v; want %q, %v", got, found, tt.want, tt.found)
			}
		})
	}
}

// Only the rules whose program is found are listed, in their order, each
// with its program as found.
func TestInstalled(t *testing.T) {
	t.Parallel()
	all := []EditorRule{
		{Name: "a", exe: "a.exe", places: []string{"/usual/a"}},
		{Name: "b", exe: "b.exe", places: []string{"/usual/b"}},
		{Name: "c", places: []string{"/usual/c"}},
	}
	listed := func(exe string) []string {
		if exe == "a.exe" {
			return []string{"/listed/a"}
		}
		return nil
	}
	files := []string{"/listed/a", "/usual/c"}
	got := installedRules(
		all,
		listed,
		func(path string) bool { return slices.Contains(files, path) },
	)
	if len(got) != 2 || got[0].Name != "a" || got[0].Program != "/listed/a" || got[1].Name != "c" ||
		got[1].Program != "/usual/c" {
		t.Errorf("found %+v", got)
	}
}

// AtLine adds the rule's line option, with the number attached, after its
// arguments, without changing the rule it came from; a rule without one, or
// no line, is left as it is.
func TestAtLine(t *testing.T) {
	t.Parallel()
	rule := EditorRule{Args: []string{"-multiInst"}, lineArg: "-n"}
	if got := rule.AtLine(42).Args; !slices.Equal(got, []string{"-multiInst", "-n42"}) {
		t.Errorf("at line 42: %q", got)
	}
	if !slices.Equal(rule.Args, []string{"-multiInst"}) {
		t.Errorf("the rule itself changed: %q", rule.Args)
	}
	if got := rule.AtLine(0).Args; !slices.Equal(got, rule.Args) {
		t.Errorf("no line: %q", got)
	}
	if got := (EditorRule{Args: []string{"-x"}}).AtLine(
		42,
	).Args; !slices.Equal(
		got,
		[]string{"-x"},
	) {
		t.Errorf("a rule without a line option: %q", got)
	}
}
