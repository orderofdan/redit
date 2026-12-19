---
id: RD-2.6
title: End-to-end tests with an unprivileged sshd
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T01:55:17Z'
updated_date: '2026-12-19T22:41:28Z'
labels:
  - tooling
milestone: m-1
dependencies: []
parent_task_id: RD-2
ordinal: 15000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A test harness that starts OpenSSH's sshd as the current user on 127.0.0.1 with its own host key and config, connects with the real ssh client and its RemoteForward, and runs redit against redit-local with a fake editor. Runs on Linux and in WSL on this PC.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 An applied edit, a cancelled edit and an unchanged file each behave as the design says, through real sshd forwarding.
- [x] #2 The harness skips with a reason where sshd is missing, and stops sshd even when a test fails.
- [x] #3 No test opens a real editor window or touches the owner's SSH configuration.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [ ] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [x] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. scripts/wsl-test unpacks Ubuntu's openssh-server (and libwrap0) into .tools/wsl/openssh with apt-get download and dpkg -x, writes a small sshd wrapper that sets LD_LIBRARY_PATH, and exports REDIT_TEST_SSHD.
2. redit built with the e2e tag finds no user in the user database and so takes HOME, its fallback for LDAP users; the test sshd sets HOME with SetEnv, which keeps redit and setup's script out of the real home.
3. A harness in internal/local (Linux only): find sshd (REDIT_TEST_SSHD, which must exist when set, else /usr/sbin/sshd, else skip), make host and user keys with ssh-keygen, write sshd_config in a temporary folder, start sshd in its own process group, wait for the port, and kill the group in Cleanup.
4. One test: setup through the real sshd with a client config that has ControlMaster auto, ControlPersist and RemoteCommand, then redit-local run in-process with a fake editor, then an applied, a cancelled and an unchanged edit through ssh -tt.
5. CI sets REDIT_TEST_SSHD=/usr/sbin/sshd on Linux.
6. Docs: CLAUDE.md, DESIGN testing section, research note, rules.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
WSL has no sshd (checked 2026-12-19) and nothing may be installed outside the repo, Go's caches and .tools. Plan: apt-get download openssh-server (no root needed) and dpkg -x it into .tools/wsl/openssh, then run that sshd unprivileged with its own config and host key. The wsl dev command (RD-1.6) already runs Linux tests in WSL.

From the RD-2.5.3 reviews, to check with the real sshd: setup's ssh passes -o ClearAllForwardings=yes and -o RemoteCommand=none; with ControlMaster auto and ControlPersist in the user's config, setup's connection could become the master without forwardings, so check that the user's next login still binds its RemoteForward, and pass -o ControlPath=none to setup's ssh if not; and check that a config with RemoteCommand for the host does not stop setup.

Done so far (2026-12-19):

- scripts/wsl-test fetches openssh-server and libwrap0 with apt-get download, which checks them against the signed package lists, unpacks them with dpkg -x into .tools/wsl/openssh, and writes a wrapper there that runs that sshd with LD_LIBRARY_PATH for libwrap. It exports REDIT_TEST_SSHD with the wrapper's path. When apt-get cannot fetch the package, the script stops with a Problem line that asks the owner to run sudo apt-get update in WSL. TestWSLScript covers both cases with a fake apt-get and dpkg.
- redit built with the e2e build tag (internal/remote/lookup_e2e.go) finds no user in the user database, so it takes HOME, as for an LDAP user. The test sshd sets HOME with SetEnv. Without this, redit in the test would use the real home's ~/.redit, because it reads the home folder from the user database on purpose (sudo). Release builds never set the tag.
- The test (internal/local/e2e_linux_test.go, TestEditThroughSSHD) runs setup in-process through the real sshd, agreeing to four changes. It then checks that setup's connection became the ControlMaster, runs redit-local run in-process with the test binary as the editor, and runs redit through ssh -q -tt for the three edits, pinning redit's last line, its exit status, the file's text and that no copy of an original is left. The client config has ControlMaster auto, ControlPersist 30 and RemoteCommand false.
- Findings, recorded in docs/research/ssh-socket-forwarding.md (Update 2026-12-19): logins through setup's master still forward, so setup needs no ControlPath=none. A config with RemoteCommand does not stop setup.
- TestSSHDStopsWithItsTest checks that the harness's Cleanup stops sshd when its test ends early (SkipNow ends a test as Fatal does).
- CI sets REDIT_TEST_SSHD=/usr/sbin/sshd on Linux, and the test fails rather than skips when the variable names a missing sshd. GitHub's image list shows the ssh metapackage, which on Ubuntu depends on openssh-server.
- The fake editor in launch_test.go now changes a file whose text is 'edit me' to 'edited' before it records its arguments.
- The one file outside temporary folders is setup's socket in /run/user/UID, which sshd leaves behind and the test removes. After a run, WSL had no ssh processes, no socket there and no ~/.redit.
- Real sleeps poll the real processes, because synctest cannot fake time for other processes. A warm run takes about 8 seconds in WSL; about 6 of those are go build linking redit on /mnt/d.
- Docs: CLAUDE.md (status, the wsl command, Machines, a gotcha about REDIT_TEST_SSHD and the e2e tag), docs/DESIGN.md (Testing), .claude/rules/tests.md (the sandbox), docs/research/ssh-socket-forwarding.md (Update). Nothing changes for people using redit, so no CHANGELOG entry.

