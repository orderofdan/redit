---
id: RD-3.1
title: 'redit: several files in one session'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-20T18:45:41Z'
updated_date: '2026-12-20T19:16:07Z'
labels:
  - remote
dependencies: []
parent_task_id: RD-3
ordinal: 46000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
sudoedit a b and systemctl edit a b pass several files. redit sends them in one open message, asks once, and writes each file that changed. The protocol already carries several files, up to 40 MiB in one message.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 redit sends every file named in one session, within the protocol's limits, and refuses before sending anything when one of them cannot be edited, naming that file.
- [x] #2 One apply writes each file whose content changed and leaves the others untouched; the messages name every file, and a write that fails for one file says which files were saved and which were not.
- [x] #3 The setting several_files chooses how several files open: "tabs", the default, starts the editor once with every file, and "windows" starts it once per file; an editor that takes one file, such as classic Notepad, always gets a window per file.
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
1. core: nothing new expected; check ParseArgs and limits.
2. remote: read and check every file before sending; send all in one open; one decision; write each changed file, carry on after a failed write, report saved and not saved; outcome failed when any failed.
3. output: messages for several files (Saved per file, unchanged ones, partial failure).
4. local: several_files setting (tabs default, windows); rules gain a one-file flag (classic Notepad); Notepad++ drops -notabbar in tabs mode; Start once or per file.
5. Tests: remote session tests with two files, local launch tests, settings tests, e2e with two files.
6. Docs: DESIGN, SETTINGS, PROTOCOL if needed, CHANGELOG.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
2026-12-20, owner: several files should open either in one window with a tab each (the owner's usual way) or in a window each, both fully supported, chosen in the settings. Default tabs; classic Notepad takes one file per window, so it always gets windows.

2026-12-20, built. redit (internal/remote/session.go): withHelper reads every file first (readTargets): the first file it cannot edit is refused with its line, a file named twice, also through a link (os.SameFile), with output.NamedTwice, and files over proto.MaxTotalSize together with output.TooMuch, all before anything is sent. The session holds targets; one open carries every file; apply checks that the helper returned as many files, decides each (an edited copy that is not text asks again, naming that file), and write() writes each changed file in order. A failed write does not stop the others, since each file stands alone as for sudoedit; a signal stops the writes not yet started. Each file gets its own line (Saved, the write's problem, Unchanged for the rest through the new output.AlsoUnchanged, Cancelled for those a signal stopped); the outcome is failed when a write failed, cancelled when a signal stopped some, so the helper keeps the copies, and the status is 1 then. Names come from the new core.DisplayNames: the base name, or the path as given when two files share a base name, as systemctl edit's override.conf does. OpenTimedOut, HelperStopped, ConnectionClosed, NotOpened and CopyNotRead take the list of names; output.list became output.List for OpenProblem and SessionProblem; OneFileOnly is gone. redit-local: the setting several_files ('tabs', the default, or 'windows', read strictly, kept by SaveEditor and through editor-only problems) gives Settings.WindowPerFile; EditorRule.Start(files, perFile) starts the editor once with every file, or once per file with perFile or for a rule with oneFile (classic Notepad, which takes its whole command line as one name); wait collects every start, and when a later start fails after one succeeded, the folder stays (the editor may save into it) and only the handle is closed. Notepad++ no longer gets -notabbar, so tabs show. The fake editor now appends one record line per start (readStarts). Tests: core TestDisplayNames; remote TestEditSeveralFiles (+3 sent, two saves with a repair, one unchanged), TestEditSeveralFilesOneFails, TestEditSeveralFilesSameName, TestEditRefusesFiles (missing after a good file, named twice, through a link, too large together); output wording for the new and changed lines; local TestStartPerFile, TestHelperSeveralFiles (both modes), settings and SaveEditor cases. Not tested automatically: a signal arriving between two writes (no seam to stop between them); the sshd end-to-end test still edits one file per run, as the socket-level session tests and helper tests cover both halves. Docs: DESIGN (several files, names, partial failure, several_files; Notepad++ arguments), SETTINGS (several_files, the editor_command and rule wording, the example, what the editor choice keeps), CHANGELOG. README, CLAUDE.md, PROTOCOL and the rules were not affected. Manual check for the owner: sudoedit two files you own copies of, for example 'sudoedit /etc/hosts /etc/hostname', and hear that Notepad++ opens one window with a tab for each; then set several_files = 'windows' and hear a window per file.

2026-12-20, after the review: the owner chose all or nothing for several files (asked after explaining that systemctl edit and sudo-rs discard everything on exit 1 while the original sudoedit installs each changed file, and vim's :wqa writes each on its own). This replaces the per-file write described above. remote/write.go: WriteInPlace became WriteAll(changes, copies, stop): prepare opens every file, reads it and keeps its private copy before anything is written (a failure there leaves all untouched); then each file is written in turn unless stop fired; a failed write is undone as before (settle), and putBack writes the originals back over the files already written, with their modification times, through the same open files; discard deletes the copies of untouched files. A BatchError names the file that failed (or ErrStopped and the next file) and NotPutBack, the files whose originals could not be put back (WriteError gained File). session.notWritten prints the failed file's line, output.NotPutBack for each file not put back (with the cp command), then output.NoneWritten for the untouched files, or Cancelled for a signal; outcome failed or cancelled, status 1. Tests: TestWriteAll (written, stopped before the first write, second file missing), TestWriteUndone in Linux now writes a then a too-large hosts under RLIMIT_FSIZE and checks that both are back with their times, TestEditSeveralFilesOneFails (prepare refuses b: b's line, then 'Unchanged: a.conf and c.conf. redit writes all the files or none.'). The other review findings, fixed: oneFile checked for notepad and notepad++; the helper names files with core.DisplayNames, as redit does; the helper's fetch refuses copies over MaxTotalSize together (output.HelperTooMuch, not-read, TestHelperTooMuchTogether); a later editor start that fails after one succeeded now prints HelperKept with KeptNotAllOpened; CopiesStay for several files; CopyNotRead says 'one of your edited copies' for several; SettingsUnknownKeys takes settingsKeys; Settings.withoutEditor; test helpers waitForEditor and openSeveral; names passed into readTargets. Drafted instead: DRAFT-17 (a maximum number of files, the owner to choose) and DRAFT-18 (timeouts for 40 MiB sessions). Not tested automatically: putBack failing (it needs an *os.File whose second rewrite fails), a signal between two writes (the stop check before each write is tested with a signal before the first), and the partial editor start (the same program cannot be made to fail on its second start). Docs, in addition: decision 0004 Update 2026-12-20 (several files, all or nothing), .claude/rules/safety.md, DESIGN (all or nothing, the systemctl example corrected, the fallback's limits), SETTINGS (editor_command with one-file editors), docs/research/local-editors.md Update 2026-12-20 (-notabbar dropped), CLAUDE.md status (M2 under way), README step 5.

2026-12-20, second review: fixed. pending.f is now the openFile interface (rewritable plus Close), so TestPutBack makes one rewrite fail: that file is named with its kept copy, which stays, and the other is put back with its time and its copy deleted. settle takes the pending file and sets WriteError.File. notWritten's lines moved into notWrittenEnd, tested in TestNotWrittenEnd for a signal, a signal with a file not put back, an undone write, an undone write with a file not put back, and one file refused at opening. NotPutBack now says the file may be incomplete, since putting it back truncates it first (also its comment and decision 0004's Update). TestStartPartly starts the fake editor on a good path and a path with a NUL byte, which no system takes in an argument: Start returns a LaunchError and a wait that collects the first editor. Still not tested: the helper's own branch that prints KeptNotAllOpened, because a session's paths cannot hold a NUL byte; and a signal arriving between two real writes, whose handling is the stop check tested before the first write plus the put back tested here.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit edits several files in one session, as sudoedit a b and systemctl edit a b pass them. It checks every file before sending anything and refuses the first it cannot edit, a file named twice, and files over 40 MiB together; it sends them in one message, asks once, and writes every changed file or none (owner, 2026-12-20): a failed write or a signal between writes puts back the files already written, with their times, and redit exits 1 with the helper keeping the copies. Messages name files by base name, or by path when two share one, the same on both sides. redit-local's new setting several_files opens them as tabs in one editor (default; Notepad++ now shows its tab bar) or with 'windows' as a window each; classic Notepad always gets a window each. To try: sudoedit two files, for example sudoedit /etc/hosts /etc/hostname, hear Notepad++ open one window with a tab for each, press C to leave them; then put several_files = 'windows' in settings.toml, restart redit-local run, and hear a window for each. Follow-ups: DRAFT-17 (a maximum number of files) and DRAFT-18 (timeouts for 40 MiB sessions).
<!-- SECTION:FINAL_SUMMARY:END -->
