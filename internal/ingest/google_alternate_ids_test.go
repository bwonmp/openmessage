package ingest

import (
	"context"
	"testing"
	"time"

	"go.mau.fi/mautrix-gmessages/pkg/libgm"
	"go.mau.fi/mautrix-gmessages/pkg/libgm/gmproto"

	"github.com/maxghenis/openmessage/internal/bridge"
)

// Raw frames stored before libgm v0.2611 can carry their IDs only in the
// alternate fields.
func TestGoogleDecoderReadsAlternateIDs(t *testing.T) {
	now := time.UnixMilli(1796420000000)
	group := &gmproto.SomeKindOfGroupID{ConversationID: "2655"}
	decoder := NewGoogleDecoder(nil)
	record := func(payload []byte) bridge.RawIngressRecord {
		return bridge.RawIngressRecord{
			AccountID: "google-primary", Generation: 1, Codec: GoogleCodec,
			CodecVersion: GoogleCodecVersion, ReceivedAt: now, Payload: payload,
		}
	}

	payload, _, err := MarshalGoogleMessageFrame(&libgm.WrappedMessage{Message: &gmproto.Message{
		SomeKindOfGroupID: group,
		AnotherMessageID:  &gmproto.AnotherMessageID{MessageID: "alt-9001"},
		Timestamp:         now.UnixMicro(),
		MessageStatus:     &gmproto.MessageStatus{Status: gmproto.MessageStatusType_INCOMING_COMPLETE},
		MessageInfo: []*gmproto.MessageInfo{{Data: &gmproto.MessageInfo_MessageContent{
			MessageContent: &gmproto.MessageContent{Content: "Coffee Thursday?"},
		}}},
		Reactions: []*gmproto.ReactionEntry{{Data: &gmproto.ReactionData{Unicode: "👍"}}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	events, err := decoder.Decode(context.Background(), record(payload))
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 {
		t.Fatalf("events = %d, want a message and a reaction", len(events))
	}
	if m := events[0].Message; m == nil || m.RemoteConversationID != "2655" || m.RemoteMessageID != "alt-9001" {
		t.Errorf("message = %+v", m)
	}
	if r := events[1].Reaction; r == nil || r.RemoteConversationID != "2655" || r.TargetRemoteMessageID != "alt-9001" {
		t.Errorf("reaction = %+v", r)
	}

	payload, _, err = MarshalGoogleConversationFrame(&gmproto.Conversation{SomeKindOfGroupID: group, Name: "Alex"})
	if err != nil {
		t.Fatal(err)
	}
	events, err = decoder.Decode(context.Background(), record(payload))
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].Conversation.RemoteConversationID != "2655" {
		t.Errorf("conversation events = %+v", events)
	}
}
