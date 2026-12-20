# Where setup sets EDITOR and VISUAL on a server

Researched on 2026-12-19 for RD-7, on the Windows 11 development PC and in WSL Ubuntu 24.04.4 (bash 5.2.21-2ubuntu4, OpenSSH 9.6p1 from the end-to-end tests' unpacked sshd). Sources are the shells' own manuals and source, distribution packaging, and the installers named below; what was tested here is marked.

## Answer

- For each login shell, setup writes its block into the file that shell reads at an SSH login:
  - bash: the first of `~/.bash_profile`, `~/.bash_login` and `~/.profile` that exists, and `~/.profile` when none does.
  - zsh: `~/.zshenv`, which zsh reads on every start, `ssh HOST cmd` included.
  - sh, dash, busybox ash, ksh and mksh: `~/.profile`.
  - fish: a file of its own, `~/.config/fish/conf.d/redit.fish`, with `set -gx`.
  - Any other shell, such as tcsh: setup does not offer it, and says how to set the variables by hand.
- The block sets both `VISUAL` and `EDITOR` to the absolute path of the installed redit, written without quotes. That path must consist of plain characters, with no spaces; otherwise setup does not offer the change, because sudoedit, sudo-rs and systemctl split the value at spaces (`docs/research/editor-callers.md`, "Commands with arguments and paths with spaces").
- The block is marked by begin and end comment lines and replaced where it is on a later run, as `conda init` does. Other installers only append a line once (rustup, nvm, SDKMAN), and cannot change it later.
- With bash, `ssh HOST cmd` does not get the variables. bash reads only `~/.bashrc` there, and Debian's and Ubuntu's `~/.bashrc` returns at once for a shell that is not interactive. An SSH login, where git, crontab and sudoedit are normally run, gets them. Writing above that guard in `~/.bashrc` would change the start of a file the user arranges, which setup does not do.

## bash

The bash manual: "When Bash is invoked as an interactive login shell, or as a non-interactive shell with the --login option, it first reads and executes commands from the file /etc/profile, if that file exists. After reading that file, it looks for ~/.bash_profile, ~/.bash_login, and ~/.profile, in that order, and reads and executes commands from the first one that exists and is readable." ([bashref.texi](https://cgit.git.savannah.gnu.org/cgit/bash.git/plain/doc/bashref.texi), [bash(1)](https://man7.org/linux/man-pages/man1/bash.1.html)). An SSH login is a login shell: sshd starts the shell with a `-` before its name ([session.c](https://raw.githubusercontent.com/openssh/openssh-portable/master/session.c)).

Tested in WSL with a temporary HOME: a login shell (`bash -l`) read `.bash_profile` when it existed, else `.bash_login`, else `.profile`, and never `.bashrc` directly.

For `ssh HOST cmd`, bash reads `~/.bashrc` when its standard input is a network connection, or, in builds with `SSH_SOURCE_BASHRC`, when `SSH_CLIENT` is set ([shell.c](https://cgit.git.savannah.gnu.org/cgit/bash.git/plain/shell.c)). Debian enables `SSH_SOURCE_BASHRC` ([deb-bash-config.diff](https://sources.debian.org/src/bash/5.2.37-2/debian/patches/deb-bash-config.diff)), as do Fedora and CentOS Stream ([bash.spec, Patch107](https://src.fedoraproject.org/rpms/bash/raw/rawhide/f/bash.spec)); Arch does not ([PKGBUILD](https://gitlab.archlinux.org/archlinux/packaging/packages/bash/-/raw/main/PKGBUILD)).

Tested through the end-to-end tests' sshd in WSL, with `.profile` and `.bashrc` that each recorded being read: `ssh HOST cmd` and `ssh -tt HOST cmd` read `.bashrc` only, and an interactive login read `.profile` only.

Default files:

- Debian and Ubuntu put `.profile`, `.bashrc` and `.bash_logout` in `/etc/skel`, and no `.bash_profile`. `.profile` reads `.bashrc` when the shell is bash, and `.bashrc` starts with `case $- in *i*) ;; *) return;; esac`, which ends it for a shell that is not interactive ([skel.bashrc](https://sources.debian.org/src/bash/5.2.37-2/debian/skel.bashrc); tested: Ubuntu 24.04's `/etc/skel` holds these three files with that text).
- Fedora and CentOS Stream put `.bash_profile`, which reads `.bashrc`, and `.bashrc` without that guard ([dot-bash_profile](https://src.fedoraproject.org/rpms/bash/raw/rawhide/f/dot-bash_profile), [dot-bashrc](https://src.fedoraproject.org/rpms/bash/raw/rawhide/f/dot-bashrc)).

## zsh

The zsh manual: commands are read from `/etc/zshenv`, then `$ZDOTDIR/.zshenv`; for a login shell from `/etc/zprofile` and `.zprofile`; for an interactive shell from `/etc/zshrc` and `.zshrc`; and for a login shell last from `.zlogin` ([Files](https://zsh.sourceforge.io/Doc/Release/Files.html)). `ZDOTDIR` defaults to `HOME`. The zsh introduction: "`.zshenv' is sourced on all invocations of the shell, unless the -f option is set. It should contain commands to set the command search path, plus other important environment variables." ([intro](https://zsh.sourceforge.io/Intro/intro_3.html)). rustup writes its line to `.zshenv` for the same reason ([shell.rs](https://github.com/rust-lang/rustup/blob/master/src/cli/self_update/shell.rs)). zsh was not installed in WSL, so this was not tested here.

## sh, dash, ash, ksh and mksh

dash: "A login shell first reads commands from the files /etc/profile and .profile if they exist." ([dash(1)](https://man7.org/linux/man-pages/man1/dash.1.html)). busybox ash, Alpine's `/bin/sh` and the default shell of users that busybox `adduser` creates, reads `/etc/profile` and `$HOME/.profile` for a login shell ([ash.c](https://raw.githubusercontent.com/mirror/busybox/master/shell/ash.c), [adduser.c](https://raw.githubusercontent.com/mirror/busybox/master/loginutils/adduser.c)). OpenBSD ksh and mksh read `/etc/profile` and `$HOME/.profile` for a login shell ([ksh](https://man.openbsd.org/ksh), [mksh(1)](https://manpages.debian.org/trixie/mksh/mksh.1.en.html)). None of them reads a file for `ssh HOST cmd`.

## fish

fish reads every `*.fish` file in `~/.config/fish/conf.d/`, then `~/.config/fish/config.fish`, on the start of every shell, interactive or not ([configuration files](https://fishshell.com/docs/current/language.html)), and does not read `~/.profile`. A file of setup's own there, `redit.fish`, keeps the user's `config.fish` untouched; rustup does the same with `conf.d/rustup.fish`. setup writes its usual markers into it, so the same code finds and replaces its lines.

## What installers do

- rustup appends `. "$HOME/.cargo/env"` to `~/.profile`, creating it, to each of `.bash_profile`, `.bash_login` and `.bashrc` that exists, and to `.zshenv`; it skips a file that already contains the line ([unix.rs](https://github.com/rust-lang/rustup/blob/master/src/cli/self_update/unix.rs)).
- nvm appends to the first existing of `.bashrc`, `.bash_profile` and `.bash_login` (or `.zshrc`, `.zprofile`), never creates one, and skips a file that holds the line outside a comment ([install.sh](https://raw.githubusercontent.com/nvm-sh/nvm/master/install.sh)).
- SDKMAN appends to `.bashrc` (and `.zshrc`) unless `sdkman-init.sh` is already in it.
- `conda init` keeps a block between `# >>> conda initialize >>>` and `# <<< conda initialize <<<`, with a line saying the contents are managed by conda, replaces the block where it is, appends it after a blank line when absent, and writes only when the content changed ([initialize.py](https://github.com/conda/conda/blob/main/conda/core/initialize.py)).
- None of them writes through a new file and a rename, or keeps a copy of the old content.

nvm, SDKMAN and conda write at the end of `.bashrc`, so on Debian and Ubuntu their lines apply only to interactive shells, behind the guard.

## Not tested

- zsh, fish, ksh93 and mksh were not installed in WSL; their behaviour is from their manuals.
- Fedora, CentOS Stream, RHEL, Arch and Alpine were not run; their files are from packaging sources.
- Whether Alpine's `/etc/skel` holds a `.profile` was not found.
- A user whose login shell sources a file that resets `VISUAL` or `EDITOR` after setup's block would override it; setup cannot see that.
- A startup file that ends early, with `exec zsh` or `return` before its end, as some users do where `chsh` is not allowed, never reaches setup's block at the end.
- zsh with `ZDOTDIR` set reads `$ZDOTDIR/.zshenv`, and fish with `XDG_CONFIG_HOME` set reads its config there; setup writes `~/.zshenv` and `~/.config/fish`.
