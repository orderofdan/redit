//go:build !windows

package local

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// ownLoginRoot is the folder login writes into, as the program finds it,
// kept before TestMain replaces it.
var ownLoginRoot = loginRoot

// errNoLoginRoot is why login finds no folder in tests without loginInTemp.
var errNoLoginRoot = errors.New(
	"tests change what starts at login only in the temporary folders of loginInTemp",
)

// guardLogin keeps tests from what starts at the user's own login: without
// loginInTemp, login finds no folder to write into.
func guardLogin() {
	loginRoot = func() (string, error) {
		return "", errNoLoginRoot
	}
}

// loginInTemp lets login write into the temporary folders placesIn made,
// and nowhere else.
func loginInTemp(t *testing.T) {
	t.Helper()
	loginRoot = ownLoginRoot
	t.Cleanup(guardLogin)
}

// checkLoginFile checks that file, which login on wrote, holds want, is
// readable only by the user, and is the one file in its folder, so nothing
// of replaceFile's is left beside it.
func checkLoginFile(t *testing.T, file, want string) {
	t.Helper()
	text, err := os.ReadFile(file) //nolint:gosec // G304: the test's own file.
	if err != nil {
		t.Fatal(err)
	}
	if string(text) != want {
		t.Errorf("%s holds\n%s\nwant\n%s", file, text, want)
	}
	if info, statErr := os.Stat(file); statErr != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("%s: %v, %v", file, info, statErr)
	}
	if entries, dirErr := os.ReadDir(filepath.Dir(file)); dirErr != nil || len(entries) != 1 {
		t.Errorf("its folder holds %v, %v", entries, dirErr)
	}
}

// Tests find no folder for login unless they ask for their own.
func TestLoginGuard(t *testing.T) {
	if _, err := loginRoot(); !errors.Is(err, errNoLoginRoot) {
		t.Errorf("a test found a folder for login without loginInTemp: %v", err)
	}
}

// loginNowIs checks what loginNow finds for program and window.
func loginNowIs(t *testing.T, program string, window bool, want loginState) {
	t.Helper()
	if got, err := loginNow(program, window); err != nil || got != want {
		t.Errorf("%s, window %v: state %d, %v; want %d", program, window, got, err, want)
	}
}

// there says whether file is there.
func there(file string) bool {
	_, err := os.Stat(file)
	return err == nil
}

// redit-local run opens no window of its own here.
func TestNoWindowHere(t *testing.T) {
	t.Parallel()
	if window, err := openWindow(func() {}); window != nil || err != nil {
		t.Errorf("a window here: %v, %v", window, err)
	}
}
