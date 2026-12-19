package local

import "testing"

// On macOS both live in ~/Library/Application Support.
func TestPlacesOnMac(t *testing.T) {
	t.Setenv("HOME", "/Users/u")
	if root, err := SessionsRoot(); err != nil ||
		root != "/Users/u/Library/Application Support/redit/sessions" {
		t.Errorf("sessions root %s, %v", root, err)
	}
	if file, err := SettingsFile(); err != nil ||
		file != "/Users/u/Library/Application Support/redit/settings.toml" {
		t.Errorf("settings file %s, %v", file, err)
	}
}
