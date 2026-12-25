---
id: RD-103
title: Restore a file's modification time through the open file
status: Done
assignee:
  - '@claude'
created_date: '2026-12-25T04:32:19Z'
updated_date: '2026-12-25T05:09:19Z'
labels: []
dependencies: []
ordinal: 115000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From an outside review (2026-12-24, finding 4). When redit puts an original back after a later file failed, it gives the file its modification time back with os.Chtimes on the path, the one step of the rollback that goes by name rather than through the open file; a path swapped meanwhile would get the time instead. Research how Linux, macOS and FreeBSD set a time on an open file, and use it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The rollback sets the modification time through the file it holds open, never by its path, on Linux, macOS and FreeBSD.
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
1. Research note docs/research/file-times-by-descriptor.md: Linux utimensat(fd, NULL), FreeBSD futimens, macOS futimes, with UTIME_OMIT where there is one; x/sys/unix has no Futimens, and its Linux Futimes goes through /proc.
2. internal/remote/times_linux.go, times_freebsd.go, times_darwin.go, times_other.go: setModified(f, t); restoreTime uses it on p.f.
3. Test: a file renamed away after opening and another put at its name; restoreTime sets the time of the open file and leaves the other.
4. Docs: safety.md and DESIGN where the rollback restores the time; CHANGELOG not needed (no visible change).
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
2026-12-25: Linux sets the time through the open file with the raw utimensat call and no path, FreeBSD with the raw futimens call, both with UTIME_OMIT for the access time and runtime.KeepAlive after the call; x/sys wraps neither. macOS: the review found that Go's only descriptor call there, futimes, keeps microseconds, while os.Chtimes kept nanoseconds and sudoedit and crontab compare nanoseconds, so an undone write would have them install the original over the real file. The owner chose (2026-12-25), after the trade-off was laid out, that macOS sets the time by name, to the nanosecond, only once the name still leads to the open file (Fstat against Lstat), over the open file to the microsecond. The research is in docs/research/file-calls-on-open-files.md, written under RD-104, not the file the plan named. Review (code-reviewer) also: the nolint comments moved above the calls, lint passes for Linux, FreeBSD, macOS and Windows; the test uses a time with nanoseconds, checks the access time is left, and pins per system whether a moved file gets the time (throughDescriptor); fakeFile no longer embeds *os.File but forwards Fd and Name to the real file under it; decision 0004 has an Update of its own; a changelog line. Docs updated: docs/DESIGN.md, .claude/rules/safety.md, SECURITY.md, docs/decisions/0004-editor-semantics-and-safe-writes.md, docs/research/file-calls-on-open-files.md, CHANGELOG.md. Not run on macOS or FreeBSD here; CI runs TestRestoreTimeByDescriptor on both.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
When redit puts an original back after a later file of the session failed, it now gives the file its modification time back through the open file on Linux and FreeBSD, to the nanosecond, so a file put at the name meanwhile keeps its own time; on macOS, as the owner chose, it sets it by name only once the name still leads to the open file, keeping nanoseconds so sudoedit and crontab still see the file unchanged. Nothing to try by hand beyond a failed multi-file write; CI runs the test on Linux, macOS and FreeBSD.
<!-- SECTION:FINAL_SUMMARY:END -->
