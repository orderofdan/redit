package main

import (
	"testing"
	"time"
)

func TestMessages(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		got  string
		want string
	}{
		{
			"usage",
			msgUsage,
			"Problem: unknown command or option. " +
				"Use go run ./internal/dev verify, verify --fast, setup, dist, dist all, dist GOOS/GOARCH, notes TAG, or wsl.",
		},
		{
			"no notes",
			msgNoNotes("v0.1.0"),
			"Problem: CHANGELOG.md has no notes under the heading [0.1.0] for v0.1.0. Add them, with the date, " +
				"then delete the tag with git push --delete origin v0.1.0 and git tag -d v0.1.0, and tag again.",
		},
		{
			"sums done",
			msgSumsDone,
			"OK: the dist folder holds SHA256SUMS for the six programs.",
		},
		{
			"dist done",
			msgDistDone,
			"OK: the dist folder holds redit-local, with redit for Linux, macOS and FreeBSD servers on x86_64 " +
				"and arm64 inside it.",
		},
		{
			"building tools", msgBuildingTools,
			"Building: the pinned tools, which takes a minute or two the first time.",
		},
		{"passed", msgPassed("formatting"), "OK: formatting."},
		{"failed", msgFailed("formatting"), "Problem: formatting failed."},
		{"skipped", msgSkipped("the coverage minimum"), "Skipped: the coverage minimum."},
		{
			"verify passed",
			msgVerifyPassed(10, 54*time.Second, false),
			"OK: verify passed, 10 checks in 54 seconds.",
		},
		{
			"verify passed fast",
			msgVerifyPassed(8, 20*time.Second, true),
			"OK: verify passed, 8 checks in 20 seconds, without the race detector, " +
				"dead code and vulnerability checks.",
		},
		{
			"verify stopped",
			msgVerifyStopped("formatting"),
			"Problem: verify stopped at formatting.",
		},
		{
			"no compiler",
			msgNoCompiler("gcc"),
			"the race detector needs a C compiler, and gcc was not found. " +
				"Install one, or run verify --fast.",
		},
		{
			"coverage low",
			msgCoverageLow("internal/core", 89.96, 90),
			"internal/core covers 89.9 percent of its statements; the minimum is 90 percent.",
		},
		{
			"no code yet",
			msgNoCodeYet("internal/core"),
			"the coverage minimum for internal/core, which has no code yet",
		},
		{
			"bad profile line",
			msgBadProfileLine("a.go 1"),
			"the coverage profile has a line verify cannot read: a.go 1",
		},
		{"dead func", msgDeadFunc("a/b.go", 12, "unused"), "a/b.go:12: unused is never used."},
		{
			"version mismatch",
			msgVersionMismatch("tools/go.mod", "toolchain", "go1.27.4", "go1.27.5"),
			"tools/go.mod says toolchain go1.27.4, but go.mod says toolchain go1.27.5.",
		},
		{
			"version missing in root",
			msgVersionMismatch("tools/go.mod", "toolchain", "go1.27.5", ""),
			"tools/go.mod says toolchain go1.27.5, but go.mod has no toolchain line.",
		},
		{"reading", errReading("a.txt", errBoom).Error(), "cannot read a.txt: exit status 1"},
		{"writing", errWriting("a.txt", errBoom).Error(), "cannot write a.txt: exit status 1"},
		{
			"tools in root",
			msgToolsInRoot([]string{"a", "b"}),
			"go.mod must not have tool dependencies, but it has a, b.",
		},
		{
			"wrong tools",
			msgWrongTools("tools/go.mod", nil, []string{"x"}),
			"tools/go.mod should pin x, but it pins nothing.",
		},
		{
			"unknown hook",
			msgUnknownHook,
			"Problem: unknown hook. The guard runs pre-tool, post-edit, session-start, stop, " +
				"pre-commit and pre-push.",
		},
		{
			"hooks denied",
			msgHooksDenied,
			"Blocked: this command skips git hooks or changes core.hooksPath. " +
				"Fix what the hook reports instead.",
		},
		{
			"backlog denied",
			msgBacklogDenied,
			"Blocked: change files in backlog/ only with scripts/backlog. " +
				"backlog/config.yml is the one file there that may be edited directly.",
		},
		{
			"tools missing",
			msgToolsMissing,
			"Problem: the pinned tools are not built, so this edit was not formatted or linted. " +
				"Run go run ./internal/dev setup.",
		},
		{
			"task not updated",
			msgTaskNotUpdated,
			"Problem: code changed in this session, but no Backlog.md task did. " +
				"Update the task you are working on with scripts/backlog (notes, criteria or status), " +
				"or create one, then stop.",
		},
		{"hooks enabled", msgHooksEnabled, "OK: git hooks enabled; core.hooksPath is .githooks."},
		{
			"session work",
			msgSessionWork,
			"Work in Backlog.md, changed only with scripts/backlog and --plain.",
		},
		{"in progress", msgInProgress, "In progress:"},
		{"ready", msgReady, "Ready to start:"},
		{"uncommitted", msgUncommitted, "Uncommitted changes:"},
		{"none", msgNone, "  none."},
		{
			"hook failed",
			msgHookFailed("stop", errBoom),
			"Problem: the guard's stop hook failed: exit status 1",
		},
		{"problem", msgProblem(errBoom), "Problem: exit status 1"},
		{
			"no baseline",
			msgNoBaseline(errBoom),
			"Problem: the session's starting point was not saved, so the stop hook counts " +
				"every uncommitted change: exit status 1",
		},
		{"format failed", msgFormatFailed("a.go"), "Problem: a.go could not be formatted."},
		{
			"lint found",
			msgLintFound("internal/dev"),
			"Problem: lint found issues in internal/dev after this edit. Fix them before going on.",
		},
		{"more lines", msgMoreLines(1), "And 1 more line."},
		{
			"secrets staged",
			msgSecretsStaged([]string{".env"}),
			"Problem: the commit stages files that may hold secrets: .env. " +
				"Unstage them with git restore --staged, and add them to .gitignore.",
		},
		{
			"no WSL",
			msgNoWSL,
			"Problem: the wsl command runs the tests in WSL, which only Windows has. " +
				"On Linux, run go test -race ./... directly.",
		},
		{
			"WSL missing",
			msgWSLMissing,
			"Problem: WSL is not installed. Install it with wsl --install, then run go run ./internal/dev wsl again.",
		},
		{
			"no toolchain",
			msgBadToolchain(""),
			"go.mod has no toolchain line, so the wsl command does not know which Go to fetch; " +
				"add one with go get toolchain@go1.27.5",
		},
		{
			"bad toolchain",
			msgBadToolchain("x"),
			"go.mod's toolchain line names x, which is not a Go release the wsl command can fetch",
		},
		{
			"testing in WSL",
			msgTestingInWSL("go1.27.5"),
			"Checking: the tests in WSL with go1.27.5, which takes a few minutes the first time.",
		},
		{
			"fuzzing",
			msgFuzzing("FuzzDecode", "internal/proto"),
			"Checking: FuzzDecode in internal/proto by fuzzing for 10 seconds.",
		},
		{
			"fuzz input elsewhere",
			msgFuzzInputElsewhere("x/../y"),
			"go test named a failing input outside the package's testdata/fuzz, x/../y, so it was not copied.",
		},
		{
			"fuzz input saved",
			msgFuzzInputSaved("a/testdata/fuzz/F/x"),
			"Saved: the failing input as a/testdata/fuzz/F/x. Commit it with the fix, so every test run tries it.",
		},
		{
			"verifying commit",
			msgVerifyingCommit("abc"),
			"Checking: commit abc with verify in a temporary worktree, which takes a few minutes.",
		},
		{
			"docs only",
			msgDocsOnly("abc"),
			"Skipped: verify and fuzzing of commit abc, which changes only docs/, backlog/, or Markdown outside internal/ and cmd/; CI skips it too.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if tt.got != tt.want {
				t.Errorf("got  %q\nwant %q", tt.got, tt.want)
			}
		})
	}
}

func TestSpeakDuration(t *testing.T) {
	t.Parallel()
	tests := []struct {
		d    time.Duration
		want string
	}{
		{0, "0 seconds"},
		{1400 * time.Millisecond, "1 second"},
		{59 * time.Second, "59 seconds"},
		{60 * time.Second, "1 minute"},
		{61 * time.Second, "1 minute 1 second"},
		{125 * time.Second, "2 minutes 5 seconds"},
		{180 * time.Second, "3 minutes"},
	}
	for _, tt := range tests {
		if got := speakDuration(tt.d); got != tt.want {
			t.Errorf("speakDuration(%v) = %q, want %q", tt.d, got, tt.want)
		}
	}
}

func TestSpeakPercent(t *testing.T) {
	t.Parallel()
	for p, want := range map[float64]string{
		90:      "90 percent",
		87.5:    "87.5 percent",
		99.9999: "99.9 percent",
		89.96:   "89.9 percent",
		33.333:  "33.3 percent",
	} {
		if got := speakPercent(p); got != want {
			t.Errorf("speakPercent(%v) = %q, want %q", p, got, want)
		}
	}
}
