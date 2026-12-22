---
id: RD-16
title: >-
  Refuse a local key others can read, and share key reading between redit and
  redit-local
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T18:15:52Z'
updated_date: '2026-12-22T01:35:29Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the RD-2.4.4 review: redit refuses a key on the server that other users can reach, but redit-local's ReadKey does not check the key on this computer, on any system. KeyError and the read-then-ParseKey steps are also near copies in internal/remote and internal/local. When setup creates the key (RD-2.5), the helper should refuse one that others can read (a mode check on macOS and Linux, the access list on Windows) and the two sides should share what they can.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 redit-local run refuses a key that other users can read, with a line naming the fix, on every system.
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
1. A check per system of whether others can read a file: group or other bits on macOS and Linux; on Windows an allow entry that grants reading to anyone but the user, SYSTEM or Administrators, the accounts OpenSSH for Windows also allows on a private key, skipping inherit-only entries, and a missing access list counts as shared.
2. ReadKey refuses such a key with errKeyNotPrivate, said through LocalKeyNotValid (other users can read it; run setup again, which makes a new key); setup offers to replace it as it does a broken key; doctor reports it.
3. Tests on each system: a private key is read; a shared one is refused (Unix mode 0644; Windows an access list granting Everyone read); setup offers to replace it.
4. The sharing of key reading with redit's side is weighed in the notes.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built 2026-12-21. ReadKey reads the key through one open file (a plain file, Lstat first, at most 1 KiB, parsed with proto.ParseKey), then checks that same file: on macOS and Linux no group or other mode bit; on Windows OpenSSH for Windows' rule for a private key, read in its source (docs/research/windows-private-files.md): the owner must be the user, SYSTEM or Administrators, and any allow entry for anyone else counts, whatever it grants, conditional ones too, inherit-only entries skipped, a missing access list shared. Such a key is said with LocalKeyNotPrivate, worded as redit says it of the server's copy (not private to you). The owner chose (question, 2026-12-21) that setup makes the file private keeping the same key, rather than making a new one, so no server needs setup again: ChangeMakeKeyPrivate, then makePrivate (chmod 600, or the user-only protected access list with the user as owner). redit-local stop reads the key without the check, since its stop file proves this computer (decision 0010) and a running helper must stay stoppable.

Review: its blocker is fixed (the Windows test's shared list also held OWNER RIGHTS, so it passed for the wrong reason; the rule is now TestSharedBy, a table of SDDL descriptors read without files, plus a file test through the handle); its bug too (owner and write-ACL rights: any entry for another account now counts, and a foreign owner); should-fixes done: conditional allow entries, one wording and remedy close to the server's, the reason in the change line, stop exempted with a test, one handle with a plain-file check and a size limit, the OpenSSH claim researched and the code aligned, the wording pinned. Nice-to-haves: the DACL error handling narrowed to ERROR_OBJECT_NOT_FOUND, a doctor case, the Unix comment on extended ACLs. The draft's second half, sharing key reading with redit's side, is closed without a shared package: remote's readKey runs on Linux only under sudo, with an owner check, O_NOFOLLOW and O_NONBLOCK, local's on three systems with an access-list path, and the parser is already shared (proto.ParseKey); the one-handle, plain-file, size-limited pattern is now the same on both sides.

Found on this PC: the temp folder grants access to several other local accounts that another program added, so keys written there the plain way are refused; the tests write keys as setup does (writeKeyFile). Checked: dist\redit-local.exe doctor reads the owner's real key as private. Tests: TestSharedBy, TestSharedWithOthersOnWindows, TestReadKey (shared), TestSetupSharedKey (same key, made private), TestMainStop with a shared key, a doctor case, output pins; verify and WSL passed. Docs: DESIGN, safety.md, CHANGELOG, docs/research/windows-private-files.md.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local refuses a key on this computer that other users can read (a group or other mode bit, or on Windows OpenSSH for Windows' rule), says so, and setup offers to make it private, keeping the key, so no server needs setup again. redit-local stop still works with such a key. The owner's own key passes.
<!-- SECTION:FINAL_SUMMARY:END -->
