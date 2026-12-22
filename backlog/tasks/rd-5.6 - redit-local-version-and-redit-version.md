---
id: RD-5.6
title: redit-local version and redit --version
status: Done
assignee:
  - '@claude'
created_date: '2026-12-22T20:48:17Z'
updated_date: '2026-12-22T21:12:10Z'
labels: []
dependencies: []
parent_task_id: RD-5
ordinal: 78000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner, 2026-12-22: a version command would be useful. redit-local version and redit --version say the release version from the tag, such as 0.1.0, and the commit, or that it is a build from an untagged checkout; doctor names redit-local's version. redit is run as an editor, so only the exact first argument --version is the option, and ./--version still opens a file of that name.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 redit-local version and redit --version print the version and commit read from the program's build information, pinned in tests, and a development build says so.
- [x] #2 doctor names the version of redit-local it runs.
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
core: Build{Release, Commit, Modified} from debug.BuildInfo: a release only for an exact vX.Y.Z main version, the commit's first 12 characters, modified from vcs.modified. output: Version(program, Build), status word Version. local: version and --version commands, doctor's first line, the usage line. remote: redit --version as the only argument, before anything else. Tests: core table, output pins, Main for both programs, doctor. Docs: README, DESIGN, CHANGELOG.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-22 at the owner's request. core.BuildOf reads the build information Go stamps: a release only for an exact vX.Y.Z main version with nothing uncommitted, otherwise a development build, with the commit's first 12 characters and whether there were uncommitted changes. redit-local version and --version, and redit --version as its one argument, before anything else, say output.Version's line, with Version as a new status word; doctor says it first. Checked by hand: a go build of each, redit-local on Windows and redit in WSL, said Version: ... development build, commit fe438bcd5973 with uncommitted changes. The release line can only be seen on a build from a tag; RD-5.2 will check it in the workflow. Review: no blockers or bugs. Should-fixes done: DESIGN's lines on the two programs, on redit taking only file names, and on refused options; redit --version beside files has a line of its own, pinned; these notes. Nice-to-haves done: the remote test checks the line's start rather than rebuilding it; DESIGN says a prerelease tag is a development build. Not done: sharing the two-line reading of build information between the two programs, below the duplication threshold; checking doctor HOST says the line once, since check runs once and both doctor tests go through it; saying the version when doctor cannot find its files, a rare path where the problem line is what matters. Docs: DESIGN, README, CHANGELOG.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local version, redit-local --version and redit --version say the release or a development build and the commit; doctor says it first.
<!-- SECTION:FINAL_SUMMARY:END -->
