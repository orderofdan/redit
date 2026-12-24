---
status: accepted
date: 2026-12-18
---

# Reach the local helper through an SSH-forwarded Unix socket, with a shared-key handshake

## Context and Problem Statement

`redit` on the server must reach `redit-local` on the owner's computer, from inside an ordinary SSH session, on Windows, macOS and Linux clients, without other users on the server being able to use or read the channel. See `docs/research/ssh-socket-forwarding.md` and `docs/research/prior-art.md`.

## Considered Options

- A remote Unix socket forwarded to a local TCP port (`RemoteForward /path.sock localhost:PORT`)
- A remote TCP port forwarded to a local TCP port, as rmate does
- Sending the file inside the terminal stream with escape sequences, as kitty's edit-in-kitty does
- A unique socket path per connection through a launcher (`redit-local ssh HOST`)

## Decision Outcome

Chosen: a remote Unix socket, created by sshd with mode 0600, forwarded to `127.0.0.1:PORT` on the owner's computer, with a path set by `redit-local setup` per server (`/run/user/UID/redit-%C.sock`, or under `~/.redit/`). `redit` picks the socket whose listening sshd is its own ancestor (`SO_PEERCRED`), and falls back to the live socket that passes the handshake. Both sides prove they hold a 32-byte key with HMAC-SHA256 over two random challenges before any content is sent. Where the owner has root, setup offers `StreamLocalBindUnlink yes`; the launcher comes later as the fallback for servers that cannot be changed.

A remote TCP port lets every user on the server connect, as rmate does. The terminal-stream approach needs terminal support that Windows Terminal does not have. The local side is TCP because the OpenSSH shipped with Windows cannot connect to local Unix sockets.

### Consequences

- Good: works with plain `ssh` on all three client systems; other users on the server cannot connect.
- Good: the handshake protects against another local program on the helper's port and against other processes on the server.
- Bad: released sshd versions leave stale socket files, which break the next forward unless the server sets `StreamLocalBindUnlink yes`.
- Bad: PuTTY cannot forward Unix sockets, and mosh cannot forward at all.
- Bad: root on the server can always connect; this is accepted, as root can read the files anyway.

## Update 2026-12-19, socket names

Sockets are named `redit-NAME.sock`, where NAME is the computer's name that `redit-local setup` chooses, rather than with `%C`, and each computer's key is `~/.redit/keys/NAME.key` on the server (decision 0008). The server cannot compute `%C`, so it could not pair a socket with the key of the computer it leads to. Like `%C`, a fixed name is the same for Git Bash's ssh and Windows' ssh and differs between the owner's computers.

## Update 2026-12-20, choosing among sockets

How redit picks a socket is settled (RD-3.5). It connects to every `redit-NAME.sock` socket first. The sockets whose listening sshd is one of redit's ancestors, found through `SO_PEERCRED` and `/proc`, belong to this SSH connection, and when there is such a socket, only it is tried: when its helper does not answer, redit falls back to a terminal editor rather than open the files on another computer, where a screen reader user would wait for a window that never appears. Only when no socket is this connection's, as inside tmux or screen, or on a server other than Linux, does redit try every live socket, running the handshakes at the same time so a silent one delays no other. When helpers on several computers pass, it asks which computer the user is at, each on its own line with its number. When one passes, it opens the files there and names that computer in the line that says they opened, so a file that went to another computer is heard at once; `REDIT_CHOOSE_COMPUTER=ask` on the server makes it ask even then (owner, 2026-12-20).

## Update 2026-12-21

Besides `redit-NAME.sock`, `redit` now also connects through `redit-NAME.ID.sock`, a socket `redit-local ssh` forwards for one connection; decision 0008, Update 2026-12-21, has the details (RD-4.5.1).

## Update 2026-12-24, asking when unproven, reconsidered

An outside review recommended that redit ask which computer whenever it cannot prove the connection's, even when only one helper answers. The owner first chose it, then, once it was clear that it asks not only inside tmux or screen but also in a second plain `ssh HOST` window to the same server, whose forward cannot be the proven one, chose to keep the default of 2026-12-20: one helper that answers is used and named in the Opened line, and `REDIT_CHOOSE_COMPUTER=ask` asks even then (RD-68). `redit-local ssh` gives each connection its own proven socket for those who want neither.

## Update 2026-12-24: a key for each server

The key both sides prove they hold is now the server's own, which setup makes for each server, and redit's challenge starts with its KeyID so the helper knows which to prove with (decision 0017, RD-67). The handshake itself is unchanged.
