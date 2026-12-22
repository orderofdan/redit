---
id: RD-25
title: Keep the pinned GitHub Actions current
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T06:11:58Z'
updated_date: '2026-12-22T03:40:05Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The CI workflow pins actions/checkout and actions/setup-go to commits. Nothing updates them yet; Dependabot for the github-actions ecosystem, or a documented manual check, would keep them current. Suggested by the RD-1.4 review.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Dependabot checks the GitHub Actions the workflow uses each week and opens a pull request when one has a newer release, and a test keeps that configuration in place.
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
Add .github/dependabot.yml for the github-actions ecosystem, weekly, one grouped pull request, commit messages prefixed ci; a test in internal/dev pins its lines; CLAUDE.md's CI bullet and the GitHub Actions research doc say so.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-21. Both pinned actions were current (actions/checkout v7.0.1, actions/setup-go v7.1.0). .github/dependabot.yml has Dependabot check the github-actions ecosystem weekly and open one grouped pull request, with commits prefixed ci; Dependabot updates a commit pin and its version comment together, so TestWorkflowPinsActionsToCommits still holds on its pull requests. TestDependabotUpdatesActions pins the configuration's lines, the group included, and TestIsCode now shows that a change to it runs CI and the full pre-push checks. Review: no blockers or bugs; should-fixes done: the group pinned, these notes, a not-observed sentence in the research doc, a dated Update in decision 0007; nice-to-haves done: one helper to read a file under .github and one to check lines, the TestIsCode case, then pull after a merge in CLAUDE.md, the right citation. The cooldown and recording the first pull request are DRAFT-28. The part of the criterion that Dependabot actually opens a pull request cannot be tested here. Manual check after the push: the repository's Insights, Dependency graph, Dependabot tab shows .github/dependabot.yml checked without errors, and the first Dependabot pull request runs verify on the three systems. Docs: CLAUDE.md, docs/research/github-actions.md, decision 0007; CHANGELOG not affected, since users notice nothing. verify passed.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Dependabot now opens one pull request a week when a pinned GitHub Action has a newer release, and a test keeps its configuration in place.
<!-- SECTION:FINAL_SUMMARY:END -->
