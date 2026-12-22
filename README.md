# redit

Edit files on your Linux servers in the text editor on your own computer.

Inside an SSH session, `redit /etc/nginx/nginx.conf` opens the file in your editor at home, for example Notepad++ on Windows. When you are done, press Enter in the SSH terminal, or close Notepad++ or Notepad, and redit writes your changes back; press C to cancel and the file is left untouched. A file that does not exist yet opens empty and is created when you apply with something in it; set `REDIT_CREATE=ask` on the server to be asked first. Set redit as the server's `EDITOR` and git, `crontab -e`, `systemctl --user edit` and `sudoedit` open their files on your computer too, and with one more step `sudo visudo` and `sudo systemctl edit`. When no redit-local answers, for example when you log in from another computer, redit opens the file in a terminal editor on the server instead, nano by default. redit never uses sudo itself: root-owned files are edited with `sudoedit`.

redit is made for screen reader users, who find terminal editors such as nano hard to use. Everything it says is short, starts with a status word, and is worded the same way each time.

Status: the first two milestones are done: the first edit, and the everyday editor, with several files at once, a check before writing over a change someone else made, sudo, visudo, `systemctl edit` and crontab as callers, the right computer among several, and `redit-local doctor`. The third, comfort, is under way: closing Notepad++ or Notepad already applies. `redit`, `redit-local run`, `redit-local setup` and `redit-local editor` exist, are tested together through a real SSH server, and have edited files on a real server from Windows with Notepad++ and NVDA: a file the user owns, a root-owned file through `sudoedit`, and the files git and `crontab -e` open.

## Trying it

1. Build `redit-local` with `redit` for Linux inside it: `go run ./internal/dev dist`. The program is `dist/redit-local.exe` on Windows and `dist/redit-local` elsewhere.
2. Choose your editor: `dist/redit-local editor` lists the editors it finds on this computer, such as Notepad++ and Notepad on Windows; each is said on its own line with its number; type the number of yours and press Enter, or press Enter alone to keep the one marked as used now, which saves it. Setup also asks this first when no editor is chosen yet and it finds more than one. Without a choice, redit-local uses the system's own text editor, and says which when it starts; on macOS and Linux, where redit-local has no built-in editors yet, set `editor_command` in the settings file to use another (`docs/SETTINGS.md`).
3. Prepare a server: `dist/redit-local setup HOST`, where HOST is the name you type after `ssh`, with the same capital letters. setup lists each change, one at a time, and asks; type `y` and press Enter for each you want. It makes this computer's key, installs `redit` as `~/.local/bin/redit` on the server, copies the key there, sets `VISUAL` and `EDITOR` to it in your shell's startup file there, such as `~/.profile`, and adds a few lines for HOST to your SSH config, each set of lines between two comment lines that mark them as setup's.
4. Start the helper and leave it running: `dist/redit-local run`. What it says also goes to a log, and `dist/redit-local log` says the latest lines; its problems also come as this computer's own notifications. `dist/redit-local stop` stops it, which is how to stop one running without a window. `dist/redit-local login on` starts it each time you log in, without a window, or in a window with `login = "window"` in the settings file (a minimized one on Windows, Terminal in the background on macOS, a terminal window on Linux). On Windows it needs Windows 11 24H2 or later. `dist/redit-local login off` undoes it; run `login on` again after moving redit-local, since it starts the program from where it was.
5. Check that everything is in place: `dist/redit-local doctor HOST` says which version this is, then, one line for each check, that it is OK or what is wrong and the command that fixes it, without changing anything.
6. Connect with `ssh HOST`, or with `dist/redit-local ssh HOST`, which takes the same options and command as ssh and gives the connection a socket of its own, so a socket an earlier connection left on the server never stops redit from reaching your computer (it needs OpenSSH 9.4 or later, and setup run with it). If you keep other sessions open on the server, as in tmux or a second window, connect with `redit-local ssh HOST`: with plain ssh, a socket left behind then often makes redit ask you to reconnect once. Then edit: `~/.local/bin/redit FILE`, or `redit FILE` when `~/.local/bin` is on your PATH there; `git commit`, `crontab -e` and `sudoedit FILE` use redit too, and `sudoedit a b` opens both files at once. Press Enter in the SSH terminal, or close Notepad++ or Notepad, to save the changes to the server, or press C to cancel.

Programs that run as root: `sudoedit FILE` is the way to edit a system file, because it runs redit as you on a copy and installs the result itself. `sudo visudo` and `sudo systemctl edit` instead run their editor as root, and sudo does not pass on your `VISUAL` and `EDITOR`, so they fall back to nano or vi. To have them use redit, put a copy of redit that only root can change in `/usr/local/bin` once, and name it on the command line, where UNIT is the service to edit:

```
sudo install -m 755 ~/.local/bin/redit /usr/local/bin/redit
sudo EDITOR=/usr/local/bin/redit visudo
sudo EDITOR=/usr/local/bin/redit systemctl edit UNIT
```

Do not point them at `~/.local/bin/redit` itself, through `env_keep` in sudoers, `sudo -E` or the command line: any program that runs as you could replace that file, and would then run as root the next time you edit as root. For the same reason `/usr/local/bin` and the folders above it should be ones only root may write to; `redit-local doctor HOST` says when one is not. Run the `install` line again right after `redit-local setup` updates redit on the server, since the copy is only as good as the file it was made from at that moment; when the copy is too old for your redit-local, redit says so and gives that line, and `redit-local setup` and `redit-local doctor HOST` say so as soon as the copy differs from the redit they install, or is a link, belongs to someone other than root, or may be written by others. Naming a variable on sudo's command line works for users who may run every command, as the `sudo` group may on Debian and Ubuntu and the `wheel` group on Fedora and RHEL; for others sudo refuses to set it.

`redit-local version` and, on a server, `redit --version` say which build you have, with the commit it was built from.

## Working on redit

You need Go 1.27 or later (the module fetches go1.27.5 by itself), Git, and Node.js for the task tracker. Run `go run ./internal/dev setup` once after cloning: it enables the git hooks in `.githooks` and builds the pinned tools. Work is tracked with Backlog.md, which `scripts/backlog` installs inside this repo on first use: `scripts/backlog task list --plain`. To build `redit-local` with the Linux `redit` it installs on servers inside it, run `go run ./internal/dev dist`, or `go run ./internal/dev dist darwin/arm64` for another system, or `go run ./internal/dev dist all` for the six systems a release holds, with a `SHA256SUMS` file to check them; the result is in `dist/`.

## License

GPL-3.0-only: redit is free software under the GNU General Public License, version 3 only. See `LICENSE`.
