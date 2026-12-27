package statusdb

import (
	"testing"

	"ovl-rebuilt-api/internal/protocol"
)

func TestConnectRequestFromWireUsesProfileNameAsUsername(t *testing.T) {
	got := ConnectRequestFromWire(protocol.ClientData{ProfileName: "user-a", Server: "ger2", IP: "10.0.0.2"})
	if got.Username != "user-a" || got.ProfileName != "user-a" || got.Server != "ger2" || got.IP != "10.0.0.2" {
		t.Fatalf("unexpected mapping: %+v", got)
	}
}

func TestDisconnectRequestFromWireConvertsByteCountersToDecimalMB(t *testing.T) {
	got := DisconnectRequestFromWire(protocol.ClientData{ProfileName: "user-a", Server: "ger2", IP: "10.0.0.2", Br: 2049000, Bs: 4095000}, 100, 101)
	if got.Username != "user-a" || got.ProfileName != "user-a" || got.Server != "ger2" || got.IP != "10.0.0.2" || got.BR != 2 || got.BS != 4 || got.DateUpdate != 100 || got.DateDisconnect != 101 {
		t.Fatalf("unexpected mapping: %+v", got)
	}
}
