package output

import (
	"github.com/orderofdan/redit/internal/proto"
)

// The lines redit-local doctor prints: one for each check, OK when it is
// fine, or a problem with how to fix it.

// runSetupFor is the next step when a server needs setup.
func runSetupFor(host string) string {
	return "Run: redit-local setup " + host
}

// DoctorSettings says the settings file is fine, or that there is none and
// the defaults are used.
func DoctorSettings(file string, exists bool) string {
	if !exists {
		return "OK: there is no settings file at " + file + ", so redit-local uses its defaults."
	}
	return "OK: the settings in " + file + " are valid."
}

// DoctorEditor says which editor redit-local opens files in, and where it is.
func DoctorEditor(editor, program string) string {
	return "OK: redit-local opens files in " + editor + ", at " + program + "."
}

// DoctorKey says where this computer's key is.
func DoctorKey(file string) string {
	return "OK: this computer's key is at " + file + "."
}

// DoctorSessions says how many sessions redit-local keeps, in the words
// redit-local sessions uses, and about how much they hold, and points at
// redit-local sessions, which lists them; redit-local run removes each 14
// days after it was made or last opened again (RD-65.7, RD-73, RD-78).
func DoctorSessions(folder string, count int, size int64) string {
	if count == 0 {
		return noSessions(folder)
	}
	verb, them, each := " are", "them", "each"
	if count == 1 {
		verb, them, each = " is", "it", "it"
	}
	return "OK: " + sessionCount(
		count,
	) + verb + " kept in " + folder + ", holding " + proto.SizeAbout(
		size,
	) +
		"; redit-local sessions lists " + them + ", and redit-local run removes " + each +
		" 14 days after it was made or last opened again."
}

// DoctorSessionsUnreadable says doctor could not read the sessions folder.
func DoctorSessionsUnreadable(folder string, err error) string {
	return problem("redit-local doctor could not read "+folder+" ("+reason(err)+")",
		"Check that it is a folder of yours that you may open.")
}

// DoctorHelper says redit-local run answers with this computer's key.
func DoctorHelper(port int) string {
	return "OK: redit-local run answers on port " + itoa(port) + "."
}

// DoctorHelperNotRunning says nothing listens on the port, and how to start
// redit-local run.
func DoctorHelperNotRunning(port int) string {
	return problem("redit-local run is not running: nothing answers on port "+itoa(port),
		"Start it in a window of its own with: redit-local run")
}

// DoctorHelperWrongKey says a program on the port answered without this
// computer's key: another redit-local with another key, or something else.
func DoctorHelperWrongKey(port int) string {
	return problem("the program on port "+itoa(port)+" does not hold this computer's key",
		"Stop it, and start redit-local run again in a window of its own.")
}

// DoctorHelperVersion says redit-local run speaks another protocol version
// than this redit-local, as an old one left running after an update does.
func DoctorHelperVersion(port int, e *proto.VersionError) string {
	return problem("redit-local run on port "+itoa(port)+" speaks protocol version "+itoa(e.Theirs)+
		" and this redit-local version "+itoa(e.Ours),
		"Stop that redit-local run and start this one, or update the older of the two.")
}

// DoctorPortUnknown says the checks that need the port wait for the settings.
func DoctorPortUnknown(settingsFile string) string {
	return "Skipped: the checks of redit-local run and the servers' forwards, which need the port, " +
		"until the settings in " + settingsFile + " are fixed."
}

// DoctorConfigUnreadable says the SSH config cannot be read.
func DoctorConfigUnreadable(configFile string, err error) string {
	return problem("doctor cannot read the SSH config "+configFile+" ("+reason(err)+")",
		"Check that you can open it, then run doctor again.")
}

// DoctorNoServers says the SSH config has no server set up for redit.
func DoctorNoServers(configFile string) string {
	return problem("no server is set up for Redit in "+configFile,
		"Run redit-local setup HOST for each server, where HOST is the name you type after ssh.")
}

// DoctorForward says ssh forwards this computer's socket on the server to
// the helper's port.
func DoctorForward(host string, port int) string {
	return "OK: ssh " + host + " forwards this computer's socket to port " + itoa(port) + "."
}

// DoctorNoForward says ssh does not forward this computer's socket on the
// server to the helper's port, and how to fix it.
func DoctorNoForward(host string, port int) string {
	return problem("ssh "+host+" does not forward this computer's socket to port "+itoa(port)+
		"; an earlier Host block may set another forward, or the port has changed", runSetupFor(host))
}

// ResolveFailed says ssh -G could not read the settings for a host.
func ResolveFailed(host, said string) string {
	what := "ssh could not read its settings for " + host
	if said != "" {
		what += ": " + said
	}
	return problem(what, "Check that ssh "+host+" works in this terminal.")
}

// DoctorServerReady says a server is set up for redit and needs no change.
func DoctorServerReady(host string) string {
	return "OK: " + host + " is set up for Redit; nothing needs to change."
}

// DoctorCannotSetUp says a server needs a change setup cannot make, which a
// Skipped line above names with what to do instead.
func DoctorCannotSetUp(host string) string {
	return problem(host+" needs a change setup cannot make", "Do what the Skipped line above says.")
}

// DoctorServerSkipped says the server is not checked until this computer's
// settings are fixed.
func DoctorServerSkipped(host string) string {
	return "Skipped: checking " + host + ", until this computer's settings are fixed."
}

// DoctorCancelled says doctor was stopped; it changes nothing either way.
func DoctorCancelled() string {
	return "Cancelled: doctor stopped; it changed nothing."
}

// DoctorNeedsSetup says a server needs the changes listed above it.
func DoctorNeedsSetup(host string) string {
	return problem(host+" needs the changes above", runSetupFor(host))
}

// DoctorUsage says doctor takes at most one server.
func DoctorUsage() string {
	return problem(
		"doctor takes at most one server",
		"Run redit-local doctor to check this computer, or redit-local doctor HOST to check a server too.",
	)
}

// DoctorDone ends the checks: all fine, or how many problems there are.
func DoctorDone(problems int) string {
	switch problems {
	case 0:
		return "Done: every check is OK."
	case 1:
		return "Done: one check found a problem, said above."
	default:
		return "Done: " + itoa(problems) + " checks found problems, said above."
	}
}
