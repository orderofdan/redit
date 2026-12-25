# Redit's protocol

Version 2, written 2026-12-19 (RD-2.1) and changed on 2026-12-20 (RD-4.1), when the `closed` message was added and the version and the proof labels went from 1 to 2, and on 2026-12-21 (RD-4.3.4), when `stop`, `busy` and `stopping` were added without a new version, as described under "Stopping the helper", and later that day (RD-20), when a message of files came to carry at most 20, also without a new version: an older redit that sends more has its open dropped without a reply; and on 2026-12-24 (RD-67), when redit's challenge came to start with its key's KeyID, also without a new version, since the challenge was already 32 bytes that a helper from before takes as random. `internal/proto` implements it; decision 0003 explains the handshake and decision 0006 why Redit has its own protocol.

`redit` on the server connects to the helper, `redit-local run`, through the Unix socket that SSH forwards to the helper's TCP port. Both sides speak the same protocol version. Nothing about a file is sent until the handshake has succeeded.

## Frames

Every message is one frame: a 4-byte length in big-endian order, then that many bytes of JSON. The length is never 0. Before the handshake succeeds, a frame is at most 4 KiB, so a stranger cannot make either side hold a large message. After it, a frame is at most 64 MiB, and only redit's `open` and the helper's `content` carry file content: the helper takes every other message from redit only up to 4 KiB, and lets a frame's body grow as it arrives rather than holding what its length says (RD-64). A file is at most 8 MiB, the largest Redit edits, and one message holds at most 40 MiB of files, five at the largest size, which base64 keeps within the frame limit, and at most 20 files (owner, 2026-12-21, RD-20). A file's path is at most 4096 bytes, Linux's PATH_MAX. A path can still be longer, through a deep working folder or bytes that are not UTF-8 and become a three-byte character each, so redit sends such a path cut to its last 4096 bytes, starting at a character: the helper only shows it, and the file's name stays.

## Messages

Each message is a JSON object with a `type` field. JSON is read strictly: an unknown field, a repeated field, invalid UTF-8, or a field that belongs to another type makes the message invalid. Byte strings, such as file content, challenges and proofs, are base64. Text a side may print, the `host`, `editor`, `text` and each file's `path`, holds only characters that print, so neither side can be made to print escape sequences, line breaks or direction overrides; a `code` is a short word of lower-case letters and hyphens. The types and their fields:

- `hello`, from redit: `version` and a 32-byte `challenge`. The challenge's first 8 bytes are the first 8 of the SHA-256 of redit's key, which names the key without telling it, and the other 24 are random (RD-67). The helper proves with the server's own key that they name (decision 0017), and with this computer's own key for any other value, or when the file kept for that value cannot be used, which `redit-local stop` and doctor use and under which the helper opens no session, answering an `open` with `wrong-key`; a helper from before, which keeps one key, takes them as part of a random challenge. So redit and redit-local of either age still meet, and when their keys differ, both say it as a wrong key. The format did not change, so the version stays 2.
- `challenge`, from the helper: `version`, its own 32-byte `challenge`, and a 32-byte `proof`.
- `proof`, from redit: a 32-byte `proof`.
- `ready`, from the helper: no fields. The handshake has succeeded.
- `error`, from either side: a `code`, and an optional `text`. The handshake's codes are `wrong-key` and `version`, which carries the sender's `version`. The helper answers a `stop` without its secret with `wrong-secret`, and an `open` under this computer's own key, which servers no longer hold, with `wrong-key`, after the handshake passed (RD-67). During a session the helper reports `not-opened` when it could not make its copies or start the editor, or when it is stopping and opens no new files, or when it already runs 20 sessions, the most it runs at once, or when 100 session folders left by connections that dropped are waiting (RD-40), or when 20 sessions began in the last minute (RD-41), and `opening-full` when an `open` message larger than 4 KiB came while it held as many such messages as it holds at once, eight, each from its reading until its files are written to disk, which it then reads and drops (RD-64, RD-89), and `not-read` when it could not read an edited copy for `fetch`, after which redit asks the user again and may fetch once more; it gives no `text`, and says the details on its own side, where the owner sees them.
- `open`, from redit: `files`, each with a `path` and `content`, the `host` as the user knows it, and the `line` to start on. The helper names the server by the key that passed, as setup was given it, and shows the `host` only in the line that refuses an `open` under this computer's own key, as what the server says it is (RD-67). The helper uses a path only as a name to show, never as a path on its computer.
- `opened`, from the helper: the `editor` that opened the files, and `waits` when the editor reports that it closed.
- `fetch`, from redit: asks for the files' current content.
- `content`, from the helper: `files` with their current content.
- `done`, from redit: the `outcome`, one of `saved`, `unchanged`, `cancelled` or `failed`, so the helper knows whether to keep the edited copy.
- `closed`, from the helper: no fields. The editor that waits, as `opened` said with `waits`, has closed: every editor process of the session has exited, each with exit status 0, and not within three seconds of starting, which would mean it handed the files to another program; when one ended with another status, as after a crash, the helper sends nothing and says so on its own side, so the user answers redit's question (RD-63). The helper sends it at most once, at any time after `opened` and before redit's `done`, so redit reads it while it asks the user, and passes it over when it comes before a reply. `redit` takes it as the user's Enter (decision 0005).
- `stop`, from `redit-local stop`, in place of `open`: a 32-byte `proof`, the secret from the helper's stop file.
- `busy`, from the helper: `files`, each with only a `path`, at least one, naming the files open now, each with its server, as "hosts from web1". The helper does not stop.
- `stopping`, from the helper: `files` as for `busy`, possibly none, and `waits` when the helper waits for those files to end before it stops.

