package accounting

import (
	"encoding/json"
	"testing"
)

func TestAllFiveProtocolsValidate(t *testing.T) {
	for _, p := range []Protocol{OpenVPN, WireGuard, Cisco, L2TP, IKEv2} {
		e := Event{NodeUUID: "123e4567-e89b-42d3-a456-426614174000", NodeID: "node-eu-01", Protocol: p, SessionID: "session-123", Username: "test-user", UserID: 42, Type: Interim, EventTime: 1700000000}
		if err := e.Validate(); err != nil {
			t.Fatalf("%s rejected: %v", p, err)
		}
	}
}
func TestSessionKeySeparatesNodeAndProtocol(t *testing.T) {
	a, _ := SessionKey("123e4567-e89b-42d3-a456-426614174000", OpenVPN, "same-id")
	b, _ := SessionKey("123e4567-e89b-42d3-a456-426614174001", OpenVPN, "same-id")
	c, _ := SessionKey("123e4567-e89b-42d3-a456-426614174000", WireGuard, "same-id")
	if a == b || a == c || b == c {
		t.Fatal("session keys must be isolated by node and protocol")
	}
}
func TestEventKeyStableOnRetry(t *testing.T) {
	e := Event{NodeUUID: "123e4567-e89b-42d3-a456-426614174000", NodeID: "node-1", Protocol: IKEv2, SessionID: "s1", Username: "alice", UserID: 9, Type: Interim, InputBytes: 123456789, OutputBytes: 987654321, EventTime: 1700000000}
	a, err := EventKey(e)
	if err != nil {
		t.Fatal(err)
	}
	b, err := EventKey(e)
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Fatal("same event must produce same idempotency key")
	}
	e.InputBytes++
	c, _ := EventKey(e)
	if a == c {
		t.Fatal("different counter snapshot must produce a different key")
	}
}
func TestCounterDeltaPreservesBytesAndReset(t *testing.T) {
	if got := CounterDelta(999999, 1000001); got != 2 {
		t.Fatalf("expected exact 2-byte delta, got %d", got)
	}
	if got := CounterDelta(900, 12); got != 12 {
		t.Fatalf("counter reset must contribute current value, got %d", got)
	}
	if got := DecimalMB(1234567); got < 1.2345669 || got > 1.2345671 {
		t.Fatalf("unexpected decimal MB conversion: %.9f", got)
	}
}

func TestEventAllowsOpenGateUserIDResolution(t *testing.T) {
	e := Event{
		NodeUUID: "123e4567-e89b-42d3-a456-426614174000",
		NodeID:   "node-01", Protocol: OpenVPN, SessionID: "session-01",
		Username: "example-user", Type: Start, EventTime: 1700000000,
	}
	if err := e.Validate(); err != nil {
		t.Fatalf("username-only event should be valid before OpenGate resolves user ID: %v", err)
	}
}

func TestEventJSONSnakeCaseContract(t *testing.T) {
	payload := []byte(`{"node_uuid":"123e4567-e89b-42d3-a456-426614174000","node_id":"node-01","protocol":"openvpn","session_id":"s-01","username":"example-user","type":"Start","input_bytes":0,"output_bytes":0,"event_time":1700000000}`)
	var event Event
	if err := json.Unmarshal(payload, &event); err != nil {
		t.Fatal(err)
	}
	if err := event.Validate(); err != nil {
		t.Fatalf("snake_case event contract rejected: %v", err)
	}
	if event.UserID != 0 {
		t.Fatalf("user ID should be resolved by OpenGate, got %d", event.UserID)
	}
}
