---
id: RD-7
title: Offer to set VISUAL and EDITOR to redit in the server's shell profile
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T20:01:18Z'
updated_date: '2026-12-20T00:50:45Z'
labels: []
milestone: m-1
dependencies:
  - RD-9
ordinal: 34000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
DESIGN says setup offers to set VISUAL and EDITOR to ~/.local/bin/redit in the server's shell profile, so git, crontab and sudoedit open files in redit. RD-2.5.4 does not do it yet. setup lists it as one more change, asks, writes a marked block like the SSH config's, and a second run changes nothing.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 setup offers to set VISUAL and EDITOR in the server's shell profile, writes them only when asked, and changes nothing on a second run.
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
Research in docs/research/shell-startup-files.md. Subtasks: RD-7.1 the profile choice and block in core; RD-7.2 the probe reports the login shell and the startup files, and the install script writes the chosen one in place; RD-7.3 setup asks, writes, and changes nothing on a second run, with the end-to-end test checking a login gets EDITOR.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Owner's decision (2026-12-19): build the terminal-editor fallback first (RD-9), so that a server with EDITOR set to redit still lets git, crontab -e and sudoedit work when no redit-local answers. Then setup can set EDITOR always.

Research (2026-12-19): docs/research/shell-startup-files.md. bash gets its login file (the first of .bash_profile, .bash_login and .profile, else .profile), zsh gets .zshenv, sh-like shells get .profile, fish gets conf.d/redit.fish, and other shells are not offered. The path is written bare and must be plain, with no spaces. With bash, ssh HOST cmd does not get the variables, because Debian's .bashrc returns early.

First review of RD-7 (2026-12-19): two blockers, five bugs and nine should-fix items, all fixed:
- Tests of the real scripts for a linked .bash_profile, a failed write over a new file (removed), a failed restore (the copy kept and named), a file changed after the probe (left untouched), an unwritable file, and the 256 KiB limit at both sides (TestInstallStartupThroughSSH, TestInstallStartupFails, TestInstallStartupChanged, TestProbeStartupFiles).
- setup no longer offers VISUAL and EDITOR when redit will not be there or is not this one (StartupNoRedit), nor when ~/.redit stays open to others (StartupDirOpen).
- A startup file with Windows line endings is refused, because the shell would keep the carriage return in the path.
- The write stages in a private folder that mktemp -d makes for each run in ~/.redit. The cleanup restores only from this run's copy, through the copied flag. When the restore fails, the copy is kept and named, with exit status 5 and output.StartupNotRestored.
- The write is synced.
- No Skipped line after a stop at an earlier question.
- The probe reports an unwritable startup file, and treats one that changed while it read it as unreadable.
- ServerChanged, ServerScriptFailed and SetupCancelled were reworded to be true for a file written in place.
- The broken-block and not-plain-text lines match the config's and give the right next step. The 256 KiB limit comes from core.MaxStartupFile through proto.SizeText.
- One helper, startupAnswer, writes the probe's startup lines in tests.
- The end-to-end test runs setup a second time and gets Unchanged.
- Docs: decision 0004 has an Update on the startup file; DESIGN describes the probe's new parts and the write; the research doc corrects the fish note and lists ZDOTDIR, XDG_CONFIG_HOME and early exits as not handled.
Not taken: SetupPartly's wording when the only declined change is the startup file, and SetupUnchanged right after a Skipped line, which read acceptably.

Second review of RD-7 (2026-12-19): no blockers or bugs. Fixed:
- The skip lines for a declined redit install or an open ~/.redit now say to run setup again and agree.
- keptCopy gives "" when the script's last line does not name the copy, and output.StartupNotRestored then names the file old in a startup folder. Both say to delete that folder afterwards.
- decode takes a quoted target, and writeStartup uses it.
- The old text's copy is checked against the probe's checksum before the file is overwritten.
- TestSetupStartup checks the 'was' checksum.
- The startup tests run in dash and bash --posix, and in busybox sh where present.
- The broken-markers phrase is shared with the config's line, reworded.
- TestKeptCopy is new, and the probe test has a file of exactly 256 KiB.
- The RD-7.2 and RD-7.3 notes are corrected.
Accepted: the folders made for a new fish file stay when its write fails, and the script's own kept line on standard error has no status word, as its other lines do.

CI on 9dd4cce failed on Linux: under busybox sh, which the Ubuntu runner has and WSL does not, the startup failure cases saw a successful write. busybox's sh runs its own cat applet rather than the failing cat the test puts on PATH, so no failure was made. The write case passed under busybox. The failure cases now skip under busybox with that reason; dash and bash --posix still run them.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local setup now offers to set VISUAL and EDITOR to the installed redit in the startup file your login shell reads on the server: the first of .bash_profile, .bash_login and .profile for bash, .zshenv for zsh, .profile for sh-like shells, or conf.d/redit.fish for fish (docs/research/shell-startup-files.md). It writes setup's marked lines in place, keeping the file's inode, mode and links, through a private folder in ~/.redit, and puts the old text back, or keeps and names it, if the write fails. A second run changes nothing. It skips with a Skipped line saying why, and what to do instead, for an unknown shell, a home path with a space, a file it cannot read or write, one larger than 256 KiB or not plain Unix text, broken markers, a redit that will not be there, and an open ~/.redit. To try it: dist/redit-local setup HOST, agree to the startup file change, then log in with ssh HOST and run git commit or sudoedit FILE. Still for the owner: that NVDA reads the new Change and Skipped lines well, on a real server.
<!-- SECTION:FINAL_SUMMARY:END -->
