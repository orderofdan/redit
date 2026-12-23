package local

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"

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
	if err != nil || got.Port != 2345 || got.Editor != "" || got.WindowPerFile ||
		!slices.Equal(got.EditorCommand, []string{`C:\Tools\ed.exe`, "--wait"}) {
		t.Errorf("a port and a command: %+v, %v", got, err)
	}
	if got, err := LoadSettings(
		writeSettings(t, command+"editor_waits = true\n"),
	); err != nil ||
		!got.EditorWaits ||
		!got.ChosenEditor().waits {
		t.Errorf("editor_waits: %+v, %v", got, err)
	}
	for several, want := range map[string]bool{"tabs": false, "windows": true} {
		got, err := LoadSettings(writeSettings(t, "several_files = '"+several+"'\n"+command))
		if err != nil || got.WindowPerFile != want {
			t.Errorf("several_files %s: %+v, %v", several, got, err)
		}
	}
	for text, want := range map[string]string{
		"": notifyProblems, "notifications = 'all'\n": notifyAll, "notifications = 'none'\n": notifyNone,
	} {
		got, err := LoadSettings(writeSettings(t, text+command))
		if err != nil || got.Notifications != want {
			t.Errorf("%q: %+v, %v; want notifications %s", text, got, err, want)
		}
	}
	for text, want := range map[string]string{
		"": stopRefuse, "stop = 'wait'\n": stopWait, "stop = 'now'\n": stopNow,
	} {
		got, err := LoadSettings(writeSettings(t, text+command))
		if err != nil || got.Stop != want {
			t.Errorf("%q: %+v, %v; want stop %s", text, got, err, want)
		}
	}
	for text, want := range map[string]string{"": loginHidden, "login = 'window'\n": loginWindow} {
		got, err := LoadSettings(writeSettings(t, text+command))
		if err != nil || got.Login != want {
			t.Errorf("%q: %+v, %v; want login %s", text, got, err, want)
		}
	}
	for _, file := range []string{writeSettings(t, ""), filepath.Join(t.TempDir(), "missing.toml")} {
		got, err := loadSettings(file, notepadSystem)
		if err != nil || got.Port != DefaultPort || got.Editor != "" ||
			got.ChosenEditor().Name != "notepad" {
			t.Errorf(
				"%s: %+v, %v; want the default port, no editor chosen, and the default rule used",
				file,
				got,
				err,
			)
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
		{
			"several files as a number",
			"several_files = 2\n",
			SettingsError{Kind: SettingsWrongType, Key: "several_files", Found: "a whole number"},
		},
		{
			"several files in another case",
			"several_files = 'Tabs'\n",
			SettingsError{Kind: SettingsBadWord, Key: keySeveralFiles, Value: "Tabs"},
		},
		{
			"notifications as true",
			"notifications = true\n",
			SettingsError{Kind: SettingsWrongType, Key: "notifications", Found: "true or false"},
		},
		{
			"stop unknown",
			"stop = 'later'\n",
			SettingsError{Kind: SettingsBadWord, Key: keyStop, Value: "later"},
		},
		{
			"login unknown",
			"login = 'minimized'\n",
			SettingsError{Kind: SettingsBadWord, Key: keyLogin, Value: "minimized"},
		},
		{
			"notifications unknown",
			"notifications = 'errors'\n",
			SettingsError{Kind: SettingsBadWord, Key: keyNotifications, Value: "errors"},
		},
		{
			"editor_waits as text",
			"editor_command = ['ed']\neditor_waits = 'yes'\n",
			SettingsError{Kind: SettingsWrongType, Key: "editor_waits", Found: "text"},
		},
		{
			"editor_waits without a command",
			"editor_waits = true\n",
			SettingsError{Kind: SettingsWaitsWithoutCommand},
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
	file := filepath.Join(t.TempDir(), "missing.toml")
	var got *SettingsError
	if _, err := loadSettings(
		file,
		noSystemEditor,
	); !errors.As(err, &got) ||
		got.Kind != SettingsNoEditor {
		t.Errorf("error %v, want SettingsNoEditor", err)
	}
	// The port still comes back, for setup, which needs no editor.
	settings, err := loadSettings(writeSettings(t, "port = 2345\n"), noSystemEditor)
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
			output.SettingsUnknownKeys(file, []string{"a"}, settingsKeys),
		},
		{
			SettingsError{Kind: SettingsWrongType, Key: "port", Found: "text"},
			output.SettingsWrongType(file, "port", "text"),
		},
		{SettingsError{Kind: SettingsBadPort, Value: "0"}, output.SettingsBadPort(file, "0")},
		{
			SettingsError{Kind: SettingsWaitsWithoutCommand},
			output.SettingsWaitsWithoutCommand(file),
		},
		{
			SettingsError{Kind: SettingsBadWord, Key: keySeveralFiles, Value: "x"},
			output.SettingsBadWord(file, "several_files", "x"),
		},
		{
			SettingsError{Kind: SettingsBadWord, Key: keyNotifications, Value: "x"},
			output.SettingsBadWord(file, "notifications", "x"),
		},
		{
			SettingsError{Kind: SettingsBadWord, Key: keyStop, Value: "x"},
			output.SettingsBadWord(file, "stop", "x"),
		},
		{
			SettingsError{Kind: SettingsBadWord, Key: keyLogin, Value: "x"},
			output.SettingsBadWord(file, "login", "x"),
		},
		{SettingsError{Kind: SettingsBothEditors}, output.SettingsBothEditors(file)},
		{
			SettingsError{Kind: SettingsUnknownRule, Value: "vi"},
			output.SettingsUnknownRule(file, "vi", RuleNames()),
		},
		{SettingsError{Kind: SettingsEmptyCommand}, output.SettingsEmptyCommand(file)},
		{
			SettingsError{Kind: SettingsNoEditor},
			output.SettingsNoEditor(file, len(InstalledEditors()) > 0),
		},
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

// The chosen editor is written to a new settings file in a new folder, or
// over an old one: the port is kept when it is not the default, and any
// editor or editor_command, even one that was wrong, is replaced. A file with
// another problem is left as it was. What is written reads back as chosen.
func TestSaveEditor(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, old, want string
		wantErr         bool
	}{
		{"no file", "", settingsHeader + "editor = \"notepad++\"\n", false},
		{
			"the default port",
			"port = 23348\neditor = 'notepad'\n",
			settingsHeader + "editor = \"notepad++\"\n",
			false,
		},
		{
			"another port and a command", "port = 2345\neditor_command = ['C:\\ed.exe']\n",
			settingsHeader + "port = 2345\neditor = \"notepad++\"\n", false,
		},
		{
			"an unknown rule",
			"port = 2345\neditor = 'vim'\n",
			settingsHeader + "port = 2345\neditor = \"notepad++\"\n",
			false,
		},
		{
			"both editors",
			"editor = 'notepad'\neditor_command = ['ed']\n",
			settingsHeader + "editor = \"notepad++\"\n",
			false,
		},
		{
			"an editor of the wrong type",
			"port = 2345\neditor = 5\n",
			settingsHeader + "port = 2345\neditor = \"notepad++\"\n",
			false,
		},
		{
			"an empty command",
			"editor_command = []\n",
			settingsHeader + "editor = \"notepad++\"\n",
			false,
		},
		{
			"a command that waits",
			"editor_command = ['C:\\ed.exe']\neditor_waits = true\n",
			settingsHeader + "editor = \"notepad++\"\n",
			false,
		},
		{
			"editor_waits without a command",
			"editor_waits = true\n",
			settingsHeader + "editor = \"notepad++\"\n",
			false,
		},
		{
			"notifications kept",
			"notifications = 'all'\neditor = 'notepad'\n",
			settingsHeader + "notifications = \"all\"\neditor = \"notepad++\"\n",
			false,
		},
		{
			"stop kept",
			"stop = 'now'\neditor = 'notepad'\n",
			settingsHeader + "stop = \"now\"\neditor = \"notepad++\"\n",
			false,
		},
		{
			"login kept",
			"login = 'window'\neditor = 'notepad'\n",
			settingsHeader + "login = \"window\"\neditor = \"notepad++\"\n",
			false,
		},
		{
			"windows per file and a bad command",
			"several_files = 'windows'\neditor_command = []\n",
			settingsHeader + "several_files = \"windows\"\neditor = \"notepad++\"\n",
			false,
		},
		{
			"tabs, the default",
			"several_files = 'tabs'\n",
			settingsHeader + "editor = \"notepad++\"\n",
			false,
		},
		{"not TOML", "port = \n", "port = \n", true},
		{"an unknown key", "colour = 'blue'\n", "colour = 'blue'\n", true},
		{"a bad port", "port = 0\neditor = 'notepad'\n", "port = 0\neditor = 'notepad'\n", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			file := filepath.Join(t.TempDir(), "redit", "settings.toml")
			if tt.old != "" {
				writeFiles(t, map[string]string{file: tt.old})
			}
			err := SaveEditor(file, "notepad++")
			got, _ := readTestFile(file)
			if (err != nil) != tt.wantErr || string(got) != tt.want {
				t.Errorf("error %v, the file holds %q; want %q", err, got, tt.want)
			}
			if left, _ := filepath.Glob(
				filepath.Join(filepath.Dir(file), "*.new"),
			); len(
				left,
			) != 0 {
				t.Errorf("left behind: %q", left)
			}
			if tt.wantErr {
				return
			}
			raw := map[string]any{}
			if _, err := toml.DecodeFile(file, &raw); err != nil || raw["editor"] != "notepad++" {
				t.Errorf("the file reads back as %v, %v", raw, err)
			}
		})
	}
}

