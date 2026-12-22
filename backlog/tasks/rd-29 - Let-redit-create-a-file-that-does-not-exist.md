---
id: RD-29
title: Let redit create a file that does not exist
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T15:28:13Z'
updated_date: '2026-12-22T08:35:01Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
redit refuses a file that does not exist (RD-2.3.1), with the command that creates it, while nano and vim create it. The owner chose on 2026-12-22: redit opens a missing file empty, in a folder that exists, and creates it only when the user applies with content, with the mode the umask gives, as nano does; a cancel or an empty result creates nothing; and REDIT_CREATE=ask makes redit ask before opening a file that does not exist.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 redit FILE for a file that does not exist, in a folder that exists, opens it empty, says it is new, and creates it with the umask's mode only when the user applies with content; a cancel or an empty result creates nothing.
- [x] #2 A file that appears on the server meanwhile is a conflict, asked about as for a changed file, and a session whose write fails removes the files it created.
- [x] #3 With REDIT_CREATE=ask, redit asks before opening a file that does not exist; only Y goes on, and C cancels with nothing opened; another value is said, and redit does not ask.
- [x] #4 A file in a folder that does not exist is refused with a line that names the folder and the command that makes it.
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
1. core: CreateAnswerOf (Y applies, C cancels, Enter nothing), sharing ConflictAnswerOf's code. 2. output: Opened names new files; NewFileAsk; MissingFolder; Missing reworded for a file gone at write time; UnknownCreateSetting. 3. remote: target.isNew from readTargets when the folder exists and may be written; Change.New; prepare creates with O_CREATE|O_EXCL, 0666 before umask, only when there is content; putBack, settle and discard remove created files; a file that exists by then goes the normal way, a conflict. 4. Editor.CreateAsks from REDIT_CREATE in main; ask in Edit before connecting. 5. Tests in core, output, remote (Linux). 6. Docs: DESIGN, SETTINGS, safety rule, decision 0004 Update, CHANGELOG, README.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-22. A file that does not exist, in a folder that exists and that the user may write and search, opens empty: redit says New before the Opened line, sends empty content, and creates the file only when the user applies with content (core.Decide finds no change for an empty result, so Unchanged and no file), with O_CREAT|O_EXCL and mode 0666 less the umask. A New file that is there by the write appeared meanwhile: a link there is refused (ErrLinkAppeared, its own line), anything else is opened with O_NOFOLLOW and is a conflict even when empty until the user agreed (Change.Agreed, set with Original on O). Every failure, stop or put-back removes the files WriteAll created (abandon, settle, putBack through uncreate), and only while the name still leads to the file it made, compared while it is open; another file there gets its own line with no rm step (NotMade), one already gone counts as removed. A folder gone at write time gets the MissingFolder line. REDIT_CREATE=ask asks before connecting, only about files that can be created, so the helper's open deadline does not run during the question; Y goes on, C cancels with nothing opened, Enter does nothing (core.CreateAnswerOf, sharing ConflictAnswerOf's code). asks() reads both asking variables. A link to nothing, a folder that does not exist, and a folder that may not be written each get their own refusal; the same new file named twice, also through a linked folder, is NamedTwice. Missing now only says a file gone at write time. New and Create are new status words. Reviews: first pass, one blocker and two bugs, all fixed: a New file whose name was taken fell back to the ordinary open, which followed links and matched an empty file to the nil original, so an empty file or a planted link could be written without the question; a link with content became an ordinary conflict that O wrote through; a folder gone at write time had the wrong line. Its should-fixes are done: uncreate checks identity, mayCreate asks only about creatable files, tests for the conflict-path removal, the unwritable folder and REDIT_CREATE's unknown value, SETTINGS, one rm wording, the nil-info panic. Second pass on the fixes: its bug fixed, a NotMade case advised rm of another program's file; should-fixes done: a created file already gone, the WriteAll comment, tests that O_NOFOLLOW refuses a link and that an existing file through a link is still written; nice-to-haves done: compare while open, the conflict test's status, write and search on the folder, sameAs through a linked folder. Left: a New file that appears and vanishes between create and open says Missing, which is odd but writes nothing. The test with the empty file that appeared fails without the fix. Drafts: DRAFT-31 (Created and Not created wording, the owner's choice), DRAFT-32 (a folder that is a file). Docs: DESIGN, SETTINGS, README, .claude/rules/safety.md, decision 0004 Update, CHANGELOG. Manual checks for the owner: on the server, redit ~/rd29-new.txt opens empty in Notepad++, typing a line and pressing Enter creates it with mode 644 under umask 022; C, and an empty save, create nothing; REDIT_CREATE=ask redit ~/rd29-new.txt asks first. Tests passed here, in WSL with the end-to-end tests, and verify.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit opens a file that does not exist, says it is new, and creates it only when you apply with content, never through a link or over a file that appeared meanwhile without asking; REDIT_CREATE=ask asks first.
<!-- SECTION:FINAL_SUMMARY:END -->
