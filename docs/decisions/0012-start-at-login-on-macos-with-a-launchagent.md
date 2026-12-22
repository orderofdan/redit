---
status: accepted
date: 2026-12-21
---

# Start the helper at login on macOS with a LaunchAgent

## Context and Problem Statement

`redit-local login on` must make `redit-local run` start each time the owner logs in to a Mac, hidden or in a window as the `login` setting says, and `redit-local login off` must undo it (RD-4.3.1.3). The research (docs/research/login-and-notifications.md) recommends a LaunchAgent in `~/Library/LaunchAgents`, loaded with `launchctl bootstrap`, with `KeepAlive` restarting the helper after a failure, and Terminal started in the background for the window. Decision 0011 made the Windows side start the helper once at login and restart nothing.

## Considered Options

- `KeepAlive` with `SuccessfulExit` false, as the research suggested, against no `KeepAlive`.
- Loading the agent at once with `launchctl bootstrap gui/UID`, against only writing the file for the next login.
- For the window: the agent runs `open -g -j -a Terminal` on a script that runs the helper, against an AppleScript that tells Terminal to run it in a minimized window, against the helper opening Terminal itself when it starts without a terminal.

## Decision Outcome

Chosen: no `KeepAlive`, no `launchctl`, and the agent running Terminal on a script. A helper that stops with a problem, such as a settings problem or another helper on the port, exits 1, and `KeepAlive` would start it again every ten seconds, each time with a problem notification; Windows does not restart it either. Loading the agent at once would start a second helper beside one the owner already runs; launchd loads the folder at the next login by itself, as Windows runs the Run key then, and a loaded agent whose file is gone runs no more, since it runs only at load. The AppleScript way needs the owner to allow Automation of Terminal, and a helper that opens Terminal itself would have to hand over and exit, which `redit-local run` started by hand should not do. The script is written beside the settings file, `redit-local.command`, readable and runnable only by the user, and `exec`s the helper, so the Terminal window is the helper's.

### Consequences

- Good: login on and off only write and delete files of the user's own; nothing is run, and the tests check the files and `plutil -lint` them on macOS.
- Good: the agent is expected to show under System Settings, General, Login Items, where the owner can switch it off; under which name it shows, redit-local or `open` for the window way, is not yet checked on a Mac.
- Bad: the setting is read when login on writes the agent, so on macOS a changed `login` needs `login on` again, and the lines say so on every system.
- Bad: a helper that crashes is not started again until the next login.
- Bad: a helper started by launchd has launchd's `PATH`, so `editor_command` needs the editor's full path.
- Bad: a start switched off in Login Items stays off after `login on`, since macOS keeps that switch in a database of its own; unlike Windows, login on cannot clear it.

## Update 2026-12-22, doctor reads the Login Items switch (RD-45)

The switch is still out of reach of `login on`, but doctor now reads it: `/usr/bin/osascript -l JavaScript` with a fixed script calls `SMAppService.statusForLegacyURL` on the agent's path, which Apple documents for property lists outside an app on macOS 13 and later and which needs no administrator rights. `requiresApproval` is read as switched off, and doctor then says to switch it on in System Settings, General, Login Items. Anything else, or a failure, leaves doctor saying what the agent file shows, as before. `launchctl print-disabled` does not show the switch, and `sfltool dumpbtm` needs administrator rights, so neither was used (docs/research/login-and-notifications.md).

## Update 2026-12-22, the name under Login Items

On the owner's Mac, macOS 26.7.3, the agent of `login = "hidden"` is listed under System Settings, General, Login Items, Allow in the Background as redit-local, and doctor read its switch there correctly both ways (docs/research/login-and-notifications.md). The name for `login = "window"`, where the agent runs `open`, is still not checked.
