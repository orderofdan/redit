---
id: RD-2.7
title: The owner's first edit
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T01:55:17Z'
updated_date: '2026-12-20T03:42:15Z'
labels:
  - docs
milestone: m-1
dependencies: []
parent_task_id: RD-2
ordinal: 16000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The owner installs redit with setup, then edits a file they own and a root-owned file through sudoedit on one of their Linux servers, from Windows with Notepad++, and reports how it sounded with NVDA.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The owner edited and saved a file they own.
- [x] #2 The owner edited a root-owned file through sudoedit.
- [x] #3 The owner's notes on wording are turned into tasks or fixes.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [ ] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [x] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [ ] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
2026-12-19: the owner found that the README's step 2 did not say the settings folder and file must be made by hand; %APPDATA%\redit did not exist. README (Trying it) and docs/SETTINGS.md now say so and give the PowerShell commands for Notepad++.

2026-12-19: the owner reported that the first edits worked on one of their Linux servers, from Windows with Notepad++ and NVDA: redit FILE on a file they own, saved with Enter; sudoedit on a root-owned file; git commit and crontab -e with redit as EDITOR; and a cancelled edit that left the file as it was. Asked how the lines sounded with NVDA (Opened, Saved, Cancelled, the Enter prompt, setup's Change and Skipped lines), the owner answered that all were fine, so there are no wording notes to turn into tasks. These are manual checks by the owner, which cannot be automated tests here; the end-to-end tests (RD-2.6) cover the same paths through a local sshd. Docs updated: CLAUDE.md (status: M1 done) and README (status). No code changed, so verify, review, the printed wording and the write rules are unchanged from b72a1d9, which passed verify and CI; CHANGELOG is not affected.

Definition of Done: item 2 (verify) is not ticked because this task changed no code, only two status lines in CLAUDE.md and README; verify last passed on b72a1d9. Item 6 (reviewer) is not ticked because there was no code change to review. Item 7 (CHANGELOG) is not ticked because nothing users notice changed.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The owner's first edits on a real Linux server worked from Windows with Notepad++ and NVDA: their own file, a root-owned file through sudoedit, git commit and crontab -e, and a cancelled edit. NVDA read every line well, so there were no wording changes. CLAUDE.md and README now say M1 is done.
<!-- SECTION:FINAL_SUMMARY:END -->
