# Forwarding a Unix socket over SSH for redit

Researched 2026-12-18 on the owner's Windows 11 PC. Clients run here: Git for Windows OpenSSH_10.3p1 (`/usr/bin/ssh`), Windows OpenSSH_for_Windows_9.5p2 (`C:/Windows/System32/OpenSSH/ssh.exe`), and Ubuntu 24.04's OpenSSH_9.6p1 client inside WSL. Server behaviour was read from upstream OpenSSH, whose latest release is 10.6p2 (2026-11-05), and from the openssh-portable master branch as of 2026-12-18. No server was contacted and no SSH configuration was changed.

## Answer

- The channel works as planned. `ssh -R /remote/path.sock:localhost:PORT host` and `RemoteForward /remote/path.sock localhost:PORT` make the server's sshd create a Unix socket. Each connection to it reaches a TCP port on the user's machine. Client and server have both supported this since OpenSSH 6.7 (2014). Every supported distribution leaves it on by default, Alpine included.
- The socket is created with mode 0600, owned by the remote user. On Linux this blocks other non-root users, which is the weakness of rmate's TCP port 52698. Root can still connect.
- The big trap: no released sshd, up to and including 10.6p2, deletes the socket file when the connection ends. The server's default is `StreamLocalBindUnlink no`, so the next connection that asks for the same path fails to bind. The client prints `Warning: remote port forwarding failed for listen path ...` and logs in anyway, without the forward. Upstream fixed the cleanup on 2026-11-27, but no release contains the fix yet. The client cannot ask the server to replace the old file. Only the server's `StreamLocalBindUnlink yes` does that, or a path that is new for every connection.
- Percent tokens in the path are expanded on the client, from local values. `%d`, `%u` and `%i` are the local home, local user name and local user ID. `%r` is the remote user name. `~` is not expanded, and a relative path is relative to `/` on the server. The config must therefore hold an absolute remote path, such as `/run/user/1000/...` or `/home/dan/.redit/...`. `redit setup` should look up the remote user ID or home directory once and write it into the config.
- The ssh config has no per-connection token. `%C` is a hash of local host, remote host, port, remote user and ProxyJump, so it is the same for every connection from one machine to one account. On the server, the most reliable way to find this session's socket is to ask the kernel who listens on it. `SO_PEERCRED` gives the PID of the sshd process that owns the socket, and redit checks that this PID is one of its own ancestors. This needs no environment variables, so it survives `sudo -i`.
- Windows: Win32-OpenSSH and Git for Windows' OpenSSH can forward a remote Unix socket to a local TCP port (user reports, not tested here). Win32-OpenSSH cannot connect to a local Unix socket, so the local side must be TCP. PuTTY cannot forward Unix sockets at all. Neither Windows OpenSSH supports ControlMaster.

Recommended design for redit's channel:

1. The local helper listens on TCP `127.0.0.1` at one fixed port that redit chooses. TCP rather than a local Unix socket, because Win32-OpenSSH, the default client on Windows 11, cannot connect to Unix sockets on Windows.
2. `redit setup HOST`, run on the local machine, writes one `Host` block per server. It contains `RemoteForward /run/user/UID/redit-%C.sock localhost:PORT` when the server has a systemd runtime directory, and `RemoteForward /home/USER/.redit/%C.sock localhost:PORT` otherwise (Alpine, other systems without systemd), with the directory created at mode 0700. `%C` keeps the name identical between Git Bash's ssh and Windows' ssh (tested). It also gives laptop and desktop different names, and keeps the path short. `ExitOnForwardFailure` stays `no`, so a failed forward never blocks a login.
3. Where the owner has root on the server, setup offers a `Match User` block with `StreamLocalBindUnlink yes`. That removes the stale-file problem, and the newest connection always owns the path. Without it, `/run/user/UID` is the better location, because systemd deletes it when the user's last session ends.
4. On the server, `redit` finds sockets by scanning its socket directory, the `REDIT_SOCKET` override and `/proc/net/unix`. It accepts only sockets owned by the right user. It prefers the one whose listening sshd is its own ancestor, and falls back to any live one that passes the handshake. It deletes files that refuse connections, because those are stale.
5. A mutual handshake with a shared secret comes before any file content is sent. This matters in both directions. Another process on the local machine could have taken the helper's TCP port. Root, or the user's own processes on the server, can connect to the socket.
6. An optional local launcher, `redit ssh HOST`, is the fallback for servers where the owner cannot change sshd. It passes a random per-connection socket name with `-R` and the same name in `LC_REDIT`. Two connections then never collide, and stale files never block anything.

## Update 2026-12-19: what an SSH config line may hold

Tested on the same PC for RD-2.5.2 with `ssh -G -F FILE HOST`, which prints the resolved settings without connecting, against throwaway configs in the scratch folder, on all three clients: Git for Windows' OpenSSH_10.3p1, Windows' OpenSSH_for_Windows_9.5p2 and WSL's OpenSSH_9.6p1. Nothing connected and no real SSH config was read or changed.

- One bad `RemoteForward` line breaks the whole config, for every host, even inside a `Host` block for another host: a single quote in the path gives "invalid quotes", and a colon gives "Bad forwarding specification"; ssh then stops with "terminating, 1 bad configuration options". So a server's home folder must never reach the config unchecked. setup refuses a socket path holding a quote, a backslash, a colon, a `#`, a `$`, a control character or bytes that are not UTF-8.
- A raw `%` in the path fails at connection time ("unknown key %o"); `%%` is read as one `%`. setup writes `%` as `%%`.
- A path with a space works when the whole path is in double quotes, on all three clients.
- A byte order mark at the start of the config makes the Git for Windows and WSL clients refuse it ("Bad configuration option: \357\273\277host"); the Windows client accepts it. setup refuses to add to such a config, and to one holding NUL bytes, as UTF-16 does.
- `Host` patterns match the name exactly as typed, case included: `Host Web1` matches `ssh Web1` but not `ssh web1`, and `Host web1` does not match `ssh WEB1`. setup writes the host as the user typed it.

- A `$` in the path is expanded as `${VAR}` from the client's environment: one that is not set gives "env var ... has no value" and "Bad forwarding specification" on all three clients, breaking every connection; `${HOME}` became the client's home on Git for Windows and was refused by Windows' client. setup refuses a `$`.
- The clients themselves refuse a socket path as long as their own system's limit: 108 bytes is "Bad forwarding specification" on all three, and 103 and 104 bytes are accepted. macOS's limit is 104 bytes (sun_path), which could not be tested here. A Linux server only logs a warning for a path over 107 bytes and the forward is missing. setup therefore writes at most 103 bytes, counting each `%%` as written.
- `ssh ssh://web1` is read as an address and matched against `Host web1`, so a `Host ssh://web1` line never matches; setup refuses a `/` in the host.

