# redit design

Written 2026-12-18 and approved by the owner the same day. The reasons behind each choice are in `docs/decisions/`; the facts it rests on are in `docs/research/`.

## What redit is

redit lets you edit a file on a Linux server in a text editor on your own computer. Inside an SSH session you run `redit /etc/nginx/nginx.conf`. The file opens in your editor on your computer, for example Notepad++ on Windows. When you are done, you press Enter in the SSH terminal, and redit writes your changes back to the server. You can cancel instead, and the file is left untouched.

redit also works as the server's `EDITOR` and `VISUAL`, so git, `crontab -e`, `systemctl edit` and `sudoedit` open their files on your computer too. redit never uses sudo itself: root-owned files are edited with `sudoedit`, which does the privileged part (decision 0004).

It exists because nano is hard to use with a screen reader. Every line redit prints is written to be heard: short, a status word first, the same wording every time.

## The two commands

redit is two programs built from one Go module (decision 0001):

- `redit` runs on the server. It is the editor: it takes file names, sends the files to your computer, asks you in the SSH terminal whether to apply, and writes the result. It is a single static binary for Linux on x86_64 and arm64.
- `redit-local` runs on your computer, on Windows, macOS or Linux. `redit-local run` is the helper that waits for `redit` to connect, opens files in your editor and sends the results back. `redit-local setup HOST` prepares a server, and `redit-local doctor` checks everything and says how to fix each problem.

Two programs keep `redit`'s arguments unambiguous: as an editor it must treat every argument as a file name, so it cannot also have subcommands like `setup`.

## How a session works

1. You connect with plain `ssh HOST`. The `Host` block that `redit-local setup` wrote into your SSH config forwards a Unix socket on the server to the helper's port on your computer (decision 0003).
2. You run `redit FILE`, or a program runs it as the editor. redit finds this connection's socket, and the two sides prove to each other that they share redit's key before any file content is sent.
3. redit sends each file's content and name. The helper writes them into a new session folder on your computer, keeping the real file name so your editor's title and your screen reader say it, and opens your editor.
4. The SSH terminal says, for example: "Opened nginx.conf in Notepad++. Press Enter to apply, or C to cancel." This prompt is the default for every editor (decision 0005). For editors with a reliable wait option, such as Notepad++ started in its own window, closing the editor also counts as Enter.
5. When you press Enter, redit asks the helper for the files' current content and compares it with what it sent:
   - If nothing changed, it says so and asks whether you saved, because an editor can still hold unsaved text.
   - If the file changed, it repairs what an editor on Windows may have added (CRLF line endings or a byte-order mark the original did not have) and tells you.
   - It then checks that the file on the server was not changed by someone else meanwhile, writes the file and says "Saved nginx.conf."
6. If you cancel, or anything fails, nothing on the server is written, `redit` exits with status 1, and the helper keeps your edited copy and says where it is.

## Writing files safely

Decision 0004 holds the reasons; `docs/research/editor-callers.md` holds the evidence.

- redit writes a file only when you applied and the bytes differ. Writing identical bytes would still count as a change for sudoedit, crontab and vipw, because they compare modification times.
- It writes in place: it truncates the existing file, writes, and syncs it to disk. It does not write a new file and rename it, because sudoedit refuses a temporary file whose mode or link count changed, visudo refuses one whose inode changed, and vipw would copy a changed mode onto `/etc/shadow`. It opens the file before anything changes, so a file it cannot write is left alone, and it refuses devices, pipes and other special files. A name that is a link is followed, and the file it leads to is written, as other editors do. Before truncating, redit reads the content it is about to replace through the same open file and keeps a copy in its own folder, a real folder owned by and readable only by the user running it, and deletes the copy once the write has finished.
- When a write fails after the truncation, redit puts the original content back through the same open file and restores its modification time, then says the file is unchanged. This matters because sudoedit, visudo and BusyBox crontab ignore redit's exit status and install a file whose size or time changed: a half-written sudoers file could lock the owner out of sudo. Only when putting it back fails too does redit say the file may be incomplete and give the command that copies the kept original back.
- It never creates backup, swap or lock files next to the file, because callers such as `systemctl edit` and visudo use directories where a stray file can be loaded as configuration. When redit falls back to a terminal editor (below), what that editor writes is its own, as if the caller had started it (decision 0004, Update 2026-12-19).
- Cancel and every failure exit with status 1 and leave the file untouched. After a fallback to a terminal editor, the exit status is that editor's. redit itself never exits with 126 or 127, because `sensible-editor` would then start nano, and avoids statuses above 127, because git re-raises SIGINT for 130.
- A dropped SSH connection (SIGHUP), SIGTERM or SIGINT counts as cancel.
- Files that contain a NUL byte, or are larger than 8 MiB, are refused with a plain explanation, because they are not text files a text editor should change.
- A file that does not exist is refused, with the command that creates it, because creating a file means choosing its mode and owner. Creating files is a later step.
- When `redit` cannot change a file the user does not own, it says so and names the command to use instead, for example "Problem: no permission to change /etc/hosts. Use: sudoedit /etc/hosts". A path that needs quoting in a command is quoted.

