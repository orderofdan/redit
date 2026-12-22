---
id: RD-32
title: Make Dependabot wait a week before proposing an action release
status: Done
assignee:
  - '@claude'
created_date: '2026-12-22T03:38:11Z'
updated_date: '2026-12-22T09:24:02Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the review of RD-25: check whether Dependabot's cooldown applies to the github-actions ecosystem and add one (for example seven days) so a new action release is some days old before it is proposed; and after Dependabot's first pull request, record in docs/research/github-actions.md whether it read the configuration without errors, whether ** matched the .github paths and CI ran on all three systems, and whether the version comment was updated.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Dependabot waits seven days after an action's release before proposing it, and a test keeps that in place.
- [x] #2 docs/research/github-actions.md records what Dependabot's runs have shown so far.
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

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-22. Dependabot's cooldown applies to the github-actions ecosystem with default-days only (the options reference, read 2026-12-22); .github/dependabot.yml sets default-days: 7 with a comment, and TestDependabotUpdatesActions pins it. Three Dependabot Updates runs on 2026-12-22 read RD-25's configuration without errors and opened no pull request, both actions being current. Review: no blockers or bugs; should-fixes done: the research says which configuration those runs read and lists the cooldown run among what is not yet observed; the title no longer promises the first pull request, which is now DRAFT-33. Nice-to-haves done: CLAUDE.md's Dependabot line, decision 0007's security-update sentence, the three-day default worded as the reference gives it. Docs: research github-actions, decision 0007, CLAUDE.md; CHANGELOG not affected. Manual check after the push: the next Dependabot Updates run succeeds with the cooldown.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Dependabot now proposes an action release only once it is a week old.
<!-- SECTION:FINAL_SUMMARY:END -->
