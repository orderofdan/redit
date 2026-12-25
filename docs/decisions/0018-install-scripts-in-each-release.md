---
status: accepted
date: 2026-12-25
---

# Install scripts in each release

## Context and Problem Statement

The README installed `redit-local` with commands typed or pasted into a terminal: about twenty lines of PowerShell on Windows, which checked the download against `SHA256SUMS` and added the folder to the user's `PATH` in the registry, and six lines of sh on macOS and Linux, followed by paragraphs on `PATH`, Smart App Control and the macOS quarantine (RD-5.3). The owner found them convoluted on 2026-12-25 and chose install scripts, so that installing and updating is one line.

## Considered Options

- Keep the commands in the README, in shorter steps, with the explanations moved to a part of their own.
- Install scripts kept on main and fetched from raw.githubusercontent.com.
- Install scripts published with each release, beside the programs.

## Decision Outcome

Chosen: install scripts published with each release. `install/install.sh`, for macOS and Linux, runs as `curl -fsSL https://github.com/orderofdan/redit/releases/latest/download/install.sh | sh`, and `install/install.ps1`, for Windows, as `irm https://github.com/orderofdan/redit/releases/latest/download/install.ps1 | iex`. The release workflow publishes both with the programs. Each script downloads `redit-local` for the computer it runs on and `SHA256SUMS` from the latest release with curl, which marks nothing as downloaded from the internet, checks the program against the file, and installs it where the README's commands did: `~/.local/bin/redit-local`, or `%LOCALAPPDATA%\Programs\redit\redit-local.exe`, whose folder the Windows script adds to the user's `PATH` in the registry, as an expandable string that keeps entries such as `%USERPROFILE%` as they are, and to the session's own `PATH`. On macOS and Linux the script cannot change the shell that ran it, so when `~/.local/bin` is not on `PATH`, it gives the one line that adds it to the startup file the user's login shell reads, and says that it counts from the next login on Linux, whose terminals start no login shell, and from the next window on macOS. Both scripts tell curl to use only HTTPS with TLS 1.2 or later, also on redirects. Running the same line again updates `redit-local`.

Published with the release rather than taken from main, a script only changes with a release, so the latest release's script always matches the names of its programs. Every script installs the latest release, whichever release it came from; an older release is installed by hand. GitHub serves release files as `application/octet-stream`; checked on this PC on 2026-12-25, `irm` returns such a file as a string in both Windows PowerShell 5.1 and PowerShell 7, and `iex` runs it; `irm` in Windows PowerShell 5.1 also fetched a file from github.com over HTTPS through its redirect, with .NET's default `SystemDefault` protocols.

### Consequences

- Good: installing is one line on each system, and the README's install section is a few short paragraphs.
- Good: the scripts are tested. `install/` runs them with the test binary standing in for curl, serving a fake release from a temporary folder: the sh script on Linux and macOS, and the PowerShell script in Windows PowerShell and PowerShell 7. The test that lets the PowerShell script change the user's `PATH` in the registry runs only on GitHub's runners, and puts the value back afterwards.
- Bad: piping a script to a shell runs whatever the release holds. That is the same trust as running the program the release holds, and the checksum check guards against a damaged download only, not a changed release, as before (decision 0015).
- Bad: `iex` runs the PowerShell script in the user's own session, so the script must never call `exit`, which would close the window, and keeps its variables inside a script block. The sh script and the PowerShell script keep everything in a function or script block that runs only once the whole script has arrived, so a download cut short runs nothing.
- Neutral: a release that is not the latest is installed by hand, from its page on GitHub, as the README says.
