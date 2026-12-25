# Installs redit-local from the latest release on GitHub into
# %LOCALAPPDATA%\Programs\redit, after checking it against the release's
# SHA256SUMS, and puts that folder on the user's PATH (decision 0018). Each
# release publishes this script; run it in PowerShell with:
#
#   irm https://github.com/orderofdan/redit/releases/latest/download/install.ps1 | iex
#
# iex runs it in the user's own session, so it never calls exit, which would
# close the window, and it changes no variable or folder of the session
# except PATH. Everything is in one script block, so a download cut short
# runs nothing.

& {
    $ErrorActionPreference = 'Stop'
    $url = 'https://github.com/orderofdan/redit/releases/latest/download'
    $dir = Join-Path $env:LOCALAPPDATA 'Programs\redit'
    $arch = 'amd64'
    if ([Runtime.InteropServices.RuntimeInformation]::OSArchitecture -eq 'Arm64') {
        $arch = 'arm64'
    }
    $name = "redit-local-windows-$arch.exe"
    $program = Join-Path $dir 'redit-local.exe'

    $tmp = Join-Path ([IO.Path]::GetTempPath()) ([IO.Path]::GetRandomFileName())
    New-Item -ItemType Directory $tmp | Out-Null
    try {
        foreach ($file in $name, 'SHA256SUMS') {
            # curl.exe, as Windows ships it, marks nothing as from the
            # internet, so SmartScreen never asks about the program.
            # Its errors are its own lines, not PowerShell's, in every host.
            & {
                $ErrorActionPreference = 'Continue'
                curl.exe -fsSL --proto '=https' --tlsv1.2 -o (Join-Path $tmp $file) "$url/$file"
            }
            if ($LASTEXITCODE -ne 0) {
                "Problem: downloading $file failed. Check the connection and run this again."
                return
            }
        }
        $want = foreach ($line in Get-Content (Join-Path $tmp 'SHA256SUMS')) {
            $sum, $file = -split $line
            if ($file -eq $name) { $sum }
        }
        # .NET rather than Get-FileHash, which Windows PowerShell started
        # from PowerShell 7 cannot load, since it gets 7's module path.
        $sha = [Security.Cryptography.SHA256]::Create()
        $got = [BitConverter]::ToString($sha.ComputeHash([IO.File]::ReadAllBytes((Join-Path $tmp $name)))) -replace '-', ''
        if (-not $want -or $got -ne $want) {
            "Problem: $name does not match SHA256SUMS, so nothing was installed. Run this again."
            return
        }

        New-Item -ItemType Directory -Force $dir | Out-Null
        try {
            Move-Item -Force (Join-Path $tmp $name) $program
        } catch {
            "Problem: installing $program failed: $($_.Exception.Message.Trim()) If redit-local is running, run redit-local stop, then run this again."
            return
        }
        "Installed: $program."

        # The value as written, so entries such as %USERPROFILE% stay as they
        # are, and written back as an expandable string.
        $key = Get-Item HKCU:\Environment
        $path = $key.GetValue('Path', '', 'DoNotExpandEnvironmentNames')
        if (($path -split ';') -notcontains $dir) {
            $new = (@($path, $dir) | Where-Object { $_ }) -join ';'
            Set-ItemProperty HKCU:\Environment Path $new -Type ExpandString
            # Removing a variable that was never set tells Windows that the
            # environment changed, so new windows get the new PATH.
            [Environment]::SetEnvironmentVariable('REDIT_INSTALL', $null, 'User')
            "Added: $dir to your PATH."
        }
        if (($env:Path -split ';') -notcontains $dir) {
            $env:Path = "$env:Path;$dir"
        }
    } catch {
        "Problem: installing redit-local failed: $($_.Exception.Message.Trim()) Run this again."
    } finally {
        Remove-Item -Recurse -Force $tmp
    }
}
