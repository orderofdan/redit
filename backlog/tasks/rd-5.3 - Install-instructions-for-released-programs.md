---
id: RD-5.3
title: Install instructions for released programs
status: Done
assignee:
  - '@claude'
created_date: '2026-12-22T20:45:37Z'
updated_date: '2026-12-22T21:46:21Z'
labels: []
dependencies: []
parent_task_id: RD-5
ordinal: 75000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
README: download the right redit-local for each system, check it against SHA256SUMS, get past macOS's quarantine and Windows SmartScreen for unsigned programs (curl avoids the quarantine), put it on PATH, then redit-local setup HOST. Written for a screen reader user.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The README gives the exact commands to download, check and install a release on Windows, macOS and Linux, including the unsigned-program warnings.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [ ] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [x] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
README: an Installing section before Trying it, per system: download with curl from releases/latest/download, check against SHA256SUMS with a command that says True or OK, put it in a lasting folder on PATH, then the unsigned-program warnings for browser downloads. Trying it's steps use redit-local on PATH, with building from source as the other way. Status paragraph brought up to date. CHANGELOG.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Written 2026-12-22. README: an Installing section before Trying it, with a PowerShell block and a macOS and Linux block that download the latest release with curl, check it against SHA256SUMS and install it only when it matches, into %LOCALAPPDATA%\Programs\redit on the user's PATH or ~/.local/bin; what each prints; how to get ~/.local/bin on PATH; browser downloads (Unblock-File, xattr), Smart App Control; how to update. Trying it's steps call redit-local, with dist/redit-local for a build from source; the status paragraph brought up to date. Research: docs/research/unsigned-downloads.md, with sources for curl not marking downloads on either system, Go signing darwin/arm64 ad hoc, Smart App Control, and .NET's SetEnvironmentVariable turning the user PATH into a plain string, which is why the PowerShell block writes the registry value as an expandable string and then calls SetEnvironmentVariable only to tell Windows. Checked here: the sh block in WSL installs on OK and nothing on FAILED, and shasum -c and sha256sum -c both exit 1 on empty input; the PowerShell block's check and PATH logic in PowerShell 7 with a variable in place of the registry, for a matching and a changed file, an empty PATH and one with %USERPROFILE%. Not run: the registry write, which would change this PC's settings, and anything on a Mac; the owner's checks are listed in RD-5.5. First review: bugs fixed: next section said for the section above; the install did not depend on the check; Linux PATH advice that did not take effect. Should-fixes done: the research note, the claims limited to it; the Windows processor found by itself; PATH added once; update steps; dist/redit-local; CLAUDE.md's M4 line and DESIGN's. Second review: bug fixed: ~/.bash_profile where it exists; should-fixes done: Open Anyway left out, since it is unverified from Terminal; the research note's unverified lines and the .NET Framework broadcast; long paragraphs split one subject each; CLAUDE.md's list of research documents; the empty-input check tested; nice-to-haves done: wording, SHA256SUMS removed after the Windows install, a new Terminal window on macOS. Docs: README, CHANGELOG, CLAUDE.md, DESIGN, the research note.

DoD 2 is left unticked because only docs changed, which verify does not check and CI skips; DoD 5 does not apply, since no file on a server is written.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The README's Installing section gives the commands to download, check against SHA256SUMS and install redit-local on Windows, macOS and Linux, installing only on a match, with the warnings unsigned programs get and how to update; sources in docs/research/unsigned-downloads.md.
<!-- SECTION:FINAL_SUMMARY:END -->
