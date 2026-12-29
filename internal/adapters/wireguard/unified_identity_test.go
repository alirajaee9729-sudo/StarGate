package wireguard

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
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

func TestResolveLegacySessionGenerationRequiresExactlyOneIntervalMatch(t *testing.T) {
	pub := "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	sum := sha256.Sum256([]byte(pub))
	peerKey := "wireguard:ger1:" + hex.EncodeToString(sum[:])
	base := LegacyAccountingSourceEvent{
		PeerAccountingKey: peerKey, UserID: 42, Server: "ger1", EventKey: stableWGEvent,
		Username: "alice", EventType: "Interim-Update", InputTotalBytes: 1200,
		OutputTotalBytes: 3400, EventTime: 150,
	}
	candidate := LegacySessionCandidate{
		SessionKey: persistedWGSession, UserID: 42, Server: "ger1", PublicKey: pub,
		StartedAt: 100, LastUpdate: 200,
	}
	got, err := ResolveLegacySessionGeneration(base, []LegacySessionCandidate{candidate})
	if err != nil || got.SessionKey != persistedWGSession {
		t.Fatalf("unique generation not resolved: got=%+v err=%v", got, err)
	}
	if _, err := ResolveLegacySessionGeneration(base, nil); !errors.Is(err, ErrWireGuardGenerationUnmatched) {
		t.Fatalf("expected unmatched error, got %v", err)
	}
	second := candidate
	second.SessionKey = "wireguard:ger1:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	if _, err := ResolveLegacySessionGeneration(base, []LegacySessionCandidate{candidate, second}); !errors.Is(err, ErrWireGuardGenerationAmbiguous) {
		t.Fatalf("expected ambiguous error, got %v", err)
	}
}

func TestResolveLegacySessionGenerationRejectsWrongPeerUserServerAndTime(t *testing.T) {
	pub := "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	sum := sha256.Sum256([]byte(pub))
	base := LegacyAccountingSourceEvent{
		PeerAccountingKey: "wireguard:ger1:" + hex.EncodeToString(sum[:]), UserID: 42,
		Server: "ger1", EventKey: stableWGEvent, Username: "alice",
		EventType: "Interim-Update", EventTime: 150,
	}
	candidate := LegacySessionCandidate{SessionKey: persistedWGSession, UserID: 42,
		Server: "ger1", PublicKey: pub, StartedAt: 100, LastUpdate: 200}
	cases := []LegacySessionCandidate{candidate}
	bad := candidate
	bad.UserID = 43
	cases = append(cases, bad)
	bad = candidate
	bad.Server = "ger2"
	cases = append(cases, bad)
	bad = candidate
	bad.StartedAt = 151
	cases = append(cases, bad)
	bad = candidate
	bad.LastUpdate = 149
	cases = append(cases, bad)
	for _, c := range cases[1:] {
		if _, err := ResolveLegacySessionGeneration(base, []LegacySessionCandidate{c}); !errors.Is(err, ErrWireGuardGenerationUnmatched) {
			t.Fatalf("candidate mismatch was not rejected: %+v err=%v", c, err)
		}
	}
	badEvent := base
	badEvent.PeerAccountingKey = "wireguard:ger1:" + strings.Repeat("0", 64)
	if _, err := ResolveLegacySessionGeneration(badEvent, []LegacySessionCandidate{candidate}); !errors.Is(err, ErrWireGuardGenerationUnmatched) {
		t.Fatalf("wrong peer accounting key accepted: %v", err)
	}
}

func TestToUnifiedEventFromShadowAssociationUsesCapturedGeneration(t *testing.T) {
	record := ShadowGenerationAssociation{
		GenerationSessionKey: persistedWGSession,
		SourceEventID:        stableWGEvent,
		Username:             "alice", EventType: "Interim-Update",
		InputTotalBytes: 12345, OutputTotalBytes: 67890,
		EventTime: 1700000999,
	}
	event, err := ToUnifiedEventFromShadowAssociation(unifiedTestNode, record)
	if err != nil {
		t.Fatal(err)
	}
	if event.ExternalSessionID != record.GenerationSessionKey || event.EventID == "" ||
		event.InputBytes != record.InputTotalBytes || event.OutputBytes != record.OutputTotalBytes ||
		event.EventTime != record.EventTime {
		t.Fatalf("shadow association not mapped exactly: %+v", event)
	}
	if _, err := ToUnifiedEventFromShadowAssociation(unifiedTestNode, ShadowGenerationAssociation{
		GenerationSessionKey: persistedWGSession, SourceEventID: stableWGEvent,
		Username: "alice", EventType: "Start", EventTime: 1,
	}); err == nil {
		t.Fatal("unexpected lifecycle type accepted")
	}
}

