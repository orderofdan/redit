---
id: RD-89
title: Hold the opening place until a session's files are on disk
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T15:01:09Z'
updated_date: '2026-12-24T19:18:48Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the fifth outside review (memory). receiveOpen (helper.go) frees one of the maxOpening places as soon as the open message is read, while the decoded files, up to 40 MiB, stay in memory until open writes them into the session's folder. The interval is short and nothing waits in it, so memory stays near maxOpening times 40 MiB, but holding the place until the files are written would make that a bound rather than an observation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 An open message's place is held until the session has written its files into its folder, and given back on every path that ends sooner, tested.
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

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
receiveOpen returns a release (sync.OnceFunc, a no-op when the message took no place); greet returns a greeting with the connection, the message and that release, and releases on each of its own failure paths; serve releases a stop message's place before handling the stop, defers the release as a last resort, and passes it to session, which calls it right after open has written the files into the session's folder. Starting the editor does not wait, so a place is held only while the files are written. Tests: TestGreetGivesPlacesBack (a cut message frees its place, a whole one holds it until released, once), TestOpeningPlaceGoesOnceWritten (nine sessions with large files open while the first eight run; it fails with the release removed, checked by hand). Docs: DESIGN.md (the opening limit), PROTOCOL.md (opening-full), SECURITY.md (the limit's wording), serving.go's comments; no changelog line, as nothing a user does changes. Review: the serve-level test, the stop's release and the stale comments and docs were fixed. verify --fast passed on Windows.

DoD 7 (changelog) does not apply: nothing a user does or sees changes.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local holds each large session's files against its limit of eight until they are written to disk, so the memory a misbehaving server can make it use is bounded rather than only small in practice.
<!-- SECTION:FINAL_SUMMARY:END -->
