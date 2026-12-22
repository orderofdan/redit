---
id: RD-15
title: Tell apart files with the same name in one session
status: Done
assignee: []
created_date: '2026-12-19T15:28:14Z'
updated_date: '2026-12-22T01:04:12Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Opened and the other lines name files by base name, so sudoedit /etc/a/x.conf /etc/b/x.conf would say 'x.conf and x.conf'. Add a core function that names such files by the shortest distinguishing part of their path, with tests, and use it in internal/output.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Files with the same base name in one session are named so they can be told apart.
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
Found already done on 2026-12-21: core.DisplayNames, added in RD-3.1 (commit 9500b74), names each file by its base name, or by its path as named when another file in the session has the same base name, so sudoedit /etc/a/x.conf /etc/b/x.conf says /etc/a/x.conf and /etc/b/x.conf; redit (remote/session.go) and redit-local (local/helper.go) both use it, and TestDisplayNames pins it. The draft predates that task. The draft's idea of the shortest distinguishing part of the path was not taken: the full path as named is what the user typed, and it reads unambiguously. No code changed, so the Definition of Done items about verify, docs, output, safety, review and the changelog have nothing new to check.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Already done by RD-3.1: files with the same base name are named by their paths. Nothing changed.
<!-- SECTION:FINAL_SUMMARY:END -->
