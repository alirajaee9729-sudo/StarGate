package main

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"ovl-rebuilt-api/internal/accounting"
	"ovl-rebuilt-api/internal/adapters/radius"
	"ovl-rebuilt-api/internal/nodeagent"
)

const nodeUUID = "123e4567-e89b-42d3-a456-426614174000"
const testNAS = "ger2-l2tp"

func TestReadAndMapJSONL(t *testing.T) {
	input := strings.Join([]string{
		`{"protocol":"ocserv","nas_identifier":"ocserv-source","nas_ip":"10.0.0.1","acct_session_id":"oc-42","username":"alice","acct_status_type":"Start","input_octets":12,"input_gigawords":1,"output_octets":34,"output_gigawords":2,"event_timestamp":1700000000}`,
		`{"protocol":"l2tp","nas_identifier":"ger2-l2tp","nas_ip":"192.0.2.143","acct_session_id":"l2-42","source_event_id":"packet-2","username":"bob","acct_status_type":"Interim-Update","input_octets":100,"output_octets":0,"input_gigawords":0,"output_gigawords":0,"event_timestamp":1700000001}`,
		`{"protocol":"ikev2","nas_identifier":"ikev2-source","nas_ip":"10.0.0.2","acct_session_id":"ike-42","username":"carol","acct_status_type":"Stop","input_octets":0,"output_octets":0,"input_gigawords":0,"output_gigawords":0,"event_timestamp":1700000002}`,
	}, "\n")
	events, err := readAndMap(strings.NewReader(input), nodeUUID, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 3 {
		t.Fatalf("got %d events, want 3", len(events))
	}
	if events[0].Protocol != string(accounting.Cisco) || events[0].Type != "start" || events[0].InputBytes != (uint64(1)<<32)+12 || events[0].OutputBytes != (uint64(2)<<32)+34 {
		t.Fatalf("unexpected OCserv mapping: %+v", events[0])
	}
	if events[1].Protocol != string(accounting.L2TP) || events[1].Type != "interim" || events[1].EventID == "" {
		t.Fatalf("unexpected L2TP mapping: %+v", events[1])
	}
	if events[2].Protocol != string(accounting.IKEv2) || events[2].Type != "stop" {
		t.Fatalf("unexpected IKEv2 mapping: %+v", events[2])
	}
}

func TestReadAndMapRejectsInvalidInputAsWholeBatch(t *testing.T) {
	valid := `{"protocol":"l2tp","nas_identifier":"ger2-l2tp","nas_ip":"192.0.2.143","acct_session_id":"s-1","username":"alice","acct_status_type":"Start","event_timestamp":1700000000}`
	cases := []struct{ name, second string }{
		{"missing timestamp", `{"protocol":"l2tp","nas_identifier":"ger2-l2tp","nas_ip":"192.0.2.143","acct_session_id":"s-1","username":"alice","acct_status_type":"Start"}`},
		{"missing session", `{"protocol":"l2tp","nas_identifier":"ger2-l2tp","nas_ip":"192.0.2.143","username":"alice","acct_status_type":"Start","event_timestamp":1700000000}`},
		{"unknown field", `{"protocol":"l2tp","nas_identifier":"ger2-l2tp","nas_ip":"192.0.2.143","acct_session_id":"s-1","username":"alice","acct_status_type":"Start","event_timestamp":1700000000,"arrival_time":1700000001}`},
		{"unknown status", `{"protocol":"l2tp","nas_identifier":"ger2-l2tp","nas_ip":"192.0.2.143","acct_session_id":"s-1","username":"alice","acct_status_type":"Accounting-On","event_timestamp":1700000000}`},
		{"trailing JSON", valid + ` {}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := readAndMap(strings.NewReader(valid+"\n"+tc.second), nodeUUID, testNAS, accounting.L2TP); err == nil {
				t.Fatal("invalid second record accepted")
			}
		})
	}
}

func TestRunEmitsNothingWhenLaterRecordInvalid(t *testing.T) {
	valid := `{"protocol":"l2tp","nas_identifier":"ger2-l2tp","nas_ip":"192.0.2.143","acct_session_id":"s-1","username":"alice","acct_status_type":"Start","event_timestamp":1700000000}`
	file := t.TempDir() + "/input.jsonl"
	if err := os.WriteFile(file, []byte(valid+"\n{}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var output, diagnostics bytes.Buffer
	registry := t.TempDir() + "/registry.json"
	registryJSON := `[{"endpoint_uuid":"3404b5c2-aaaa-4bbb-8ccc-000000000001","protocol":"l2tp","nas_identifier":"ger2-l2tp","nas_ip":"192.0.2.143","node_uuid":"123e4567-e89b-42d3-a456-426614174000","server_uuid":"33f1db00-aaaa-4bbb-8ccc-000000000001","enabled":true}]`
	if err := os.WriteFile(registry, []byte(registryJSON), 0600); err != nil {
		t.Fatal(err)
	}
	err := run([]string{"-registry", registry, "-input", file}, &output, &diagnostics)
	if err == nil {
		t.Fatal("invalid batch accepted")
	}
	if output.Len() != 0 {
		t.Fatalf("partial batch leaked to stdout: %q", output.String())
	}
}

func TestReadAndMapPinsNASIdentifierAndProtocol(t *testing.T) {
	valid := `{"protocol":"l2tp","nas_identifier":"ger2-l2tp","nas_ip":"192.0.2.143","acct_session_id":"s-1","username":"alice","acct_status_type":"Start","event_timestamp":1700000000}`
	if _, err := readAndMap(strings.NewReader(valid), nodeUUID, testNAS, accounting.L2TP); err != nil {
		t.Fatalf("matching source rejected: %v", err)
	}
	if _, err := readAndMap(strings.NewReader(valid), nodeUUID, "ovl-ger1-l2tp", accounting.L2TP); err == nil {
		t.Fatal("foreign NAS-Identifier accepted")
	}
	if _, err := readAndMap(strings.NewReader(valid), nodeUUID, testNAS, accounting.IKEv2); err == nil {
		t.Fatal("protocol mismatch accepted")
	}
}

func TestReadAndMapRegistryResolvesNodeByExactNAS(t *testing.T) {
	registry, err := radius.LoadSourceRegistry([]byte(`[{
		"endpoint_uuid":"3404b5c2-aaaa-4bbb-8ccc-000000000001","protocol":"l2tp","nas_identifier":"ger2-l2tp","nas_ip":"192.0.2.143",
		"node_uuid":"efa3fdb3-aaaa-4bbb-8ccc-000000000001",
		"server_uuid":"33f1db00-aaaa-4bbb-8ccc-000000000001","enabled":true
	}]`))
	if err != nil {
		t.Fatal(err)
	}
	input := `{"protocol":"l2tp","nas_identifier":"ger2-l2tp","nas_ip":"192.0.2.143","acct_session_id":"s-9","username":"alice","acct_status_type":"Start","event_timestamp":1700000000}`
	events, err := readAndMapRegistry(strings.NewReader(input), registry)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].SessionUUID == "" {
		t.Fatalf("unexpected events: %+v", events)
	}
	if _, err := readAndMapRegistry(strings.NewReader(strings.Replace(input, "ger2-l2tp", "ger1-l2tp", 1)), registry); err == nil {
		t.Fatal("unknown NAS was accepted")
	}
}

func TestReadAndMapRegistryRequiresExactNASIP(t *testing.T) {
	registry, err := radius.LoadSourceRegistry([]byte(`[{
		"endpoint_uuid":"3404b5c2-aaaa-4bbb-8ccc-000000000001","protocol":"l2tp","nas_identifier":"ger2-l2tp","nas_ip":"192.0.2.143",
		"node_uuid":"efa3fdb3-aaaa-4bbb-8ccc-000000000001",
		"server_uuid":"33f1db00-aaaa-4bbb-8ccc-000000000001","enabled":true
	}]`))
	if err != nil {
		t.Fatal(err)
	}
	base := `{"protocol":"l2tp","nas_identifier":"ger2-l2tp","nas_ip":"192.0.2.143","acct_session_id":"s-9","username":"alice","acct_status_type":"Start","event_timestamp":1700000000}`
	if _, err := readAndMapRegistry(strings.NewReader(base), registry); err != nil {
		t.Fatalf("exact NAS-IP rejected: %v", err)
	}
	wrong := strings.Replace(base, "192.0.2.143", "198.51.100.32", 1)
	if _, err := readAndMapRegistry(strings.NewReader(wrong), registry); err == nil {
		t.Fatal("Framed-IP/foreign NAS-IP accepted as endpoint identity")
	}
	missing := strings.Replace(base, `,"nas_ip":"192.0.2.143"`, "", 1)
	if _, err := readAndMapRegistry(strings.NewReader(missing), registry); err == nil {
		t.Fatal("missing NAS-IP accepted")
	}
}

func TestStrictRecordRejectsAmbiguousFields(t *testing.T) {
	base := `{"protocol":"l2tp","nas_identifier":"ger2-l2tp","nas_ip":"192.0.2.143","acct_session_id":"s-1","username":"alice","acct_status_type":"Start","event_timestamp":1700000000,"input_octets":10}`
	for _, replacement := range []string{
		`"input_octets":10,"input_octets":20`,
		`"INPUT_OCTETS":10`,
		`"input_octets":null`,
		`"input_octets":-1`,
		`"input_octets":4294967296`,
		`"input_octets":1.5`,
		`"input_octets":"10"`,
		`"input_octets":10,"input_\u006fctets":20`,
	} {
		input := strings.Replace(base, `"input_octets":10`, replacement, 1)
		if _, err := readAndMap(strings.NewReader(input), nodeUUID, testNAS, accounting.L2TP); err == nil {
			t.Fatalf("accepted invalid field: %s", replacement)
		}
	}
}

func TestRegistryJSONLUsesTrustedEndpointIdentity(t *testing.T) {
	registry, err := radius.LoadSourceRegistry([]byte(`[
 {"endpoint_uuid":"3404b5c2-aaaa-4bbb-8ccc-000000000001","protocol":"l2tp","nas_identifier":"source-a","nas_ip":"192.0.2.1","node_uuid":"123e4567-e89b-42d3-a456-426614174000","server_uuid":"33f1db00-aaaa-4bbb-8ccc-000000000001","enabled":true},
 {"endpoint_uuid":"3404b5c3-aaaa-4bbb-8ccc-000000000001","protocol":"l2tp","nas_identifier":"source-b","nas_ip":"192.0.2.2","node_uuid":"123e4567-e89b-42d3-a456-426614174000","server_uuid":"33f1db00-aaaa-4bbb-8ccc-000000000001","enabled":true}
 ]`))
	if err != nil {
		t.Fatal(err)
	}
	first := `{"protocol":"l2tp","nas_identifier":"source-a","nas_ip":"192.0.2.1","acct_session_id":"same","username":"alice","acct_status_type":"Start","event_timestamp":1700000000}`
	second := strings.Replace(strings.Replace(first, "source-a", "source-b", 1), "192.0.2.1", "192.0.2.2", 1)
	events, err := readAndMapRegistry(strings.NewReader(first+"\n"+second+"\n"+first), registry)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 3 || events[0].SessionUUID == events[1].SessionUUID || events[0].EventID == events[1].EventID || events[0] != events[2] {
		t.Fatal("endpoint isolation or retry identity failed")
	}
}

func TestCounterPresenceBeforeSpool(t *testing.T) {
	base := `{"protocol":"l2tp","nas_identifier":"ger2-l2tp","nas_ip":"192.0.2.143","acct_session_id":"s-1","username":"alice","acct_status_type":"Interim-Update","event_timestamp":1700000000,"input_octets":0,"output_octets":0,"input_gigawords":0,"output_gigawords":0}`
	events, err := readAndMap(strings.NewReader(base+"\n"+base), nodeUUID, testNAS, accounting.L2TP)
	if err != nil {
		t.Fatal(err)
	}
	spool, err := nodeagent.NewUnifiedSpool(t.TempDir() + "/spool")
	if err != nil {
		t.Fatal(err)
	}
	for _, event := range events {
		if err := spool.Enqueue(event); err != nil {
			t.Fatal(err)
		}
	}
	for _, field := range []string{"input_octets", "output_octets", "input_gigawords", "output_gigawords"} {
		invalid := strings.Replace(base, `,"`+field+`":0`, "", 1)
		if events, err := readAndMap(strings.NewReader(base+"\n"+invalid), nodeUUID, testNAS, accounting.L2TP); err == nil || events != nil {
			t.Fatalf("missing %s accepted", field)
		}
	}
	pending, err := spool.Pending()
	if err != nil || len(pending) != 1 || pending[0] != events[0] {
		t.Fatalf("retry or zero counter changed spool: %v", err)
	}
}
