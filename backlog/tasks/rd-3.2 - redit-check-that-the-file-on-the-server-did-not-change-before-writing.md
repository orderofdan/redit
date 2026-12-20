---
id: RD-3.2
title: 'redit: check that the file on the server did not change before writing'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-20T18:45:42Z'
updated_date: '2026-12-20T19:35:16Z'
labels:
  - remote
dependencies: []
parent_task_id: RD-3
ordinal: 47000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Before writing, redit checks that the file still has the content it sent. When it does not, redit never overwrites silently: it asks the user (.claude/rules/safety.md).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 When the file on the server changed after it was sent, redit does not write it without asking, and the user's edited copy is kept.
- [x] #2 When the file did not change, the write goes ahead as before.
- [x] #3 The question after a conflict takes O to overwrite and C, Escape or Ctrl+C to cancel; Enter and other keys do nothing.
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
1. core: ConflictAnswerOf (O overwrites; C, Escape, Ctrl+C cancel; Enter decides nothing).
2. remote: Ask takes the key reading; AskConflict. WriteAll compares what each file holds, read through the open file, with the Original the change expects; a difference returns a ConflictError naming every such file with what it holds, with nothing written and no copies left; a file already holding its new content is no conflict and is not rewritten.
3. session: on a conflict say output.Conflict(names, files) and ask; O sets each such change's Original to what the file held and writes again, so a newer change is asked about again; C cancels.
4. Tests: core keys; WriteAll conflicts, a second change after the question, identical content; session conflict with O and C, for one file and for one of several (Enter at the conflict question in core only).
5. Docs: DESIGN, safety.md, README, CHANGELOG.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
2026-12-20, owner: when a file changed on the server, redit says so and asks: O writes the edit over it, C cancels and keeps the edited copy; Enter does nothing there, so a habitual Enter cannot overwrite another change.

2026-12-20, built. core.ConflictAnswerOf reads the conflict question's keys: O (either case) is Apply, C, Ctrl+C and Escape cancel as at the first question, Enter and every other key decide nothing, and a chunk of several keys decides nothing. remote: Ask and the new AskConflict share askWith, which takes the key reading. Change gained Original and Overwrite; prepareAll (split out of WriteAll) opens and copies every file, compares what each holds, read through the file it will write, with Original unless Overwrite is set, and returns a ConflictError naming every such file after discarding the copies and closing the files, so nothing is written. session.writeAll loops: on a conflict it says output.Conflict(names) and asks; O sets Overwrite on those files and writes again, asking again should another file have changed meanwhile; C cancels (Cancelled, outcome cancelled, status 1, the helper keeps the copy). Tests: core TestConflictAnswerOf (and the key tables share testAnswers); remote TestWriteAllConflict (two of three files changed: nothing written, no copies left, then written once marked Overwrite), TestEditConflict (O writes over the other change; C leaves it); output wording for one and several files. Enter at the conflict question is tested in core only: two key writes to a pseudo-terminal may arrive as one chunk, which decides nothing, so a session test that presses Enter and then C could hang. Docs: DESIGN (step 5, the prompt, the M2 status), .claude/rules/safety.md, CHANGELOG. Manual check for the owner: run redit on a file you own, and while it is open, change the file from a second SSH session (for example echo x >> FILE); press Enter, hear the question, press Enter again and hear nothing happen, then press C and check the second session's change is still there.

2026-12-20, review fixed. The first version marked a file Overwrite after O and then skipped its check, so a change made while the question waited would have been overwritten silently. Now ConflictError carries Holds, what each file held, and O sets the change's Original to that, so WriteAll still checks, and a file that changed again is asked about again (TestWriteAllConflict covers the second change); Change.Overwrite is gone. A file that already holds its new content is no conflict and is not rewritten, since callers count rewritten bytes as a change (pending.done; putBack skips it and only deletes its copy). output.Conflict takes the number of the session's files: with others besides the changed ones it says O writes all the edits and C cancels all of them. TestEditConflictInOneOfSeveral: only b.conf changed; the question names it; O writes all three, C leaves all three. TestWriteAllConflict now checks every file's content and time after each conflict. Not done: a file that grew past 8 MiB since it was sent is reported as too large rather than as a conflict; it is rare, and O could not write it anyway. Docs, in addition: DESIGN (several files at the question, newer changes, identical content), README status. CLAUDE.md's status already said M2 is under way (RD-3.1).
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Before writing, redit reads each changed file through the file it is about to write and compares it with what it sent. When one changed on the server meanwhile, it writes nothing and asks: 'Problem: nginx.conf changed on the server since redit opened it. Press O to write your edit over it, or C to cancel and keep your edited copy.' Enter does nothing there (owner, 2026-12-20). O writes over exactly what the file held when asked, so a change made during the question is asked about again; C cancels every file of the session. A file that already holds the edit is not asked about or rewritten. To try: open a file you own with redit, change it from a second SSH session (echo x >> FILE), press Enter, hear the question, press Enter again and hear nothing, then press C and check the other change is still there.
<!-- SECTION:FINAL_SUMMARY:END -->
