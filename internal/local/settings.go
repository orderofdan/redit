// Package local is redit-local's side on the owner's computer: its settings,
// the private folders a session's files live in, launching the editor, and
// the helper that serves redit. Decisions that need no system live in
// internal/core; this package does the I/O.
package local

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/BurntSushi/toml"
)

// DefaultPort is the helper's TCP port unless the settings change it
// (docs/DESIGN.md: unassigned, below the ranges for outgoing connections, and
// "2 EDIT" on a phone keypad).
const DefaultPort = 23348

// Settings are redit-local's settings (docs/SETTINGS.md). Editor names a
// built-in rule; EditorCommand is an exact command instead, to which the
// files' paths are added. WindowPerFile starts the editor once per file when
// redit sends several, rather than once with all of them, which an editor
// such as Notepad++ opens as tabs.
type Settings struct {
	Port          int
	Editor        string
	EditorCommand []string
	EditorWaits   bool // editor_command's program stays until its window closes
	WindowPerFile bool
	Notifications string // notifyProblems, notifyAll or notifyNone
	Stop          string // what the helper does about open files when asked to stop: stopRefuse, stopWait or stopNow
	Login         string // how redit-local run started at login shows itself: loginHidden or loginWindow
	// system is the system's text editor, found once when the settings were
	// read and name no editor; nil when they name one, or there is none.
	system *EditorRule
}

// The keys of the settings file.
const (
	keyPort          = "port"
	keyEditor        = "editor"
	keyEditorCommand = "editor_command"
	keySeveralFiles  = "several_files"
	keyEditorWaits   = "editor_waits"
	keyNotifications = "notifications"
	keyStop          = "stop"
	keyLogin         = "login"
)

// The values of several_files.
const (
	severalTabs    = "tabs"
	severalWindows = "windows"
)

// The values of notifications: which of the helper's lines also come as the
// system's notifications.
const (
	notifyProblems = "problems"
	notifyAll      = "all"
	notifyNone     = "none"
)

// The values of stop: what the helper does when redit-local stop asks while
// files are open. It refuses and names them, waits until each has ended and
// opens no new ones, or stops now and keeps their edited copies.
const (
	stopRefuse = "refuse"
	stopWait   = "wait"
	stopNow    = "now"
)

// The values of login: whether redit-local run, started at login, stays
// hidden or has a window: a minimized one of its own on Windows, Terminal's
// in the background on macOS.
const (
	loginHidden = "hidden"
	loginWindow = "window"
)

// settingsKeys are all the keys a settings file may hold; SaveEditor writes
// each that it keeps.
var settingsKeys = []string{
	keyPort,
	keyEditor,
	keyEditorCommand,
	keyEditorWaits,
	keySeveralFiles,
	keyNotifications,
	keyStop,
	keyLogin,
}

// A SettingsKind is what is wrong with a settings file.
type SettingsKind int

// The kinds of settings problems; output words each one.
const (
	SettingsUnreadable          SettingsKind = iota // the file cannot be read
	SettingsNotTOML                                 // the file is not valid TOML; Line says where
	SettingsUnknownKeys                             // Keys are not settings
	SettingsWrongType                               // Key's value has the wrong type, Found
	SettingsBadPort                                 // Value is not a port
	SettingsBadWord                                 // Value is not one of Key's words
	SettingsBothEditors                             // editor and editor_command are both set
	SettingsUnknownRule                             // Value names no built-in rule
	SettingsEmptyCommand                            // editor_command has no program
	SettingsWaitsWithoutCommand                     // editor_waits is set without editor_command
	SettingsNoEditor                                // no editor, and no default here
)

// SettingsError is a settings file redit-local cannot use, with what is wrong.
type SettingsError struct {
	File  string
	Kind  SettingsKind
	Keys  []string
	Key   string
	Found string // the kind of value found, for SettingsWrongType
	Value string
	Line  int
	Err   error
}

func (e *SettingsError) Error() string {
	return fmt.Sprintf("settings file %s: problem %d (keys %v, key %q, value %q, line %d): %v",
		e.File, e.Kind, e.Keys, e.Key, e.Value, e.Line, e.Err)
}

func (e *SettingsError) Unwrap() error {
	return e.Err
}

