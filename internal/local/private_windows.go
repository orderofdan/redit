package local

import (
	"errors"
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

// accessAllowedCallback is ACCESS_ALLOWED_CALLBACK_ACE_TYPE, an allow entry
// with a condition, laid out as an allow entry up to its SID.
const accessAllowedCallback = 9

// sharedWithOthers says whether others may use the open file, by its owner
// and access list (sharedBy).
func sharedWithOthers(f *os.File) (bool, error) {
	sd, err := windows.GetSecurityInfo(windows.Handle(f.Fd()), windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return false, fmt.Errorf("read the access list of %s: %w", f.Name(), err)
	}
	me, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return false, fmt.Errorf("find the current user: %w", err)
	}
	return sharedBy(sd, me.User.Sid)
}

// sharedBy follows OpenSSH for Windows' rule for a private key
// (docs/research/windows-private-files.md): the owner must be the user
// (me), SYSTEM or Administrators, and an allow entry for anyone else counts
// whatever rights it grants, conditional ones too. Entries that only pass to
// what a folder holds do not apply to the file; deny entries can only take
// rights away. A file without an access list is open to everyone.
func sharedBy(sd *windows.SECURITY_DESCRIPTOR, me *windows.SID) (bool, error) {
	owner, _, err := sd.Owner()
	if err != nil {
		return false, fmt.Errorf("read the owner: %w", err)
	}
	if !trusted(owner, me) {
		return true, nil
	}
	dacl, _, err := sd.DACL()
	switch {
	case errors.Is(err, windows.ERROR_OBJECT_NOT_FOUND) || err == nil && dacl == nil:
		return true, nil
	case err != nil:
		return false, fmt.Errorf("read the access list: %w", err)
	}
	for i := range uint32(dacl.AceCount) {
		var ace *windows.ACCESS_ALLOWED_ACE
		if err := windows.GetAce(dacl, i, &ace); err != nil {
			return false, fmt.Errorf("read the access list: %w", err)
		}
		allows := ace.Header.AceType == windows.ACCESS_ALLOWED_ACE_TYPE ||
			ace.Header.AceType == accessAllowedCallback
		if !allows || ace.Header.AceFlags&windows.INHERIT_ONLY_ACE != 0 {
			continue
		}
		// The entry's SID starts at SidStart, as Windows lays the entry out.
		sid := (*windows.SID)(unsafe.Pointer(&ace.SidStart)) //nolint:gosec // G103: as said above.
		if !trusted(sid, me) {
			return true, nil
		}
	}
	return false, nil
}

// trusted says whether sid is the user, SYSTEM or Administrators, who may
// hold a private file; the administrators can read every file anyway.
func trusted(sid, me *windows.SID) bool {
	return sid.Equals(me) || sid.IsWellKnown(windows.WinLocalSystemSid) ||
		sid.IsWellKnown(windows.WinBuiltinAdministratorsSid)
}

// makePrivate gives the file the access list of writePrivateFile, the user
// alone with full control, replacing what it had, and makes the user its
// owner.
func makePrivate(file string) error {
	sid, err := currentUser()
	if err != nil {
		return err
	}
	sd, err := windows.SecurityDescriptorFromString(privateACL(sid))
	if err != nil {
		return fmt.Errorf("make the access list for %s: %w", file, err)
	}
	owner, _, err := sd.Owner()
	if err != nil {
		return fmt.Errorf("make the access list for %s: %w", file, err)
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return fmt.Errorf("make the access list for %s: %w", file, err)
	}
	err = windows.SetNamedSecurityInfo(
		file,
		windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION,
		owner,
		nil,
		dacl,
		nil,
	)
	if err != nil {
		return fmt.Errorf("make %s private: %w", file, err)
	}
	return nil
}
