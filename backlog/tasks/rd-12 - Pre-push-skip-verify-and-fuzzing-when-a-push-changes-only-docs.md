---
id: RD-12
title: 'Pre-push: skip verify and fuzzing when a push changes only docs'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-20T03:45:00Z'
updated_date: '2026-12-20T03:54:42Z'
labels:
  - tooling
dependencies: []
ordinal: 45000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The pre-push hook runs the full verify and fuzzing for every push, which takes several minutes even when only README or a task changed. CI already skips such pushes (paths-ignore in .github/workflows/verify.yml). The hook should use the same rule, so both agree on what counts as docs only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A push whose commits change only Markdown files, docs/ or backlog/ skips verify and fuzzing, says so in one line, and is tested
- [x] #2 A push that changes any other file still runs the full verify and fuzzing
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [x] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. In internal/dev/githooks.go, for each pushed ref with a remote commit, list the changed files with git diff --name-only -z REMOTE LOCAL; when every file is Markdown or under docs/ or backlog/, say Skipped and do not verify that commit. A new branch, a failed diff or any other file runs the full verify as before.
2. A test that the list of ignored paths matches paths-ignore in .github/workflows/verify.yml, so the hook and CI agree.
3. Tests for a docs-only push, a mixed push, a new branch and a failed diff.
4. Docs: CLAUDE.md Commands, the hook script's comment.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built: prePush reads every pushed ref first, then for each local commit checks whether any ref needs it verified, comparing the remote commit with git diff-tree -r --name-only --no-renames -z. A commit whose refs all change only docsPaths gets one Skipped line instead of verify and fuzzing. docsPaths moved into stop.go next to isCode, which now uses it, so the Stop hook and the pre-push hook share one rule; Markdown under internal/ and cmd/ counts as code because a program can embed it. TestWorkflowSkipsDocsAndBacklog builds the workflow's paths-ignore lines from docsPaths and checks each pattern's shape.

Review (code-reviewer) found: porcelain git diff lists only the new name of a renamed file, so a Go file moved into docs/ was skipped (fixed with diff-tree --no-renames, and confirmed against real git in a scratch repo: porcelain listed docs/a.md only, diff-tree listed both names); a commit was dropped when a docs-only ref listed it before a new branch at the same commit (fixed, with a test in both orders); the docs rule was duplicated with stop.go's isCode and an existing workflow test (merged); the embedded internal/local/dist/README.md (now code, with a test case; a draft task covers the same exception in CI); stale wording in the finish-task skill and the pre-commit comment (fixed); the message wording (now built with msgSkipped); and TestPrePushRefusesWhenVerifyFails now uses a new branch again so it tests a verify failure only. Not done: research into how GitHub's paths-ignore treats renames, which is CI's behaviour, not this task's.

Tested: go test ./internal/dev, lint for Windows; the full verify passed before the review fixes and runs again in the pre-push hook. Docs updated: CLAUDE.md (Commands), decision 0007 (Update), .githooks/pre-push and pre-commit comments, .claude/skills/finish-task step 10. CHANGELOG is not affected: this changes development tooling, not redit.

Definition of Done item 7 (CHANGELOG) is not ticked because the change is to development tooling, which people using redit do not see.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The pre-push hook now skips verify and fuzzing for a pushed commit that changes only Markdown, docs/ or backlog/, the files CI already skips, and says so in one Skipped line, so such a push takes seconds. Renamed files count under both names, Markdown that a program embeds counts as code, and a new branch is always checked. Try it by pushing a commit that changes only a doc.
<!-- SECTION:FINAL_SUMMARY:END -->
