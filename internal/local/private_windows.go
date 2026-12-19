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
	attributes, path, err := privateAttributes(file, false)
	if err != nil {
		return err
	}
	handle, err := windows.CreateFile(
		path,
		windows.GENERIC_WRITE,
		0,
		attributes,
		windows.CREATE_NEW,
		windows.FILE_ATTRIBUTE_NORMAL,
		0,
	)
	if err != nil {
		return fmt.Errorf("make %s: %w", file, err)
	}
	return writeAndClose(os.NewFile(uintptr(handle), file), content)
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
