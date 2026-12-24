---
status: accepted
date: 2026-12-22
---

# setup runs sudo, through the user's terminal, for StreamLocalBindUnlink

## Context and Problem Statement

Released versions of sshd leave a forwarded socket file behind, and the next connection's forward to the same path then fails with a warning, so plain `ssh HOST` can lose its way to redit-local (decision 0003). `StreamLocalBindUnlink yes` in the server's sshd configuration, for the user, fixes it, but needs root. Until now redit's rule was that its programs never call sudo, and setup only said the commands. The owner asked for the fix on their server and in setup, and chose that setup asks for the sudo password when one is needed (2026-12-22, RD-4.6).

## Considered Options

- How setup gets root: sudo without a password only, saying the commands otherwise; never running sudo and only saying the commands; or sudo with a password asked in the terminal.
- How the password is asked: redit-local reading it and passing it to `sudo -S`, against `ssh -t` giving sudo the user's terminal, so sudo asks for it itself.
- How a broken change is undone: only checking with `sshd -t` before the reload, against also a timer on the server that undoes the change unless a new login proves logins still work.

## Decision Outcome

Chosen: sudo through `ssh -t HOST sudo sh -c SCRIPT`, so sudo's own prompt takes any password on the user's terminal and redit-local never sees it; the change is offered only after the user's yes, as an extra after setup's own changes, and only for a user name with no pattern character or comma. The script arms a systemd timer that removes the drop-in and reloads sshd before it writes anything, creates `/etc/ssh/sshd_config.d/90-redit.conf` only where nothing is, with `Match User NAME`, `StreamLocalBindUnlink yes` and `Match all`, removes it again when `sshd -t` refuses, `sshd -T` still says no for the user or says something else for another user, or the reload fails, and keeps the change only once a new login, which setup makes when the script prints a random nonce, with a connection of its own that shares nothing and asks nothing, writes that nonce back within 60 seconds; the script reads it as the user. A trap undoes what it did when the connection drops or the user presses Ctrl+C. Where there is no sudo or systemd, or sshd does not read the folder, setup gives the commands to run by hand.

### Consequences

- Good: plain ssh always gets its forward on servers where the user may use sudo, with one yes and at most one password.
- Good: a change that stopped new logins undoes itself, and redit-local never handles the password.
- Good: every other rule stands: redit itself never calls sudo, and nothing else is written as root.
- Bad: setup now has a step that runs as root; it is one script, tested in sh with fake sshd, systemctl, systemd-run, runuser and sudo, including a hang-up and a Ctrl+C while it waits, and on a real server only with the owner's OK.
- Bad: the check's new login must ask nothing, so where the user logs in with a password or a key's passphrase the change is always undone, and setup says to use `redit-local ssh` there.
- Bad: a user cannot tell without root whether the setting is on, so the probe sees only whether the drop-in is there, and on Fedora and RHEL, where sshd's folder is closed to users, not even that; the script then says Unchanged when it is already on.
- Bad: servers without systemd, mainly Alpine, which seldom has sudo, get only the lines to add by hand.
- Bad: the script, with its nonce, shows in the server's process list while it runs and in sudo's log; the nonce only proves a new login and is worthless afterwards.
- Bad: a reboot before the timer fires keeps a drop-in no login has proved yet, since a transient timer does not survive a reboot; sshd -t and sshd -T have checked it by then.
- Bad: setup still exits 0 when this extra step fails, since setup's own changes were made; the line says what happened.

## Update 2026-12-22, one drop-in per user (RD-4.7)

The first version used one file, `/etc/ssh/sshd_config.d/90-redit.conf`, holding one user's Match block, so on a server several people use, a second user's probe saw the file, setup never offered the change, and doctor said it was there. Each user's drop-in is now `90-redit-NAME.conf`, named for the user, whose name is checked to hold no pattern character, so it is also a plain file name. The probe counts the user's own file, or the earlier `90-redit.conf` when its Match line names the user, which servers set up the first way keep.

## Update 2026-12-22, Linux servers only (RD-52)

With redit on macOS and FreeBSD servers too, setup offers the change through sudo on Linux only, where systemd runs sshd and the timer can undo it. On macOS it gives the lines for the user's drop-in, which macOS's sshd reads and starts for each connection, so the next connection takes it; on FreeBSD, whose sshd reads no drop-ins, the lines for the end of `/etc/ssh/sshd_config` and `service sshd reload`. The probe also counts the user's Match line in the main file, so doctor sees a change made that way.

## Update 2026-12-24, the timer removes only its own drop-in

An outside review found that the timer removed the drop-in by its path alone, so a timer left by a run killed without its trap could remove a drop-in that a later run, or an administrator, wrote within its three minutes. The drop-in now starts with a comment line naming its run, "# Added by redit-local setup, run NONCE", and the timer removes it and reloads sshd only while that line is there (RD-65.8). The lines setup shows and sshd reads are unchanged. The worst case before was the state before setup when a later run wrote the drop-in, or the loss of an administrator's own file at that path; the window is narrow, and the check is cheap.

