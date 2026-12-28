# Redit

Edit files on your Linux, macOS and FreeBSD servers in the text editor on your own computer.

Inside an SSH session, `redit /etc/nginx/nginx.conf` opens the file in your editor at home, for example Notepad++ on Windows. Press Enter in the SSH terminal, or close an editor redit-local waits for, such as Notepad++, and Redit writes your changes back; press C to cancel and the file is left untouched. Set redit as the server's `EDITOR`, which setup offers to do, and git, `crontab -e` and `sudoedit` open their files on your computer too. When no redit-local answers, for example when you log in from another computer, Redit opens the file in a terminal editor on the server instead, nano by default.

Redit is made for screen reader users, who find terminal editors such as nano hard to use. Everything it says is short, starts with a status word, and is worded the same way each time.

There are two programs: `redit-local` runs on your computer, and `redit` runs on the server. You only install `redit-local`; it carries `redit` inside it and installs it on each server for you.

Status: 0.1.0, the first release, was published on 2026-12-25. Redit has edited files on real servers from Windows with Notepad++ and NVDA. CHANGELOG.md says what each release holds.

[SECURITY.md](SECURITY.md) says what Redit guarantees for the files it writes and what it cannot, what a server can and cannot do on your computer, where copies are kept and for how long, how to recover after a failure, and how to report a security problem.

## Installing

On Windows, in PowerShell:

```powershell
irm https://github.com/orderofdan/redit/releases/latest/download/install.ps1 | iex
```

On macOS or Linux, in a terminal:

```sh
curl -fsSL https://github.com/orderofdan/redit/releases/latest/download/install.sh | sh
```

The script downloads `redit-local` for your computer from the latest release, checks it against the release's `SHA256SUMS` file, and installs nothing if they differ. On Windows it installs `redit-local.exe` into `%LOCALAPPDATA%\Programs\redit` and adds that folder to your `PATH`; if a new PowerShell window then does not find `redit-local`, sign out and in once. On macOS and Linux it installs `redit-local` into `~/.local/bin`, and when that folder is not on your `PATH`, it gives the one line to run to add it. It says Installed when it is done, or Problem and what to do.

The programs are not signed. Downloading with curl, as the scripts do, avoids the warnings browsers' downloads get. If Smart App Control is on in Windows 11, it may still block redit-local; Microsoft offers no way to allow one program, only turning Smart App Control off in Windows Security.

To install by hand instead, or to install a release other than the latest, download `redit-local` for your system and processor and `SHA256SUMS` from the release's page on GitHub, and check that the program's checksum, from `sha256sum`, `shasum -a 256` or `Get-FileHash`, is the one `SHA256SUMS` gives for it. Rename it to `redit-local`, or `redit-local.exe` on Windows, and put it in a folder on your `PATH` where it can stay, since `redit-local login on` starts it from there; on macOS and Linux, make it executable with `chmod 755`. A program downloaded with a browser is marked as coming from the internet: on Windows run `Unblock-File` on it, and on macOS run `xattr -d com.apple.quarantine` on it.

## Setting up

1. Choose your editor: `redit-local editor` lists the editors it finds, such as Notepad++, Notepad and Visual Studio Code on Windows, each on its own line with its number. Type the number of yours and press Enter. Without a choice, redit-local uses the system's own text editor. To use an editor it does not list, set `editor_command` in the settings file (docs/SETTINGS.md).
2. Start the helper: `redit-local login on` starts it each time you log in, without a window. To start it now, run `redit-local run` and leave it running, or log out and in.
3. Prepare each server: `redit-local setup HOST`, where HOST is the name you type after `ssh`. Setup says each change it would make and asks before each one; type `y` and press Enter for the ones you want.
4. Check: `redit-local doctor HOST` checks everything on this computer and on the server, and for anything that is wrong, says the command that fixes it.

Setup connects with your computer's own `ssh`, so it logs in exactly as `ssh HOST` does: as the `User` your SSH config gives for HOST, or else as your user name on this computer, with the same keys, port and password prompts. It does not take `user@host`. To use another account, give it a name of its own in your SSH config (`~/.ssh/config`, which on Windows is in your user folder), then run `redit-local setup myserver` and connect with `ssh myserver`:

```
Host myserver
    HostName server.example.com
    User admin
```

Setup installs `redit` on the server as `~/.local/bin/redit`, sets `VISUAL` and `EDITOR` to it in your shell's startup file there, gives this computer and the server each a key, so that one server can never pose as another, and adds a few lines for HOST to your SSH config, between two comment lines that mark them as setup's. You may move those lines to a file your SSH config includes, or write one block there for several servers: setup and doctor accept them wherever ssh finds them. Last, where the server has sudo and systemd, it offers to let sshd replace a socket an earlier connection left behind, for your user only, so that a plain `ssh HOST` always reaches redit-local; on other servers it gives the lines to add by hand. It checks that change with a new login, which must ask nothing, as with a key in your SSH agent; where you log in with a password, connect with `redit-local ssh HOST` instead. Setup changes nothing you do not agree to.

