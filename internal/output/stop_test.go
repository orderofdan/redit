package output

import (
	"errors"
	"slices"
	"testing"
)

func TestStopLines(t *testing.T) {
	t.Parallel()
	one, two := []string{"hosts"}, []string{"hosts", "crontab"}
	sessions := `C:\Users\u\AppData\Local\redit\sessions`
	checkLines(t, []lineTest{
		{
			"helper stopping",
			HelperStopping(nil, false),
			"Stopping: redit-local stop asked redit-local run to stop.",
		},
		{"helper waiting", HelperStopping(two, true), StopWaiting(two)},
		{
			"helper stopping now",
			HelperStopping(one, false),
			"Stopping: redit-local stop asked redit-local run to stop now, while hosts is open.",
		},
		{"stopped", StopDone(nil, sessions), "Stopped: redit-local run has stopped."},
		{
			"stopped with copies",
			StopDone(two, sessions),
			"Stopped: redit-local run has stopped. Your edited copies of hosts and crontab stay in " +
				sessions + " for 14 days.",
		},
		{
			"waiting",
			StopWaiting(one),
			"Stopping: redit-local run stops once hosts is applied or cancelled in the SSH terminal, and " +
				"opens no new files until then.",
		},
		{
			"refused",
			StopRefused(two, "/s.toml"),
			"Problem: hosts and crontab are open in your editor, so redit-local run did not stop. Apply or " +
				`cancel them in the SSH terminal, then run redit-local stop again, or set stop in /s.toml to "wait" ` +
				`or "now".`,
		},
		{
			"not running",
			StopNotRunning(23348),
			"Not running: nothing answers on port 23348, so there is no redit-local run to stop.",
		},
		{
			"another version on Windows",
			StopOther(23348, StopHintWindows),
			"Problem: the redit-local run on port 23348 is another version, which redit-local stop cannot " +
				"stop. Stop it with Task Manager, or with taskkill /f /im redit-local.exe, then start this one.",
		},
		{
			"still runs",
			StopStillRuns(23348, 15, StopHintOther),
			"Problem: redit-local run on port 23348 said it would stop, but still runs after 15 seconds. " +
				"Run redit-local log to see why, or stop it with pkill -x redit-local.",
		},
		{
			"failed",
			StopFailed(23348, errors.New("connection reset")),
			"Problem: redit-local could not ask redit-local run on port 23348 to stop: connection reset. " +
				"Run redit-local stop again, or redit-local doctor to check redit-local run.",
		},
		{"helper stopped", HelperHasStopped(), "Stopped: redit-local run has stopped."},
		{
			"not opened while stopping",
			HelperNotOpenedStopping(two, "web1"),
			"Problem: redit-local run is stopping, so it did not open hosts from web1 and crontab from web1. " +
				"Start redit-local run again once it has stopped, then run redit again.",
		},
		{
			"not opened, dropped",
			HelperNotOpenedDropped(
				[]string{"hosts"},
				"web1",
				100,
				"/home/u/.local/state/redit/sessions",
			),
			"Problem: redit-local run did not open hosts from web1, because 100 sessions whose connection dropped " +
				"have left their copies, the most it allows before it opens more. Look at the session folders in " +
				"/home/u/.local/state/redit/sessions that hold a file named dropped, delete those you do not need, " +
				"then run redit again; each goes by itself 14 days after it was made.",
		},
		{
			"not opened, too fast",
			HelperNotOpenedTooFast([]string{"hosts"}, "web1", 20),
			"Problem: redit-local run did not open hosts from web1, because 20 sessions began in the last minute, the " +
				"most it allows in a minute; a server may be misusing this computer's key. Wait a minute, then run " +
				"redit again; this line comes at most once a minute. If you did not start those sessions, the Opened " +
				"lines before this one name their servers.",
		},
		{
			"not opened with too many sessions",
			HelperNotOpenedTooMany(one, "web1", 20),
			"Problem: redit-local run did not open hosts from web1, because it already runs 20 sessions, the most " +
				"it runs at once. Apply or cancel some of them in their SSH terminals, then run redit again.",
		},
		{
			"stop refused without the secret",
			HelperStopRefused(),
			"Problem: a program asked redit-local run to stop without the secret in its stop file, and was " +
				"refused. It may have come from one of your servers, which hold this computer's key but never " +
				"the stop file. If it was you, run redit-local stop as the user who started redit-local run.",
		},
		{
			"unexpected answer",
			StopUnexpected(23348, "closed"),
			"Problem: redit-local run on port 23348 answered redit-local stop with a closed message, which is " +
				"no answer to it. Run redit-local stop again, or redit-local doctor to check redit-local run.",
		},
		{
			"stop file not written",
			StopFileNotWritten(
				`C:\l\redit-local.stop`,
				errors.New("access is denied"),
				StopHintWindows,
			),
			`Problem: redit-local could not write its stop file C:\l\redit-local.stop: access is denied, so ` +
				"redit-local stop cannot stop this run. Stop it with Ctrl+C in its window, or with Task Manager, " +
				"or with taskkill /f /im redit-local.exe.",
		},
		{
			"no stop file",
			StopNoSecret(
				"/l/redit-local.stop",
				errors.New("no such file or directory"),
				StopHintOther,
			),
			"Problem: redit-local stop cannot read the stop file /l/redit-local.stop: no such file or directory. " +
				"A redit-local run started before redit-local stop existed has none; stop it with pkill -x " +
				"redit-local.",
		},
		{
			"secret refused",
			StopSecretRefused(23348, "/l/redit-local.stop", StopHintOther),
			"Problem: redit-local run on port 23348 did not take the secret in /l/redit-local.stop, so it was " +
				"started with other folders or by another user. Stop it with pkill -x redit-local.",
		},
		{
			"another key",
			StopWrongKey(23348, StopHintOther),
			"Problem: the program on port 23348 does not hold this computer's key, so redit-local stop cannot " +
				"stop it. If it is a redit-local run with another key, stop it with pkill -x redit-local.",
		},
	})
}

func TestFromServer(t *testing.T) {
	t.Parallel()
	got := FromServer([]string{"hosts", "crontab"}, "web1")
	if want := []string{"hosts from web1", "crontab from web1"}; !slices.Equal(got, want) {
		t.Errorf("FromServer = %q, want %q", got, want)
	}
	if got := FromServer([]string{"hosts"}, ""); !slices.Equal(got, []string{"hosts"}) {
		t.Errorf("without a host: %q", got)
	}
}