// SettingsFile is where redit-local's settings live: settings.toml in the
// user's config folder, %APPDATA%\redit on Windows (docs/DESIGN.md).
func SettingsFile() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find the config folder: %w", err)
	}
	return filepath.Join(dir, "redit", "settings.toml"), nil
}

// LoadSettings reads the settings file. A file that does not exist gives the
// defaults. TOML is read into plain values and each key is checked by its
// exact name and the type of its value: TOML keys are case-sensitive, so Port
// is not port, and a key redit-local does not know, in any form, is refused.
// When the only problem is with the editor, the settings come back with the
// port, so setup, which needs only the port, can go on, and a new choice of
// editor can replace it.
func LoadSettings(file string) (Settings, error) {
	return loadSettings(file, systemEditor)
}

// loadSettings is LoadSettings with the way to find the system's text editor
// given, which tests replace; it is asked only when no editor is named.
func loadSettings(file string, system func() (EditorRule, bool)) (Settings, error) {
	var raw map[string]any
	_, err := toml.DecodeFile(file, &raw)
	var parseErr toml.ParseError
	switch {
	case errors.Is(err, fs.ErrNotExist):
		raw = nil
	case errors.As(err, &parseErr):
		return Settings{}, &SettingsError{
			File: file,
			Kind: SettingsNotTOML,
			Line: parseErr.Position.Line,
			Err:  err,
		}
	case err != nil:
		return Settings{}, &SettingsError{File: file, Kind: SettingsUnreadable, Err: err}
	}
	s, problem := fromRaw(raw, system)
	if problem != nil {
		problem.File = file
		return s, problem // with the port when the problem is only with the editor
	}
	return s, nil
}

// fromRaw turns the file's values into settings, or says what is wrong.
func fromRaw(raw map[string]any, system func() (EditorRule, bool)) (Settings, *SettingsError) {
	var unknown []string
	for key := range raw {
		if !slices.Contains(settingsKeys, key) {
			unknown = append(unknown, key)
		}
	}
	if len(unknown) > 0 {
		slices.Sort(unknown)
		return Settings{}, &SettingsError{Kind: SettingsUnknownKeys, Keys: unknown}
	}
	s := Settings{
		Port:          DefaultPort,
		Notifications: notifyProblems,
		Stop:          stopRefuse,
		Login:         loginHidden,
	}
	reads := []func(map[string]any, *Settings) *SettingsError{
		readPort,
		readSeveral,
		readNotifications,
		readStop,
		readLogin,
	}
	for _, read := range reads {
		if problem := read(raw, &s); problem != nil {
			return Settings{}, problem
		}
	}
	for _, read := range []func(map[string]any, *Settings) *SettingsError{readEditor, readCommand, readWaits} {
		if problem := read(raw, &s); problem != nil {
			return s.withoutEditor(), problem
		}
	}
	return checkEditor(s, system)
}

// withoutEditor is the settings without the editor, for a problem only with
// the editor: the rest is good, for setup and SaveEditor.
func (s Settings) withoutEditor() Settings {
	s.Editor, s.EditorCommand, s.EditorWaits = "", nil, false
	return s
}

// readWaits reads editor_waits, which says whether editor_command's program
// stays until its window closes, as code --wait does; built-in rules know it
// of their editor, so it goes only with editor_command.
func readWaits(raw map[string]any, s *Settings) *SettingsError {
	value, ok := raw[keyEditorWaits]
	if !ok {
		return nil
	}
	waits, isBool := value.(bool)
	switch {
	case !isBool:
		return &SettingsError{Kind: SettingsWrongType, Key: keyEditorWaits, Found: valueKind(value)}
	case s.EditorCommand == nil:
		return &SettingsError{Kind: SettingsWaitsWithoutCommand}
	}
	s.EditorWaits = waits
	return nil
}

// readSeveral reads several_files: tabs, the default, or windows.
func readSeveral(raw map[string]any, s *Settings) *SettingsError {
	several, problem := readWord(raw, keySeveralFiles)
	s.WindowPerFile = several == severalWindows
	return problem
}

// readNotifications reads notifications: problems, the default, all or none.
func readNotifications(raw map[string]any, s *Settings) *SettingsError {
	word, problem := readWord(raw, keyNotifications)
	if word != "" {
		s.Notifications = word
	}
	return problem
}

