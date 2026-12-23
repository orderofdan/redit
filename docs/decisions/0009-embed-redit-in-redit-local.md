---
status: accepted
date: 2026-12-19
---

# Build redit for Linux into redit-local

## Context and Problem Statement

`redit-local setup HOST` copies the `redit` program to the server, built for the server's processor: x86_64 or arm64 Linux. Setup needs a copy of each to choose from, and the copy it installs must speak the same protocol version as the `redit-local` that installs it.

## Considered Options

- Files beside `redit-local`: a build command makes one folder with `redit-local` and both Linux `redit` programs, and setup copies the right one from that folder. Simple, but the owner must keep the folder together, and a `redit-local` moved on its own cannot set up a server.
- Built into `redit-local`: both Linux programs are embedded in `redit-local` when it is built, so the owner has one file. The build has two steps, and `redit-local` is about 6 MB larger.
- Downloaded from the project's GitHub releases: needs the network and a published release, which comes with M4.

## Decision Outcome

Chosen: built into `redit-local` (owner, 2026-12-19), with downloading from GitHub releases as a later option once releases exist. `go run ./internal/dev dist` builds `redit` for linux/amd64 and linux/arm64 into `internal/local/dist`, which git ignores, then builds `redit-local`, which embeds them, and removes the two programs again, also after a failed build. Any other build of `redit-local` therefore embeds only a committed placeholder, never a `redit` older than its own code; builds, lint and tests work without the two programs, and setup built that way says it has no `redit` to install and how to build one that does. `go run ./internal/dev dist darwin/arm64` builds `redit-local` for another system; the target is an argument because `go run` would build the dev program itself for a system set in `GOOS`.

### Consequences

- Good: one file to keep, and the `redit` it installs always matches its own protocol version.
- Good: setup works without the network.
- Bad: `redit-local` is larger by both Linux programs, and the build that ships it has two steps.
- Bad: a `redit-local` built without `dist` cannot install `redit`; setup says so plainly rather than failing later.

## Update 2026-12-19, no flags from the environment

dist runs its builds with `GOFLAGS` emptied (RD-2.6). The end-to-end tests build `redit` with an `e2e` build tag that makes it take `HOME` instead of the user database; a developer's `GOFLAGS=-tags=e2e` must never put that into a release.

## Update 2026-12-22, no download from releases (RD-5.4)

Releases now exist (decision 0015), and the owner decided against setup downloading redit from them. The redit a release would offer for a given redit-local is built in the same release run, so it is the same file as the copy inside redit-local; a download would only matter with a smaller redit-local that has no copy, or with a newer redit on servers, which would need a compatibility promise the protocol does not make. setup keeps installing the built-in copy, with no network needed beyond the SSH connection.

## Update 2026-12-22, macOS and FreeBSD servers (RD-52)

redit now runs on macOS and FreeBSD servers too (docs/research/macos-freebsd-servers.md), so redit-local carries six builds of redit, for Linux, macOS and FreeBSD on x86_64 and arm64, and setup picks one by the server's `uname -s` and `uname -m`. redit-local grows by the four new builds, to about 29 MB for Windows on x86_64 on 2026-12-22; downloading them instead stays declined, as the Update above says.
