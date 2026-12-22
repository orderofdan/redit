package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// A release's notes are its section of the changelog, without the heading
// or the sections around it; a version with no section, or an empty one,
// has none.
func TestReleaseNotes(t *testing.T) {
	t.Parallel()
	changelog := "# Changelog\n\n## [Unreleased]\n\n### Added\n\n- Next.\n\n" +
		"## [0.2.0] - 2027-01-05\n\n## [0.1.0] - 2026-12-22\r\n\r\n### Added\r\n\r\n- First.\r\n\r\n" +
		"## [0.0.1]\n\n- Older.\n"
	notes, ok := releaseNotes(changelog, "v0.1.0")
	if want := "### Added\n\n- First."; !ok || notes != want {
		t.Errorf("v0.1.0: %q, %v; want %q", notes, ok, want)
	}
	if notes, ok := releaseNotes(changelog, "v0.0.1"); !ok || notes != "- Older." {
		t.Errorf("v0.0.1: %q, %v", notes, ok)
	}
	for _, tag := range []string{"v0.2.0", "v0.3.0", "v0.1"} {
		if _, ok := releaseNotes(changelog, tag); ok {
			t.Errorf("%s: notes found", tag)
		}
	}
}

// notes prints a release's notes alone on its output, which the workflow
// sends to the release, and its problems on the error output, which reaches
// the workflow's log.
func TestRunNotes(t *testing.T) {
	t.Parallel()
	changelog := filepath.Join(t.TempDir(), "CHANGELOG.md")
	if err := os.WriteFile(
		changelog,
		[]byte("## [0.1.0] - 2026-12-22\n\n- First.\n"),
		0o600,
	); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, changelog, out, errs string
		args                       []string
		ok                         bool
	}{
		{"found", changelog, "- First.\n", "", []string{"v0.1.0"}, true},
		{"missing", changelog, "", msgNoNotes("v0.2.0") + "\n", []string{"v0.2.0"}, false},
		{"no tag", changelog, "", msgUsage + "\n", nil, false},
		{"two tags", changelog, "", msgUsage + "\n", []string{"v0.1.0", "x"}, false},
	}
	for _, tt := range tests {
		var out, errs bytes.Buffer
		e := newEnv(nil, &out, &errs, &fakeRunner{})
		if ok := runNotes(
			tt.args,
			e,
			tt.changelog,
		); ok != tt.ok || out.String() != tt.out ||
			errs.String() != tt.errs {
			t.Errorf("%s: ok %v, out %q, errors %q", tt.name, ok, out.String(), errs.String())
		}
	}
	var out, errs bytes.Buffer
	if runNotes([]string{"v0.1.0"}, newEnv(nil, &out, &errs, &fakeRunner{}), changelog+".gone") ||
		out.Len() != 0 || !bytes.HasPrefix(errs.Bytes(), []byte(msgFailed("reading "+changelog+".gone")+"\n")) {
		t.Errorf("no changelog: out %q, errors %q", out.String(), errs.String())
	}
}
