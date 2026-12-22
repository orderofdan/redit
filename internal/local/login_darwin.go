package local

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
)

// loginWindowWay is how redit-local run shows itself with login = "window":
// the LaunchAgent has Terminal run it, in the background.
const loginWindowWay = output.LoginWindowMac

// loginSwitchedOffLine says the start at login is switched off in Login
// Items, which login on cannot change (RD-45).
func loginSwitchedOffLine() string {
	return output.DoctorLoginSwitchedOffMac()
}

// loginItemOff says whether Login Items has the LaunchAgent switched off,
// without administrator rights or a window; false when it cannot be read, as
// before macOS 13. Tests replace it (RD-45).
var loginItemOff = func(agent string) bool {
	status, err := runOsascript("-l", "JavaScript", "-e", core.LoginItemScript, agent)
	return err == nil && core.LoginItemOff(status)
}

// commandName is the script Terminal runs for login = "window", beside the
// settings file.
const commandName = "redit-local.command"

// openTerminal is the command the LaunchAgent runs for login = "window",
// before the script: open, keeping Terminal in the background (-g) and
// hidden (-j) (docs/research/login-and-notifications.md).
var openTerminal = []string{"/usr/bin/open", "-g", "-j", "-a", "Terminal"}

// loginRoot is the home folder whose Library/LaunchAgents login writes;
// tests replace it, so they never write the user's own.
var loginRoot = os.UserHomeDir

// loginHere is empty: redit-local login works on macOS.
func loginHere() string {
	return ""
}

// loginFiles are the LaunchAgent's property list and the script for
// Terminal, beside the settings file.
func loginFiles() (agent, command string, err error) {
	home, err := loginRoot()
	if err != nil {
		return "", "", fmt.Errorf("find the home folder: %w", err)
	}
	settings, err := SettingsFile()
	if err != nil {
		return "", "", err
	}
	agent = filepath.Join(home, "Library", "LaunchAgents", core.LaunchAgentLabel+".plist")
	return agent, filepath.Join(filepath.Dir(settings), commandName), nil
}

// loginProblem is the line for a LaunchAgent or script that cannot be
// changed, naming the folder of the script to check.
func loginProblem(err error, on bool, command string) string {
	return output.LoginNotChanged(err, on, output.LoginHintMac(filepath.Dir(command)))
}

// startAtLogin writes the LaunchAgent that starts program's redit-local run
// at the next login and each after it, replacing any earlier one: run itself
// when hidden, or through Terminal for window, with the script it runs. It
// does not load the agent now, which would start a second helper beside one
// already running (decision 0012). It returns the problem line when it
// cannot.
func startAtLogin(program string, window bool) string {
	agent, command, err := loginFiles()
	if err == nil {
		err = writeLogin(program, window, agent, command)
	}
	if err != nil {
		return loginProblem(err, true, command)
	}
	return ""
}

// agentArgs are what the LaunchAgent runs: program's run, or for window
// Terminal on the script command.
func agentArgs(program string, window bool, command string) []string {
	if window {
		return append(slices.Clone(openTerminal), command)
	}
	return []string{program, "run"}
}

// writeLogin writes the script for window, then the agent; without window
// it removes the script only once the agent no longer runs it.
func writeLogin(program string, window bool, agent, command string) error {
	if !window {
		if err := replaceFile(
			agent,
			[]byte(core.LaunchAgent(agentArgs(program, false, command))),
		); err != nil {
			return err
		}
		_, err := removeIfThere(command)
		return err
	}
	if err := replaceFile(command, []byte(core.RunCommand(program))); err != nil {
		return err
	}
	// Terminal runs only a script it may run; it stays the user's alone.
	if err := os.Chmod(command, 0o700); err != nil { //nolint:gosec // G302: as said above.
		return fmt.Errorf("make %s runnable: %w", command, err)
	}
	return replaceFile(agent, []byte(core.LaunchAgent(agentArgs(program, true, command))))
}

// loginNow says what starts redit-local run at login: the LaunchAgent, and
// for window its script, which must be what login on would write now.
func loginNow(program string, window bool) (loginState, error) {
	agent, command, err := loginFiles()
	if err != nil {
		return loginOff, err
	}
	text, err := os.ReadFile(agent) //nolint:gosec // G304: redit-local's own LaunchAgent.
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return loginOff, nil
	case err != nil:
		return loginOff, fmt.Errorf("read %s: %w", agent, err)
	case string(text) != core.LaunchAgent(agentArgs(program, window, command)):
		return loginStale, nil
	}
	if window {
		script, err := os.ReadFile(command) //nolint:gosec // G304: redit-local's own script.
		if err != nil || string(script) != core.RunCommand(program) {
			return loginStale, nil //nolint:nilerr // a script missing or changed is stale
		}
	}
	if loginItemOff(agent) {
		return loginSwitchedOff, nil
	}
	return loginCurrent, nil
}

// stopAtLogin removes the LaunchAgent, then its script, and says whether
// there was an agent; it returns the problem line for the first that cannot
// be removed. An agent that launchd loaded at this login stays loaded until
// logout, but it runs only at load, so nothing starts again.
func stopAtLogin() (wasOn bool, problem string) {
	agent, command, err := loginFiles()
	if err == nil {
		wasOn, err = removeIfThere(agent)
	}
	if err == nil {
		_, err = removeIfThere(command)
	}
	if err != nil {
		return false, loginProblem(err, false, command)
	}
	return wasOn, ""
}
