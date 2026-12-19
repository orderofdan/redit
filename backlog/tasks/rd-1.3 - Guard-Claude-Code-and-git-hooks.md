---
id: RD-1.3
title: 'Guard: Claude Code and git hooks'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T01:54:46Z'
updated_date: '2026-12-19T03:34:55Z'
labels:
  - tooling
milestone: m-0
dependencies: []
parent_task_id: RD-1
ordinal: 4000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Add the guard to internal/dev and wire it into .claude/settings.json and .githooks, as melospeak and vmkit do: block skipping hooks and direct edits to backlog/, format and lint after each edit, keep the build clean and the task updated at Stop, show the work at session start, and check commits and pushes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 PreToolUse denies git commands that skip hooks or change core.hooksPath, and edits to backlog/ other than backlog/config.yml, and fails closed with onFailure block.
- [x] #2 PostToolUse formats an edited Go file and reports remaining lint findings in its package to Claude.
- [x] #3 Stop blocks when code changed in the session and no backlog task did, or when go build or go vet fails, and stops blocking when stop_hook_active is set.
- [x] #4 SessionStart prints the tasks in progress, the tasks ready to start and uncommitted changes.
- [x] #5 pre-commit checks format and lint of staged Go files and refuses secrets files; pre-push runs verify on the pushed commit in a separate worktree.
- [x] #6 go run ./internal/dev setup enables core.hooksPath and builds the tools, and the hook scripts are committed executable with LF endings.
- [x] #7 The hook commands work from Git Bash on Windows, which is checked by running each hook once in this PC's Claude Code session.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add a guard command to the dev program with one subcommand per hook: pre-tool, post-edit, stop, session-start, pre-commit and pre-push, plus a setup command.
2. pre-tool: deny git commands that skip hooks or change core.hooksPath, and writes to backlog/ other than backlog/config.yml, from Edit, Write, NotebookEdit, Bash and PowerShell.
3. post-edit: format the edited Go file with golangci-lint fmt and lint its package; report findings to Claude.
4. session-start: record a baseline of changed files for the session, print tasks in progress, ready tasks and git status.
5. stop: compare with the baseline; block when code changed and no task did, or when go build or go vet fails; never block when stop_hook_active is set.
6. pre-commit and pre-push in .githooks; pre-push runs verify on each pushed commit in a temporary worktree.
7. Wire .claude/settings.json through a small sh wrapper that runs a built copy of the dev program, rebuilt at session start and stop.
8. Tests for each hook with the fake runner, a test that the hook scripts are LF and executable in the index, then run each hook once in this session.
9. Update CLAUDE.md, DESIGN, decision 0007, research notes and rules.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
From the RD-1.2 review: verify keeps its tools in .tools relative to the working folder, so a pre-push verify in a separate worktree would rebuild every tool there. Consider a tools folder found through git rev-parse --git-common-dir. Short fuzzing (go test -fuzz with -fuzztime 10s per target) belongs in the pre-push hook, once fuzz targets exist.

The guard is a guard subcommand of the dev program with one hook each: pre-tool, post-edit, session-start, stop, pre-commit and pre-push (guard.go, pretool.go, postedit.go, session.go, stop.go, githooks.go). Claude Code hooks answer with JSON on stdout and exit 0; git hooks refuse with exit 1; other failures exit 1 with the reason on stderr, so PreToolUse fails closed.

Surprise: Claude Code applied the new hooks section as soon as settings.json was saved. The wrapper then ran an old .tools/bin/dev.exe from a timing test, which had no guard command, so PreToolUse failed closed and blocked every Bash, Edit and Write call until the Stop hook rebuilt the copy. The wrapper .claude/hooks/guard now rebuilds the copy whenever a file in internal/dev is newer, keeps the last copy when the build fails, and blocks with a message only when there is no copy at all. It runs a built copy rather than go run so that a half-finished edit of the dev program cannot lock Claude out; go run costs 0.6 s and a fresh build 1.3 s, measured.

The RD-1.2 review asked whether pre-push should share the tools folder through git rev-parse --git-common-dir. Building the pinned tools into a fresh folder took 6 s with a warm build cache, so the worktree builds its own and no change to verify was needed. Short fuzzing is not in pre-push yet because there are no fuzz targets; it is added with the first one.

The PreToolUse checks read commands word by word with quoted text removed, so commit messages that mention --no-verify or core.hooksPath pass. Git Bash paths such as /c/src/redit/backlog are turned into Windows paths before comparing (path_windows.go). Pre-commit checks staged files as they are in the working folder, which differs only when part of a file was staged.

Tested: unit tests for every hook with the fake runner, including the stop hook's baseline cases, stop_hook_active, and the pre-push worktree; a test that the three hook scripts have LF endings and mode 100755 in git's index; a test that settings.json runs each hook through the wrapper and PreToolUse has onFailure block. verify passes. The Linux tests could not run in WSL because WSL has no Go installed, and installing it would be outside the repo; verify's Linux lint and builds pass, and CI in RD-1.4 runs the tests on Linux and macOS.

