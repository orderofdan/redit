package local

import "testing"

// Every step of a toast but showing it works on this PC: the Windows Runtime
// starts, the XML is read, and a notification and a notifier are made, for
// an app ID registered nowhere. Nothing is shown and nothing is registered;
// showing one is a manual check for the owner.
func TestToastWithoutShowing(t *testing.T) {
	t.Parallel()
	err := withWinRT(func() error {
		toast, err := newToast("redit.test-not-registered", "Problem: <a&b>.conf is not here.")
		if err != nil {
			return err
		}
		if toast.toast == nil || toast.notifier == nil {
			t.Error("no notification or notifier")
		}
		toast.release()
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := withWinRT(func() error {
		doc, err := toastDocument("<toast")
		release(doc)
		return err
	}); err == nil {
		t.Error("broken XML was read")
	}
}
