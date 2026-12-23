---
id: RD-59
title: Name every crontab's copy crontab
status: Done
assignee:
  - '@claude'
created_date: '2026-12-23T20:36:22Z'
updated_date: '2026-12-23T21:47:38Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-58's review: cronie (RHEL, Fedora, AlmaLinux) makes its crontab -e copy with mkstemp as $TMPDIR/crontab.XXXXXX, six random characters, in /tmp when set-ID (docs/research/editor-callers.md). redit still names it crontab followed by six random characters, which a screen reader spells out. Check cronie's behaviour on a scratch machine first; its form cannot clash with Debian's, whose folder of that form holds a file named crontab.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 redit names crontab -e's copy crontab on Debian, Ubuntu, cronie's systems, dcron's, systemd-cron's, BusyBox's, macOS and FreeBSD, and core's tests cover each form and near misses.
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
Name the copies of cronie and dcron (/tmp/crontab.XXXXXX), systemd-cron (/tmp/crontab_XXXXXX) and BusyBox (the spool folder's name and .PID) crontab, alongside macOS's and FreeBSD's, by their form and the parent's command line: crontab, busybox crontab, a shell run with -c and the file, or unreadable; test each in core; record the sources in editor-callers.md; docs and changelog.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
core.crontabCopy now takes the parent's command line: a copy of one of the forms is named crontab only when mayBeCrontab says crontab may have started redit (the parent is crontab or busybox crontab, a shell among sh, dash, bash, ash and ksh run with -c and a command ending in the file, or unreadable). Tested in WSL: dash 0.5.12 keeps its own process for dash -c, bash 5.2.21 execs the command, so under cronie on Debian the parent is sh -c and on RHEL it is crontab. On the owner's Mac, through the Mac session: crontab -e's editor has crontab, running as root, as its direct parent, and kern.procargs2 for it fails for the user with invalid argument, so redit takes the unknown case; the end-to-end test passed on rd-59 with the exact crontab lines, and crontab -l said no crontab before and after. Not testable here: cronie 1.7.1, systemd-cron 2.3.2 and BusyBox 1.36.1, unpacked in WSL, refused to run as an ordinary user, and were not run as root, so their copies are from pinned source (cronie-1.7.1, dcron v4.5, systemd-cron v2.3.2, BusyBox 1_36_1); core's TestCopiesOf covers each form, its near misses, and each parent case. Manual check for the owner, with a server of each kind: on an AlmaLinux or Fedora server (cronie) and on Alpine (BusyBox), run crontab -e through redit, listen for 'Opened crontab in ...', cancel with C, and check crontab -l is unchanged. Known limits, documented: a user's own file of these forms opened through sh -c, or under a parent whose command line cannot be read, is called crontab too; copies under a TMPDIR other than /tmp keep their names. Reviews: two rounds; applied the parent check instead of a digits rule, the missing near misses (BusyBox eleven digits and another folder, systemd-cron with a non-letter, a sudoedit parent, sh -x, a non-shell with -c, /usr/bin/crontab, busybox crontab), pinned source links with checked line numbers, the corrected research example, isRandom shared with isSudoeditCopy, and the plainer comments. verify passed (10 checks); WSL passed core, remote and local. Docs: DESIGN.md, CHANGELOG.md (RD-58's line replaced by one for every crontab), docs/research/editor-callers.md (a new Update), docs/research/macos-freebsd-servers.md (an Update saying the RD-58 rule now depends on the parent), and the comments in output/redit.go and session_unix_test.go.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit names the copy that crontab -e makes crontab on macOS, FreeBSD, RHEL, Fedora, AlmaLinux, Arch, Alpine, Slackware and systemd-cron systems, as on Debian and Ubuntu, when crontab started it; a file of the same form that the user opens from their own shell keeps its name. Tested on the owner's Mac and in core's tests; the owner can check it on a cronie server and on Alpine by running crontab -e through redit, listening for 'Opened crontab in ...' and cancelling with C.
<!-- SECTION:FINAL_SUMMARY:END -->
