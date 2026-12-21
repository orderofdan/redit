package local

import (
	"fmt"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

// makePrivateDir makes a new folder only its owner can use. Windows ignores
// Unix modes, so the folder is created with an access list of its own: one
// entry, full control for the current user, protected from what the parent
// grants and inherited by everything made inside (O:SID D:P(A;OICI;FA;;;SID)).
// Creating it with the list, rather than adding one after, leaves no moment
// in which others could open it. It fails when the folder exists.
func makePrivateDir(dir string) error {
	attributes, path, err := privateAttributes(dir, true)
	if err != nil {
		return err
	}
	if err := windows.CreateDirectory(path, attributes); err != nil {
		return fmt.Errorf("make %s: %w", dir, err)
	}
	return nil
}

// writePrivateFile makes a new file only its owner can use, created with its
// access list in place, and writes content to it. It fails when the file
// exists.
func writePrivateFile(file string, content []byte) error {
	f, err := createPrivate(file, windows.GENERIC_WRITE, 0, windows.CREATE_NEW)
	if err != nil {
		return fmt.Errorf("make %s: %w", file, err)
	}
	return writeAndClose(f, content)
}

// openLog opens a log to add to its end, making it, with the access list of
// writePrivateFile, when there is none, in one step, so two processes that
// open it at the same moment both get it. It shares reading and writing, so
// redit-local log can read it meanwhile.
func openLog(file string) (*os.File, error) {
	f, err := createPrivate(
		file,
		windows.FILE_GENERIC_WRITE&^windows.FILE_WRITE_DATA, // only to the end, as Go's O_APPEND
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE,
		windows.OPEN_ALWAYS,
	)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", file, err)
	}
	return f, nil
}

// createPrivate opens a file with the access, sharing and creation given; a
// file it makes gets an access list that gives its owner alone full control.
func createPrivate(file string, access, share, creation uint32) (*os.File, error) {
	attributes, path, err := privateAttributes(file, false)
	if err != nil {
		return nil, err
	}
	handle, err := windows.CreateFile(
		path,
		access,
		share,
		attributes,
		creation,
		windows.FILE_ATTRIBUTE_NORMAL,
		0,
	)
	if err != nil {
		return nil, err //nolint:wrapcheck // the callers say which file and what for.
	}
	return os.NewFile(uintptr(handle), file), nil
}

// privateAttributes are the security attributes that give the current user
// alone full control of a new folder, inherited inside it, or of a new file.
func privateAttributes(name string, folder bool) (*windows.SecurityAttributes, *uint16, error) {
	sid, err := currentUser()
	if err != nil {
		return nil, nil, err
	}
	sddl := privateACL(sid)
	if !folder {
		sddl = "O:" + sid + "D:P(A;;FA;;;" + sid + ")"
	}
	sd, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		return nil, nil, fmt.Errorf("make an access list for %s: %w", name, err)
	}
	path, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return nil, nil, fmt.Errorf("make %s: %w", name, err)
	}
	attributes := windows.SecurityAttributes{SecurityDescriptor: sd}
	attributes.Length = uint32(unsafe.Sizeof(attributes))
	return &attributes, path, nil
}

// privateACL is the security descriptor that makes one user the owner of a
// folder, with full control of it and what is inside, and no one else
// anything. Without the owner, an elevated administrator's folders would be
// owned by the Administrators group.
func privateACL(sid string) string {
	return "O:" + sid + "D:P(A;OICI;FA;;;" + sid + ")"
}

// currentUser is the security identifier of the user running redit-local.
func currentUser() (string, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return "", fmt.Errorf("find the current user: %w", err)
	}
	return user.User.Sid.String(), nil
}
