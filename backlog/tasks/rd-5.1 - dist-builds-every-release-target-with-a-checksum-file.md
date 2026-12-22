---
id: RD-5.1
title: dist builds every release target with a checksum file
status: Done
assignee:
  - '@claude'
created_date: '2026-12-22T20:45:36Z'
updated_date: '2026-12-22T20:55:32Z'
labels: []
dependencies: []
parent_task_id: RD-5
ordinal: 73000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
go run ./internal/dev dist all builds redit-local for windows, darwin and linux on amd64 and arm64, each with both redits inside, named redit-local-OS-ARCH (.exe on Windows), and writes SHA256SUMS beside them in the format sha256sum -c reads.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 dist all writes redit-local for the six targets and SHA256SUMS, which sha256sum -c accepts, with redit for both Linux processors built once and inside each, and go version -m shows the commit each was built from.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [x] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
dev: a target type and releaseTargets (windows, darwin, linux on amd64 and arm64); distCommands takes the targets; runDist accepts all; after the builds, all writes dist/SHA256SUMS sorted by name, in sha256sum's format. Tests: the commands for all, the checksum file, the argument. Docs: CLAUDE.md, DESIGN, README's build step.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-22. go run ./internal/dev dist all builds redit for both Linux processors once, then redit-local for windows, darwin and linux on amd64 and arm64 as dist/redit-local-OS-ARCH (.exe on Windows), then writes dist/SHA256SUMS, sorted, in sha256sum's format; an earlier SHA256SUMS is removed before the builds, so a failed build leaves none. The output folder is a parameter (distDir), so the all path is tested in a temporary folder. Checked by hand on this PC: the six programs built, sha256sum -c SHA256SUMS said OK for each, and go version -m showed vcs.revision; the automated tests cover the commands, the checksum file and the messages but not a real build of six programs, which verify's builds for every target already cover. Review: no blockers or bugs; should-fixes done: the old SHA256SUMS removed first, the all path tested through distAll with the output folder as a parameter, all with extra arguments refused in a test, README's build line; nice-to-have done: the full commands compared. Not done: the message's six stays written out, since it is pinned. Docs: CLAUDE.md, DESIGN, README. CHANGELOG: not affected, developer tooling. Notes for RD-5.2 and RD-5.4 added there.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
go run ./internal/dev dist all builds redit-local for the six release targets with redit inside each, and writes SHA256SUMS that sha256sum -c accepts.
<!-- SECTION:FINAL_SUMMARY:END -->
