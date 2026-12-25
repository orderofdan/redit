---
status: accepted
date: 2026-12-18
---

# Write redit in Go, as two programs from one module

## Context and Problem Statement

redit has a part that runs on Linux servers and a part that runs on the owner's Windows PC, Macs and Linux machines. The server part must run on any distribution without installing a runtime first. The owner knows C# well and wants tidy, high-quality code with as little duplication as possible.

## Considered Options

- Go for both parts
- C# for both parts, with Native AOT
- C# for the local part and Go for the server part
- One program with subcommands, or two programs

## Decision Outcome

Chosen: Go for both parts (owner, 2026-12-18), built as two programs from one module: `redit` on the server and `redit-local` on the owner's computer. Go builds a static Linux binary for x86_64 and arm64 from Windows with one command; .NET Native AOT cannot build for Linux from Windows. One module means the protocol code exists once. Two programs keep `redit`'s arguments unambiguous: as an editor it must take every argument as a file name, so it cannot have subcommands.

### Consequences

- Good: one language and one protocol implementation; release builds for six targets from any machine.
- Good: `redit` stays a pure editor command, which every program that calls an editor expects.
- Bad: the owner reads and reviews Go, which is less familiar than C#.
- Bad: a C# tray or settings window, if one is ever wanted, would need its own process speaking the protocol.

## Update 2026-12-19, arguments that look like options

"Every argument as a file name" now has two exceptions, both from the callers' own conventions (RD-2.2, `docs/research/editor-callers.md`): a lone `--` and `+NUMBER` before it, which visudo, systemctl and less pass. An argument that starts with `-` before `--` is refused with a message, rather than taken as a file name, because treating an option such as `--wait` as a name would open, and could write, a stray file. A file whose name starts with `-` is still reachable after `--`. redit still has no subcommands, and its options still live only in its config file.

## Update 2026-12-25, where redit's options live

The update above says redit's options live only in its config file. redit on the server has no config file: its options are the `REDIT_` environment variables that docs/SETTINGS.md lists, `REDIT_FALLBACK`, `REDIT_CREATE` and `REDIT_CHOOSE_COMPUTER`, and the problem it says for an argument that looks like an option now points to them (RD-108). The choice itself, no options on the command line, is unchanged.
