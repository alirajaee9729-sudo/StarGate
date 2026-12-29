package radius

import (
	"testing"

	"ovl-rebuilt-api/internal/accounting"
)

func TestDecodeFreeRADIUSExecArgsProtocolLayouts(t *testing.T) {
	cases := []struct {
		name     string
		protocol accounting.Protocol
		args     []string
	}{
		{"ocserv", accounting.Cisco, []string{"1", "alice", "oc-1", "10.20.0.1", "10.8.0.2", "12", "34", "1", "2", "90", "1700000000", "client-id", "ocserv-nas"}},
		{"l2tp", accounting.L2TP, []string{"2", "bob", "l2-1", "10.20.0.2", "1701", "10.8.0.3", "56", "78", "3", "4", "91", "1700000001", "ger2-l2tp"}},
		{"ikev2", accounting.IKEv2, []string{"3", "carol", "ike-1", "10.20.0.3", "500", "10.8.0.4", "90", "12", "5", "6", "92", "1700000002", "ger2-ikev2"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			record, nasID, nasIP, err := DecodeFreeRADIUSExecArgs(tc.protocol, tc.args)
			if err != nil {
				t.Fatal(err)
			}
			if record.Protocol != tc.protocol || record.Username == "" || record.SessionID == "" || record.EventTime < 1 || nasID == "" || nasIP == "" {
				t.Fatalf("incomplete decode: %+v nas=%q ip=%q", record, nasID, nasIP)
			}
			if tc.protocol == accounting.Cisco && (record.InputOctets != 12 || record.InputGigawords != 1 || nasID != "ocserv-nas") {
				t.Fatalf("OCserv offsets wrong: %+v nas=%q", record, nasID)
			}
			if tc.protocol == accounting.L2TP && (record.InputOctets != 56 || record.InputGigawords != 3 || nasID != "ger2-l2tp") {
				t.Fatalf("L2TP offsets wrong: %+v nas=%q", record, nasID)
			}
			if tc.protocol == accounting.IKEv2 && (record.InputOctets != 90 || record.InputGigawords != 5 || nasID != "ger2-ikev2") {
				t.Fatalf("IKEv2 offsets wrong: %+v nas=%q", record, nasID)
			}
		})
	}
}

func TestDecodeFreeRADIUSExecArgsRejectsMissingOrInvalidSourceFields(t *testing.T) {
	base := []string{"1", "alice", "s-1", "10.0.0.1", "1", "10.8.0.1", "1", "2", "0", "0", "5", "1700000000", "ger2-l2tp"}
	cases := []struct {
		name string
		edit func([]string) []string
	}{
		{"wrong count", func(a []string) []string { return a[:12] }},
		{"unknown status", func(a []string) []string { a[0] = "7"; return a }},
		{"missing session", func(a []string) []string { a[2] = ""; return a }},
		{"missing source timestamp", func(a []string) []string { a[11] = ""; return a }},
		{"invalid counter", func(a []string) []string { a[6] = "12x"; return a }},
		{"missing NAS identity", func(a []string) []string { a[12] = ""; return a }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := append([]string(nil), base...)
			if _, _, _, err := DecodeFreeRADIUSExecArgs(accounting.L2TP, tc.edit(a)); err == nil {
				t.Fatal("invalid exec arguments accepted")
			}
		})
	}
}

func TestDecodeFreeRADIUSExecArgsAcceptsStatusNamesAndNumbers(t *testing.T) {
	for _, status := range []string{"1", "Start", "2", "Stop", "3", "Interim-Update"} {
		t.Run(status, func(t *testing.T) {
			args := []string{status, "alice", "s-1", "10.0.0.1", "1701", "10.8.0.1", "1", "2", "0", "0", "5", "1700000000", "ger2-l2tp"}
			if _, _, _, err := DecodeFreeRADIUSExecArgs(accounting.L2TP, args); err != nil {
				t.Fatalf("status %q rejected: %v", status, err)
			}
		})
	}
}

