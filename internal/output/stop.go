package output

// The lines of redit-local stop, and of redit-local run when it is asked to
// stop.

// The ways to stop redit-local run by hand, for StopOther and StopStillRuns.
const (
	StopHintWindows = "Task Manager, or with taskkill /f /im redit-local.exe"
	StopHintOther   = "pkill -x redit-local"
)

// HelperStopping says redit-local run stops as redit-local stop asked: now,
// with any open files' copies kept, or once the open files end.
func HelperStopping(names []string, waits bool) string {
	switch {
	case len(names) == 0:
		return "Stopping: redit-local stop asked redit-local run to stop."
	case waits:
		return StopWaiting(names)
	default:
		return "Stopping: redit-local stop asked redit-local run to stop now, while " + List(
			names,
		) + " " +
			are(
				names,
			) + " open."
	}
}

// stoppedLine says redit-local run has stopped, on both sides of a stop.
const stoppedLine = "Stopped: redit-local run has stopped."

// StopDone says redit-local run has stopped, and where the copies of the
// files that were open stay.
func StopDone(names []string, sessions string) string {
	if len(names) == 0 {
		return stoppedLine
	}
	copies := " Your edited copies of " + List(names) + " stay in " + sessions + " for 14 days."
	return stoppedLine + copies
}

// StopWaiting says redit-local run stops once the open files end.
func StopWaiting(names []string) string {
	return "Stopping: redit-local run stops once " + List(names) + " " + are(names) +
		" applied or cancelled in the SSH terminal, and opens no new files until then."
}

// StopRefused says redit-local run did not stop because files are open, and
// how to go on.
func StopRefused(names []string, settingsFile string) string {
	return problem(
		List(names)+" "+are(names)+" open in your editor, so redit-local run did not stop",
		"Apply or cancel them in the SSH terminal, then run redit-local stop again, or set stop in "+
			settingsFile+` to "wait" or "now".`,
	)
}

// StopNotRunning says no redit-local run answers, so there is none to stop.
func StopNotRunning(port int) string {
	return "Not running: nothing answers on port " + itoa(
		port,
	) + ", so there is no redit-local run to stop."
}

// StopOther says the redit-local run on the port does not know redit-local
// stop, being another version, and how to stop it by hand.
func StopOther(port int, hint string) string {
	return problem(
		"the redit-local run on port "+itoa(
			port,
		)+" is another version, which redit-local stop cannot stop",
		"Stop it with "+hint+", then start this one.",
	)
}

// StopStillRuns says redit-local run said it would stop but did not end in
// time, and how to stop it by hand.
func StopStillRuns(port, seconds int, hint string) string {
	return problem(
		"redit-local run on port "+itoa(port)+" said it would stop, but still runs after "+
			itoa(seconds)+" seconds",
		"Run redit-local log to see why, or stop it with "+hint+".",
	)
}

// StopUnexpected says redit-local run answered a stop with a message that
// is no answer to it.
func StopUnexpected(port int, answer string) string {
	return problem(
		"redit-local run on port "+itoa(port)+" answered redit-local stop with a "+answer+
			" message, which is no answer to it",
		"Run redit-local stop again, or redit-local doctor to check redit-local run.",
	)
}

// StopFailed says redit-local stop could not ask redit-local run to stop.
func StopFailed(port int, err error) string {
	return problem(
		"redit-local could not ask redit-local run on port "+itoa(port)+" to stop: "+reason(err),
		"Run redit-local stop again, or redit-local doctor to check redit-local run.",
	)
}

// FromServer names each file with the server it came from, when it gave its
// name, as "hosts from web1", so files of the same name from two servers are
// told apart.
func FromServer(names []string, host string) []string {
	named := make([]string, len(names))
	for i, name := range names {
		named[i] = name + server("from", host)
	}
	return named
}

// HelperHasStopped says redit-local run has stopped as redit-local stop asked.
func HelperHasStopped() string {
	return stoppedLine
}

