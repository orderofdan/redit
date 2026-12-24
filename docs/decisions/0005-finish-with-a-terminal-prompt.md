---
status: accepted
date: 2026-12-18
---

# Finish a session with a prompt in the SSH terminal; waiting for the editor is optional

## Context and Problem Statement

redit must know when the user has finished editing. Many editors hand the file to an already running copy and return at once, and no desktop system reports that one document window closed. See `docs/research/local-editors.md`.

## Considered Options

- A prompt in the SSH terminal: Enter applies, C cancels
- Waiting for the editor process to exit
- Applying on every save, as rmate and edit-in-kitty do

## Decision Outcome

Chosen: the prompt, read from `/dev/tty` in raw mode, for every editor. For editors with a reliable wait option, the editor closing also counts as Enter, and the prompt can still cancel. On Enter, redit compares the content and asks whether the user saved when nothing changed.

Applying on every save was rejected because a half-finished save would reach the server, and because the user could not cancel after saving.

### Consequences

- Good: works with every editor, including the Store Notepad and TextEdit.
- Good: raw mode makes Ctrl+C a key, so it cannot kill git, visudo or sudoedit.
- Bad: one extra key press for editors that could have been waited for, until wait mode is configured.

## Update 2026-12-20, wait mode built

Wait mode is built (RD-4.1). The built-in rules for classic Notepad and Notepad++, started with `-multiInst` in a window of its own, wait, and so does an `editor_command` the user marks with `editor_waits = true`. When every editor process of a session has exited, the helper sends redit a new `closed` message, which made the protocol version 2. redit reads it while it asks the user, and takes it as Enter. Two refinements: when the editor closed and nothing changed, the session ends as unchanged at once, rather than asking whether the user saved, since a closed editor holds nothing unsaved; and an editor that exits within three seconds of starting is taken as having handed the files to another program, as the launcher of the Notepad from the Microsoft Store does, so the prompt stays and nothing is applied by mistake.

## Update 2026-12-23, an editor that ends with a problem

An outside review found that any exit of an editor that waits counted as closing it, so an editor that crashed, or that the user forced to quit to abandon a half-finished edit, applied what was last saved. The helper now sends `closed` only when every editor process of the session exits with status 0 after the hand-on time; otherwise, while redit still asks, it says the editor ended with that status and that the question in the SSH terminal decides, where Enter applies what was saved and C cancels (RD-63). An editor closed in the ordinary way exits with 0, which git relies on too, since it gives up a commit when the editor fails, and Notepad, Notepad++ and `code --wait` are common as git's editor; Task Manager's End task on an editor that still responds is expected to close it in that ordinary way, so it would apply; that is not checked yet. For Visual Studio Code the waited process is its command-line part, `Code.exe` running `cli.js` on Windows or the `code` command elsewhere, whose exit status when the editor itself crashes was not tested and may be 0, so a crash there may still apply.

