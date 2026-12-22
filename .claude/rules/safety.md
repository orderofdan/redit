---
paths:
  - 'internal/remote/**'
  - 'internal/local/**'
  - 'internal/proto/**'
  - 'internal/core/**'
---

# Safety of the owner's files

redit writes files on servers, some of them system configuration. Decision 0004 is the standard.

- A server file is written only when the user applied and the bytes differ. Cancel, a dropped connection, SIGINT, SIGTERM, SIGHUP and every error leave it untouched, and `redit` exits 1. A session of several files writes all of them or none: a failure or a signal between writes puts back the files already written (decision 0004, Update 2026-12-20).
- Writes to the user's files are in place: truncate, write, sync. Never write a new file and rename it, never change mode or owner, and never create backup, swap or lock files next to the target. Before truncating, keep a private copy of the original in redit's own state folder, readable only by the running user, and delete it after the write has finished.
- The exception is redit's own files that `redit-local setup` installs on a server, the key and `redit` itself: they are written under a new name and renamed, so each is either as it was or fully replaced, after checking that it is still what setup saw (docs/DESIGN.md, decision 0004 Update 2026-12-19).
- Before writing, check that the file on the server still has the content that was sent, read through the file that is written; if not, write nothing and ask the user, where only O overwrites and Enter does nothing, and never overwrite silently (RD-3.2).
- Line endings and byte-order marks: repair only what the editor added (CRLF where the original had none, a BOM the original did not have), and tell the user.
- redit never calls sudo and never changes privileges. Under sudo it finds the user through `SUDO_UID`, in the user database, and never trusts `HOME` alone; it reads that user's sockets and key, and keeps its copies in root's own folder (RD-3.6).
- The helper never writes outside its sessions folder (use `os.Root`), except its own log, `redit-local.log` and `redit-local.log.1` at their fixed place beside it, whose path never comes from the other side (RD-4.3.2), and its stop file, `redit-local.stop` beside the log, the secret `redit-local stop` must send, new at each start, so a server, which holds the key, cannot stop it (decision 0010, RD-4.3.4); never takes a path from the other side as anything but a display name, and never runs anything but the configured editor, except `/usr/bin/osascript` on macOS for a notification, with a fixed script and the text only as its argument; the one other thing it writes is the Windows registry value that names it for notifications, `DisplayName` under `HKEY_CURRENT_USER\Software\Classes\AppUserModelId\redit.redit-local` (RD-4.3.3). `redit-local login on` writes one registry value, `redit-local` under `HKEY_CURRENT_USER\Software\Microsoft\Windows\CurrentVersion\Run`, and `redit-local login off` deletes only that value; both also delete the value of the same name that Task Manager keeps under `HKEY_CURRENT_USER\Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run` when the start is switched off there, and nothing else (RD-4.3.1.2). On macOS, `redit-local login on` writes only `~/Library/LaunchAgents/redit.redit-local.plist` and, for `login = "window"`, `redit-local.command` beside the settings file, both readable only by the user, and `redit-local login off` deletes only those two (RD-4.3.1.3). On Linux, `redit-local login on` writes only `redit-local.desktop` in the autostart folder of `$XDG_CONFIG_HOME` or `~/.config`, readable only by the user, and `redit-local login off` deletes only it (RD-4.3.1.4). Session folders, the key, the log and the stop file are readable only by the owner of the process, on Windows too (an access list, since Unix modes do nothing there), and redit-local refuses to use a key on the user's computer that others can read (RD-16).
- Nothing is sent before both sides pass the handshake. The helper listens on 127.0.0.1 only.
- The user's edited copy survives every failure, and the message says where it is.
