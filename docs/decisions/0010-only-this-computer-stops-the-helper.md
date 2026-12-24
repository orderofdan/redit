---
status: accepted
date: 2026-12-21
---

# Only this computer stops the helper

## Context and Problem Statement

`redit-local stop` asks the `redit-local run` that answers on 127.0.0.1 to stop (RD-4.3.4). It connects as redit does and passes the handshake with this computer's key. But every server set up for this computer holds that key, and reaches the helper through the forwarded socket, so a stop that only needs the key could come from any program of the user's on any of those servers, or from root there. Such a stop would end files open from other servers, and a refused stop would tell that server the names of files open from others. The review of RD-4.3.4 found this in the first version, which also took the mode of the stop (refuse, wait or now) from the request rather than from the owner's own setting.

## Considered Options

- Anything that holds the key may stop the helper, and the helper reads the `stop` setting itself, so a server cannot force a stop now past a setting of refuse. Simple, but a server can still stop an idle helper and learn which files are open.
- Only this computer may stop the helper: `redit-local run` writes a new random secret for each start into a file of its own, readable only by the user, which is never copied to a server, and a stop must carry it. The helper also reads the `stop` setting itself.

## Decision Outcome

Chosen: only this computer (owner, 2026-12-21). `redit-local run` writes 32 random bytes, as 64 hexadecimal digits, into `redit-local.stop` beside its log, readable only by the user, each time it starts, after it holds its port, and removes the file as it ends unless another run has replaced it. `redit-local stop` sends the secret in the `stop` message after the handshake; the helper compares it in constant time and refuses any other with the error `wrong-secret`, says the refusal as a problem, and goes on. The helper reads the `stop` setting from its settings file at each stop, so a changed setting needs no restart, and the request carries no mode.

### Consequences

- Good: a server, which holds the key but never the stop file, cannot stop the helper or learn which files are open from a stop.
- Good: the secret is new for each run and needs no setup step.
- Bad: one more file the helper writes outside its sessions folder, listed in `.claude/rules/safety.md`.
- Bad: a `redit-local run` started with other folders, or by another user, cannot be stopped this way; `redit-local stop` says so and how to stop it by hand.

## Update 2026-12-24, the port in the stop file

The stop file now holds a second line, the port the run listens on (RD-65.6). A run started before the port setting changed went on listening on the old port, which `redit-local stop` never asked, and a second run on the new port started beside it and replaced the stop file. Now stop asks on the stop file's port when this computer's helper passes the handshake there, and otherwise on the setting's port, so a file a crash left behind does not lead it astray; and `redit-local run` does not start while a helper answers on the stop file's port, saying where it runs. The secret is unchanged; a stop file from before, with the secret alone, names no port and leaves the setting's.

## Update 2026-12-24: servers hold keys of their own

Servers no longer hold this computer's key, each its own (decision 0017), and a server's key still passes the handshake, so the stop file, which no server holds, is still what proves this computer.

## Update 2026-12-24: the secret is read after the handshake

`redit-local stop` read the stop file once, before it connected. In the moment after a run began listening, the file was not yet written, or Windows held it open while it was written, and stop said the run had no stop file; a file left by a run that was killed gave a secret the new run refused. CI met the first on Windows. Since `redit-local run` writes the file before it serves, and a handshake passes only once it serves, stop now reads the secret after its handshake passed, which always finds the answering run's own file; it still reads the port from the file before connecting (RD-72).
