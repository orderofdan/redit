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

## Update 2026-12-19, a write that fails partway

"Cancel and failures leave the file untouched" now covers a write that fails after the file was truncated (RD-2.3.2). redit then writes the original content back through the same open file and restores the file's modification time, so callers that compare size and time, such as sudoedit, visudo and BusyBox crontab, see the file as unchanged and install nothing broken. Keeping the private copy and printing a command to restore it, the first plan, did not protect those callers: they install the temporary file as soon as redit exits, whatever its exit status, and sudoedit deletes that file, so the command would name a file that is gone. The copy is still kept, and is named only when the content cannot be put back. redit also reads the content it keeps through the same open file, rather than using what it read when the session began, and refuses files that are not regular.

## Update 2026-12-19, setup's own files

The rule to write in place, never by a new file and a rename, is about the files the user edits, whose inode, mode, owner and links callers such as sudoedit and visudo depend on. `redit-local setup` (RD-2.5.3) also writes two files on the server that are redit's own: the computer's key in `~/.redit/keys` and the `redit` program in `~/.local/bin`. Nothing outside redit holds them open or checks their inode, and a half-written program or key is worse than an old one, so setup writes each under a new name, sets its mode, and renames it into place; a failure or a signal removes the new name. Before writing anything, setup checks that each file it replaces still has the checksum it saw when it looked, and stops otherwise, so a key another computer installed in the meantime is never replaced without asking.

## Update 2026-12-19, the fallback editor

When no redit-local answers, redit replaces itself with a terminal editor on the server, nano by default (RD-9). From then on, the exit status and any files written beside the edited file, such as vim's swap file or nano's backup when it is set to make one, are that editor's own, exactly as if the caller had started it; redit has stopped running. The rules of this decision, the in-place write, no backup, swap or lock files, exit 1 for cancel and every failure, and never 126, 127 or above 127, cover what redit itself writes and how redit itself exits.

## Update 2026-12-19, the user's startup file on the server

`redit-local setup` also writes one file of the user's own on the server, the startup file that sets `VISUAL` and `EDITOR` (RD-7). It follows this decision's rules for the user's files, not the exception for redit's own. It writes in place: it checks the file's checksum against the probe's, then writes over the file with `cat` and syncs it, which keeps its inode, mode, owner and any link. The new text is first decoded and checked in a private folder of the run's own, which `mktemp -d` makes in `~/.redit`. A copy of the old text is kept there until the write has finished. When the write fails, the old text is put back from that copy, or a file that did not exist is removed. When putting it back fails too, the copy is kept, and setup's problem names its path. setup offers the change only when `~/.redit` is private or is being made private, so no other user can reach the folder.

## Update 2026-12-20, several files

redit now edits several files in one session, as `sudoedit a b` and `systemctl edit a b` pass them (RD-3.1). "Cancel and failures leave the file untouched" holds for the session as a whole: the write is all or nothing (owner, 2026-12-20). redit opens every file that changed and keeps a private copy of each before it writes any of them, so a file it cannot open or copy leaves them all untouched. It then writes them in turn, in place as before. When a write fails, that file is undone as before, and the files already written get their original content and modification time back through the same open files; a signal between two writes does the same before redit exits. redit then exits 1, the helper keeps the edited copies, and the lines name the file that failed and the files that are unchanged. Writing each file on its own, as vim's `:wqa` does, was the alternative. It was rejected because redit's exit 1 makes systemctl edit and sudo-rs's sudoedit discard every file, so files said to be saved would be thrown away, while the original sudoedit would install them: the same session would end differently for each caller. Only when putting a file back fails too is that file left changed, perhaps incomplete, since putting it back truncates it first; its line says so and gives the command that copies the kept original back.

## Update 2026-12-22, files that do not exist

