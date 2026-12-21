---
id: RD-4.5.2
title: setup writes its SSH config lines so a tagged ssh skips them
status: Done
assignee:
  - '@claude'
created_date: '2026-12-21T22:36:55Z'
updated_date: '2026-12-21T23:42:19Z'
labels: []
dependencies: []
parent_task_id: RD-4.5
ordinal: 70000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
With ssh 9.4 or later, for every ssh on the computer that setup knows of, setup writes its block as Match originalhost HOST !tagged redit-local-ssh, so ssh -P redit-local-ssh makes no fixed forward and plain ssh is unchanged (owner, 2026-12-21, decision 0014). With an older ssh, read from ssh -V, it keeps the Host lines. redit-local doctor accepts both forms; redit-local doctor HOST, like setup, says a block of the other form needs setup; and a Match block met by an older ssh is a problem with its fix.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 setup writes the Match form when ssh -V says 9.4 or later and the Host form otherwise, ssh -G HOST still shows the forward, ssh -G -P redit-local-ssh HOST shows none, and a second run replaces a block of the other form.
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
1. core: SSHTag, TagsWork(ssh -V text) for OpenSSH 9.4 and later (also OpenSSH_for_Windows), and HostHeader(host, tagged): Host HOST or Match originalhost HOST !tagged redit-local-ssh; SetHostBlock takes tagged.
2. local: setup reads ssh -V (a func on Setup, nil in tests means the Host form) and writes the Match form when tags work; the question names the header line as written. doctor, which runs setup's plan in check mode, then says a block of the old form needs setup.
3. Tests: core text tests; a test that runs the real ssh -G -F on both forms when ssh 9.4 or later is there (untagged shows the forward, tagged shows none); setup writing each form and replacing the other.
4. Docs: DESIGN, decision 0008 or a new Update, research doc, CHANGELOG.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-21. core gained SSHTag, TagsWork (OpenSSH 9.4 and later, OpenSSH_for_Windows included), HostHeader and HasTaggedBlock; SetHostBlock takes the form. setup reads ssh -V of every ssh it knows of (PATH's, and C:\Windows\System32\OpenSSH\ssh.exe on Windows or /usr/bin/ssh elsewhere, in ssh_windows.go and ssh_other.go) and writes the Match form only when each is 9.4 or later; a second run rewrites a block of the other form. A Match block met by an older ssh stops setup before it reaches the server, and both doctors, with ConfigNeedsNewerSSH. The question says in words that redit-local ssh skips the Match lines, since screen readers leave the ! of !tagged unsaid.

Checked by hand here: Git's ssh 10.3p1 and Windows' 9.5p2 read the Match form, give the fixed forward to plain ssh and only -R's to ssh -P redit-local-ssh; Match originalhost matches any letter case, Host keeps it; an unset ${VAR} in RemoteForward makes ssh refuse the config, and ClearAllForwardings clears -R too, so neither could replace the tag.

Review: no blockers; its three bugs are fixed: several ssh programs reading one config (checked all known), decision 0014's wrong claim that setup recovers a config an older ssh refuses (now a specific problem, and the decision is corrected), and letter case (tested with the real ssh, documented). Should-fixes done: the question in words, the task description now says what doctor HOST does, check-mode tests (TestDoctorHostTaggedConfig), DESIGN's first-step wording, the release-notes link, decision 0014's consequences (several ssh, the user's own Tag). Nice-to-haves done: more TagsWork cases, the real-ssh test fails rather than skips where REDIT_TEST_SSHD is set and checks the user's own lines survive, and the end-to-end test asserts the Match form when tags work. Not done: running ssh -G with each ssh after writing, since checking their versions before writing covers it.

Tests: core (TagsWork, HostHeader, SetHostBlock in both forms, HasTaggedBlock), output (the question in both forms, ConfigNeedsNewerSSH), local (TestSetupTaggedConfig, TestDoctorHostTaggedConfig, TestSetupOldSSHMeetsMatch, TestTaggedBlockWithSSH with the real ssh), and the end-to-end test through a real sshd with the Match form, in WSL. Docs updated: DESIGN, CHANGELOG, decision 0014, research Update.

Fix after CI, 2026-12-21: TestTaggedBlockWithSSH failed on GitHub's Windows runner, whose first ssh on PATH is Windows' own; its ssh -G ends lines with CRLF (confirmed here with System32's ssh.exe), so the test's check for the user's own line missed it. The test now reads the output with LF endings; the product code reads ssh -G line by line with strings.Fields, which drops the carriage return, so it was not affected. Rerun here with Windows' ssh first on PATH.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
With OpenSSH 9.4 or later for every ssh on the computer, setup writes its lines for a server as Match originalhost HOST !tagged redit-local-ssh, which plain ssh uses and redit-local ssh will skip; otherwise the Host lines as before. Try: run redit-local setup HOST again, which offers to replace the old lines; redit-local doctor HOST says setup is needed until then.
<!-- SECTION:FINAL_SUMMARY:END -->
