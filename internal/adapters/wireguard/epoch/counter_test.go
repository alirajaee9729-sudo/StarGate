package epoch

import (
	"errors"
	"path/filepath"
	"testing"
)

const event1 = "123e4567-e89b-42d3-a456-426614174101"
const event2 = "123e4567-e89b-42d3-a456-426614174102"
const event3 = "123e4567-e89b-42d3-a456-426614174103"
const epoch1 = "123e4567-e89b-42d3-a456-426614174201"
const iface = "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"
const peer = "dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd"

func TestEpochCountersAreMonotonicAndOutboxIsDurable(t *testing.T) {
	j, err := Open(filepath.Join(t.TempDir(), "journal.sqlite"), nodeID, serverID)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	if err := j.StartEpoch(StartRequest{EventID: event1, EpochUUID: epoch1, InterfaceIdentity: iface, PublicKeyHash: peer, RXBytes: 100, TXBytes: 200, Evidence: ConfirmedPeerAdd, Payload: []byte("start")}); err != nil {
		t.Fatal(err)
	}
	got, err := j.ApplyInterim(event2, epoch1, 150, 260, []byte("interim-1"))
	if err != nil {
		t.Fatal(err)
	}
	if got.DeltaRX != 50 || got.DeltaTX != 60 || got.Duplicate || got.Quarantined {
		t.Fatalf("unexpected interim result: %+v", got)
	}
	dup, err := j.ApplyInterim(event2, epoch1, 150, 260, []byte("interim-1"))
	if err != nil || !dup.Duplicate {
		t.Fatalf("identical retry not idempotent: %+v %v", dup, err)
	}
	if _, err := j.ApplyInterim(event2, epoch1, 151, 260, []byte("different-payload")); !errors.Is(err, ErrEpochConflict) {
		t.Fatalf("conflicting duplicate accepted: %v", err)
	}
	rows, err := j.PendingOutbox(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].EventID != event1 || rows[1].EventID != event2 {
		t.Fatalf("unexpected outbox: %+v", rows)
	}
	if err := j.AckOutbox(event1); err != nil {
		t.Fatal(err)
	}
	rows, err = j.PendingOutbox(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].EventID != event2 {
		t.Fatalf("acknowledged event still pending: %+v", rows)
	}
}

func TestCounterRegressionIsQuarantinedAndStopsEpoch(t *testing.T) {
	j, err := Open(filepath.Join(t.TempDir(), "journal.sqlite"), nodeID, serverID)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	if err := j.StartEpoch(StartRequest{EventID: event1, EpochUUID: epoch1, InterfaceIdentity: iface, PublicKeyHash: peer, RXBytes: 100, TXBytes: 200, Evidence: BaselineOnly, Payload: []byte("baseline")}); err != nil {
		t.Fatal(err)
	}
	got, err := j.ApplyInterim(event3, epoch1, 99, 220, []byte("regressed"))
	if err != nil {
		t.Fatal(err)
	}
	if !got.Quarantined || got.DeltaRX != 0 || got.DeltaTX != 0 {
		t.Fatalf("regression not quarantined: %+v", got)
	}
	if _, err := j.ApplyInterim("123e4567-e89b-42d3-a456-426614174104", epoch1, 120, 240, []byte("after-regression")); !errors.Is(err, ErrEpochConflict) {
		t.Fatalf("uncertain epoch accepted more counters: %v", err)
	}
	var count int
	if err := j.db.QueryRow(`SELECT COUNT(*) FROM accounting_quarantine WHERE event_id=?`, event3).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("quarantine row count=%d, want 1", count)
	}
}

func TestStartEpochCannotReplaceActiveEpoch(t *testing.T) {
	j, err := Open(filepath.Join(t.TempDir(), "journal.sqlite"), nodeID, serverID)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	req := StartRequest{EventID: event1, EpochUUID: epoch1, InterfaceIdentity: iface, PublicKeyHash: peer, RXBytes: 0, TXBytes: 0, Evidence: ConfirmedPeerAdd, Payload: []byte("start")}
	if err := j.StartEpoch(req); err != nil {
		t.Fatal(err)
	}
	// Exact retry after the Start transaction committed must be idempotent,
	// even though that same epoch is now active.
	if err := j.StartEpoch(req); err != nil {
		t.Fatalf("identical Start retry failed: %v", err)
	}
	changed := req
	changed.Payload = []byte("changed-start")
	if err := j.StartEpoch(changed); !errors.Is(err, ErrEpochConflict) {
		t.Fatalf("changed Start retry accepted: %v", err)
	}
	req.EventID = event2
	req.EpochUUID = "123e4567-e89b-42d3-a456-426614174202"
	if err := j.StartEpoch(req); !errors.Is(err, ErrActiveEpochExists) {
		t.Fatalf("active epoch replaced: %v", err)
	}
}

