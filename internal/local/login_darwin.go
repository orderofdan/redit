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

// commandName is the script Terminal runs for login = "window", beside the
// settings file.
const commandName = "redit-local.command"

// openTerminal is the command the LaunchAgent runs for login = "window",
// before the script: open, keeping Terminal in the background (-g) and
// hidden (-j) (docs/research/login-and-notifications.md).
var openTerminal = []string{"/usr/bin/open", "-g", "-j", "-a", "Terminal"}

// agentsHome is the home folder whose Library/LaunchAgents login writes;
// tests replace it, so they never write the user's own.
var agentsHome = os.UserHomeDir

// loginHere is empty: redit-local login works on macOS.
func loginHere() string {
	return ""
}

// loginFiles are the LaunchAgent's property list and the script for
// Terminal, beside the settings file.
func loginFiles() (agent, command string, err error) {
	home, err := agentsHome()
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

// writeLogin writes the script for window, then the agent; without window
// it removes the script only once the agent no longer runs it.
func writeLogin(program string, window bool, agent, command string) error {
	if !window {
		if err := replaceFile(
			agent,
			[]byte(core.LaunchAgent([]string{program, "run"})),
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
	return replaceFile(agent, []byte(core.LaunchAgent(append(slices.Clone(openTerminal), command))))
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

// removeIfThere removes file, when it is there, and says whether it was.
func removeIfThere(file string) (bool, error) {
	err := os.Remove(file)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	case err != nil:
		return false, fmt.Errorf("remove %s: %w", file, err)
	}
	return true, nil
}
