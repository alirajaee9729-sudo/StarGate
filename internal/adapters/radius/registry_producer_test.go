package radius

import (
	"encoding/json"
	"testing"

	"ovl-rebuilt-api/internal/accounting"
)

func TestRegistryBoundExecMappingScopesOCservSessionsByEndpoint(t *testing.T) {
	const server = "323e4567-e89b-42d3-a456-426614174000"
	const endpointA = "423e4567-e89b-42d3-a456-426614174000"
	const endpointB = "523e4567-e89b-42d3-a456-426614174000"
	bindings := []SourceBinding{
		{EndpointUUID: endpointA, Protocol: accounting.Cisco, NASIdentifier: "ovl-ger2-ocserv", NASIP: "198.51.100.32", NodeUUID: testNodeUUID, ServerUUID: server, Enabled: true},
		{EndpointUUID: endpointB, Protocol: accounting.Cisco, NASIdentifier: "ovl-ger2-ocserv", NASIP: "192.0.2.143", NodeUUID: testNodeUUID, ServerUUID: server, Enabled: true},
	}
	data, err := json.Marshal(bindings)
	if err != nil {
		t.Fatal(err)
	}
	registry, err := LoadSourceRegistry(data)
	if err != nil {
		t.Fatal(err)
	}
	args := func(nasIP string) []string {
		return []string{"1", "alice", "same-acct-session-id", nasIP, "10.20.30.40", "100", "200", "0", "0", "30", "1700000000", "client-mac", "ovl-ger2-ocserv"}
	}
	private, err := DecodeAndMapFreeRADIUSExecArgs(testNodeUUID, registry, accounting.Cisco, args("198.51.100.32"))
	if err != nil {
		t.Fatal(err)
	}
	public, err := DecodeAndMapFreeRADIUSExecArgs(testNodeUUID, registry, accounting.Cisco, args("192.0.2.143"))
	if err != nil {
		t.Fatal(err)
	}
	if private.SessionUUID == public.SessionUUID {
		t.Fatal("same Acct-Session-Id on distinct OCserv endpoints collided")
	}
	if private.EventID == public.EventID {
		t.Fatal("events from distinct OCserv endpoints collided")
	}
	retry, err := DecodeAndMapFreeRADIUSExecArgs(testNodeUUID, registry, accounting.Cisco, args("198.51.100.32"))
	if err != nil {
		t.Fatal(err)
	}
	if retry != private {
		t.Fatal("retry changed endpoint-scoped event identity")
	}
}

func TestRegistryBoundExecMappingRejectsUnknownEndpointAndWrongNode(t *testing.T) {
	const server = "323e4567-e89b-42d3-a456-426614174000"
	const endpoint = "423e4567-e89b-42d3-a456-426614174000"
	bindings := []SourceBinding{{EndpointUUID: endpoint, Protocol: accounting.L2TP, NASIdentifier: "ger2-l2tp", NASIP: "192.0.2.143", NodeUUID: testNodeUUID, ServerUUID: server, Enabled: true}}
	data, err := json.Marshal(bindings)
	if err != nil {
		t.Fatal(err)
	}
	registry, err := LoadSourceRegistry(data)
	if err != nil {
		t.Fatal(err)
	}
	args := []string{"1", "alice", "l2tp-sid", "192.0.2.143", "12", "10.0.0.5", "100", "200", "0", "0", "30", "1700000000", "ger2-l2tp"}
	if _, err := DecodeAndMapFreeRADIUSExecArgs(testNodeUUID, registry, accounting.L2TP, args); err != nil {
		t.Fatalf("valid binding rejected: %v", err)
	}
	unknownIP := append([]string(nil), args...)
	unknownIP[3] = "192.0.2.144"
	if _, err := DecodeAndMapFreeRADIUSExecArgs(testNodeUUID, registry, accounting.L2TP, unknownIP); err != ErrUnknownSource {
		t.Fatalf("unknown NAS IP accepted: %v", err)
	}
	if _, err := DecodeAndMapFreeRADIUSExecArgs("223e4567-e89b-42d3-a456-426614174000", registry, accounting.L2TP, args); err != ErrRadiusBindingMismatch {
		t.Fatalf("wrong node binding accepted: %v", err)
	}
}
