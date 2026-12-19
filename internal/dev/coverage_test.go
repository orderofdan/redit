package main

import (
	"slices"
	"strings"
	"testing"
)

const corePkg = modulePath + "/internal/core"

func TestPackageCoverageMergesRepeatedBlocks(t *testing.T) {
	t.Parallel()
	// With -coverpkg each test binary lists every block; a block ran if any ran it.
	profile := "mode: atomic\n" +
		corePkg + "/a.go:1.1,2.2 3 0\n" +
		corePkg + "/a.go:3.1,4.2 1 0\n" +
		corePkg + "/a.go:1.1,2.2 3 5\n" +
		modulePath + "/internal/dev/b.go:1.1,2.2 2 1\n"
	got, err := packageCoverage(profile)
	if err != nil {
		t.Fatal(err)
	}
	if core := got[corePkg]; core != (statements{total: 4, covered: 3}) {
		t.Errorf("core %+v, want 4 statements with 3 covered", core)
	}
	if dev := got[modulePath+"/internal/dev"]; dev != (statements{total: 2, covered: 2}) {
		t.Errorf("dev %+v", dev)
	}
}

func TestPackageCoverageRefusesBadLines(t *testing.T) {
	t.Parallel()
	for _, line := range []string{"a.go:1.1,2.2 3", "a.go:1.1,2.2 x 1", "a.go:1.1,2.2 3 y"} {
		if _, err := packageCoverage("mode: set\n" + line); err == nil {
			t.Errorf("accepted %q", line)
		}
	}
}

func TestStatementsPercent(t *testing.T) {
	t.Parallel()
	if got := (statements{}).percent(); got != 100 {
		t.Errorf("no statements: %v percent, want 100", got)
	}
	if got := (statements{total: 8, covered: 7}).percent(); got != 87.5 {
		t.Errorf("got %v, want 87.5", got)
	}
}

func TestCheckCoverage(t *testing.T) {
	t.Run("below the minimum", func(t *testing.T) {
		newWorkspace(t)
		writeFile(
			t,
			coverProfile,
			"mode: atomic\n"+corePkg+"/a.go:1.1,2.2 7 1\n"+corePkg+"/a.go:3.1,4.2 1 0\n",
		)
		e, buf := testEnv(&fakeRunner{})
		err := checkCoverage(t.Context(), e)
		if err == nil ||
			err.Error() != "internal/core covers 87.5 percent of its statements; the minimum is 90 percent." {
			t.Errorf("error %v", err)
		}
		want := []string{"Skipped: the coverage minimum for internal/proto, which has no code yet."}
		if got := outputLines(buf); !slices.Equal(got, want) {
			t.Errorf("output %q", got)
		}
	})
	t.Run("at the minimum", func(t *testing.T) {
		newWorkspace(t)
		writeFile(
			t,
			coverProfile,
			"mode: atomic\n"+corePkg+"/a.go:1.1,2.2 9 1\n"+corePkg+"/a.go:3.1,4.2 1 0\n",
		)
		e, _ := testEnv(&fakeRunner{})
		if err := checkCoverage(t.Context(), e); err != nil {
			t.Error(err)
		}
	})
	t.Run("no profile", func(t *testing.T) {
		t.Chdir(t.TempDir())
		e, _ := testEnv(&fakeRunner{})
		err := checkCoverage(t.Context(), e)
		if err == nil || !strings.HasPrefix(err.Error(), "cannot read .tools/cover.out: ") {
			t.Errorf("error %v", err)
		}
	})
	t.Run("bad profile", func(t *testing.T) {
		newWorkspace(t)
		writeFile(t, coverProfile, "mode: atomic\nbroken\n")
		e, _ := testEnv(&fakeRunner{})
		err := checkCoverage(t.Context(), e)
		if err == nil || err.Error() != msgBadProfileLine("broken") {
			t.Errorf("error %v", err)
		}
	})
}
