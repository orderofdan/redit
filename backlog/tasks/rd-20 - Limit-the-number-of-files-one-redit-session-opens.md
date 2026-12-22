---
id: RD-20
title: Limit the number of files one redit session opens
status: In Progress
assignee:
  - '@claude'
created_date: '2026-12-20T19:07:54Z'
updated_date: '2026-12-22T02:14:07Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the RD-3.1 review: redit /etc/*.conf on a server of small files sends them all, and with classic Notepad or several_files = windows each opens a window, dozens at once for a screen reader user; thousands of long paths can also pass the frame limit. Add a maximum in proto, checked by redit before sending and by the helper, with a problem line. The owner chooses the number.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 redit refuses more than 20 files at once before reading any, the protocol refuses an open message with more, and the helper refuses a session beyond 20 at once, each with a pinned line.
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

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. proto: MaxFiles = 20 (owner, 2026-12-21), checked in checkFiles for every message that carries files.
2. redit: readTargets refuses more than MaxFiles files before reading any (TooManyFiles), after the fallback, which takes any number, as the other limits are.
3. Helper: at most MaxSessions = 20 sessions at once (the merged DRAFT-14); begin says why it refused, and the helper says HelperNotOpenedTooMany and sends not-opened, which redit reports.
4. Tests: proto refusal, redit's line with 21 files, the helper's 21st session, output pins. Docs: DESIGN, PROTOCOL, CHANGELOG.
<!-- SECTION:PLAN:END -->
