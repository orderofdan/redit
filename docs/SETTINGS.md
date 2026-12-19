# redit-local's settings

redit-local reads one file, `settings.toml`, in your config folder:

- Windows: `%APPDATA%\redit\settings.toml`, for example `C:\Users\you\AppData\Roaming\redit\settings.toml`.
- macOS: `~/Library/Application Support/redit/settings.toml`.
- Linux: `~/.config/redit/settings.toml`, or under `$XDG_CONFIG_HOME` when it is set.

The file is TOML, read strictly. Keys are lower case and exact: a key redit-local does not know, including `Port` for `port`, a table, or a value of the wrong kind, is a problem that names the key and says what is allowed, so a mistake never goes unnoticed. On Windows, write paths in single quotes, as in the example below: in double quotes, a backslash starts an escape, and `"C:\Tools"` is not valid. redit on the server has no settings yet.

## Keys

- `port`: the TCP port the helper listens on, on 127.0.0.1 only: a whole number from 1 to 65535. Default `23348`. `redit-local setup`, which comes later in M1, writes this port into the SSH config, so a changed port needs setup again for each server.
- `editor`: the name of a built-in editor rule, in quotes. Default `notepad` on Windows. On macOS and Linux there are no rules and no default yet, so set `editor_command`; without it, redit-local says so when it starts.
- `editor_command`: an exact command to start your editor, as a list of text: the program, then its arguments. redit-local adds the file's path at the end. Use it for an editor without a built-in rule. Set either `editor` or `editor_command`, not both.

## Built-in editor rules

- `notepad`: Windows Notepad, started as `C:\Windows\System32\notepad.exe FILE`. Where the Notepad from the Microsoft Store is installed, Windows opens that one instead of classic Notepad.
- `notepad++`: Notepad++, started as `"C:\Program Files\Notepad++\notepad++.exe" -multiInst -nosession -notabbar FILE`, so each file gets its own plain window. A Notepad++ installed elsewhere, such as a 32-bit or portable copy, needs `editor_command` with its path instead.

## Examples

```toml
port = 23348
editor = "notepad++"
```

With a command of your own:

```toml
editor_command = ['C:\Tools\MyEditor\editor.exe', '--new-window']
```
