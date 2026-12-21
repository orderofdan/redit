# redit-local's settings

redit-local reads one file, `settings.toml`, in a `redit` folder in your config folder. You do not need to make it: `redit-local editor` lists the editors it finds on this computer and saves the one you pick, and `redit-local setup HOST` asks the same first when no editor is chosen and it finds more than one. They write the whole file, keeping the port and `several_files`, so comments in it are not kept. Without the file, redit-local uses the defaults below. You can also write it yourself.

- Windows: `%APPDATA%\redit\settings.toml`, for example `C:\Users\you\AppData\Roaming\redit\settings.toml`.
- macOS: `~/Library/Application Support/redit/settings.toml`.
- Linux: `~/.config/redit/settings.toml`, or under `$XDG_CONFIG_HOME` when it is set.

The file is TOML, read strictly. Keys are lower case and exact: a key redit-local does not know, including `Port` for `port`, a table, or a value of the wrong kind, is a problem that names the key and says what is allowed, so a mistake never goes unnoticed. On Windows, write paths in single quotes, as in the example below: in double quotes, a backslash starts an escape, and `"C:\Tools"` is not valid. redit on the server has two settings, the variables `REDIT_FALLBACK` and `REDIT_CHOOSE_COMPUTER` (below).

## Keys

- `port`: the TCP port the helper listens on, on 127.0.0.1 only: a whole number from 1 to 65535. Default `23348`. Linux lets only administrators listen on ports below 1024 by default, so there redit-local says so for such a port. `redit-local setup` writes this port into the SSH config, so a changed port needs setup again for each server.
- `editor`: the name of a built-in editor rule, in quotes. Without `editor` or `editor_command`, redit-local uses the system's text editor: on Windows the program that opens `.txt` files, as a built-in rule when it is Notepad or Notepad++, and classic Notepad when nothing opens them or Windows would only ask which program to use; on macOS `open -t`, the default text editor; on Linux the desktop's default for plain text, unless it runs in a terminal. Where there is none, set `editor_command`; without it, redit-local says so when it starts. `redit-local run` says which editor it uses when none is chosen.
- `editor_command`: an exact command to start your editor, as a list of text: the program, then its arguments. redit-local adds the files' paths at the end, one or several as `several_files` says, and starts the program directly, without a shell: a path with spaces needs no extra quotes, and variables such as `%USERPROFILE%` are not expanded. The editor must open a window of its own: redit-local starts it without a terminal, so a terminal editor such as vim or nano cannot run there. A program named without a folder is looked up on `PATH`, never in the current folder; a relative path with a folder is taken from the folder redit-local was started in, so give a full path. Messages name the editor after the program, without `.exe` on Windows. A line to start at, which programs such as `systemctl edit` ask for with `+NUMBER`, is not passed to an `editor_command`. On Windows the program must be one ending in `.exe` or `.com`, found as Windows finds it: a batch file (`.bat` or `.cmd`, such as the `code` command of Visual Studio Code) is refused, because cmd.exe would read characters in a file's name, such as `&`, as commands. Give the editor's `.exe` instead. Use it for an editor without a built-in rule. Set either `editor` or `editor_command`, not both.
- `editor_waits`: `true` when the program of `editor_command` stays running until its window closes, such as `code --wait` or `gedit --wait`; closing the window then applies, as pressing Enter in the SSH terminal does. Default `false`. It goes only with `editor_command`; the built-in editors know whether they wait.
- `several_files`: how the files open when redit sends several at once, as `sudoedit a.conf b.conf` does: `"tabs"` starts the editor once with all of them, which Notepad++ opens in one window with a tab each, and `"windows"` starts it once for each file, so each has a window of its own and Alt+Tab moves between them. Default `"tabs"`. The built-in `notepad` rule always gets a window each, because classic Notepad opens one file per start; for such an editor given by `editor_command`, set `"windows"`, or it is started once with every file and cannot open them. Pressing Enter in the SSH terminal applies all of them together either way.

## redit on the server

- `REDIT_FALLBACK`: the terminal editor redit runs on the server when no redit-local answers, for example when you log in from a computer without redit-local running, or from a phone. It is one program, by name or by path, without arguments, such as `REDIT_FALLBACK=vim`. Unset, redit uses nano, else vi. redit says on the terminal that it falls back, then replaces itself with that editor on the same files, so git, `crontab -e` or `sudoedit` work with it as if they had started it. redit refuses a fallback that is redit itself, and says so when none is found. A fallback that starts redit again, such as `sensible-editor` while `EDITOR` is redit, is stopped: redit sets `REDIT_FALLING_BACK` to its process ID, which the fallback editor keeps, and a redit started by that editor, or by a script it replaced itself with, says so instead of falling back again. A redit started further down, such as by git from a shell inside vi, falls back as usual. Under `sudo`, which clears the environment, `REDIT_FALLBACK` does not arrive, and redit, running as root, uses nano or vi. What the fallback editor writes, such as a backup or swap file, and its exit status, are its own, as if you had started it yourself.

- `REDIT_CHOOSE_COMPUTER`: set it to `ask` to be asked which computer to open files on whenever redit cannot tell that the computer whose redit-local answers is the one you are at, even when only one answers. That happens inside tmux or screen, or when your own connection's forward failed. Unset, redit opens the files on that one computer and names it: "Opened hosts in Notepad++ on laptop. Press Enter to apply, or C to cancel." When helpers on several computers answer, redit always asks. `ask` may be written in any case; another value is said as a problem, and redit goes on as if it were unset. Like `REDIT_FALLBACK`, it does not arrive under `sudo`.

## Built-in editor rules

- `notepad`: Windows Notepad, started as `C:\Windows\System32\notepad.exe FILE`, once for each file. Classic Notepad stays running until its window closes, so closing it applies, as pressing Enter does. Where the Notepad from the Microsoft Store is installed, Windows opens that one instead of classic Notepad, whose launcher exits at once, so there you press Enter.
- `notepad++`: Notepad++, started as `notepad++.exe -multiInst -nosession FILE`, in a window of its own that does not reopen your last Notepad++ session, with a tab for each file redit sends. It stays running until its window closes, so closing it applies, as pressing Enter does. When a program asks redit to start at a line, as `systemctl edit` and `less` do with `+NUMBER`, and the session has one file, Notepad++ also gets `-nNUMBER` and opens at that line. redit-local finds it where it is installed: where Windows lists it in App Paths, for you or for the computer, then in `Program Files`, `Program Files (x86)` and your own `AppData\Local\Programs`. A portable copy elsewhere needs `editor_command` with its path instead.

## Examples

```toml
port = 23348
editor = "notepad++"
several_files = "windows"
```

With a command of your own:

```toml
editor_command = ['C:\Tools\MyEditor\editor.exe', '--new-window']
```
