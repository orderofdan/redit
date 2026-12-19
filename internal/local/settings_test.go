package local

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/orderofdan/redit/internal/output"
)

// writeSettings writes a settings file in a new temporary folder.
func writeSettings(t *testing.T, content string) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "settings.toml")
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestLoadSettings(t *testing.T) {
	t.Parallel()
	command := "editor_command = ['C:\\Tools\\ed.exe', '--wait']\n"
	got, err := LoadSettings(writeSettings(t, "port = 2345\n"+command))
	if err != nil || got.Port != 2345 || got.Editor != "" ||
		!slices.Equal(got.EditorCommand, []string{`C:\Tools\ed.exe`, "--wait"}) {
		t.Errorf("a port and a command: %+v, %v", got, err)
	}
	if defaultEditor == "" {
		t.Skip("no default editor on this system until M3")
	}
	for _, file := range []string{writeSettings(t, ""), filepath.Join(t.TempDir(), "missing.toml")} {
		if got, err := LoadSettings(
			file,
		); err != nil || got.Port != DefaultPort ||
			got.Editor != defaultEditor {
			t.Errorf("%s: %+v, %v; want the defaults", file, got, err)
		}
	}
}

// Settings redit-local cannot use are refused with what is wrong.
func TestLoadSettingsRefuses(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, content string
		want          SettingsError
	}{
		{
			"unknown keys",
			"port = 1\nedtor = 'x'\n[extra]\nk = 1\n",
			SettingsError{Kind: SettingsUnknownKeys, Keys: []string{"edtor", "extra"}},
		},
		{
			"another case",
			"Port = 1\n",
			SettingsError{Kind: SettingsUnknownKeys, Keys: []string{"Port"}},
		},
		{
			"two cases",
			"port = 1\nPORT = 2\n",
			SettingsError{Kind: SettingsUnknownKeys, Keys: []string{"PORT"}},
		},
		{
			"an array of tables",
			"[[extra]]\nk = 1\n",
			SettingsError{Kind: SettingsUnknownKeys, Keys: []string{"extra"}},
		},
		{
			"an inline table",
			"extra = {k = 1}\n",
			SettingsError{Kind: SettingsUnknownKeys, Keys: []string{"extra"}},
		},
		{
			"port as text",
			"port = 'high'\n",
			SettingsError{Kind: SettingsWrongType, Key: "port", Found: "text"},
		},
		{
			"port as a table",
			"[port]\nk = 1\n",
			SettingsError{Kind: SettingsWrongType, Key: "port", Found: "a table"},
		},
		{
			"editor as a number",
			"editor = 5\n",
			SettingsError{Kind: SettingsWrongType, Key: "editor", Found: "a whole number"},
		},
		{
			"command as text",
			"editor_command = 'ed'\n",
			SettingsError{Kind: SettingsWrongType, Key: "editor_command", Found: "text"},
		},
		{
			"command with a number",
			"editor_command = ['ed', 5]\n",
			SettingsError{Kind: SettingsWrongType, Key: "editor_command", Found: "a list"},
		},
		{"port too high", "port = 70000\n", SettingsError{Kind: SettingsBadPort, Value: "70000"}},
		{"port zero", "port = 0\n", SettingsError{Kind: SettingsBadPort, Value: "0"}},
		{"unknown rule", "editor = 'vi'\n", SettingsError{Kind: SettingsUnknownRule, Value: "vi"}},
		{"empty rule", "editor = ''\n", SettingsError{Kind: SettingsUnknownRule, Value: ""}},
		{"empty command", "editor_command = []\n", SettingsError{Kind: SettingsEmptyCommand}},
		{"no program", "editor_command = ['', '-x']\n", SettingsError{Kind: SettingsEmptyCommand}},
		{"not TOML", "port = \n", SettingsError{Kind: SettingsNotTOML, Line: 1}},
	}
	if Rule("notepad") != nil {
		tests = append(tests, struct {
			name, content string
			want          SettingsError
		}{"both editors", "editor = 'notepad'\neditor_command = ['x']\n", SettingsError{Kind: SettingsBothEditors}})
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			file := writeSettings(t, tt.content)
			_, err := LoadSettings(file)
			var got *SettingsError
			if !errors.As(err, &got) {
				t.Fatalf("error %v, want a SettingsError", err)
			}
			want := tt.want
			want.File, got.Err = file, nil
			if fmt.Sprintf("%+v", *got) != fmt.Sprintf("%+v", want) {
				t.Errorf("got %+v, want %+v", *got, want)
			}
		})
	}
}

// Without a settings file, a system with no default editor says to set one.
func TestNoEditor(t *testing.T) {
	t.Parallel()
	if defaultEditor != "" {
		t.Skip("this system has a default editor")
	}
	file := filepath.Join(t.TempDir(), "missing.toml")
	var got *SettingsError
	if _, err := LoadSettings(file); !errors.As(err, &got) || got.Kind != SettingsNoEditor {
		t.Errorf("error %v, want SettingsNoEditor", err)
	}
	// The port still comes back, for setup, which needs no editor.
	settings, err := LoadSettings(writeSettings(t, "port = 2345\n"))
	if !errors.As(err, &got) || got.Kind != SettingsNoEditor || settings.Port != 2345 {
		t.Errorf("settings %+v, error %v; want port 2345 with SettingsNoEditor", settings, err)
	}
}

// Each kind of settings problem has its own line.
func TestSettingsProblem(t *testing.T) {
	t.Parallel()
	const file = "s.toml"
	broken := errors.New("access is denied")
	tests := []struct {
		err  SettingsError
		want string
	}{
		{
			SettingsError{Kind: SettingsUnreadable, Err: broken},
			output.SettingsUnreadable(file, broken),
		},
		{SettingsError{Kind: SettingsNotTOML, Line: 3}, output.SettingsNotTOML(file, 3)},
		{
			SettingsError{Kind: SettingsUnknownKeys, Keys: []string{"a"}},
			output.SettingsUnknownKeys(file, []string{"a"}),
		},
		{
			SettingsError{Kind: SettingsWrongType, Key: "port", Found: "text"},
			output.SettingsWrongType(file, "port", "text"),
		},
		{SettingsError{Kind: SettingsBadPort, Value: "0"}, output.SettingsBadPort(file, "0")},
		{SettingsError{Kind: SettingsBothEditors}, output.SettingsBothEditors(file)},
		{
			SettingsError{Kind: SettingsUnknownRule, Value: "vi"},
			output.SettingsUnknownRule(file, "vi", RuleNames()),
		},
		{SettingsError{Kind: SettingsEmptyCommand}, output.SettingsEmptyCommand(file)},
		{SettingsError{Kind: SettingsNoEditor}, output.SettingsNoEditor(file)},
	}
	for _, tt := range tests {
		tt.err.File = file
		if got := tt.err.Problem(); got != tt.want {
			t.Errorf("kind %d: got %q, want %q", tt.err.Kind, got, tt.want)
		}
	}
	if text := (&SettingsError{File: file, Kind: SettingsBadPort, Value: "0"}).Error(); !strings.Contains(
		text,
		"s.toml",
	) {
		t.Errorf("Error() = %q", text)
	}
}
