---
id: RD-1.4
title: CI on Linux, Windows and macOS
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T01:54:47Z'
updated_date: '2026-12-19T13:48:24Z'
labels:
  - ci
milestone: m-0
dependencies: []
parent_task_id: RD-1
ordinal: 5000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A GitHub Actions workflow that runs verify on Linux, Windows and macOS, so the local helper is checked on every system it supports.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The workflow runs go run ./internal/dev verify on ubuntu-latest, windows-latest and macos-latest.
- [x] #2 Commits that only touch docs or the backlog do not start it.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [ ] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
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

The owner chose a GitHub repo for CI (orderofdan/redit). The first run on the private repo did not start because of the account's billing, so the owner made the repo public, where standard runners are free. At the owner's request, local details in docs, code comments and a task note (the Windows user name in paths, the computer name and the repo's folder) were replaced with placeholders in every commit, and the GitHub repo was deleted and recreated so that the old commits are gone from GitHub too; a check by commit ID confirmed it. The run on the clean history passed on ubuntu-latest (about 2.5 minutes), macos-latest (4 minutes) and windows-latest (4.5 minutes). A force push of main did not start a run, which the research notes record. AC2 is checked by pushing the commit that finishes this task, which only changes Markdown, docs/ and backlog/, and confirming no run starts. Docs updated: CLAUDE.md (a CI line under Commands), docs/research/github-actions.md (dated update with measured times), decision 0007 (dated update). CHANGELOG is not affected.

Review by the code-reviewer agent: no blockers or bugs, 3 should-fix, 6 nice-to-have. Fixed: docs/DESIGN.md no longer lists GitHub hosting as undecided and says the repo is public while the license is still open; cancel-in-progress now applies to pull requests only, so every push to main gets a full result, with the reason corrected in the research note; the force-push observation is marked as seen once, cause unknown, unverified; the job has timeout-minutes 20; a new test checks that every action is pinned to a full commit with its version, and the workflow test is split so a failure names the property; CLAUDE.md says push or pull request, and lists the GitHub CLI 2.100.0 under Machines; the research note's Not tested section points to the update; the task description no longer waits for a repo decision. Skipped: one YAML anchor for the two paths-ignore lists, because the test already keeps both lists equal to each other and to isCode, and anchors in workflows were not researched. Drafts created: DRAFT-5 (keep the pinned actions current) and DRAFT-6 (pre-push skipping docs-only pushes, needs the owner's view). The license is a question for the owner.

AC1: run 50494571509 on commit dfee1df passed on ubuntu-latest, windows-latest and macos-latest. AC2 is checked by the next commit, which changes only this task file.

The owner agreed to pushes without asking (2026-12-19): .claude/settings.json moves git push from ask to allow, and CLAUDE.md and the finish-task skill say so.

AC2: commit 0e87c29 changed only this task file and started no run, while the code commits e367537 and dfee1df each started one. Definition of Done item 4 does not apply: this task adds no message; the workflow prints verify's own lines. Item 5 does not apply: no user's file is involved. Item 7 does not apply: nothing a redit user sees changed.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
A GitHub Actions workflow (.github/workflows/verify.yml) runs go run ./internal/dev verify on ubuntu-latest, windows-latest and macos-latest for pushes to main and pull requests, and skips commits that only change Markdown, docs/ or backlog/. Actions are pinned to commits, jobs stop after 20 minutes, and only pull request runs are cancelled by newer pushes. The repo is public at github.com/orderofdan/redit, where runs are free. To see results: gh run list and gh run watch. Still open for the owner: choosing a license now that the code is public.
<!-- SECTION:FINAL_SUMMARY:END -->
