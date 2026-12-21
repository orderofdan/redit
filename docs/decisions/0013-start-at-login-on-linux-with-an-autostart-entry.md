---
status: accepted
date: 2026-12-21
---

# Start the helper at login on Linux with an XDG autostart entry

## Context and Problem Statement

`redit-local login on` must make `redit-local run` start each time the owner logs in to a Linux desktop, hidden or in a window as the `login` setting says, and `redit-local login off` must undo it (RD-4.3.1.4). The research (docs/research/login-and-notifications.md) suggested a systemd user service tied to `graphical-session.target` for the hidden way, an XDG autostart entry where there is no systemd user manager, and an autostart entry with `Terminal=true` for the window. systemd's autostart generator, which GNOME and KDE use to run autostart entries, lists `Terminal` among the keys it does not use and runs the `Exec` line directly, so `Terminal=true` gives no terminal there (systemd `src/xdg-autostart-generator/xdg-autostart-service.c`, main branch, read 2026-12-21).

## Considered Options

- A systemd user service for hidden, with an autostart entry as the fallback, against one autostart entry for both ways.
- For the window: `Terminal=true`; a terminal chosen by redit-local from a list of known ones; a setting that names the terminal command; or no window on Linux for now.

## Decision Outcome

Chosen: one autostart entry for both ways, and for the window the first installed of a list of known terminals (owner, 2026-12-21: xdg-terminal-exec, x-terminal-emulator, gnome-terminal, konsole, xfce4-terminal, mate-terminal, each with its own way of taking the command). An autostart entry is one file and needs no `systemctl` call, as macOS needs no `launchctl` (decision 0012); a desktop that runs entries itself starts it inside the session, with its `DISPLAY`, `WAYLAND_DISPLAY` and bus; where the generator runs it, as on GNOME and KDE, it becomes a user unit with `Restart=no` that ends with the session and gets the environment the desktop imported, as a service of our own would. login on writes the entry for the next login and starts nothing now. The terminal is chosen when login on runs and written by its full path; none installed is refused with the list.

### Consequences

- Good: one file to write and delete, the same for every desktop that reads autostart entries, and the tests read it back with the parser redit-local already has for `.desktop` files.
- Good: the window way works on GNOME and KDE, where `Terminal=true` would silently give none.
- Bad: window managers without a desktop, such as i3 or sway, read no autostart entries; their users start the helper from their own config.
- Bad: the terminal opens as an ordinary window at login, not minimized, since Linux has no portable way to ask for that; and a terminal installed or removed later needs `login on` again.
- Bad: the setting is read by login on, as on macOS.
- Bad: where the generator runs the entries, a change by login on or off is expected to take effect only when the user's systemd starts again, so a quick log out and in, an open SSH session or lingering may keep the old behaviour until a reboot (not yet checked on a desktop).

## Update 2026-12-21

The owner asked for Ptyxis and GNOME Console (`kgx`), GNOME's newer terminals, to be added, so that GNOME desktops shipping only one of them have a window too (RD-4.3.1.5). Both come after GNOME Terminal and take the command after `--`, as their sources show (docs/research/login-and-notifications.md). With GNOME's terminals before the other desktops' own, a KDE desktop that also has one of them installed gets that one, unless xdg-terminal-exec or x-terminal-emulator, which follow the user's choice, comes first.
