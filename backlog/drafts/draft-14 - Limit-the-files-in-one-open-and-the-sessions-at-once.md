---
id: DRAFT-14
title: Limit the files in one open and the sessions at once
status: Draft
assignee: []
created_date: '2026-12-19T18:15:53Z'
updated_date: '2026-12-19T18:28:06Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the RD-2.4.4 review: nothing limits how many files one open names, so a server holding the key can make the helper create any number of subfolders and give the editor an argument list too long to start; nor how many sessions run at once. Add a limit to the protocol's checks and to the helper, with plain lines.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 An open with more files than the limit, and a connection beyond the limit of sessions, are refused with a plain line, and tests cover both.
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
From the second RD-2.4.4 review: any Accept error stops the helper, including running out of file handles, which any local program could cause by opening many connections, each held up to 10 seconds. Retry temporary accept errors after a short pause, as net/http does, alongside the limit on sessions at once.
<!-- SECTION:NOTES:END -->
