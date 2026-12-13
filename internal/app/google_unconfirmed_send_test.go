package app

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"go.mau.fi/mautrix-gmessages/pkg/libgm"

	"github.com/maxghenis/openmessage/internal/db"
)

func TestGoogleSendStepError(t *testing.T) {
	if err := GoogleSendStepError(nil); err != nil {
		t.Fatalf("nil error became %v", err)
	}
	if err := GoogleSendStepError(errors.New("HTTP 401: expired")); errors.Is(err, ErrGoogleSendUnconfirmed) {
		t.Fatal("an auth rejection proves the message was not accepted")
	}
	for _, cause := range []error{libgm.ErrPhoneNotResponding, libgm.ErrConnectionClosed, errors.New("HTTP 502"), errors.New("EOF")} {
		err := GoogleSendStepError(cause)
		if !errors.Is(err, ErrGoogleSendUnconfirmed) || !errors.Is(err, cause) {
			t.Errorf("GoogleSendStepError(%v) = %v, want unconfirmed and wrapping the cause", cause, err)
		}
	}
}

// libgm gives up on a silent phone, which may still deliver the text later.
// The scheduler must not send it again: that would deliver it twice.
func TestScheduledSendUnconfirmedIsNotRetried(t *testing.T) {
	a := newSchedulerTestApp(t)
	seedDue(t, a, "s1")
	sends := 0
	a.sendTextOverride = func(_, _, _ string) (*db.Message, error) {
		sends++
		return nil, fmt.Errorf("send message: %w", GoogleSendStepError(fmt.Errorf("%w in 35s", libgm.ErrPhoneNotResponding)))
	}
	for i := 0; i < 3; i++ {
		a.processDueScheduledMessages()
	}
	if sends != 1 {
		t.Fatalf("sends = %d, want 1", sends)
	}
	got, err := a.Store.GetScheduledMessage("s1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != db.ScheduleStatusFailed || !strings.Contains(got.LastError, "may have gone out") {
		t.Fatalf("status = %q, error = %q; want failed and unconfirmed", got.Status, got.LastError)
	}
}