## The prompt in the SSH terminal

The prompt is read from `/dev/tty` in raw mode, so Ctrl+C arrives as a key instead of a signal that would also kill git, visudo or sudoedit. Enter, also on the number pad, applies; C, Escape or Ctrl+C cancels; other keys, such as arrows, are ignored. Keys are read in chunks, as the terminal delivers them, because only a chunk tells Escape from an arrow, which starts with the same byte; a chunk of several keys is a paste or keys typed ahead, and decides nothing, so a pasted line cannot apply or cancel by chance. Keys typed before the question are discarded, so a second Enter typed after the command does not answer it, and reading stops at the answer, so the next key goes to the program that reads the terminal next. A signal such as SIGHUP, or the end of the terminal's input when the connection drops, cancels too. Output goes to `/dev/tty` and errors to stderr, never to stdout. The terminal's mode is restored before redit exits, because crontab and visudo ask their own questions right after.

When a program such as sudoedit passes a temporary file, redit tells you the real file where it can work it out, for example "Opened sshd_config (sudoedit of /etc/ssh/sshd_config)".

## Working as the server's editor

From `docs/research/editor-callers.md`:

- `redit-local setup` installs the `redit` built into it for the server's processor, x86_64 or arm64 (decision 0009), as a plain absolute path, `~/.local/bin/redit` by default, and will offer to set both `VISUAL` and `EDITOR` to it in the server's shell profile (not built yet). All of redit's options come from its config file or `REDIT_` variables, never from the editor command line, because callers split editor command lines in incompatible ways.
- `redit` accepts several files at once (`sudoedit a b`, `systemctl edit a b`), takes one apply-or-cancel decision for all of them, and writes each one that changed. Until that arrives in M2, it edits one file per run and says so when given more. It ignores a lone `--` and takes `+NUMBER` as the line to start on, passing it to editors that support it. Any other argument that starts with `-` before `--` is refused with a message that redit's options live in its config file, while a lone `-` is a file name, and every argument after `--` is a file. A line number of 0, or one too large to read, is ignored, because the line is only a hint, and an empty argument is skipped. An edited copy that is not editable text, such as one saved as UTF-16, is refused like the original would be, and nothing is written.
- Programs that run as root through sudo, such as `sudo visudo` and `sudo systemctl edit`, reach redit only if the editor variables survive sudo. redit then finds the user through `SUDO_UID` and uses that user's socket and key. When no helper is reachable, redit says so and runs a terminal editor with the same arguments: the program `REDIT_FALLBACK` names, else nano, else vi, never redit itself. It replaces itself with that editor (exec), so the caller gets that editor's terminal, signals and exit status, as if it had started it. This keeps git, `crontab -e` and `sudoedit` working on a server whose `EDITOR` is redit when the owner logs in from a computer without redit-local; the owner brought it forward from M2 on 2026-12-19 so that setup can set `EDITOR`. A wrong key, another version or any other problem after a helper answered still stops with its problem. So does a key on the server that is missing or that others can read, because sshd accepts on a forwarded socket before any helper answers and the key is read first: that is a setup problem to fix, not a login from another computer. The fallback editor gets the files before redit's own limits, such as one file at a time, 8 MiB or text only, which belong to the way to redit-local. Its environment carries `REDIT_FALLING_BACK` with redit's process ID, which the editor keeps; a redit that this editor, or a script it replaced itself with, started says so rather than fall back again, so a fallback such as `sensible-editor` while `EDITOR` is redit cannot start redit without end, while git run from a shell inside the fallback editor still falls back. A wrapper that starts redit two or more processes down is not caught. Registering redit as the system-wide `editor` alternative is a later, optional step, which the fallback also makes safe for a console administrator.
- Programs that start the editor again after a rejected edit (crontab, visudo, kubectl, virsh) simply start another session.

## The channel and its security

From `docs/research/ssh-socket-forwarding.md`; decision 0003 holds the reasons.

