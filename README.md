# redit

Edit files on your Linux, macOS and FreeBSD servers in the text editor on your own computer.

Inside an SSH session, `redit /etc/nginx/nginx.conf` opens the file in your editor at home, for example Notepad++ on Windows. When you are done, press Enter in the SSH terminal, or close Notepad++ or Notepad, or the file's tab in Visual Studio Code, and redit writes your changes back; press C to cancel and the file is left untouched. A file that does not exist yet opens empty and is created when you apply with something in it; set `REDIT_CREATE=ask` on the server to be asked first. Set redit as the server's `EDITOR` and git, `crontab -e`, `systemctl --user edit` and `sudoedit` open their files on your computer too, and with one more step `sudo visudo` and `sudo systemctl edit`. When no redit-local answers, for example when you log in from another computer, redit opens the file in a terminal editor on the server instead, nano by default. redit never uses sudo itself: root-owned files are edited with `sudoedit`.

redit is made for screen reader users, who find terminal editors such as nano hard to use. Everything it says is short, starts with a status word, and is worded the same way each time.

Status: three milestones are done: the first edit; the everyday editor, with several files at once, a check before writing over a change someone else made, sudo, visudo, `systemctl edit` and crontab as callers, the right computer among several, and `redit-local doctor`; and comfort, with closing the editor to apply, the system's default editor, starting at login, notifications, `redit-local stop` and `redit-local ssh`. The fourth, the first release, is under way. redit has edited files on a real server from Windows with Notepad++ and NVDA: a file the user owns, a root-owned file through `sudoedit`, and the files git and `crontab -e` open.

[SECURITY.md](SECURITY.md) says what redit guarantees for the files it writes and what it cannot, what a server can and cannot do on your computer, where copies are kept and for how long, how to recover after a failure, and how to report a security problem.

## Installing

Each release on GitHub holds `redit-local` for Windows, macOS and Linux, on x86_64 (named amd64) and on arm64, with the server's `redit` inside it, and a file `SHA256SUMS` to check a download against. The programs are not signed. Downloading with `curl`, as below, avoids the warnings a browser download gets; the commands fetch the latest release, and `releases/download/v0.1.0/` in place of `releases/latest/download/` fetches a given one. Put the program in a folder where it can stay: `redit-local login on` starts it from where it is.

On Windows, in PowerShell:

```powershell
$dir = "$env:LOCALAPPDATA\Programs\redit"
$arch = if ([Runtime.InteropServices.RuntimeInformation]::OSArchitecture -eq 'Arm64') { 'arm64' } else { 'amd64' }
$name = "redit-local-windows-$arch.exe"
$url = 'https://github.com/orderofdan/redit/releases/latest/download'
New-Item -ItemType Directory -Force $dir | Out-Null
Set-Location $dir
curl.exe -fLO "$url/$name"
curl.exe -fLO "$url/SHA256SUMS"
if ((Get-FileHash $name).Hash -eq (Select-String -Path SHA256SUMS -SimpleMatch $name).Line.Split(' ')[0]) {
    Move-Item -Force $name redit-local.exe
    $path = (Get-Item HKCU:\Environment).GetValue('Path', '', 'DoNotExpandEnvironmentNames')
    if (($path -split ';') -notcontains $dir) {
        Set-ItemProperty HKCU:\Environment Path ((@($path, $dir) | Where-Object { $_ }) -join ';') -Type ExpandString
        [Environment]::SetEnvironmentVariable('REDIT_INSTALL', $null, 'User')
    }
    "Installed: $dir\redit-local.exe"
} else {
    'Problem: the download does not match SHA256SUMS. Run these lines again.'
}
Remove-Item SHA256SUMS
```

It says Installed when the download matched `SHA256SUMS`, and installs nothing otherwise.

It adds the folder to your own `PATH`, keeping entries such as `%USERPROFILE%` as they are, and the line with `REDIT_INSTALL`, a variable it does not keep, tells Windows that `PATH` changed, so a new PowerShell window opened from the Start menu finds `redit-local`. If it does not, sign out and in once.

