---
paths:
  - '**/*_test.go'
  - '**/testdata/**'
---

# Tests

Tests are mandatory:

- Every package has tests. `internal/core` and `internal/proto` keep at least 90 percent statement coverage (`go run ./internal/dev verify` enforces it).
- Every acceptance criterion gets an automated test. If one truly cannot have one (how NVDA reads a line, how a real editor behaves), the task notes say why and record the manual check for the owner.
- Write the test with or before the code. A fixed bug gets a regression test that fails without the fix.
- Do not weaken or delete a failing test to get green; fix the code, or explain in the task notes.

## Style

- The standard library's `testing` only; no testify. Table-driven tests with `t.Run` and named cases. Test helpers call `t.Helper()`.
- Shared test helpers live in one place per package (`helpers_test.go`), or in `internal/testutil` once two packages need them. Never copy test steps between files.
- Golden files in `testdata/` for long expected output; update them with a `-update` flag, never by hand. The one exception to `testdata/` is the Windows manifest objects, `cmd/redit-local/rsrc_windows_*.syso`, which must sit in the package's folder for Go to link them; `go test ./cmd/redit-local -update` writes them.
- The protocol parser and the line-ending repair have fuzz targets; their seed corpus runs in every test run.
- Use `testing/synctest` for anything with timeouts, never real sleeps. The one exception is waiting on another process, such as sshd, ssh or a terminal another process sets, or on a buffer nothing signals: poll with `testutil.Eventually` and say why in a comment. Where a timeout runs on real sockets or a pseudo-terminal, which a synctest bubble cannot wait on, a test shortens it through an unexported field and ends every other wait on an event, never a sleep (RD-8).

## The sandbox

- Tests write only under `t.TempDir()`, except the socket folders of `internal/remote`'s session tests, which `socketDir` makes under `/tmp` and removes when the test ends, since macOS allows a socket's path only 103 bytes and `t.TempDir()`'s paths there are longer (RD-54). They never read or write the owner's settings, sessions folder, `~/.ssh` or real files outside the temporary folder; set `HOME`, `XDG_*`, `APPDATA` and `LOCALAPPDATA` to temporary folders with `t.Setenv` where the code reads them.
- Tests never show a notification: `TestMain` in `internal/local` replaces the helper's notifier with one that shows nothing, and the tests of the real notifiers stop before showing (Windows) or answer on a private bus (Linux) (RD-4.3.3).
- Tests never launch a real editor or open a window. The one test that starts programs with no console of their own, `TestNoConsoleAtLogin` in `cmd/redit-local`, starts them hidden or with `CREATE_NO_WINDOW`, from a launcher with no console, stops `redit-local run` with `redit-local stop`, run with no window, and kills each within 30 seconds whatever happens; `redit-local run` there has settings of its own in a temporary folder and notifications off (RD-4.3.1.1). `TestReadyInConsole` there runs `redit-local run` the same way inside a pseudo console, which has no window, and stops it with `redit-local stop` (RD-4.3.4). `TestMain` in `internal/local` also replaces the window that `login = "window"` opens with one that fails, and the tests of `redit-local login` write the Run value into a private registry hive in a temporary folder (`RegLoadAppKey`), never the user's own Run key (RD-4.3.1.2). On macOS and Linux, `TestMain` makes login find no folder to write into, and the tests of `redit-local login` let it write the LaunchAgent and its script, or the autostart entry, only under the temporary folders that `placesIn` sets (`loginInTemp`); the macOS test checks the LaunchAgent with `/usr/bin/plutil -lint`, and `TestLoginItemScript` runs `/usr/bin/osascript` on doctor's fixed script for reading the Login Items switch, on a LaunchAgent in a temporary folder that macOS never loaded, which shows nothing and registers nothing, while every other test replaces `loginItemOff` or never reaches it (RD-45), and the Linux test finds fake terminals on a `PATH` of its own (RD-4.3.1.3, RD-4.3.1.4). Editors are replaced by a fake: the test binary itself acting as the editor (the helper-process pattern from `os/exec`'s tests), which edits, waits or fails as the test asks.
- Unit tests never touch the network. End-to-end tests start an unprivileged OpenSSH server on 127.0.0.1 with its own host key and config in a temporary folder, skip with a reason where `sshd` is missing, and stop it even when they fail. `REDIT_TEST_SSHD` names the sshd, and the tests fail rather than skip when it is set but missing, as in CI and the wsl command. The server's side runs in a temporary `HOME` that sshd sets, with `redit` built with the `e2e` tag. The only files outside the temporary folders are the forwarded sockets in `/run/user/UID`, where setup puts them when that folder exists: setup's `redit-NAME.sock` and the `redit-NAME.ID.sock` of the edit through `redit-local ssh`; the test removes them. The redit the test runs also removes stale `redit-NAME.sock` sockets of the user's it finds there, such as ones a killed run left behind. The probe of setup's end-to-end tests reads the checksum, owner, mode and kind of the test machine's own `/usr/local/bin/redit`, if there is one, and the owner and mode of `/usr/local/bin`, `/usr/local`, `/usr` and `/`, the user's name, whether the user's `/etc/ssh/sshd_config.d/90-redit-NAME.conf`, or the earlier `90-redit.conf` with the user's Match line, is there and whether there is sudo, and changes nothing; `runSetup` leaves out the lines about them, which depend on that machine (RD-36, RD-38, RD-43). The end-to-end test also runs `crontab -e` as the real user, which reads that user's crontab and makes a copy in `/tmp`, since crontab is set-group-ID and ignores `TMPDIR`; it is safe only because the test cancels, redit then exits 1, and Debian's crontab installs nothing after an editor that failed, so the crontab never changes (RD-3.7).
- The terminal prompt is tested through a pseudo-terminal, never the real terminal, on Linux, macOS and FreeBSD, each opening it with its own calls (RD-54).
- No test runs anything as root (RD-4.6): `TestMain` in `internal/local` turns `RunAsRoot` off, and the one test that runs its ssh command turns it on for itself through the fake ssh, before the parallel tests; the tests against a real sshd also give setup a server that cannot run as root. setup's root script runs in tests only in sh with fake `sshd`, `systemctl`, `systemd-run`, `runuser` and `sudo` on `PATH`, writing its drop-in in a temporary folder, never in `/etc`; setup's step is tested with a fake server that plays sudo's prompt and the script's lines.

## Output

- Pin the exact wording of every message in tests. A wording change is a deliberate test change.
- Never pin a library's error text: `encoding/json/v2` changes some of its wording from one process to the next on purpose. Check `errors.Is` or `errors.As`, and redit's own part of the text.
- Check every message for screen-reader problems: a status word first, no tables, box drawing, emoji, colour as the only signal, or redrawn lines.
