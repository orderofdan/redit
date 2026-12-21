---
id: RD-4.3.1.5
title: login = window on Linux also finds Ptyxis and GNOME Console
status: Done
assignee:
  - '@claude'
created_date: '2026-12-21T21:54:00Z'
updated_date: '2026-12-21T21:58:41Z'
labels: []
dependencies: []
parent_task_id: RD-4.3.1
ordinal: 68000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The list of terminals for login = "window" on Linux gains ptyxis and kgx (GNOME Console), each with --, after gnome-terminal (owner, 2026-12-21), so GNOME desktops that ship only one of them have a window too.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 redit-local login on with login = "window" on Linux uses ptyxis -- or kgx -- when it is the first installed terminal of the list, and the docs name both.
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
Add ptyxis -- and kgx -- after gnome-terminal in the terminal list, pin them in TestFindTerminal, record the sources read, update DESIGN, SETTINGS, decision 0013, CHANGELOG and the research doc.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-21. ptyxis -- and kgx -- come after gnome-terminal in the terminal list. Their way of taking the command was read in their sources (GitLab refuses automated page fetches, so shallow clones): Ptyxis main and its first release 46.0 quote the arguments after -- into one -x string that they split again with g_shell_parse_argv, and open a new window running it; GNOME Console main, 43.0 and 46.0 take the arguments after -- as the command as they are. TestFindTerminal pins both, with their place in the list, in its own literal table; the Linux tests passed in WSL and verify passed. Review: no blockers or bugs; the should-fixes were done (source links in the research Update, the unsourced Fedora claim dropped, the older releases read rather than main alone), and decision 0013's Update says that GNOME's terminals now come before KDE's own when both are installed. Docs updated: DESIGN, SETTINGS, CHANGELOG, decision 0013 (an Update section; its accepted body is unchanged) and the research doc. Manual check for the owner: on a GNOME desktop with only Ptyxis, or only GNOME Console, run redit-local login on with login = "window", log in again, and check that the window runs redit-local run and that LINDA reads it.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
login = "window" on Linux also finds Ptyxis and GNOME Console, after GNOME Terminal, each running redit-local run given after --. Still for the owner: a real login with only one of them installed.
<!-- SECTION:FINAL_SUMMARY:END -->
