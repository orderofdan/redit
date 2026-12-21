package local

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
)

// toastAppID names redit-local to Windows' notifications. It is registered
// under HKCU\Software\Classes\AppUserModelId with the name Windows shows, as
// the Windows App SDK registers unpackaged apps; no Start menu shortcut is
// needed (docs/research/login-and-notifications.md).
const toastAppID = "redit.redit-local"

// notifyHint is where to look when notifications cannot be shown.
const notifyHint = output.NotifyHintWindows

// toastAppKey is where toastAppID is registered for the current user.
const toastAppKey = `Software\Classes\AppUserModelId\` + toastAppID

// The WinRT functions in combase.dll; Go has no wrapper for them.
var (
	combase                = windows.NewLazySystemDLL("combase.dll")
	roInitialize           = combase.NewProc("RoInitialize")
	roUninitialize         = combase.NewProc("RoUninitialize")
	roActivateInstance     = combase.NewProc("RoActivateInstance")
	roGetActivationFactory = combase.NewProc("RoGetActivationFactory")
	windowsCreateString    = combase.NewProc("WindowsCreateString")
	windowsDeleteString    = combase.NewProc("WindowsDeleteString")
)

// The interfaces a toast needs, from the Windows SDK's headers, and the
// place of each method used, after IInspectable's six.
var (
	iidXMLDocument = windows.GUID{
		Data1: 0xf7f3a506,
		Data2: 0x1e87,
		Data3: 0x42d6,
		Data4: [8]byte{0xbc, 0xfb, 0xb8, 0xc8, 0x09, 0xfa, 0x54, 0x94},
	}
	iidXMLDocumentIO = windows.GUID{
		Data1: 0x6cd0e74e,
		Data2: 0xee65,
		Data3: 0x4489,
		Data4: [8]byte{0x9e, 0xbf, 0xca, 0x43, 0xe8, 0x7b, 0xa6, 0x37},
	}
	iidToastFactory = windows.GUID{
		Data1: 0x04124b20,
		Data2: 0x82c6,
		Data3: 0x4229,
		Data4: [8]byte{0xb1, 0x09, 0xfd, 0x9e, 0xd4, 0x66, 0x2b, 0x53},
	}
	iidToastManagerStatics = windows.GUID{
		Data1: 0x50ac103f,
		Data2: 0xd235,
		Data3: 0x4598,
		Data4: [8]byte{0xbb, 0xef, 0x98, 0xfe, 0x4d, 0x1a, 0x3a, 0xd4},
	}
	methodLoadXML              = 6 // IXmlDocumentIO.LoadXml
	methodCreateToast          = 6 // IToastNotificationFactory.CreateToastNotification
	methodCreateNotifierWithID = 7 // IToastNotificationManagerStatics.CreateToastNotifierWithId
	methodShow                 = 6 // IToastNotifier.Show
)

// systemNotify shows text as a Windows toast notification from redit-local,
// which screen readers such as NVDA announce.
func systemNotify(text string, _ bool) error {
	if err := registerToastApp(); err != nil {
		return err
	}
	return withWinRT(func() error {
		t, err := newToast(toastAppID, text)
		if err != nil {
			return err
		}
		defer t.release()
		return comCall(t.notifier, methodShow, uintptr(t.toast))
	})
}

// registerToastApp registers toastAppID with the name Windows shows for its
// notifications, once.
func registerToastApp() error {
	key, _, err := registry.CreateKey(
		registry.CURRENT_USER,
		toastAppKey,
		registry.QUERY_VALUE|registry.SET_VALUE,
	)
	if err != nil {
		return fmt.Errorf("register redit-local for notifications: %w", err)
	}
	defer key.Close() //nolint:errcheck // only read and set.
	if name, _, err := key.GetStringValue("DisplayName"); err == nil && name == core.NotifyTitle {
		return nil
	}
	if err := key.SetStringValue("DisplayName", core.NotifyTitle); err != nil {
		return fmt.Errorf("register redit-local for notifications: %w", err)
	}
	return nil
}

// withWinRT runs f on one thread with the Windows Runtime started there.
func withWinRT(f func() error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const multithreaded, changedMode = 1, 0x80010106 // RO_INIT_MULTITHREADED, RPC_E_CHANGED_MODE
	hr, _, _ := roInitialize.Call(multithreaded)
	switch {
	case int32(hr) >= 0:
		defer roUninitialize.Call() //nolint:errcheck // returns nothing.
	case uint32(hr) != changedMode: // the thread has it already, which serves
		return fmt.Errorf("start the Windows Runtime: %w", hresult(hr))
	}
	return f()
}

// A toast is a toast notification and the notifier that shows it.
type toast struct {
	toast, notifier unsafe.Pointer
}

// newToast makes a toast with text and a notifier for the app ID; showing
// it is left to the caller.
func newToast(appID, text string) (*toast, error) {
	doc, err := toastDocument(core.ToastXML(core.NotifyTitle, text))
	if err != nil {
		return nil, err
	}
	defer release(doc)
	t := &toast{}
	factory, err := activationFactory(
		"Windows.UI.Notifications.ToastNotification",
		&iidToastFactory,
	)
	if err == nil {
		err = comCall(factory, methodCreateToast, uintptr(doc), uintptr(unsafe.Pointer(&t.toast)))
		release(factory)
	}
	if err == nil {
		t.notifier, err = toastNotifier(appID)
	}
	if err != nil {
		t.release()
		return nil, fmt.Errorf("make a notification: %w", err)
	}
	return t, nil
}

func (t *toast) release() {
	release(t.toast)
	release(t.notifier)
}

// toastDocument is an XML document holding text, as its IXmlDocument.
func toastDocument(text string) (unsafe.Pointer, error) {
	name, err := newHString("Windows.Data.Xml.Dom.XmlDocument")
	if err != nil {
		return nil, err
	}
	defer deleteHString(name)
	var inspectable unsafe.Pointer
	hr, _, _ := roActivateInstance.Call(name, uintptr(unsafe.Pointer(&inspectable)))
	if hr != 0 {
		return nil, fmt.Errorf("make an XML document: %w", hresult(hr))
	}
	defer release(inspectable)
	xmlText, err := newHString(text)
	if err != nil {
		return nil, err
	}
	defer deleteHString(xmlText)
	io, err := queryInterface(inspectable, &iidXMLDocumentIO)
	if err != nil {
		return nil, err
	}
	err = comCall(io, methodLoadXML, xmlText)
	release(io)
	if err != nil {
		return nil, fmt.Errorf("read the notification's XML: %w", err)
	}
	return queryInterface(inspectable, &iidXMLDocument)
}

// toastNotifier is a notifier for the app ID.
func toastNotifier(appID string) (unsafe.Pointer, error) {
	statics, err := activationFactory(
		"Windows.UI.Notifications.ToastNotificationManager",
		&iidToastManagerStatics,
	)
	if err != nil {
		return nil, err
	}
	defer release(statics)
	id, err := newHString(appID)
	if err != nil {
		return nil, err
	}
	defer deleteHString(id)
	var notifier unsafe.Pointer
	if err := comCall(
		statics,
		methodCreateNotifierWithID,
		id,
		uintptr(unsafe.Pointer(&notifier)),
	); err != nil {
		return nil, err
	}
	return notifier, nil
}

// activationFactory is the WinRT class's factory, as the interface asked.
func activationFactory(class string, iid *windows.GUID) (unsafe.Pointer, error) {
	name, err := newHString(class)
	if err != nil {
		return nil, err
	}
	defer deleteHString(name)
	var factory unsafe.Pointer
	hr, _, _ := roGetActivationFactory.Call(
		name,
		uintptr(unsafe.Pointer(iid)),
		uintptr(unsafe.Pointer(&factory)),
	)
	if hr != 0 {
		return nil, fmt.Errorf("find %s: %w", class, hresult(hr))
	}
	return factory, nil
}

// queryInterface asks a COM object for another of its interfaces.
func queryInterface(object unsafe.Pointer, iid *windows.GUID) (unsafe.Pointer, error) {
	var out unsafe.Pointer
	if err := comCall(
		object,
		0,
		uintptr(unsafe.Pointer(iid)),
		uintptr(unsafe.Pointer(&out)),
	); err != nil {
		return nil, err
	}
	return out, nil
}

// comCall calls a COM object's method by its place in the object's table.
// Its arguments may be pointers passed as numbers, such as the place for an
// out-parameter; uintptrescapes keeps what they point to alive and where it
// is until the call returns, as for x/sys's LazyProc.Call.
//
//go:uintptrescapes
func comCall(object unsafe.Pointer, method int, args ...uintptr) error {
	table := *(*unsafe.Pointer)(object)
	fn := *(*uintptr)(unsafe.Add(table, method*int(unsafe.Sizeof(uintptr(0)))))
	hr, _, _ := syscall.SyscallN(fn, append([]uintptr{uintptr(object)}, args...)...)
	if int32(hr) < 0 {
		return hresult(hr)
	}
	return nil
}

// release lets go of a COM object, when there is one.
func release(object unsafe.Pointer) {
	if object == nil {
		return
	}
	table := *(*unsafe.Pointer)(object)
	fn := *(*uintptr)(unsafe.Add(table, 2*int(unsafe.Sizeof(uintptr(0))))) // IUnknown.Release
	_, _, _ = syscall.SyscallN(fn, uintptr(object))
}

// newHString makes a WinRT string.
func newHString(s string) (uintptr, error) {
	text, err := windows.UTF16FromString(s)
	if err != nil {
		return 0, fmt.Errorf("make a Windows string: %w", err)
	}
	var h uintptr
	hr, _, _ := windowsCreateString.Call(
		uintptr(unsafe.Pointer(&text[0])),
		uintptr(len(text)-1),
		uintptr(unsafe.Pointer(&h)),
	)
	if hr != 0 {
		return 0, fmt.Errorf("make a Windows string: %w", hresult(hr))
	}
	return h, nil
}

func deleteHString(h uintptr) {
	_, _, _ = windowsDeleteString.Call(h)
}

// hresult is a failed HRESULT as an error, in Windows' own words for it, or
// its number where Windows has none.
func hresult(hr uintptr) error {
	return fmt.Errorf("%w", windows.Errno(hr))
}
