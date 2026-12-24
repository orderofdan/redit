---
id: RD-63
title: Apply on close only when the editor exits normally
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T00:22:48Z'
updated_date: '2026-12-24T02:15:09Z'
labels: []
dependencies: []
ordinal: 88000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the outside review of 2026-12-23 (finding 4.1), checked against the code. collect in internal/local/helper.go closes the session's closed channel for any exit of an editor that waits, after the hand-on time, whatever its exit status, and redit then applies with no question. A user who saves partway, then kills a hung editor meaning to abort, has the half-finished file written to the server. Send closed only when every editor process exits with status 0; otherwise leave the question in the SSH terminal, so the user presses Enter or C, and log that the editor ended with a problem. Check what VS Code's launcher returns when the editor dies.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 An editor that waits and exits with a status other than 0 after the hand-on time does not apply; the SSH terminal's question stays, tested with the fake editor.
- [x] #2 Decision 0005, DESIGN.md, SETTINGS.md and the changelog say closing applies only when the editor exits normally.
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
collect sends how a waiting editor ended, after the hand-on time, on a buffered channel; tellClosed sends closed for a clean exit, and for an exit status other than 0 says HelperEditorFailed only while redit still asks. Test with a fake editor that exits 1.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
collect takes the editor rule and the names; for an editor that waits and ran past the hand-on time, an error from wait (any process's exit status other than 0, joined by errors.Join) makes the helper say output.HelperEditorFailed, as a problem, so it is a notification by default, and redit is not told closed, so the question stays; a clean exit sends closed as before. Tests: TestHelperClosed's crashed case (the fake editor, with REDIT_FAKE_EDITOR_FAILS, exits 1 after the hand-on time: no closed, the problem line, then the content on fetch), output's pinned line with two joined errors. Not tested and noted in decision 0005: Visual Studio Code's waited process is its command-line part, whose exit status after a crash of the editor is unknown. Docs: DESIGN.md step 4, SETTINGS.md editor_waits, decision 0005 Update 2026-12-23, CHANGELOG.md. Manual check for the owner: open a file with Notepad++ through redit, save a change, end Notepad++ from Task Manager, and listen for the Problem line; the SSH terminal should still ask, and C should leave the file unchanged.

Review: two bugs and three should-fixes, applied. The bug: collect said the failure line even when no question was waiting, after done or after a failed open; collect now only sends how the editor ended on a buffered channel, and tellClosed, a helper method, sends closed for a clean exit or says the line for a failure only while answered is not closed, so a session that ended says nothing (TestHelperNoClosedAfterDone now uses a failing editor and checks nothing is said). The other bug was wording: End task on a responsive editor closes it normally and applies, so the docs say crashed or forced to quit, and that End task on a responsive editor applies. HelperEditorFailed takes an exit status: 1 to 255 is said as the number, anything else, such as a Windows crash's ten-digit code or a signal, as ending unexpectedly; editorStatus picks the first ExitError's code, so output no longer unpacks errors.Join. PROTOCOL.md's closed says each process exits with 0. local-editors.md has an Update with the git evidence that waiting editors exit 0 on a normal close and what is unverified. A failing editor within the hand-on time says nothing (TestHelperClosed's failed-while-handing-on case). Docs now: DESIGN.md, SETTINGS.md, PROTOCOL.md, decision 0005 Update, docs/research/local-editors.md, CHANGELOG.md. Manual check for the owner, on Windows with Notepad++: (1) open a scratch file through redit, save a change, close Notepad++ normally: it applies at once; (2) again, but use End task on the Processes tab while it responds: expected to apply, as a normal close; (3) again, but End task on the Details tab: listen for 'Problem: Notepad++ ended with exit status 1, so closing it did not apply ...', the SSH terminal still asks, and C leaves the file unchanged.

Second review: no bugs; applied: End task on a responsive editor is marked as expected, not checked, in DESIGN.md and decision 0005 until the owner's check; TestCollect calls collect directly, so a failure within the hand-on time, or from an editor that does not wait, provably passes on nothing; HelperEditorFailed names the server, as HelperOpened does, and says 'so redit-local did not apply' rather than 'closing it'; the output test pins the statuses 1, 255, 0, 256, -1 and Windows' access violation as ExitCode gives it on 64 bits. Left as recorded: in a narrow window after the user pressed Enter, while redit is writing, a crash can still bring the line that says to press Enter; nothing is written wrongly.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
An editor that waits, such as Notepad++ or classic Notepad, now applies on close only when it exits normally. One that crashes or is forced to quit applies nothing on its own: redit-local says it ended with that exit status, and Enter or C in the SSH terminal decides. Tested with a fake editor; the owner can check with Notepad++: a normal close applies, End task on the Details tab gives the Problem line and C leaves the file unchanged, and End task on the Processes tab is expected to apply.
<!-- SECTION:FINAL_SUMMARY:END -->
