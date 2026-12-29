package radius

import (
	"errors"
	"strings"
	"testing"

	"ovl-rebuilt-api/internal/accounting"
)

const registryFixture = `[
 {"endpoint_uuid":"340386f3-aaaa-4bbb-8ccc-000000000001","protocol":"ocserv","nas_identifier":"ovl-ger1-ocserv","nas_ip":"198.51.100.31","node_uuid":"da2943b6-aaaa-4bbb-8ccc-000000000001","server_uuid":"33f1d666-aaaa-4bbb-8ccc-000000000001","enabled":false},
 {"endpoint_uuid":"340473b1-aaaa-4bbb-8ccc-000000000001","protocol":"ocserv","nas_identifier":"ovl-ger2-ocserv","nas_ip":"198.51.100.32","node_uuid":"efa3fdb3-aaaa-4bbb-8ccc-000000000001","server_uuid":"33f1db00-aaaa-4bbb-8ccc-000000000001","enabled":true},
 {"endpoint_uuid":"34045459-aaaa-4bbb-8ccc-000000000001","protocol":"ocserv","nas_identifier":"ovl-ger2-ocserv","nas_ip":"192.0.2.143","node_uuid":"efa3fdb3-aaaa-4bbb-8ccc-000000000001","server_uuid":"33f1db00-aaaa-4bbb-8ccc-000000000001","enabled":true},
 {"endpoint_uuid":"3404b5c2-aaaa-4bbb-8ccc-000000000001","protocol":"l2tp","nas_identifier":"ger2-l2tp","nas_ip":"192.0.2.143","node_uuid":"efa3fdb3-aaaa-4bbb-8ccc-000000000001","server_uuid":"33f1db00-aaaa-4bbb-8ccc-000000000001","enabled":true},
 {"endpoint_uuid":"340492e9-aaaa-4bbb-8ccc-000000000001","protocol":"ikev2","nas_identifier":"ovl-ger2-ikev2","nas_ip":"192.0.2.143","node_uuid":"efa3fdb3-aaaa-4bbb-8ccc-000000000001","server_uuid":"33f1db00-aaaa-4bbb-8ccc-000000000001","enabled":true}
]`

func TestSourceRegistryResolveExactProtocolAndNAS(t *testing.T) {
	registry, err := LoadSourceRegistry([]byte(registryFixture))
	if err != nil {
		t.Fatal(err)
	}
	got, err := registry.Resolve(accounting.L2TP, "ger2-l2tp", "192.0.2.143")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := registry.Resolve(accounting.Cisco, "ovl-ger2-ocserv", "192.0.2.143"); err != nil {
		t.Fatalf("second OCserv endpoint not resolved: %v", err)
	}
	if got.NodeUUID != "efa3fdb3-aaaa-4bbb-8ccc-000000000001" || got.ServerUUID != "33f1db00-aaaa-4bbb-8ccc-000000000001" {
		t.Fatalf("unexpected binding: %+v", got)
	}
}

func TestSourceRegistryFailsClosed(t *testing.T) {
	registry, err := LoadSourceRegistry([]byte(registryFixture))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		protocol accounting.Protocol
		nas      string
		ip       string
	}{
		{accounting.IKEv2, "ger2-l2tp", "192.0.2.143"}, {accounting.L2TP, "unknown", "192.0.2.143"}, {accounting.Cisco, "ovl-ger2-ocserv ", "198.51.100.32"},
		{accounting.Cisco, "ovl-ger1-ocserv", "198.51.100.31"},
	}
	for _, tc := range cases {
		if _, err := registry.Resolve(tc.protocol, tc.nas, tc.ip); !errors.Is(err, ErrUnknownSource) {
			t.Errorf("Resolve(%q,%q) error = %v", tc.protocol, tc.nas, err)
		}
	}
}

func TestLoadSourceRegistryRejectsMalformedAndAmbiguousInput(t *testing.T) {
	bad := []string{
		`[]`,
		stringsReplace(registryFixture, `"enabled":true}`, `"enabled":true,"extra":1}`),
		stringsReplace(stringsReplace(stringsReplace(registryFixture, `"protocol":"l2tp"`, `"protocol":"ocserv"`), `"nas_identifier":"ger2-l2tp"`, `"nas_identifier":"ovl-ger2-ocserv"`), `"nas_ip":"192.0.2.143"`, `"nas_ip":"198.51.100.32"`),
		stringsReplace(registryFixture, `"node_uuid":"efa3fdb3-aaaa-4bbb-8ccc-000000000001"`, `"node_uuid":"NOT-A-UUID"`),
		registryFixture + ` {}`,
	}
	for i, input := range bad {
		if _, err := LoadSourceRegistry([]byte(input)); !errors.Is(err, ErrInvalidSourceRegistry) {
			t.Errorf("case %d: expected invalid registry, got %v", i, err)
		}
	}
}

func stringsReplace(s, old, replacement string) string {
	return strings.Replace(s, old, replacement, 1)
}

func TestRegistryRejectsAmbiguousJSONFields(t *testing.T) {
	for _, replacement := range []string{
		`"enabled":false,"enabled":true`,
		`"Enabled":true`,
		`"enabled":null`,
	} {
		if _, err := LoadSourceRegistry([]byte(strings.Replace(registryFixture, `"enabled":false`, replacement, 1))); err == nil {
			t.Fatalf("accepted ambiguous registry: %s", replacement)
		}
	}
}
