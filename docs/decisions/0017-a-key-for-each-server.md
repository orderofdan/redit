---
status: accepted
date: 2026-12-24
---

# A key for each server

## Context and Problem Statement

Until now every server set up from one computer held that computer's one key (decision 0008), so root on one server could open a session that named another server as its host, and the owner would edit believing it was that server. An outside review of 2026-12-23 raised it, and one server's key could not be replaced or removed without the others. The owner chose a key for each server (2026-12-24).

## Considered Options

- Keep one key per computer, and say in the docs what each server can do with it.
- A key for each server, which the helper finds by trying each kept key in turn, one handshake each: more round trips, and a wrong-key line for each miss.
- A key for each server, sent with a new field in redit's first message.
- A key for each server, named by the first 8 bytes of redit's random challenge.

## Decision Outcome

Chosen: a key for each server, named in redit's challenge (RD-67). setup makes a key for each server and installs it at the server's usual key path, `~/.redit/keys/NAME.key`, and this computer keeps a copy in `servers/KEYID.key` beside its own key, holding the key and the server's name as setup was given it, private to the user. redit's 32-byte challenge starts with the key's KeyID, the first 8 bytes of its SHA-256, the rest random, so the helper knows which key to prove with without a new message field: a helper that keeps one key takes those bytes as randomness, so redit and redit-local of either age meet and a key that differs is said as a wrong key on both sides, never a silent failure, which a new field would have been for a helper from before, as its strict decoding refuses an unknown field. The helper names the session's server by the key that passed, whatever the server says. This computer's own key stays, for `redit-local stop` and `redit-local doctor`, which never open files; a session under it opens nothing, and the helper says to run setup for that server again. The owner chose no compatibility with the shared key, since nothing was released and the owner sets their server up again.

### Consequences

- Good: root on one server can no longer open files named as another server; the helper names the server, not the server itself.
- Good: one server's key can be removed alone, by deleting its file in `servers`; setup reuses a kept key, and replacing one on request is DRAFT-43.
- Bad: every server set up before needs setup again; until then redit there opens nothing on this computer.
- Bad: older kept keys for the same server stay valid in the helper until deleted (DRAFT-43), and setup skips a kept file it cannot use and makes another, without saying so (DRAFT-44).
- Bad: the KeyID travels before anything is proved; it tells nothing about the key, and a program that takes the helper's port while it is down learns a stable name for the server, which says nothing it does not already know.

## Update 2026-12-24

`redit-local servers` lists the servers whose keys this computer keeps, and `redit-local servers remove HOST` removes every key kept for one server, in any letter case, after asking, so the helper refuses that server at its next handshake (RD-99). A key is replaced by removing it and running setup for the server again, which makes a new key when none is kept and offers to replace the old one on the server. The owner chose this over an option of setup's that replaces the key in one step, and over a question at every setup run. The consequences above that name DRAFT-43 are settled by it: one server's keys are removed with the command rather than by deleting files, and older keys kept for the same server are removed with it.
