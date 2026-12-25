# Security

redit changes files on your servers, some of them system configuration, and opens what a server sends in an editor on your own computer. This document says what redit promises about both, what it cannot promise, and what to do when something goes wrong. [docs/DESIGN.md](docs/DESIGN.md) and the decision records in [docs/decisions](docs/decisions) give the details and the reasons.

## What redit guarantees for the files it writes

redit writes a file only when you apply and only when its bytes differ from what the file held. You apply by pressing Enter in the SSH terminal, or, with an editor that waits, such as Notepad++, classic Notepad or Visual Studio Code, by closing its window or the file's tab. Cancelling, a dropped SSH connection, Ctrl+C, SIGTERM, SIGHUP and every error leave the file untouched, and redit exits with status 1; a failure or a signal in the middle of a write is undone as the next paragraphs say, and a crash, a kill or a power cut in the middle of one, or a file that cannot be put back, is the exception described under "What redit cannot promise". git and crontab take that status as an abandoned edit; sudoedit, visudo and BusyBox crontab ignore it, but find their copy unchanged and install nothing.

It writes in place: it truncates the file, writes the new content and syncs it to disk. It never writes a new file and renames it over the old one, never changes the file's mode or owner, and never makes backup, swap or lock files beside it, where programs such as `systemctl edit` and visudo could load a stray file as configuration.

Before writing, redit checks that the file's name, links followed, still leads to where it led when redit read it, and writes nothing if a link now leads elsewhere. It checks that the file there is still the one it read, and still holds what it sent to your editor, reading it through the same open file it is about to write. If someone changed it meanwhile, or put another file in its place, as vim and `sed -i` do when they save, redit writes nothing and asks, even when the other file holds the same content. Only O writes, and only into the file the question was about; Enter does nothing at that question, so a habitual Enter never overwrites anyone's work. A file put in its place that has another owner than the file redit read, or more than one name, as a hard link to a file elsewhere has, or that sits in a folder swapped for another since redit read the file, is not asked about, and is not read or copied: redit writes nothing and says the name leads to another file. The same holds for a file that did not exist when you opened it and appeared with more than one name. From that check until the write ends, redit holds a lock on the file, flock's, so a second redit writing the same file waits, then finds the first one's edit and asks, rather than writing over it. A lock held by another program is waited on for 5 seconds, after which redit writes nothing and says another program holds a lock on the file.

A session of several files is written all or none, as far as redit can put files back. Before writing any, redit keeps a private copy of each original on the server, with a record of the write. If one write fails, or a signal comes between writes, it puts back the files already written, with their modification times where it may set them, which needs you to own the file, and says which file failed. A file it cannot put back, or one another program changed meanwhile, is named with the command that puts its original back.

A file that did not exist is created only when you apply with content in it, and only if nothing is at its name by then, so nothing that appeared meanwhile, a link included, is written through. It gets the mode your umask leaves. A session whose write fails or is stopped removes the files it created, but only while their names still lead to the files it made, looking and removing in the folder it checked, so a folder on the path swapped for a link cannot move the removal elsewhere; one another program holds a lock on is left empty instead.

redit edits text only: it refuses files that contain a NUL byte, files larger than 8 MiB, files larger than 40 MiB together, and devices, pipes and other special files.

## What redit cannot promise

A lock only stops programs that take one. Another program that writes the file without a lock, in the moment between redit's check and its write, is written over. When redit puts files back after a failure, it first checks each still holds what redit wrote, and leaves one that another program changed, telling you how to put the original back yourself. On a file system without locks, such as an NFS mount without its lock daemon, redit writes without one; on Linux's NFSv3 client a lock the server failed to give looks the same and is written without one too. A lock that fails for another reason, such as a disk error, writes nothing.