- The helper listens on TCP port 23348 on `127.0.0.1` only, never on other addresses. The port is unassigned at IANA, below the ranges Linux, Windows and macOS use for outgoing connections, and reads as "2 EDIT" on a phone keypad (owner, 2026-12-18). It can be changed in the settings, and setup writes it into the SSH config. Windows reserves port ranges for Hyper-V and WSL that can move after a restart, so when the port is taken or reserved, the helper says so and names the fix. TCP rather than a local Unix socket, because the OpenSSH that ships with Windows cannot connect to Unix sockets.
- The server side is a Unix socket created by sshd with mode 0600, so other users on the server cannot connect. This is the weakness of rmate's TCP port, which redit avoids.
- `setup` writes `RemoteForward /run/user/UID/redit-NAME.sock 127.0.0.1:PORT` into a `Host` block of its own for the server, or the same name under `~/.redit/` on servers without systemd. It forwards to `127.0.0.1` rather than `localhost`, which can mean `::1` first, where the helper does not listen. NAME is the computer's name, made from its host name: the first label in lower case, with anything but letters and digits made a hyphen, at most 32 characters, such as `desktop-ab12`. Each computer therefore has its own socket, and its key on the server is `~/.redit/keys/NAME.key` (decision 0008). setup's block sits between the lines `# redit-local setup: begin HOST` and `# redit-local setup: end HOST`, after the user's own lines; a second run replaces only that block, keeps the file's line endings, and changes nothing when it is already right. setup refuses a host it cannot write into a `Host` line, such as one with spaces, quotes, `user@`, brackets, `ssh://` or pattern characters, and writes it as typed, since ssh matches `Host` lines with the case kept. It refuses a socket path that would break the SSH config, such as one with a quote, a colon or a `$`, or that is longer than 103 bytes as written, the most every client and server takes; it writes `%` as `%%`, and quotes a path with a space (docs/research/ssh-socket-forwarding.md, Update 2026-12-19). It does not add to a config saved as UTF-16, with a byte order mark, or with lone carriage returns. A comment inside the block says that everything between its markers is replaced when setup runs again.
- Released versions of sshd leave the socket file behind when a connection ends, and then the next connection's forward fails, with only a warning. Where you have root on the server, `setup` will offer to add `StreamLocalBindUnlink yes` for your user in the server's sshd config, which removes the problem (not built yet). Elsewhere, `redit` deletes stale sockets it finds and tells you to reconnect, and a later milestone adds `redit-local ssh HOST`, which uses a fresh socket name for each connection.
- In M1, `redit` tries each `redit-NAME.sock` socket in turn with the key of the same name, and uses the first whose helper passes the handshake. It waits 2 seconds for a socket to accept and 5 seconds for the handshake, so a socket whose helper is not running is taken as no helper, and redit falls back to a terminal editor, rather than waited on; then up to a minute for the editor to open and 30 seconds for the edited content.
- Later, `redit` picks the socket whose listening sshd process is one of its own ancestors, found through `SO_PEERCRED`. This needs no environment variables, so it works after `sudo -i`. Inside tmux, where that link is lost, it uses the live socket that passes the handshake, and asks if more than one does.
- The handshake: `setup` creates a random 32-byte key on your computer and copies it to the server, readable only by you. Each side sends a random challenge, and each proves it holds the key with HMAC-SHA256 over both challenges. The helper therefore never opens a file for a stranger, and `redit` never sends a file to another program that took the helper's port.
- The helper gives a connection 10 seconds for the handshake and 30 more for the files to open, so a stranger who connects and says nothing is let go; after that a session lasts as long as redit keeps it. A wrong key or another protocol version is said in the helper's window; anything else a stranger sends is dropped without a word. When it cannot make its copies or start the editor it tells redit `not-opened` and says why in its own window; redit says the file could not be opened. On your computer the key is `key` beside the sessions folder, such as `%LOCALAPPDATA%\redit\key` (decision 0008, Update 2026-12-19). Old session folders are removed when the helper starts, once it holds its port, so a second `redit-local run` stops at the taken port before it can remove the folders of the one that runs. A reply redit does not take within 30 seconds ends the session, keeping the copy. When the helper cannot read an edited copy it tells redit `not-read`, and redit asks again, so the copy can be fixed. Stopping the helper keeps every open session's copy and says where each one is.
- The protocol is redit's own, not rmate's (decision 0006). Each message is a 4-byte length followed by JSON, with a protocol version in the first message. `docs/PROTOCOL.md` describes it. The helper never writes outside its sessions folder, and never runs anything except the editor you configured.

## Preparing a server

