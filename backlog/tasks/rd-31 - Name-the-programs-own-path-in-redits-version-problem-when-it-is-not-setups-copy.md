---
id: RD-31
title: >-
  Name the program's own path in redit's version problem when it is not setup's
  copy
status: Done
assignee:
  - '@claude'
created_date: '2026-12-22T04:29:29Z'
updated_date: '2026-12-22T09:00:12Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the review of RD-28: a root-owned /usr/local/bin/redit made by the README's install line, after setup updates ~/.local/bin/redit to a new protocol version, makes sudo EDITOR=/usr/local/bin/redit visudo say to update redit on this server, which setup does without fixing that copy. When the running program is not ~/.local/bin/redit, name its path and the README's install line in the next step.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 When redit's protocol is older than redit-local's and the redit running is not the one setup installs, such as /usr/local/bin/redit, the problem names it and gives the command that copies setup's redit over it.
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
Places.Installed, setup's redit in the owner's home (core.InstalledRedit); Editor.Program, the running redit (os.Executable in main); Edit's connection problem checks a VersionError where redit is older and the two differ, through their links; output.VersionOfCopy with sudo install; tests for the line and for the choice.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-22. Places.Installed is the redit setup installs in the owner's home (core.InstalledRedit; the SUDO_UID user's under sudo), and Editor.Program the redit running (os.Executable, which on Linux reads /proc/self/exe, so a link gives the file it leads to). A version error where redit is older than redit-local, when both files are there and are different files, also through a link, gives VersionOfCopy: it names the running redit, says setup does not update it, and gives the install line from setup's, with sudo when root owns the copy; otherwise the usual line. A version error comes only from the handshake, in Connect or ConnectTo, both of which reach Edit's one connection problem. Review: no blockers or bugs; should-fixes done: the test no longer sits between checkSpoken and its comment; sudo only for a copy root owns; the copy line only when setup's redit is there; a test through Edit and one through a link. Nice-to-haves done: the wording no longer claims the file is a copy of setup's or that setup still needs running, the table uses t.Run, the output test uses checkLines. Its suggestion that setup notice a stale /usr/local/bin/redit belongs with DRAFT-30, doctor checking that copy. Docs: README, DESIGN, CHANGELOG. Tests passed here, in WSL, and verify.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
When a copy of redit such as /usr/local/bin/redit is too old for redit-local, redit names it and gives the install line that updates it from setup's.
<!-- SECTION:FINAL_SUMMARY:END -->
