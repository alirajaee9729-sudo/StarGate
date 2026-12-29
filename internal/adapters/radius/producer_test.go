package radius

import (
	"testing"

	"ovl-rebuilt-api/internal/accounting"
)

func TestToUnifiedEventMapsLifecycleAndGigawords(t *testing.T) {
	cases := []struct {
		status string
		want   string
	}{
		{"Start", "start"}, {"Interim-Update", "interim"}, {"Stop", "stop"},
	}
	for _, tc := range cases {
		t.Run(tc.want, func(t *testing.T) {
			record := Record{
				Protocol: accounting.L2TP, SessionID: "acct-77", Username: "alice",
				Status: tc.status, InputOctets: 7, InputGigawords: 2,
				OutputOctets: 9, OutputGigawords: 3, EventTime: 1700000100,
			}
			got, err := ToUnifiedEvent(testNodeUUID, record)
			if err != nil {
				t.Fatal(err)
			}
			if got.Type != tc.want || got.Protocol != "l2tp" || got.ExternalSessionID != record.SessionID || got.Username != record.Username {
				t.Fatalf("unexpected mapping: %+v", got)
			}
			if got.InputBytes != (uint64(2)<<32)+7 || got.OutputBytes != (uint64(3)<<32)+9 {
				t.Fatalf("Gigawords not combined correctly: %+v", got)
			}
			if got.EventTime != record.EventTime {
				t.Fatalf("source timestamp changed: got %d want %d", got.EventTime, record.EventTime)
			}
		})
	}
}

func TestToUnifiedEventSupportsOnlyRADIUSProtocolMappings(t *testing.T) {
	for _, protocol := range []accounting.Protocol{accounting.Cisco, accounting.L2TP, accounting.IKEv2} {
		record := Record{Protocol: protocol, SessionID: "s-1", Username: "alice", Status: "Start", EventTime: 1700000000}
		got, err := ToUnifiedEvent(testNodeUUID, record)
		if err != nil {
			t.Errorf("%s rejected: %v", protocol, err)
			continue
		}
		if got.Protocol != string(protocol) {
			t.Errorf("protocol changed: got %q want %q", got.Protocol, protocol)
		}
	}
	for _, protocol := range []accounting.Protocol{accounting.OpenVPN, accounting.WireGuard, "unknown"} {
		record := Record{Protocol: protocol, SessionID: "s-1", Username: "alice", Status: "Start", EventTime: 1700000000}
		if _, err := ToUnifiedEvent(testNodeUUID, record); err == nil {
			t.Errorf("unsupported protocol %q accepted", protocol)
		}
	}
}

func TestToUnifiedEventStableRetryIdentityAndDetectablePayloadChange(t *testing.T) {
	record := Record{Protocol: accounting.IKEv2, SessionID: "ike-sa-1", SourceEventID: "source-evt-9", Username: "alice", Status: "Interim-Update", InputOctets: 100, EventTime: 1700000000}
	first, err := ToUnifiedEvent(testNodeUUID, record)
	if err != nil {
		t.Fatal(err)
	}
	retry, err := ToUnifiedEvent(testNodeUUID, record)
	if err != nil {
		t.Fatal(err)
	}
	if first != retry {
		t.Fatalf("retry changed event: first=%+v retry=%+v", first, retry)
	}
	changed := record
	changed.InputOctets++
	conflict, err := ToUnifiedEvent(testNodeUUID, changed)
	if err != nil {
		t.Fatal(err)
	}
	if conflict.EventID != first.EventID || conflict.InputBytes == first.InputBytes {
		t.Fatal("stable source ID must retain event identity while changed payload remains detectable")
	}
}

func TestToUnifiedEventRejectsMissingIdentityTimestampAndInvalidInput(t *testing.T) {
	base := Record{Protocol: accounting.Cisco, SessionID: "oc-1", Username: "alice", Status: "Start", EventTime: 1700000000}
	cases := []struct {
		name string
		edit func(*Record)
	}{
		{"missing session", func(r *Record) { r.SessionID = " " }},
		{"missing source timestamp", func(r *Record) { r.EventTime = 0 }},
		{"missing username", func(r *Record) { r.Username = " " }},
		{"unknown status", func(r *Record) { r.Status = "Alive" }},
		{"oversized session", func(r *Record) { r.SessionID = string(make([]byte, 129)) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			record := base
			tc.edit(&record)
			if _, err := ToUnifiedEvent(testNodeUUID, record); err == nil {
				t.Fatal("invalid source record accepted")
			}
		})
	}
	if _, err := ToUnifiedEvent("not-a-uuid", base); err == nil {
		t.Fatal("invalid node identity accepted")
	}
}

func TestToUnifiedEventSeparatesProtocolsAndSessions(t *testing.T) {
	base := Record{Protocol: accounting.L2TP, SessionID: "same-id", Username: "alice", Status: "Start", EventTime: 1700000000}
	l2tp, err := ToUnifiedEvent(testNodeUUID, base)
	if err != nil {
		t.Fatal(err)
	}
	otherProtocol := base
	otherProtocol.Protocol = accounting.IKEv2
	ikev2, err := ToUnifiedEvent(testNodeUUID, otherProtocol)
	if err != nil {
		t.Fatal(err)
	}
	if l2tp.SessionUUID == ikev2.SessionUUID {
		t.Fatal("same Acct-Session-Id across protocols shared a session UUID")
	}
	otherSession := base
	otherSession.SessionID = "new-id"
	newSession, err := ToUnifiedEvent(testNodeUUID, otherSession)
	if err != nil {
		t.Fatal(err)
	}
	if l2tp.SessionUUID == newSession.SessionUUID {
		t.Fatal("different Acct-Session-Id values shared a session UUID")
	}
}