- `redit-local setup HOST` first makes this computer's key if there is none, or a new one if the old one cannot be used, after asking; without a key it stops. Then it lists each change it would make, one at a time, and asks before each: making an open `~/.redit` private, installing or replacing `redit`, copying the key, in a private `~/.redit` it makes when there is none, or replacing another computer's key of the same name, and adding or replacing its lines in your SSH config. Only `y` or `yes` agrees, and Ctrl+C at a question ends setup with nothing changed. Answers are read only while a question waits, never while ssh runs, since ssh may ask for a password or a host key on the same terminal. Before asking anything about the server, setup checks that it can use the SSH config and the socket's path, and it asks about the config last. It makes only the changes you agree to, the server's first, then the SSH config. It writes the config in place, after checking that nothing changed it meanwhile and keeping a private copy of it beside the key, or as a new file only you can read; it then runs `ssh -G HOST` to check that ssh reads the config and the forward is there, and puts the old config back if not, deleting the copy once the config is right or restored. A second run that finds everything in place asks nothing.
- `redit-local setup` reaches the server with the system's `ssh`, as you log in, so your SSH config, keys and password prompts apply, but with forwarding, X11 and the agent turned off, so setup never binds the socket your sessions use. One connection runs a probe script on `sh -s`: the processor, your user ID and home folder, whether `/run/user/UID` exists, the state of `~/.redit`, missing commands, and the checksums of the key and `redit` already there. A second connection makes only the changes you agreed to, with the files carried inside the script as base64. Each of setup's own files, the key and `redit`, is written under a new name and renamed into place, on purpose: unlike the files you edit, they belong to redit, and a file is then either as it was or fully replaced. Every file it will replace is checked against the probe's checksum before anything is written, so a change since then stops setup with nothing changed, and the result is checked by checksum. A key or `redit` that is there but cannot be read, or is not a file, and a `~/.redit` or keys folder that is a link, are refused before anything is asked.

## Choosing and launching your editor

From `docs/research/local-editors.md`:

- `redit-local` launches the editor explicitly; it never opens a file "with its default app" by type, because on Windows `.conf`, `.ini` and files without an extension open a "Pick an app" dialog: the program with its arguments, then each file's real path, without a shell. It does not wait for the editor in M1, and stopping the helper never stops the editor, which may hold unsaved text. On Windows it finds the program first and starts only one ending in `.exe` or `.com`, refusing batch files, since cmd.exe would read characters in a file's name from the server as commands; a VS Code rule on Windows therefore starts `Code.exe`, not the `code` command (docs/research/local-editors.md, Update 2026-12-19). The editor runs in a session or process group of its own.
- Built-in rules cover the common editors, each with its exact command and whether it can wait for the window to close. Examples: Notepad++ with `-multiInst -nosession -notabbar` (waits); classic Notepad (waits); Notepad from the Microsoft Store, TextEdit and GNOME Text Editor (prompt only); `code --wait --new-window`; `bbedit --wait --resume`; `gedit --wait`; `kate --block`.
- In M1 the default on Windows is classic Notepad, and macOS and Linux need `editor_command` in the settings (docs/SETTINGS.md). From M3, the default is the system's own text editor: on Windows the program the shell names for `.txt` files (asked through `AssocQueryString`, which on this PC is classic Notepad); on macOS `open -t`; on Linux the desktop's default for `text/plain`. The first session says which editor was chosen and how to change it.
- You can choose a built-in rule by name, or give an exact command line, in `redit-local`'s config file.
- On macOS, the first use of TextEdit warns once that smart quotes and text replacement can damage config files, and says how to turn them off.
- On Linux the owner uses LINDA, their own port of NVDA. The research covered Orca only, so which Linux editors read well with LINDA is checked by the owner before a default is set there.

## Files on your computer

- Settings: one TOML file per computer, in the standard config folder (`%APPDATA%\redit` on Windows, `~/Library/Application Support/redit` on macOS, `~/.config/redit` on Linux). Unknown keys are an error that names the key, as in vmkit. Every key is documented in `docs/SETTINGS.md`.
- Sessions: one new folder per session under `%LOCALAPPDATA%\redit\sessions`, `~/Library/Application Support/redit/sessions` or `~/.local/state/redit/sessions`, readable only by you, not in the system temp folder, which cleaners empty. On Windows the folder is created owned by you, with an access list that gives only you any access, which its files inherit; a file an editor writes elsewhere and moves in keeps the access list it had. Elsewhere the folder has mode 0700 and its files 0600. Each file of a session has a numbered subfolder of its own and keeps its name, made safe for Windows and cut to 150 characters with its extension kept, so two files never share a path and the path stays short enough for classic Notepad. redit-local reaches the files through Go's os.Root, so no name and no link can lead it outside the folder. A session's folder is deleted when the server confirms the write or that nothing changed; it is kept after a cancel, so a C pressed by mistake loses nothing, and after a failure. A kept folder is removed 14 days after it was made, judged by the time in its name, which is in UTC.
- The helper starts at login once a later milestone adds that; until then, `redit-local run` runs it in a terminal window.

