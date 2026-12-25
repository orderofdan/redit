---
id: RD-5.2
title: 'Release workflow: a tag builds and publishes a GitHub release'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-22T20:45:36Z'
updated_date: '2026-12-25T17:37:29Z'
labels: []
dependencies: []
parent_task_id: RD-5
ordinal: 74000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner, 2026-12-22: releases are made by GitHub Actions when a tag such as v0.1.0 is pushed: verify, dist all, then a GitHub release with the six programs and SHA256SUMS. Unsigned (owner, 2026-12-22). A decision record says why.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Pushing a tag vX.Y.Z runs verify and publishes a release holding the six programs and SHA256SUMS; a test keeps the workflow's targets equal to dist's.
- [x] #2 A decision record covers publishing through GitHub Actions on a tag, unsigned.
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
release.yml on tags vX.Y.Z: calls verify.yml (which gains workflow_call) on the three systems, then on Linux checks out with tags, runs dist all, checks the built redit-local says the tag's version and commit, takes the notes from CHANGELOG through a new dev command (notes TAG, which fails without a section), and runs gh release create with the six programs and SHA256SUMS. Tests pin the workflow's lines and its files against releaseTargets, and every action pinned in both workflows. Decision 0015; research Update; CLAUDE.md, DESIGN.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
From RD-5.1's review: upload the files releaseTargets names and SHA256SUMS, not dist/*, since a local dist/ can hold other builds; a test keeps the workflow's list equal to releaseTargets.

From RD-5.6's review: after dist all on the tag, run the linux-amd64 redit-local's version and fail unless it says Version: redit-local X.Y.Z for the pushed tag, which catches a checkout without the tag, a changed tree, or VCS stamping turned off; nothing else tests stamping from a real tag.

Built 2026-12-22. verify.yml gained workflow_call; release.yml runs on tags vX.Y.Z, calls verify on the three systems, then on Linux checks out all history and tags, takes the notes with go run ./internal/dev notes TAG (new: the body of CHANGELOG.md's section for that version, problems on the error output so they reach the log, failing without one), runs dist all, checks that redit-local-linux-amd64 version says the tag's version and commit, saying both when it does not, and publishes the six programs and SHA256SUMS, named one by one, with gh release create --verify-tag. Checked here in a separate full clone: Go stamps vX.Y.Z from a lightweight and from an annotated tag on HEAD, and a development build without one. A slip while checking it: a first clone failed and the commands after it ran in this repo, making a local tag v0.0.8 and a built rl.exe; neither was pushed (git ls-remote showed no tags), both were deleted at once, and the check was redone in a full clone with the commands stopping if the change of folder failed. Review: bugs fixed: notes' problems went to its output, which the workflow sends to the release; decision 0015 described README instructions RD-5.3 has not written. Should-fixes done: the pin check covers every uses: line but this repo's own workflows; the test builds the version line from output.Version; the version step says what it expected; msgNoNotes says how to tag again, since the workflow finds it after the tag is pushed; runNotes is tested for found, missing, no changelog and its arguments, with each stream; DESIGN's M4 line names decision 0015. Nice-to-haves done: one versionHeading for the parser and the message; releaseNotes gives a bool; notes before dist, so a missing section stops before the builds; the heading read as [0.1.0] rather than with its hashes. Research: Update in docs/research/github-actions.md. Docs: CLAUDE.md, DESIGN, decision 0015. AC 1 is left unticked: that pushing a tag publishes a release can only be seen on the first release, RD-5.5; the workflow's lines and files are tested. CHANGELOG: nothing users notice until RD-5.5 publishes.

2026-12-25: the v0.1.0 tag ran release.yml (run 51816597451): verify passed on Linux, Windows, macOS and FreeBSD, the version check passed, and the release holds the six programs, SHA256SUMS and the two install scripts. The macOS job was cancelled twice for lack of Apple Silicon runners ('The job was not acquired by Runner of type hosted even after multiple attempts') and passed on the third rerun.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Pushing a tag vX.Y.Z runs .github/workflows/release.yml: verify on three systems, notes from CHANGELOG, dist all, a version check, and a GitHub release with the six programs and SHA256SUMS, unsigned (decision 0015). Its first live run is the first release, RD-5.5.
<!-- SECTION:FINAL_SUMMARY:END -->
