---
status: accepted
date: 2026-12-18
---

# Behave as a plain editor: no sudo, write in place only when changed, cancel leaves the file untouched

## Context and Problem Statement

redit should work when typed directly and when git, crontab, sudoedit, systemctl or visudo run it as the editor. Those programs differ in how they start the editor, what they accept back and how they read its exit status. See `docs/research/editor-callers.md`.

## Considered Options

- redit edits privileged files itself with sudo
- redit leaves privileges to sudoedit and behaves as an ordinary editor
- Writing a new file and renaming it over the old one, or writing in place

## Decision Outcome

Chosen: redit never calls sudo; root-owned files are edited with `sudoedit`, which runs the editor as the user on a temporary copy. redit writes a file only when the user applied and the bytes differ, in place (truncate, write, sync), keeping a private copy of the original until the write finishes. Cancel and failures exit 1 and leave the file untouched, because sudoedit, visudo, BusyBox crontab and less ignore the editor's exit status. redit never exits 126 or 127 and avoids statuses above 127.

Renaming a new file over the old one was rejected: sudoedit refuses a temporary file whose mode or link count changed (tested), visudo refuses a changed inode, and vipw would copy the new mode onto `/etc/shadow`.

### Consequences

- Good: works with every caller studied, and needs no privileges of its own.
- Good: no file is touched unless the user applied a real change.
- Bad: an in-place write is not atomic; the private copy of the original covers an interrupted write.
