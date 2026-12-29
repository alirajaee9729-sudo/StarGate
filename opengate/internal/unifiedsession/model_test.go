package unifiedsession

import (
	"strings"
	"testing"
	"time"
)

const testUUID = "123e4567-e89b-42d3-a456-426614174099"

func TestReservationValidation(t *testing.T) {
	good := ReservationRequest{ReservationUUID: testUUID, SessionUUID: "123e4567-e89b-42d3-a456-426614174098", UserID: 42, SessionLimit: 3, TTL: 30 * time.Second}
	if err := good.Validate(); err != nil {
		t.Fatalf("valid request rejected: %v", err)
	}
	bad := good
	bad.SessionLimit = 0
	if err := bad.Validate(); err == nil {
		t.Fatal("zero limit accepted")
	}
	bad = good
	bad.TTL = 25 * time.Hour
	if err := bad.Validate(); err == nil {
		t.Fatal("excessive lease accepted")
	}
	bad = good
	bad.SessionUUID = "not-a-uuid"
	if err := bad.Validate(); err == nil {
		t.Fatal("invalid UUID accepted")
	}
}

func TestEventValidationAndSessionKey(t *testing.T) {
	e := Event{NodeUUID: testUUID, EventKey: strings.Repeat("a", 64), SessionUUID: "123e4567-e89b-42d3-a456-426614174098", Protocol: OpenVPN, ExternalSessionID: "vpn-1", UserID: 42, Username: "alice", Type: Start, EventTime: 100, ReceivedAt: 101, LeaseTTL: 90 * time.Second, PayloadSHA256: strings.Repeat("b", 64)}
	if err := e.Validate(); err != nil {
		t.Fatalf("valid event rejected: %v", err)
	}
	key, err := SessionKey(e.NodeUUID, e.Protocol, e.ExternalSessionID)
	if err != nil {
		t.Fatal(err)
	}
	if len(key) != 64 {
		t.Fatalf("session key length=%d", len(key))
	}
	bad := e
	bad.PayloadSHA256 = "bad"
	if err := bad.Validate(); err == nil {
		t.Fatal("invalid payload digest accepted")
	}
	bad = e
	bad.LeaseTTL = 0
	if err := bad.Validate(); err == nil {
		t.Fatal("Start without lease accepted")
	}
}

func TestCounterDeltaHandlesCounterReset(t *testing.T) {
	if got := CounterDelta(100, 150); got != 50 {
		t.Fatalf("delta=%d", got)
	}
	if got := CounterDelta(150, 10); got != 10 {
		t.Fatalf("reset delta=%d", got)
	}
}

func TestSessionKeyForIdentitySeparatesEndpointScopedSessionUUIDs(t *testing.T) {
	const node = testUUID
	const sessionA = "123e4567-e89b-42d3-a456-426614174098"
	const sessionB = "123e4567-e89b-42d3-a456-426614174097"
	first, err := SessionKeyForIdentity(node, OCserv, "same-acct-session-id", sessionA)
	if err != nil {
		t.Fatal(err)
	}
	second, err := SessionKeyForIdentity(node, OCserv, "same-acct-session-id", sessionB)
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatal("different endpoint-scoped session UUIDs collided on session_key")
	}
	retry, err := SessionKeyForIdentity(node, OCserv, "same-acct-session-id", sessionA)
	if err != nil {
		t.Fatal(err)
	}
	if retry != first {
		t.Fatal("same session identity did not produce stable session_key")
	}
}
