package local

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"syscall"
	"testing"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
)

// checkAgent checks that the LaunchAgent runs args, as checkLoginFile
// does, and that macOS reads it as a property list.
func checkAgent(t *testing.T, agent string, args []string) {
	t.Helper()
	checkLoginFile(t, agent, core.LaunchAgent(args))
	//nolint:gosec // G204: plutil on the test's own file.
	plutil := exec.CommandContext(t.Context(), "/usr/bin/plutil", "-lint", agent)
	if lint, err := plutil.CombinedOutput(); err != nil {
		t.Errorf("plutil -lint: %v: %s", err, lint)
	}
}

// redit-local login on writes a LaunchAgent that runs redit-local run, or
// for login = "window" has Terminal run it through a script of its own, and
// login off removes both, saying when there was none.
func TestLoginOnMac(t *testing.T) {
	placesIn(t)
	loginInTemp(t)
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	agent, command, err := loginFiles()
	if err != nil {
		t.Fatal(err)
	}
	settings := settingsFileIn(t)
	writeFiles(t, map[string]string{settings: "login = 'minimized'\n"})
	loginSays(t, "on", exitFailed, output.SettingsBadWord(settings, "login", "minimized"))
	if there(agent) {
		t.Error("login on wrote the LaunchAgent with settings run would refuse")
	}
	writeFiles(t, map[string]string{settings: ""})
	loginSays(t, "off", exitOK, output.LoginOff(false))
	loginSays(t, "on", exitOK, output.LoginOn(false, settings, output.LoginWindowMac))
	checkAgent(t, agent, []string{program, "run"})
	writeFiles(t, map[string]string{settings: "login = 'window'\n"})
	loginSays(t, "on", exitOK, output.LoginOn(true, settings, output.LoginWindowMac))
	checkAgent(t, agent, append(slices.Clone(openTerminal), command))
	script, err := os.ReadFile(command) //nolint:gosec // G304: the test's own file.
	if err != nil || string(script) != core.RunCommand(program) {
		t.Errorf("the script is %q, %v", script, err)
	}
	if info, statErr := os.Stat(command); statErr != nil || info.Mode().Perm() != 0o700 {
		t.Errorf("the script: %v, %v", info, statErr)
	}
	writeFiles(t, map[string]string{settings: ""})
	loginSays(t, "on", exitOK, output.LoginOn(false, settings, output.LoginWindowMac))
	if there(command) {
		t.Error("the script stayed after login on without a window")
	}
	writeFiles(t, map[string]string{settings: "login = 'window'\n"})
	loginSays(t, "on", exitOK, output.LoginOn(true, settings, output.LoginWindowMac))
	loginSays(t, "off", exitOK, output.LoginOff(true))
	for _, file := range []string{agent, command} {
		if there(file) {
			t.Errorf("%s stayed after login off", file)
		}
	}
	loginSays(t, "off", exitOK, output.LoginOff(false))
}

// A LaunchAgents folder that cannot be written is said, with its cause and
// the folders to check, for login on and off.
func TestLoginNotChangedMac(t *testing.T) {
	placesIn(t)
	loginInTemp(t)
	agent, command, err := loginFiles()
	if err != nil {
		t.Fatal(err)
	}
	writeFiles(t, map[string]string{filepath.Dir(agent): "a file in the way"})
	hint := output.LoginHintMac(filepath.Dir(command))
	loginSays(t, "on", exitFailed, output.LoginNotChanged(syscall.ENOTDIR, true, hint))
	loginSays(t, "off", exitFailed, output.LoginNotChanged(syscall.ENOTDIR, false, hint))
}

// What starts redit-local run at login is off, what login on wrote, or
// stale once the login setting or the program changed.
func TestLoginNowMac(t *testing.T) {
	placesIn(t)
	loginInTemp(t)
	loginNowIs(t, "/Apps/redit-local", false, loginOff)
	if problem := startAtLogin("/Apps/redit-local", true); problem != "" {
		t.Fatal(problem)
	}
	loginNowIs(t, "/Apps/redit-local", true, loginCurrent)
	loginNowIs(t, "/Apps/redit-local", false, loginStale)
	loginNowIs(t, "/Other/redit-local", true, loginStale)
}