// HelperNotOpenedStopping says redit-local run opened no files because it is
// stopping.
func HelperNotOpenedStopping(names []string, host string) string {
	return problem(
		"redit-local run is stopping, so it did not open "+List(FromServer(names, host)),
		"Start redit-local run again once it has stopped, then run redit again.",
	)
}

// HelperNotOpenedTooMany says redit-local run opened no files because as
// many sessions as it takes at once are open already.
func HelperNotOpenedTooMany(names []string, host string, sessions int) string {
	return problem(
		"redit-local run did not open "+List(FromServer(names, host))+", because it already runs "+
			itoa(sessions)+" sessions, the most it runs at once",
		"Apply or cancel some of them in their SSH terminals, then run redit again.",
	)
}

// HelperNotOpenedDropped says the helper refused a session because many
// sessions whose connection dropped left their copies, as a server that
// misuses the key would, and where they are.
func HelperNotOpenedDropped(names []string, host string, dropped int, folder string) string {
	return problem(
		"redit-local run did not open "+List(FromServer(names, host))+", because "+itoa(dropped)+
			" sessions whose connection dropped have left their copies, the most it allows before it opens more",
		"Look at the session folders in "+folder+" that hold a file named dropped, delete those you do not "+
			"need, then run redit again; each goes by itself 14 days after it was made.",
	)
}

// HelperNotOpenedTooFast says the helper refused a session because as many
// began in the last minute as it lets in, which a server misusing this
// computer's key would cause; it is said once each time the limit is reached.
func HelperNotOpenedTooFast(names []string, host string, perMinute int) string {
	return problem(
		"redit-local run did not open "+List(FromServer(names, host))+", because "+itoa(perMinute)+
			" sessions began in the last minute, the most it allows in a minute; a server may be misusing "+
			"this computer's key",
		"Wait a minute, then run redit again; this line comes at most once a minute. If you did not start those "+
			"sessions, the Opened lines before this one name their servers.",
	)
}

// HelperStopRefused says a program that holds the key, but not this run's
// stop secret, asked redit-local run to stop: redit-local stop of another
// user or other folders, or a program on a server.
func HelperStopRefused() string {
	return problem(
		"a program asked redit-local run to stop without the secret in its stop file, and was refused",
		"It may have come from one of your servers, which hold this computer's key but never the stop "+
			"file. If it was you, run redit-local stop as the user who started redit-local run.",
	)
}

// StopFileNotWritten says redit-local run could not write its stop secret,
// so redit-local stop cannot stop it, and how to stop it instead.
func StopFileNotWritten(file string, err error, hint string) string {
	return problem(
		"redit-local could not write its stop file "+file+": "+reason(err)+
			", so redit-local stop cannot stop this run",
		"Stop it with Ctrl+C in its window, or with "+hint+".",
	)
}

// StopNoSecret says redit-local stop cannot read the stop file of the
// redit-local run that answers, and how to stop it instead.
func StopNoSecret(file string, err error, hint string) string {
	return problem(
		"redit-local stop cannot read the stop file "+file+": "+reason(err),
		"A redit-local run started before redit-local stop existed has none; stop it with "+hint+".",
	)
}

// StopSecretRefused says redit-local run did not take the stop file's
// secret, as one started with other folders does, and how to stop it.
func StopSecretRefused(port int, file, hint string) string {
	return problem(
		"redit-local run on port "+itoa(port)+" did not take the secret in "+file+
			", so it was started with other folders or by another user",
		"Stop it with "+hint+".",
	)
}

// StopWrongKey says the program on the port does not hold this computer's
// key, so redit-local stop does not ask it anything.
func StopWrongKey(port int, hint string) string {
	return problem(
		"the program on port "+itoa(
			port,
		)+" does not hold this computer's key, so redit-local stop "+
			"cannot stop it",
		"If it is a redit-local run with another key, stop it with "+hint+".",
	)
}
