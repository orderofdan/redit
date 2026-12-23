---
id: RD-57
title: Run the end-to-end tests on macOS
status: Done
assignee:
  - '@claude'
created_date: '2026-12-23T17:17:04Z'
updated_date: '2026-12-23T19:51:21Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-52.3: the end-to-end tests (internal/local/e2e_linux_test.go) run an unprivileged sshd on Linux only. On macOS they would need Apple's sshd to run as an ordinary user with its own config, a socket folder short enough for macOS's 103-byte limit, and the callers checked for macOS: git, visudo -f on a scratch file, and crontab -e, whose behaviour after a cancelled editor must be confirmed to install nothing before the test may run it there.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The end-to-end tests run on macOS against Apple's sshd as an ordinary user, with git, visudo -f on a scratch file and crontab -e, and pass.
- [x] #2 CI's macOS job runs them and fails rather than skips when sshd or a caller is missing.
- [x] #3 crontab -e on macOS is shown, from Apple's source, to install nothing after the editor fails, and the finding is recorded.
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
1. Build the end-to-end test files for Linux and macOS, with sshd's folder and the server's home under /tmp through a shared testutil.SocketDir, as macOS's socket paths are short. 2. Check Apple's crontab source for what it does after a failed editor, and accept macOS's copy name crontab.XXXXXXXXXX. 3. Run the tests on the Mac through the Mac session. 4. Make CI's macOS job require sshd. 5. Docs: CLAUDE.md, tests.md, the research notes.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Done so far: the end-to-end, sshd and setup test files in internal/local are now e2e_unix_test.go, sshd_unix_test.go and setup_unix_test.go, built for Linux and macOS. testutil.SocketDir (moved from internal/remote's socketDir, now shared, with a test of its own) makes the sshd folder, the server's home and the setup test's home under /tmp, since macOS allows a socket's path only 103 bytes. The crontab step matches 'Opened crontab' and 'Cancelled: crontab', as macOS names the copy crontab.XXXXXXXXXX; DRAFT-34 records giving that copy its plain name. Apple's cron-52 crontab.c shows that crontab -e installs nothing and removes its copy when the editor fails. CI's macOS job now sets REDIT_TEST_SSHD=/usr/sbin/sshd, and TestWorkflowRunsEndToEnd (renamed from ...OnLinux) pins the line. Tested: the Mac session ran the tests from branch rd-57: TestEditThroughSSHD passed with every edit and caller, the first run's TestSetupThroughSSH failure (its home's path too long for a socket) was fixed in be6c38f, and the full verify with REDIT_TEST_SSHD=/usr/sbin/sshd passed on the Mac (10 checks); crontab -l said no crontab before and after, and nothing was left in /tmp. WSL passed internal/local, internal/remote and internal/testutil; verify passed on this PC. Docs: .claude/rules/tests.md (the /tmp exception, macOS's crontab), CLAUDE.md (the CI line and the end-to-end file's name), docs/DESIGN.md (where the tests run), and the Update in docs/research/macos-freebsd-servers.md.

Review: no blockers or bugs. Applied: testutil.SocketDir fails the test when it cannot remove its folder, as t.TempDir does; decision 0007 has a dated Update saying CI sets REDIT_TEST_SSHD on macOS too; the callers' missing-program check uses cannotRun; findSSHD's hint names the wsl command as Windows's; DRAFT-34 has a criterion to pin the full crontab lines again once the copy is named crontab. The Mac has the Command Line Tools, and the runs there went through /usr/bin/git without any dialog; a Mac without them would show Apple's install dialog from git's stub, as verify itself already would, since it runs git. Criterion 2 waits for a green macOS job on GitHub: a pull request from rd-57 runs it.

Criterion 2: pull request 1's CI run 51422436013 passed on all four systems; the macOS job had REDIT_TEST_SSHD=/usr/sbin/sshd and verify passed there (10 checks), so the end-to-end tests ran against the runner's sshd. The research document's 'Not confirmed' and 'Testing' lines about sshd on GitHub's macOS runners now say it works. DoD 7 (CHANGELOG): not ticked, because the change is tests and CI only and users notice nothing.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The end-to-end tests, an unprivileged sshd on 127.0.0.1 with setup, redit-local run and edits through git, visudo -f and crontab -e, now run on macOS as well as Linux: on the owner's Mac against Apple's sshd and in CI's macOS job, which requires sshd. Their socket folders are under /tmp through testutil.SocketDir, as macOS's socket paths are short. Apple's crontab source shows a cancelled crontab -e installs nothing. Nothing for the owner to try; DRAFT-34 records naming macOS's crontab copy plainly.
<!-- SECTION:FINAL_SUMMARY:END -->