Under sudoedit, crontab, visudo and `systemctl edit`, redit writes the caller's temporary copy, and the caller installs it. The check and the lock cover that copy, not the real file, so a change someone else makes to the real file while you edit is not seen by redit, and the caller installs your copy over it; two such callers editing one real file each install their own copy, as with any editor. When a write fails and cannot be put back, redit exits 1 and gives the command that copies the original back, but sudoedit, visudo and BusyBox crontab ignore that status and install the incomplete copy, so run that command at once.

A crash, a kill or a power cut in the middle of a write can leave a file incomplete. redit's record of the write survives, and the next redit run asks about it, as the recovery section below describes. Within a minute of the write, a file another program changed looks the same as one the write cut off, so read the question before pressing R. A crash between creating a new file and writing its record leaves an empty file that no later run knows about.

When no redit-local answers, redit runs a terminal editor instead: the program `REDIT_FALLBACK` names, else nano, else vi. What that editor writes is its own, as if the caller had started it: redit's limits of 8 MiB, 40 MiB and text only do not apply, the exit status is that editor's, and an editor such as vi may leave a swap file beside the file.

The copy of redit that setup installs, `~/.local/bin/redit`, can be replaced by any program running as you on that server. Do not let it run as root: for `sudo visudo` and `sudo systemctl edit`, use a copy only root can change, as the README describes; setup and `redit-local doctor HOST` say when that copy is out of date or others can change it.

A server that holds its key can fill your disk slowly: sessions it opens and cancels keep their copies for 14 days, up to 20 sessions a minute of up to 40 MiB each. Only folders from dropped connections are bounded. `redit-local doctor` says how many sessions are kept and about how much they hold, and `redit-local sessions remove all` removes those not open.

Releases are not signed (decision 0015). Each release has a `SHA256SUMS` file to check a download against; it shows the file was not damaged on the way, not who built it.

## Trust between your servers and this computer

redit on a server reaches `redit-local run` on your computer through the socket SSH forwards for your connection. The helper listens on 127.0.0.1 only. Each server has a key of its own, a random 32-byte key that `redit-local setup` makes, installs on the server in `~/.redit/keys`, readable only by you, and keeps a copy of on this computer in the folder `servers` beside the sessions folder (decision 0017). Both sides prove they hold the key before any file, file name or command is sent, and the helper names each session's server by the key that passed, as the name you gave setup, whatever the server says its name is, as in "Opened hosts from web1 in Notepad++.". A file name a server chooses may itself contain words such as "from web2", so the line can mislead, but the name redit-local adds is always the one setup was given. This computer's own key, in the file `key` beside the sessions folder, never leaves it; `redit-local stop` and `redit-local doctor` use it.

While your connection lasts, anyone who can act as you on a server, which includes root there, can use your forwarded socket and that server's key. A connection SSH shares and keeps open with `ControlPersist` lasts after your last window to that server closes. Such a person can open files in editor windows on your computer, named as that server, with content and file names they choose, and can read what you save in those windows while their session lasts. Treat what they send as untrusted: your editor opens it, and an editor may act on a file's content or its extension, as vim's modelines and Emacs's file variables do.

They cannot make redit-local read or write any other file on your computer: a path from a server is only a name to show, and the copies live in a private sessions folder that redit-local reaches through Go's os.Root, so no name or link leads outside it. They cannot make redit-local run any program but the editor you chose, cannot stop `redit-local run`, which only the stop file on your computer allows (decision 0010), and cannot pose as another of your servers, since sessions are named by the key that passed. A server that still holds this computer's key from before per-server keys opens nothing until you run setup for it again.

To cut a server off, run `redit-local servers remove HOST`, which deletes every key kept for that server in the folder `servers`, in any letter case, after asking; `redit-local servers` lists the servers whose keys are kept. Each file there holds a server's key and, on its second line, the server's name, so deleting the file by hand does the same. redit-local reads that file at each new session, so the server opens nothing from then on, without a restart; a session it already opened goes on until you apply or cancel it, or its connection drops, and `redit-local stop` with `stop = "now"` ends it at once. Running setup for that server again then makes a new key and puts it on the server in place of the old one, which is how to replace a server's key.

