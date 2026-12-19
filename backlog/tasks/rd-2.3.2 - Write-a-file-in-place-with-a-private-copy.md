---
id: RD-2.3.2
title: Write a file in place with a private copy
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T15:19:28Z'
updated_date: '2026-12-19T15:48:52Z'
labels:
  - remote
milestone: m-1
dependencies: []
parent_task_id: RD-2.3
ordinal: 21000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
internal/remote writes an applied change in place (truncate, write, sync), after keeping a private copy of the original in redit's own folder, readable only by the user, and deletes the copy once the write has finished (decision 0004, .claude/rules/safety.md).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 An applied change is written in place, keeping the file's inode, mode and owner.
- [x] #2 A file the user cannot write gets a message naming sudoedit, and is not touched.
- [x] #3 The private copy is made and synced before the file is truncated, is readable only by the user, and is deleted after a finished or undone write; when a failed write cannot be undone, the copy is kept and the message names it.
- [x] #4 A write that fails after truncating puts back the original content and modification time, and the message says the file is unchanged.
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
1. internal/remote/write.go: WriteInPlace opens the existing file for writing without truncating, so a permission problem shows before anything changes; keeps a private copy of the original in redit's copies folder (0700 folder, 0600 file, synced); then truncates and writes through the same open file and syncs it, so inode, mode and owner stay; then deletes the copy.
2. Errors: a permission error stays fs.ErrPermission for output.NoPermission; a failure after truncating is a WriteError naming the kept copy, for output.WriteFailed; a failure before it leaves the file untouched.
3. Tests: content written and copy gone; inode, mode and owner kept (Unix); a read-only file untouched; a failure after truncating keeps the copy (Linux, with /dev/full); run on Windows and in WSL.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
internal/remote/write.go: WriteInPlace(file, original, content, copies) opens the existing file O_WRONLY without O_CREATE or O_TRUNC, so a missing file is not created and a permission problem (fs.ErrPermission) leaves it untouched; keeps the original redit read in a new file made by os.CreateTemp in the copies folder (folder 0700, file 0600, synced and closed before anything else); truncates, WriteAt from offset 0, syncs and closes through the same file, keeping inode, mode and owner; then removes the copy. A failure after opening for writing is a *WriteError naming the kept copy, which output.WriteFailed turns into its line. A copy that cannot be deleted after a finished write is left, as it is private and the edit succeeded; that is the one ignored error, with the reason in a comment. Tested on Windows and in WSL (go run ./internal/dev wsl ./internal/remote): content written and copy removed, a shorter content truncates, a missing file is not created, no copy means no write, and on Unix inode, mode and owner kept, a read-only file refused with fs.ErrPermission and no copy, copy and folder modes 0600 and 0700; on Linux a failure after opening (/dev/full refuses truncation) keeps the copy with the original. The copies folder's place is RD-2.3.4's. DESIGN now says what happens on a failed write; the restore offer on the next run is DRAFT-9. No new dependency.

Review: 2 blockers, 3 bugs, 4 should-fix, 4 nice-to-have. Blocker one changed the design: sudoedit, visudo and BusyBox crontab ignore redit's exit status and install a file whose size or time changed, so leaving a half-written file and printing a cp command (which under sudoedit names a temporary file that is deleted at once) could install a truncated sudoers file. Now a failure after truncating writes the original back through the same open file and restores the modification time with os.Chtimes, and is an UndoneError; only when that fails too is it a WriteError naming the kept copy. Tested for real on Linux: a child test process with a 64-byte file size limit (RLIMIT_FSIZE, SIGXFSZ ignored) fails partway with 'file too large', and the original content and modification time come back, with the copy removed; the paths of replace are tested with a fake that fails on chosen writes or on truncation. Blocker two: remote.WriteProblem maps each error of WriteInPlace to its line (NoPermission naming sudoedit, Missing, NotRegular, WriteUndone, WriteFailed naming the copy, else Problem), with tests. Bugs: the file is opened O_RDWR and the content kept is read through the same open file (capped at 8 MiB), not the earlier read; anything not regular is refused after opening, and O_NONBLOCK keeps a pipe from hanging the open (tested with a FIFO); a failed truncation counts as undone, since nothing changed. Should-fix: the /dev/full test is replaced by the real undo test and the fake; the copies folder must be a real folder owned by the running user (Lstat, not followed) and is set to 0700 (tested with a 0755 folder and a link); DESIGN's two sentences are now one paragraph describing the undo; DRAFT-9 notes that a leftover copy from a finished write must not be offered for restore. Nice-to-haves: DESIGN says links are followed; test helpers moved to helpers_test.go; the immutable-file EPERM case is left, as it is rare and sudoedit is still a fair hint. A Linux test first passed a path through an environment variable, which made gosec trace it into the write code differently per system; the child now runs in the temporary folder with fixed names. Decision 0004 has a dated Update. RD-2.3.4 has notes on signals around the write and the copies folder.

The first notes paragraph and plan step 2 describe the first version (WriteInPlace with an original argument, every late failure a WriteError, the /dev/full test); the later paragraphs supersede them. Second review: 1 blocker, 2 bugs, 4 should-fix, 5 nice-to-have; all done. Blocker: the step after replace is settle(err, kept, restoreTime), tested with the fake and a real kept copy: a write that cannot be undone keeps the copy with the original and names it, an undone one deletes it and restores the time, a finished one deletes it. Bugs: WriteProblem checks WriteError, UndoneError and CopyError before permission errors, so a late EACCES gets the right line (tested); the time restore's error is no longer wrapped, because setting a time needs the owner and, without it, a caller installs the original content, which is harmless; the copies folder's home is corrected in RD-2.3.4's notes. Should-fix: a CopyError gets CopyFailed, which names the file, says it was not changed and names the folder, and EISDIR maps to Folder; WriteUndone, NotRegular and CopyFailed are pinned in output's tests; NotRegular now reads 'is a device, a pipe or another special file'; privateFolder lives once in write.go, with only ownedByMe per system. Nice-to-haves: a failed Stat no longer panics the tests; WriteInPlace refuses a special file with os.Stat before opening it (the open file is checked again); errors.Join is gone. Not done: restoring the time through the descriptor (futimens) before close, as the window is the owner's own and the effect harmless. Criterion 2 was reworded and a criterion for the undo added. Tests pass on Windows and in WSL, including the real undo.

Definition of Done item 7 does not apply yet: the write reaches users with RD-2.3.4, whose changelog entry will cover it.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
internal/remote.WriteInPlace writes an applied change in place, keeping the file's inode, mode and owner, after keeping a private copy of the content it replaces. It refuses files it cannot open for writing (the line names sudoedit) and special files, and a write that fails partway is undone, content and modification time, so sudoedit and visudo never install a broken file; only if that fails too is the kept copy named. WriteProblem gives each failure its line.
<!-- SECTION:FINAL_SUMMARY:END -->
