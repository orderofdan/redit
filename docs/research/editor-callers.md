# How programs launch $EDITOR, and what redit must do to work with all of them

Date: 2026-12-18. Machine: Windows 11 Home (build 10.0.26200) with WSL 2.7.13 running Ubuntu 24.04.4 LTS (kernel 6.18.33.2-microsoft-standard-WSL2). Versions observed in WSL: sudo 1.9.15p5, git 2.43.0, bash 5.2.21, cron 3.0pl1-184ubuntu2 (Debian/Vixie cron), systemd 255.4-1ubuntu8.18, less 590, sensible-utils 0.0.22. Versions researched from source: upstream sudo (main branch), sudo-rs main and 0.2.13, git master, cronie master, Debian cron 3.0pl1-197, BusyBox master, systemd main, v255 and v252, kubectl master, libvirt master, less master, mutt master, neomutt main, shadow (vipw) master, bash 5.2.37.

## The answer: what redit must do

These are the requirements that fall out of the evidence below. Each one says why; the sources and test details for each point are in the per-caller sections that follow.

- Install redit as a plain absolute path with no arguments and no spaces, for example `/usr/local/bin/redit`, owned by root (setup installs `~/.local/bin/redit` instead; see the Update of 2026-12-21 for root's tools), and set both `VISUAL` and `EDITOR` to exactly that path. Put all redit options in its own configuration file or `REDIT_*` variables, never on the editor command line. Reason: the callers disagree on how to split an editor string. BusyBox crontab executes the whole string as one program name, systemd and the original sudo split on blanks without a shell, sudo-rs splits on single spaces, kubectl splits on single spaces unless there are quotes, and git, crontab, vipw, less, bash and mutt go through a shell. Only a bare path behaves the same everywhere.
- Set `EDITOR` as well as `VISUAL`. Reason: kubectl reads only `KUBE_EDITOR` and `EDITOR`, bash `fc` reads `FCEDIT` then `EDITOR`, systemctl prefers `EDITOR` over `VISUAL`, and git ignores `VISUAL` when `TERM` is unset or `dumb`.
- Accept several file operands in one invocation, open them all, take one apply-or-cancel decision for the whole session, and write each file that changed. Reason: `sudoedit a b` and `systemctl edit a b` pass several temporary files to one editor process.
- Accept and ignore a lone `--`, and accept arguments of the form `+NUMBER` before the files as a cursor-line hint. Reason: visudo (both the original and sudo-rs) passes `--` before the file, systemctl from systemd 255 passes `+4` when editing a drop-in, and less passes `+LINE`. Never require `--` in the editor string itself, because sudo refuses an editor whose arguments contain `--`.
- Write the result back in place: open the existing file for writing with truncation, write, fsync, close. Do not write a new file and rename it, do not change its mode or owner, and never create backup, swap or lock files next to it. Reason: the original sudoedit refuses a temporary file whose mode is no longer exactly 0600 or that has more than one link (tested: `bad file mode: 0644` then `left unmodified`); the original visudo refuses if the temporary file's inode changed (`temporary file changed on disk`); vipw renames its temporary copy over `/etc/passwd` or `/etc/shadow`, so a replaced copy would change the live file's mode and owner; systemctl puts its temporary file inside the unit's drop-in directory and visudo puts `sudoers.tmp` in `/etc`, where stray files can be loaded as configuration.
- Write only when the bytes differ, and never touch the file when the user cancels. Reason: Debian crontab, cronie, mutt, vipw, the original visudo and the original sudoedit detect a change by modification time (and size), so even rewriting identical bytes counts as a change (tested with sudoedit). The original sudoedit, both visudos, BusyBox crontab, less and mutt ignore the editor's exit status entirely, so leaving the file untouched is the only cancel that works for them.
- Exit 0 after apply (including "applied, nothing changed"). Exit 1 for cancel and for every failure. Never exit 126 or 127, and avoid 128 or above. Reason: a non-zero status makes git, crontab, systemctl, kubectl, virsh, vipw, bash `fc` and sudo-rs sudoedit abort without writing; `sensible-editor` treats 126 and 127 as "editor not found" and launches the next editor (nano); git re-raises SIGINT on itself when the editor's status is 130 (tested).
- Ask for apply or cancel on `/dev/tty` in raw mode, not on stdin or stdout, and restore the terminal mode before exiting. In raw mode Ctrl+C arrives as the byte 3 instead of generating SIGINT, so no other process in the foreground group is killed. Accept Enter for apply and Ctrl+C, Escape or `c` for cancel, and print with `\r\n` because raw mode also turns off output newline translation. Reason: with a normal terminal, Ctrl+C killed git (exit 130), visudo (`visudo exiting due to signal: Interrupt`) and sudoedit (exit 130), and kubectl exits 1 on SIGINT; inside Debian crontab the editor inherits SIGINT as ignored, so Ctrl+C did nothing at all (all tested except kubectl). Restoring the mode matters because crontab, visudo and virsh read their own retry prompts from the terminal right after the editor exits.
- Treat SIGINT, SIGTERM and SIGHUP (for example a dropped SSH connection) as cancel: leave the file untouched and exit 1. Note that Go's `signal.Notify` re-enables a SIGINT that was inherited as ignored, which happens under crontab ([os/signal documentation](https://pkg.go.dev/os/signal)).
- Find the local helper socket without relying on the caller's environment. Under sudoedit the editor gets the user's environment unmodified (tested: a custom variable arrived; `SUDO_UID` was not set). Under `sudo visudo`, `sudo systemctl edit`, `sudo vipw` and `sudo crontab -e -u someone`, sudo's default `env_reset` removes `VISUAL`, `EDITOR`, `SYSTEMD_EDITOR` and any socket variable, so the caller falls back to its built-in editor and redit runs, if at all, as root with `HOME=/root`. Recommended order: an explicit `REDIT_SOCKET`-style variable, then a well-known per-user path derived from the real user (use `SUDO_UID` or `SUDO_USER` when running as root under sudo), never `$HOME` alone.
- (Revised 2026-12-21, see the Update at the end: the README gives a root-owned copy named on sudo's command line.) To be used by root-run tools without editing sudoers, register redit as the Debian/Ubuntu `editor` alternative with a priority above nano's 40. The original visudo on Ubuntu, systemctl's fallback list, Debian's crontab default (`sensible-editor`) and bash `fc` all end at `/usr/bin/editor`. Because that is system-wide, redit must fall back to a terminal editor (for example by executing nano with the same arguments) when no helper is reachable, such as on a local console; otherwise an administrator at the console could not edit anything. The alternative is `Defaults env_keep += "EDITOR VISUAL SUDO_EDITOR SYSTEMD_EDITOR"` plus the socket variable in sudoers, which Debian's own sudoers file offers as a commented example.
- Be ready to be called again on the same temporary file. Reason: crontab (`Do you want to retry the same edit?`), visudo (`What now?` then `e`), kubectl (reopens with error comments at the top) and virsh (`Try again?`) relaunch the editor on the file that now contains the user's rejected edit.
- Preserve the bytes exactly: line endings, presence or absence of a final newline, and any byte-order mark. The local editor must not convert LF to CRLF or add a BOM. Reason: these files are interpreted by shells, cron and sudo parsers that do not tolerate a stray carriage return or BOM (see the content section; partly unverified).
- Block until the session ends and never detach. Every caller waits for the editor process to exit, then reads the file.
- Write prompts to `/dev/tty` and errors to stderr, never to stdout, and show the user the real target name where possible (for example `/var/tmp/sshd_configAbCd1234` came from `/etc/ssh/sshd_config`; reading the parent's `/proc/PID/cmdline` gives the original path under sudoedit). The temporary names for each caller are listed below.

## How this was researched and tested

Source code and manual pages were read for every caller; the links are inline in each section. Claims about behaviour come from the source unless the text says "tested".

Tests ran in WSL Ubuntu 24.04 with a fake editor script in the scratch folder. The script logged its arguments, user ID, working directory, selected environment variables, process group and terminal access, and then performed one action chosen through a control file: do nothing, exit 1, exit 130, append a line, append and exit 1, rewrite identical bytes, save by write-to-new-file-and-rename, rename with mode 0644, empty the file, sleep, or read one byte from `/dev/tty` in raw mode. Callers that need a terminal were run inside `script -qfec` (util-linux) to get a pseudo-terminal, and a Ctrl+C was simulated by writing the byte 3 into it after two seconds.

The git tests used a throwaway repository in the scratch folder. crontab was only run in ways that install nothing (unchanged file, or editor exit 1); the user had no crontab before or after. sudoedit and `visudo -f` were run as WSL's root through `wsl.exe -u root`, which needs no password, on files in the scratch folder only; `/etc/sudoers` was read but not edited. One sudoedit temporary file left in `/var/tmp` by the bad-mode test was deleted. No packages were installed and no configuration was changed.

## sudoedit, original sudo (sudo.ws)

Editor selection. The sudoers policy looks at `SUDO_EDITOR`, then `VISUAL`, then `EDITOR`, and uses the first one that is set, non-empty and resolves to an executable through the user's `PATH`; if a set variable names a program that is not found, it moves on to the next variable (tested: `SUDO_EDITOR=/nonexistent/ed` fell through to `VISUAL`). If none works it uses the first existing entry of the sudoers `editor` option, a colon-separated list ([plugins/sudoers/editor.c, find_editor](https://github.com/sudo-project/sudo/blob/main/plugins/sudoers/editor.c); [sudo(8) -e](https://www.sudo.ws/docs/man/sudo.man/); [sudoers(5) editor](https://www.sudo.ws/docs/man/sudoers.man/)). Ubuntu builds sudo with `--with-editor=/usr/bin/editor` (tested with `sudo -V` as root). For sudoedit the editor is not checked against an allow-list, and nothing checks whether the editor lives in a user-writable directory; it only has to be found and executable (same source). The `env_editor` option only affects visudo, not sudoedit ([sudoers(5) env_editor](https://www.sudo.ws/docs/man/sudoers.man/)).

Splitting. The chosen string is split by sudo's own word splitter on spaces and tabs; a word may be wrapped in single or double quotes, and a backslash escapes the next character; no shell is involved. If any editor argument is exactly `--`, sudo prints `ignoring editor: ...` and `editor arguments may not contain "--"` and fails (tested; this is the CVE-2023-22809 fix from 1.9.12p2, [NEWS](https://github.com/sudo-project/sudo/blob/main/NEWS)). Internally the policy appends `--` and the file names, but the front end removes the `--` before running the editor: "We don't include the "--" when running the user's editor" ([src/sudo_edit.c](https://github.com/sudo-project/sudo/blob/main/src/sudo_edit.c)). Tested: with `SUDO_EDITOR="fakeed --wait"` the editor received `--wait` and the temporary path, and nothing else.

Multiple files. `sudoedit a b` runs one editor process with all temporary files as arguments (tested).

User and environment. The editor runs with the invoking user's real and effective IDs. The policy turns off `env_reset` for sudoedit and then swaps the original environment back in: "We want to run the editor with the unmodified environment" ([plugins/sudoers/sudoers.c](https://github.com/sudo-project/sudo/blob/main/plugins/sudoers/sudoers.c)); the man page says "Unlike most commands run by sudo, the editor is run with the invoking user's environment unmodified." Tested: a custom variable `REDIT_PROBE=yes` reached the editor, and `SUDO_UID` and `SUDO_USER` were not set. This means a socket variable in the user's environment works under sudoedit.

Temporary file. sudo picks the first of `/var/tmp`, `/usr/tmp`, `/tmp` that the user can write, and names the copy after the original's base name with eight random characters inserted before the extension (source above). Tested: `/var/tmp/se1g9xBCnl1.txt` for `se1.txt`, mode 0600, owned by the invoking user. Before running the editor, sudo sets the copy's modification time to the original file's modification time.

After the editor exits. sudo reopens the temporary file by name, so an editor that saves by writing a new file and renaming it over the old one works (tested). It then requires the file to be a regular file owned by the user, with mode exactly 0600 and one link; otherwise it prints, for example, `sudoedit: /var/tmp/se1XCv5UKd1.txt: bad file mode: 0644` and `sudoedit: ... left unmodified` and keeps the temporary file (tested; [src/copy_file.c, sudo_check_temp_file](https://github.com/sudo-project/sudo/blob/main/src/copy_file.c)). A change is detected by comparing size and modification time with nanosecond precision against the stashed value; if both match it prints `sudoedit: /path/to/file unchanged` (tested exactly). Rewriting identical bytes changes the modification time and therefore counts as a change and is copied back (tested). If the temporary file became empty, sudo asks `sudoedit: truncate FILE to zero bytes? (y/n) [n]` on the terminal; with no answer it printed `sudoedit: not overwriting FILE` (tested). The copy-back writes into the already open original file descriptor, so the original's owner, mode and inode are preserved.

Exit status. The original sudoedit ignores the editor's exit status when deciding whether to copy back. Tested: an editor that appended a line and exited 1 had its change installed, and sudoedit itself then exited 1. The source confirms there is no status check between `run_command` and `sudo_edit_copy_tfiles`. So for this caller, cancel must mean "temporary file untouched"; the exit status only becomes sudoedit's own exit status.

Ctrl+C. With sudo 1.9.14 and later, `use_pty` is on by default ([NEWS, 1.9.14](https://github.com/sudo-project/sudo/blob/main/NEWS)) and Ubuntu's sudoers sets it explicitly (read in WSL). Tested inside a pseudo-terminal: Ctrl+C killed the sleeping editor, sudoedit printed `unchanged` and exited 130. With the editor reading `/dev/tty` in raw mode, the byte 3 arrived as data, the editor exited 1, sudoedit printed `unchanged` and exited 1.

Restrictions. With the defaults, sudoedit refuses symbolic links (`editing symbolic links is not permitted`, option `sudoedit_follow`, off by default) and files in a directory writable by the invoking user (`editing files in a writable directory is not permitted`, option `sudoedit_checkdir`, on by default), except when the invoking user is root; it never edits device files ([sudoers(5)](https://www.sudo.ws/docs/man/sudoers.man/); [sudo(8) diagnostics](https://www.sudo.ws/docs/man/sudo.man/)). These restrictions concern the target file, not the editor.

## sudoedit, sudo-rs (the default sudo in Ubuntu 26.04)

Ubuntu announced that sudo-rs replaces the original sudo by default from 25.10, with the aim of shipping it in 26.04 LTS, and listed "A sudoedit implementation" among the work it sponsored ([Ubuntu Discourse](https://discourse.ubuntu.com/t/adopting-sudo-rs-by-default-in-ubuntu-25-10/60583)). In the 26.04 (resolute) packages, sudo-rs registers the `sudo` alternative with priority 50, and its dependent links include `/usr/bin/sudoedit` and `/usr/sbin/visudo`; the original sudo registers `/usr/bin/sudo.ws` with priority 40 ([rust-sudo-rs 0.2.13-0ubuntu1.2 packaging, debian/sudo-rs.alternatives](https://launchpad.net/ubuntu/+archive/primary/+sourcefiles/rust-sudo-rs/0.2.13-0ubuntu1.2/rust-sudo-rs_0.2.13-0ubuntu1.2.debian.tar.xz); [sudo 1.9.17p2-1ubuntu3.3 packaging, debian/sudo.alternatives](https://launchpad.net/ubuntu/+archive/primary/+sourcefiles/sudo/1.9.17p2-1ubuntu3.3/sudo_1.9.17p2-1ubuntu3.3.debian.tar.xz)). So on a default Ubuntu 26.04 system, `sudoedit` and `visudo` are sudo-rs 0.2.13 (unverified on a real 26.04 machine; read from the packaging). sudoedit first appeared in sudo-rs 0.2.8, and arguments in `SUDO_EDITOR` were not supported before 0.2.13 ([sudo-rs CHANGELOG](https://github.com/trifectatechfoundation/sudo-rs/blob/main/CHANGELOG.md)). Debian 13 ships sudo-rs 0.2.5, which has no sudoedit, and does not make it the default ([sources.debian.org](https://sources.debian.org/src/rust-sudo-rs/)).

Behaviour, from [src/sudo/edit.rs](https://github.com/trifectatechfoundation/sudo-rs/blob/v0.2.13/src/sudo/edit.rs) and [src/sudoers/mod.rs select_editor](https://github.com/trifectatechfoundation/sudo-rs/blob/v0.2.13/src/sudoers/mod.rs), none of it tested here:

- Editor selection: `SUDO_EDITOR`, `VISUAL`, `EDITOR`, then the `editor` setting. The string is split on single space characters with no quote handling, so a path containing a space cannot work and two consecutive spaces produce an empty argument. For sudoedit the environment is always trusted; the editor only has to be a regular file with an execute bit.
- Temporary files: a directory `/tmp/sudoers-XXXXXX` is created after privileges are dropped, and each file is copied to `/tmp/sudoers-XXXXXX/N/BASENAME` with mode 0600, keeping the original base name. All files are passed to one editor process, without `--`.
- Exit status: if the editor exits non-zero or is killed by a signal, nothing is written and sudoedit exits with the same code (128 plus the signal number for a signal). This is the opposite of the original sudo.
- Change detection compares content bytes, not timestamps. An unchanged file prints `{path} unchanged`. The temporary file is read back by name, so rename-based saves work. An emptied file asks `sudoedit: truncate {path} to zero? (y/n) [n] `.
- The man page keeps the statement that the editor runs with the invoking user's environment unmodified ([sudo-rs sudo.8.md](https://github.com/trifectatechfoundation/sudo-rs/blob/main/docs/man/sudo.8.md)); the code spawns the editor with the process's own environment (unverified in practice).

## sudo versions by distribution

- Debian 12 (bookworm): sudo 1.9.13p3-1+deb12u4 ([sources.debian.org](https://sources.debian.org/src/sudo/)).
- Debian 13 (trixie): sudo 1.9.16p2-3+deb13u6; sudo-rs 0.2.5 also packaged but not default (same source).
- Ubuntu 24.04 (noble): sudo 1.9.15p5-3ubuntu5.24.04.5 ([Launchpad](https://launchpad.net/ubuntu/+source/sudo)); 1.9.15p5 tested in WSL.
- Ubuntu 26.04 (resolute): sudo-rs 0.2.13-0ubuntu1.3 is the default `sudo`, `sudoedit` and `visudo` through alternatives; the original sudo 1.9.17p2-1ubuntu3.3 is installed as `sudo.ws` ([Launchpad rust-sudo-rs](https://launchpad.net/ubuntu/+source/rust-sudo-rs); packaging above).
- RHEL 9 rebuilds: AlmaLinux 9 BaseOS currently ships sudo-1.9.17p2-4.el9_9.3 ([AlmaLinux 9 BaseOS](https://repo.almalinux.org/almalinux/9/BaseOS/x86_64/os/Packages/)). Early RHEL 9 releases shipped 1.9.5p2 (unverified).
- RHEL 10 rebuilds: AlmaLinux 10 BaseOS ships sudo-1.9.17-10.p2.el10_3.13 ([AlmaLinux 10 BaseOS](https://repo.almalinux.org/almalinux/10/BaseOS/x86_64/os/Packages/)).

All of these original-sudo versions contain the `--` check and the unmodified-environment behaviour described above.

## The sudo environment problem for root-run tools

When a user runs `sudo visudo`, `sudo systemctl edit`, `sudo vipw` or `sudo crontab -e -u other`, the tool itself runs as root, and it launches the editor as root. sudo's default `env_reset` builds a minimal environment from `TERM`, `PATH`, `HOME`, `MAIL`, `SHELL`, `LOGNAME`, `USER` and the `SUDO_*` variables plus the `env_keep` list ([sudoers(5) env_reset](https://www.sudo.ws/docs/man/sudoers.man/)). The built-in keep list contains `COLORS`, `DISPLAY`, `HOSTNAME`, `KRB5CCNAME`, `LS_COLORS`, `PATH`, `PS1`, `PS2`, `XAUTHORITY`, `XAUTHORIZATION` and `XDG_CURRENT_DESKTOP`, not any editor variable ([plugins/sudoers/env.c](https://github.com/sudo-project/sudo/blob/main/plugins/sudoers/env.c)). Ubuntu 24.04's `/etc/sudoers` has `Defaults env_reset`, `Defaults use_pty` and a commented-out line `#Defaults:%sudo env_keep += "EDITOR"` with the remark that it lets different sudoers have their choice of editor respected (read in WSL as root).

Consequences: under plain `sudo`, the tool never sees the user's `VISUAL` or `EDITOR`, so it uses its fallback: `/usr/bin/editor` for Ubuntu's visudo, the list `editor`, `nano`, `vim`, `vi` for systemctl, `vi` for vipw. When redit is reached this way, it runs as root with `HOME=/root` and with `SUDO_USER`, `SUDO_UID` and `SUDO_GID` describing the real user ([sudo(8) environment](https://www.sudo.ws/docs/man/sudo.man/)); sudo 1.9.17 also adds `SUDO_TTY` ([NEWS](https://github.com/sudo-project/sudo/blob/main/NEWS)). redit must use those, not `$HOME`, to find the user's helper socket. The ways to get redit used are the `editor` alternative or an `env_keep` line, as in the requirements; the Update of 2026-12-21 at the end gives the one the README uses, a root-owned copy named on sudo's command line.

## git

Editor selection: `GIT_EDITOR`, then `core.editor`, then `VISUAL` (skipped if `TERM` is unset or `dumb`), then `EDITOR`, then the compile-time default `vi`. If the terminal is dumb and nothing is set, git fails with `Terminal is dumb, but EDITOR unset` ([editor.c](https://github.com/git/git/blob/master/editor.c); [git-var(1)](https://git-scm.com/docs/git-var); [core.editor](https://git-scm.com/docs/git-config#Documentation/git-config.txt-coreeditor)). Tested with `git var GIT_EDITOR`: `vx` for `VISUAL=vx EDITOR=ey`, and `ey` when `TERM=dumb`. `git rebase -i` uses `GIT_SEQUENCE_EDITOR`, then `sequence.editor`, then the above.

Invocation: git passes exactly one argument, the absolute path of the file. If the editor string contains any shell metacharacter, including a space, git runs `sh -c '<editor> "$@"' <editor> <file>`; otherwise it executes the program directly ([run-command.c, prepare_shell_cmd](https://github.com/git/git/blob/master/run-command.c)). Tested: `GIT_EDITOR="fakeed --wait"` gave the arguments `--wait` and the path, through `/bin/sh -c`; a quoted path containing spaces also worked. The editor runs as the current user with git's environment plus extra variables such as `GIT_INDEX_FILE` for commit.

Files: `.git/COMMIT_EDITMSG` for commit and `.git/rebase-merge/git-rebase-todo` for `rebase -i` (both tested). Others such as `TAG_EDITMSG`, `MERGE_MSG` and the `add -p` hunk file were not checked.

Exit status and unchanged files: a non-zero exit prints `error: There was a problem with the editor '...'.` (git 2.43; current master spells it with a lower-case "there") ([editor.c](https://github.com/git/git/blob/master/editor.c)). For commit this is followed by `Please supply the message using either -m or -F option.` and exit 1 (tested). For `rebase -i` the rebase is abandoned and its state removed, exit 1 (tested; [sequencer.c, complete_action](https://github.com/git/git/blob/master/sequencer.c)). An unchanged commit template contains only comments, so git prints `Aborting commit due to empty commit message.` and exits 1 (tested), but an unchanged message for `--amend` or a merge commit is accepted as is. An unchanged rebase todo list is carried out (tested: `Successfully rebased and updated refs/heads/master.`), and an emptied one gives `error: nothing to do` (tested). Therefore, for git, cancel must be a non-zero exit; leaving the file untouched is not enough.

Terminal and signals: git leaves stdin, stdout and stderr attached and prints `hint: Waiting for your editor to close the file...` to stderr when it is a terminal (tested in a pseudo-terminal). While waiting, git ignores SIGINT and SIGQUIT, but if the editor's status is 128 plus SIGINT or SIGQUIT, git raises that signal on itself ([editor.c](https://github.com/git/git/blob/master/editor.c)). Tested: an editor exiting 130 made git exit 130; Ctrl+C during the editor killed both. A raw-mode read received the byte 3 and git continued normally.

## crontab -e, Debian and Ubuntu (Vixie cron 3.0pl1)

Editor selection: `VISUAL`, then `EDITOR`, then the compiled default `/usr/bin/sensible-editor` ([pathnames.h](https://sources.debian.org/src/cron/3.0pl1-197/pathnames.h/); [crontab.c](https://sources.debian.org/src/cron/3.0pl1-197/crontab.c/)). The Ubuntu 24.04 binary contains `/usr/bin/sensible-editor` (tested with `strings`), although its crontab(1) page says the default is `/usr/bin/editor`; the page is out of date. Debian 12 ships 3.0pl1-162 and Debian 13 ships 3.0pl1-197 ([sources.debian.org](https://sources.debian.org/src/cron/)).

Invocation: the editor string and the file name are joined with a space and run as `/bin/sh -c "EDITOR FILE"`, after `setuid` to the real user and `chdir("/tmp")`. Tested: arguments `--wait` and `/tmp/crontab.Beu0Yi/crontab`, working directory `/tmp`, user ID 1000.

Environment: crontab is set-group-ID `crontab`, so glibc's secure mode drops a fixed list of variables such as `TMPDIR` before crontab even starts. Tested: `TMPDIR=/var/tmp` did not reach the editor, while the custom variable `REDIT_PROBE` did.

Temporary file: a directory made with `mkdtemp` from `$TMPDIR/crontab.XXXXXX` (in practice `/tmp`, because `TMPDIR` is dropped) holding a file named `crontab`, mode 0600 (tested).

Signals: crontab sets SIGHUP, SIGINT and SIGQUIT to "ignore" before forking, so the editor inherits them as ignored. Tested: Ctrl+C during the editor did nothing, the fake editor finished its sleep, and crontab then printed `No modification made`.

After the editor: a non-zero exit prints `crontab: "EDITOR" exited with status 1` and crontab exits 1 without installing (tested); death by signal prints `killed; signal N`. Otherwise crontab reopens the file by name, checks it is still owned by the user (`Temporary crontab no longer owned by you.`) and a regular file, and compares `st_mtime` in whole seconds with the value taken just after writing the template. If equal it prints `No modification made` (tested) and exits 0. An edit finished within the same second as crontab created the file would be missed, which matters only for automated edits. If the new crontab has errors, it prints `errors in crontab file, can't install.` and then `Do you want to retry the same edit? (y/n) `, reading the answer from stdin; `y` relaunches the editor on the same file and `n` prints `crontab: edits left in FILE`.

## crontab -e, cronie (RHEL, Fedora and others)

From [cronie src/crontab.c](https://github.com/cronie-crond/cronie/blob/master/src/crontab.c), not tested here. AlmaLinux 9 ships cronie 1.5.7 and AlmaLinux 10 ships cronie 1.7.0 ([AlmaLinux 9](https://repo.almalinux.org/almalinux/9/BaseOS/x86_64/os/Packages/); [AlmaLinux 10](https://repo.almalinux.org/almalinux/10/BaseOS/x86_64/os/Packages/)).

- Editor: `VISUAL`, `EDITOR`, then the configure-time default, which is the path of `vi` or `/usr/bin/vi` ([configure.ac](https://github.com/cronie-crond/cronie/blob/master/configure.ac)).
- Invocation: `/bin/sh -c "EDITOR FILE"` as the user, the same as Debian.
- Temporary file: `$TMPDIR/crontab.XXXXXX` made with `mkstemp`, where `TMPDIR` is only honoured if crontab is not running set-ID; otherwise `/tmp`.
- Change detection: cronie sets the file's modification time to 0 (1970) before the edit and treats "still 0" as `crontab: no changes made to crontab`. Any write counts as a change.
- Signals SIGHUP, SIGINT and SIGQUIT are ignored before the fork, as in Debian, so the editor inherits them ignored.
- Non-zero exit or death by signal: same messages as Debian and no install.
- Retry prompt: `Do you want to retry the same edit? (Y/N) `; end of input abandons.
- The file is reopened by name after editing, so a rename-based save is read correctly.

## crontab -e, BusyBox (Alpine and other systemd-free systems)

From [BusyBox miscutils/crontab.c](https://github.com/mirror/busybox/blob/master/miscutils/crontab.c) (the GitHub mirror; git.busybox.net returned an error), not tested here.

- Editor: `VISUAL`, `EDITOR`, then `vi`.
- Invocation: `execlp(editor, editor, file)` with no shell and no splitting, so `VISUAL="redit --wait"` would try to run a program literally named `redit --wait`. This is the strongest reason for a bare path.
- It switches to the target user and adjusts the environment and working directory with BusyBox's `setup_environment` (exact variables unverified).
- Temporary file: the crontab spool directory name with `.PID` appended, for example `/var/spool/cron/crontabs.1234`.
- The editor's exit status is discarded and the file is always installed, so cancel can only mean "leave the content as it was", which reinstalls the same crontab.

## systemctl edit

Editor selection: `SYSTEMD_EDITOR`, then `EDITOR`, then `VISUAL`; note that `EDITOR` wins over `VISUAL` here. The value is split on whitespace with no shell and executed with `execvp`. If that fails, systemctl tries `editor`, `nano`, `vim` and `vi` in that order and finally prints `Cannot edit files, no editor available. Please set either $SYSTEMD_EDITOR, $EDITOR or $VISUAL.` ([src/shared/edit-util.c](https://github.com/systemd/systemd/blob/main/src/shared/edit-util.c); [systemctl(1) environment](https://www.freedesktop.org/software/systemd/man/latest/systemctl.html); the same order is in the WSL man page for systemd 255).

Arguments: when exactly one file is edited and it is a drop-in with markers, systemctl passes `+4` before the file so the cursor lands in the editable area; with several units it passes all temporary files to one editor process and no line number ([v255 edit-util.c](https://github.com/systemd/systemd/blob/v255/src/shared/edit-util.c)). systemd 252, used by Debian 12 and RHEL 9, does not pass a line number ([v252 systemctl-edit.c](https://github.com/systemd/systemd/blob/v252/src/systemctl/systemctl-edit.c)); versions 253 and 254 were not checked. Debian 13 has systemd 257 ([sources.debian.org](https://sources.debian.org/src/systemd/)), Ubuntu 26.04 has 259 ([Launchpad](https://launchpad.net/ubuntu/+source/systemd)) and AlmaLinux 10 has 257 ([AlmaLinux 10](https://repo.almalinux.org/almalinux/10/BaseOS/x86_64/os/Packages/)), so all of them pass `+4`.

Temporary file: created next to the target with the name `.#` plus the target name plus random characters, for example `/etc/systemd/system/foo.service.d/.#override.conf` followed by six random characters, mode 0644 ([tmpfile-util.c](https://github.com/systemd/systemd/blob/main/src/basic/tmpfile-util.c)). This directory is live configuration, which is why redit must never leave extra files there.

User and terminal: the editor runs as whoever ran systemctl, usually root through sudo, in a forked child. systemctl refuses to edit without a terminal: `Cannot edit units interactively if not on a tty.` ([systemctl-edit.c](https://github.com/systemd/systemd/blob/main/src/systemctl/systemctl-edit.c)).

Exit status and content: the child is waited for with `FORK_WAIT`, and any non-zero exit status is turned into an error, so nothing is installed ([process-util.c](https://github.com/systemd/systemd/blob/main/src/basic/process-util.c)). The man page says the temporary files "will be written to the real location if the editor exits successfully" and "If the temporary file is empty upon exit, the modification of the related unit is canceled." For drop-ins only the text between the markers is kept; leading and trailing white space is trimmed and exactly one final newline is added; if nothing remains it logs `FILE: after editing, new contents are empty, not writing file.`; otherwise it renames the temporary file onto the target and logs `Successfully installed edited file 'FILE'.` (edit-util.c). Not tested live, because `systemctl edit` refuses `--root=` (tested: `Verb 'edit' cannot be used with --root= or --image=.`) and a real edit would change `/etc`.

## visudo

Original sudo, from [plugins/sudoers/visudo.c](https://github.com/sudo-project/sudo/blob/main/plugins/sudoers/visudo.c) and [visudo(8)](https://www.sudo.ws/docs/man/visudo.man/):

- Editor selection: with `env_editor` (on by default; Ubuntu's build reports `Visudo will honor the EDITOR environment variable`), `SUDO_EDITOR`, `VISUAL`, then `EDITOR`; otherwise, or if those are not in the `editor` list when `env_editor` is off, the first existing entry of `editor` (`/usr/bin/editor` on Ubuntu). Under `sudo visudo` these variables are removed by `env_reset` unless kept.
- Invocation: executed directly with `execv`, arguments split as for sudoedit, then `+LINE` only if the editor's base name is one of `*macs`, `ee`, `elvis`, `ex`, `joe`, `jove`, `mg`, `nano`, `nex`, `nvi`, `nvim`, `o`, `pico`, `vi`, `vile`, `vim`, `zile` (a leading `r` is ignored), then `--`, then the temporary file. Tested with `visudo -f`: arguments `--wait`, `--`, and `FILE.tmp`. A program named `redit` gets no line number.
- Temporary file: the target path plus `.tmp`, for example `/etc/sudoers.tmp`, in the same directory as the target. A missing final newline is added when the copy is made.
- Exit status: ignored on purpose, with the comment that vi's exit status may count editing errors. Tested: an editor that appended a line and exited 1 had its text parsed. Only death by a signal gives `editor (EDITOR) failed, FILE unchanged`.
- Change detection: size and modification time, giving `visudo: FILE.tmp unchanged` (tested).
- Syntax errors: visudo prints the error and `What now? `, reading stdin: `e` edits again, `x` exits without saving, `Q` saves anyway; end of input means `x` (tested: `What now?` then exit 0 with the file unchanged).
- Inode check: before installing, visudo compares the device and inode of its open descriptor with the path and refuses with `temporary file changed on disk FILE` if they differ (source). On the WSL scratch folder, which is a Windows-backed `drvfs` mount, a rename-based save was not caught, so this check could not be confirmed here; it should be tested on a native Linux file system.
- Ctrl+C: visudo installs its own handlers and exits; tested: `visudo exiting due to signal: Interrupt`, exit 2.

sudo-rs visudo, from [src/visudo/mod.rs](https://github.com/trifectatechfoundation/sudo-rs/blob/v0.2.13/src/visudo/mod.rs), not tested: temporary file `/tmp/sudoers-XXXXXX/sudoers`; arguments are the editor's own, then `--`, then the path; the exit status is ignored; the file is reread by name and compared by content (`visudo: FILE unchanged`); on errors it asks `What now? e(x)it without saving / (e)dit again: `.

## vipw and vigr (shadow)

From [shadow src/vipw.c](https://github.com/shadow-maint/shadow/blob/master/src/vipw.c) and the WSL vipw(8) page, not tested (it would lock and touch `/etc/passwd`).

- Editor: `VISUAL`, then `EDITOR`, then `vi`. vipw must run as root, so under `sudo vipw` these are removed by `env_reset`.
- Invocation: `system("EDITOR FILE")`, which is `sh -c`. The editor runs in its own process group, which vipw makes the terminal's foreground group, so Ctrl+C reaches only the editor.
- Temporary file: `/etc/.vipw.XXXXXX` or `/etc/.vigr.XXXXXX`, a copy given the original's owner, mode and modification time.
- Non-zero exit: vipw exits with the same status and prints `vipw: /etc/passwd is unchanged`. Unchanged modification time (whole seconds) also ends with that message.
- Install: it hard-links a backup (`/etc/passwd-`) and renames the temporary file onto the live file. So the temporary file's inode, owner and mode become the live file's; a rename-based save by redit would give `/etc/shadow` whatever mode redit's new file had.

## kubectl edit

From [editor.go](https://github.com/kubernetes/kubectl/blob/master/pkg/cmd/util/editor/editor.go), [launcher_others.go](https://github.com/kubernetes/kubectl/blob/master/pkg/cmd/util/editor/launcher_others.go), [editoptions.go](https://github.com/kubernetes/kubectl/blob/master/pkg/cmd/util/editor/editoptions.go) and [interrupt.go](https://github.com/kubernetes/kubectl/blob/master/pkg/util/interrupt/interrupt.go); kubectl is not installed in WSL, so none of this was tested.

- Editor: `KUBE_EDITOR`, then `EDITOR`, then `vi`. `VISUAL` is not read.
- Splitting: no space means the value is one program; spaces without quotes or backslashes means it is split on single spaces; otherwise it runs `$SHELL -c` (or `/bin/bash -c`) with the quoted file path appended.
- Temporary file: `os.CreateTemp("", "kubectl-edit-*.yaml")`, that is `$TMPDIR` or `/tmp`, with random digits, and `.json` for JSON output. The absolute path is passed.
- Terminal: stdin, stdout and stderr are attached; the terminal state is saved and restored; SIGINT, SIGTERM and SIGQUIT during the edit restore the terminal and exit 1.
- Errors: a non-zero exit gives `there was a problem with the editor "..."` and nothing is applied.
- Content: comment lines are ignored. Unchanged gives `Edit cancelled, no changes made.` and an empty file gives `Edit cancelled, saved file was empty.`, both with exit 0. A validation or server error reopens the editor with the errors as comments at the top; if the user then saves nothing new, it stops with `Edit cancelled, no valid changes were saved.` and keeps a copy of the file.

## virsh edit

From [tools/vsh.c](https://github.com/libvirt/libvirt/blob/master/tools/vsh.c), [tools/virsh-edit.c](https://github.com/libvirt/libvirt/blob/master/tools/virsh-edit.c) and [tools/virsh-domain.c](https://github.com/libvirt/libvirt/blob/master/tools/virsh-domain.c); not installed, not tested.

- Editor: `VISUAL`, `EDITOR`, then `vi`.
- Invocation: if the editor string contains only letters, digits and `-/_.:@`, it is executed directly with the file; otherwise it runs `sh -c "EDITOR FILE"` and refuses if the temporary file name itself contains other characters.
- Temporary file: `$TMPDIR/virshXXXXXX.xml`, or `/tmp`.
- The editor's stdin, stdout and stderr are the terminal's. A non-zero exit is treated as a failure (libvirt's `virCommandWait` without a status pointer; exact message unverified).
- One trailing newline is stripped before comparing. Unchanged gives, for a domain, `Domain 'NAME' XML configuration not changed.` A failed define asks `Try again? [y,n,i,f,?]:` with the terminal in raw mode and can relaunch the editor.

## less, the v command

From [less(1) source](https://github.com/gwsw/less/blob/master/less.nro.VER), [command.c](https://github.com/gwsw/less/blob/master/command.c) and [lsystem.c](https://github.com/gwsw/less/blob/master/lsystem.c), and tested with less 590.

- Editor: `VISUAL`, then `EDITOR`, then `vi`, substituted for `%E` in the `LESSEDIT` prototype, whose default is `%E ?lm+%lm. %g`, meaning editor, `+LINE` when known, and the shell-escaped file name.
- Invocation: through `$SHELL -c`. Tested: arguments `--wait`, `+61`, and the file, with `/bin/bash -c` as the parent.
- File: the real file being viewed, not a copy, edited as the current user. If the user lacks write permission (for example a root-owned file viewed with plain `less`), redit cannot save and must say so clearly without losing the user's text. less refuses for standard input (`Cannot edit standard input`) and when `LESSSECURE` is set.
- less resets the terminal before running the command, ignores the exit status, and rereads the file afterwards.

## bash fc and Ctrl-X Ctrl-E

From bash 5.2 [builtins/fc.def](https://sources.debian.org/src/bash/5.2.37-2/builtins/fc.def/) and [bashline.c](https://sources.debian.org/src/bash/5.2.37-2/bashline.c/), and tested with bash 5.2.21.

- `fc` uses `-e NAME` if given, otherwise `${FCEDIT:-${EDITOR:-$(command -v editor || echo vi)}}` (in POSIX mode `ed` instead of `vi`). `VISUAL` is not consulted.
- Ctrl-X Ctrl-E in emacs mode, and `v` in vi mode, run `fc -e "${VISUAL:-${EDITOR:-$(command -v editor || echo emacs)}}"` (vi mode falls back to `vi`).
- The command line `EDITOR FILE` is parsed by bash itself, so shell quoting applies. Tested: arguments `--wait` and `/tmp/bash-fc.xJyJBJ`; the name is `bash-fc.` plus random characters in `$TMPDIR` or `/tmp`.
- Exit 0 runs the file's contents as commands even if unchanged (tested: the line `echo RAN_$((40+2))` printed `RAN_42`). A non-zero exit runs nothing (tested). So for this caller cancel must be a non-zero exit.
- In an interactive shell with job control the editor gets its own process group (tested: different process group from bash), so Ctrl+C reaches the editor and not the shell.

## mutt and neomutt

From mutt's [init.c](https://gitlab.com/muttmua/mutt/-/blob/master/init.c), [curs_lib.c](https://gitlab.com/muttmua/mutt/-/blob/master/curs_lib.c), [muttlib.c](https://gitlab.com/muttmua/mutt/-/blob/master/muttlib.c), [system.c](https://gitlab.com/muttmua/mutt/-/blob/master/system.c) and [send.c](https://gitlab.com/muttmua/mutt/-/blob/master/send.c), and neomutt's [gui/curs_lib.c](https://github.com/neomutt/neomutt/blob/main/gui/curs_lib.c); neither is installed, not tested.

- Editor: the `$editor` setting, whose default comes from `VISUAL`, then `EDITOR`, then `vi`.
- Invocation: if `$editor` contains `%s` the quoted file name replaces it, otherwise a space and the quoted file name are appended; the result runs with `sh -c`. mutt ignores SIGINT and SIGQUIT while waiting and leaves the curses screen first.
- Temporary file: `$TMPDIR` or `/tmp`, named `mutt-HOSTNAME-UID-PID-COUNTER-RANDOM`.
- Before editing a new message mutt lowers the file's modification time, so any write is noticed. A non-zero exit only shows `Error running "COMMAND"!` (neomutt: `Error running "COMMAND"`) and mutt carries on. An unmodified message triggers the `abort_unmodified` question `Abort unmodified message?`, then `Aborted unmodified message.`.

## sensible-editor, the editor alternative and select-editor

`sensible-editor` from sensible-utils 0.0.22 (read in WSL at `/usr/bin/sensible-editor`; upstream at [salsa.debian.org](https://salsa.debian.org/debian/sensible-utils)) tries, in order, `VISUAL`, `EDITOR`, `SENSIBLE_EDITOR` and `SELECTED_EDITOR`, each run as `sh -c "$candidate \"\$@\"" EDITOR "$@"`, skipping a candidate that resolves to sensible-editor itself. If a candidate exits 126 or 127 it moves on to the next one; any other status is returned. It then reads `~/.selected_editor` (or runs `select-editor` if nothing is set and stdin is a terminal) and finally tries `editor`, `nano`, `nano-tiny` and `vi`. This is why redit must never exit 126 or 127.

Debian Policy 11.4 says programs that launch an editor must use `EDITOR`, and if it is unset must use `/usr/bin/editor`, which is managed by the alternatives system ([Debian Policy 11.4](https://www.debian.org/doc/debian-policy/ch-customized-programs.html#editors-and-pagers)). In WSL, `/usr/bin/editor` points through `/etc/alternatives/editor` to `/bin/nano`, with priorities nano 40, vim.basic 30, vim.tiny 15 and ed -100 (tested with `update-alternatives --query editor`). `select-editor` lists those alternatives and writes the choice to `~/.selected_editor` as `SELECTED_EDITOR`.

## Multiple files and extra arguments

Callers that pass several files to one editor process: the original sudoedit and sudo-rs sudoedit (`sudoedit a b`, tested for the original) and `systemctl edit` with several units. git, crontab, visudo, vipw, kubectl, virsh, less, bash and mutt always pass one file. Arguments other than file names that redit will meet: `--` from both visudos, `+4` from systemctl in systemd 255 and later, `+LINE` from less, and `+LINE` from visudo only for known editor names. Everything else is the user's own editor string.

## Commands with arguments and paths with spaces

- Through `sh -c` or another shell, so quoting works: git (only when the string has metacharacters), Debian crontab, cronie, vipw, mutt, neomutt, less (`$SHELL`), bash `fc` (bash itself), sensible-editor, kubectl when quotes or backslashes are present, virsh when the string has characters outside its safe set.
- Split without a shell: the original sudo (blanks, with simple quote and backslash handling, `--` forbidden), sudo-rs (single spaces only), systemctl (white space), kubectl (single spaces).
- Not split at all: BusyBox crontab.

The only value that works everywhere is an absolute path without spaces and without arguments.

## Terminal, Ctrl+C and the cancel flow

Every caller studied leaves the terminal attached to the editor: git, crontab, sudoedit, visudo, systemctl (which requires one), kubectl, virsh, less, bash, mutt and vipw. In the tests, stdin was not always a terminal but `/dev/tty` could always be opened, so redit should open `/dev/tty` directly. Under sudo with `use_pty`, `/dev/tty` is sudo's inner pseudo-terminal, which relays keystrokes, and raw-mode reading worked there (tested).

What a normal-mode Ctrl+C does while the editor runs, because the terminal sends SIGINT to the whole foreground process group:

- git: ignores SIGINT itself but re-raises it when the editor dies of it, so the commit is aborted and git exits 130 (tested).
- Original sudoedit: the editor dies, sudoedit prints `unchanged` and exits 130 (tested); if the editor had already modified the temporary file, that change would be installed.
- Original visudo: exits through its own handler with `visudo exiting due to signal: Interrupt` (tested).
- Debian crontab: the editor inherits SIGINT as ignored, so nothing happens (tested); cronie has the same code.
- kubectl: restores the terminal and exits 1 (source).
- vipw and interactive bash: the editor is in its own process group, so only the editor is signalled (source; bash tested).

Recommended flow. While the user edits on the local machine, redit opens `/dev/tty`, saves its settings, switches it to raw mode and announces something like "Editing sshd_config on your computer. Press Enter to apply, or c or Escape or Ctrl+C to cancel." Raw mode clears `ISIG`, so Ctrl+C is read as the byte 3 instead of producing a signal ([termios(3)](https://man7.org/linux/man-pages/man3/termios.3.html)); Go's `golang.org/x/term` `MakeRaw` clears `ISIG`, `ICANON`, `ECHO` and also `OPOST`, so output needs `\r\n` ([term_unix.go](https://github.com/golang/term/blob/master/term_unix.go)). Tested with a raw read under git, crontab and sudoedit: the byte 3 arrived and none of the callers was disturbed. The local helper's own apply and cancel buttons should end the session the same way. On cancel, redit restores the terminal, does not touch the file, and exits 1. On apply, it writes in place only if the bytes differ, restores the terminal and exits 0. Reading one byte at a time avoids swallowing the answer the user types to a caller's retry prompt afterwards.

Effect of "file untouched, exit 1" on each caller: git aborts the commit or rebase; Debian crontab and cronie print `exited with status 1` and install nothing; systemctl installs nothing; kubectl reports an editor problem and applies nothing; virsh treats it as a failure; bash `fc` runs nothing; vipw exits with `is unchanged`; sudo-rs sudoedit writes nothing; the original sudoedit prints `unchanged` and exits 1; visudo prints `unchanged`; mutt shows an error and then offers to abort the unmodified message; BusyBox crontab reinstalls the unchanged crontab; less simply rereads the file.

## Content details: line endings, trailing newline, encoding and mode

- Mode, owner and inode of the temporary file: checked by the original sudoedit (mode 0600, owner, one link; tested), the original visudo (inode; source), Debian crontab (owner and regular file) and cronie (regular file); inherited by the live file in vipw (rename into place) and systemctl (rename into place). Writing in place satisfies all of them.
- Trailing newline: visudo adds one when making the copy ([visudo.c](https://github.com/sudo-project/sudo/blob/main/plugins/sudoers/visudo.c)); systemctl normalises drop-ins to exactly one ([edit-util.c](https://github.com/systemd/systemd/blob/main/src/shared/edit-util.c)); virsh strips one before comparing ([vsh.c](https://github.com/libvirt/libvirt/blob/master/tools/vsh.c)); mutt fixes a missing final newline after editing ([send.c](https://gitlab.com/muttmua/mutt/-/blob/master/send.c)). redit should not add or remove one itself.
- Comment lines: git removes lines starting with the comment character under its default cleanup mode ([git-commit --cleanup](https://git-scm.com/docs/git-commit#Documentation/git-commit.txt---cleanupmode)); kubectl ignores `#` lines ([editoptions.go](https://github.com/kubernetes/kubectl/blob/master/pkg/cmd/util/editor/editoptions.go)); systemctl keeps only the text between its markers and warns `Found modifications outside of the staging area, which would be discarded.` if the user typed outside them ([edit-util.c](https://github.com/systemd/systemd/blob/main/src/shared/edit-util.c)).
- Carriage returns and byte-order marks: none of the callers converts them. A stray carriage return would become part of crontab commands, sudoers values or the shell commands that `fc` executes (unverified for each). systemd's unit parser skips a UTF-8 byte-order mark at the start ([conf-parser.c](https://github.com/systemd/systemd/blob/main/src/shared/conf-parser.c)); the cron and sudoers parsers have no such handling that I found (unverified). The safe rule is a byte-exact round trip, with the local side warned not to change line endings or add a BOM.
- Encoding: all callers treat the content as bytes; on these systems that means UTF-8.

## Not tested

- sudoedit as a normal user through a sudoers rule; it was only run as WSL's root, where the directory checks are skipped. The editor's user, the environment and the temporary directory for a normal user are from the source and man page.
- sudo-rs sudoedit and visudo, and Ubuntu 26.04 itself; behaviour is from sudo-rs 0.2.13 source and the Ubuntu packaging.
- The visudo inode check (`temporary file changed on disk`) on a native Linux file system; the WSL scratch folder is a Windows-backed mount where it did not trigger.
- `systemctl edit`, because it refuses `--root=` and a real edit would change `/etc`.
- vipw and vigr, kubectl, virsh, mutt, neomutt, cronie, BusyBox crontab, Debian 12 and 13, RHEL 9 and 10: source and documentation only.
- Other git editor files (`TAG_EDITMSG`, `MERGE_MSG`, the `add -p` hunk editor) and `git commit --amend` with an unchanged message.
- Ctrl-X Ctrl-E with a real Ctrl+C in an interactive bash session (only the process group was observed), and zsh `edit-command-line` and fish, which were not researched.
- `systemd-run0`, `doas`, `su -c` and `pkexec` as ways of running root tools; not researched.
- The effect of a carriage return or byte-order mark on crontab, sudoers and `fc`.
- Whether early RHEL 9 releases with sudo 1.9.5p2 behave like current sudo for sudoedit.
- Whether neomutt's `mutt_system` uses `sh -c` exactly as mutt does, and neomutt's default editor variables.

## Update 2026-12-19, systemctl and several files

systemd 255 passes `+LINE` only when it edits a single file: `run_editor` in `src/shared/edit-util.c` adds it under `if (context->n_files == 1 && context->files[0].line > 1)`, with the comment "If editing a single file only, use the +LINE syntax to put cursor on the right line" ([edit-util.c at v255](https://github.com/systemd/systemd/blob/v255/src/shared/edit-util.c)). `systemctl edit a b` therefore passes the two temporary files and no line. Read in the source, not run.

## Update 2026-12-19, reading the prompt's keys

The advice above to read one byte at a time, so that redit does not swallow the answer a user types to a caller's next question, is met another way (RD-2.3.3). redit reads the keys in chunks, as the terminal delivers them, because only a chunk tells Escape from an arrow key. It stops reading at the answer, discards keys typed before it asked, and drops anything after the answer in the same chunk, which a person typing does not produce; a test shows that a line typed after the answer reaches the next reader of the terminal.

## Update 2026-12-20, SUDO_UID under sudo-rs

sudo-rs sets `SUDO_UID`, `SUDO_GID`, `SUDO_USER` and `SUDO_COMMAND` for the command it runs, in `add_extra_env` in `src/sudo/env/environment.rs` on its `main` branch as read on 2026-12-20 ([source](https://github.com/trifectatechfoundation/sudo-rs/blob/main/src/sudo/env/environment.rs)); it inserts them after the preserved variables, so a `SUDO_UID` the caller passed is replaced by the real one, and its login mode (`-i`) does not remove them. The original sudo documents the same four ([sudo manual](https://www.sudo.ws/docs/man/sudo.man/), ENVIRONMENT), and its sudoers manual says that with `env_reset` "the `SUDO_*` variables are set based on the invoking user" ([sudoers manual](https://www.sudo.ws/docs/man/sudoers.man/)). redit relies on `SUDO_UID` for root-run programs (RD-3.6). Tested with the original sudo on Debian 13 (the owner's server, 2026-12-20): `sudo redit` reached the invoking user's socket and key. Not tested: sudo-rs, and the exact release that holds this code.

## Update 2026-12-20, live check on Debian 13 (RD-3.7)

Run on the owner's server, Debian 13 with OpenSSH 10.0p2 and sudo 1.9 (the original sudo), with redit as the editor and a fake editor on the owner's computer, on scratch files only. git commit -e applied the message. crontab -e said "no crontab for bob - using an empty one", passed a file named `crontab`, and after a cancel said `crontab: "/home/bob/.local/bin/redit" exited with status 1` and installed nothing. `SUDO_EDITOR=redit sudoedit` passed its copy as the base name with eight random characters before the extension, such as `rd37-sudoedit0jp3LJJQ.txt`, and installed the edit. `sudo EDITOR=redit visudo -f FILE` passed `FILE.tmp` and, after a cancel, said `visudo: /root/rd37-sudoers.tmp unchanged`. `systemctl --user edit --force --full`, `sudo systemctl edit --force --full` and `systemctl --user edit` on a drop-in each passed a copy named `.#` and the file's name followed by sixteen hexadecimal digits, such as `.#override.confb6fde99f0ab1fab9`, not the six random characters described above for systemd 255, and after a cancel each said "(editor) failed with exit status 1." and created nothing. The systemd version on the server was not recorded.

## Update 2026-12-20, the copies of sudoedit and systemctl edit

Run on the owner's server, Debian 13 with sudo 1.9.16p2 and systemd 257.13, with a throwaway editor script that printed its arguments and its parent's command line and, after one mistake, exited 1 (RD-3.9). sudoedit gave its copies in `/var/tmp`, in the order of its file arguments, each the real name with eight characters from a to z, A to Z and 0 to 9 inserted before the extension, which is taken from the last dot: `/root/rd39-a.conf` became `rd39-ancsianVy.conf`, `/root/rd39.tar.gz` became `rd39.tarfkicr9UQ.gz`, the dotfile `/root/.rd39rc` became `UO5OxJR1.rd39rc`, and two files named `same.conf` in different folders became `sameihiqXx5Z.conf` and `same7e6lmLXt.conf`, in their order. The editor's parent was the sudoedit process, whose `/proc/PID/cmdline` the user could read, as `sudoedit -n FILE...`; the editor got no `SUDO_` variables. `systemctl edit` gave `+4` and `DIR/.#override.conf` followed by sixteen hexadecimal digits for a drop-in, in the unit's `.d` folder under `~/.config/systemd/user` or `/etc/systemd/system`; `.#UNIT` followed by sixteen digits in the unit folder for `--full`; and several such files without `+4` for several units; its parent was `systemctl ... edit ...`, under sudo too, where the editor got `SUDO_UID` and the rest. systemctl refuses to edit without a terminal. The earlier note of six random characters held for systemd 255, from its source; 257 uses sixteen hexadecimal digits. With an editor that exits 0 and changes nothing, `systemctl edit --full` installs the unchanged copy as an override, which happened once during this research and was undone. Not tested: the copy names of sudo-rs's sudoedit, `sudo -D`, and sudo options written after the files.

## Update 2026-12-21, what the README gives for root's tools (RD-28)

Researched on the Windows 11 PC from the sudoers manual of sudo 1.9.17 and the source and manual of sudo-rs 0.2.13; the behaviour of the original sudo was checked live on Debian 13 on 2026-12-20 (above). This revises three lines of the requirements at the top: the root-owned `/usr/local/bin/redit` named there is what setup does not install, since it installs to `~/.local/bin`, so `env_keep` of the editor variables is safe only for a `VISUAL` and `EDITOR` that name a root-owned copy, and setup's lines name the home folder's.

The answer: the README gives `sudoedit` for files, and for `sudo visudo` and `sudo systemctl edit` a copy of redit that only root can change, `/usr/local/bin/redit`, made once with `sudo install -m 755 ~/.local/bin/redit /usr/local/bin/redit` and named on sudo's command line, `sudo EDITOR=/usr/local/bin/redit visudo` and `sudo EDITOR=/usr/local/bin/redit systemctl edit UNIT`; systemctl reads `SYSTEMD_EDITOR` first, but sudo's `env_reset` leaves none, so `EDITOR` serves both and is one name to remember.

The options considered, each for tools that run their editor as root:

- `Defaults env_keep += "EDITOR VISUAL"` in sudoers, which Ubuntu's sudoers suggests in a comment. It passes on the user's own `EDITOR`, which setup sets to `~/.local/bin/redit`, a file the user owns: any program running as the user could replace it and then run as root at the next `sudo visudo`. It also changes sudoers, which redit's setup never does.
- `sudo -E`, which keeps the whole environment, the editor variables included, with the same problem, and more variables than the tool needs.
- A variable on sudo's command line, as tested live with `sudo EDITOR=redit visudo -f FILE`. sudoers(5) allows it when the rule has `SETENV` or the command matched is `ALL`, which implies `SETENV` ([sudoers(5)](https://www.sudo.ws/docs/man/sudoers.man/)); Debian's and Ubuntu's `%sudo ALL=(ALL:ALL) ALL` is such a rule. Naming the home folder's copy this way has the same problem as `env_keep`, so the README names a root-owned copy.
- The `editor` alternative (`update-alternatives`), from the requirements above, which makes `/usr/bin/editor` redit for every root tool that falls back to it, visudo on Ubuntu and systemctl among them. It needs the same root-owned copy, and it changes the system for every user; it stays a draft (DRAFT-1).

`SUDO_EDITOR` does not help either: `env_reset` removes it under `sudo visudo` as it removes `EDITOR`, and systemctl does not read it.

sudo-rs 0.2.13, the default `visudo` on Ubuntu 26.04, chooses as the original does: `select_editor` in `src/sudoers/mod.rs` tries `SUDO_EDITOR`, `VISUAL` and `EDITOR` in that order, takes any executable one while `env_editor` is on, which its manual gives as the default, and otherwise only one in the `editor` list, falling back to the first entry of that list that exists; it splits the value on single spaces with no quoting ([sudo-rs src/sudoers/mod.rs](https://github.com/trifectatechfoundation/sudo-rs/blob/v0.2.13/src/sudoers/mod.rs)). Its manual says `ALL` implies `SETENV` and that variables set on the command line then skip `env_keep` and `env_check` ([sudo-rs sudoers.5.md](https://github.com/trifectatechfoundation/sudo-rs/blob/v0.2.13/docs/man/sudoers.5.md)), and `distribute_tags` gives `ALL` an implicit `SETENV` in the source; the code path that applies a command-line variable under `SETENV` was not followed to its end, so `sudo EDITOR=... visudo` under sudo-rs is unverified.

`sudoedit` needs none of this: it runs the editor as the user, on copies, and gets the user's environment, so setup's `VISUAL` and `EDITOR` reach it (tested, above).

Not tested: sudo-rs, Ubuntu 26.04's default, with a variable on its command line (read, above, not run). `sudo EDITOR=... systemctl edit` was not run; the live check above used systemctl with the variable set for root, and systemctl reads `EDITOR` after `SYSTEMD_EDITOR` (above). Whether `/usr/local/bin` is writable by the `staff` group on a current Debian is answered in the Update of 2026-12-22 on `/usr/local` below. Nothing was run with the root-owned copy; it is the same program as the home folder's.

## Update 2026-12-22, install over a link (RD-38)

Checked in WSL Ubuntu 24.04 with GNU coreutils install 9.4, as a normal user on scratch files: `install -m 755 SRC DEST` where DEST is a link replaces the link with a regular file of mode 0755 and does not write through it, in each case tried: DEST a link to SRC on another file system (SRC on /dev/shm, DEST under /tmp), DEST a link to SRC on the same file system, and DEST a link to a third file, which kept its content. So the command setup and doctor give for a /usr/local/bin/redit that is a link, `sudo install -m 755 ~/.local/bin/redit /usr/local/bin/redit`, leaves a copy only root can change. Not tested: busybox install (Alpine), and coreutils 9.7 on Debian 13, the owner's server, though the behaviour has been the same for years.

## Update 2026-12-22, who may write /usr/local (RD-43)

Read on the Windows 11 PC from Debian Policy 4.7.4.1 and base-files' changelog and source; not checked on a running server.

The answer: on Debian, `/usr/local` and the folders packages make in it are `0755 root:root`, unless `/etc/staff-group-for-usr-local` exists, when they are `2775 root:staff` ([Debian Policy 9.1.2](https://www.debian.org/doc/debian-policy/ch-opersys.html)). base-files 2.0.3 (1998) made them `2775 root:staff`; 6.10 (2012) began the move away by creating that file on upgrades and new installs; 10.1 (January 2018) stopped creating it on new installs; 14 (August 2025) dropped the file from the package ([changelog 14.2](https://tracker.debian.org/media/packages/b/base-files/changelog-14.2)). base-files 14.2's postinst applies `root:staff` and `2775` to `/usr/local` and its folders only while that file exists ([postinst](https://sources.debian.org/src/base-files/14.2/debian/postinst)). So a Debian installed since 2018 has them root's alone, while one upgraded from before can still let group `staff` write them, and an upgrade puts the group back while the file is there.

What redit does with it: setup and doctor name the first folder on the way to `/usr/local/bin/redit`, from `/usr/local/bin` up to `/`, that someone other than root may write, and give `sudo chown root` and `sudo chmod go-w` for it, with `sudo rm -f /etc/staff-group-for-usr-local` first for a folder under `/usr/local` (RD-43).

Not checked: the trixie 13.8 and bookworm 12.4 postinsts themselves (the 14.2 one was read), Ubuntu's base-files, and the modes on a running Debian 12 or 13.

## Update 2026-12-23, the names of crontab's copies (RD-59)

redit names the copy of `crontab -e` crontab on every system it runs on, when the copy has one of the forms below and crontab started redit. It knows that from the parent's command line: crontab itself, or BusyBox's run as `busybox crontab`, or a shell (sh, dash, bash, ash or ksh) run with `-c` and a command ending in the file, whoever ran it, or a command line it cannot read, as macOS keeps a root crontab's from other users. A file the user names the same way, such as `/tmp/crontab.backup` opened from the user's own shell, keeps its name. The parent is the shell under dash: in WSL Ubuntu 24.04, dash 0.5.12 kept its own process for `dash -c "PROGRAM ARGS"`, while bash 5.2.21 replaced itself with the program (tested), so under cronie on Debian, whose `/bin/sh` is dash, redit's parent is `/bin/sh -c "EDITOR FILE"`, and on RHEL and Fedora, whose `/bin/sh` is bash, it is crontab.

- Debian and Ubuntu (Vixie cron): a file named `crontab` in a folder made with `mkdtemp` from `/tmp/crontab.XXXXXX`, so redit already said crontab (tested, see above).
- cronie (RHEL, Fedora, AlmaLinux, Arch, openSUSE): `/tmp/crontab.XXXXXX` from `mkstemp`, or under `TMPDIR` when crontab is not set-ID, which it is on those systems; the editor runs through `/bin/sh -c` ([cronie 1.7.1 src/crontab.c](https://github.com/cronie-crond/cronie/blob/cronie-1.7.1/src/crontab.c), lines 678 and 791).
- dcron (Slackware and others): `/tmp/crontab.XXXXXX` from `mkstemp`, with `TMPDIR` fixed to `/tmp` at build time, and the editor run through `/bin/sh -c` ([dcron v4.5 crontab.c](https://github.com/dubiousjim/dcron/blob/v4.5/crontab.c), line 164).
- systemd-cron: `$TMPDIR/crontab_XXXXXX`, or `/tmp/crontab_XXXXXX`, from `mkostemp`, and a shell script that ends with `exec ${EDITOR} "$0"`, so crontab is the parent ([systemd-cron v2.3.2 src/bin/crontab.cpp](https://github.com/systemd-cron/systemd-cron/blob/v2.3.2/src/bin/crontab.cpp), lines 324 and 374).
- BusyBox (Alpine): the spool folder's path with a dot and crontab's process number, `/var/spool/cron/crontabs.PID` with the default `CONFIG_FEATURE_CROND_DIR`, which crontab hands to the user with `fchown` before running the editor directly ([BusyBox 1_36_1 miscutils/crontab.c](https://github.com/mirror/busybox/blob/1_36_1/miscutils/crontab.c), line 157). redit takes the form in any folder, as a build may keep its spool elsewhere; with `crontab -c DIR`, which only root may give, it matches only when DIR's name is `crontabs`.
- macOS and FreeBSD: `/tmp/crontab.XXXXXXXXXX` from `mkstemp`, with the editor run directly (docs/research/macos-freebsd-servers.md, RD-58; tested on macOS).

The random letters come from mkstemp's alphabet, the letters and digits of glibc, BSD libc and macOS, and a subset of them in musl. A copy under a `TMPDIR` other than `/tmp` keeps its own name, as do the copies of crontabs not listed, such as fcron's `fcrontab`. A file of these forms that the user opens through `sh -c`, or from a parent whose command line redit cannot read, such as a process of another user on macOS or on a Linux with `hidepid`, is still named crontab; its write is unaffected, and a cut-off write of it is put back by hand rather than with R, as for any caller's copy.

On the owner's Mac (macOS 26.7.3), under `crontab -e` the editor's parent was crontab itself, running as root, and `kern.procargs2` for it, the call redit makes, failed for the user with "invalid argument" while it gave the editor's own arguments, so redit takes the unknown case there; `ps` still shows `crontab -e`, but `/bin/ps` is set-user-ID root on macOS and sees more than redit does (tested, RD-59). The file crontab passed was `/tmp/crontab.` with ten letters or digits.

Tested only on macOS (RD-58, RD-59) and Debian. In WSL Ubuntu 24.04, the packages unpacked without installing would not run as an ordinary user: cronie 1.7.1 said `You (USER) are not allowed to use this program (crontab)`, systemd-cron 2.3.2 could not read `/var/spool/cron/crontabs`, and BusyBox 1.36.1's crontab said `crontab: must be suid to work properly`; they were not run as root. cronie's, dcron's, systemd-cron's and BusyBox's copies are therefore from source only.

## Update 2026-12-23, locks on the editor's copy (RD-62)

Tested in WSL Ubuntu 24.04 (sudo 1.9.15p5's visudo, cron 3.0pl1's crontab, util-linux 2.39.3's flock), as an ordinary user, on scratch files: an editor script ran `flock -n -x FILE true` on each argument and exited 1, so nothing was installed. `visudo -f SCRATCH` gave the editor `SCRATCH.tmp`, which the script could lock at once, and `crontab -e` gave `/tmp/crontab.XXXXXX/crontab`, which it could lock too; `crontab -l` still said there was no crontab afterwards. Neither holds a lock on the copy while the editor runs, so redit's flock on the file it writes never waits on its caller. visudo also passes `--` before the file, which redit already takes as the end of options. Not tested here, and unverified:

- `sudo visudo` on `/etc/sudoers` itself, which needs root and is expected to lock the real sudoers file, not the `.tmp` copy.
- sudoedit, sudo's and sudo-rs's, which need a sudo password in WSL; each gives the editor a copy in a temporary folder, and neither is known here to lock it.
- vipw, expected to lock `/etc/.pwd.lock` (util-linux) or `master.passwd` (BSD) rather than the temporary copy the editor gets.
- `systemctl edit`.

Should one of them lock the copy it gives the editor, redit would wait five seconds and say the file is locked, writing nothing; the owner's manual check of sudoedit with a password would show it.

