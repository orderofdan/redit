---
id: RD-2.3.4
title: Find the socket and run one session
status: To Do
assignee: []
created_date: '2026-12-19T15:19:30Z'
updated_date: '2026-12-19T16:15:56Z'
labels:
  - remote
milestone: m-1
dependencies: []
parent_task_id: RD-2.3
ordinal: 23000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
redit finds the forwarded socket and its key, runs the handshake with a deadline, sends the file, prompts, fetches the edited content, decides with internal/core and writes it, and tells the helper how the session ended. cmd/redit wires it together on Linux and refuses elsewhere. Decision 0008 says how sockets and keys are named.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 redit sends a file only after the handshake, and a missing or silent helper gets a message that says to start redit-local run.
- [ ] #2 Cancel, SIGHUP, SIGTERM and every error leave the file untouched and exit 1; an applied change or an unchanged file exits 0.
- [ ] #3 When nothing changed, redit asks whether the user saved before finishing.
- [ ] #4 A real SIGHUP, SIGTERM or SIGINT during the prompt cancels, restores the terminal and exits 1, leaving the file untouched.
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
From the RD-2.3.2 review: catch SIGHUP, SIGTERM and SIGINT before WriteInPlace starts, so a dropped connection cannot kill redit between truncating and writing; once the write has begun, let it finish, then exit. remote.WriteProblem already maps WriteInPlace's errors to lines. The copies folder is ~/.redit/copies of the real user (SUDO_UID under sudo); WriteInPlace checks it is a real folder owned by the running user.

Correction to the note above, from the second RD-2.3.2 review: the copies folder is ~/.redit/copies of the user redit runs as, root's under sudo visudo or sudo systemctl edit, not the SUDO_UID user's. Otherwise root would create ~/.redit owned by root in the user's home, after which the user's own runs, and sshd's socket in ~/.redit on servers without systemd, would be refused. The socket and key may still come from the SUDO_UID user. MkdirAll follows links in parent folders and only the last one is checked with Lstat; acceptable because only the owner, who already has sudo, could plant one.

From the RD-2.3.3 review: wire signal.Notify for SIGHUP, SIGTERM and SIGINT into Ask's stop channel. crontab starts the editor with SIGINT ignored (docs/research/editor-callers.md), and signal.Notify would turn it back on, so check signal.Ignored first and leave an ignored signal ignored. Ask now discards keys typed before it and stops its reader before it returns, so asking twice (the 'did you save?' question) is safe.
<!-- SECTION:NOTES:END -->
