package nodeagent_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"ovl-rebuilt-api/internal/accounting"
	"ovl-rebuilt-api/internal/adapters/openvpn"
	"ovl-rebuilt-api/internal/adapters/wireguard"
	"ovl-rebuilt-api/internal/nodeagent"
)

// Produce two concurrent OpenVPN clients with the same name and two
// consecutive WireGuard generations for the same synthetic user.
func vpnFixtures(t *testing.T, now int64) []nodeagent.UnifiedEvent {
	t.Helper()
	dir := t.TempDir()
	sp, err := nodeagent.NewUnifiedSpool(filepath.Join(dir, "spool"))
	if err != nil {
		t.Fatal(err)
	}
	policy := openvpn.LifecyclePolicy{MissedSnapshotsBeforeStop: 2, MaxSnapshotGapSeconds: 30}
	for step := 0; step < 4; step++ {
		snap := openvpn.StatusSnapshot{ServerTime: now - 3 + int64(step)}
		if step < 2 {
			for i := 1; i <= 2; i++ {
				snap.Clients = append(snap.Clients, openvpn.StatusClient{
					CommonName: "shared", Username: "shadow-user", ConnectedSinceAt: now - 4,
					ClientID: uint64(i), PeerID: uint64(i), HasClientID: true, HasPeerID: true,
					RealAddress: fmt.Sprintf("192.0.2.%d:5000", i), VirtualAddress: fmt.Sprintf("10.0.0.%d", i),
					BytesReceived: uint64(step * (100 + i)), BytesSent: uint64(step * (200 + i)),
				})
			}
		}
		store, err := openvpn.NewLifecycleStore(filepath.Join(dir, "checkpoint.json"), sp)
		if err != nil {
			t.Fatal(err)
		}
		batch, err := store.Process(radiusNode, "test-node", radiusNode+":10001", snap, policy)
		if err != nil || len(batch) != []int{2, 2, 0, 2}[step] {
			t.Fatalf("snapshot %d: events=%d err=%v", step, len(batch), err)
		}
	}
	events, err := sp.Pending()
	if err != nil || len(events) != 6 {
		t.Fatalf("OpenVPN spool: %d %v", len(events), err)
	}
	for generation, prefix := range []string{"a", "b"} {
		key := "wireguard:test-node:" + strings.Repeat(prefix, 64)
		for step, typ := range []accounting.EventType{accounting.Start, accounting.Interim, accounting.Stop} {
			source := fmt.Sprintf("%064x", generation*3+step+1)
			id, err := wireguard.ToUnifiedIdentity(radiusNode, key, source)
			if err != nil {
				t.Fatal(err)
			}
			event, err := wireguard.ToUnifiedEvent(radiusNode, "test-node", wireguard.Payload{
				SessionID: key, SourceEventID: source, Username: "shadow-user", Type: typ,
				RXBytes: uint64(step * (generation + 1) * 101), TXBytes: uint64(step * (generation + 1) * 202),
				EventTime: now - 5 + int64(generation*3+step),
			}, id)
			if err != nil {
				t.Fatal(err)
			}
			events = append(events, nodeagent.UnifiedEvent{EventID: event.EventID, SessionUUID: event.SessionUUID, Protocol: event.Protocol, ExternalSessionID: event.ExternalSessionID, Username: event.Username, Type: event.Type, InputBytes: event.InputBytes, OutputBytes: event.OutputBytes, EventTime: event.EventTime})
		}
	}
	return events
}