func TestExecArgsRegistryAndUnifiedEventIntegration(t *testing.T) {
	const nodeID = "123e4567-e89b-42d3-a456-426614174000"
	const serverID = "223e4567-e89b-42d3-a456-426614174000"
	const endpointOCPrivate = "323e4567-e89b-42d3-a456-426614174000"
	const endpointOCPublic = "423e4567-e89b-42d3-a456-426614174000"
	const endpointL2TP = "523e4567-e89b-42d3-a456-426614174000"
	const endpointIKE = "623e4567-e89b-42d3-a456-426614174000"
	registryJSON := `[
		{"endpoint_uuid":"` + endpointOCPrivate + `","protocol":"ocserv","nas_identifier":"ovl-ger2-ocserv","nas_ip":"198.51.100.32","node_uuid":"` + nodeID + `","server_uuid":"` + serverID + `","enabled":true},
		{"endpoint_uuid":"` + endpointOCPublic + `","protocol":"ocserv","nas_identifier":"ovl-ger2-ocserv","nas_ip":"192.0.2.143","node_uuid":"` + nodeID + `","server_uuid":"` + serverID + `","enabled":true},
		{"endpoint_uuid":"` + endpointL2TP + `","protocol":"l2tp","nas_identifier":"ger2-l2tp","nas_ip":"192.0.2.143","node_uuid":"` + nodeID + `","server_uuid":"` + serverID + `","enabled":true},
		{"endpoint_uuid":"` + endpointIKE + `","protocol":"ikev2","nas_identifier":"ovl-ger2-ikev2","nas_ip":"192.0.2.143","node_uuid":"` + nodeID + `","server_uuid":"` + serverID + `","enabled":true}
	]`
	registry, err := LoadSourceRegistry([]byte(registryJSON))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name         string
		protocol     accounting.Protocol
		args         []string
		wantNAS      string
		wantIP       string
		wantEndpoint string
	}{
		{"ocserv-private", accounting.Cisco, []string{"Start", "alice", "oc-1", "198.51.100.32", "10.8.0.2", "12", "34", "1", "2", "90", "1700000000", "client", "ovl-ger2-ocserv"}, "ovl-ger2-ocserv", "198.51.100.32", endpointOCPrivate},
		{"ocserv-public", accounting.Cisco, []string{"2", "alice", "oc-2", "192.0.2.143", "10.8.0.3", "22", "44", "0", "0", "90", "1700000001", "client", "ovl-ger2-ocserv"}, "ovl-ger2-ocserv", "192.0.2.143", endpointOCPublic},
		{"l2tp", accounting.L2TP, []string{"Interim-Update", "bob", "l2-1", "192.0.2.143", "1701", "10.8.0.4", "56", "78", "3", "4", "91", "1700000002", "ger2-l2tp"}, "ger2-l2tp", "192.0.2.143", endpointL2TP},
		{"ikev2", accounting.IKEv2, []string{"Stop", "carol", "ike-1", "192.0.2.143", "500", "10.8.0.5", "90", "12", "5", "6", "92", "1700000003", "ovl-ger2-ikev2"}, "ovl-ger2-ikev2", "192.0.2.143", endpointIKE},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			record, nas, ip, err := DecodeFreeRADIUSExecArgs(tc.protocol, tc.args)
			if err != nil {
				t.Fatal(err)
			}
			binding, err := registry.Resolve(tc.protocol, nas, ip)
			if err != nil {
				t.Fatal(err)
			}
			if binding.EndpointUUID != tc.wantEndpoint {
				t.Fatalf("resolved endpoint %s, want %s", binding.EndpointUUID, tc.wantEndpoint)
			}
			event, err := ToUnifiedEvent(binding.NodeUUID, record)
			if err != nil {
				t.Fatal(err)
			}
			if event.Protocol != string(tc.protocol) || event.Username != record.Username || event.ExternalSessionID != record.SessionID || event.EventTime != record.EventTime {
				t.Fatalf("unexpected unified event: %+v", event)
			}
		})
	}
	if _, err := registry.Resolve(accounting.Cisco, "ovl-ger2-ocserv", "198.51.100.31"); err == nil {
		t.Fatal("GER1 private NAS IP resolved against GER2 registry")
	}
}

func TestDecodeFreeRADIUSExecArgsTreatsOmittedCountersAsZero(t *testing.T) {
	args := []string{"Start", "alice", "s-1", "10.0.0.1", "1701", "10.8.0.1", "", "", "", "", "", "1700000000", "ger2-l2tp"}
	record, _, _, err := DecodeFreeRADIUSExecArgs(accounting.L2TP, args)
	if err != nil {
		t.Fatal(err)
	}
	if record.InputOctets != 0 || record.OutputOctets != 0 || record.InputGigawords != 0 || record.OutputGigawords != 0 {
		t.Fatalf("omitted counters were not zero: %+v", record)
	}
}

func TestExecCounterPresencePolicy(t *testing.T) {
	for _, status := range []string{"Start", "Interim-Update", "Stop"} {
		args := []string{status, "alice", "s-1", "192.0.2.1", "1701", "10.0.0.1", "0", "0", "0", "0", "1", "1700000000", "test-nas"}
		if _, _, _, err := DecodeFreeRADIUSExecArgs(accounting.L2TP, args); err != nil {
			t.Fatal(err)
		}
		for i := 6; i <= 9; i++ {
			missing := append([]string(nil), args...)
			missing[i] = ""
			_, _, _, err := DecodeFreeRADIUSExecArgs(accounting.L2TP, missing)
			if (err == nil) != (status == "Start") {
				t.Fatalf("status %s missing counter %d: %v", status, i, err)
			}
		}
		args[6] = "12"
		args[8] = ""
		if _, _, _, err := DecodeFreeRADIUSExecArgs(accounting.L2TP, args); err == nil {
			t.Fatalf("%s: incomplete nonzero observation accepted", status)
		}
	}
}
