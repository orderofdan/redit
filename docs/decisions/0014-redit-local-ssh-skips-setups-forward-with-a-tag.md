---
status: accepted
date: 2026-12-21
---

# redit-local ssh skips setup's forward with an ssh tag

## Context and Problem Statement

`redit-local ssh HOST` (RD-4.5) forwards a socket of its own for each connection, `redit-NAME.ID.sock`, so a socket left behind by an earlier connection never blocks the forward. But setup already wrote `RemoteForward .../redit-NAME.sock` for HOST in the user's SSH config, and ssh adds the forwards of the config to those on its command line, so every connection through `redit-local ssh` would also make the fixed forward, leave its socket behind, and print ssh's warning when that socket is stale. Checked on this PC with OpenSSH 10.3p1 (Git for Windows) and OpenSSH_for_Windows 9.5p2: `ssh -G` lists both forwards; `ClearAllForwardings yes` clears the command line's forward too; a `${VAR}` in the `RemoteForward` path that is not set makes ssh refuse the whole config, so a variable cannot carry the connection's name without breaking plain ssh.

## Considered Options

- A tag: setup's block starts with `Match originalhost HOST !tagged redit-local-ssh`, and `redit-local ssh` runs `ssh -P redit-local-ssh`. Needs OpenSSH 9.4 or later, which added `Tag`, `-P` and `Match tagged`; an older ssh refuses such a config.
- A temporary copy of the user's SSH config without setup's block, given with `-F`. Works with any ssh, but `-F` makes ssh skip the system-wide `ssh_config`, whose place differs between Windows' ssh and Git's.
- Both forwards, with ssh's info messages hidden (`LogLevel ERROR`) and dead sockets removed silently on the server.

## Decision Outcome

Chosen: the tag (owner, 2026-12-21). On both ssh versions here, `ssh -G` on the Match form lists the fixed forward for plain ssh and only the command line's forward with `-P redit-local-ssh`, and the end-to-end test with a real sshd and Ubuntu's ssh 9.6 edits through the Match form. setup reads `ssh -V` and writes the Match form for OpenSSH 9.4 and later, including OpenSSH_for_Windows, and the `Host` form otherwise or when `ssh -V` fails; a second run rewrites a block of the other form. A review of the first version found that the check must cover every ssh on the computer, not only the one on `PATH`, and that setup could not recover a config an older ssh refuses, as first written here; both are handled below.

### Consequences

- Good: plain ssh is unchanged, and `redit-local ssh` makes exactly one forward.
- Good: no copy of the user's config and no hidden messages.
- Bad: with an ssh older than 9.4, `redit-local ssh` cannot skip setup's forward and refuses, saying so.
- Bad: every ssh on a computer reads the same SSH config, so setup writes the Match form only when each one it knows of is 9.4 or later: the one on `PATH` and the one the system ships, `C:\Windows\System32\OpenSSH\ssh.exe` on Windows and `/usr/bin/ssh` elsewhere. An ssh installed elsewhere and not on `PATH` is not seen.
- Bad: a config with the Match form met by an older ssh, such as after copying it to another computer, is refused by that ssh for every host, and setup cannot reach the server to rewrite it; setup and doctor then stop with a problem that says to update ssh or remove setup's lines for that server and run setup again.
- Bad: `ssh -P` sets the connection's tag, which comes before any `Tag` the user sets in the config, so the user's own `Match tagged` blocks do not apply to connections of `redit-local ssh` (from the ssh_config manual; not tested).
- Bad: `Match originalhost` matches the name in any letter case, unlike `Host`, so a block for `Web1` also applies to `ssh web1`.
