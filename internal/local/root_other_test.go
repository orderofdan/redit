//go:build !windows && !darwin

package local

import "testing"

// The sessions follow XDG_STATE_HOME when it is an absolute path, and
// ~/.local/state otherwise; the settings follow XDG_CONFIG_HOME.
func TestPlacesOnLinux(t *testing.T) {
	t.Setenv("HOME", "/home/u")
	t.Setenv("XDG_CONFIG_HOME", "/cfg")
	tests := []struct{ state, want string }{
		{"/state", "/state/redit/sessions"},
		{"relative/state", "/home/u/.local/state/redit/sessions"},
		{"", "/home/u/.local/state/redit/sessions"},
	}
	for _, tt := range tests {
		t.Setenv("XDG_STATE_HOME", tt.state)
		if root, err := SessionsRoot(); err != nil || root != tt.want {
			t.Errorf("XDG_STATE_HOME %q: %s, %v; want %s", tt.state, root, err, tt.want)
		}
	}
	if file, err := SettingsFile(); err != nil || file != "/cfg/redit/settings.toml" {
		t.Errorf("settings file %s, %v", file, err)
	}
}
