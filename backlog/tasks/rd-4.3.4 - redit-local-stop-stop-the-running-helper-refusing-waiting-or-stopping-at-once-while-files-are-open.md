---
id: RD-4.3.4
title: >-
  redit-local stop: stop the running helper, refusing, waiting or stopping at
  once while files are open
status: Done
assignee:
  - '@claude'
created_date: '2026-12-21T16:18:37Z'
updated_date: '2026-12-21T17:17:53Z'
labels: []
dependencies: []
parent_task_id: RD-4.3
ordinal: 67000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Since RD-4.3.1.1, redit-local run started without a console has no window and no Ctrl+C. redit-local stop asks the redit-local run that answers on the port to stop, after the handshake with this computer's key, so it works on every system. The setting stop chooses what happens while files are open: refuse (the default), wait, or now (owner, 2026-12-21). A helper started without a terminal says so, with how to stop it (owner, 2026-12-21). From DRAFT-20.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 redit-local stop stops the redit-local run that answers on the port and says when it has stopped; with none answering it says so and exits 0.
- [x] #2 The stop setting decides what happens while files are open: refuse, the default, names the open files and stops nothing; wait takes no new files and stops after the last open one is applied or cancelled; now stops at once and keeps the edited copies.
- [x] #3 A redit-local run started without a terminal says that it runs without a window and how to stop it, in its log and, with notifications all, as a notification.
- [x] #4 The stop and its replies are in docs/PROTOCOL.md, and an older redit-local run that does not know stop is named as such.
- [x] #5 Only this computer can stop redit-local run: a stop must carry the secret the run wrote into its own stop file, which servers, holding the key, never have.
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
1. Protocol: stop, busy and stopping messages, without a new version. 2. The stop setting: refuse (default), wait, now. 3. The helper: a serving per Serve that tracks open sessions and answers stop. 4. redit-local stop, sharing doctor's connect and handshake. 5. The Ready line says when run has no terminal. 6. Tests, docs, review.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Owner decisions on 2026-12-21: stop should exist; what it does while files are open is a setting ("again, make this a config option"), defaulting to refuse; a helper started without a window says so once, following the notifications setting.