With Smart App Control on, Windows 11 may block redit-local, since it is not signed; Microsoft offers no way to allow one program, only turning Smart App Control off in Windows Security. A program downloaded with a browser instead is marked as from the internet, and Windows SmartScreen asks before Explorer runs it; run `Unblock-File` on it first.

On macOS or Linux, in a terminal:

```sh
cd "$(mktemp -d)"
arch=$(uname -m); case $arch in x86_64) arch=amd64;; aarch64) arch=arm64;; esac
name=redit-local-$(uname -s | tr '[:upper:]' '[:lower:]')-$arch
url=https://github.com/orderofdan/redit/releases/latest/download
curl -fLO "$url/$name" && curl -fLO "$url/SHA256SUMS"
grep " $name\$" SHA256SUMS | shasum -a 256 -c && mkdir -p ~/.local/bin && install -m 755 "$name" ~/.local/bin/redit-local
```

The `shasum` line says the program's name and `OK`, then installs it, when the download matches, and says `FAILED` and installs nothing otherwise; on a Linux without `shasum`, use `sha256sum -c` in its place. If curl says 404, there is no build for this computer's processor: releases are for x86_64 and arm64.

If `command -v redit-local` then finds nothing, `~/.local/bin` is not on your `PATH`. On macOS, add `export PATH="$HOME/.local/bin:$PATH"` to `~/.zprofile`, or to `~/.bash_profile` if your shell is bash, and open a new Terminal window. On Debian and Ubuntu, `~/.profile` adds the folder at login when it exists, so log out and in once. On other Linux systems, add the same line to `~/.bash_profile` if you have one, otherwise to `~/.profile`, and log in again.

On macOS, a program downloaded with a browser instead is quarantined, and macOS refuses to open it; run `xattr -d com.apple.quarantine` on the downloaded file before installing it.

To update, run `redit-local stop`, run the same commands again, start redit-local again, and run `redit-local setup HOST` for each server, so it gets the redit inside the new redit-local; `redit-local doctor HOST` says when a server's redit differs. docs/research/unsigned-downloads.md has the sources for this section.

## Trying it

1. Install `redit-local` as Installing above says, or build it with `redit` for the servers inside it: `go run ./internal/dev dist`, which puts it in `dist/`, and run it as `dist/redit-local` wherever the steps below say `redit-local`.
2. Choose your editor: `redit-local editor` lists the editors it finds on this computer, such as Notepad++, Notepad and Visual Studio Code on Windows; each is said on its own line with its number; type the number of yours and press Enter, or press Enter alone to keep the one marked as used now, which saves it. Setup also asks this first when no editor is chosen yet and it finds more than one. Without a choice, redit-local uses the system's own text editor, and says which when it starts; on macOS and Linux, where Visual Studio Code is the one built-in editor so far, set `editor_command` in the settings file to use another (`docs/SETTINGS.md`).
3. Prepare a server: `redit-local setup HOST`, where HOST is the name you type after `ssh`, with the same capital letters. setup lists each change, one at a time, and asks; type `y` and press Enter for each you want. It makes this computer's key, which redit-local stop and doctor use, installs `redit` as `~/.local/bin/redit` on the server, gives the server a key of its own, which this computer keeps a copy of to know the server by, so one server can never pose as another, sets `VISUAL` and `EDITOR` to it in your shell's startup file there, such as `~/.profile`, and adds a few lines for HOST to your SSH config, each set of lines between two comment lines that mark them as setup's. Last, it offers to let the server's sshd replace a socket an earlier connection left, for your user only, so a plain `ssh HOST` always reaches redit-local: it adds three lines to `/etc/ssh/sshd_config.d/90-redit-NAME.conf`, NAME being your user name there, as root through sudo, which asks for your password on the server itself if it needs one, checks them with sshd, reloads sshd, and takes them out again unless a new login then works. That check needs a login that asks nothing, as with a key in your SSH agent; where you log in with a password, use `redit-local ssh HOST` instead. Without sudo or systemd there, and always on macOS and FreeBSD servers, setup gives the lines and commands to use by hand. `redit-local servers` lists the servers whose keys this computer keeps; `redit-local servers remove HOST` deletes one server's, after asking, so that server opens nothing on this computer from then on, and running `redit-local setup HOST` afterwards gives it a new key.
4. Start the helper and leave it running: `redit-local run`. What it says also goes to a log, and `redit-local log` says the latest lines, and `redit-local history` how the latest 50 sessions ended, newest first; its problems also come as this computer's own notifications. `redit-local stop` stops it, which is how to stop one running without a window. `redit-local login on` starts it each time you log in, without a window, or in a window with `login = "window"` in the settings file (a minimized one on Windows, Terminal in the background on macOS, a terminal window on Linux). On Windows it needs Windows 11 24H2 or later. `redit-local login off` undoes it; run `login on` again after moving redit-local, since it starts the program from where it was. After a cancel, a failure or a dropped connection, the edited copies stay on this computer for 14 days: `redit-local sessions` lists them, newest first, `redit-local sessions open NUMBER` opens one session's copies in your editor again and keeps them 14 more days, and `redit-local sessions remove NUMBER`, or `remove all`, removes them after asking.
5. Check that everything is in place: `redit-local doctor HOST` says which version this is, then, one line for each check, that it is OK or what is wrong and the command that fixes it, without changing anything.
6. Connect with `ssh HOST`, or with `redit-local ssh HOST`, which takes the same options and command as ssh and gives the connection a socket of its own, so a socket an earlier connection left on the server never stops redit from reaching your computer (it needs OpenSSH 9.4 or later, and setup run with it). If you keep other sessions open on the server, as in tmux or a second window, connect with `redit-local ssh HOST`: with plain ssh, a socket left behind then often makes redit ask you to reconnect once. Then edit: `~/.local/bin/redit FILE`, or `redit FILE` when `~/.local/bin` is on your PATH there; `git commit`, `crontab -e` and `sudoedit FILE` use redit too, and `sudoedit a b` opens both files at once. Press Enter in the SSH terminal, or close Notepad++ or Notepad, or the file's tab in Visual Studio Code, to save the changes to the server, or press C to cancel.

