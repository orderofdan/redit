---
id: RD-3.9
title: 'redit: name the real file when a caller passes a temporary copy'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-20T21:25:39Z'
updated_date: '2026-12-20T22:10:12Z'
labels:
  - remote
dependencies: []
parent_task_id: RD-3
ordinal: 54000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Found in the RD-3.7 live check on the owner's server: sudoedit and systemctl edit pass temporary copies, so redit says 'Opened rd37-sudoedit0jp3LJJQ.txt' and 'Opened .#override.confb6fde99f0ab1fab9', which a screen reader reads as noise. DESIGN already promised 'Opened sshd_config (sudoedit of /etc/ssh/sshd_config)'. Work out the real file where it can be done reliably: systemctl's .#NAME plus 16 hexadecimal digits in the real folder, sudoedit's copy through the sudoedit process that started redit. Research first.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 For sudoedit and systemctl edit, redit names the real file in its lines, as DESIGN describes, and falls back to the temporary name only when it cannot tell.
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
1. Research on the owner's server: what sudoedit and systemctl edit pass, where their copies live, and what the editor can see of the real file.
2. core: CopiesOf(files, parentArgs) pairs sudoedit's copies with the last arguments of the sudoedit that started redit, in order, all or none, and names systemctl's .#NAME+16 hexadecimal digits only under systemctl edit.
3. remote (Linux): read the parent's arguments from /proc; names and the path sent to the helper are the real file's; the Opened line says whose copy it is; problem lines keep the copy's path.
4. Tests: core table with the names seen; sessions with a systemctl copy and two same-named sudoedit copies; parentArgs; live check.
5. Docs: DESIGN, research Update, CHANGELOG.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
2026-12-20, research on the owner's server (Debian 13, sudo 1.9.16p2, systemd 257.13), with a throwaway editor script: sudoedit -n /root/rd39-a.conf /root/rd39-b.conf passed /var/tmp/rd39-ancsianVy.conf /var/tmp/rd39-bUP18kZAl.conf, the real name with eight random letters and digits before the extension, in the order of the files; redit's parent is the sudoedit process, whose /proc/PID/cmdline ('sudoedit -n /root/rd39-a.conf /root/rd39-b.conf') the user can read; no SUDO_ variables. systemctl edit passed '+4 DIR/.#override.conf' plus sixteen hexadecimal digits for a drop-in (DIR the unit's .d folder in ~/.config/systemd/user or /etc/systemd/system), '.#UNIT' plus sixteen digits in the unit folder for --full, several files without +4; the copy is in the real file's folder. A mistake during this research: the script exited 0, and systemctl edit --full then installed unchanged copies, /etc/systemd/system/ssh.service and ~/.config/systemd/user/dbus.service, identical to the packaged ones; both were removed, systemd reloaded, and the units load from /usr/lib again (systemctl show -p FragmentPath); ~/.config/systemd, made by the RD-3.7 check, was removed too.

2026-12-20, built. core.CopyOf(file, parentArgs) gives the real file and the caller: systemctl edit's .#NAME plus sixteen hexadecimal digits means NAME in the same folder; sudoedit's STEM plus eight letters or digits plus EXT means the argument of the parent sudoedit (or sudo -e) whose name is STEM plus EXT. remote: parentArgs reads /proc/PPID/cmdline on Linux; Editor.ParentArgs carries it from Main; nameFiles gives each file the path to show, the real file for a copy, and the names from core.DisplayNames of those; targets carry the shown path, which the helper gets as the file's path, so the copy on the PC has the real name and the editor's title says it; output.Opened takes the copies and adds ' (sudoedit of A and B)' or ' (systemctl edit of A)'. The file written is still the copy the caller passed. Tests: TestCopyOf (the names seen on Debian 13; not hexadecimal; seven letters; another parent; sudo -e), TestEditCallersCopy (a systemctl-style copy: named override.conf, the line says whose copy, the helper gets the real path, the copy is written), output wording. Also pinned three messages the RD-3.5 notes claimed were pinned but whose test edit had silently matched nothing: the one-computer question, the Opened line with a computer, and REDIT_CHOOSE_COMPUTER's problem. Live on the owner's server: SUDO_EDITOR=redit sudoedit on two root-owned scratch files: 'Opened rd39-a.conf and rd39-b.conf in fake (sudoedit of /root/rd39-a.conf and /root/rd39-b.conf).', saved; sudo systemctl edit ssh.service: 'Opened override.conf in fake (systemctl edit of /etc/systemd/system/ssh.service.d/override.conf).', cancelled, nothing created, ssh.service still loaded from /usr/lib; on the PC the copies were named rd39-a.conf, rd39-b.conf and override.conf. Docs: DESIGN, CHANGELOG.

Review fixed: one bug, two files of the same name under sudoedit (such as two override.conf drop-ins) were both named after the first, since each copy took the first argument that fit; CopiesOf now pairs the i-th file with the i-th of the parent's last N arguments and names them only when every pair fits, which also keeps an option's value such as -u root from matching (TestCopiesOf; TestEditSudoeditCopies with ParentArgs). The systemctl form counts only when systemctl edit started redit, since systemd leaves files of that form behind. sudo with -e among short options (-ne) counts as sudoedit. Checked on the server with an editor script that exits 1: a dotfile's copy is the eight characters followed by the whole name (UO5OxJR1.rd39rc), a.tar.gz splits at the last dot (rd39.tarfkicr9UQ.gz), two same.conf files come in order; all in TestCopiesOf. TestParentArgs reads the parent's arguments. DESIGN: the stale sentence on random endings, the pairing rule, and that problem lines keep the copy's path, which is the file written and the one their commands need. docs/research/editor-callers.md has an Update with the facts CopiesOf rests on, cited by its heading. A draft for sudo-rs's copy names is not needed now: CopiesOf falls back to the copy's name when nothing matches.

Live recheck on the server after the pairing fix: SUDO_EDITOR=redit sudoedit on /root/rd39a/same.conf and /root/rd39b/same.conf opened as '/root/rd39a/same.conf and /root/rd39b/same.conf', cancelled, unchanged; files removed. That line said the paths twice, so output.Opened now leaves out of the bracket a file whose name is already its whole path (pinned).
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
With sudoedit and systemctl edit, redit names a temporary copy by its real file, in its lines and on the owner's computer, where the copy keeps the real name for the editor's title, and says once whose copy of which file it is: 'Opened override.conf in Notepad++ (systemctl edit of /etc/systemd/system/ssh.service.d/override.conf).' It reads the command line of the sudoedit or systemctl edit that started it, pairs sudoedit's copies with its files in order, all or none, and otherwise keeps the copy's name; problem lines keep the copy's path, the file written. Checked live on the owner's server with sudoedit (two files, also two of the same name) and sudo systemctl edit.
<!-- SECTION:FINAL_SUMMARY:END -->
