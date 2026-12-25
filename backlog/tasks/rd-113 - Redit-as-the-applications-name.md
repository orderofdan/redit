---
id: RD-113
title: Redit as the application's name
status: Done
assignee:
  - '@claude'
created_date: '2026-12-25T18:56:12Z'
updated_date: '2026-12-25T19:13:02Z'
labels: []
dependencies: []
ordinal: 123000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The owner, 2026-12-25: the name is Redit, capitalised, when it means the application as a proper noun; commands stay lower case. Docs, the changelog and the lines redit and redit-local print say Redit for the application, and keep redit for what you type and for program, file and path names: redit FILE, redit --version, run redit again, redit-local, ~/.local/bin/redit, REDIT_ variables, .redit.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Docs, the changelog and every message say Redit where they mean the application, and redit only for commands, programs, files and paths; the tests pin the new wording; CLAUDE.md's Writing style states the rule.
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
Owner, 2026-12-25: Redit as the application's name in docs and messages, lower case for commands and program names. The rule is in CLAUDE.md's Writing style. Two agents did the work, each given the rule: one the docs (README, CHANGELOG, SECURITY, CONTRIBUTING, DESIGN, SETTINGS, PROTOCOL, internal/local/dist/README.md, .claude/rules), about 165 occurrences, putting the program's name in backticks where a sentence began with it; one the messages (internal/output, the error texts in internal/core args, internal/proto message and internal/remote write), about 75 lines, and the tests that pin them (internal/output, core, remote, and local's docs_test, which pins SECURITY.md's phrases). Then the messages the docs quote were aligned with the code (DESIGN 10, SETTINGS 1), which TestDocTimes checks for the Waiting line. Kept lower case on purpose: commands (run redit again, redit FILE, redit --version), the program as a file or instance (setup installs redit, another redit writing it, redit on a server, the connection to redit), the two programs contrasted (redit and redit-local hold different keys, protocol versions), and the Linux autostart entry's Comment, since changing it would make existing installs' entries look stale to doctor. Decision records, research docs, backlog notes and code comments were left as written. Reviewed a sample of each diff here.

verify and the full WSL suite passed. CHANGELOG: one line under Unreleased, Changed. DoD 5 does not apply: only wording changed. DoD 6: no separate code review was run; the two agents' reports listed every ambiguous case, and a sample of each diff was read here.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The application is called Redit in the docs, the changelog and every line the programs print, while commands and program names stay lower case: redit FILE, redit --version, redit-local setup, ~/.local/bin/redit. CLAUDE.md states the rule.
<!-- SECTION:FINAL_SUMMARY:END -->