Programs that run as root: `sudoedit FILE` is the way to edit a system file, because it runs redit as you on a copy and installs the result itself. `sudo visudo` and `sudo systemctl edit` instead run their editor as root, and sudo does not pass on your `VISUAL` and `EDITOR`, so they fall back to nano or vi. To have them use redit, put a copy of redit that only root can change in `/usr/local/bin` once, and name it on the command line, where UNIT is the service to edit:

```
sudo install -m 755 ~/.local/bin/redit /usr/local/bin/redit
sudo EDITOR=/usr/local/bin/redit visudo
sudo EDITOR=/usr/local/bin/redit systemctl edit UNIT
```

Do not point them at `~/.local/bin/redit` itself, through `env_keep` in sudoers, `sudo -E` or the command line: any program that runs as you could replace that file, and would then run as root the next time you edit as root. For the same reason `/usr/local/bin` and the folders above it should be ones only root may write to; `redit-local doctor HOST` says when one is not. Run the `install` line again right after `redit-local setup` updates redit on the server, since the copy is only as good as the file it was made from at that moment; when the copy is too old for your redit-local, redit says so and gives that line, and `redit-local setup` and `redit-local doctor HOST` say so as soon as the copy differs from the redit they install, or is a link, belongs to someone other than root, or may be written by others. Naming a variable on sudo's command line works for users who may run every command, as the `sudo` group may on Debian and Ubuntu and the `wheel` group on Fedora and RHEL; for others sudo refuses to set it.

`redit-local version` and, on a server, `redit --version` say which build you have, with the commit it was built from.

## Working on redit

You need Go 1.27 or later (the module fetches go1.27.5 by itself), Git, and Node.js for the task tracker. Run `go run ./internal/dev setup` once after cloning: it enables the git hooks in `.githooks` and builds the pinned tools. Work is tracked with Backlog.md, which `scripts/backlog` installs inside this repo on first use: `scripts/backlog task list --plain`. To build `redit-local` with the `redit` it installs on servers inside it, run `go run ./internal/dev dist`, or `go run ./internal/dev dist darwin/arm64` for another system, or `go run ./internal/dev dist all` for the six systems a release holds, with a `SHA256SUMS` file to check them; the result is in `dist/`.

## License

GPL-3.0-only: redit is free software under the GNU General Public License, version 3 only. See `LICENSE`.
