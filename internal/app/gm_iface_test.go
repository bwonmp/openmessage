package app

import (
	"errors"
	"testing"

	"go.mau.fi/mautrix-gmessages/pkg/libgm"
)

func TestRealGMClient(t *testing.T) {
	// Every request on a nil libgm.Client returns ErrClientIsNil, which shows
	// the wrapper delegates to it.
	client := newRealGMClient(nil)

	tests := []struct {
		name string
		call func() error
	}{
		{
			name: "ListConversationsWithCursor",
			call: func() error { _, err := client.ListConversationsWithCursor(0, 0, nil); return err },
		},
		{
			name: "FetchMessages",
			call: func() error { _, err := client.FetchMessages("", 0, nil); return err },
		},
		{
			name: "GetOrCreateConversation",
			call: func() error { _, err := client.GetOrCreateConversation(nil); return err },
		},
		{
			name: "ListContacts",
			call: func() error { _, err := client.ListContacts(); return err },
		},
		{
			name: "GetParticipantThumbnail",
			call: func() error { _, err := client.GetParticipantThumbnail("a"); return err },
		},
		{
			name: "GetContactThumbnail",
			call: func() error { _, err := client.GetContactThumbnail("a"); return err },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.call(); !errors.Is(err, libgm.ErrClientIsNil) {
				t.Errorf("error = %v, want ErrClientIsNil", err)
			}
		})
	}
}
