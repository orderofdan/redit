---
id: RD-5.7
title: Install scripts in each release
status: Done
assignee:
  - '@claude'
created_date: '2026-12-25T15:11:37Z'
updated_date: '2026-12-25T16:07:10Z'
labels: []
dependencies: []
parent_task_id: RD-5
ordinal: 117000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The owner found the README's install commands convoluted (2026-12-25) and chose install scripts: install.sh for macOS and Linux and install.ps1 for Windows, published with each release, so installing and updating is one line. The scripts download redit-local for this computer and SHA256SUMS from the latest release, check the program against it, install it where the README's commands did, and put the folder on PATH on Windows or say how on macOS and Linux.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 curl -fsSL .../install.sh | sh installs redit-local for this macOS or Linux computer into ~/.local/bin after checking SHA256SUMS, installs nothing when the checksum differs or a download fails, and says how to add ~/.local/bin to PATH when it is missing.
- [x] #2 irm .../install.ps1 | iex installs redit-local.exe into %LOCALAPPDATA%\Programs\redit after checking SHA256SUMS, adds that folder to the user's PATH once, keeping its other entries as they are, installs nothing when the checksum differs or a download fails, and never closes the PowerShell window it runs in.
- [x] #3 The release workflow publishes both scripts, and the README installs and updates with them.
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
1. install/install.sh and install/install.ps1, each wrapped so a cut-off download runs nothing and the PowerShell one never exits the window. 2. Tests in package install with the test binary as a fake curl: sh on Unix, PowerShell on Windows, the registry PATH case in CI only, restoring the value. 3. release.yml attaches both scripts; the workflow test checks it. 4. README rewritten around the one-line installs; decision 0018; SECURITY, DESIGN, research doc, CHANGELOG.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built install/install.sh and install/install.ps1, published by release.yml beside the programs (decision 0018). Each downloads redit-local for this computer and SHA256SUMS from releases/latest with curl --proto =https --tlsv1.2, compares the checksum itself, and installs where the README's commands did. install.sh writes a new name and renames it over redit-local, removes the new name and its temporary folder on any exit, finds arm64 under Rosetta with sysctl, needs sha256sum or shasum and says so when neither is there, and gives the PATH line for the startup file the login shell reads (zsh's .zprofile, or the first of .bash_profile, .bash_login and .profile, defaulting to .bash_profile on macOS and .profile on Linux), saying to log out and in on Linux, since terminals there start no login shell, and to open a new Terminal window on macOS. install.ps1 runs in one script block, never calls exit, runs curl with ErrorActionPreference Continue so its errors stay its own in every host, reports any failure as one Problem line, adds the folder to the registry PATH as an expandable string and to the session's PATH.

Tests (package install, test-only): the test binary is the fake curl, which checks its arguments and the release URL and serves a fake release from a temporary folder; a proxy that answers nothing keeps a real curl from reaching the network, and each run gets its own GOCOVERDIR, since under -cover the fake curl writes coverage data on exit and parallel runs raced on one file. install.sh is read from a pipe with only the tools it runs on PATH: every PATH advice case, sha256sum and shasum, an earlier program, the four release failures, another system, another processor, no checksum tool, no temporary folder, an unwritable ~/.local/bin, and a script cut short. install.ps1 runs in powershell.exe 5.1 and pwsh 7.7.1: the four release failures, an earlier program held open, and a script cut short, each checking that the session goes on. TestPowerShellInstalls, which lets the script add to the user's registry PATH, runs only when GITHUB_ACTIONS is true and puts the value back; on this PC it skips, so AC 2's installing and PATH part is tested only on GitHub's runners. TestScripts keeps the README's two lines equal to the scripts' URL and both scripts ASCII. TestReleaseWorkflow checks that release.yml publishes both scripts. Checked by hand: irm returns an octet-stream script as a string and iex runs it in 5.1 and 7.7.1, and irm in 5.1 fetches from github.com over HTTPS through the redirect with SystemDefault protocols. Not tested: the Rosetta branch, and a real terminal following the PATH advice; RD-5.5's notes list the owner's checks after the release.

Docs updated: README (rewritten shorter around the one-line installs, with Setting up, Editing, Commands, Editing as root and Updating sections), CLAUDE.md (Releases line, Where things are), .claude/rules/tests.md (the install tests and the registry exception), docs/DESIGN.md (the install package, M4), decision 0018 (new) and 0015 (Update 2026-12-25), SECURITY.md (unsigned releases paragraph), docs/research/unsigned-downloads.md (the scripts, the irm checks), CHANGELOG (one entry added, the release entry shortened).

Review: all blockers, bugs and should-fix items fixed, and the nice-to-haves too (outer catch, curl stderr, INT/TERM trap, curl --proto, build tag, PowerShell telemetry, README and ASCII test, Rosetta, the two README details). During verify, cmd/redit-local's race build once failed to link with '.rsrc merge failure: multiple non-default manifests' from gcc 16.1.0's ld; it passed on a rerun and is unrelated to this change.

DoD 5 does not apply: the install scripts write no server file and handle no edited copy; they replace only redit-local on this computer, through a new name and a rename on macOS and Linux. AC 2 is ticked once CI's Windows job has run TestPowerShellInstalls.

CI run 51808964630 failed on three points, fixed: macOS's mktemp -d makes its folder elsewhere when TMPDIR is not a folder, so the no-temporary-folder case now uses a fake mktemp that fails; Windows PowerShell 5.1 started from PowerShell 7 gets 7's PSModulePath and cannot load Get-FileHash, which a user could meet too, so install.ps1 computes the checksum with .NET's SHA256, and the tests now give powershell.exe the module path pwsh hands its children whenever pwsh is installed, which fails without the fix on this PC; and TestPowerShellInstalls closed its registry key before the cleanup that puts PATH back, so the key now closes in a cleanup registered first.

CI run 51811237875 at 5a89be8 passed on Linux, macOS, Windows and FreeBSD; TestPowerShellInstalls ran on the Windows runner.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Installing and updating redit-local is now one line: irm https://github.com/orderofdan/redit/releases/latest/download/install.ps1 | iex in PowerShell, or curl -fsSL https://github.com/orderofdan/redit/releases/latest/download/install.sh | sh on macOS and Linux. The scripts are published with each release, check the download against SHA256SUMS, install where the README's earlier commands did, and handle PATH; the README was rewritten around them. They can only be tried once a release exists: RD-5.5's notes list the owner's checks on Windows, a Mac and an Ubuntu desktop.
<!-- SECTION:FINAL_SUMMARY:END -->
