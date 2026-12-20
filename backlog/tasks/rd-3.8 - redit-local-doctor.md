---
id: RD-3.8
title: redit-local doctor
status: Done
assignee:
  - '@claude'
created_date: '2026-12-20T18:45:46Z'
updated_date: '2026-12-20T22:41:22Z'
labels:
  - local
dependencies: []
parent_task_id: RD-3
ordinal: 53000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
redit-local doctor checks the settings, the editor, the port, the key, the SSH config for each host setup wrote, and says how to fix each problem, one line per check.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 doctor runs each check and prints one line per check, a status word first, with the fix for each problem.
- [x] #2 redit-local doctor HOST also checks that server, through setup's own checks without asking or changing anything, and lists each change it needs with the setup command that makes it.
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
1. core: SetupHosts(config) lists the hosts setup wrote blocks for; Forwards(resolved) reads ssh -G's remoteforward lines.
2. local: doctor checks, each one line, OK or Problem with its fix: settings; the editor found and startable (Start's lookup, without starting); this computer's key; redit-local run answering on the port (a handshake with the key; otherwise whether the port could be listened on); for each host in the SSH config, that ssh -G forwards this computer's socket to the port.
3. doctor HOST: Setup in check mode: each change setup would offer is said as its Change line, nothing is asked or changed, and the last line says OK or to run setup HOST.
4. Tests: core; each check with its problem; check mode against a fake server; usage text.
5. Docs: DESIGN, README, SETTINGS if needed, CHANGELOG, command help.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
2026-12-20, owner: doctor checks this computer only, and doctor HOST also connects to that server and checks it without changing anything.

2026-12-20, built. core: SetupHosts(config) lists the hosts with setup's blocks; Forwards(resolved) reads ssh -G's remoteforward lines ('remoteforward SOCKET [127.0.0.1]:PORT', as Windows OpenSSH 9.5 prints them; 127.0.0.1 or localhost only). local/doctor.go: Doctor checks the settings (LoadSettings; an editor-only problem still gives the port), the editor (EditorRule.Locate, split out of Start, finds the program as starting it would, without starting it; LaunchError's line when not), the key (ReadKey; DoctorNoKey when missing), redit-local run (a TCP connection to 127.0.0.1:PORT and the handshake as redit with this computer's key, then closing, which the helper takes silently, as PROTOCOL allows; nothing listening: Listen to tell a free port from one Windows keeps; another key; something else), and for each host in the SSH config, that ssh -G HOST forwards a socket named for this computer to the port. Each check says OK or a problem with its fix; Done says how many problems; the status is 1 when any. doctor HOST: RunDoctorHost runs the local checks, then Setup with Check set: ask says each Change line and asks nothing (no 'Make this change?'), the check takes the listed changes as made when judging the startup file, apply says DoctorServerReady or DoctorNeedsSetup with the setup command; a missing key ends with DoctorNeedsSetup. RunSetup and RunDoctorHost share setupFor; RunDoctor uses newDoctor. 'OK:' is a new status word. Tests: TestSetupHosts, TestForwards; TestDoctorAllOK (a real helper on a free port: every line OK, the helper says nothing), TestDoctorProblems (no key, nothing on the port and no forward; not running; another key; something that is not redit-local; ssh -G failing; no servers; broken settings); TestSetupCheck (needs setup: the Change lines, no question, only the probe ran, no config written; no key); TestSetupUnchanged also in check mode; the output wording; the usage lines. Live: on this PC, doctor said every check OK except that redit-local run was not running; doctor orderofdan.me found that redit on the server was a version behind and said to run setup; after setup, with a helper running, every check said OK and the helper printed nothing. From Git Bash, whose ssh cannot reach the Windows key agent, doctor HOST reported the refused connection with setup's line, which is right. Docs: DESIGN (doctor, the M2 milestone done), README (step 5 and the status), CLAUDE.md (status; M3 needs the owner's go-ahead), CHANGELOG, the usage text.

Review fixed. Bugs: broken settings made doctor HOST say the settings problem twice and end without its last line; doctor now skips the server with 'Skipped: checking HOST, until this computer's settings are fixed.' and always ends with Done or Cancelled (Doctor.RunWithServer, tested in TestDoctorWithServer with the server ready, needing setup, and settings broken). A check said a server was ready while setup would skip VISUAL and EDITOR (an unknown shell, an unplain path, a file it cannot change); Setup.skip counts those in a check, which then ends with DoctorCannotSetUp (TestSetupCheck). A redit-local run of another protocol version was called another program; it now gets DoctorHelperVersion (tested with testutil.AnswerVersion2, moved there from the remote tests now that two packages use it). Should-fix: settings that lose the port skip the port and forward checks with DoctorPortUnknown rather than test port 23348; a stop is checked between checks and ends with 'Cancelled: doctor stopped; it changed nothing.' (setup in a check stays quiet on a stop, so the line is said once); an SSH config that exists but cannot be read gets DoctorConfigUnreadable instead of 'no server'; the key's problems use KeyError.Problem (LocalKeyMissing), so DoctorNoKey is gone; something else on the port gets PortInUse, so DoctorHelperNotRedit is gone; localFiles is shared by newDoctor and setupFor; sshSaid is shared with setup; orEmpty is gone; TestDoctorAllOK stops the helper before checking it said nothing; tests for the editor not found, an unreadable config, a stop, a broken key and the config left as they were in a check, and an open ~/.redit in a check. Docs: PROTOCOL (doctor also closes after ready; wrong key or version are reported), DESIGN (what the helper says, the port, skipped changes, Cancelled). RD-3 is closed with this task.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local doctor checks this computer, one line per check, OK or a problem with its fix, and changes nothing: the settings, the editor (found without starting it), this computer's key, redit-local run answering on the port with the key, and, for each server in the SSH config, that ssh -G forwards this computer's socket to the port; the last line says whether every check is OK. redit-local doctor HOST then also checks that server through setup's own checks in a mode that says each change setup would offer and asks nothing, ending with OK or the setup command to run. Try: redit-local doctor, and redit-local doctor HOST from the terminal where ssh HOST works.
<!-- SECTION:FINAL_SUMMARY:END -->