## How the code is organised

One Go module, `github.com/orderofdan/redit`, pinned to Go 1.27 with toolchain go1.27.5 (decision 0007).

- `cmd/redit` and `cmd/redit-local`: the two programs. Each `main.go` only parses arguments and calls into `internal/`.
- `internal/core`: everything that can be decided without the system: comparing content, repairing line endings and byte-order marks, parsing editor arguments (`--`, `+NUMBER`), choosing a socket from what was found, safe file names on Windows, the prompt's states and wording. It imports no `os`, `net`, `syscall` or `path/filepath`; the linter enforces this.
- `internal/proto`: the protocol's messages, framing and handshake, working on any byte stream. Also pure, and fuzz-tested.
- `internal/remote`: `redit`'s side: finding the socket, the terminal prompt, reading and writing files, and the fallback editor.
- `internal/local`: `redit-local`'s side: the helper, sessions folders, editor rules and launching, setup, doctor. Code that differs per OS lives in files named for the OS (`editor_windows.go`), behind small functions with one version per OS.
- `internal/testutil`: test helpers that more than one package needs, such as a buffer another goroutine writes and polling for another process. Only tests import it.
- `internal/output`: the only package that prints. Every message is built there, with tests that pin the exact wording.
- `internal/dev`: the project's own checks and hooks: `go run ./internal/dev verify`, `setup`, `dist` (`redit-local` with `redit` for Linux inside it, decision 0009), `wsl` (the tests in WSL on Windows), and the guard that Claude Code's hooks (`.claude/hooks/guard`) and git's hooks (`.githooks`) run.

Dependencies stay few, each with a reason in the task notes: `golang.org/x/term` for raw terminal mode, `golang.org/x/sys` for `SO_PEERCRED` and Windows calls, and a strict TOML parser for settings. Command-line parsing uses the standard library.

## Testing

- `internal/core` and `internal/proto` have unit tests with at least 90 percent coverage, and the protocol parser has fuzz tests.
- `internal/remote` and `internal/local` are tested against temporary folders, with the editor and SSH behind small interfaces that tests replace.
- End-to-end tests start an unprivileged OpenSSH server on localhost with its own host key and config, connect with the real `ssh` client and its forwarding, and edit files with a fake editor. They run on Linux in CI and on this PC in WSL. `redit-local setup` prepares the server through it, with a client config that has `ControlMaster`, `ControlPersist` and `RemoteCommand` as a user's may; then `redit-local run` serves, and `redit`, run through `ssh -tt`, applies an edit, cancels one and finds one unchanged, through setup's master connection. sshd sets `HOME` to a temporary folder, and the tests build `redit` with the `e2e` tag, which takes `HOME` rather than the user database, so nothing lands in the real home folder.
- The prompt is tested through a pseudo-terminal.
- What only the owner can check, such as how NVDA reads a message or how Notepad++ behaves, is listed in the task notes with the exact steps.

## Milestones

- M0, foundation: the Go module, pinned tools, the dev program (verify, hooks), Claude Code and git hooks, and CI on Linux, Windows and macOS.
- M1, first edit: the protocol and handshake, `redit` with one file, the prompt and the terminal-editor fallback, `redit-local run` with a configured editor, and `redit-local setup` writing the SSH config and installing the key and binary. Done when the owner edits a file they own and a root-owned file through sudoedit, from Windows with Notepad++, on one of their Linux servers.
- M2, everyday editor: several files, `+NUMBER`, git, crontab, `systemctl edit` and visudo, root-run programs through `SUDO_UID`, the conflict check, line-ending repair, finding the right socket among several, stale sockets, and `redit-local doctor`.
- M3, comfort: wait mode for editors that support it, the default editor on each OS, the helper starting at login on each OS, the `StreamLocalBindUnlink` offer, and `redit-local ssh`.
- M4, release: release binaries with checksums, install instructions, and the decision on publishing.

## License

GPL-3.0-only, worded as in the owner's melospeak (owner, 2026-12-19). The repo is public on GitHub as `orderofdan/redit`.

## Not decided yet

- The name of the local program, `redit-local`, which the owner should hear with NVDA before it is settled.
- macOS and BSD servers. The ancestor check needs a different system call there, so they come after M2 if wanted.
