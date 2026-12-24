# redit on macOS and FreeBSD servers

Researched on 2026-12-22 from the Windows 11 PC, for RD-52, from golang.org/x/sys v0.51.0 and Go 1.27.5's sources, the XNU and FreeBSD sources and manual pages, and release notes; nothing was run on macOS or FreeBSD.

## The answer

Every Linux-only part of redit has a counterpart on macOS and FreeBSD, through golang.org/x/sys without cgo: the process at the other end of the forwarded socket, its parent, a caller's command line, and dropping typed-ahead keys. Two differ in ways that matter: on macOS a process may read another's command line only when it runs as the same user, so under sudoedit, whose sudo runs as root, redit cannot name the copies by their real files; and the forwarded socket goes under `~/.redit` on both, since neither has `/run/user`. setup's scripts use GNU forms of `stat`, `sha256sum` and `base64` that need portable forms. setup's sudo step for StreamLocalBindUnlink needs systemd, so on both it gives the commands to run by hand. macOS can be tested on GitHub's macOS runners and the owner's Mac; FreeBSD in a FreeBSD virtual machine in CI.

## The other end of the socket

- macOS: `unix.GetsockoptInt(fd, unix.SOL_LOCAL, unix.LOCAL_PEERPID)` (SOL_LOCAL 0, LOCAL_PEERPID 2, since OS X 10.8). XNU gives the peer socket's `last_pid`, copied from the listening socket at connect, so the last process that used the listener, which for sshd should be the per-connection process running as the user, as on Linux; unconfirmed on a Mac. `LOCAL_PEERCRED` on macOS carries no PID. ([XNU uipc_usrreq.c and uipc_socket2.c](https://github.com/apple-oss-distributions/xnu))
- FreeBSD: `unix.GetsockoptXucred(fd, unix.SOL_LOCAL, unix.LOCAL_PEERCRED)` gives the listener's credentials as at listen ([unix(4), 14.3](https://man.freebsd.org/cgi/man.cgi?query=unix&sektion=4&manpath=FreeBSD+14.3-RELEASE)); `cr_pid` shares a union with a pointer, which x/sys exposes only as a blank field, so it is read at the end of the struct, offset 80 on amd64 and arm64. The PID came with [r348419](https://reviews.freebsd.org/rS348419) (2019) and is in every supported release; 32-bit builds misplace it ([bug 294833](https://bugs.freebsd.org/bugzilla/show_bug.cgi?id=294833)), so only 64-bit builds are made.
- On both, the post-authentication sshd process running as the user binds the forwarded socket and is the login shell's parent, so the ancestor check carries over; unconfirmed on both.

## Parent and command line

- Parent: macOS `unix.SysctlKinfoProc("kern.proc.pid", pid)` and `Eproc.Ppid`; FreeBSD has no such helper in x/sys, so `unix.SysctlRaw("kern.proc.pid", pid)`, checking the first int32 (`ki_structsize`) against the length, with `ki_ppid` the int32 at byte 76 on 64-bit (sys/sys/user.h, releng/14.3).
- Command line: macOS `unix.SysctlRaw("kern.procargs2", pid)`, an int32 count, the program's path and padding, then the arguments; XNU refuses it unless the caller runs as the same user as the target or as root, so sudo's command line is out of reach of redit run by sudoedit (kern_sysctl.c). FreeBSD `unix.SysctlRaw("kern.proc.args", pid)`, NUL-separated as Linux's `/proc/PID/cmdline`, readable with the default `security.bsd.see_other_uids=1`.

## Access and typed-ahead keys

- `unix.Access` and `unix.Faccessat` with `AT_EACCESS` exist on both; no change is needed.
- Typed-ahead keys: `unix.IoctlSetPointerInt(fd, unix.TIOCFLUSH, 1)`, 1 being FREAD from sys/fcntl.h, which x/sys does not define; there is no TCFLSH on either.

## The socket's folder and sshd