func TestResolveLegacySessionGenerationReconnectAndRekeyBoundaries(t *testing.T) {
	pubA := "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	pubB := "AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE="
	sumA := sha256.Sum256([]byte(pubA))
	sumB := sha256.Sum256([]byte(pubB))
	base := LegacyAccountingSourceEvent{
		PeerAccountingKey: "wireguard:ger2:" + hex.EncodeToString(sumA[:]),
		UserID:            77, Server: "ger2", EventKey: stableWGEvent,
		Username: "alice", EventType: "Interim-Update", EventTime: 200,
	}
	oldGeneration := LegacySessionCandidate{
		SessionKey: "wireguard:ger2:" + strings.Repeat("a", 64), UserID: 77,
		Server: "ger2", PublicKey: pubA, StartedAt: 100, LastUpdate: 199,
	}
	newGeneration := LegacySessionCandidate{
		SessionKey: "wireguard:ger2:" + strings.Repeat("b", 64), UserID: 77,
		Server: "ger2", PublicKey: pubA, StartedAt: 200, LastUpdate: 300,
	}
	got, err := ResolveLegacySessionGeneration(base, []LegacySessionCandidate{oldGeneration, newGeneration})
	if err != nil || got.SessionKey != newGeneration.SessionKey {
		t.Fatalf("reconnect boundary resolved to wrong generation: got=%+v err=%v", got, err)
	}

	// A changed peer public key (rekey/re-provision) is a distinct peer
	// identity. Even with the same user and time window it must not match
	// an event carrying the previous peer-accounting key.
	rekeyed := newGeneration
	rekeyed.SessionKey = "wireguard:ger2:" + strings.Repeat("c", 64)
	rekeyed.PublicKey = pubB
	if _, err := ResolveLegacySessionGeneration(base, []LegacySessionCandidate{rekeyed}); !errors.Is(err, ErrWireGuardGenerationUnmatched) {
		t.Fatalf("event matched a rekeyed public key: %v", err)
	}
	base.PeerAccountingKey = "wireguard:ger2:" + hex.EncodeToString(sumB[:])
	got, err = ResolveLegacySessionGeneration(base, []LegacySessionCandidate{rekeyed})
	if err != nil || got.SessionKey != rekeyed.SessionKey {
		t.Fatalf("new peer key did not resolve its own generation: got=%+v err=%v", got, err)
	}
}

func TestResolveLegacySessionGenerationRejectsAmbiguousReconnectBoundary(t *testing.T) {
	pub := "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	sum := sha256.Sum256([]byte(pub))
	event := LegacyAccountingSourceEvent{
		PeerAccountingKey: "wireguard:ger1:" + hex.EncodeToString(sum[:]),
		UserID:            88, Server: "ger1", EventKey: stableWGEvent,
		Username: "alice", EventType: "Interim-Update", EventTime: 200,
	}
	first := LegacySessionCandidate{SessionKey: "wireguard:ger1:" + strings.Repeat("a", 64),
		UserID: 88, Server: "ger1", PublicKey: pub, StartedAt: 100, LastUpdate: 200}
	second := LegacySessionCandidate{SessionKey: "wireguard:ger1:" + strings.Repeat("b", 64),
		UserID: 88, Server: "ger1", PublicKey: pub, StartedAt: 200, LastUpdate: 300}
	if _, err := ResolveLegacySessionGeneration(event, []LegacySessionCandidate{first, second}); !errors.Is(err, ErrWireGuardGenerationAmbiguous) {
		t.Fatalf("overlapping inclusive generation boundary was guessed: %v", err)
	}
}

func TestResolveLegacySessionGenerationRejectsInvalidBase64PublicKey(t *testing.T) {
	invalidKeys := []string{
		"!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!=",
		"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA!",
	}
	event := LegacyAccountingSourceEvent{
		PeerAccountingKey: "wireguard:ger1:" + strings.Repeat("0", 64),
		UserID:            42, Server: "ger1", EventKey: stableWGEvent,
		Username: "alice", EventType: "Interim-Update", EventTime: 150,
	}
	for _, publicKey := range invalidKeys {
		candidate := LegacySessionCandidate{SessionKey: persistedWGSession, UserID: 42,
			Server: "ger1", PublicKey: publicKey, StartedAt: 100, LastUpdate: 200}
		if _, err := ResolveLegacySessionGeneration(event, []LegacySessionCandidate{candidate}); !errors.Is(err, ErrWireGuardGenerationUnmatched) {
			t.Fatalf("invalid base64 public key accepted (%q): %v", publicKey, err)
		}
	}
}

func TestToUnifiedIdentityKeepsReconnectAndRekeyGenerationsSeparate(t *testing.T) {
	first, err := ToUnifiedIdentity(unifiedTestNode, "wireguard:ger2:"+strings.Repeat("1", 64), stableWGEvent)
	if err != nil {
		t.Fatal(err)
	}
	reconnected, err := ToUnifiedIdentity(unifiedTestNode, "wireguard:ger2:"+strings.Repeat("2", 64), stableWGEvent)
	if err != nil {
		t.Fatal(err)
	}
	rekeyed, err := ToUnifiedIdentity(unifiedTestNode, "wireguard:ger2:"+strings.Repeat("3", 64), stableWGEvent)
	if err != nil {
		t.Fatal(err)
	}
	if first.SessionUUID == reconnected.SessionUUID || reconnected.SessionUUID == rekeyed.SessionUUID || first.SessionUUID == rekeyed.SessionUUID {
		t.Fatal("distinct reconnect/rekey generations collapsed into one unified session")
	}
}
