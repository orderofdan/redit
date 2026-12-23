---
id: RD-58
title: Name macOS's and FreeBSD's crontab copy crontab in redit's messages
status: Done
assignee:
  - '@claude'
created_date: '2026-12-23T19:24:09Z'
updated_date: '2026-12-23T20:37:45Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-57: Debian's crontab -e edits /tmp/crontab.XXXXXX/crontab, so redit says crontab, but macOS's and FreeBSD's crontab edit /tmp/crontab.XXXXXXXXXX, so redit's Opened and Cancelled lines say crontab followed by ten random characters, which a screen reader spells out. core.CopiesOf could name that copy crontab when crontab -e started redit, as it names sudoedit's and systemctl edit's copies.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 redit names macOS's and FreeBSD's crontab copy crontab, and the end-to-end test pins the full output.Opened and output.Cancelled lines for crontab again.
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
Name /tmp/crontab.XXXXXXXXXX (ten letters or digits) crontab in core.CopiesOf whatever the parent, as macOS's root crontab hides its command line; test it in core; pin the full Opened and Cancelled lines for crontab again in the end-to-end test; run it on the Mac; docs and changelog.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
core.CopiesOf names /tmp/crontab.XXXXXXXXXX, ten letters or digits, Copy{Real: crontab, Caller: crontab} when neither sudoedit nor systemctl edit started redit, without the parent's command line, which macOS keeps from other users while crontab runs as root. FreeBSD 14.3's crontab.c makes the same copy and runs the editor with execlp; read from source only. The bare real name is never opened: every write, check and kept-original restore uses the copy's own path, a kept record with Shown crontab is a caller's copy (keptCopyOnly), and the Opened line says crontab alone. Tests: core's TestCopiesOf (the form, nine and eleven characters, another folder, Debian's folder, among other files), TestKeptRecord with a bare Shown, remote's TestNameCrontabCopy and a keptCopyOnly case; the end-to-end test pins output.Opened and output.Cancelled for crontab again, and passed on the owner's Mac through the Mac session (crontab -l said no crontab before and after) and in WSL. verify passed (10 checks before the review, --fast after). Review: no blockers or bugs; applied the remote tests, CHANGELOG's 'as on Debian and Ubuntu', the wording that only macOS hides the command line, the research document's 'not confirmed' line for FreeBSD's crontab, the eleven-character case and the comments of copiesOf and displayPath; displayPath still makes the bare name an absolute path in redit's working folder, which the helper shows only when two files in a session share the name, so it is documented rather than changed. DRAFT-34 records naming cronie's six-character copy. Docs: DESIGN.md, CHANGELOG.md, docs/research/macos-freebsd-servers.md.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
On macOS and FreeBSD servers, redit names crontab -e's copy crontab, as on Debian, instead of crontab followed by ten random characters. To try it: on the Mac, run crontab -e with VISUAL set to redit and listen for 'Opened crontab in ...'; cancel to change nothing. Tested on the owner's Mac by the end-to-end test; FreeBSD's crontab from source only.
<!-- SECTION:FINAL_SUMMARY:END -->
