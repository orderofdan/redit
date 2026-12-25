---
id: RD-112
title: Record main's branch rules
status: Done
assignee:
  - '@claude'
created_date: '2026-12-25T18:39:49Z'
updated_date: '2026-12-25T18:39:51Z'
labels: []
dependencies: []
ordinal: 122000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
On 2026-12-25 the owner approved branch rules on main, made as the GitHub ruleset 'main': pull requests only for others, the four CI checks required and the branch up to date with main, linear history with squash or rebase merges, no force-push or deletion, and the repository's admins may bypass all of it. CONTRIBUTING.md and CLAUDE.md say so.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 CONTRIBUTING.md and CLAUDE.md describe the rules, including that a pull request changing only docs needs the owner to merge it.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [ ] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, docs/SETTINGS.md, SECURITY.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [x] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Ruleset 30512551, 'main', created with gh api: deletion, non_fast_forward, required_linear_history, pull_request (no approvals required, squash or rebase), required_status_checks strict with verify (ubuntu-latest), verify (windows-latest), verify (macos-latest) and freebsd from GitHub Actions, bypass for the admin role always. Docs: CONTRIBUTING.md, CLAUDE.md. Docs only, so DoD 1, 2 and 5 do not apply beyond reading; this commit's direct push is the check that the bypass works.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
main is protected by the ruleset 'main': others change it only through pull requests that are up to date and pass CI, merged by squash or rebase, with no force-push or deletion; the owner bypasses it. CONTRIBUTING.md and CLAUDE.md say so.
<!-- SECTION:FINAL_SUMMARY:END -->
