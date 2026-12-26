package install

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"golang.org/x/sys/windows/registry"
)

// curl is the fake curl's name.
const curl = "curl.exe"

// program is this computer's program in a release.
const program = "redit-local-windows-" + runtime.GOARCH + ".exe"

// stillHere is what the command says after the script, which it says only
// when the script left the PowerShell session running.
const stillHere = "Still here.\n"

// powerShells are the PowerShells on this computer: Windows PowerShell,
// which every Windows has, and PowerShell 7 when it is installed.
func powerShells(t *testing.T) []string {
	t.Helper()
	shells := []string{"powershell.exe"}
	if _, err := exec.LookPath("pwsh.exe"); err == nil {
		shells = append(shells, "pwsh.exe")
	}
	return shells
}

// pwshModulePath is the PSModulePath PowerShell 7 gives the programs it
// starts, or empty without PowerShell 7.
var pwshModulePath = sync.OnceValue(func() string {
	out, err := exec.Command("pwsh.exe", "-NoProfile", "-NonInteractive", "-Command", "$env:PSModulePath").
		Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
})

// powerShell runs install.ps1 as irm ... | iex does, in shell, with
// LOCALAPPDATA and the temporary folder temporary, then says stillHere and
// where the session finds redit-local, if it does.
func (r release) powerShell(t *testing.T, shell, local string) string {
	t.Helper()
	script, err := filepath.Abs("install.ps1")
	if err != nil {
		t.Fatal(err)
	}
	return r.powerShellScript(t, shell, local, script)
}

// powerShellScript is powerShell with the script in the file named.
func (r release) powerShellScript(t *testing.T, shell, local, script string) string {
	t.Helper()
	tmp := t.TempDir()
	//nolint:gosec // G204: a PowerShell this test chose, running the repo's script.
	cmd := exec.CommandContext(t.Context(), shell, "-NoProfile", "-NonInteractive", "-Command",
		"Get-Content -Raw -LiteralPath '"+script+"' | iex; 'Still here.'; "+
			"(Get-Command redit-local -ErrorAction Ignore).Source")
	env := []string{
		"LOCALAPPDATA=" + local, "TMP=" + tmp, "TEMP=" + tmp,
		// PowerShell 7 checks for updates and sends telemetry at start.
		"POWERSHELL_TELEMETRY_OPTOUT=1", "POWERSHELL_UPDATECHECK=Off",
		// Without the folders of a redit-local installed on this computer,
		// so the session finds only the one the script installs (RD-114).
		"PATH=" + r.bin + string(os.PathListSeparator) + pathWithout("redit-local.exe"),
	}
	if modules := pwshModulePath(); shell == "powershell.exe" && modules != "" {
		// As when started from PowerShell 7, which hands it 7's module
		// path, where Get-FileHash, for one, cannot load.
		env = append(env, "PSModulePath="+modules)
	}
	out, err := r.run(t, cmd, env...)
	if err != nil {
		t.Errorf("%s: %v", shell, err)
	}
	empty(t, tmp)
	return out
}

// install.ps1 installs nothing, and leaves the window open, when a download
// fails, the program does not match SHA256SUMS or an earlier one is in use
// (RD-5.7).
func TestPowerShellInstallsNothing(t *testing.T) {
	t.Parallel()
	for _, shell := range powerShells(t) {
		for _, f := range failures() {
			t.Run(shell+"/"+f.name, func(t *testing.T) {
				t.Parallel()
				r := newRelease(t)
				r.put(t, f.file, f.content)
				local := t.TempDir()
				if out := r.powerShell(t, shell, local); out != f.want+stillHere {
					t.Errorf("install.ps1 said %q, want %q", out, f.want+stillHere)
				}
				installed(t, filepath.Join(local, "Programs", "redit", "redit-local.exe"), "")
			})
		}
	}
}

// install.ps1 leaves an earlier redit-local.exe that is in use as it is and
// says to stop it (RD-5.7).
func TestPowerShellInUse(t *testing.T) {
	t.Parallel()
	for _, shell := range powerShells(t) {
		t.Run(shell, func(t *testing.T) {
			t.Parallel()
			r := newRelease(t)
			local := t.TempDir()
			dir := filepath.Join(local, "Programs", "redit")
			exe := filepath.Join(dir, "redit-local.exe")
			if err := os.MkdirAll(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(exe, []byte("the old redit-local"), 0o600); err != nil {
				t.Fatal(err)
			}
			// Go opens files without FILE_SHARE_DELETE, so while this is open,
			// nothing can replace the file, as with a program that runs.
			f, err := os.Open(exe) //nolint:gosec // G304: the test's own folder.
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = f.Close() }()
			out := r.powerShell(t, shell, local)
			// The middle is Windows' own words on why.
			start := "Problem: installing " + exe + " failed: "
			end := " If redit-local is running, run redit-local stop, then run this again.\n" + stillHere
			if !strings.HasPrefix(out, start) || !strings.HasSuffix(out, end) ||
				strings.Count(out, "\n") != 2 {
				t.Errorf("install.ps1 said %q, want %q, a reason, then %q", out, start, end)
			}
			installed(t, exe, "the old redit-local")
		})
	}
}

