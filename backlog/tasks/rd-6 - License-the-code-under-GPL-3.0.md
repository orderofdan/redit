---
id: RD-6
title: License the code under GPL-3.0
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T14:08:26Z'
updated_date: '2026-12-19T14:11:09Z'
labels:
  - docs
dependencies: []
ordinal: 17000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The repo is public on GitHub, and the owner chose GPL-3.0 (2026-12-19), as in their other open projects. Add the license text and say so in the README, DESIGN and the changelog.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 LICENSE holds the GPL-3.0 text from GitHub's license list.
- [x] #2 README, docs/DESIGN.md and CHANGELOG.md name the license.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [x] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
Fetch the GPL-3.0 text into LICENSE, name the license in README, DESIGN and the changelog, pin both with a test.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
LICENSE is the GPL-3.0 text from gh api licenses/gpl-3.0, fetched 2026-12-19. The license is worded GPL-3.0-only, as the owner's melospeak README words it, and like melospeak there is no copyright line; the reviewer asked whether it should be only or or-later, and the owner's own precedent settled it. internal/dev/license_test.go checks the license text by its title, version line and end marker, and that README.md, docs/DESIGN.md and CHANGELOG.md say GPL-3.0-only. Docs updated: README.md (License section), docs/DESIGN.md (License section; the license left Not decided yet), CHANGELOG.md (Added). CLAUDE.md, the rules and the decision records never mention the license and were not affected. Review: no blockers or bugs; the three should-fix items (only or or-later, a test for criterion 2, these notes) are done, and the test's comment now says what it checks. Definition of Done item 5 does not apply: no user's file is involved.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit is licensed GPL-3.0-only: LICENSE holds the text, and the README, the design and the changelog say so. GitHub shows the license on the repo page after this push.
<!-- SECTION:FINAL_SUMMARY:END -->
