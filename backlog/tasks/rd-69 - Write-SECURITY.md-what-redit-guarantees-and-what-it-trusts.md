---
id: RD-69
title: 'Write SECURITY.md: what redit guarantees and what it trusts'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T06:07:54Z'
updated_date: '2026-12-24T11:32:37Z'
labels: []
dependencies: []
ordinal: 102000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner's choice, 2026-12-24, from the outside review of 2026-12-23. A document for users, linked from the README: what redit guarantees for the files it writes (in-place writes, all or none, the conflict check and lock, kept originals and the R question, created files), what it cannot (programs that take no lock, the one-minute window, crashes between steps), the trust between a server and this computer (the key, what a server holding it can and cannot do, the limits on memory and sessions), how long copies are kept on each side and where, how to recover after a failure, and how to report a security problem. Plain sentences, no tables.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 SECURITY.md covers the guarantees, the limits, the trust between servers and this computer, how long copies are kept, recovery and reporting, and the README links it.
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
Write SECURITY.md from DESIGN.md, the decisions and the code; link it from the README; turn on private vulnerability reporting with the owner's go-ahead; review for accuracy.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Written from DESIGN.md, PROTOCOL.md, decisions 0004, 0010, 0015 and 0017, safety.md and the code. Reporting: GitHub's private vulnerability reporting was off; the owner chose to turn it on (2026-12-24), done with gh api PUT repos/orderofdan/redit/private-vulnerability-reporting, which answers enabled true. Review (fact-check against the code): five false claims fixed (apply by closing only for editors that wait; the exit status's meaning for sudoedit, visudo and BusyBox crontab; the 30 seconds are an idle limit, not a bound; not every refusal is said or notified, and the 8 receiving places were missing; R's minute is by modification time). Should-fixes done: disk use by cancelled sessions, cutting a server off by deleting its file in servers, the conflict check covering only a caller's copy, callers that install an incomplete copy, tmux, screen and a root tmux, untrusted content in the editor, editors' own copies and the log's names, Kept not notified by default, removal after 14 days only when run starts or looks, recovery by the same user or root, the fallback editor's lack of limits, the README's Markdown link, supported versions. Nice-to-haves taken: flock and O_EXCL said in words, the caller's-copy case for R, D for a created file, modification times needing ownership, a stopped session's created files, the 5-second lock wait, XDG_STATE_HOME, before any file, name or command, the server's name in the Opened line, ControlPersist, the limits as a list, links to DESIGN and decisions, and a pointer in safety.md. Drafts: DRAFT-49 to DRAFT-51 (busy refusal unheard locally, bounding cancelled sessions' copies, pinning the quoted numbers). DoD 1: a docs-only change has no automated test; the reviewer checked each claim against the code. Docs: SECURITY.md (new), README (link), CHANGELOG, CLAUDE.md (Where things are), .claude/rules/safety.md.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
SECURITY.md says what redit guarantees for the files it writes and what it cannot, what a server can and cannot do on this computer and how to cut one off, where copies are kept and for how long, how to recover after a failure, and how to report a security problem through GitHub's private vulnerability reporting, now turned on. The README links it. For the owner: read it with NVDA and say what is unclear.
<!-- SECTION:FINAL_SUMMARY:END -->
