package local

import (
	"slices"
	"strings"
	"testing"
)

// The built-in rules are the commands docs/research/local-editors.md names.
func TestRulesOnWindows(t *testing.T) {
	notepad := Rule("notepad")
	if notepad == nil {
		t.Fatal("no notepad rule")
	}
	if !strings.HasSuffix(strings.ToLower(notepad.Program), `\system32\notepad.exe`) {
		t.Errorf("notepad's program: %s", notepad.Program)
	}
	if len(notepad.Args) > 0 || notepad.Display != "Notepad" {
		t.Errorf("notepad: %+v", notepad)
	}
	npp := Rule("notepad++")
	if npp == nil {
		t.Fatal("no notepad++ rule")
	}
	if !strings.HasSuffix(npp.Program, `\Notepad++\notepad++.exe`) ||
		npp.Display != "Notepad++" {
		t.Errorf("notepad++: %+v", npp)
	}
	if want := []string{"-multiInst", "-nosession", "-notabbar"}; !slices.Equal(npp.Args, want) {
		t.Errorf("notepad++'s arguments: %q", npp.Args)
	}
	if names := RuleNames(); !slices.Equal(names, []string{"notepad", "notepad++"}) {
		t.Errorf("rule names %q", names)
	}
	if Rule("vi") != nil {
		t.Error("a rule that does not exist was found")
	}
	if defaultEditor != "notepad" {
		t.Errorf("the default editor is %q", defaultEditor)
	}
	t.Setenv("SystemRoot", `D:\Win`)
	if got := Rule("notepad").Program; got != `D:\Win\System32\notepad.exe` {
		t.Errorf("notepad with SystemRoot set: %q", got)
	}
}