// install.ps1 installs the program, puts its folder on the user's PATH once,
// keeping an entry such as %USERPROFILE% as it is, and on the session's, so
// the window finds redit-local at once (RD-5.7). It changes the user's PATH,
// so it runs only on GitHub's runners, and puts the value back after.
func TestPowerShellInstalls(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") != "true" {
		t.Skip("changes the user's PATH in the registry; runs in CI only")
	}
	key, err := registry.OpenKey(
		registry.CURRENT_USER,
		"Environment",
		registry.QUERY_VALUE|registry.SET_VALUE,
	)
	if err != nil {
		t.Fatal(err)
	}
	// Cleanups run last first: PATH is put back, then the key closed.
	t.Cleanup(func() { _ = key.Close() })
	restoreUserPath(t, key)
	for _, shell := range powerShells(t) {
		t.Run(shell, func(t *testing.T) {
			if err := key.SetExpandStringValue("Path", `%USERPROFILE%\bin`); err != nil {
				t.Fatal(err)
			}
			r := newRelease(t)
			local := t.TempDir()
			dir := filepath.Join(local, "Programs", "redit")
			exe := filepath.Join(dir, "redit-local.exe")
			installedLine := "Installed: " + exe + ".\n"
			want := installedLine + "Added: " + dir + " to your PATH.\n" + stillHere + exe + "\n"
			if out := r.powerShell(t, shell, local); out != want {
				t.Errorf("the first run said %q, want %q", out, want)
			}
			// Again, as to update: the folder is on PATH already.
			if out := r.powerShell(t, shell, local); out != installedLine+stillHere+exe+"\n" {
				t.Errorf("the second run said %q", out)
			}
			installed(t, exe, newProgram)
			path, kind, err := key.GetStringValue("Path")
			if err != nil || path != `%USERPROFILE%\bin;`+dir || kind != registry.EXPAND_SZ {
				t.Errorf(
					"PATH is %q, kind %d, %v, want %q as an expandable string",
					path,
					kind,
					err,
					`%USERPROFILE%\bin;`+dir,
				)
			}
		})
	}
}

// restoreUserPath puts the user's PATH back as it was when the test ends.
func restoreUserPath(t *testing.T, key registry.Key) {
	t.Helper()
	path, kind, err := key.GetStringValue("Path")
	if err != nil && !errors.Is(err, registry.ErrNotExist) {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		switch {
		case errors.Is(err, registry.ErrNotExist):
			err = key.DeleteValue("Path")
		case kind == registry.EXPAND_SZ:
			err = key.SetExpandStringValue("Path", path)
		default:
			err = key.SetStringValue("Path", path)
		}
		if err != nil {
			t.Error("putting the user's PATH back:", err)
		}
	})
}

// install.ps1, cut short on its way, runs nothing: everything is in one
// script block, which PowerShell runs only once it has all of it (RD-5.7).
func TestPowerShellCutShort(t *testing.T) {
	t.Parallel()
	script := strings.TrimRight(string(readScript(t, "install.ps1")), "\r\n")
	if !strings.HasSuffix(script, "\n}") {
		t.Fatal("install.ps1 does not end with its script block")
	}
	cut := filepath.Join(t.TempDir(), "install.ps1")
	if err := os.WriteFile(cut, []byte(strings.TrimSuffix(script, "}")), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, shell := range powerShells(t) {
		t.Run(shell, func(t *testing.T) {
			t.Parallel()
			r := newRelease(t)
			local := t.TempDir()
			// PowerShell's own words on the missing brace, then the session
			// goes on.
			out := r.powerShellScript(t, shell, local, cut)
			if strings.Contains(out, "Installed") || strings.Contains(out, "Problem") ||
				!strings.Contains(out, stillHere) {
				t.Errorf("install.ps1 cut short said %q", out)
			}
			empty(t, local)
		})
	}
}

// pathWithout is this process's PATH without the folders that hold program.
func pathWithout(program string) string {
	var kept []string
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		//nolint:gosec // G703: only looks whether this process's own PATH folder holds the program.
		if _, err := os.Stat(filepath.Join(dir, program)); err != nil {
			kept = append(kept, dir)
		}
	}
	return strings.Join(kept, string(os.PathListSeparator))
}