// A settings file that is a link stays one, and its target gets the choice.
func TestSaveEditorThroughLink(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	target := filepath.Join(dir, "dotfiles", "redit.toml")
	writeFiles(t, map[string]string{target: "port = 2345\n"})
	file := filepath.Join(dir, "redit", "settings.toml")
	writeFiles(t, map[string]string{file: ""})
	if os.Remove(file) != nil || os.Symlink(target, file) != nil {
		t.Skip("this system or user cannot make a link")
	}
	if err := SaveEditor(file, "notepad++"); err != nil {
		t.Fatal(err)
	}
	if link, err := os.Readlink(file); err != nil || link != target {
		t.Errorf("the settings file is no longer the link: %q, %v", link, err)
	}
	if text, _ := readTestFile(
		target,
	); string(
		text,
	) != settingsHeader+"port = 2345\neditor = \"notepad++\"\n" {
		t.Errorf("the target holds %q", text)
	}
}

// Every setting that takes a word has its words said when another is set,
// each of them quoted.
func TestEveryWordSaid(t *testing.T) {
	t.Parallel()
	for key, words := range wordSettings {
		line := output.SettingsBadWord("s.toml", key, "x")
		for _, word := range words {
			if !strings.Contains(line, strconv.Quote(word)) {
				t.Errorf("%s: %q does not say %q", key, line, word)
			}
		}
	}
}