First review (2026-12-19): no blockers. Fixed:
- A key that redit's discardInput drops is now pressed again (pressUntil).
- The research note no longer claims the GitHub runners were tested.
- Every skip goes through cannotRun, which fails when REDIT_TEST_SSHD is set.
- The new internal/testutil package (Buffer, Eventually) replaces internal/remote's syncBuffer and the polling loops in both packages.
- writeRunSettings and startRun are shared with main_test.go, and runSetup and wantAllDone with TestSetupThroughSSH.
- The master connection's pid from ssh -O check is compared after setup and after the edits.
- Decision 0007 has an Update, wsl.go's comment and the synctest rule in .claude/rules/tests.md are updated, and DESIGN lists internal/testutil.
- verify lints Linux with --build-tags e2e, so lookup_e2e.go is linted.
- Smaller fixes: sshd gets SIGKILL after 5 seconds, findSSHD checks the execute bit, the sshd wrapper finds its own folder, there is a leftover openssh.tmp case, and the sshServer fields are unexported.
- Skipped: checking the inode and mtime in the end-to-end test, because internal/remote's write tests already check in-place writes and that untouched files are not written.
Ten runs in a row of TestEditThroughSSHD passed in WSL. Full verify and the whole WSL suite pass.

Second review (2026-12-19): no blockers or bugs. Fixed:
- press (on a new session type) fails with the terminal's text when ssh ended early, and every failure in edit shows the terminal.
- serve cancels redit-local run even when startRun stops the test.
- sshd starts before go build, so a machine without sshd skips at once.
- A key pressed more than once is logged.
- The not-executable sshd case has its own message.
- The cleanup's comment says that it stops only the listener, because each connection runs in a session of its own.
- The setup test wiring (answering) is shared between newSetup and runSetup.
- dist now builds with GOFLAGS emptied, pinned in dist_test.go, so no build tag from the environment, such as e2e, reaches a release.
The real sleeps in internal/remote's session tests predate this task, so they moved to their own task. Five more runs in a row of TestEditThroughSSHD passed in WSL, with no key pressed twice.

Definition of Done: item 4 does not apply, because nothing redit or redit-local prints changed; the end-to-end test pins the lines it sees. Item 7 does not apply, because people using redit notice nothing: the change is tests, the WSL script, CI, and dist emptying GOFLAGS, which leaves a normal release as it was.

For the owner: nothing to try by hand for this task. RD-2.7, your first edit on a real server, is next. After the push, check that the Linux CI job ran TestEditThroughSSHD with the runner's /usr/sbin/sshd; the job fails rather than skips if that sshd is missing.

CI run 50548932571 for 994ab3c passed on Linux, Windows and macOS. The Linux job ran the end-to-end tests with the runner's /usr/sbin/sshd, since it would have failed, not skipped, without one. The research note now says so.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The end-to-end tests run a real OpenSSH sshd as the current user on 127.0.0.1. scripts/wsl-test unpacks Ubuntu's into .tools/wsl/openssh; CI uses the Linux runner's /usr/sbin/sshd; REDIT_TEST_SSHD names it, and the tests fail rather than skip when it is set. TestEditThroughSSHD runs redit-local setup through it, with a client config that has ControlMaster, ControlPersist and RemoteCommand. It then runs redit-local run with a fake editor, and redit through ssh -tt and the forwarded socket for an applied, a cancelled and an unchanged edit, all through setup's master connection. redit built with the e2e tag takes HOME, which the test sshd sets, so nothing lands in the real home. Also new: internal/testutil, verify's Linux lint with the e2e tag, and dist building with GOFLAGS emptied. To try it: go run ./internal/dev wsl -run TestEditThroughSSHD -v ./internal/local. Still to test: the owner's first edit on a real server (RD-2.7).
<!-- SECTION:FINAL_SUMMARY:END -->
