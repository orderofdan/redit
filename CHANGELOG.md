# Changelog

All notable user-visible changes. Format: [Keep a Changelog 1.1.0](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Added

- When you pass redit an option, its problem line now tells you to set redit's options in its REDIT_ variables, rather than in a config file it does not have.
- One line installs or updates redit-local: `irm https://github.com/orderofdan/redit/releases/latest/download/install.ps1 | iex` in PowerShell on Windows, or `curl -fsSL https://github.com/orderofdan/redit/releases/latest/download/install.sh | sh` on macOS and Linux, which checks the download against the release's checksums before installing it.
- On FreeBSD, when redit removes a new file again after a failed write, or at R after a crash, it removes it only while its name still leads to the file redit made, in one step, so a file another program puts there meanwhile is left alone.
- When redit removes a new file again after a failed write, or at R after a crash, it never removes a folder another program put at that name meanwhile.
- When redit cannot look at a new file the moment it creates it, it leaves the file there, empty, and says so, rather than remove whatever is at that name by then.
- When redit puts a file back after a failed write, it gives that file its modification time back even if another file was put at its name meanwhile, and leaves the other file's time alone.
- Two redit-local setup runs for different servers no longer risk writing over each other's lines in your SSH config: the second waits, saying so, while the first changes it, and then asks you to run it again rather than write over the first one's lines.
- Two redit-local setup runs for the same server no longer both give it a key: the second waits, saying so, until the first ends.
- redit-local servers lists the servers whose keys this computer keeps, and redit-local servers remove HOST deletes one server's keys after asking, which cuts that server off at once, and refuses while a redit-local setup for that server runs; run redit-local setup HOST afterwards to give it a new key.
- When a write fails, redit names the file as it does in its other lines, not by the temporary copy sudoedit or crontab gave it, except where the line gives a command or a place to look.
- redit-local setup ends with a problem, rather than saying the server is set up, when its lines are in your SSH config but ssh ignores them, as after another program changed the config.
- Two redit-local runs started at the same moment no longer both serve your sessions folder, and redit-local sessions open no longer races the hourly removal of old sessions.
- After a crash, the question about a file you edited through a link to its folder names the real file.
- redit refuses a file put in place of the one you edit in a folder that was itself swapped meanwhile, and no longer copies such a file before refusing it.
- After you answer R or D about every file of an interrupted write that held the edit, redit also clears the kept copies of that write's untouched files in the same run, rather than leaving them for a later one.
- redit-local log and history no longer leave lines out when redit-local run moves its log aside at the moment they read it.
- On Windows, redit-local run no longer fails to write its stop file when redit-local stop, or a second redit-local run, reads the old stop file at the moment the run starts.
- redit-local setup writes the key and redit on the server in a private folder of its own before moving them into place, so nothing another user planted beside them can take them.
- redit-local doctor says when redit-local run still answers on the port it started with before you changed the port setting, rather than that it is not running.
- redit-local setup and doctor HOST say when the key kept for a server cannot be used because other users can read it, naming the file to delete, and setup's lines about an open ~/.redit also cover its keys folder.
- When redit asks which computer you are at, T opens the files in a terminal editor on the server instead, for when you are at a computer without redit-local; redit offers T only when a terminal editor would start there.
- redit says it is waiting when another program holds a lock on a file it is about to write, instead of waiting silently for up to 5 seconds.
- redit-local doctor and the Kept line say that redit-local sessions lists kept copies, and doctor counts sessions as redit-local sessions does.
- redit-local run, stop, editor and version (or --version) given something after them say they take nothing after them, rather than that the command is unknown.
- redit writes nothing, and says so, when it cannot lock a file for a reason such as a disk error, and writes without a lock only on a file system that takes none, such as an NFS mount without its lock daemon.
- When you press R to remove a file an unfinished write created, redit leaves it if another program holds a lock on it, says so and asks again next time; and it removes a file it created only in the folder it checked, even when a folder on the path is swapped for a link meanwhile.
- redit asks before writing when another program put a new file in place of the one you are editing, as vim and sed -i do when they save, even when it holds the same content, and writes nothing when a link now leads to another file or the file in its place has another owner or more than one name.
- SECURITY.md says what redit guarantees and what it cannot, what your servers can do on your computer, where copies are kept, how to recover, and how to report a security problem privately through GitHub.
- redit-local history says how the latest 50 sessions ended, newest first, each as redit-local run said it, with its time, so an end you missed can be heard again.
- redit-local sessions lists the copies kept after a cancel, a failure or a dropped connection, newest first, with each file's name, its server and when the session began, and can open one session's copies in your editor again, which keeps them 14 more days, or remove one or all after asking.
- On Linux, when the desktop's default editor for text is Visual Studio Code, redit-local starts it with its own wait, so closing the file's tab applies the edit. redit-local run no longer suggests redit-local editor when that would offer only the editor already in use.
- redit works on macOS and FreeBSD servers as well as Linux ones, and redit-local setup installs the right redit on each.
- redit names the copy that crontab -e makes crontab on macOS, FreeBSD, RHEL, Fedora, Alpine and other servers, as it already did on Debian and Ubuntu, instead of a name with random characters or a number.
- redit-local has Visual Studio Code as a built-in editor on Windows, macOS and Linux, `editor = "vscode"`, which opens at the line a program such as `systemctl edit` asks for when it edits one file, and closing the file's tab applies the edit.
- redit-local setup offers to let the server's sshd replace a socket an earlier connection left, for you only, so plain ssh always reaches redit-local; it makes the change as root through sudo, which asks for your password itself, checks it, and undoes it unless a new login works, in a file of your own, so each person on a shared server gets theirs, and doctor HOST says whether it is on.
- Releases on GitHub hold redit-local for Windows, macOS and Linux, on x86_64 and arm64, with a checksum file.
- `redit-local version` and `redit --version` say which build you have, a release such as 0.1.0 or a development build, with the commit it was built from, and redit-local doctor says it first.
- redit-local run lets at most 20 sessions begin in any minute, refusing more and saying so at most once a minute, so a server misusing its key cannot open editor windows again and again.
- redit-local run refuses new sessions, saying why, once 100 sessions whose connection dropped in the last 14 days have left their copies.
- An editor that crashes or is forced to quit no longer applies what it last saved; redit-local says how it ended, and Enter or C in the SSH terminal decides.
- redit-local limits the memory a misbehaving server can make it use, receiving at most eight sessions' files at a time; redit says so when a ninth comes.
- redit-local names the server a session comes from by the key that server holds, whatever the server says, and opens nothing for a server that still holds this computer's key, saying to run redit-local setup for it again.
- When two redit sessions write the same file at the same moment, the second waits for the first and then asks about its change, rather than writing over it; two sudoedit, crontab -e or systemctl edit sessions still each install their own copy, as with any editor.
- When a write did not finish, because of a crash or a power cut, the next redit run on that server says which file and offers to put its original back, or to remove a file that write created.
- redit-local setup and doctor say when the server's /usr/local/bin/redit differs from the redit they install, or is a link or could be changed by someone other than root, or sits in a folder someone other than root may write, with the command that fixes it.
- When a copy of redit such as /usr/local/bin/redit is too old for redit-local, redit names it and gives the command that updates it from the one setup installs.
- redit says which part of a path is a file rather than a folder, such as /etc/hosts in /etc/hosts/x, instead of a general error, and names a link in the path of a new file that leads to no folder, rather than suggesting mkdir -p; a link that leads nowhere is said with where it leads, and with one mkdir -p for the whole missing folder.
- redit opens a file that does not exist yet, says it is new, and creates it when you apply with something in it, saying Created, or Not created when you left it empty; set `REDIT_CREATE=ask` on the server to be asked first.
- A large edit of many files over a slow connection takes as long as it needs: redit and redit-local give up only when the connection stalls for 30 seconds or more.
- An `editor_command` of `open -a APP` on macOS is named after the app, such as TextEdit, in redit's and redit-local's lines.
- redit opens at most 20 files at once, and redit-local run runs at most 20 sessions at once, each saying so plainly when asked for more.
- `redit-local doctor` says whether redit-local run starts when you log in, and when what starts it is out of date or switched off in Task Manager or the desktop's startup applications, with the command that fixes it, or in Login Items on macOS, with where to switch it on.
- When `editor_command` names a folder, a macOS app, a file you may not run on macOS or Linux, or on Windows a file without `.exe`, redit-local says so in plain words and what to give instead.
- redit-local refuses a key on your computer that other users can read, as redit already does on the server, and `redit-local setup` offers to make it private, keeping the same key.
- `redit-local ssh HOST` connects as ssh does, with the same options and command, and gives each connection a socket of its own on the server, so a socket an earlier connection left behind never stops redit from reaching your computer; it needs OpenSSH 9.4 or later, for which `redit-local setup` now writes its lines for a server as a `Match` line that plain `ssh` uses as before, and then names `redit-local ssh` in its last line.
- `redit-local login on` starts redit-local run each time you log in, on Windows 11 24H2 or later, macOS and Linux, without a window, or with the setting `login = "window"` in a minimized window on Windows, a Terminal window in the background on macOS, or a terminal window on Linux, such as GNOME Terminal, Ptyxis, GNOME Console or Konsole, and `redit-local login off` undoes it.
- `redit-local stop` stops the redit-local run on this computer, which is how to stop one without a window, and only this computer can stop it, never one of your servers; on a computer not set up yet it says Not running, and it works too in the moment just after redit-local run starts or after one was killed.
- The setting `stop` chooses what `redit-local stop` does while files are open: `"refuse"`, the default, names them and stops nothing, `"wait"` stops once they are applied or cancelled, and `"now"` stops at once and keeps your edited copies.
- redit-local run started without a window says so in its log, with how to stop it.
- On Windows 11 24H2 and later, redit-local opens no console window of its own when started without one, such as at login, from a double-click in Explorer, from Win+R, or with start in cmd, unless the setting `login = "window"` asks for a minimized one; a helper started that way still writes its log and shows its problems as notifications.
- Problems that redit-local run says also come as your computer's own notifications, which your screen reader announces, and the notifications setting can give every line, or none.
- redit-local run keeps a log of what it says, with the time of each line, and redit-local log says the latest lines.
- Without a chosen editor, redit-local uses this computer's own text editor, the one that opens .txt files on Windows, the default text editor on macOS, and the desktop's default for plain text on Linux, and says which when it starts.
- Closing Notepad or Notepad++ applies your changes, as pressing Enter in the SSH terminal does; C still cancels while the editor is open, and `editor_waits = true` does the same for an editor of your own that waits for its window. redit and redit-local now speak protocol version 2, so update both together.
- `redit-local doctor` checks this computer, one line for each check: the settings, the editor, the key, whether `redit-local run` answers, and each server's lines in your SSH config, and says how to fix each problem; `redit-local doctor HOST` checks that server too, without changing anything.
- With sudoedit and `systemctl edit`, redit and your editor name the real file, such as override.conf, rather than the program's temporary copy, and redit says once whose copy of which file it is.
- Programs run with sudo whose editor is redit, such as `sudo visudo` and `sudo systemctl edit`, open the file on your computer through your own connection and key.
- redit opens files on the computer you are connected from when several computers' redit-local could answer. Inside tmux, where it cannot tell, it uses the computer whose redit-local answers and names it, and asks which one you are at when several do, or always with `REDIT_CHOOSE_COMPUTER=ask`.
- redit removes a socket an earlier SSH connection left behind on the server, which stops later connections from reaching redit-local, says so, and tells you to reconnect when that was the cause.
- Notepad++ opens a file at the line a program asks for, such as the line `systemctl edit` puts the cursor on, when the session has one file.
- When a file changed on the server while you edited it, redit writes nothing and asks: press O to write your edit over the other change, or C to cancel and keep your edited copy; Enter does nothing at that question.
- redit edits several files at once, as `sudoedit a.conf b.conf` and `systemctl edit a b` ask: they open together on your computer, one Enter applies all of them, and every file that changed is written, or, when one cannot be, none of them; the setting `several_files` chooses whether they open as tabs in one editor, the default, or each in a window of its own.
- `redit-local setup HOST` prepares a server for redit: it makes this computer's key, installs redit on the server, gives the server a key of its own in a `~/.redit` only you can change, so one server can never pose as another, and adds its lines for HOST to your SSH config, listing each change and asking before it, and changing nothing when everything is already in place.
- `redit-local run` waits for redit on 127.0.0.1, port 23348 by default, opens each file redit sends in your editor, sends your saved changes back when you press Enter in the SSH terminal, and keeps your edited copy when you cancel or something fails, saying where it is.
- `redit FILE` on a server opens the file in your editor through redit-local, asks in the SSH terminal whether to apply, and writes the file in place only when you press Enter and it changed.
- `redit-local editor` lists the editors it finds on this computer, such as Notepad++ and Notepad, each on its own line with its number, and saves the one you pick, or the one used now when you press Enter alone, so you no longer write the settings file by hand; setup asks the same first when no editor is chosen and it finds more than one. Notepad++ is found where Windows records it and in Program Files, Program Files (x86) and your own Programs folder.
- `redit-local setup` also offers to set `VISUAL` and `EDITOR` to redit in the startup file your login shell reads on the server, such as `~/.profile` or `~/.zshenv`, so git, `crontab -e` and `sudoedit` open files on your computer.
- When no redit-local answers, redit says so and opens the file in a terminal editor on the server instead: the one `REDIT_FALLBACK` names, else nano, else vi.
- redit-local reads `settings.toml` from your config folder, with the port and the editor, and says plainly what is wrong with a setting it cannot use.
- redit is free software under the GNU General Public License, version 3 only (GPL-3.0-only).

