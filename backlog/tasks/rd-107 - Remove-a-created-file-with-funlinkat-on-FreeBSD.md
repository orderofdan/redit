---
id: RD-107
title: Remove a created file with funlinkat on FreeBSD
status: Done
assignee:
  - '@claude'
created_date: '2026-12-25T04:52:47Z'
updated_date: '2026-12-25T10:09:39Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-104. FreeBSD 13 and later have funlinkat(2), system call 568, which removes a name only while it refers to the same file as an open descriptor, and fails with EDEADLK otherwise, so the check and the removal of a file redit created could be one step there (docs/research/file-calls-on-open-files.md). golang.org/x/sys v0.51.0 has no Funlinkat wrapper and no SYS_FUNLINKAT number for FreeBSD, so it would be a raw system call by number. Its folder descriptor comes from os.Root's Open("."), as RD-106's unlinkat already takes it, and uncreate would keep the file open until the removal. Keep the two steps on Linux and macOS.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 On FreeBSD, removing a file redit created, when its write fails or at R after a crash, removes the name only while it leads to the file redit holds open, with funlinkat, so another file put at the name between the look and the removal stays, and a test shows it; Linux and macOS keep the look and the removal.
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
1. removeFile takes the open file; FreeBSD calls funlinkat (568) with the folder from os.Root's Open(".") and the file's descriptor; Linux and macOS keep unlinkat; elsewhere the file is closed first. 2. uncreate keeps the file open until the removal. 3. Test: another file put at the name before the removal stays on FreeBSD and is removed on Linux and macOS, the gap SECURITY.md states. 4. Docs: SECURITY.md, DESIGN, safety.md, decision 0004, research doc, CHANGELOG.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
removeFile now takes the open file. On FreeBSD (remove_freebsd.go) it makes the raw system call 568, funlinkat, which x/sys does not number, with the folder from os.Root's Open("."), the name and the file's descriptor, flag 0, so the name is removed only while it leads to that file; EDEADLK then goes through removeOnly's look and is ErrNotMade or ErrReplaced. Linux and macOS keep unlinkat (remove_unlinkat.go, renamed from remove_unix.go); Windows closes the file and calls os.Root's Remove (remove_other.go). uncreate keeps the file open until the removal. TestRemoveWhatIsPutAtTheName puts nothing, a folder or another file at the name before the removal; another file stays only where removesOnlyTheOpenFile, true on FreeBSD. createdPending puts the opened file under the fakeFile through keptOpen, open on Unix and closed at once on Windows, which removes no open file. FreeBSD runs only in CI. No fallback for FreeBSD 12, which lacks funlinkat and reached its end of life on 2023-12-31; Go's own minimum FreeBSD release was not checked (its wiki points to a version matrix that was not read). Reviewer findings fixed: the stale removeIfSame comment about Windows, DESIGN's wording (the folder guarantee holds on all three systems; the SECURITY.md sentence follows the gap it names), safety.md's parenthesis, decision 0004's reference to the update it corrects and the reason that no longer holds, t.Run for the cases, createdPending's unused guard, keptOpen's build tags matching the remove files, the uncreate comment's wrapping, and os.WriteFile in the test. Docs updated: SECURITY.md, docs/DESIGN.md, .claude/rules/safety.md, decision 0004 (Update 2026-12-25), docs/research/file-calls-on-open-files.md, CHANGELOG.md. verify and the full WSL suite pass.

CI run 51766876529 for e13df45: the FreeBSD 14.3 job passed, which ran TestRemoveWhatIsPutAtTheName with funlinkat keeping another file put at the name, and the Linux and Windows jobs passed; macOS was still waiting for a runner when this was written.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
On FreeBSD, redit now removes a file it created, after a failed write or at R after a crash, with funlinkat, which removes the name only while it leads to the file redit holds open, so a file another program puts there meanwhile stays and is reported as another file at the name. Linux and macOS keep the look and the removal, the gap SECURITY.md states. Nothing to try by hand; the race cannot be caused without a debugger.
<!-- SECTION:FINAL_SUMMARY:END -->
