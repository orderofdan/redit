---
status: accepted
date: 2026-12-18
---

# Use redit's own protocol, not rmate's

## Context and Problem Statement

rmate is the best-known protocol for opening server files in a local editor, and several editors have plugins for it. See `docs/research/prior-art.md`.

## Considered Options

- redit's own small protocol
- rmate, so existing rmate scripts and editor plugins work with redit
- redit's own protocol, with optional rmate support in the helper later

## Decision Outcome

Chosen: redit's own protocol, with a version number, the shared-key handshake, and explicit replies for finished, unchanged and error. rmate has no authentication, sends data on every save, and its scripts write to whatever path the other side names. Talking to rmate editor plugins would also break "any editor, no plugins". Accepting rmate connections in the helper can be considered later, off by default, with the documentation saying that redit's safety promises do not hold for the old rmate scripts.

### Consequences

- Good: the protocol carries exactly what redit needs, and is fuzz-tested.
- Bad: existing rmate users cannot point their scripts at redit-local.
