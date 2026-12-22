package core

import (
	"encoding/xml"
	"strings"
)

// LaunchAgentLabel names redit-local's LaunchAgent on macOS; its file is
// named after it.
const LaunchAgentLabel = "redit.redit-local"

// LaunchAgent is the property list of redit-local's LaunchAgent: it runs
// args once as the user logs in to the desktop (an Aqua session), and never
// again on its own, as Windows' Run key does, so neither a problem at start
// nor redit-local stop makes launchd start it again
// (docs/research/login-and-notifications.md, decision 0012).
func LaunchAgent(args []string) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" +
		`<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">` + "\n" +
		`<plist version="1.0">` + "\n<dict>\n")
	b.WriteString("\t<key>Label</key>\n\t<string>" + LaunchAgentLabel + "</string>\n")
	b.WriteString("\t<key>ProgramArguments</key>\n\t<array>\n")
	for _, arg := range args {
		b.WriteString("\t\t<string>" + xmlText(arg) + "</string>\n")
	}
	b.WriteString("\t</array>\n")
	b.WriteString("\t<key>RunAtLoad</key>\n\t<true/>\n")
	b.WriteString("\t<key>LimitLoadToSessionType</key>\n\t<string>Aqua</string>\n")
	b.WriteString("\t<key>ProcessType</key>\n\t<string>Interactive</string>\n")
	b.WriteString("</dict>\n</plist>\n")
	return b.String()
}

// xmlText is s as XML text: &, < and > escaped, and characters XML cannot
// hold replaced.
func xmlText(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s)) // a strings.Builder takes every write
	return b.String()
}

// RunCommand is the script Terminal runs for login = "window" on macOS: it
// replaces itself with program run, so the window is the helper's.
func RunCommand(program string) string {
	return "#!/bin/sh\nexec " + ShellQuote(program) + " run\n"
}

// LoginItemScript is the JavaScript for Automation that osascript runs to
// read macOS's Login Items switch for a LaunchAgent, given the agent's path:
// the status SMAppService gives for a property list that is not in an app,
// which Apple documents for this, on macOS 13 and later; no administrator
// rights are needed (RD-45).
const LoginItemScript = `ObjC.import('ServiceManagement');
function run(argv) { return $.SMAppService.statusForLegacyURL($.NSURL.fileURLWithPath(argv[0])); }`

// LoginItemOff reads what LoginItemScript printed: requiresApproval, 2, is
// the switch off. Anything else, enabled or a status it does not know, is
// not taken as off, so a system where it cannot be read is not said to have
// it off.
func LoginItemOff(printed string) bool {
	return strings.TrimSpace(printed) == "2"
}
