---
id: RD-1.4
title: CI on Linux, Windows and macOS
status: In Progress
assignee:
  - '@claude'
created_date: '2026-12-19T01:54:47Z'
updated_date: '2026-12-19T04:57:51Z'
labels:
  - ci
milestone: m-0
dependencies: []
parent_task_id: RD-1
ordinal: 5000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A GitHub Actions workflow that runs verify on Linux, Windows and macOS, so the local helper is checked on every system it supports. It runs once the owner decides on a GitHub repo.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The workflow runs go run ./internal/dev verify on ubuntu-latest, windows-latest and macos-latest.
- [ ] #2 Commits that only touch docs or the backlog do not start it.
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
1. Research GitHub Actions for this repo: current actions/checkout and actions/setup-go versions, a C compiler for the race detector on windows-latest, caching the three go.sum files, paths-ignore, and the minutes a private repo gets on each system. Save it in docs/research/github-actions.md.
2. Write .github/workflows/verify.yml: a matrix of ubuntu-latest, windows-latest and macos-latest running go run ./internal/dev verify, skipped for commits that only touch docs, Markdown or backlog/.
3. Add a test in internal/dev that pins the workflow's systems, command and ignored paths.
4. Push, watch the run on each system with gh, and fix what fails on Linux or macOS.
5. Push a docs-only commit and check that no run starts.
6. Update CLAUDE.md, DESIGN, decision 0007 and the research notes.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Research is in docs/research/github-actions.md: action versions pinned to commits, gcc on PATH on the Windows runner, setup-go reading the toolchain line, paths-ignore behaviour and the cost on a private repo (12 dollars of compute a month on GitHub Free; macOS costs about ten times Linux per minute). The workflow is .github/workflows/verify.yml, and internal/dev/workflow_test.go pins its systems, command and ignored paths, and checks that the ignored paths are files the stop hook does not count as code. No new dependency: the test reads the YAML as text.
<!-- SECTION:NOTES:END -->
