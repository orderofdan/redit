---
id: RD-4.1
title: 'Wait mode: closing the editor applies'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-21T01:43:11Z'
updated_date: '2026-12-21T03:12:06Z'
labels:
  - local
dependencies: []
parent_task_id: RD-4
ordinal: 55000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
For editors whose process stays until their window closes (classic Notepad, Notepad++ with -multiInst), the helper tells redit when the editor closed, and redit takes that as Enter, while C still cancels (decision 0005). An editor that hands the file to another process and exits at once must not count as closed. Protocol version 2 adds the message.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 With an editor that waits, closing its window applies as Enter does; nothing changed ends the session as unchanged without asking again.
- [x] #2 An editor that exits at once, as the Store Notepad's launcher does, does not count as closed, and the prompt stays.
- [x] #3 The protocol's version is 2, with the new message documented and tested; a redit and a helper of different versions say so, as before.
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
1. proto: version 2 with new proof labels; a closed message from the helper, with no fields.
2. helper: rules say whether the editor waits (classic Notepad, Notepad++ with -multiInst); opened says waits; when all of a session's editors have exited, and not within a few seconds of starting, which means they handed the file on, the helper sends closed once; sends are serialised.
3. redit: one reader for the session's messages, so closed can arrive while redit waits for a key; exchange waits on it with a timer; the prompt takes closed as Enter (core.Closed); nothing changed then ends as unchanged without asking again.
4. Tests: proto, helper (closed sent, not for a quick exit, not after done), session (closed applies, closed with nothing changed, C still cancels), e2e if possible.
5. Docs: PROTOCOL, DESIGN, decision 0005 Update, SETTINGS (which rules wait), CHANGELOG.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
2026-12-20, built. proto: version 2, the proof labels redit/2, and closed, a helper message with no fields (the version tests now use 3 as the other version; testutil.AnswerOtherVersion). helper: EditorRule.waits for classic Notepad and Notepad++ (-multiInst keeps its own process), and Settings.EditorWaits, the new setting editor_waits, which goes only with editor_command (SettingsWaitsWithoutCommand otherwise) and is dropped with it; opened carries Waits; collect closes the session's closed channel when all its editors exited, unless within handedOn (3 s) of starting, which is a launcher handing the files on, such as the Store Notepad's; tellClosed sends closed once unless redit's done came first; a sender serialises the session's sends. redit: the session reads the helper's next message while it asks (listen), when the editor waits and has not closed, clearing the read deadline for the question; AskUntilClosed ends the question with core.Closed when that message is closed; a message read that way that is not closed becomes the next exchange's reply (receive), under the deadline the exchange sets; a closed coming at any other time is noted and passed over; apply(closed) ends a session whose editor closed with nothing changed as unchanged at once. Tests: proto (closed round-trips, refuses fields), TestHelperClosed (closed sent after a waiting editor exits; not for one handed on), TestEditWaitMode (closing applies; nothing changed ends unchanged without asking to save; C still cancels; the terminal is restored), TestEditClosedAfterEnter (closed before the content is passed over), settings and messages for editor_waits, the rules' waits; the end-to-end test now marks its fake editor as waiting: a case where it stays four seconds (REDIT_FAKE_EDITOR_STAYS) and exits applies without a key through sshd, and the other cases, where it exits at once, keep the prompt. The session tests ran four times under the race detector. Not tested: a real Notepad++ or Notepad window closing (no window is opened in tests); the owner can check it by closing Notepad++ after an edit and hearing Saved. Docs: PROTOCOL (version 2, closed, the labels), DESIGN, decision 0005 Update 2026-12-20, SETTINGS (editor_waits, which rules wait), CHANGELOG (update both together).

Review fixed. Bugs: a C typed as the editor closed could lose to the close in the prompt's select; the reader's result now says whether a key gave it, and a keyed Cancel wins (reasoned; the race cannot be lined up in a test). The notepad rule waited on every PC; it now reads the Image File Execution Options key of notepad.exe and does not wait where AppExecutionAliasRedirect sends the path to the Store Notepad (storeNotepad; this PC has no such key, so TestStoreNotepad covers the missing key, and the Store case is a manual check), with the three seconds as a second guard. A close that arrived during the fetch after Enter was not counted, so nothing changed still asked whether the user saved; apply now reads s.closed, which receive sets. Ask and AskUntilClosed are one Ask with an optional closed channel. Should-fix: a lost connection during the question ends it at once (wake closes on an error too; TestEditHelperStopsDuringQuestion); the Opened line says 'Close the editor or press Enter to apply, or C to cancel.' when the editor's close applies (owner, 2026-12-20); stale comments in helper.go, rules.go, settings.go and DESIGN; README says closing applies and that M3 is under way; CLAUDE.md status; docs/research/local-editors.md Update 2026-12-20 (the two guards). Tests added: TestAskClosed (Closed, the terminal restored, a later line left), TestEditClosedAfterEnter with nothing changed and with a close after the question whether the user saved, TestHelperNoClosedAfterDone, SaveEditor dropping editor_waits, the new Opened wording; the fake helper's close goroutine ends with its connection; the save question is checked through output.NothingChanged. Live on the owner's server: with a fake editor that stays four seconds and editor_waits, redit said 'Opened a.conf in fake. Close the editor or press Enter to apply, or C to cancel.' and 'Saved a.conf.' four seconds later without a key. Manual checks left for the owner: close classic Notepad and Notepad++ after an edit (Saved) and without one (Unchanged); on a PC with the Store Notepad, the prompt stays.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Closing Notepad++ or classic Notepad now applies, as Enter does, and the line that says the file opened says so; with nothing changed the session ends unchanged without asking whether you saved; C still cancels while the editor is open. editor_waits = true does the same for an editor_command. The Store Notepad, detected through its Image File Execution Options entry, and any editor that exits within three seconds keep the Enter prompt. Protocol version 2 adds the closed message, so redit and redit-local must be updated together (setup does). Try: edit a file with redit, change it in Notepad++, close Notepad++, and hear Saved.
<!-- SECTION:FINAL_SUMMARY:END -->
