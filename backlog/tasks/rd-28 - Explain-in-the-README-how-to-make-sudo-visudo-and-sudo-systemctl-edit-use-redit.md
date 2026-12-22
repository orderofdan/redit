---
id: RD-28
title: >-
  Explain in the README how to make sudo visudo and sudo systemctl edit use
  redit
status: Done
assignee:
  - '@claude'
created_date: '2026-12-20T21:13:44Z'
updated_date: '2026-12-22T04:30:10Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the RD-3.6 review: redit works as the editor of root-run programs through SUDO_UID, but nothing tells the owner how the editor variables reach them: env_keep of EDITOR and VISUAL in sudoers, SUDO_EDITOR, or the system's editor alternative. Research the options per distribution and document the safe one.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The README says how to make sudo visudo and sudo systemctl edit use redit, with a copy of redit only root can change, and why not the one in the home folder.
- [x] #2 The research on editor callers records the options and which one the README gives, with what was not tested.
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
README: a paragraph after the steps: sudoedit for files; for visudo and systemctl edit, a root-owned copy in /usr/local/bin named on the sudo command line (EDITOR for visudo, SYSTEMD_EDITOR for systemctl), redone after setup updates redit; why not env_keep, sudo -E or the home folder's copy. Research: a dated Update in docs/research/editor-callers.md.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Written 2026-12-21. README: a paragraph on programs that run as root: sudoedit for files, which runs redit as the user; for sudo visudo and sudo systemctl edit, a copy of redit only root can change, made once with sudo install -m 755 ~/.local/bin/redit /usr/local/bin/redit and named on sudo's command line as EDITOR, which both read, and why not the home folder's copy through env_keep, sudo -E or the command line; redone right after setup updates redit; which groups may name a variable; a look at ls -ld /usr/local/bin. README's opening line now says systemctl --user edit, with the extra step for the sudo forms. DESIGN's root-tools line names the README's way. docs/research/editor-callers.md has a dated Update with the options and the answer, sudo-rs 0.2.13's visudo read from its source (it honours EDITOR while env_editor is on, its default), and marks the three requirement lines it revises. Review: no blockers or bugs; should-fixes done: the revised requirement lines marked, sudo-rs researched (its command-line variable under SETENV read in the manual and the tag code but not followed to the end, so marked unverified), these notes; the stale-copy problem line and a doctor check of the root copy are DRAFT-29 and DRAFT-30. Nice-to-haves done: UNIT instead of nginx, EDITOR for both commands, run install right after setup, wheel and what happens for others, the staff group, README's opening line, versions in the research. No automated test applies to documentation; DoD 1 is met by the research and this manual check for the owner, on Debian 13 with scratch files: run the install line, then sudo EDITOR=/usr/local/bin/redit visudo -f SCRATCH with cancel and then apply, then sudo EDITOR=/usr/local/bin/redit systemctl edit --force --full SCRATCH.service with cancel. CHANGELOG not changed: it already records that sudo visudo and sudo systemctl edit open on your computer, and this adds only documentation. verify passed.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The README says how to make sudo visudo and sudo systemctl edit use redit through a copy only root can change, and why not the home folder's copy; the research records the options, sudo-rs included.
<!-- SECTION:FINAL_SUMMARY:END -->