Not tested: a macOS client's limit, and the server's warning for a long path, which needs a server.

## How this was researched

Tested here:

- `ssh -G` with throwaway config files in the scratch folder, using both Windows clients and the WSL Ubuntu 9.6p1 client. This prints the resolved configuration, including expanded `RemoteForward` paths, without connecting.
- No sshd is installed on this machine or in WSL, so no forwarding was tested end to end.

Read for this document:

- The upstream manual pages [ssh(1)](https://github.com/openssh/openssh-portable/blob/master/ssh.1), [ssh_config(5)](https://github.com/openssh/openssh-portable/blob/master/ssh_config.5) and [sshd_config(5)](https://github.com/openssh/openssh-portable/blob/master/sshd_config.5), the [release notes](https://www.openssh.com/releasenotes.html) and the [PROTOCOL](https://github.com/openssh/openssh-portable/blob/master/PROTOCOL) file.
- The source files [serverloop.c](https://github.com/openssh/openssh-portable/blob/master/serverloop.c), [channels.c](https://github.com/openssh/openssh-portable/blob/master/channels.c), [misc.c](https://github.com/openssh/openssh-portable/blob/master/misc.c), [ssh.c](https://github.com/openssh/openssh-portable/blob/master/ssh.c), [readconf.c](https://github.com/openssh/openssh-portable/blob/master/readconf.c), [mux.c](https://github.com/openssh/openssh-portable/blob/master/mux.c), [session.c](https://github.com/openssh/openssh-portable/blob/master/session.c) and [sshd-session.c](https://github.com/openssh/openssh-portable/blob/master/sshd-session.c).
- Two research agents read the distribution packaging and the Windows, macOS and PuTTY sources. Their findings are cited below as they reported them.

## Forwarding syntax

ssh(1) lists these forms of `-R`, among others: `-R remote_socket:host:hostport` and `-R remote_socket:local_socket` ([ssh.1](https://github.com/openssh/openssh-portable/blob/master/ssh.1)). For redit the command line is:

```
ssh -R /run/user/1000/redit.sock:localhost:52700 server.example
```

The ssh_config form takes two arguments, the listen side and the target:

```
Host server.example
  RemoteForward /run/user/1000/redit.sock localhost:52700
```

ssh_config(5) says: "If either argument contains a '/' in it, that argument will be interpreted as a Unix-domain socket (on the corresponding host) rather than a TCP port." The target can also be a local socket path: `RemoteForward /tmp/remote.sock /home/dan/.redit/local.sock` ([ssh_config.5](https://github.com/openssh/openssh-portable/blob/master/ssh_config.5)).

On the wire, the client sends a `streamlocal-forward@openssh.com` global request. It carries only the socket path, with no mode, owner or unlink flag ([PROTOCOL, section 2.4](https://github.com/openssh/openssh-portable/blob/master/PROTOCOL)). So socket permissions and stale-file handling are decided entirely by the server's configuration.

Tested here with `ssh -F FILE -G t1` on both Windows clients. Both accepted `RemoteForward /run/user/1000/redit-%C.sock localhost:4321` and a Unix-to-Unix form. Both rejected a Windows drive path as the local target. `ssh -R '/tmp/w.sock:C:/Users/USER/z.sock' -G host` gave `Bad remote forwarding specification`, because the colon after the drive letter is read as a host:port separator. The same happens when `${USERPROFILE}` or `${HOME}` expands to a path with a drive letter. readconf.c expands `${...}` in the whole specification before splitting it at colons (`parse_forward` in [readconf.c](https://github.com/openssh/openssh-portable/blob/master/readconf.c)). `%d` is expanded later, so `%d/x.sock` passed the parser. A local Unix socket target is not usable from Win32-OpenSSH anyway; see the Windows section.

## Versions and server settings

Release history, from the [release notes](https://www.openssh.com/releasenotes.html):

- 6.7 (2014-10-06) added Unix domain socket forwarding to ssh and sshd: "A remote TCP port may be forwarded to a local Unix domain socket and vice versa or both ends may be a Unix domain socket."
- 7.4 (2016-12-19) added `DisableForwarding`. It also refused Unix socket forwarding when privilege separation is disabled, because the sockets would otherwise be created as root.
- 8.3 (2020-05-27) added percent tokens to `LocalForward` and `RemoteForward` Unix socket paths (bz#3014).
- 8.4 (2020-09-27) added `${ENV}` expansion to the same paths (bz#3140).
- 9.6 (2023-12-18) added `%j`.
- 10.0 (2025-04-09) added token and environment expansion to `SetEnv`. It also fixed `DisableForwarding`, which had failed to disable X11 and agent forwarding.
- 10.6 (2026-10-06) disables StreamLocal forwarding on the few platforms where the post-authentication process keeps root: QNX 6, SCO OpenServer 5 and builds with `--disable-fd-passing`. Linux, macOS and the BSDs are not affected.

Every server redit is likely to meet has a new enough sshd. The oldest found by the distribution agent is RHEL 9.0 to 9.7, with 8.7p1.

The server settings that matter, from [sshd_config.5](https://github.com/openssh/openssh-portable/blob/master/sshd_config.5):

- `AllowStreamLocalForwarding`: "Specifies whether StreamLocal (Unix-domain socket) forwarding is permitted." The default is `yes`. It also accepts `all`, `no`, `local` and `remote`, and is separate from `AllowTcpForwarding`.
- `StreamLocalBindMask`: "The default value is 0177, which creates a Unix-domain socket file that is readable and writable only by the owner." The resulting mode is 0600. The page adds: "Note that not all operating systems honor the file mode on Unix-domain socket files."
- `StreamLocalBindUnlink`: "If the socket file already exists and StreamLocalBindUnlink is not enabled, sshd will be unable to forward the port to the Unix-domain socket file." The default is `no`.
- `DisableForwarding`: "Disables all forwarding features, including X11, ssh-agent(1), TCP and StreamLocal."
- `AllowStreamLocalForwarding`, `StreamLocalBindUnlink`, `StreamLocalBindMask` and `DisableForwarding` are all allowed inside `Match` blocks. A per-user setting is therefore possible:

```
Match User dan
  StreamLocalBindUnlink yes
```

Two more server-side switches block the forward, read from `server_input_global_request` in [serverloop.c](https://github.com/openssh/openssh-portable/blob/master/serverloop.c). The request is refused when `AllowStreamLocalForwarding` excludes remote forwarding, when `DisableForwarding` is set, or when the authorized_keys entry forbids port forwarding (`no-port-forwarding` or `restrict`). In each case the server sends the debug message "Server has disabled streamlocal forwarding.", which the client shows only with `-v`.

The server binds the socket in the post-authentication process, which runs as the logged-in user. That is why the file is owned by the user (`privsep_postauth` in [sshd-session.c](https://github.com/openssh/openssh-portable/blob/master/sshd-session.c), `channel_setup_fwd_listener_streamlocal` in [channels.c](https://github.com/openssh/openssh-portable/blob/master/channels.c)). sshd neither expands `~` nor creates missing parent directories; it binds the path exactly as given. A path longer than the platform's `sun_path` is refused. On Linux, `sun_path` is 108 bytes ([unix(7)](https://man7.org/linux/man-pages/man7/unix.7.html)).

## What happens with a stale socket file

This comes from reading the source. It was not run against a server.

- In `unix_listener` ([misc.c](https://github.com/openssh/openssh-portable/blob/master/misc.c)), sshd only removes an existing file first if `StreamLocalBindUnlink` is on. Otherwise `bind` fails with "Address already in use", and the server logs `cannot bind to path ...`.
- The server replies with a request failure. The client then calls `ssh_confirm_remote_forward` ([ssh.c](https://github.com/openssh/openssh-portable/blob/master/ssh.c)). When `ExitOnForwardFailure` is off, the default, it prints `Warning: remote port forwarding failed for listen path /the/path` and the session carries on normally. When it is on, the client exits with `Error: remote port forwarding failed for listen path /the/path`. The text comes from `client_confirm_remote_forward` in [clientloop.c](https://github.com/openssh/openssh-portable/blob/master/clientloop.c).
- The warning goes through `logit`, at log level INFO, so a client with `LogLevel ERROR` or `QUIET` hides it. This is relevant for a screen reader user who would otherwise hear it at every second login.
- Every released sshd leaves the socket file behind when the connection closes. Upstream commit [038aa3f](https://github.com/openssh/openssh-portable/commit/038aa3f347cc28fc2f352fc563e9c5319c17b4c9) ("cleanup streamlocal listeners at close", 2026-11-27) first added code to delete the file. It removes the file only if it is still the same inode, in case another connection has since replaced it. That commit is newer than the 10.6p2 tag, so no release has it yet. Even after it ships, a killed sshd or a dropped server leaves stale files on disk.
- A second unreleased commit, [a21faee](https://github.com/openssh/openssh-portable/commit/a21faee8776ca1252e023ce34db296ae0c363ec1) (2026-11-26), makes `StreamLocalBindUnlink` delete only sockets. In released versions it deletes whatever file is at the path, but only with the user's own rights.
- The client also has a `StreamLocalBindUnlink` option, but the protocol message has no field for it. It affects only sockets the client itself creates for `LocalForward`.

The consequence for redit: with a fixed path per destination and the default server settings, the forward fails on every connection after the first, until something deletes the file. Even redit can only delete it after the session that needed it has already started.

## Distribution defaults

Taken from the distribution agent's reading of the packaged configuration files. It was not checked on real installs.

- None of Debian 12 and 13, Ubuntu 24.04 and 26.04, RHEL 9 and 10, or Alpine 3.25 changes `AllowStreamLocalForwarding`, `StreamLocalBindUnlink`, `StreamLocalBindMask` or `DisableForwarding`. Upstream defaults apply on all of them. Sources: [Debian 12 sshd_config](https://sources.debian.org/data/main/o/openssh/1:9.2p1-2+deb12u10/sshd_config), [Debian 13 sshd_config](https://sources.debian.org/data/main/o/openssh/1:10.0p1-7+deb13u4/sshd_config), [CentOS Stream 10 openssh patch](https://gitlab.com/redhat/centos-stream/rpms/openssh/-/raw/c10s/openssh-7.7p1-redhat.patch) and [Alpine forwarding patch](https://raw.githubusercontent.com/alpinelinux/aports/master/main/openssh/disable-forwarding-by-default.patch).
- OpenSSH versions shipped: Debian 12 has 9.2p1, Debian 13 10.0p1, Ubuntu 24.04 9.6p1 and Ubuntu 26.04 10.2p1. RHEL and Rocky 9.0 to 9.7 have 8.7p1, RHEL 9.8 and RHEL 10 have 9.9p1, and Alpine 3.25 has 10.6p2. Sources: [sources.debian.org](https://sources.debian.org/src/openssh/), [Launchpad noble](https://launchpad.net/ubuntu/noble/+source/openssh), [Launchpad resolute](https://launchpad.net/ubuntu/resolute/+source/openssh), [RHEL 9.8 erratum](https://access.redhat.com/errata/RHBA-2026:18592) and [Alpine APKBUILD](https://raw.githubusercontent.com/alpinelinux/aports/3.25-stable/main/openssh/APKBUILD). The exact RHEL 10 and Rocky builds are unverified.
- Alpine sets `AllowTcpForwarding no`, `GatewayPorts no` and `X11Forwarding no`. It leaves `AllowStreamLocalForwarding` alone, so redit's forward works on stock Alpine even though TCP forwarding is off ([patch](https://raw.githubusercontent.com/alpinelinux/aports/master/main/openssh/disable-forwarding-by-default.patch)).
- `AcceptEnv`: Debian 12 has `AcceptEnv LANG LC_*`, and Debian 13 adds `COLORTERM NO_COLOR`. Ubuntu is inferred to match its Debian base (unverified, the Ubuntu files could not be read). RHEL 9 and 10 have no `AcceptEnv` at all, because RHEL 9.0 dropped locale forwarding ([RHBZ#2002734](https://bugzilla.redhat.com/show_bug.cgi?id=2002734)). Alpine has none either. macOS as a server has `AcceptEnv LANG LC_*` ([100-macos.conf](https://raw.githubusercontent.com/apple-oss-distributions/OpenSSH/main/conf/100-macos.conf)).
- `SendEnv` on clients: Debian and Ubuntu send `LANG LC_*`, verified here in WSL Ubuntu's `/etc/ssh/ssh_config` at line 51. macOS does the same ([100-macos-ssh.conf](https://raw.githubusercontent.com/apple-oss-distributions/OpenSSH/main/conf/100-macos-ssh.conf)). RHEL, Alpine, upstream and both Windows clients send nothing by default.
- `/run/user/UID`: on Debian, Ubuntu and RHEL, pam_systemd creates it when a session opens. It is a tmpfs at mode 0700 owned by the user, and it is deleted when the user's last session ends ([pam_systemd](https://www.freedesktop.org/software/systemd/man/latest/pam_systemd.html), [user-runtime-dir.c](https://raw.githubusercontent.com/systemd/systemd/main/src/login/user-runtime-dir.c)). On Debian this depends on the `libpam-systemd` package, which minimal installs and containers may lack (unverified). Stock Alpine has no systemd and no PAM in the default sshd, so there is no `/run/user` ([Alpine wiki](https://wiki.alpinelinux.org/wiki/XDG_RUNTIME_DIR)).
- Timing: sshd opens the PAM session, which creates `/run/user/UID`, before it handles any forwarding request. In [sshd-session.c](https://github.com/openssh/openssh-portable/blob/master/sshd-session.c), `do_pam_session` is called before `privsep_postauth` and `do_authenticated`. A `RemoteForward` into `/run/user/UID` therefore finds the directory in place even at the user's first login (read from source, not tested).

## Percent tokens and where the path lands

ssh_config(5) says `RemoteForward` accepts "the tokens %%, %C, %d, %h, %i, %j, %k, %L, %l, %n, %p, %r, and %u" ([ssh_config.5](https://github.com/openssh/openssh-portable/blob/master/ssh_config.5), TOKENS section). Their meanings are:

- `%C`: "Hash of a delimited concatenation of %l, %h, %p, %r and %j."
- `%d`: "Local user's home directory."
- `%h`: "The remote hostname."
- `%i`: "The local user ID."
- `%j`: "The contents of the ProxyJump option, or the empty string if this option is unset."
- `%k`: "The host key alias if specified, otherwise the original remote hostname given on the command line."
- `%L`: "The local hostname."
- `%l`: "The local hostname, including the domain name."
- `%n`: "The original remote hostname, as given on the command line."
- `%p`: "The remote port."
- `%r`: "The remote username."
- `%u`: "The local username."

The expansion happens in the client, after the config is read and before connecting. It uses `default_client_percent_expand` on `listen_path` and `connect_path` ([ssh.c](https://github.com/openssh/openssh-portable/blob/master/ssh.c)). It applies to `-R` on the command line too. Only `%r`, `%h`, `%p`, `%n`, `%k` and `%j` describe the remote side. None of the tokens gives the remote home or the remote user ID. `%d` and `%i` are local values and must never be used for the remote path.

Tested here with `ssh -F cfg1 -G t1`, where `cfg1` set `User alice`, `Port 2222` and `HostName example.invalid`:

- `RemoteForward %d/.redit/%r-%h-%p-%u-%l-%L-%n-%i.sock localhost:4322` became `/c/Users/USER/.redit/alice-example.invalid-2222-USER-DESKTOP-NAME-DESKTOP-NAME-t1-197609.sock` with Git Bash's 10.3p1. With Windows' 9.5p2 it became `C:\Users\USER/.redit/alice-example.invalid-2222-user-DESKTOP-NAME-DESKTOP-NAME-t1-1.sock`. Both are local Windows paths, useless on the server. The two clients also disagree on `%u` (`USER` and `user`) and `%i` (197609 and 1).
- `RemoteForward /run/user/1000/redit-%C.sock localhost:4321` became `/run/user/1000/redit-3f5ed1099051b6571134c35c14fdeec6af4fd68b.sock` with both clients. `%C` is the same across the two Windows clients because it does not include `%u` or `%i`. With `-R` on the command line, `-l bob` and no config, `%C` was also identical on both: `12a37af41e10a61a5f2fcdc1ce7c30a8374ac0c0`.
- `RemoteForward /tmp/redit-%j-%k.sock localhost:4325` became `/tmp/redit--t1.sock` on both, including Windows 9.5p2, although upstream added `%j` only in 9.6. The WSL Ubuntu 9.6p1 client expanded `%C`, `%d`, `%j` and `%k` the same way.
- `RemoteForward ~/.redit/tilde.sock localhost:4323` was passed through unchanged as `~/.redit/tilde.sock`, and `relative/r.sock` stayed relative. The server does not expand `~` either: `serverloop.c` passes the received path straight to the listener. So the server would create a directory literally named `~`, relative to the server process's working directory.
- That working directory is `/`. `sshd-session` calls `chdir("/")` early ([sshd-session.c](https://github.com/openssh/openssh-portable/blob/master/sshd-session.c)), and the post-authentication child does not change it again (read from source, not tested). A relative path is therefore relative to `/`, where a normal user cannot write, and the bind fails.
- `SetEnv LC_REDIT=/home/%r/.redit/s-%C.sock` was expanded by Git Bash's 10.3p1 but sent literally by Windows' 9.5p2. That matches the 10.0 release note adding expansion to `SetEnv`.

Paths that work on the server, then:

- `/run/user/UID/redit-%C.sock` with the remote numeric UID written in. It needs no directory to be created, is private (0700), and is cleaned up at the last logout. It is unavailable on Alpine and other systems without systemd. The path is 66 bytes for UID 1000.
- `/home/USER/.redit/%C.sock`, with the remote home written in and `~/.redit` created beforehand at mode 0700. This works everywhere, but stale files survive reboots.
- `/home/%r/.redit/%C.sock` works only where homes are `/home/NAME`. It fails for root (`/root`) and many directory-service setups, so setup should write the real path.

## Finding this session's socket on the server

What the server-side program can see, from [session.c](https://github.com/openssh/openssh-portable/blob/master/session.c) and [ssh.1](https://github.com/openssh/openssh-portable/blob/master/ssh.1):

- `SSH_CONNECTION` holds "client IP address, client port number, server IP address, and server port number". The client port is unique among live connections, but the ssh client does not know it when it expands the path, and no token exposes it. Behind NAT the client IP is not the local machine's address either.
- `SSH_CLIENT` is the deprecated short form of the same data. `SSH_TTY` is set only with a terminal. `SSH_USER_AUTH` exists only with `ExposeAuthInfo yes`, which defaults to no.
- None of these survives `sudo` with its default `env_reset`, or a `tmux` session reattached from another connection. In that case the shell still has the old connection's values.

Passing a value with `SetEnv` or `SendEnv` needs a matching `AcceptEnv` on the server, and upstream accepts nothing by default ([sshd_config.5](https://github.com/openssh/openssh-portable/blob/master/sshd_config.5)). The only name pattern accepted by stock distributions is `LC_*` on Debian, Ubuntu and macOS servers. A variable such as `LC_REDIT` therefore arrives on those systems and is dropped on RHEL 9 and 10 and on Alpine. glibc only uses the standard `LC_` category names, so an extra name such as `LC_REDIT` should not disturb locale handling (unverified). An openSUSE patch sends iTerm2's `LC_TERMINAL` for the same reason ([openSUSE patch](https://build.opensuse.org/projects/home:hpjansson:bsc1202475/packages/openssh/files/openssh-sendenv.patch?expand=0)).

sudo keeps `LC_*` variables through `env_reset` only when their value contains no `/` or `%`. sudo's built-in `env_check` list is `COLORTERM LANG LANGUAGE LC_* LINGUAS TERM TZ` ([env.c](https://github.com/sudo-project/sudo/blob/main/plugins/sudoers/env.c)). The sudoers manual explains that for `env_check` variables, "safe means that the variable's value does not contain any % or / characters". With `-i`, the environment is rebuilt, but `env_keep` and `env_check` still apply ([sudoers manual](https://www.sudo.ws/docs/man/sudoers.man/)). A token such as `LC_REDIT=3f5ed109...` therefore survives `sudo` and `sudo -i`, while a full socket path would be stripped. This was read from the sudo source and manual, not tested.

A token that identifies one connection would be most useful. There is none: `%C` covers local host, remote host, port, user and jump host, so every connection from one machine to one account gets the same value. ssh_config has no random or per-process token.

The kernel can identify the right socket without any token. On Linux, `SO_PEERCRED` on a connected Unix socket "returns the credentials of the peer process", and "the returned credentials are those that were in effect at the time of the call to connect(2), listen(2), or socketpair(2)" ([unix(7)](https://man7.org/linux/man-pages/man7/unix.7.html)). So when redit connects to a forwarded socket, it gets the PID of the sshd process that called `listen` on it. That is the user-privileged post-authentication process, the one shown as `sshd-session: dan@pts/0`. The user's shell is a child of that same process, so redit can walk its own parent chain through `/proc/PID/stat` and check whether the listener PID is an ancestor. A match means the socket belongs to this connection.

This also works with connection sharing, because every shared session is a child of the same process. It works after `sudo`, `sudo -i` and `su`, because those stay in the process tree. It does not work inside tmux or screen, whose server process is not a child of the current connection. `/proc/PID/fd` of the sshd process is not readable by the user: the process changed its user ID, which makes it non-dumpable ([PR_SET_DUMPABLE(2const)](https://man7.org/linux/man-pages/man2/PR_SET_DUMPABLE.2const.html)). That is why the method uses `SO_PEERCRED` and not a scan of open files. `/proc/PID/stat` stays world-readable (unverified on a live server). On macOS and BSD servers, `getpeereid` gives only the user ID. macOS has `LOCAL_PEERPID` (unverified), so the ancestor check needs a separate implementation there.

`/proc/net/unix` lists the path of every bound Unix socket in the network namespace and is readable by every user (unverified here). It is a convenient way to find candidate sockets wherever they live, but it is not proof of ownership.

Three workable designs:

- Design A, fixed path per destination with `StreamLocalBindUnlink yes` on the server. The config holds `RemoteForward /run/user/1000/redit-%C.sock localhost:52700`, or the `~/.redit` equivalent. The newest connection replaces the file, and stale files never block a login. With two overlapping connections from one machine, the older one's socket is detached from the path. That costs nothing, because both lead to the same local helper and redit falls back to the live one. The weak point: if the newer connection closes first, the older session has no working socket until the user reconnects. This needs root on the server once.
- Design B, fixed path per destination without changing sshd. The same config, preferably under `/run/user/UID`, which systemd deletes at the last logout. It works when the user has one connection at a time and nothing else keeps a session open. With overlapping sessions, tmux, or lingering, the old file stays and the next connection's forward fails with the warning above. redit can then delete the stale file and tell the user to reconnect. It can also explain the `~C` escape, which lets a running session add `-R /path:localhost:PORT` (the escape parser accepts `-R`, `parse_forward` calls in [clientloop.c](https://github.com/openssh/openssh-portable/blob/master/clientloop.c)). This needs no server change, but it is the most fragile option.
- Design C, unique path per connection from a local launcher. `redit ssh HOST [args]` generates a random ID and runs `ssh -R /run/user/1000/redit-ID.sock:localhost:52700 -o SetEnv=LC_REDIT=ID HOST`. Paths never collide and stale files never block; redit deletes dead ones when it scans. The ID comes in `LC_REDIT` where `AcceptEnv LC_*` allows it, and survives sudo because it has no slash. Otherwise the ancestor check finds the socket. The costs: the user must start ssh through the launcher, so plain `ssh` from other tools gets no forward, and dead socket files accumulate until redit cleans them. The launcher builds the final strings itself, so it does not depend on `SetEnv` token expansion, which Windows' 9.5p2 lacks.

The server-side lookup should be the same for all three designs:

1. Use `REDIT_SOCKET` if it is set.
2. Use `LC_REDIT` to pick a name.
3. Otherwise scan the redit socket directory and `/proc/net/unix` for redit sockets owned by the user.
4. Connect to each candidate. Delete files that refuse the connection, which means no process listens on them.
5. Prefer the socket whose `SO_PEERCRED` PID is an ancestor.
6. Otherwise use the live socket that completes the handshake. If live sockets lead to different local machines, ask the user which one to use.

## Security

Who can connect to the forwarded socket on the server:

- The owner and root. The file is mode 0600 and owned by the user. "On Linux, connecting to a stream socket object requires write permission on that socket" ([unix(7)](https://man7.org/linux/man-pages/man7/unix.7.html)). Root bypasses file permissions, so root can always connect.
- Every process of the same user, including a compromised one or another person's session sharing the account.
- Other users only if the mode is relaxed, the platform ignores socket modes, or the directory lets them replace the file. unix(7) warns: "Portable programs should not rely on this feature for security."

Where to put the socket:

- `/run/user/UID` and a 0700 directory in the user's home are private.
- `/tmp` is shared. Another user can create the file first, which blocks the forward. Worse, another user can create a directory or socket at a predictable name and listen on it. redit would then send file contents to that user. If any shared directory is ever used, redit must verify the owner and mode of the directory and the socket with `lstat`, and check that the listener's `SO_PEERCRED` user ID is the expected user.

What root can do: connect to the socket, read any secret stored in the user's files or in `/proc/PID/environ`, and so make the local helper open editor windows with content of root's choosing. Nothing prevents this. Root on the server can already change the files directly. The local helper must therefore treat every request as untrusted:

- Write only to temporary files it names itself.
- Never take a local path from the server, and never execute anything.
- Announce the host and remote path before it opens the editor, so the user can refuse.

What the handshake must achieve:

- The server side must authenticate the helper before it sends any file. The helper's TCP port on `127.0.0.1` is reachable by every process on the local machine, including other Windows users' processes. When the helper is not running, any local program could listen on that port and receive file contents.
- The helper must authenticate the server side before it opens an editor, so that other local processes cannot connect directly and inject edit sessions.
- A shared secret meets both needs. `redit setup` creates it and stores it locally and on the server in a 0600 file, and both sides prove knowledge of it with a challenge and response. The secret does not protect against root on the server; nothing does.

Behaviour under privilege changes:

- `sudo -i` and `sudo -s`: the shell runs as root. `SSH_CONNECTION` and other non-whitelisted variables are removed by `env_reset`. With `-i` the environment is rebuilt, but `env_check` keeps a slash-free `LC_REDIT` ([sudoers manual](https://www.sudo.ws/docs/man/sudoers.man/)). Root can still open the user's socket. redit can find it through the ancestor check, or through `SUDO_USER` and `SUDO_UID`, which sudo always sets for the invoking user. The edited file is then written by root, which is what the user intended.
- `sudoedit` (`sudo -e`): sudo copies the file to a temporary file owned by the invoking user. It runs the editor named by `SUDO_EDITOR`, `VISUAL` or `EDITOR`, and "the editor is run with the invoking user's environment unmodified", then copies the result back ([sudo manual](https://www.sudo.ws/docs/man/sudo.man/)). redit therefore runs as the normal user with the full environment, needs no root access to the socket, and only edits the temporary copy. This is the cleanest route for system files: `SUDO_EDITOR=redit sudoedit /etc/foo.conf`.

## Windows, macOS and PuTTY clients

Reported by the client research agent, with the sources it read. Nothing here was run against a server.

- Win32-OpenSSH can forward a remote Unix socket to a local TCP port, by user reports only. In [issue #1564](https://github.com/PowerShell/Win32-OpenSSH/issues/1564), opened 2020 and still open, users forwarding gpg-agent saw the Linux socket created. Their failures were all on the local Windows target: a drive letter read as host:port, no `~` expansion, and GnuPG's emulated socket file. No Microsoft documentation covers the feature. Unverified.
- Win32-OpenSSH cannot use a local Unix socket as the target. Its AF_UNIX client code opens the path as a named pipe with `CreateFileW` rather than Windows' native AF_UNIX ([fileio.c](https://raw.githubusercontent.com/PowerShell/openssh-portable/latestw_all/contrib/win32/win32compat/fileio.c)). Its bind and listen refuse with "Unix domain server sockets are not supported" ([w32fd.c](https://raw.githubusercontent.com/PowerShell/openssh-portable/latestw_all/contrib/win32/win32compat/w32fd.c)). This comes from reading the source, and it is why redit's local side must be TCP.
- Version: this PC's built-in client reports `OpenSSH_for_Windows_9.5p2, LibreSSL 3.8.2` (tested with `ssh -V`). The agent found the Windows 10 move from 8.1p1 to 9.5p1 in the October 2024 updates ([Born's Tech and Windows World](https://borncity.com/win/2024/10/17/windows-october-2024-updates-cause-openssh-issues)), but no source for 9.5p2. The newest GitHub release is 10.4.0.0p1-Preview, dated 20 October, presumably 2026 ([releases](https://github.com/PowerShell/Win32-OpenSSH/releases)). Every release since 9.8 is labelled a preview.
- Known Win32-OpenSSH forwarding issues: `ssh -fN` stays in the foreground ([#2209](https://github.com/PowerShell/Win32-OpenSSH/issues/2209)). The agent found no issue specific to `-R` or `ExitOnForwardFailure`.
- Git for Windows' OpenSSH is the MSYS2 or Cygwin build, 10.3p1 on this PC. The agent reports that current Git for Windows ships 10.6p1 ([release notes](https://raw.githubusercontent.com/git-for-windows/build-extra/main/ReleaseNotes.md)). It found no issue either way about forwarding a remote Unix socket to a local TCP port. A local Unix socket target would use Cygwin's own AF_UNIX emulation, which only Cygwin programs understand ([Cygwin list](https://sourceware.org/pipermail/cygwin/2020-September/246389.html)). Unverified.
- PuTTY, release 0.85, cannot forward Unix sockets in either direction. Its wishlist has open entries for a Unix socket on the server end ([forwarding-unix-sockets-server](https://www.chiark.greenend.org.uk/~sgtatham/putty/wishlist/forwarding-unix-sockets-server.html)) and on the client end ([forwarding-unix-sockets-client](https://www.chiark.greenend.org.uk/~sgtatham/putty/wishlist/forwarding-unix-sockets-client.html)). PuTTY users could only use a TCP port forward, which brings back rmate's weakness, or switch to OpenSSH. KiTTY, a PuTTY fork, is presumed the same. SecureCRT, Termius, MobaXterm and Bitvise are unknown. Unverified.
- macOS ships OpenSSH from Apple's tree: 9.8p1 in 15.0, 9.9p2 in 15.6, 10.0p2 in 26.0 and 10.2p1 in 26.5 ([apple-oss-distributions/OpenSSH](https://github.com/apple-oss-distributions/OpenSSH)). All of these are new enough for the tokens redit uses. The client sends `SendEnv LANG LC_*` ([100-macos-ssh.conf](https://raw.githubusercontent.com/apple-oss-distributions/OpenSSH/main/conf/100-macos-ssh.conf)). Two quirks: `UseKeychain` is Apple-only and breaks other builds unless `IgnoreUnknown UseKeychain` comes first ([Apple TN2449](https://developer.apple.com/library/content/technotes/TN2449/_index.html)), and macOS socket paths are limited to 104 bytes. Neither affects a remote path on a Linux server.

## Connection sharing (ControlMaster)

From [mux.c](https://github.com/openssh/openssh-portable/blob/master/mux.c), read but not run. When a second `ssh` reuses a master connection, `mux_client_forwards` sends each of its `LocalForward` and `RemoteForward` entries to the master. The master skips any forward it already has (`found existing forwarding`) and requests new ones on the shared connection. Forwards added this way stay until the master exits, or until `ssh -O cancel` removes them.

The mux client also sends its own `SetEnv` and `SendEnv` values with each new session. With the `%C` path, every shared session uses the master's single socket. The `SO_PEERCRED` ancestor check works for all of them, because their shells are children of the same sshd process. The ssh_config(5) note that X11 and agent forwarding "use the display and agent of the master connection" has no counterpart for this case; the remote socket simply belongs to the master.

On Windows, ControlMaster is not available. Win32-OpenSSH has never supported it ([issue #405](https://github.com/PowerShell/Win32-OpenSSH/issues/405), open since 2016). Git for Windows' Cygwin-based ssh starts a master, but later sessions fail ([Cygwin list, 2022](https://cygwin.com/pipermail/cygwin/2022-January/250542.html), [lima PR #4275](https://github.com/lima-vm/lima/pull/4275)). So on Windows every terminal is its own connection, and the overlap cases in designs A and B are the normal case rather than an edge case.

## Other things that can break the design

- `AllowTcpForwarding` and `AllowStreamLocalForwarding` are separate. A server with `AllowTcpForwarding no`, such as stock Alpine, still allows redit's socket. A server with `DisableForwarding yes`, `AllowStreamLocalForwarding no` or `local`, or `restrict` / `no-port-forwarding` on the user's key, refuses it. redit should explain this when no socket is found. A refused forward still shows the client's `Warning: remote port forwarding failed` line.
- ProxyJump: the `RemoteForward` is requested from the final server over the jump connection, so jump hosts need no settings. `%C` includes `%j`, so going through a jump host gives a different socket name than a direct connection.
- mosh: "the mosh wrapper script will SSH to the server, start up mosh-server, and then close the SSH connection" ([mosh.org](https://mosh.org/)). Any forward made during that SSH login disappears at once. redit cannot work inside a mosh session unless a separate `ssh -N` connection to the same server keeps a socket open. Design A or B can then share that socket through the fallback lookup.
- tmux or screen reattached from a new connection: the shell inside still holds the old connection's `SSH_CONNECTION` and `LC_REDIT`, and the ancestor check fails. The fallback picks a live socket that passes the handshake, which works whenever any current connection from the same machine has one.
- Helper not running: the server's sshd still accepts the Unix connection, then the client fails to reach the local port. It prints `connect_to localhost port 52700: failed.` on the user's terminal (from `connect_to` in [channels.c](https://github.com/openssh/openssh-portable/blob/master/channels.c)), and the remote side sees the connection close. redit should treat "connected but no handshake" as "helper not running" and say so, rather than hang.
- Long paths: `sun_path` is 108 bytes on Linux and 104 on macOS. `%C` alone is 40 characters, so the directory part should stay short.
- `ExitOnForwardFailure yes`, set globally by some users, turns any stale socket into a failed login. redit's setup should keep it off in redit's own `Host` blocks, or warn about it.
- Lingering (`loginctl enable-linger`) keeps `/run/user/UID` across logouts, so design B's automatic cleanup does not happen for those users.

## Not tested

- No forwarding was run end to end, because no sshd is available on this machine and no server was contacted. All server behaviour comes from reading the source. That includes the 0600 mode, the stale-file failure and its warning text, the session continuing after a failed forward, relative paths resolving from `/`, and the order of the PAM session and forwarding.
- Win32-OpenSSH 9.5p2 and Git for Windows 10.3p1 forwarding a remote Unix socket to a local TCP port is backed only by user reports in issue #1564.
- `SO_PEERCRED` returning the sshd listener's PID, readable `/proc/PID/stat` for the non-dumpable sshd process, and readable `/proc/net/unix` for normal users were all taken from the manual pages.
- glibc ignoring a non-standard `LC_REDIT`, and sudo keeping it through `env_reset` and `-i`, were taken from documentation and source.
- Distribution defaults come from packaged files. The exact RHEL 10 and Rocky builds, Ubuntu's files, Debian minimal images' `libpam-systemd`, and Alpine's PAM variant were not confirmed.
- macOS versions and quirks, PuTTY, KiTTY, SecureCRT, Termius, MobaXterm and Bitvise were not tested.
- ControlMaster behaviour with `RemoteForward`, and the `~C` escape adding `-R` in a running session, were not run.
- Behaviour on macOS or BSD servers, where `SO_PEERCRED` does not exist, was not studied beyond noting `getpeereid` and `LOCAL_PEERPID`.

## Update 2026-12-19, socket names

Sockets are named `redit-NAME.sock`, where NAME is the computer's name that `redit-local setup` chooses, rather than with `%C`, and each computer's key is `~/.redit/keys/NAME.key` on the server (decision 0008). The server cannot compute `%C`, so it could not pair a socket with the key of the computer it leads to. Like `%C`, a fixed name is the same for Git Bash's ssh and Windows' ssh and differs between the owner's computers.

## Update 2026-12-19, end to end with a real sshd

The end-to-end tests (RD-2.6) now run Ubuntu 24.04's OpenSSH 9.6p1 sshd (package 1:9.6p1-3ubuntu13.20) as an ordinary user on 127.0.0.1 in WSL Ubuntu 24.04, with the 9.6p1 client. They also pass on GitHub's ubuntu-latest runner with its own `/usr/sbin/sshd` (CI run 50548932571 on 2026-12-19, commit 994ab3c); the job fails rather than skips when that sshd is missing, so it ran. The runner image lists OpenSSH 1:9.6p1-3ubuntu13.20. What the WSL runs confirmed:

- sshd runs unprivileged from a folder of its own with `-D -e -f CONFIG`, a host key in a temporary folder, `UsePAM no` and `StrictModes no`; it needs no `/run/sshd`, because it only chroots when run as root. It lets in only the user running it. Unpacked from the package with `dpkg -x`, it needs `libwrap.so.0` from libwrap0, which WSL did not have, through `LD_LIBRARY_PATH`.
- `SetEnv HOME=...` in sshd_config overrides the HOME of each session, and bash then reads that folder's `.bashrc`, not the real one; the session still starts in the user's real home folder.
- A remote forward of a Unix socket to a local TCP port works through the real sshd, and the socket is created with mode 0600 (`srw-------`).
- With `ControlMaster auto` and `ControlPersist` in the client's config, setup's first connection, made with `ClearAllForwardings=yes` and `RemoteCommand=none`, becomes the master. A later `ssh -tt HOST CMD` goes through that master, and its `RemoteForward` from the config is still set up: the master's own `ClearAllForwardings` does not refuse the forwards its clients ask for. setup therefore needs no `ControlPath=none`.
- `-o RemoteCommand=none` on the command line overrides a `RemoteCommand` in the config, so such a config does not stop setup. A plain `ssh HOST CMD` with that config is refused by the client ("Cannot execute command-line and remote command"), which is the user's own choice and not setup's concern.

Still not tested: a server whose sshd is 9.8 or later, which runs `sshd-session` from a fixed path, so an unpacked copy would need `SshdSessionPath`; macOS clients; and Windows clients against a real server.

## Update 2026-12-20, the ancestor check tested

Tested in WSL Ubuntu 24.04 with Ubuntu's unprivileged sshd 9.6p1 run by the end-to-end test (RD-3.5): the forwarded socket's listener, as `ss -xlp` shows it, is the `sshd: USER@pts/N` process; the shell that runs a command is its child; `SO_PEERCRED` on a connection to the socket names that process; and `/proc/PID/stat` of each ancestor is readable by the user, so redit's walk finds it. The test now holds a decoy helper on a second socket, which redit passes over; with the check turned off, it asks which computer instead. Still not tested: an sshd run as root with privilege separation, where the research above says the user-privileged child both listens and is the shell's parent; tmux and screen; and `/proc` mounted with `hidepid`, where a process the user cannot see ends the walk, so redit would treat no socket as this connection's and try them all.

## Update 2026-12-21, skipping setup's forward

Checked on the Windows PC with OpenSSH 10.3p1 (Git for Windows) and OpenSSH_for_Windows 9.5p2, with `ssh -G -F` on test configs, which connect nowhere: a `RemoteForward` in the config and one given with `-R` both appear, since forwards add up; `ClearAllForwardings yes` clears both; `RemoteForward /tmp/redit-pc${REDIT_CONNECTION}.sock ...` expands the variable when it is set, even to nothing, and when it is not set both versions print "env var ${REDIT_CONNECTION} has no value" and refuse the config; and a block `Match originalhost demo !tagged redit-local-ssh` with the `RemoteForward` gives the forward to `ssh demo` and not to `ssh -P redit-local-ssh demo`, which gets only its `-R`. `Tag`, `-P` and `Match tagged` came with OpenSSH 9.4 ([release notes](https://www.openssh.com/txt/release-9.4)). `Match originalhost Web1` also matched `ssh web1` and `ssh WEB1` on both versions, while `Host Web1` matched only `Web1`. Several ssh programs on one computer read the same `~/.ssh/config`, such as Git's and Windows' own on Windows, so setup checks each it knows of. setup therefore writes the Match form for ssh 9.4 and later (decision 0014, RD-4.5.2). The end-to-end test runs setup with Ubuntu 24.04's ssh 9.6 against its sshd and edits through the Match form. Not tested: an ssh older than 9.4 meeting the Match form, which is expected to refuse the config, and why setup keeps the Host form there.

## Update 2026-12-21, how ssh reads redit-local ssh's arguments

Checked on the Windows PC with OpenSSH 10.3p1 (Git for Windows) and OpenSSH_for_Windows 9.5p2, with `ssh -G -F` on test configs: `ssh -G demo -p 2222` gave port 2222, so ssh reads options after the host too, and `ssh -G -- demo -p 2222` gave port 22, so after a `--` before the host it does not; `-Q cipher` takes a value; and with `-o Tag=x -P redit-local-ssh` the tag was `x` and setup's forward was made, while with `-P redit-local-ssh -o Tag=x` the tag was `redit-local-ssh` and it was not, so the first tag given wins. redit-local ssh therefore reads options before and after the host as ssh does (`core.SplitSSHArgs`, with ssh's options that take a value: b c e i l m o p B D E F I J L O P Q R S W w), puts `-P redit-local-ssh` before the user's options, and passes `--` before the host so nothing after it is read as an option. It refuses `-G`, `-O`, `-Q` and `-V`, which do not connect. Through a ControlMaster, the master keeps each connection's extra `-R` until the master exits, which the end-to-end test avoids with `ControlPath=none` (unverified beyond the research above at "Connection sharing").

## Update 2026-12-22, StreamLocalBindUnlink applied on the owner's server

Applied on the owner's server (Debian 13, OpenSSH 10.0p2), whose main `sshd_config` includes `/etc/ssh/sshd_config.d/*.conf` at its top, before its own settings. A drop-in `90-redit.conf` holds `Match User dan`, `StreamLocalBindUnlink yes` and `Match all`; the last line is not needed with OpenSSH 10.0, which keeps an included file's Match block from reaching past it (see the next Update), and setup keeps it for older versions, where that was not checked. `sshd -t` passed, and `sshd -T -C user=...` showed `streamlocalbindunlink yes` for that user and `no` for another, with the other settings unchanged. After `systemctl reload ssh`, a new connection whose socket path held a file an earlier connection left got its forward without the warning. Before the reload, a timer made with `systemd-run --on-active=120` would have removed the drop-in and reloaded sshd again had a new login failed; it was cancelled once a new login worked.

## Update 2026-12-22, making the change on other servers (RD-4.6)

Researched from distribution packages and OpenSSH, sudo and sudo-rs source; nothing was run.

- Every supported distribution's `sshd_config` (Debian 12 and 13, Ubuntu 24.04 and 26.04, RHEL and CentOS Stream 9 and 10, Fedora, Alpine, Arch) has `Include /etc/ssh/sshd_config.d/*.conf` at its top, added by the distribution; files are read in lexical order, and the first value read wins. An included file's Match block does not take in the lines after the Include: servconf.c saves and restores the Match state around each included file ([servconf.c, 10.0p2](https://github.com/openssh/openssh-portable/blob/V_10_0_P2/servconf.c)). For a connection, values set in a matching Match block are copied over the global ones, `StreamLocalBindUnlink` among them, so a drop-in's `Match User` wins over a global `StreamLocalBindUnlink no` anywhere; only a matching Match block read earlier wins over it.
- The binary is `/usr/sbin/sshd` everywhere (on Arch `/usr/sbin` leads to `/usr/bin`). The service is `ssh` on Debian and Ubuntu, `sshd` on RHEL, Fedora and Arch, and OpenRC's `sshd` on Alpine (`rc-service sshd reload`, which runs `sshd -t` first). Debian's and Ubuntu's reload runs `sshd -t`; Fedora's and RHEL's does not. A reload is needed: the listening sshd reads the config once and hands it to each connection. On Ubuntu, `ssh.socket` starts one sshd at the first connection, which stays, so a reload works while the user is logged in. `systemctl try-reload-or-restart` does nothing for a unit that is not running ([systemctl](https://www.freedesktop.org/software/systemd/man/latest/systemctl.html)).
- `sshd -T -C user=...` needs root, since it loads the host keys; `sshd -G` (OpenSSH 9.3) needs none but cannot evaluate Match blocks. Fedora and RHEL keep `sshd_config` and the drop-ins readable by root only. So an unprivileged probe cannot tell reliably whether the setting is on; the step that runs as root checks it with `sshd -T` first.
- `systemd-run --on-active=120 --unit=NAME` makes a transient timer, stopped with `systemctl stop NAME.timer`, outside the user's session, on every systemd distribution here ([systemd-run](https://www.freedesktop.org/software/systemd/man/latest/systemd-run.html)). Alpine has no systemd: a `setsid` background `sleep` that is killed to disarm it does the same.
- sudo through `ssh -t` reads its password from the terminal ssh provides. `sudo -n true` exits 0 when no password is needed and 1 otherwise. The original sudo asks a user not in sudoers for a password before saying so and exiting 1; sudo-rs 0.2.13, Ubuntu 26.04's, refuses such a user at once, and prompts `[sudo: authenticate] Password: ` ([sudo-rs v0.2.13](https://github.com/trifectatechfoundation/sudo-rs/tree/v0.2.13)). redit goes by exit statuses, never by these words. With `ssh -t`, the server's standard error comes through the terminal too.

Not confirmed: `systemctl reload` of a unit that is not active; `reload sshd` on Ubuntu where `ssh.service` is not enabled; a `setsid` job surviving sudo's `use_pty` on Alpine, where `doas` is more usual than sudo; Ubuntu's `sshd -t` without `/run/sshd`.
