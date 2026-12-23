package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// Every line the dev program prints is built here, so the wording stays the same
// everywhere and tests can pin it. Lines start with a status word and are written
// to be heard with a screen reader. Errors are printed after a "Problem:" line,
// so they start in lower case, as Go errors do.

const msgUsage = "Problem: unknown command or option. " +
	"Use go run ./internal/dev verify, verify --fast, setup, dist, dist all, dist GOOS/GOARCH, notes TAG, or wsl."

// msgNoNotes says the changelog has no notes for the release tag names,
// which the release workflow finds once the tag is pushed, so it says how to
// tag again.
func msgNoNotes(tag string) string {
	return "Problem: CHANGELOG.md has no notes under the heading " + strings.TrimPrefix(
		versionHeading(tag),
		"## ",
	) +
		" for " + tag + ". Add them, with the date, then delete the tag with git push --delete origin " + tag +
		" and git tag -d " + tag + ", and tag again."
}

const msgSumsDone = "OK: the dist folder holds SHA256SUMS for the six programs."

const msgDistDone = "OK: the dist folder holds redit-local, with redit for Linux, macOS and FreeBSD servers on x86_64 and " +
	"arm64 inside it."

const msgNoWSL = "Problem: the wsl command runs the tests in WSL, which only Windows has. " +
	"On Linux, run go test -race ./... directly."

const msgWSLMissing = "Problem: WSL is not installed. Install it with wsl --install, " +
	"then run go run ./internal/dev wsl again."

const msgUnknownHook = "Problem: unknown hook. The guard runs pre-tool, post-edit, " +
	"session-start, stop, pre-commit and pre-push."

const msgHooksDenied = "Blocked: this command skips git hooks or changes core.hooksPath. " +
	"Fix what the hook reports instead."

const msgBacklogDenied = "Blocked: change files in backlog/ only with scripts/backlog. " +
	"backlog/config.yml is the one file there that may be edited directly."

const msgToolsMissing = "Problem: the pinned tools are not built, so this edit was not " +
	"formatted or linted. Run go run ./internal/dev setup."

const msgTaskNotUpdated = "Problem: code changed in this session, but no Backlog.md task did. " +
	"Update the task you are working on with scripts/backlog (notes, criteria or status), " +
	"or create one, then stop."

const msgHooksEnabled = "OK: git hooks enabled; core.hooksPath is .githooks."

const msgSessionWork = "Work in Backlog.md, changed only with scripts/backlog and --plain."

const (
	msgInProgress  = "In progress:"
	msgReady       = "Ready to start:"
	msgUncommitted = "Uncommitted changes:"
	msgNone        = "  none."
)

const msgBuildingTools = "Building: the pinned tools, which takes a minute or two the first time."

func msgPassed(check string) string {
	return "OK: " + check + "."
}

func msgFailed(check string) string {
	return "Problem: " + check + " failed."
}

func msgSkipped(what string) string {
	return "Skipped: " + what + "."
}

func msgVerifyPassed(checks int, took time.Duration, fast bool) string {
	line := fmt.Sprintf("OK: verify passed, %d checks in %s", checks, speakDuration(took))
	if fast {
		line += ", without the race detector, dead code and vulnerability checks"
	}
	return line + "."
}

func msgVerifyStopped(check string) string {
	return "Problem: verify stopped at " + check + "."
}

func msgVerifyCancelled(check string) string {
	return "Cancelled: verify stopped at " + check + "."
}

func msgNoCompiler(cc string) string {
	return "the race detector needs a C compiler, and " + cc + " was not found. " +
		"Install one, or run verify --fast."
}

func msgCoverageLow(pkg string, percent, minimum float64) string {
	return fmt.Sprintf("%s covers %s of its statements; the minimum is %s.",
		pkg, speakPercent(percent), speakPercent(minimum))
}

func msgNoCodeYet(pkg string) string {
	return "the coverage minimum for " + pkg + ", which has no code yet"
}

func msgBadProfileLine(line string) string {
	return "the coverage profile has a line verify cannot read: " + line
}

func msgDeadFunc(file string, line int, name string) string {
	return fmt.Sprintf("%s:%d: %s is never used.", file, line, name)
}

