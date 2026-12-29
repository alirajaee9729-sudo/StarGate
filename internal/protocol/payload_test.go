package protocol

import (
	"testing"
)

func TestDecodeAuthRequest(t *testing.T) {
	got, err := DecodeAuthRequest([]byte(`{"rule":"profile-a","username":"u-test","password":"p-test"}`))
	if err != nil {
		t.Fatal(err)
	}
	if got.Rule != "profile-a" || got.Username != "u-test" || got.Password != "p-test" {
		t.Fatalf("unexpected decoded auth fields: %#v", got)
	}
}

func TestDecodeStatusRequestDispatchesEverySupportedOperation(t *testing.T) {
	const body = `{"up_client":{"profile_name":"basic","server":"edge-a","ip":"192.0.2.10","rule":"r1","br":1,"bs":0},"down_client":{"profile_name":"basic","server":"edge-a","ip":"192.0.2.10","br":2,"bs":3},"up_client_radius":{"profile_name":"radius","server":"edge-b","ip":"192.0.2.11"}}`
	operations, err := DecodeStatusRequest([]byte(body))
	if err != nil {
		t.Fatal(err)
	}
	if len(operations) != 3 {
		t.Fatalf("got %d operations, want 3", len(operations))
	}
	got := make(map[string]ClientData, len(operations))
	for _, operation := range operations {
		got[operation.Name] = operation.Data
	}
	if got[OperationUpClient].ProfileName != "basic" || got[OperationUpClient].Rule != "r1" || got[OperationUpClient].Br != 1 || got[OperationUpClient].Bs != 0 {
		t.Fatalf("unexpected up_client payload: %#v", got[OperationUpClient])
	}
	if got[OperationDownClient].Br != 2 || got[OperationDownClient].Bs != 3 {
		t.Fatalf("unexpected down_client payload: %#v", got[OperationDownClient])
	}
	if got[OperationUpClientRadius].ProfileName != "radius" {
		t.Fatalf("unexpected radius payload: %#v", got[OperationUpClientRadius])
	}
}

func TestDecodeStatusRequestIgnoresUnknownOperation(t *testing.T) {
	operations, err := DecodeStatusRequest([]byte(`{"unknown":{},"up_client":{"profile_name":"x"}}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(operations) != 1 || operations[0].Name != OperationUpClient {
		t.Fatalf("unexpected operations: %#v", operations)
	}
}

func TestDecodeStatusRequestRejectsInvalidJSON(t *testing.T) {
	for _, body := range []string{"", "not-json", `{"up_client":`} {
		if _, err := DecodeStatusRequest([]byte(body)); err == nil {
			t.Errorf("expected rejection for %q", body)
		}
	}
}

func TestDecodeAuthRequestMatchesSingleDecoderDecode(t *testing.T) {
	// The original binary performs one Decoder.Decode call rather than
	// unmarshalling the entire body. Trailing bytes are therefore not a
	// reason to reject an otherwise valid first JSON value.
	got, err := DecodeAuthRequest([]byte(`{"rule":"r","username":"u","password":"p"} trailing`))
	if err != nil {
		t.Fatalf("single Decode compatibility: %v", err)
	}
	if got.Rule != "r" || got.Username != "u" || got.Password != "p" {
		t.Fatalf("unexpected decoded auth fields: %#v", got)
	}
}

func TestDecodeAuthRequestRejectsInvalidFirstValue(t *testing.T) {
	for _, body := range []string{"", "not-json", `{"username":`} {
		if _, err := DecodeAuthRequest([]byte(body)); err == nil {
			t.Errorf("expected decode error for %q", body)
		}
	}
}