Run in this session (AC7): pre-tool ran live on every Bash, Edit and Write call and was run by hand on sample inputs (deny for --no-verify, a task edit and sed -i on a Git Bash path; allow for backlog/config.yml and reads); post-edit ran live and reported lint findings after edits; stop ran live at the end of a turn and by hand (no block on the real repo, 2.7 s); session-start ran by hand through the wrapper and printed the work. pre-commit runs on the commit of this task, and pre-push is run by hand with git's input for that commit, without pushing.

Docs updated: CLAUDE.md (setup, guard wording, Stop hook, two gotchas), README.md (setup), .claude/rules/backlog.md, docs/DESIGN.md (internal/dev), decision 0007 (dated update), docs/research/go-toolchain.md and docs/research/claude-code-setup.md (dated updates). CHANGELOG is not affected: nothing users of redit notice.

Review by the code-reviewer agent: 1 blocker, 3 bugs, 9 should-fix, 9 nice-to-have. Fixed: the baseline test now takes the old file's time from the fake clock instead of the real one, which would have failed from 2026-12-19 12:00 UTC; inBacklog treats backslashes as separators on every system, so the PowerShell case passes on Linux and macOS; quoted text and here-document bodies are blanked out before a command is split, so heredoc commit messages and task notes with a semicolon are no longer denied (with test cases); the wrapper exits 2 only for pre-tool and 1 for other hooks, so a guard that cannot run never holds a Stop; the pre-push messages name the commit by 7 characters; the backlog rule, the failure report (sayFailed), the block with output (blockWithOutput), the package pattern (pkgPattern) and the working folder (workingFolder) are each written once; the session start is in session.go and the baselines in baseline.go, with tests to match; tests pin a formatting refusal in pre-commit and a go build failure at Stop; the CLAUDE.md lockout advice now covers a guard that builds but fails (disableAllHooks in .claude/settings.local.json, checked in the Claude Code docs through a documentation agent and recorded in docs/research/claude-code-setup.md); decision 0007 and the research notes record the open CLAUDE_PROJECT_DIR question and the changed command form. Nice-to-haves done: one programName helper for git and writers, the hooksPath read check limited to git config, git commit -uno allowed, json.Marshal in the test input, staged files folded into fakeGit, .env.example and .env.sample allowed. Skipped on purpose: the wrapper's rebuild when several hooks run at once is accepted and noted in the wrapper's comment, because the worst case is one failed hook while the dev program is being edited. The uncommitted-changes list keeps git's short status codes before each name, because it goes into Claude's context and is not read by the owner. The plan's step 7 still says the copy is rebuilt at session start and stop; the notes above describe the change to rebuilding when a file is newer.

AC7, runs in this session: pre-tool ran live on every Bash, PowerShell, Edit and Write call, denied git commit --dry-run --no-verify from the PowerShell tool, and blocked every call once when the copy was stale (see above). post-edit ran live after edits and reported lint findings. stop ran live at the end of a turn and by hand through the wrapper. session-start ran by hand through the wrapper. pre-commit ran by hand on the staged change (passed, 5 s) and runs again on the commit. pre-push ran by hand with git's input for commit 57697f9: verify passed in a temporary worktree in 55 s and the worktree was removed; nothing was pushed.

Definition of Done item 5 does not apply: this task changes only the developer tooling, which writes no file of a redit user. Definition of Done item 7 does not apply: nothing a redit user sees changed, so CHANGELOG.md is unchanged. Item 4 applies to the dev program's messages, which start with a status word and are pinned in messages_test.go. The parent RD-1 stays open because RD-1.4 is still to do.

Correction: the commit a0d92cf was made before core.hooksPath was set in this clone, so git did not run pre-commit on it; the by-hand run before it was the check. go run ./internal/dev setup then enabled the hooks, and git hook run pre-commit passed through git.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The dev program has a guard command behind Claude Code's hooks and git's hooks. PreToolUse denies skipping git hooks, changing core.hooksPath and writing to backlog/ directly, and fails closed. PostToolUse formats an edited Go file and reports lint findings in its package. SessionStart records a baseline and shows tasks in progress, ready tasks and uncommitted changes. Stop blocks when code changed without a task update, or when go build or go vet fails, and never when stop_hook_active is set. The pre-commit hook checks format and lint of staged Go files and refuses secrets files; pre-push runs verify on each pushed commit in a temporary worktree. go run ./internal/dev setup enables core.hooksPath and builds the tools. To try it on another clone: run go run ./internal/dev setup, make a commit, and start Claude Code in the folder to see the work listed. Still to test by the owner: the hooks on a Mac and on Linux outside WSL, and the dev program's tests on Linux, which CI in RD-1.4 will run.
<!-- SECTION:FINAL_SUMMARY:END -->
