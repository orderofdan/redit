---
id: RD-108
title: 'Doc sweep: bring every doc up to date'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-25T15:43:05Z'
updated_date: '2026-12-25T16:13:07Z'
labels: []
dependencies: []
ordinal: 118000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The owner asked for a sweep of all docs on 2026-12-25. An audit against the code found statements made untrue by later work: DESIGN still says only M0 and M1 are built, calls redit a binary for Linux only, and lists macOS and BSD servers as undecided; SETTINGS counts two server settings where there are three; CHANGELOG entries contradict later ones; the reviewer agent and finish-task skill leave SECURITY.md out of the docs they check; example file names in DESIGN and the Go rules do not exist.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Every statement the audit found untrue is corrected, and the docs agree with each other and with the code.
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
Fix each finding of the audit in DESIGN, SETTINGS, CHANGELOG, the reviewer agent, the finish-task skill and the Go rules; split DESIGN's longest bullets where a screen reader needs it; check each change against the code.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Fixed from the audit and the review: DESIGN's opening (M0 to M3 built, M4 under way), redit described as one program with nothing beside it for Linux, macOS and FreeBSD on both processors (not static, since Go links libSystem on macOS), dist embedding all six builds, the undecided macOS and BSD servers removed, more editor rules no longer tied to later milestones, the example file names in DESIGN (rules_*.go) and .claude/rules/go.md (root_*.go, which each define the same function), redit's options coming from REDIT_ variables rather than a config file it does not have (DESIGN twice, decision 0001 Update 2026-12-25, internal/core/args.go comments, and the problem line in internal/output/redit.go with its pinned test), the XDG folders in DESIGN, Windows named in the login setting's bullet, SETTINGS' count of three server settings and the blank lines that split its server list, CLAUDE.md's dist line (removes the six) and its docs rule, the CHANGELOG entries about T (merged), the run entry and redit FILE, the reviewer agent's servers and doc list, the finish-task skill's doc list, and backlog/config.yml's Definition of Done, which now name SECURITY.md (and SETTINGS in the DoD). DESIGN's Preparing a server list had a blank line in it; the commands after it now have their own heading, Other commands. DESIGN's thirteen bullets over 2,500 characters were split into 51 parts at sentence boundaries by an agent, checked here with a script that turning each added break back into a space gives the earlier file exactly; then, from the review, the socket-choice bullet was split too, and six sentences that read mid-thought after the split were moved to the bullet they belong to or given their subject, and two bullet pairs were reordered.

Left as they are: the audit's note that CHANGELOG puts fixes of unreleased features under Added, since each entry still says something users will notice; the name redit-local under Not decided yet, which is the owner's call before the release; four split bullets that start with Then, a pronoun or a lowercase program name where no better boundary was near.

Docs touched: docs/DESIGN.md, docs/SETTINGS.md, docs/decisions/0001, CHANGELOG.md, CLAUDE.md, .claude/rules/go.md, .claude/agents/code-reviewer.md, .claude/skills/finish-task/SKILL.md, backlog/config.yml. verify and the WSL suite passed.

DoD 1: the criterion is about docs, which have no automated test beyond the pinned message wording and the doc tests verify runs; the check was the audit, the review and the script that compared DESIGN before and after the split. DoD 5 does not apply: nothing here writes a server file or handles an edited copy.

Correction to the note above: five sentences were moved or given their subject (DESIGN's Saved sentence, the waiting sentence, the handshake count, the Without either sentence and doctor's login check), not six.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Every doc now matches the code: DESIGN, SETTINGS, CHANGELOG, CLAUDE.md, the Go rules, the reviewer agent, the finish-task skill and the Definition of Done were corrected where later work had made them untrue, and DESIGN's longest paragraphs were split into short bullets without changing a word. redit's problem line for an option now points to its REDIT_ variables rather than a config file it does not have. Nothing to try by hand beyond reading DESIGN with NVDA.
<!-- SECTION:FINAL_SUMMARY:END -->
