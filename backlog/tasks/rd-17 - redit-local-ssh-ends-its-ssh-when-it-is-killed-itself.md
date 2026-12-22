---
id: RD-17
title: redit-local ssh ends its ssh when it is killed itself
status: Done
assignee:
  - '@claude'
created_date: '2026-12-22T00:20:17Z'
updated_date: '2026-12-22T01:52:32Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
On Windows, killing redit-local.exe during redit-local ssh (Task Manager, a timeout) leaves its ssh.exe running with the session open, found in the live check of RD-4.5.3. A job object with JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE, or the equivalent on Unix (Pdeathsig on Linux), would end ssh with it. Closing the console already ends both.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 When redit-local is killed during redit-local ssh, the ssh it started ends too, on Windows and Linux; on macOS, which has no such tie, the limit is documented.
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
1. Per system, tie ssh to redit-local: Windows a job object with JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE that ssh is assigned to after it starts; Linux Pdeathsig SIGTERM, with the starting thread locked until ssh ends, since the signal follows that thread; macOS nothing, documented.
2. Test: the test binary as a redit-local that runs redit-local ssh with the fake ssh, which waits; kill it and check the fake ssh ends, on Windows and Linux.
3. Docs: DESIGN's redit-local ssh paragraph.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-21. connect locks its OS thread from before Start until Wait returns, calls tieToUs before Start and its result with the process after. Windows (ssh_windows.go): a job object set to JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE, ssh assigned to it a moment after it starts, the job's handle kept open until redit-local ends, best effort. Linux (ssh_linux.go): Pdeathsig SIGTERM; the signal follows the thread that started ssh (Go's documentation, go.dev/issue/27505), hence the lock. macOS (ssh_darwin.go): nothing, as macOS has no such tie; ssh goes on in the terminal, documented in DESIGN. Test: TestSSHEndsWithReditLocal starts the test binary as a redit-local that runs redit-local ssh with the fake ssh, which records its process ID and waits on a pipe the test keeps open, kills that redit-local, and checks the fake ssh ends; it was confirmed to fail on Windows without the job (the first version passed anyway, because exec closes a StdinPipe once the parent is waited for, so the test now owns the pipe), and passes in WSL on Linux; skipped on macOS. It cannot tell whether the thread lock is needed on Linux, which rests on Go's documentation. Review: its bug is fixed (a process handle left open when the job could not be set; the job is now set before the process is opened, in two small functions); should-fixes done: one fakeSSHRun helper for the tests, the process ID read only once its line is whole, the test's name; nice-to-haves: Linux keeps any SysProcAttr set before, and the comment says ssh joins the job before it reads its config. Manual check for the owner on Windows: during dist\redit-local ssh HOST in PowerShell and in cmd, end redit-local.exe in Task Manager, then check that ssh.exe is gone and that the prompt still echoes and reads lines with NVDA, since ssh.exe ends without restoring the console mode. Docs: DESIGN's redit-local ssh paragraph; CHANGELOG needs nothing, since redit-local ssh itself is still under Unreleased.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
When redit-local is killed during redit-local ssh, the ssh it started ends too, on Windows through a job object and on Linux through the parent-death signal; on macOS ssh goes on in the terminal, as documented. Manual check for the owner: end redit-local.exe in Task Manager during redit-local ssh and check the prompt still works.
<!-- SECTION:FINAL_SUMMARY:END -->
