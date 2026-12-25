---
id: RD-110
title: CONTRIBUTING.md for outside contributors
status: Done
assignee:
  - '@claude'
created_date: '2026-12-25T18:13:20Z'
updated_date: '2026-12-25T18:18:15Z'
labels: []
dependencies: []
ordinal: 120000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The owner wants pull requests from others (2026-12-25), each written in the repo's style and passing the checks its hooks and rules enforce, based on the latest main; a sign-off line is optional. The rules so far live in CLAUDE.md and .claude/rules, written for the agent; CONTRIBUTING.md gives them to people arriving from GitHub, linking rather than copying.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 CONTRIBUTING.md says how to report bugs and security problems, set up, run the checks, and what a pull request must meet: the repo's style and rules, passing verify, docs in the same change, Conventional Commits, based on the latest main, GPL-3.0-only, sign-off optional.
- [x] #2 The README links to it.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, docs/SETTINGS.md, SECURITY.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [x] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Wrote CONTRIBUTING.md: reporting (security privately, bugs with version and doctor output, screen reader reports), before you start (an issue first for features, which parts of CLAUDE.md apply to contributors, the rule files, no backlog task needed), setting up (Go, Git, a C compiler for the race detector on Windows and Linux, setup, the required hooks, verify, --fast, the end-to-end tests and the wsl command), what a pull request must meet (the repo's style and rules, safety, output written to be heard, tests, docs in the same change, no personal details, rebased on the latest main, Conventional Commits, CI, a plain description), and the license with an optional sign-off. The README's Working on redit now links to it instead of repeating the setup, and CLAUDE.md's Where things are names it. Test: TestLicenseIsGPL3Only now checks that CONTRIBUTING.md names GPL-3.0-only and that the README links to it; the rest was checked by reading, and by the reviewer against internal/dev, .githooks, verify.yml and the rule files. Review: the blocker (no test), both bugs (setup's sudo offer, the C compiler) and all should-fix items fixed. The issue-first request for features is worded as a request, not a rule; the owner may want it stricter or dropped. DoD 5 does not apply. No CHANGELOG entry: nothing users of redit notice.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
CONTRIBUTING.md tells outside contributors how to report problems, set up, run the checks, and what a pull request must meet: the repo's own style and rules, passing verify, docs in the same change, no personal details, rebased on the latest main, Conventional Commits, GPL-3.0-only, sign-off optional. The README links to it.
<!-- SECTION:FINAL_SUMMARY:END -->
