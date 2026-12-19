---
id: RD-1.3
title: 'Guard: Claude Code and git hooks'
status: To Do
assignee: []
created_date: '2026-12-19T01:54:46Z'
updated_date: '2026-12-19T02:57:58Z'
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
- [ ] #1 PreToolUse denies git commands that skip hooks or change core.hooksPath, and edits to backlog/ other than backlog/config.yml, and fails closed with onFailure block.
- [ ] #2 PostToolUse formats an edited Go file and reports remaining lint findings in its package to Claude.
- [ ] #3 Stop blocks when code changed in the session and no backlog task did, or when go build or go vet fails, and stops blocking when stop_hook_active is set.
- [ ] #4 SessionStart prints the tasks in progress, the tasks ready to start and uncommitted changes.
- [ ] #5 pre-commit checks format and lint of staged Go files and refuses secrets files; pre-push runs verify on the pushed commit in a separate worktree.
- [ ] #6 go run ./internal/dev setup enables core.hooksPath and builds the tools, and the hook scripts are committed executable with LF endings.
- [ ] #7 The hook commands work from Git Bash on Windows, which is checked by running each hook once in this PC's Claude Code session.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [ ] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [ ] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [ ] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [ ] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
From the RD-1.2 review: verify keeps its tools in .tools relative to the working folder, so a pre-push verify in a separate worktree would rebuild every tool there. Consider a tools folder found through git rev-parse --git-common-dir. Short fuzzing (go test -fuzz with -fuzztime 10s per target) belongs in the pre-push hook, once fuzz targets exist.
<!-- SECTION:NOTES:END -->
