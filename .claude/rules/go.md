---
paths:
  - '**/*.go'
  - 'go.mod'
  - 'tools/**'
  - '.golangci.yml'
---

# Go sources

## Structure

- The layout is in docs/DESIGN.md ("How the code is organised"). `cmd/redit` and `cmd/redit-local` only parse arguments and call into `internal/`.
- `internal/core` and `internal/proto` are pure: they take data and return data. They import no `os`, `io/fs`, `net`, `syscall`, `golang.org/x/sys` or `path/filepath` (depguard enforces it; `path` for slash paths is fine). Content comparison, line-ending and byte-order-mark repair, editor arguments, socket choice, Windows file names, the prompt's states and the protocol live there.
- `internal/remote` and `internal/local` stay thin: they do the I/O and call core. Code that differs by OS lives in files named for the OS (`launch_windows.go`, `launch_darwin.go`, `launch_linux.go`), each defining the same small set of functions. Nothing outside those files checks `runtime.GOOS`.
- Running programs (the editor, `ssh`) and anything slow or external goes behind a small interface that tests replace. The interface lives with the code that uses it, not with the implementation.
- Only `internal/output` prints. Every message is built by a function there, and tests pin its exact wording. forbidigo rejects `fmt.Print*`, `os.Stdout` and `os.Stderr` elsewhere.
- Only `main` calls `os.Exit`. Exit statuses follow decision 0004: 0 for applied or unchanged, 1 for cancel and every failure, never 126, 127 or above 127. After redit falls back to a terminal editor by exec, the status is that editor's (decision 0004, Update 2026-12-19). `redit-local ssh`, which stands in for ssh, gives ssh's own status once ssh has run, 255 when a signal ended it (RD-4.5.3).

## Duplication and size

- Reuse before writing: search `internal/` for an existing function, type or test helper first. Logic, messages or test steps that appear a second time move to the lowest package that fits.
- Do not over-engineer: no interface with one implementation unless tests need the seam, no option nobody uses, no dead or commented-out code.
- Functions at most 40 lines and 3 levels of nesting; more than 5 parameters take a struct. The linter enforces these; split the function rather than raising a limit.

## Conventions

- Go 1.27. Use the standard library first: `errors.Is` and `errors.As`, `slices`, `maps`, `t.Context()`, `sync.WaitGroup.Go`, `os.Root` for confined file access in the helper's sessions folder, `encoding/json/v2` for the protocol.
- Errors are wrapped with context (`fmt.Errorf("read %s: %w", name, err)`) and never swallowed. A failure the owner should know about is said once, in plain words, with what to do next.
- Comments explain why, not what. Every exported name has a doc comment that is a full sentence.
- `//nolint` needs the linter's name and a reason; the reviewer challenges weak reasons.
- Nothing specific to one computer in code or defaults: no host names, user names, ports chosen for this PC, or paths outside the documented defaults.
- Settings are TOML, parsed strictly so an unknown key is an error that names it; every key has a default and is documented in `docs/SETTINGS.md`.
