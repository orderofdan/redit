package core

import (
	"strings"
	"testing"
)

// The LaunchAgent runs its arguments once at login, with each argument as
// XML text.
func TestLaunchAgent(t *testing.T) {
	t.Parallel()
	got := LaunchAgent([]string{"/Users/u/R&D <tools>/redit-local", "run"})
	want := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>redit.redit-local</string>
	<key>ProgramArguments</key>
	<array>
		<string>/Users/u/R&amp;D &lt;tools&gt;/redit-local</string>
		<string>run</string>
	</array>
	<key>RunAtLoad</key>
	<true/>
	<key>LimitLoadToSessionType</key>
	<string>Aqua</string>
	<key>ProcessType</key>
	<string>Interactive</string>
</dict>
</plist>
`
	if got != want {
		t.Errorf("LaunchAgent gave\n%s\nwant\n%s", got, want)
	}
	if strings.Contains(LaunchAgent([]string{"a\x01b"}), "\x01") {
		t.Error("a control character reached the property list")
	}
}

func TestRunCommand(t *testing.T) {
	t.Parallel()
	for program, want := range map[string]string{
		"/usr/local/bin/redit-local":    "#!/bin/sh\nexec /usr/local/bin/redit-local run\n",
		"/Users/u/My Tools/redit-local": "#!/bin/sh\nexec '/Users/u/My Tools/redit-local' run\n",
	} {
		if got := RunCommand(program); got != want {
			t.Errorf("RunCommand(%q) = %q, want %q", program, got, want)
		}
	}
}

// Only requiresApproval is the Login Items switch off.
func TestLoginItemOff(t *testing.T) {
	t.Parallel()
	for printed, want := range map[string]bool{"2\n": true, "2": true, "1\n": false, "0\n": false, "3\n": false, "": false} {
		if got := LoginItemOff(printed); got != want {
			t.Errorf("%q: %v, want %v", printed, got, want)
		}
	}
}
