---
id: RD-38
title: setup and doctor say when /usr/local/bin/redit is a link or not root's alone
status: Done
assignee:
  - '@claude'
created_date: '2026-12-22T10:23:18Z'
updated_date: '2026-12-22T17:54:37Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the review of RD-36: a /usr/local/bin/redit that is a link to ~/.local/bin/redit, or owned by the user, lets any program running as the user change what runs as root under sudo visudo; the probe could report -L and the owner, and doctor say so.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 When the server's /usr/local/bin/redit is a link, belongs to a user other than root, or may be written by others than root, setup and doctor HOST say so with the command that replaces it with a copy only root can change; doctor counts it as a problem; nothing is said for a copy only root can change, or none.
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
core: the probe prints rootcopykind (none, link, notroot, open, root), read strictly into Probe.RootCopyKind; setup's checkRootCopy says output.RootCopyUnsafe for link, notroot and open before the stale check, whatever the checksum; pins, core parse cases, setup and doctor cases; docs.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-22. The probe also prints rootcopykind, what /usr/local/bin/redit is (none, link, notroot, open or root), from copyKindScript: a link first, since stat follows one, then none, then root as owner, then the group and other write bits of its mode; read strictly. Probe.RootCopyUnsafe says link, notroot or open, in core with the list of kinds; setup's checkRootCopy then gives RootCopyUnsafe, whatever the copy holds and whatever redit there is, before the stale check: doctor counts it as a problem, setup says it after its last line. Review: its blocker fixed, the shell logic had only a check by hand: TestCopyKindScript now runs it in sh on Linux against none, a link, a link to nowhere, the test user's file, /usr/bin/env (root's) and /dev/null (open), and the doctor table covers every kind, the setup table a link with redit declined. Its suspected bug checked and not found: GNU install 9.4 replaces a link with a regular file in every case, also a link to its source on another file system, recorded in docs/research/editor-callers.md. Should-fixes done: wording that no longer sounds as if only root may change the file it says others may; the kinds in one place in core; ProbeScript's comment; these notes. Nice-to-haves done: the end-to-end filter matches the two lines exactly; the doctor rows carry their kind, with root beside a checksum; DESIGN says a link is reported wherever it leads. The folder /usr/local/bin itself is DRAFT-37. By hand in WSL's dash, before the test: none, link and notroot told apart, and 0666 & 022 is 18. No dependency added. Docs: README, DESIGN, CHANGELOG, tests.md, the research. Tests passed in WSL and verify.

Found after the push, 2026-12-22: CI's Ubuntu runner has /usr/bin/env as a link, so TestCopyKindScript's root case said link there; it now uses /etc/passwd, root's regular file on every Linux. The code was right; the test's choice of file was not.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
setup and doctor HOST say when the server's /usr/local/bin/redit is a link, belongs to someone other than root, or may be written by others, with the sudo install line that replaces it with a copy only root can change.
<!-- SECTION:FINAL_SUMMARY:END -->