Design: redit-local stop connects as doctor does (doctor's dial and handshake moved into connectHelper in stop.go and are shared), so it authenticates with this computer's key and works the same on every system. It sends the mode from the settings file read when it runs, so a changed setting needs no restart. The helper answers busy (refuse with files open) or stopping with the names of the open files, closes its listener, cancels every session for now, and closes the stop's connection once Serve has ended, which is how stop knows the helper stopped. No protocol version change: redit on servers never sends or receives the new messages, and a version bump would force every server's redit to be reinstalled; a helper from before closes the connection at the unknown type, which stop reports as another version with how to stop it by hand (PROTOCOL.md says this).

The started-without-a-window line is the Ready line's other form, chosen by opening the terminal device (CONOUT$ on Windows, /dev/tty elsewhere). TestMain in internal/local pins inTerminal to true so the Ready line does not depend on how the tests are started.

Tested: proto round trips and refusals of the new messages; settings read, refused and kept by SaveEditor; the helper with nothing open in each mode, refuse with a file open (the session then saves normally and the helper goes on), wait (no new connections, ends after the session's done), now (copy kept with KeptStopped); stop against nothing, a wrong key, an older helper and one that says stopping but never ends; Main stop. TestNoConsoleAtLogin now stops the real hidden redit-local.exe with the real redit-local stop, run with no window, and checks the log says the hidden Ready line at each start; I made the check fail on purpose once to see the log it reads, then put it back. WSL ran internal/local, proto and output. verify passed.

Docs updated: PROTOCOL.md (messages and a Stopping the helper section), SETTINGS.md (stop, and that the editor choice keeps it), DESIGN.md (the commands list, a stop bullet, the manifest bullet), README step 4, CHANGELOG, .claude/rules/tests.md (the console test now stops run with stop), the output package's status words, and the usage line.

Review 1 (code-reviewer) and what changed:
- Blocker, a server could stop the helper and pick the mode: asked the owner, who chose that only this computer may stop it (2026-12-21). redit-local run now writes a fresh 32-byte secret into redit-local.stop beside its log at each start, private to the user, and removes it at the end unless replaced; stop sends it as the stop message's proof, compared in constant time; any other gets error wrong-secret and a problem line. The mode is no longer in the message: the helper reads its stop setting from the settings file at each stop. Decision 0010 records it; safety.md lists the file.
- Blocker, AC 3 untested through Run: TestRunWithoutTerminal sets inTerminal false and notifications all, runs Run, checks the hidden Ready line and its notification, stops it with Main stop, and checks the stop file is removed. TestReadyInConsole runs the real program in a pseudo console and checks the ordinary Ready line, then stops it with the real stop.
- Bug, a stop racing a session's start: sessions are now recorded with begin under the same lock as the stop decision, before the editor starts; while stopping, an open gets not-opened and the helper says HelperNotOpenedStopping. TestStopAndBeginTogether.
- Bug, connections in the handshake held Serve: serving tracks them and closes them when the helper stops listening. TestStopClosesHandshakes.
- Bug, taskkill without /f fails for a windowless process: the hint is taskkill /f /im redit-local.exe. I did not run taskkill by hand; Microsoft documents that a process without windows can only be ended with /F.
- Bug, wait could not be escalated and a second stop said Not running: in wait mode the helper keeps listening, refuses opens and still answers stop; stopping carries waits; a later stop with now stops at once. TestStopWaits and TestStopWaitThenNow.
- Bug, notification under the default setting: kept as is. The question I asked the owner said the line follows the notifications setting, so problems or none hides it, and the owner chose that option.
- Should-fix, all done: HelperStopping's wait form is StopWaiting; session uses fileNames; answerOnce in helpers_test.go replaces three listen-once copies (doctor's two and stop's); stop has its own wrong-key line, StopWrongKey; stop's version, not-redit, wrong-secret, missing-secret and unexpected-answer branches have tests; DESIGN lists stop in internal/local and gives stop's exit statuses.
- Nice-to-have done: the helper says Stopped when it ends after a stop; open files are named with their server (output.FromServer); inTerminal moved to main.go and opens the device read-write, which CONOUT$ needs and TestReadyInConsole checks; helperPlaces returns the port; the changelog entry is three sentences in three bullets. Not done: a line for Ctrl+C during stop, which exits 1 silently as before a reply nothing has changed; Not running kept as a two-word status, which reads clearly.
Checked after: no redit-local or ping process was left running. verify passed, and WSL ran internal/local, proto and output.

Review 2 (code-reviewer): no blockers; it found no race and nothing that loses a copy. Done: names in busy and stopping pass through proto.DisplayPath after the server is added, so a whole path of the longest size still fits (TestDisplayPathsFit); a stop whose connection closes without an answer dials once more, and when nothing answers any more says Stopped and exits 0, so two stops at once or a Ctrl+C during a stop are not called another program (TestStopHelperWentAway); the unexpected answer has its own pinned line, StopUnexpected; HelperHasStopped and StopDone share one constant; the console test's windowless stop is one function, stopCommand, and TestReadyInConsole checks what stop said and skips under -update; keepStopSecret's failure and a replaced stop file have a test (TestKeepStopSecret); proto's comments name the stop uses of not-opened, files and proof; the stop secret is read with ParseStopSecret, which checks StopSecretSize; begin's record is released even when the helper is cancelled before the session opens; TestRunWithoutTerminal waits at most 10 seconds for run to end; says moved to helpers_test.go; HelperStopRefused says the stop may have come from a server; TestStopWaits checks a refuse stop while waiting answers stopping again; TestStopWrongSecret has a file open and the refusal names none. Not done: a problem line when a stop's reply cannot be sent (with names fitted, only a broken connection fails, and stop says that on its side); one constant for the 14 days, which three lines now say and is a separate cleanup; the Ready line when the stop file could not be written still says to run stop, but the problem line just before it says that will not work. The notification question again: kept, for the reason in review 1's notes. The reviewer's suggested follow-ups: a login service that restarts on exit must not restart after stop (for RD-4.3.1.3 and 4.3.1.4, which use launchd and systemd), and doctor could check the stop file; I note both here for those tasks rather than widening this one.

Docs updated in the end: PROTOCOL.md (stop with the secret, busy, stopping with waits, wrong-secret, not-opened while stopping, a Stopping the helper section), DESIGN.md (the commands list, the stop bullet with the secret, the setting, escalation, exit statuses and hints, internal/local's list, the manifest bullet's tests), SETTINGS.md (stop, read at each stop, and kept by the editor choice), README step 4, CHANGELOG (three bullets), decision 0010 (new), .claude/rules/safety.md (the stop file), .claude/rules/tests.md (the console tests), the output package's status words, and the usage line. Manual check for the owner: on Windows, start dist\redit-local.exe from Win+R, run dist\redit-local log to hear the line about running without a window, then dist\redit-local stop; once more with a file open from a server, to hear the refusal.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local stop stops the redit-local run on this computer, which is how to stop one started without a window. It passes the handshake with the computer's key and sends a secret that redit-local run writes, new at each start, into redit-local.stop beside its log; servers hold the key but never that file, so only this computer can stop the helper (decision 0010). The setting stop, read by the helper at each stop, chooses what happens while files are open: refuse (the default) names them, each with its server, and stops nothing; wait opens no new files and stops once the open ones end, and can be escalated by setting now and stopping again; now stops at once and keeps the edited copies. redit-local run started without a terminal says so in its Ready line. Try it: dist\redit-local run in one window, dist\redit-local stop in another; then from Win+R, with dist\redit-local log to hear the line and dist\redit-local stop to end it. Still for the owner: hearing the lines with NVDA, and stop on macOS and Linux.
<!-- SECTION:FINAL_SUMMARY:END -->
