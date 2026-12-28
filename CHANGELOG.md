# Changelog

All notable user-visible changes. Format: [Keep a Changelog 1.1.0](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Fixed

- `redit-local sessions open` finds copies in older sessions even when an earlier numbered folder is empty or missing, reports unavailable copies separately and leaves the expiry date unchanged if the editor cannot start.

### Changed

- Redit's lines and docs spell the application's name Redit; commands such as `redit FILE` and `redit-local setup` stay in lower case.
- `redit-local setup` and `redit-local doctor` accept setup's SSH config lines wherever ssh finds them, such as in a file your SSH config includes or in one block for several servers, instead of only in `~/.ssh/config`.

## [0.1.0] - 2026-12-25

The first release. Redit edits files on your Linux, macOS and FreeBSD servers in the text editor on your own computer, and is made for screen reader users: everything it says is short, starts with a status word, and is worded the same way each time.

### Added

- One line installs or updates redit-local: `irm https://github.com/orderofdan/redit/releases/latest/download/install.ps1 | iex` in PowerShell on Windows, or `curl -fsSL https://github.com/orderofdan/redit/releases/latest/download/install.sh | sh` on macOS and Linux. The script checks the download against the release's checksums before installing it. The release holds redit-local for Windows, macOS and Linux, on x86_64 and arm64, with redit for the servers inside it.
- `redit FILE` on a server opens the file in your editor on your computer through redit-local. Press Enter in the SSH terminal to write your changes back, which happens only when the file changed, or C to cancel, which leaves the file untouched and keeps your edited copy.
- With an editor redit-local waits for, such as Notepad++, classic Notepad or Visual Studio Code, closing it, or the file's tab, applies your changes too; `editor_waits = true` does the same for an editor of your own that waits for its window.
- Redit edits several files at once, as `sudoedit a.conf b.conf` and `systemctl edit a b` ask: one Enter applies all of them, and when one cannot be written, none is.
- A file that does not exist yet opens empty and is created when you apply with something in it; set `REDIT_CREATE=ask` on the server to be asked first.
- Set as the server's `EDITOR`, which setup offers, Redit opens the files of git, `crontab -e`, `systemctl edit` and `sudoedit` on your computer, named by the real file rather than the program's temporary copy. `sudo visudo` and `sudo systemctl edit` use it through a copy of redit that only root can change, as the README describes.
- When no redit-local answers, as when you log in from another computer, Redit opens the file in a terminal editor on the server instead: the one `REDIT_FALLBACK` names, else nano, else vi.
- When several computers' redit-local could answer, as inside tmux, Redit uses the one you are connected from, or asks which one you are at, with T for a terminal editor on the server; `REDIT_CHOOSE_COMPUTER=ask` always asks.
- Redit writes a file in place, so it keeps its owner, permissions and links. A write that fails partway puts the original back, and after a crash or a power cut the next redit run on that server says which file and offers to put its original back.
- When the file changed on the server while you edited it, or another program put a new file in its place, as vim and `sed -i` do, Redit writes nothing and asks: O writes your edit over the other change, and C cancels and keeps your edited copy.
- Redit waits, saying so, while another program holds a lock on a file it is about to write, so two redit sessions never write over each other.
- After a cancel, a failure or a dropped connection, redit-local keeps your edited copies for 14 days: `redit-local sessions` lists them, opens one session's copies in your editor again, or removes them after asking.
- `redit-local setup HOST` prepares a server, asking before each change: it installs redit there, gives the server a key of its own, so one server can never pose as another, sets `VISUAL` and `EDITOR` in the startup file your login shell reads there, and adds its lines for HOST to your SSH config. It also offers to let the server's sshd replace a socket an earlier connection left, for you only, through sudo, which asks for your password itself, and undoes that change unless a new login works.
- `redit-local editor` lists the editors it finds on this computer and saves the one you pick. Without a choice, redit-local uses this computer's own text editor, and says which. Notepad, Notepad++ and Visual Studio Code have built-in rules, and `editor_command` in the settings file runs any other.
- `redit-local run` is the helper that opens files in your editor. `redit-local login on` starts it each time you log in, without a window, on Windows 11 24H2 or later, macOS and Linux, and `redit-local stop` stops it, which only this computer can do.
- `redit-local ssh HOST` connects as ssh does, with the same options and command, and gives each connection a socket of its own on the server, so a socket an earlier connection left behind never stops redit from reaching your computer. Redit also removes such sockets when it finds them, and says so.
- `redit-local doctor` checks this computer, one line for each check, and `redit-local doctor HOST` checks that server too, each problem with the command that fixes it, without changing anything.
- Problems that redit-local run says also come as your computer's own notifications, which your screen reader announces. `redit-local log` says its latest lines, and `redit-local history` how the latest 50 sessions ended.
- `redit-local servers` lists the servers whose keys this computer keeps, and `redit-local servers remove HOST` cuts one off at once.
- redit-local limits what a misbehaving server can make it do: at most 20 sessions at once and 20 new ones a minute, at most 20 files a session, and at most eight sessions' files in memory at a time.
- `redit-local version` and `redit --version` say which build you have, with the commit it was built from.
- SECURITY.md says what Redit guarantees and what it cannot, what your servers can do on your computer, where copies are kept, how to recover, and how to report a security problem privately through GitHub.
- Redit is free software under the GNU General Public License, version 3 only (GPL-3.0-only).
