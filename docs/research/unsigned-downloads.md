# Installing unsigned release programs

Researched on 2026-12-22 from the Windows 11 PC (build 26200), from Apple, Microsoft, Go and .NET sources and the writers cited, for RD-5.3. Releases are unsigned (decision 0015). Checked on this PC: the checksum commands of the README, in PowerShell 7 and in WSL Ubuntu 24.04. Nothing was checked on a Mac.

## The answer

Downloading with `curl` avoids both systems' warnings: curl sets neither macOS's quarantine attribute nor Windows' Mark of the Web, and a Go program for Apple Silicon is signed ad hoc by Go's linker, which is all Apple Silicon needs to run a program that is not quarantined. A browser download gets the warnings: on macOS 15 and later a quarantined unsigned program is refused until it is allowed with Open Anyway in System Settings, Privacy & Security, or its quarantine attribute is removed; on Windows the Mark of the Web is removed with `Unblock-File`. Smart App Control on Windows 11, when on, blocks unknown unsigned programs, with no way to allow one program. Appending to the user's `PATH` with .NET's `SetEnvironmentVariable` turns the value into a plain string and replaces `%USERPROFILE%` entries with the paths they stand for, so the README writes the registry value as an expandable string and only then calls `SetEnvironmentVariable` to tell Windows.

## macOS

- curl adds no quarantine: a curl download "doesn't have any quarantine xattr attached to it" ([Eclectic Light, 2025-12-08](https://eclecticlight.co/2025/12/08/who-decides-to-quarantine-files/)). An ad-hoc signed app without quarantine "opened without any warning being shown" on macOS 26.6.1 in the same writer's test.
- Since macOS 15, Control-click no longer overrides Gatekeeper; users "need to visit System Settings > Privacy & Security" ([Apple Developer news, 2024-08-06](https://developer.apple.com/news/?id=saqachfa)). There, Open Anyway "is available for about an hour after you try to open the app", then asks for the login password ([Mac User Guide](https://support.apple.com/guide/mac-help/mh40616/mac)).
- Unverified: the dialog's exact wording, reported by users as a title naming the program and "Not Opened", with "Apple could not verify" the program "is free of malware", and the buttons Done and Move to Trash; whether a program started from Terminal gets the same dialog and the Open Anyway button, which is why the README gives only `xattr`; Apple's word on `xattr -d com.apple.quarantine`, which is widely used but which Apple calls not an API.

## Go on Apple Silicon

Go's linker signs darwin/arm64 programs ad hoc since Go 1.16 ([issue 42684](https://github.com/golang/go/issues/42684)). It decides by the target, not the host, `NeedCodeSign` being `ctxt.IsDarwin() && ctxt.IsARM64()` in `cmd/link/internal/ld/lib.go`, so a build from Windows or Linux with cgo off is signed too.

## Windows

- The curl that ships with Windows adds no Mark of the Web, by design, and a marked program started from cmd.exe or PowerShell gets no prompt, since `CreateProcess` does not look at the mark; the prompt comes when the shell, such as Explorer, starts it ([Eric Lawrence, updated 2026-09-01](https://textslashplain.com/2016/04/04/downloads-and-the-mark-of-the-web/)).
- `Unblock-File` "removes the Zone.Identifier alternate data stream" ([Microsoft Learn](https://learn.microsoft.com/powershell/module/microsoft.powershell.utility/unblock-file)).
- Smart App Control blocks "unknown, unsigned code" by default ([Microsoft Learn, updated 2026-10-06](https://learn.microsoft.com/en-us/windows/apps/develop/smart-app-control/overview)), and "there is currently no way to bypass Smart App Control protection for individual apps" ([FAQ](https://support.microsoft.com/en-us/windows/smart-app-control-frequently-asked-questions-285ea03d-fa88-4d56-882e-6698afdb7003)).
- `[Environment]::SetEnvironmentVariable(name, value, 'User')` writes with `RegistryKey.SetValue(name, value)`, which "stores all string values as RegistryValueKind.String, even if they contain expandable references", reads with `GetValue`, which expands them, and then broadcasts `WM_SETTINGCHANGE` (dotnet/runtime `Environment.Windows.cs`; [dotnet/runtime#1442](https://github.com/dotnet/runtime/issues/1442)). The README therefore reads the value with `DoNotExpandEnvironmentNames`, writes it back as `ExpandString` with `Set-ItemProperty`, and calls `SetEnvironmentVariable` on a variable of its own with `$null`, which deletes nothing that exists and broadcasts the change, so a new window opened from the Start menu has the new `PATH`. That the broadcast also follows a delete is read from dotnet/runtime's source, the runtime of PowerShell 7; Windows PowerShell 5.1 runs on .NET Framework, whose source was not read, so there the README says to sign out and in if a new window does not find `redit-local`. Not tested on this PC, since it would change its settings.
- Unverified: the SmartScreen dialog's wording, "Windows protected your PC" with More info and Run anyway, from secondary sources only.

## Linux

Debian's and Ubuntu's default `~/.profile` adds `~/.local/bin` to `PATH` when it exists at login ([Debian bash skel.profile](https://sources.debian.org/data/main/b/bash/5.2.37-2/debian/skel.profile)), so after the first install a new login has it. A bash login shell reads only the first of `~/.bash_profile`, `~/.bash_login` and `~/.profile` that exists (docs/research/shell-startup-files.md), so where a `~/.bash_profile` exists, as on Fedora, the line goes there. Unverified: that a graphical login on Debian and Ubuntu reads `~/.profile`, so terminals opened afterwards have the new `PATH`.

## The checksum line

Checked in WSL Ubuntu 24.04: `shasum -a 256 -c` and `sha256sum -c` both exit 1 on empty input, so when `grep` finds no line for the program in `SHA256SUMS`, nothing is installed. On macOS, `shasum` is the same Perl program; not checked there.

## Not tested

Everything on a Mac; a browser download on Windows; Smart App Control; the `PATH` commands, which would change this PC's own settings. The owner's check after the first release (RD-5.5): run the README's commands on Windows and on a Mac, then `redit-local version`; on a Mac, also run a program downloaded with a browser from Terminal and note what macOS says and whether Open Anyway appears; on an Ubuntu desktop, log out and in after the first install and check that a new terminal finds `redit-local`.
