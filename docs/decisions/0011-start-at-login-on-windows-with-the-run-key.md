---
status: accepted
date: 2026-12-21
---

# Start the helper at login on Windows with the Run key

## Context and Problem Statement

`redit-local login on` must make `redit-local run` start each time the owner logs in to Windows, hidden or in a minimized window as the `login` setting says, and `redit-local login off` must undo it (RD-4.3.1.2). It must work for a standard user, without administrator rights, and leave as little behind as possible. With `login = "window"`, the helper must also know when to open its window.

## Considered Options

- A value in the user's Run key, `HKEY_CURRENT_USER\Software\Microsoft\Windows\CurrentVersion\Run`, holding the command.
- A shortcut in the user's Startup folder, which can also carry a minimized show command.
- A Task Scheduler task with a logon trigger.
- For the window: a separate argument in the Run value, such as `run --login`, that tells a login start apart; or opening the window whenever `redit-local run` starts without a console and `login` is `window`.

## Decision Outcome

Chosen: the Run key, and the window whenever `redit-local run` finds no console. The research (docs/research/login-and-notifications.md) found that the Run key needs no administrator rights, is one value to write and delete with `golang.org/x/sys/windows/registry`, already a dependency, and is used by other programs on this PC. A Startup-folder shortcut adds nothing once the manifest gives the program no console, and needs COM calls to write. A scheduled task needs more settings to undo, stops after 72 hours and does not start on battery power by default, and a standard user may register a logon trigger only for themselves. The Run value holds only `"PATH" run`, so the command a user sees in Task Manager's startup list is the one they would type; a start from Win+R with `login = "window"` then also opens the window, which is what that setting asks for whenever the helper has no window. With no extra argument there is nothing for login and the other ways of starting to disagree about.

### Consequences

- Good: `login on` and `login off` touch one registry value of the user's own, and the tests write it into a private hive instead.
- Good: Task Manager's "Startup apps" page lists the value as redit-local, where the owner can switch it off too. Windows then keeps a value of the same name under `Explorer\StartupApproved\Run` and skips the start while it says disabled, so `login on` and `login off` delete that value as well; otherwise a later `login on` would say Done and nothing would start.
- Bad: the value names the program by its path, so after moving `redit-local.exe` the owner must run `login on` again; a command longer than 260 characters is refused, because Windows documents that limit for the Run key (not tested here).
- Bad: Windows before 11 24H2 ignores the manifest and would start the helper at login in an ordinary window that takes the focus, so `login on` and `login off` refuse there.
- Bad: Go's own Ctrl+C handler does not hear a console opened after the program started, so the window needs a handler of its own (docs/DESIGN.md).
