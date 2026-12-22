---
id: RD-47
title: Checks on the owner's Mac through a Claude session there
status: Done
assignee:
  - '@claude'
created_date: '2026-12-22T22:56:53Z'
updated_date: '2026-12-22T22:57:17Z'
labels: []
dependencies: []
ordinal: 79000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The owner set up a Claude Code session on their Mac on 2026-12-22 to run redit's macOS checks with the owner's OK, coordinated from the Windows session.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 verify passes on the owner's Mac, doctor reads the real Login Items switch, and a file on the server is edited on the Mac and saved back through ssh and redit-local ssh.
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
Done 2026-12-22 on the owner's Mac, macOS 26.7.3 on Apple Silicon, at commit b8e6e32, by the Claude session there with the owner's OK for each part. A: go run ./internal/dev verify passed, 10 checks. B: doctor read the Login Items switch correctly, on, off and on again (RD-45's notes). C: the Mac got an SSH key of its own for the owner's server, added there with the owner's OK; redit-local setup made its four changes and said Done; doctor HOST was OK but for the helper not running yet; with redit-local run in a Terminal window and a fake editor with editor_waits, ssh -tt HOST with ~/.local/bin/redit said Opened, then Saved, status 0, and the file held the edit; redit-local ssh -tt did the same, first removing a socket an earlier connection left. A fake editor that exits at once is not taken as closed, by the three-second rule in DESIGN, so the script sleeps four seconds. Not tested: plain ssh meeting a stale socket. The owner decides whether the Mac stays set up.

The owner chose to keep the Mac set up for redit with the server; only the test's settings file was deleted, so redit-local there uses the Mac's default text editor, and doctor says OK for settings, editor, key and the forward. Not tested on the Mac: a real editor, VoiceOver reading the prompt and notifications, and a helper started at login that stays running.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
verify, doctor's Login Items reading and a full edit from the owner's server to the owner's Mac all passed on macOS 26.7.3.
<!-- SECTION:FINAL_SUMMARY:END -->