## The handshake

Both sides hold the same 32-byte key: the server's own, which `redit-local setup` makes for that server and installs there, and this computer keeps in `servers/` beside its own key (decision 0017). This computer's own key, which never leaves it, is the one `redit-local stop` and doctor use. Each side sends a random challenge, and each proves it holds the key with HMAC-SHA256 under the key, over a label for its role and then both challenges, redit's first. The labels are `redit/2 helper proof` and `redit/2 redit proof`, so neither side's proof can be sent back as the other's.

1. `redit` sends `hello`.
2. The helper sends `challenge`, with its proof.
3. `redit` checks the helper's proof. Only then does it send `proof`, so redit proves nothing to, and sends nothing but its hello to, a program that does not hold the key.
4. The helper checks redit's proof and sends `ready`.

When a side finds a wrong proof, it sends `error` with the code `wrong-key` before it stops, so both sides report the same problem. When the first message names another version, the side that reads it sends `error` with the code `version` and its own version. It reads the version before the rest of the message, so a newer side whose messages have other fields is still told about the mismatch.

When a side reads a message it cannot accept during the handshake, it closes the connection without a reply, and the other side reports that the connection was closed. Until the handshake succeeds, the other side is not proved, so an `error` message's `text` is not shown: only its code, a short word. The reason a side gives for refusing a message is always in its own words; it never repeats a type, a field name or other text from the message.

The helper answers anyone who connects with its challenge and proof. That is safe: the proof is an HMAC over a challenge the helper has just made, which says nothing about the key and cannot be used in any later handshake. `redit` proves itself only after it has checked the helper's proof.

The protocol version is not covered by the proofs themselves; the labels are. A later version must change the labels, so that proofs made for one version can never complete a handshake of another.

After `ready`, the session's messages may be sent, and the handshake's messages may not. `redit` may also close the connection after `ready` without sending anything: it passes the handshake with the helpers on each computer before it asks the user which one to use, closes all of them, and connects again to the one chosen. `redit-local doctor` does the same on the user's own computer, to check that `redit-local run` answers with the computer's key. The helper treats that as no session and says nothing; a wrong key or another version is reported as for any connection.

## Stopping the helper

`redit-local stop` connects to the helper on the user's own computer and passes the handshake as redit does, then sends `stop` with the secret the helper wrote into its stop file, `redit-local.stop` beside its log, when it started; it connects on the port that file names when this computer's helper answers there, and otherwise on the port setting (RD-65.6). Every server's own key passes the handshake, but no server holds that file, so only this computer can stop the helper (decision 0010). The helper refuses a `stop` with any other secret with `error` and the code `wrong-secret`, says so on its own side, and goes on.

The helper reads its `stop` setting from its settings file when the `stop` comes, so a changed setting needs no restart.

- With files open and the setting `refuse`, the helper answers `busy` with their names and closes the connection, and goes on as before.
- Otherwise the helper answers `stopping` with the names of the files open now, and opens no new files: an `open` gets `error` with `not-opened`. With `now` it ends every session at once, as when it is stopped with Ctrl+C, keeping each session's edited copy. With `wait` the open sessions go on until each ends as usual, and `stopping` carries `waits`; meanwhile the helper still answers `stop`, so a later one, with the setting changed to `now`, stops it at once, and a later one with `refuse` answers `stopping` again, since it already stops.
- Once no session is open, the helper stops listening, closes connections still in the handshake, and when every session has ended, closes each stop's connection, which `redit-local stop` reads as the helper having stopped. When `stopping` carries `waits`, `redit-local stop` does not wait for that.

The three messages came after version 2 was released between the owner's own computers and servers, without a new version: redit on the servers never sends or receives them, so a new version would only make every server's redit be updated for nothing. A helper from before them reads `stop` as a message of an unknown type and closes the connection, which `redit-local stop` reports as another version of redit-local run that it cannot stop, with how to stop it by hand.

## Timeouts

The protocol has no timeouts of its own. The programs set deadlines on the connection: redit, so that a socket whose helper is not running, which connects and then says nothing, is taken as no helper, and redit falls back to a terminal editor, rather than waited on; and the helper, so that a stranger who connects and says nothing cannot hold connections open. The handshake, whose frames are small and come from anyone, has one deadline for all of it, so a stranger cannot stretch it a byte at a time. After it, each deadline counts the time without a byte moving rather than the whole exchange, so a large message on a slow link takes as long as it needs; a write moves at most 64 KiB under one deadline, so with a 30-second deadline it fails only below about 2 KiB a second (RD-27).
