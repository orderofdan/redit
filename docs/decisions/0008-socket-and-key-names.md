---
status: accepted
date: 2026-12-19
---

# Name each computer's socket and key alike

## Context and Problem Statement

`redit` on a server must find the socket that leads to the owner's computer and the key that proves it is talking to `redit-local` there (decision 0003). The owner may connect to one server from more than one computer, each with its own `redit-local` and its own key, and `setup` on one computer must not break another. The design named sockets with OpenSSH's `%C`, a hash of the connection, but the server cannot compute `%C` to find the matching key, and the design did not say where the key lives.

## Considered Options

- One key per server user, shared by every computer: `setup` on a second computer would have to reuse the first computer's key, which it cannot read.
- Socket names with `%C`, and one key per computer: `redit` cannot tell which key belongs to which socket, so it would try every key on every socket, and each wrong try shows a wrong-key problem in another computer's `redit-local`.
- A name for each computer, used in both the socket's name and the key's name.

## Decision Outcome

Chosen: each computer has a name, which `redit-local setup` makes from the computer's host name: lower-case letters, digits and hyphens. Its socket is `redit-NAME.sock`, in `/run/user/UID` when the server has it and in `~/.redit` otherwise, and its key is `~/.redit/keys/NAME.key`, written as 64 hexadecimal digits and readable only by the user. `redit` lists the `redit-*.sock` sockets in both folders, pairs each with the key of the same name, and uses the first that passes the handshake. A key that other users can read is refused, as OpenSSH refuses such private keys.

### Consequences

- Good: each computer has its own key and socket, and `setup` on one computer never touches another's.
- Good: a name the owner chose reads better than a hash in a listing or a message.
- Bad: two of the owner's computers with the same host name would share a name; `setup` must notice an existing key of that name and ask before replacing it.
- Bad: two connections from the same computer to the same server share a socket path, as they did with `%C`; the stale-socket handling in DESIGN applies unchanged.

## Update 2026-12-19: where the computer keeps its key

The decision named where the key lives on the server, not on the owner's computer. `redit-local run` (RD-2.4.4) reads it from `key` in redit-local's own data folder, beside the `sessions` folder: `%LOCALAPPDATA%\redit\key` on Windows, `~/Library/Application Support/redit/key` on macOS, and `$XDG_STATE_HOME/redit/key` or `~/.local/state/redit/key` on Linux. It is the same 64 hexadecimal digits as on the server, read through the same parser. On Windows the local data folder does not roam with the profile, so the key never leaves the computer through roaming, and the settings folder under `%APPDATA%`, which may roam, holds no secret. `redit-local setup` (RD-2.5) creates the key there, readable only by the user, on Windows through an access list like the session folders'.

## Update 2026-12-21: a socket for one connection

`redit-local ssh HOST` (RD-4.5) forwards a socket named for one connection, `redit-NAME.ID.sock`, where ID is 16 lower-case hexadecimal digits, so a socket left behind by an earlier connection never blocks the next forward. A computer's name has no dot, so `redit` reads NAME before the dot and pairs the socket with `NAME.key` as before (RD-4.5.1). Since every such connection leaves its socket behind, `redit` removes a dead one without saying so, and still says when it removes a dead `redit-NAME.sock` or cannot remove a socket, without the advice to reconnect for one of a single connection. Several live sockets of one name are one computer, since the name picks the key, so `redit` uses the first and never asks the user to choose between two of the same name; before, a computer whose socket was in both socket folders was offered twice.

## Update 2026-12-24: a key for each server

The key at `~/.redit/keys/NAME.key` on a server is now that server's own, which setup makes and this computer keeps a copy of, not this computer's key, so one server can no longer open files named as another (decision 0017, RD-67). The names are unchanged: the socket and the key file on the server keep this computer's name, so redit still pairs them, and the computer's own key, beside the sessions folder, stays for `redit-local stop` and `redit-local doctor`.