## Editing

Connect with `ssh HOST`, then run `~/.local/bin/redit FILE`, or `redit FILE` when `~/.local/bin` is on your `PATH` there. The file opens in your editor. To apply your changes, press Enter in the SSH terminal; with an editor redit-local waits for, such as Notepad++, classic Notepad or Visual Studio Code, closing it or the file's tab applies too, and Redit says which when it opens the file. To cancel, press C. `redit a b` opens several files at once, and a file that does not exist yet opens empty and is created when you apply with something in it; set `REDIT_CREATE=ask` on the server to be asked first (docs/SETTINGS.md).

Programs that run an editor use Redit too: `git commit`, `crontab -e`, `systemctl --user edit`, and `sudoedit FILE`, which is the way to edit a file owned by root.

If you keep other sessions open on the server, as in tmux or a second window, connect with `redit-local ssh HOST` instead. It takes the same options as ssh and gives each connection a socket of its own, so a socket an earlier connection left behind never stops redit from reaching your computer. It needs OpenSSH 9.4 or later on your computer, and setup run with it.

After a cancel, a failure or a dropped connection, your edited copies stay on this computer for 14 days. `redit-local sessions` lists them, newest first; `redit-local sessions open NUMBER` opens one session's copies in your editor again, and `redit-local sessions remove NUMBER`, or `remove all`, removes them.

If some copies are missing, `redit-local sessions open NUMBER` opens the available ones, names the ones it could not open and exits with status 1. Check the session folder before removing it. Starting the editor keeps the session for another 14 days. If the editor cannot start, the expiry date stays the same.

## Commands

- `redit-local run`: the helper, which waits for redit and opens files in your editor. `redit-local stop` stops it.
- `redit-local login on` and `redit-local login off`: start the helper when you log in, or stop doing so. With `login = "window"` in the settings file, it starts in a window. On Windows it needs Windows 11 24H2 or later. Run `login on` again after moving redit-local.
- `redit-local setup HOST`: prepares a server, or updates its redit.
- `redit-local doctor HOST`: checks that everything is in place, without changing anything.
- `redit-local editor`: chooses your editor.
- `redit-local ssh HOST`: connects as ssh does, with a socket of its own.
- `redit-local servers`: lists the servers this computer keeps keys for. `redit-local servers remove HOST` deletes one server's key after asking, so that server opens nothing on this computer from then on; running setup for it again gives it a new key.
- `redit-local sessions`: lists the copies kept from sessions, with `open` and `remove` as above.
- `redit-local log`: says the helper's latest lines. `redit-local history` says how the latest 50 sessions ended, newest first.
- `redit-local version`, and `redit --version` on a server: say which build you have.

The helper's problems also come as notifications on your computer.

## Editing as root

`sudoedit FILE` is the way to edit a system file: it runs redit as you on a copy and installs the result itself. `sudo visudo` and `sudo systemctl edit` instead run their editor as root, and sudo does not pass on your `VISUAL` and `EDITOR`, so they fall back to nano or vi. To have them use redit, put a copy of redit that only root can change in `/usr/local/bin` once, and name it on the command line, where UNIT is the service to edit:

```
sudo install -m 755 ~/.local/bin/redit /usr/local/bin/redit
sudo EDITOR=/usr/local/bin/redit visudo
sudo EDITOR=/usr/local/bin/redit systemctl edit UNIT
```

Never point them at `~/.local/bin/redit` itself, through `env_keep` in sudoers, `sudo -E` or the command line: any program that runs as you could replace that file, and it would then run as root the next time you edit as root. For the same reason, `/usr/local/bin` and the folders above it must be ones only root may write to; `redit-local doctor HOST` says when one is not. Run the `sudo install` line again each time setup updates redit on the server; redit, setup and doctor say when the copy is out of date. Naming a variable on sudo's command line works for users who may run every command, as the `sudo` group may on Debian and Ubuntu and the `wheel` group on Fedora and RHEL; for others sudo refuses to set it.

## Updating

Run `redit-local stop`, run the line from Installing again, and start the helper again with `redit-local run`, or log out and in. Then run `redit-local setup HOST` for each server, so it gets the redit inside the new redit-local; `redit-local doctor HOST` says when a server's redit differs.

## Working on Redit

[CONTRIBUTING.md](CONTRIBUTING.md) says how to report a problem, how to set up and run the checks, and what a pull request must meet.

To build `redit-local` with the `redit` it installs on servers inside it, run `go run ./internal/dev dist`; the result is `dist/redit-local`, which you run wherever this README says `redit-local`. `go run ./internal/dev dist darwin/arm64` builds it for another system, and `go run ./internal/dev dist all` for the six systems a release holds, with a `SHA256SUMS` file to check them.

## License

GPL-3.0-only: Redit is free software under the GNU General Public License, version 3 only. See `LICENSE`.