Neither has `/run/user/UID`: macOS's per-user temporary folder lies under `/var/folders` and is not known in advance, and FreeBSD's pam_xdg folder is named by user name, not set for ssh logins ([bug 289679](https://bugs.freebsd.org/bugzilla/show_bug.cgi?id=289679)) and removed at logout on 15. redit's existing fallback, `~/.redit`, works on both, within the 103-byte path limit. sshd's defaults there are those of [sshd_config(5)](https://man.openbsd.org/sshd_config), with `StreamLocalBindUnlink no`. Versions: macOS 15, OpenSSH 9.8, macOS 26.3, 10.0p1 (reported); FreeBSD 14.0, 9.5p1, 14.3, 9.9p2, 14.4, 10.0p2 (release notes). macOS reads `/etc/ssh/sshd_config.d/*` and starts sshd per connection through launchd; FreeBSD's base sshd_config has no Include line; neither runs sshd under systemd.

## setup's tools

- `stat -c %a` and `-c %u` are GNU only; BSD has `stat -f %Lp` and `-f %u`. The POSIX `find FILE -prune -user 0 ! -perm -020 ! -perm -002` works everywhere.
- `sha256sum`: FreeBSD 14 has it ([14.0 release notes](https://www.freebsd.org/releases/14.0R/relnotes/)); macOS 14 lists it in md5(1), and every macOS has `shasum -a 256`. Reading the file on standard input and keeping the first field works with each.
- `base64 -d`: FreeBSD 14 added base64(1); macOS has always taken `-D`, and 15 also `-d`.
- `uname -m`: `x86_64` or `aarch64` on Linux, `x86_64` or `arm64` on macOS, `amd64` or `arm64` on FreeBSD; `uname -s` gives Darwin or FreeBSD.
- `wc -c` pads its number on BSD; arithmetic expansion strips it. BSD `sync` takes no file.
- `mktemp -d`, `id -u`, `id -un`, `tr`, `cut` and `command -v` behave alike.

## The user database

Go 1.27.5 on darwin calls libSystem's getpw* without cgo, through Directory Services, which macOS needs since its `/etc/passwd` holds only system accounts; `osusergo` must stay off there. FreeBSD without cgo reads `/etc/passwd`, missing NIS and LDAP users, as on Linux.

## Testing

GitHub's macOS runners have `/usr/sbin/sshd`, and sshd 9.8 and later needs Apple's `sshd-session` at its built-in path; an unprivileged sshd as in the Linux end-to-end tests works there (see the Update for RD-57). FreeBSD: [vmactions/freebsd-vm](https://github.com/vmactions/freebsd-vm) v1.6.1 runs FreeBSD 13.2 to 15.2 in a VM on ubuntu-latest, x86_64 and aarch64; boot time not stated.

## Not confirmed

LOCAL_PEERPID naming the right sshd process on macOS, which answers only while the other end is connected (XNU's uipc_ctloutput gives ENOTCONN otherwise), unlike Linux and FreeBSD; FreeBSD with `security.bsd.see_other_uids=0`, where kern.proc.pid and kern.proc.args fail for root's sudo, so under sudoedit the ancestor check fails and the copies keep sudoedit's names; launchd's per-connection sshd; `sha256sum` on macOS 13; `-d` with older macOS base64; FreeBSD 13's `b64decode`; the FreeBSD VM's time; `KINFO_PROC_SIZE`, which redit takes as 1088 on 64-bit and checks; FreeBSD's `crontab -e` under redit, read from its source only (RD-58).

## Update 2026-12-23, pseudo-terminals in the tests (RD-54)

redit's prompt and session tests drive it through a pseudo-terminal, which Go's standard library cannot open, and the repo uses no cgo. Each system opens one with its own calls, from x/sys/unix: Linux opens `/dev/ptmx`, unlocks the slave with `TIOCSPTLCK` and names it `/dev/pts/N` from `TIOCGPTN`; macOS opens `/dev/ptmx`, grants and unlocks the slave with `TIOCPTYGRANT` and `TIOCPTYUNLK`, and asks its name with `TIOCPTYGNAME`, which fills a 128-byte buffer and so goes through a direct `ioctl` trap, since x/sys keeps its pointer form unexported; FreeBSD calls `posix_openpt` with `O_CLOEXEC`, makes the master non-blocking so closing it ends a waiting read, and names the slave from `TIOCGPTN` as Linux does. Terminal settings are read with `TCGETS` on Linux and `TIOCGETA` on the BSDs. Two things differ in what the tests see: macOS allows a socket's path only 103 bytes, so the session tests make their socket folders under `/tmp`; and `/var` there is a link to `/private/var`, so a test that compares the place a link leads to resolves its temporary folder first. With these, the tests of `TIOCFLUSH` with `FREAD` (`discardInput`) and of the restore question and of new files run on all three systems. The FreeBSD job runs as root in its virtual machine, so the tests that need a user without permission skip there.

## Update 2026-12-23, a live edit on a macOS server (RD-52.3)

On the owner's Mac (macOS 26, Apple Silicon, Apple's OpenSSH 10.5p1 with LibreSSL 3.3.6), with the Mac as both ends through `ssh localhost`, `redit-local setup localhost` installed redit for arm64, the key, and the RemoteForward block with the socket under `~/.redit`, and said "Skipped:" with the drop-in lines for StreamLocalBindUnlink, since it offers that change only on Linux; `redit-local doctor localhost` then said the change is not there and that setup says how to add it. An edit applied and one cancelled worked as on Linux, and the Opened line named no computer, so redit proved through `LOCAL_PEERPID` that the socket was its own connection's. A second connection with the first one's socket still there failed its forward, as without StreamLocalBindUnlink on Linux, and redit removed the stale socket and said to reconnect, which then worked. In the fallback, macOS's `nano` is a link to UW PICO 5.09; like nano, it writes `FILE.save` beside the file when the connection drops while its buffer is changed, so a dropped fallback leaves that file. Not tested there: sudoedit, and `redit-local ssh` to the Mac.

## Update 2026-12-23, permission tests on FreeBSD (RD-55)

Since RD-55 the FreeBSD job runs the tests as an ordinary user, `tester`, so the tests that need a permission refused, which skip as root, run there too; the earlier Update's sentence about the job running as root no longer holds. They passed on FreeBSD 14.3 on the first run.


## Update 2026-12-23, the end-to-end tests on macOS (RD-57)

The end-to-end tests, which run an unprivileged sshd on 127.0.0.1 and edit through it, now run on macOS too, and passed on the owner's Mac (macOS 26.7.3, Apple Silicon) against Apple's `/usr/sbin/sshd`, run as the user with its own host key and config and `UsePAM no`, as on Linux. Two things had to change for macOS. First, the client's master socket, sshd's folder and the server's home, which holds the forwarded sockets, are made under `/tmp` by `testutil.SocketDir`, since macOS allows a socket's path only 103 bytes and `t.TempDir()`'s paths there are longer; setup itself refused the longer path with its "longer than a socket's path may be" problem. Second, macOS's `crontab -e` edits a copy named `/tmp/crontab.XXXXXXXXXX`, where Debian's edits `crontab` in a folder of its own, so redit's lines name the copy `crontab.` followed by ten random characters there; the test matches the start of the name, and giving that copy its plain name is a draft of its own.

The test runs `crontab -e` as the user and cancels, which is safe on macOS for the same reason as on Debian. Apple's crontab, set-user-ID root (`-rwsr-xr-x root wheel /usr/bin/crontab` on that Mac), copies the user's crontab to `/tmp/crontab.XXXXXXXXXX`, and when the editor exits with a failure it warns that the editor "exited with status 1", removes the copy and exits without installing anything ([cron-52, crontab/crontab.c](https://github.com/apple-oss-distributions/cron/blob/cron-52/crontab/crontab.c), the check of `WEXITSTATUS(waiter)` that jumps to `fatal`). On the Mac, `crontab -l` said "no crontab" before and after the runs, and no `/tmp/crontab.*` file was left. `visudo -f` on a scratch file and `git commit` worked there as on Linux, as the user without root. They also passed on GitHub's macOS runner, against its `/usr/sbin/sshd` run as the runner's user, with `REDIT_TEST_SSHD` set so that a skip would have failed the job (run 51422436013), which settles the unprivileged sshd there that this document listed as not confirmed.

## Update 2026-12-23, crontab's copy named crontab (RD-58)

FreeBSD 14.3's crontab, like Apple's, copies the user's crontab to `/tmp/crontab.XXXXXXXXXX`, then forks, sets the child's user back to the real one, changes to `/tmp` and runs the editor directly with `execlp`, so redit's parent is crontab itself ([crontab.c, releng/14.3](https://github.com/freebsd/freebsd-src/blob/releng/14.3/usr.sbin/cron/crontab/crontab.c), lines 329 and 394 to 400); a failed editor makes it remove the copy and install nothing, as on macOS. crontab still runs as root in the parent, and macOS gives `kern.procargs2` only for a process of the same user, so redit cannot read crontab's command line there. redit therefore names a file `/tmp/crontab.` followed by exactly ten letters or digits crontab, whatever its parent, as no other program makes files of that name, and the end-to-end test pins the same Opened and Cancelled lines for crontab on Linux and macOS again; it passed on the owner's Mac, where `crontab -l` said "no crontab" before and after. FreeBSD's crontab under redit was read from source only: the FreeBSD CI job runs no end-to-end test.

## Update 2026-12-23, crontab's copy and redit's parent (RD-59)

The RD-58 Update's rule, a file of crontab's form named crontab whatever its parent, no longer holds: since RD-59 the name also depends on the parent's command line, which must be crontab's, a shell's run with `-c` and the file, or unreadable, as it is for macOS's root crontab, so a file of that form opened from the user's own shell keeps its name. docs/research/editor-callers.md, "Update 2026-12-23, the names of crontab's copies", has the rule and the test on the owner's Mac.

## Update 2026-12-24, a forward that found no helper (RD-66)

GitHub's macOS runner (CI run 51490313835, macos-latest) showed the end-to-end test's fallback step, with no helper running, fail once: sshd's forward found nothing on the helper's port ("channel 2: open failed: connect failed: Connection refused") and closed the socket redit had connected to, and redit's first write failed with ENOTCONN, "socket is not connected", where Linux, and macOS when the write comes first, give EPIPE, a reset or a closed read. Which comes first is a race. redit now counts ENOTCONN as a socket that led nowhere too, so it falls back as on Linux. Not reproduced on demand here.

