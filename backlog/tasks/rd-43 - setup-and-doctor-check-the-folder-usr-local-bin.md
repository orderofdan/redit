---
id: RD-43
title: setup and doctor check the folder /usr/local/bin
status: Done
assignee:
  - '@claude'
created_date: '2026-12-22T10:59:52Z'
updated_date: '2026-12-22T18:52:24Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the review of RD-38: on older Debian /usr/local/bin was root:staff with mode 2775, so members of staff could swap /usr/local/bin/redit; the probe could report the folder's owner and mode, and setup and doctor say when someone other than root may write it. Research current Debian base-files first.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 When the server has a /usr/local/bin/redit and someone other than root may write /usr/local/bin, setup and doctor say so with the command that makes the folder root's alone; nothing is said without a copy there or for a folder only root may write.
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
core: RootCopyFolders (/usr/local/bin, /usr/local, /usr, /); the probe names the first one others than root may write, following a link (stat -L), or root; Probe.RootCopyOpenDir, read strictly. setup's checkRootCopy: after an unsafe copy and before a stale one, a copy with an open folder on its way gives output.RootCopyFolderOpen. Research Debian's /usr/local first.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-22. Research first, as the draft asked, recorded as an Update in docs/research/editor-callers.md: Debian Policy 9.1.2 makes /usr/local and its folders 0755 root:root unless /etc/staff-group-for-usr-local exists, when they are 2775 root:staff; base-files stopped creating that file on new installs in 10.1 (January 2018), so older installs can still let group staff write them, and an upgrade gives them back to the group while the file is there. The probe names the first of /usr/local/bin, /usr/local, /usr and / that someone other than root may write (stat -L, so a link is judged by the folder it is), and setup and doctor, when a copy is there, say so with sudo chown root and sudo chmod go-w for it, removing /etc/staff-group-for-usr-local first under /usr/local. It comes before a stale copy's line, which the next run then says. Review: its blocker fixed, no setup test for this case: TestSetupRootCopy has an open folder with a copy and without one, and checks only one of the copy's lines is said; a doctor row for an open folder without a copy. Its bugs fixed: stat followed no link, so a /usr/local/bin that is a link always looked open (TestFolderOpenScript has a link to /etc); only /usr/local/bin was checked, while a writable /usr/local lets its bin folder be renamed and made again. Should-fixes done: the research and the stale sentence in it, the comments on the probe and checkRootCopy, the import order, these notes. Nice-to-have done: the changelog's wording. Docs: DESIGN, README, CHANGELOG, tests.md, the research. Manual check for the owner, on the server: redit-local doctor orderofdan.me says nothing of /usr/local unless a /usr/local/bin/redit is there and a folder on its way is group-writable; ls -ld /usr/local /usr/local/bin shows which. Tests passed here, in WSL with the end-to-end tests, and verify.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
setup and doctor say when someone other than root may write a folder on the way to /usr/local/bin/redit, with the commands that make it root's alone, including Debian's staff-group file.
<!-- SECTION:FINAL_SUMMARY:END -->
