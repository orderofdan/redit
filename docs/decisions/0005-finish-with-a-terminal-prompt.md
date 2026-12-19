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