func msgVersionMismatch(modFile, field, got, want string) string {
	return fmt.Sprintf("%s %s, but go.mod %s.",
		modFile, sayVersion(field, got), sayVersion(field, want))
}

func sayVersion(field, value string) string {
	if value == "" {
		return "has no " + field + " line"
	}
	return "says " + field + " " + value
}

func msgToolsInRoot(tools []string) string {
	return "go.mod must not have tool dependencies, but it has " + strings.Join(tools, ", ") + "."
}

func msgWrongTools(modFile string, got, want []string) string {
	return fmt.Sprintf("%s should pin %s, but it pins %s.",
		modFile, speakList(want), speakList(got))
}

func msgHookFailed(hook string, err error) string {
	return "Problem: the guard's " + hook + " hook failed: " + err.Error()
}

func msgProblem(err error) string {
	return "Problem: " + err.Error()
}

func msgNoBaseline(err error) string {
	return "Problem: the session's starting point was not saved, so the stop hook " +
		"counts every uncommitted change: " + err.Error()
}

func msgFormatFailed(file string) string {
	return "Problem: " + file + " could not be formatted."
}

func msgLintFound(pkg string) string {
	return "Problem: lint found issues in " + pkg + " after this edit. Fix them before going on."
}

func msgMoreLines(n int) string {
	return "And " + plural(n, "more line") + "."
}

func msgSecretsStaged(files []string) string {
	return "Problem: the commit stages files that may hold secrets: " + speakList(files) +
		". Unstage them with git restore --staged, and add them to .gitignore."
}

func msgVerifyingCommit(commit string) string {
	return "Checking: commit " + commit + " with verify in a temporary worktree, " +
		"which takes a few minutes."
}

func msgDocsOnly(commit string) string {
	return msgSkipped("verify and fuzzing of commit " + commit +
		", which changes only docs/, backlog/, or Markdown outside internal/ and cmd/; CI skips it too")
}

func msgFuzzing(target, dir string) string {
	return "Checking: " + target + " in " + dir + " by fuzzing for " + speakDuration(
		fuzzDuration,
	) + "."
}

func msgFuzzInputElsewhere(file string) string {
	return "go test named a failing input outside the package's testdata/fuzz, " + file +
		", so it was not copied."
}

func msgFuzzInputSaved(file string) string {
	return "Saved: the failing input as " + file + ". Commit it with the fix, so every test run tries it."
}

func msgBadToolchain(toolchain string) string {
	if toolchain == "" {
		return "go.mod has no toolchain line, so the wsl command does not know which Go to fetch; " +
			"add one with go get toolchain@go1.27.5"
	}
	return "go.mod's toolchain line names " + toolchain + ", which is not a Go release the wsl command can fetch"
}

func msgTestingInWSL(version string) string {
	return "Checking: the tests in WSL with " + version + ", which takes a few minutes the first time."
}

func errReading(name string, err error) error {
	return fmt.Errorf("cannot read %s: %w", name, err)
}

func errWriting(name string, err error) error {
	return fmt.Errorf("cannot write %s: %w", name, err)
}

// speakDuration says a duration the way it reads best aloud: "45 seconds",
// "2 minutes 5 seconds".
func speakDuration(d time.Duration) string {
	secs := int(d.Round(time.Second) / time.Second)
	if secs < 60 {
		return plural(secs, "second")
	}
	minutes := plural(secs/60, "minute")
	if secs%60 == 0 {
		return minutes
	}
	return minutes + " " + plural(secs%60, "second")
}

func plural(n int, unit string) string {
	if n == 1 {
		return "1 " + unit
	}
	return strconv.Itoa(n) + " " + unit + "s"
}

// speakPercent writes 87.5 as "87.5 percent" and 90 as "90 percent". It rounds
// down, so a coverage of 89.96 never reads as the minimum of 90.
func speakPercent(p float64) string {
	floored := math.Floor(p*10) / 10
	return strings.TrimSuffix(strconv.FormatFloat(floored, 'f', 1, 64), ".0") + " percent"
}

func speakList(items []string) string {
	if len(items) == 0 {
		return "nothing"
	}
	return strings.Join(items, ", ")
}