Inside tmux or screen, redit cannot tell which connection it runs under, so it tries every socket of yours on the server and opens on whichever of your computers answers, naming that computer in the Opened line; `REDIT_CHOOSE_COMPUTER=ask` makes it ask instead. A root tmux or screen started through `sudo -i` hands its `SUDO_UID` to every pane, so another administrator attaching to it reaches the first one's computer.

The helper bounds what a misbehaving server can cost you:

- At most 20 files in a session, 8 MiB each and 40 MiB together.
- At most 20 sessions open at once, refusing another with a line each time.
- At most 20 sessions beginning in any minute, from all servers together, refusing more with a line at most once a minute.
- At most 8 sessions' files being received or written to disk at a time; past that, the SSH terminal says redit-local was busy receiving other sessions' files, and the helper itself says nothing, so many such lines mean a server is holding those places.
- 10 seconds for the handshake, after which a connection that goes 30 seconds without sending a byte of its files is ended.
- No new sessions while 100 folders kept from dropped connections in the last 14 days are waiting; it never deletes an edited copy to make room.

Each refusal the helper says goes to its window and log and, with the default `notifications = "problems"`, comes as a notification.

## Where copies are kept, and for how long

On your computer, each session's copies are in a folder of their own under the sessions folder, readable only by you: `%LOCALAPPDATA%\redit\sessions` on Windows, `~/Library/Application Support/redit/sessions` on macOS, and `$XDG_STATE_HOME/redit/sessions`, or `~/.local/state/redit/sessions`, on Linux. The folder is deleted when the server confirms the write or that nothing changed. It is kept after a cancel, a failure, a dropped connection or a stop, so an edit is not lost when something goes wrong, and kept for 14 days, then removed the next time `redit-local run` starts or makes its hourly look; recover what you need before then. `redit-local sessions` lists the kept sessions, opens one's copies again, which keeps them 14 more days from then, and removes them after asking.

Your editor may keep copies of its own, outside redit's folder and its 14 days: Visual Studio Code's local history, for example, saves a copy of a file at each save. Since sudoedit can send files such as `/etc/shadow`, turn such features off for the sessions folder if that matters to you. The helper's log, `redit-local.log` beside the sessions folder, keeps the names of files and servers, never their content.

On a server, the private copy of each original is in `~/.redit/copies`, readable only by you, or in root's own `~/.redit` when redit runs under sudo. It is deleted as soon as the write finishes or is undone. It stays only after a write that never finished, until you answer the question about it.

## Recovering after a failure

When an edit is not applied on the server, the helper says "Kept:" with the path of each edited copy on your computer, in its window and log; it comes as a notification only with `notifications = "all"`, and `redit-local history` says it again later. Open the copies with `redit-local sessions open NUMBER`, copy what you need, and apply it in a new redit session.

When a write on the server could not be finished or put back, redit says so with the command that copies the kept original back. When a write was cut off by a crash, a kill or a power cut, the next redit you run on that server as the same user, as root for a write made under sudo, asks about each such file: R puts the original back, or removes a file that write created, unless another program holds a lock on it then; D deletes the kept copy, or for a file the write created keeps it, and stops asking; Enter leaves it for the next run. R is offered only when it is safe: only into the same file, never through a link, never into a caller's copy, which putting back would not repair, never to make a file that is gone, never over a change whose modification time is more than a minute after the write began, and never from a damaged copy.

`redit-local doctor` and `redit-local doctor HOST` check this computer and a server and say how to fix each problem they find. `redit-local log` and `redit-local history` say what `redit-local run` said, with times.

## Reporting a security problem

Please report a security problem privately, not in a public issue: on GitHub, open the repository's Security tab at https://github.com/orderofdan/redit/security and choose "Report a vulnerability". Say what you found, the versions of redit and redit-local (`redit --version` and `redit-local version`), the systems involved, and how to reproduce it if you can. Fixes are made on the main branch and published in a new release; only the latest release is supported.
