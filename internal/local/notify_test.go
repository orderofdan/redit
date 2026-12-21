package local

import (
	"cmp"
	"errors"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/orderofdan/redit/internal/output"
)

// Problems come as notifications unless notifications is none, other lines
// only with all; a notifier that fails is said once, in the window, and
// never as a notification.
func TestHelperNotifies(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		mode string
		want []notification
	}{
		{"", []notification{{"Problem: b.", true}}}, // the settings not read yet
		{notifyProblems, []notification{{"Problem: b.", true}}},
		{notifyAll, []notification{{"Saved a.", false}, {"Problem: b.", true}}},
		{notifyNone, nil},
	} {
		t.Run(cmp.Or(tt.mode, "unread"), func(t *testing.T) {
			t.Parallel()
			var seen notices
			h := &Helper{Out: &strings.Builder{}, Errors: &strings.Builder{}, Notify: seen.notify}
			h.Settings.Notifications = tt.mode
			h.say("Saved a.")
			h.problemLine("Problem: b.")
			if got := seen.all(); !slices.Equal(got, tt.want) {
				t.Errorf("notified %+v, want %+v", got, tt.want)
			}
		})
	}
	seen := notices{err: errors.New("no notifications here")}
	var errs strings.Builder
	h := &Helper{Out: &strings.Builder{}, Errors: &errs, Notify: seen.notify}
	h.problemLine("Problem: b.")
	h.problemLine("Problem: c.")
	want := "Problem: b.\n" + output.NotifyFailed(seen.err, notifyHint) + "\nProblem: c.\n"
	if errs.String() != want || len(seen.all()) != 2 {
		t.Errorf("said %q, want %q; notified %+v", errs.String(), want, seen.all())
	}
}

// A notifier that does not answer never holds up the helper: lines queue,
// those past the queue's room are dropped from the notifications, and the end
// of redit-local run waits for them exactly so long.
func TestNotifyNeverWaits(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		var shown atomic.Int32
		h := &Helper{
			Out:    &strings.Builder{},
			Errors: &strings.Builder{},
			Notify: func(string, bool) error {
				<-release
				shown.Add(1)
				return nil
			},
		}
		h.startNotifications()
		start := time.Now()
		h.problemLine("Problem: a.")
		synctest.Wait() // the notifier holds the first line
		for range 3 * notificationsWaiting {
			h.problemLine("Problem: b.")
		}
		if time.Since(start) != 0 {
			t.Error("saying a problem waited for its notification")
		}
		h.stopNotifications(time.Minute)
		if waited := time.Since(start); waited != time.Minute {
			t.Errorf("the end waited %v for a notifier that does not answer, want a minute", waited)
		}
		close(release)
		synctest.Wait()
		if got := shown.Load(); got != notificationsWaiting+1 { // the one being shown, and those waiting
			t.Errorf("%d shown, want %d", got, notificationsWaiting+1)
		}
	})
}