// readStop reads stop: refuse, the default, wait or now.
func readStop(raw map[string]any, s *Settings) *SettingsError {
	word, problem := readWord(raw, keyStop)
	if word != "" {
		s.Stop = word
	}
	return problem
}

// readLogin reads login: hidden, the default, or window.
func readLogin(raw map[string]any, s *Settings) *SettingsError {
	word, problem := readWord(raw, keyLogin)
	if word != "" {
		s.Login = word
	}
	return problem
}

// wordSettings are the settings that take one of a few words, and their
// words; output.SettingsBadWord says each one's words when another is set.
var wordSettings = map[string][]string{
	keySeveralFiles:  {severalTabs, severalWindows},
	keyNotifications: {notifyProblems, notifyAll, notifyNone},
	keyStop:          {stopRefuse, stopWait, stopNow},
	keyLogin:         {loginHidden, loginWindow},
}

// readWord reads a setting that takes one of a few words, exactly as
// written; "" when the file does not set it.
func readWord(raw map[string]any, key string) (string, *SettingsError) {
	words := wordSettings[key]
	value, ok := raw[key]
	if !ok {
		return "", nil
	}
	word, isText := value.(string)
	switch {
	case !isText:
		return "", &SettingsError{Kind: SettingsWrongType, Key: key, Found: valueKind(value)}
	case !slices.Contains(words, word):
		return "", &SettingsError{Kind: SettingsBadWord, Key: key, Value: word}
	}
	return word, nil
}

func readPort(raw map[string]any, s *Settings) *SettingsError {
	value, ok := raw[keyPort]
	if !ok {
		return nil
	}
	port, isInt := value.(int64)
	switch {
	case !isInt:
		return &SettingsError{Kind: SettingsWrongType, Key: keyPort, Found: valueKind(value)}
	case port < 1 || port > 65535:
		return &SettingsError{Kind: SettingsBadPort, Value: strconv.FormatInt(port, 10)}
	}
	s.Port = int(port)
	return nil
}

func readEditor(raw map[string]any, s *Settings) *SettingsError {
	value, ok := raw[keyEditor]
	if !ok {
		return nil
	}
	editor, isText := value.(string)
	switch {
	case !isText:
		return &SettingsError{Kind: SettingsWrongType, Key: keyEditor, Found: valueKind(value)}
	case Rule(editor) == nil:
		return &SettingsError{Kind: SettingsUnknownRule, Value: editor}
	}
	s.Editor = editor
	return nil
}

func readCommand(raw map[string]any, s *Settings) *SettingsError {
	value, ok := raw[keyEditorCommand]
	if !ok {
		return nil
	}
	command, isList := textList(value)
	switch {
	case !isList:
		return &SettingsError{
			Kind:  SettingsWrongType,
			Key:   keyEditorCommand,
			Found: valueKind(value),
		}
	case len(command) == 0 || command[0] == "":
		return &SettingsError{Kind: SettingsEmptyCommand}
	}
	s.EditorCommand = command
	return nil
}

// checkEditor refuses both editor keys together. When neither is set, the
// system's text editor is used, found here once, so every session and check
// agrees on it; where there is none, that is a problem.
func checkEditor(s Settings, system func() (EditorRule, bool)) (Settings, *SettingsError) {
	hasRule, hasCommand := s.Editor != "", s.EditorCommand != nil
	switch {
	case hasRule && hasCommand:
		return s.withoutEditor(), &SettingsError{Kind: SettingsBothEditors}
	case hasRule || hasCommand:
		return s, nil
	}
	r, ok := system()
	if !ok {
		return s, &SettingsError{Kind: SettingsNoEditor} // the port is still good, for setup
	}
	s.system = &r
	return s, nil // ChosenEditor uses it; setup can see nothing was chosen
}

// systemName is the name of the built-in rule the system's text editor is,
// or "" when it is none, or there is none.
func (s Settings) systemName() string {
	if s.system == nil {
		return ""
	}
	return s.system.Name
}

