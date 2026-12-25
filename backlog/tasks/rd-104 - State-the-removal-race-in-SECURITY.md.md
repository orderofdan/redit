---
id: RD-104
title: State the removal race in SECURITY.md
status: Done
assignee:
  - '@claude'
created_date: '2026-12-25T04:32:19Z'
updated_date: '2026-12-25T04:56:54Z'
labels: []
dependencies: []
ordinal: 116000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From an outside review (2026-12-24, finding 3). Removing a file redit made, after a failed write or at R after a crash, checks through the folder opened once that the name still leads to the file redit made, then removes the name; a program that can write that folder can put another file there in between, and that file is removed. No portable call makes the check and the removal one step. Only a program that could delete the file itself can do it, so SECURITY.md states the limit rather than the code change.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 SECURITY.md says that a program able to write the folder can, in the moment between redit's check and its removal, have its own file removed in place of the one redit made.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [ ] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [x] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [x] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
Add the limit to SECURITY.md's What redit cannot promise, after the paragraph on locks; mirror it in safety.md and DESIGN where removal is described; changelog not needed, as nothing redit does changes.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
2026-12-24: SECURITY.md's What redit cannot promise now states that removing a created file is a look and a removal, so a program that can write the folder can have its own file removed in between, which gives it nothing it could not do itself. Checking the claim that no system joins the two found FreeBSD's funlinkat (FreeBSD 13 and later), which does, so the text says Linux and macOS have none and redit does not use FreeBSD's yet; using it is a new draft. Docs updated: SECURITY.md, docs/DESIGN.md (the removal paragraph), .claude/rules/safety.md. No code changed, so the changelog is not affected; no test applies to a sentence in SECURITY.md.

Definition of Done: item 1 does not apply, as the change is a sentence in the docs with no behaviour to test; item 4 does not apply, as nothing redit prints changed; item 2 holds because verify passed on this same code for RD-102 just before, and this change touches only Markdown.

Review (code-reviewer): SECURITY.md's paragraph now names the gap first and the systems after, says a program that can remove or rename files in the folder (the sticky bit stops others) can put another file, a link or an empty folder there, and that that name is removed; its earlier guarantee about removing created files points to the gap. DESIGN's sentence moved after the R paragraph's last sentence, with its reason fixed. The claims are now in docs/research/file-calls-on-open-files.md, with the man pages read (FreeBSD unlink(2) and futimens(2), Linux unlink(2) and utimensat(2), macOS utimes(2)); CLAUDE.md counts it. Decision 0004 has a dated Update for the gap and RD-103. safety.md points to the funlinkat draft, which now says x/sys has no wrapper or number for it and that it needs a folder descriptor os.Root does not give. New drafts for the two findings that need code: leaving a just-made file when its look fails, which removes it by path today, and removing without the AT_REMOVEDIR fallback. Docs updated: SECURITY.md, docs/DESIGN.md, .claude/rules/safety.md, docs/decisions/0004-editor-semantics-and-safe-writes.md, docs/research/file-calls-on-open-files.md, CLAUDE.md.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
SECURITY.md now states that removing a file redit created is a look and a removal, so a program that can remove or rename files in that folder can have something of its own removed in between, which gives it nothing it could not do itself; Linux and macOS cannot join the two, and FreeBSD's funlinkat, which can, is a draft. No behaviour changed.
<!-- SECTION:FINAL_SUMMARY:END -->