func TestQuarantinedEventRetryIsIdempotent(t *testing.T) {
	j, err := Open(filepath.Join(t.TempDir(), "journal.sqlite"), nodeID, serverID)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	if err := j.StartEpoch(StartRequest{EventID: event1, EpochUUID: epoch1, InterfaceIdentity: iface, PublicKeyHash: peer, RXBytes: 100, TXBytes: 200, Evidence: BaselineOnly, Payload: []byte("baseline")}); err != nil {
		t.Fatal(err)
	}
	first, err := j.ApplyInterim(event3, epoch1, 99, 220, []byte("regressed"))
	if err != nil || !first.Quarantined {
		t.Fatalf("first regression: %+v %v", first, err)
	}
	retry, err := j.ApplyInterim(event3, epoch1, 99, 220, []byte("regressed"))
	if err != nil || !retry.Duplicate || !retry.Quarantined {
		t.Fatalf("quarantined retry not idempotent: %+v %v", retry, err)
	}
	if _, err := j.ApplyInterim(event3, epoch1, 99, 221, []byte("changed")); !errors.Is(err, ErrEpochConflict) {
		t.Fatalf("changed quarantined event accepted: %v", err)
	}
}

func TestCloseEpochRequiresConfirmedRemovalAndAccountsFinalDelta(t *testing.T) {
	j, err := Open(filepath.Join(t.TempDir(), "journal.sqlite"), nodeID, serverID)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	if err := j.StartEpoch(StartRequest{EventID: event1, EpochUUID: epoch1, InterfaceIdentity: iface, PublicKeyHash: peer, RXBytes: 100, TXBytes: 200, Evidence: ConfirmedPeerAdd, Payload: []byte("start")}); err != nil {
		t.Fatal(err)
	}
	unproven, err := j.CloseEpoch(CloseRequest{EventID: event2, EpochUUID: epoch1, FinalRXBytes: 120, FinalTXBytes: 240, Evidence: CloseEvidence("missing_handshake"), Payload: []byte("not-proof")})
	if !errors.Is(err, ErrCloseNotProven) || unproven.DeltaRX != 0 {
		t.Fatalf("unproven close accepted: %+v %v", unproven, err)
	}
	closed, err := j.CloseEpoch(CloseRequest{EventID: event2, EpochUUID: epoch1, FinalRXBytes: 150, FinalTXBytes: 270, Evidence: ConfirmedPeerRemove, Payload: []byte("peer-removed")})
	if err != nil {
		t.Fatal(err)
	}
	if closed.DeltaRX != 50 || closed.DeltaTX != 70 || closed.Duplicate {
		t.Fatalf("wrong final deltas: %+v", closed)
	}
	var state, active string
	var present int
	if err := j.db.QueryRow(`SELECT state FROM peer_counter_epochs WHERE epoch_uuid=?`, epoch1).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if err := j.db.QueryRow(`SELECT present,active_epoch_uuid FROM peer_kernel_state WHERE interface_identity=? AND public_key_hash=?`, iface, peer).Scan(&present, &active); err != nil {
		t.Fatal(err)
	}
	if state != "closed" || present != 0 || active != "" {
		t.Fatalf("peer not closed atomically: epoch=%s present=%d active=%q", state, present, active)
	}
	retry, err := j.CloseEpoch(CloseRequest{EventID: event2, EpochUUID: epoch1, FinalRXBytes: 150, FinalTXBytes: 270, Evidence: ConfirmedPeerRemove, Payload: []byte("peer-removed")})
	if err != nil || !retry.Duplicate {
		t.Fatalf("close retry not idempotent: %+v %v", retry, err)
	}
}

func TestCloseEpochRejectsCounterRegression(t *testing.T) {
	j, err := Open(filepath.Join(t.TempDir(), "journal.sqlite"), nodeID, serverID)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	if err := j.StartEpoch(StartRequest{EventID: event1, EpochUUID: epoch1, InterfaceIdentity: iface, PublicKeyHash: peer, RXBytes: 100, TXBytes: 200, Evidence: BaselineOnly, Payload: []byte("baseline")}); err != nil {
		t.Fatal(err)
	}
	_, err = j.CloseEpoch(CloseRequest{EventID: event2, EpochUUID: epoch1, FinalRXBytes: 99, FinalTXBytes: 220, Evidence: ConfirmedPeerRemove, Payload: []byte("peer-removed")})
	if !errors.Is(err, ErrCounterRegression) {
		t.Fatalf("regressed final counters accepted: %v", err)
	}
}
