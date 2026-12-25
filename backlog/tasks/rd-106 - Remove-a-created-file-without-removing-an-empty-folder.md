---
id: RD-106
title: Remove a created file without removing an empty folder
status: Done
assignee:
  - '@claude'
created_date: '2026-12-25T04:56:53Z'
updated_date: '2026-12-25T09:35:03Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-104's review. os.Root.Remove tries unlinkat without flags and then with AT_REMOVEDIR, so an empty folder put at a created file's name between redit's look and its removal is removed too. Removing with unlinkat and no flags only, through the folder, would leave a folder alone.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Removing a file redit created, when its write fails or at R after a crash, never removes a folder put at its name between redit's look and the removal, on Linux, macOS and FreeBSD, and a test shows it.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [x] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [x] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add removeFile per OS: unlinkat with no flags on the folder os.Root opens as '.', on Linux, macOS and FreeBSD; os.Root.Remove elsewhere. 2. Use it in uncreate and removeIfSame, saying ErrNotMade or ErrReplaced when the removal fails because something else is at the name. 3. Test with beforeRemove putting an empty folder at the name. 4. Docs: SECURITY.md, DESIGN, safety.md, decision 0004, the research doc.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
uncreate and removeIfSame now remove through removeOnly, which calls removeFile: unlinkat with no flags on the folder os.Root's Open(".") gives, on Linux, macOS and FreeBSD (remove_unix.go), and os.Root's Remove elsewhere (remove_other.go, Windows, where redit only builds and tests). os.Root's Remove tried AT_REMOVEDIR after a failure, so it removed an empty folder put at the name. When the removal fails, removeOnly looks again: a name gone is as good as removed, anything not a regular file or not the file looked at is ErrNotMade or ErrReplaced. The first test run showed the folder taking the inode of the file uncreate had closed before removing, hence the regular-file check. TestRemoveLeavesAFolder puts an empty folder, or nothing, at the name between the look and the removal. Research (docs/research/file-calls-on-open-files.md): unlinkat with no flags refuses a directory on Linux, FreeBSD and macOS for root too; the one exception is a directory hard link on HFS+, whose one name goes while the folder stays. Reviewer findings fixed: a test for a name gone before the removal, the research doc's stale claim that os.Root gives out no folder descriptor and its date and sources, DRAFT-59's description, the DESIGN wording, uncreate's comment about the look after a failed removal, and clearer parameter names. The suggested shared helper for the test steps that put something at a name was left: the three differ in what they put and when. Docs updated: SECURITY.md, docs/DESIGN.md, .claude/rules/safety.md, decision 0004 (Update 2026-12-25), the research doc, CHANGELOG.md. A test as root was not run, since tests never run as root.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Removing a file redit created, after a failed write or at R after a crash, now uses unlinkat without AT_REMOVEDIR through the folder opened once, so a folder another program puts at the name meanwhile is never removed, and is reported as another file at the name. Nothing to try by hand; the race cannot be caused without a debugger.
<!-- SECTION:FINAL_SUMMARY:END -->
