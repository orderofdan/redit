---
id: RD-3.7
title: End-to-end tests for git, crontab, systemctl edit and visudo as callers
status: Done
assignee:
  - '@claude'
created_date: '2026-12-20T18:45:45Z'
updated_date: '2026-12-20T21:45:42Z'
labels:
  - remote
dependencies: []
parent_task_id: RD-3
ordinal: 52000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Test redit as the editor of the programs that call it, as far as WSL and CI allow without root or changing system configuration; list what only the owner can check.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Each caller that can run unprivileged in the tests edits through redit end to end; the rest are in the notes as manual checks with exact steps.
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
1. e2e (WSL sshd): git commit with redit as its editor (applied: the commit gets the message), visudo -f on a scratch file (cancelled after the fake editor changed the copy, then x at visudo's own question, since the scratch file is not valid sudoers), crontab -e (cancelled only: crontab installs nothing, so the machine's crontab never changes). Each by the path found, failing rather than skipping where REDIT_TEST_SSHD is set.
2. Live on the owner's server, scratch only: git, crontab -e (cancel), sudoedit (apply), sudo visudo -f (cancel), systemctl edit as user, under sudo and on a drop-in (cancel).
3. Notes, research Update, the tests rule for crontab.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
2026-12-20, built and checked. The end-to-end test (callers) runs, through the WSL sshd with redit as the editor: git commit -e (the message applied; the commit holds it), visudo -f on a scratch file (cancelled: visudo says it is unchanged, the file stays), crontab -e (cancelled: crontab says the editor exited 1 and installs nothing, so WSL's crontab never changes); a program that is not installed is skipped with a note. The fake editor now edits a file whose text starts with the line 'edit me', as git's message file has comments after it; edit became a wrapper of run, which takes any command. Live on the owner's server (orderofdan.me, Debian 13; scratch files only, removed afterwards; a fake editor on the PC, so no window opened): git commit applied; crontab -e cancelled (crontab -l unchanged); SUDO_EDITOR=redit sudoedit -n on a root-owned scratch file in /root applied; sudo EDITOR=redit visudo -f on a scratch file cancelled (unchanged); SYSTEMD_EDITOR=redit systemctl --user edit --force --full on a scratch unit, sudo systemctl edit --force --full on a scratch unit, and systemctl --user edit on a drop-in, each cancelled, with nothing created. Each caller passed its arguments in a form redit took. Found: with temporary copies redit names the copy, such as 'rd37-sudoedit0jp3LJJQ.txt' and '.#override.confb6fde99f0ab1fab9'; DESIGN described naming the real file as built, so it now says it is not built yet, and RD-3.9 is created for it. Not tested in the end-to-end test: systemctl edit (the WSL sshd session has no user manager to talk to) and root-run callers (no sudo there). Docs: DESIGN (the real-file sentence, the M2 status). No user-visible change, so no changelog line.

Review fixed: each caller runs by the absolute path exec.LookPath found (the test sshd's PATH may lack /usr/sbin, where visudo is), and a missing caller fails the test where REDIT_TEST_SSHD is set instead of being skipped; each caller's setup and check live in its own subtest (gitCommit, visudoScratch). The visudo scratch file now holds 'edit me', which the fake editor changes in visudo's copy, so the check that the file is unchanged after the cancel means something; since that text is not valid sudoers, visudo then asks 'What now?', which the test answers with x and Enter, showing that visudo gets its terminal back after redit. crontab's lines are pinned with output.Opened and output.Cancelled for the name crontab. edit was folded into run; remoteRedit names ~/.local/bin/redit once. .claude/rules/tests.md now names the crontab -e exception and why it is safe. docs/research/editor-callers.md has a dated Update with the Debian 13 results, including systemctl's sixteen hexadecimal digits rather than six characters.

Definition of Done 7 (changelog) does not apply: the change adds tests and docs only, nothing users notice.

CI failed on the first push: GitHub's ubuntu-latest image has sudo-rs's visudo, which named its copy 'sudoers' (from /tmp/sudoers-XXXXXX/sudoers, as the research says) rather than sudo's 'sudoers.tmp'. The visudo case now uses a valid sudoers file, '# edit me', whose words the fake editor changes wherever they first are, so neither visudo asks about syntax after the cancel, and it accepts both names of the copy.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The end-to-end test now runs git, visudo and crontab with redit as their editor through a real sshd: git applies a commit message, visudo -f is cancelled and then answered at its own question, crontab -e is cancelled and installs nothing. Live on the owner's server, git, crontab, sudoedit, sudo visudo -f and systemctl edit (user, sudo, drop-in) all worked through redit on scratch files. Found: temporary copies are named by their random names (RD-3.9).
<!-- SECTION:FINAL_SUMMARY:END -->
