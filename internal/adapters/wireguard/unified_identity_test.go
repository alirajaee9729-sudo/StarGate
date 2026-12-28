package wireguard

import (
	"regexp"
	"strings"
	"testing"

	"ovl-rebuilt-api/internal/accounting"
)

const unifiedTestNode = "123e4567-e89b-42d3-a456-426614174000"
const persistedWGSession = "wireguard:ger1:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
const stableWGEvent = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"

func TestToUnifiedIdentityUsesPersistedGenerationAndStableEvent(t *testing.T) {
	first, err := ToUnifiedIdentity(unifiedTestNode, persistedWGSession, stableWGEvent)
	if err != nil {
		t.Fatal(err)
	}
	retry, err := ToUnifiedIdentity(unifiedTestNode, persistedWGSession, stableWGEvent)
	if err != nil {
		t.Fatal(err)
	}
	if first != retry {
		t.Fatalf("retry changed unified identity: first=%+v retry=%+v", first, retry)
	}
	pattern := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-5[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	if !pattern.MatchString(first.SessionUUID) || !pattern.MatchString(first.EventID) {
		t.Fatalf("invalid UUIDv5 identity: %+v", first)
	}
	if first.SessionUUID == first.EventID || first.ExternalSessionID != persistedWGSession {
		t.Fatalf("unexpected identity fields: %+v", first)
	}
}

func TestToUnifiedIdentitySeparatesGenerationsEventsAndNodes(t *testing.T) {
	base, err := ToUnifiedIdentity(unifiedTestNode, persistedWGSession, stableWGEvent)
	if err != nil {
		t.Fatal(err)
	}
	otherGeneration, err := ToUnifiedIdentity(unifiedTestNode, "wireguard:ger1:cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc", stableWGEvent)
	if err != nil {
		t.Fatal(err)
	}
	otherEvent, err := ToUnifiedIdentity(unifiedTestNode, persistedWGSession, "dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd")
	if err != nil {
		t.Fatal(err)
	}
	otherNode, err := ToUnifiedIdentity("223e4567-e89b-42d3-a456-426614174000", persistedWGSession, stableWGEvent)
	if err != nil {
		t.Fatal(err)
	}
	if base.SessionUUID == otherGeneration.SessionUUID || base.EventID == otherEvent.EventID || base.SessionUUID == otherNode.SessionUUID {
		t.Fatal("generation, event or node scope was not isolated")
	}
}

func TestToUnifiedIdentityRejectsNonDurableInputs(t *testing.T) {
	cases := []struct{ node, session, event string }{
		{"bad", persistedWGSession, stableWGEvent},
		{unifiedTestNode, "peer-public-key", stableWGEvent},
		{unifiedTestNode, "", stableWGEvent},
		{unifiedTestNode, " wireguard:ger1:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", stableWGEvent},
		{unifiedTestNode, string(make([]byte, 129)), stableWGEvent},
		{unifiedTestNode, persistedWGSession, ""},
		{unifiedTestNode, persistedWGSession, "event with spaces"},
		{unifiedTestNode, persistedWGSession, string(make([]byte, 129))},
	}
	for i, tc := range cases {
		if _, err := ToUnifiedIdentity(tc.node, tc.session, tc.event); err == nil {
			t.Fatalf("case %d accepted non-durable identity input", i)
		}
	}
}

func TestToUnifiedEventRequiresIdentityToMatchPayload(t *testing.T) {
	identity, err := ToUnifiedIdentity(unifiedTestNode, persistedWGSession, stableWGEvent)
	if err != nil {
		t.Fatal(err)
	}
	p := Payload{SessionID: persistedWGSession, SourceEventID: stableWGEvent, Username: "alice", Type: accounting.Interim, RXBytes: 100, TXBytes: 200, EventTime: 1700000000}
	if _, err := ToUnifiedEvent(unifiedTestNode, "node-01", p, identity); err != nil {
		t.Fatal(err)
	}
	p.SourceEventID = "different-event"
	if _, err := ToUnifiedEvent(unifiedTestNode, "node-01", p, identity); err == nil {
		t.Fatal("mismatched source event identity accepted")
	}
}

func TestToUnifiedIdentityPreservesOpaqueLegacySessionKeyExactly(t *testing.T) {
	key := "wireguard:ger2:" + "ABCDEF0123456789ABCDEF0123456789ABCDEF0123456789ABCDEF0123456789"
	identity, err := ToUnifiedIdentity(unifiedTestNode, key, stableWGEvent)
	if err != nil {
		t.Fatal(err)
	}
	if identity.ExternalSessionID != key {
		t.Fatalf("opaque session key was normalized or changed: got %q want %q", identity.ExternalSessionID, key)
	}
	lowerCaseKey, err := ToUnifiedIdentity(unifiedTestNode, strings.ToLower(key), stableWGEvent)
	if err != nil {
		t.Fatal(err)
	}
	if identity.SessionUUID == lowerCaseKey.SessionUUID {
		t.Fatal("case-distinct opaque persisted keys unexpectedly collapsed")
	}
}

func TestToUnifiedEventFromLegacyRecordUsesGenerationKeyAndCumulativeTotals(t *testing.T) {
	record := LegacyAccountingRecord{
		SessionKey: persistedWGSession, EventKey: stableWGEvent,
		Username: "alice", EventType: "Interim-Update",
		InputTotalBytes: 1234567, OutputTotalBytes: 7654321,
		EventTime: 1700000123,
	}
	event, err := ToUnifiedEventFromLegacyRecord(unifiedTestNode, record)
	if err != nil {
		t.Fatal(err)
	}
	if event.Protocol != "wireguard" || event.Type != "interim" ||
		event.ExternalSessionID != persistedWGSession || event.Username != "alice" ||
		event.InputBytes != record.InputTotalBytes || event.OutputBytes != record.OutputTotalBytes ||
		event.EventTime != record.EventTime {
		t.Fatalf("legacy row was not mapped as cumulative unified event: %+v", event)
	}
	retry, err := ToUnifiedEventFromLegacyRecord(unifiedTestNode, record)
	if err != nil || retry != event {
		t.Fatalf("retry changed event identity or payload: retry=%+v err=%v", retry, err)
	}
}

func TestToUnifiedEventFromLegacyRecordRejectsUnknownLifecycle(t *testing.T) {
	record := LegacyAccountingRecord{
		SessionKey: persistedWGSession, EventKey: stableWGEvent,
		Username: "alice", EventType: "Start", EventTime: 1700000123,
	}
	if _, err := ToUnifiedEventFromLegacyRecord(unifiedTestNode, record); err == nil {
		t.Fatal("adapter invented support for an unobserved legacy lifecycle type")
	}
}
