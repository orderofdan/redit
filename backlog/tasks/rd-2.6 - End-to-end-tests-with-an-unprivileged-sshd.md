---
id: RD-2.6
title: End-to-end tests with an unprivileged sshd
status: To Do
assignee: []
created_date: '2026-12-19T01:55:17Z'
updated_date: '2026-12-19T19:47:17Z'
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
- [ ] #1 An applied edit, a cancelled edit and an unchanged file each behave as the design says, through real sshd forwarding.
- [ ] #2 The harness skips with a reason where sshd is missing, and stops sshd even when a test fails.
- [ ] #3 No test opens a real editor window or touches the owner's SSH configuration.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [ ] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [ ] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [ ] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [ ] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
WSL has no sshd (checked 2026-12-19) and nothing may be installed outside the repo, Go's caches and .tools. Plan: apt-get download openssh-server (no root needed) and dpkg -x it into .tools/wsl/openssh, then run that sshd unprivileged with its own config and host key. The wsl dev command (RD-1.6) already runs Linux tests in WSL.

From the RD-2.5.3 reviews, to check with the real sshd: setup's ssh passes -o ClearAllForwardings=yes and -o RemoteCommand=none; with ControlMaster auto and ControlPersist in the user's config, setup's connection could become the master without forwardings, so check that the user's next login still binds its RemoteForward, and pass -o ControlPath=none to setup's ssh if not; and check that a config with RemoteCommand for the host does not stop setup.
<!-- SECTION:NOTES:END -->