// textList reads a TOML array of strings.
func textList(value any) ([]string, bool) {
	items, ok := value.([]any)
	if !ok {
		return nil, false
	}
	list := make([]string, 0, len(items))
	for _, item := range items {
		text, isText := item.(string)
		if !isText {
			return nil, false
		}
		list = append(list, text)
	}
	return list, true
}

// valueKind says what kind of TOML value was found, in plain words.
func valueKind(value any) string {
	switch value.(type) {
	case string:
		return "text"
	case int64:
		return "a whole number"
	case float64:
		return "a number with a fraction"
	case bool:
		return "true or false"
	case []any:
		return "a list"
	case map[string]any:
		return "a table"
	default:
		return "a date or time"
	}
}

// noSystemEditor finds no system editor, for reading settings that only need
// the rest.
func noSystemEditor() (EditorRule, bool) { return EditorRule{}, false }

// loadForChoice reads the settings for a choice of editor: a problem only
// with the editor is no problem, since the choice replaces it, and the port
// comes back with it.
func loadForChoice(file string, system func() (EditorRule, bool)) (Settings, error) {
	s, err := loadSettings(file, system)
	if settingsErr, ok := errors.AsType[*SettingsError](err); ok && settingsErr.editorOnly() {
		err = nil
	}
	return s, err
}

// editorOnly says whether the problem is only with the editor, which a new
// choice of editor replaces.
func (e *SettingsError) editorOnly() bool {
	switch e.Kind {
	case SettingsUnknownRule, SettingsEmptyCommand, SettingsBothEditors, SettingsNoEditor,
		SettingsWaitsWithoutCommand:
		return true
	case SettingsWrongType:
		return e.Key == keyEditor || e.Key == keyEditorCommand || e.Key == keyEditorWaits
	default:
		return false
	}
}

// settingsHeader starts a settings file redit-local writes.
const settingsHeader = "# redit-local's settings (docs/SETTINGS.md). redit-local editor and setup rewrite " +
	"this file when you choose an editor.\n"

// SaveEditor writes the settings file with the built-in editor rule chosen,
// making its folder when missing. It keeps the port, several_files,
// notifications, stop and login; any editor, editor_command and editor_waits are
// replaced, and comments are not kept. A file with any other problem is left
// as it is, and its problem returned, so nothing in it is lost. The file is
// written whole under a new name and renamed into place, so redit-local
// never reads half of it; it is redit-local's own file, not one the user
// edits, so the safety rules for those do not apply. Its keys are port,
// several_files, notifications, stop, login and the editor's three (settingsKeys),
// so nothing else is lost.
func SaveEditor(file, rule string) error {
	s, err := loadForChoice(file, noSystemEditor) // the choice replaces any default
	if err != nil {
		return err
	}
	// A settings file that is a link, as with dotfiles, stays one: its
	// target is written.
	if target, linkErr := filepath.EvalSymlinks(file); linkErr == nil {
		file = target
	}
	text := settingsHeader
	if s.Port != DefaultPort {
		text += keyPort + " = " + strconv.Itoa(s.Port) + "\n"
	}
	if s.WindowPerFile {
		text += keySeveralFiles + " = " + strconv.Quote(severalWindows) + "\n"
	}
	if s.Notifications != notifyProblems {
		text += keyNotifications + " = " + strconv.Quote(s.Notifications) + "\n"
	}
	if s.Stop != stopRefuse {
		text += keyStop + " = " + strconv.Quote(s.Stop) + "\n"
	}
	if s.Login != loginHidden {
		text += keyLogin + " = " + strconv.Quote(s.Login) + "\n"
	}
	text += keyEditor + " = " + strconv.Quote(rule) + "\n"
	return replaceFile(file, []byte(text))
}

// replaceFile writes content to file through a new file in the same folder,
// synced and renamed over it.
func replaceFile(file string, content []byte) error {
	dir := filepath.Dir(file)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("make %s: %w", dir, err)
	}
	f, err := os.CreateTemp(dir, filepath.Base(file)+".*.new")
	if err != nil {
		return fmt.Errorf("write %s: %w", file, err)
	}
	if err := writeAndClose(f, content); err != nil {
		return err
	}
	if err := os.Rename(f.Name(), file); err != nil {
		_ = os.Remove(f.Name())
		return fmt.Errorf("write %s: %w", file, err)
	}
	return nil
}
