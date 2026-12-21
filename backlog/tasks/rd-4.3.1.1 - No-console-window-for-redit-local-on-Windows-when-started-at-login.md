---
id: RD-4.3.1.1
title: No console window for redit-local on Windows when started at login
status: Done
assignee:
  - '@claude'
created_date: '2026-12-21T10:36:05Z'
updated_date: '2026-12-21T11:02:29Z'
labels:
  - local
dependencies: []
parent_task_id: RD-4.3.1
ordinal: 63000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
redit-local.exe carries an application manifest with the console allocation policy detached, so Windows 11 24H2 and later give it no console when it is started without one, as from the Run key, while it still uses the console of the shell it is started from (docs/research/login-and-notifications.md). The manifest is cmd/redit-local/manifest.xml, linked in from two .syso objects that a test makes and go test -update writes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 redit-local.exe built by go build and by dist carries the manifest, Windows reads it as the program's manifest, and the program still starts and prints from a console.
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
1. manifest.xml with the detached console allocation policy, as Syncthing ships it.
2. A test that makes the COFF resource objects for amd64 and arm64 from it and compares them with the committed .syso files, -update to rewrite.
3. A Windows test that builds redit-local.exe, reads its manifest with FindResource, and runs it from the console.
4. Docs.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
2026-12-21, built. cmd/redit-local/manifest.xml is Syncthing's manifest, the console allocation policy detached. TestManifestObjects (cmd/redit-local/manifest_test.go) makes a COFF object with one .rsrc section for windows/amd64 (machine 0x8664, relocation IMAGE_REL_AMD64_ADDR32NB) and windows/arm64 (0xaa64, IMAGE_REL_ARM64_ADDR32NB): a resource directory for type RT_MANIFEST (24), name 1, language 0x0409, one data entry whose offset one relocation against the section's symbol makes relative to the image, then the manifest. It compares them with the committed rsrc_windows_amd64.syso and rsrc_windows_arm64.syso; -update writes them. No new dependency or tool: goversioninfo or go-winres could do it, but 70 lines of test code are enough, and committing the objects means every go build of redit-local carries the manifest. TestBuiltProgramHasManifest (Windows) builds the program, reads resource 1 of RT_MANIFEST with LoadLibraryEx, FindResource and LoadResourceData, and compares it with manifest.xml, then runs redit-local log from the console and checks it prints. A first layout with 4 extra bytes in each directory header linked but Windows found no manifest; the read-back test caught it. .gitattributes marks *.syso binary. Not tested automatically: that Windows gives the program no console when started from the Run key or Explorer, since a test that starts it without one could open a window on this PC if it failed; it is a manual check for the owner with RD-4.3.1.2, and Syncthing has shipped the same manifest since June 2026. Docs: DESIGN (the manifest), CLAUDE.md (the -update command), CHANGELOG (a double-click now shows nothing), docs/research/login-and-notifications.md (Update, the manifest as built).

2026-12-21, the owner asked that the no-console behaviour be tested here rather than left as a manual check, and after the review; this replaces the notes above where they differ. TestNoConsoleAtLogin (console_windows_test.go): the test binary, started as a launcher with DETACHED_PROCESS and hidden, so it has no console as Explorer and the Run key have none, starts the program hidden with the flags of each case and checks whether Windows started a conhost.exe as its child. redit-local run (with a key, settings on a free port and notifications none, all in a temporary folder) gets no console started as at login, and none with CREATE_NEW_CONSOLE either, as start in cmd asks; the control, ping, which has no such manifest, started the same way gets one. AttachConsole proved useless as the check: it failed for ping too. The control was first the test binary itself, which carries the manifest too, being built from the same package; ping replaced it. Every start is hidden, and no window, Terminal tab or console host was left (checked with the process list). TestBuiltProgramHasManifest now builds as dist does (-trimpath, -ldflags=-s -w, CGO_ENABLED=0, GOFLAGS empty) for amd64 and arm64 and reads both manifests back with LoadLibraryEx as a data file; then runs cmd /d /s /c with redit-local log inside a pseudo console (CreatePseudoConsole, no window) and checks the exact LogEmpty line arrives there, so a shell's console is still the program's. That harness needed STARTF_USESTDHANDLES with no handles, or the child wrote to go test's redirected handles, and a wait for the text, as ConPTY sends it after the program ends; withVariables replaces APPDATA and LOCALAPPDATA in the environment block, since Windows reads the first of duplicates (one run before this fix read the real LOCALAPPDATA's log, which does not exist, and wrote nothing; the folder was checked). It skips under -update, so a build cannot race the rewrite. The race step of verify links cmd/redit-local's test binary externally with gcc, and that link accepts the objects (verify passed). Docs also: DESIGN (the manifest bullet moved to Files on your computer, start in cmd, the tests, cmd/redit-local's contents), .claude/rules/tests.md (the .syso golden files' place), docs/research/login-and-notifications.md (the Update rewritten with what was tested), RD-4.3.1.2's notes (the manual check at a real login).

2026-12-21, after the third review pass. TestNoConsoleAtLogin runs its cases through t.Run with the program in a field; the launcher waits with testutil.Eventually (the helper listening, or the control's console appearing) instead of a fixed sleep, and lookAt reports whether the program is still running, so a helper that died, for example on a taken port, answers 'not running' and fails rather than passing as having no console. The control, ping, now starts with CREATE_NO_WINDOW, which still gives it a console and a conhost.exe child but no window, so no start in the test can show one. Paths come from local.KeyFile and local.SettingsFile under t.Setenv, and system programs from GetSystemDirectory. Both Windows tests skip under -update. Each architecture is built once (sync.OnceValues into a folder TestMain removes), which took the package's tests from 15 to 3 seconds; inConsole uses testutil.Buffer and testutil.Eventually and closes the console before failing. No process or build folder was left after the runs. Docs also: CHANGELOG (start, Win+R and how to stop such a helper), .claude/rules/tests.md (the test as the one that starts programs with no console). DRAFT-20 records the question of a stop command for a hidden helper. Definition of Done item 5 does not apply: no server file is written.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local.exe now carries a Windows manifest with the detached console allocation policy, so on Windows 11 24H2 and later it gets no console window when started without one, as it will be at login, and still uses the console of the shell it is started from. Tests build it as dist does for amd64 and arm64 and read the manifest back, run it from cmd inside a pseudo console, and start it the way login does, hidden, checking that Windows gave it no console while ping, the control, gets one. Try it: Win+R, the full path of dist\redit-local.exe with log, shows nothing; in a terminal, dist\redit-local.exe log prints as before. Still to check by the owner: a start from the Run key at a real login, with RD-4.3.1.2.
<!-- SECTION:FINAL_SUMMARY:END -->