redit now creates a file that does not exist, as nano and vim do, where before it refused one with the command that creates it (owner, 2026-12-22, RD-29). The rules above still hold, with these for a new file: it is created only when the user applies with content in it, so a cancel, an empty result or any failure leaves no file; it is created with `O_CREAT` and `O_EXCL`, so redit never writes through a link or over a file that appeared after it opened the name: such a file is a conflict asked about as for a changed file, even when empty, and is opened with `O_NOFOLLOW`, and a link there is refused; its mode is what the umask leaves of 0666, the mode editors give a new file, and its owner is the user running redit, so redit still never changes the mode or owner of a file that exists; and a session of several files that fails or is stopped removes the files it created, only while the name still leads to the file it made, so all or none still holds; only a crash or a power cut between the create and the write leaves an empty file. The alternatives were to keep refusing, or to ask every time; the owner chose to create, with `REDIT_CREATE=ask` for those who want the question.

## Update 2026-12-22, a write that did not finish

A write cut off by a crash, a kill or a power cut, which no code of redit's can undo, leaves the file possibly short while the private copy of its original stays in the copies folder. Each kept original now has a record beside it, locked while its write lasts, naming its file, the file the user knows, the server, the file's device and inode, and the checksums of the original and the new content, removed with it, so the next redit run on that server finds those of its own that remain and asks about each before anything else: R writes the original back as an edit is written, over whatever the file holds now, D deletes the copy, and Enter leaves it for the next run (owner, 2026-12-22, RD-39). Only a file that holds its original, so that nothing is lost, is settled without a word, and only while no other file of its session holds the edit; a file that holds its edit is always asked about, offered its original, so all or none hold the edit again, or, when every file holds it, because a run cannot tell a finished write from one whose other records were lost; one that is gone, was replaced, was changed more than a minute after the record, is a caller's copy, or whose kept copy is damaged is offered only D and Enter, since writing the original back would make a file, write another one, undo a later change, or write damaged content. The alternatives were to say it with the cp command on every run, or to say nothing, as before; the owner chose the question. The write back is the user's choice, as an apply is, and never happens without the R. A file the session creates has no original and so no record; a session cut off after creating one leaves that file as it was written, and its other files are asked about as above.

## Update 2026-12-23, a write made through a link

An outside review found that a write made through a link could never be put back with R: the record named the link, which the next run sees as a link and offers only D and Enter for, as for a file replaced by a link since. The record now names the file the link led to when the name given is a link, so the question names that file and R writes into it, while a name that became a link after the write is still refused (RD-60). The record's device and inode stay those of the file the write opened, and a link pointed elsewhere or removed before the record is written keeps its own name in the record, which the next run sees as changed or gone and offers only D and Enter for. A link pointed elsewhere after the write leaves R for the file the write opened, which is the one it cut off, and never writes the file the link leads to by then. Where the name is a link, the record names the file through its real folders, so on macOS a link in /tmp is asked about under /private/tmp, and the kept copy keeps the link's own name.

## Update 2026-12-23, a file a session creates

The same review found that a file a session creates, which had no record, could leave a session cut off half applied without a word: with a new file written and an existing one not yet, the next run saw the existing file holding its original and settled it, and with the existing file written and the new one cut off, it said the write finished. A created file now has a record that says the write made it, with an empty copy, so a run counts it with its session's files (RD-61). Gone, it holds its original, which is no file. Holding the edit, it holds the session's other files, which are no longer settled without a word, and is asked about. Anything else is a write cut off. R removes it, which puts it back as it was, only while its name leads to the file the question looked at, not through a link, and holding what it held then; D keeps it and forgets the record; Enter leaves both. One replaced or changed since is asked about with D and Enter only, as a file that existed is, so its session's other files are not called partial without the user hearing why. A redit from before this change reads such a record as a file whose original was empty, and its R would empty the file rather than remove it; nothing before it was released, and a server is updated by setup with redit-local. The alternative was to say nothing about the created file and only word the other files' questions differently, which would leave a partial file in a folder such as sudoers.d or conf.d, which loads every file in it.
