package epoch

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"path/filepath"
	"testing"

	"ovl-rebuilt-api/internal/nodeagent"
)

const bridgeEventID = "123e4567-e89b-42d3-a456-426614174101"
const bridgeEpochID = "123e4567-e89b-42d3-a456-426614174102"

func validBridgeEvent() nodeagent.UnifiedEvent {
	return nodeagent.UnifiedEvent{EventID: bridgeEventID, SessionUUID: bridgeEpochID, Protocol: "wireguard", ExternalSessionID: "wireguard:ger2:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", Username: "user1", Type: "interim", EventTime: 1760000000, InputBytes: 120, OutputBytes: 340}
}

func outboxRecordForTest(t *testing.T, event nodeagent.UnifiedEvent) OutboxRecord {
	t.Helper()
	payload, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(payload)
	return OutboxRecord{EventID: event.EventID, EpochUUID: event.SessionUUID, Payload: payload, PayloadSHA256: hex.EncodeToString(sum[:]), State: "pending"}
}

func TestDecodeOutboxEventBindsIntegrityAndIdentity(t *testing.T) {
	record := outboxRecordForTest(t, validBridgeEvent())
	got, err := DecodeOutboxEvent(record)
	if err != nil || got != validBridgeEvent() {
		t.Fatalf("valid event rejected: %+v %v", got, err)
	}
	record.Payload = append(record.Payload, ' ')
	if _, err := DecodeOutboxEvent(record); err != ErrInvalidOutboxEvent {
		t.Fatalf("digest mismatch accepted: %v", err)
	}
	record = outboxRecordForTest(t, validBridgeEvent())
	record.EpochUUID = "123e4567-e89b-42d3-a456-426614174103"
	if _, err := DecodeOutboxEvent(record); err != ErrInvalidOutboxEvent {
		t.Fatalf("epoch mismatch accepted: %v", err)
	}
}

func TestTransferOutboxToSpoolIsDurableAndIdempotent(t *testing.T) {
	j, err := Open(filepath.Join(t.TempDir(), "journal.sqlite"), nodeID, serverID)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	spool, err := nodeagent.NewUnifiedSpool(filepath.Join(t.TempDir(), "spool"))
	if err != nil {
		t.Fatal(err)
	}
	event := validBridgeEvent()
	record := outboxRecordForTest(t, event)
	if _, err := j.db.Exec(`INSERT INTO accounting_outbox(event_id,epoch_uuid,payload,payload_sha256,state,created_at) VALUES(?,?,?,?, 'pending', 1)`, record.EventID, record.EpochUUID, record.Payload, record.PayloadSHA256); err != nil {
		t.Fatal(err)
	}
	count, err := TransferOutboxToSpool(context.Background(), j, spool, 10)
	if err != nil || count != 1 {
		t.Fatalf("transfer failed: count=%d err=%v", count, err)
	}
	pending, err := spool.Pending()
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 1 || pending[0] != event {
		t.Fatalf("spool contents mismatch: %+v", pending)
	}
	var state string
	if err := j.db.QueryRow(`SELECT state FROM accounting_outbox WHERE event_id=?`, record.EventID).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != "acknowledged" {
		t.Fatalf("outbox state=%s", state)
	}
	count, err = TransferOutboxToSpool(context.Background(), j, spool, 10)
	if err != nil || count != 0 {
		t.Fatalf("acknowledged event retransferred: %d %v", count, err)
	}
}

func TestTransferOutboxToSpoolFailsClosedOnInvalidPayload(t *testing.T) {
	j, err := Open(filepath.Join(t.TempDir(), "journal.sqlite"), nodeID, serverID)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	spool, err := nodeagent.NewUnifiedSpool(filepath.Join(t.TempDir(), "spool"))
	if err != nil {
		t.Fatal(err)
	}
	record := outboxRecordForTest(t, validBridgeEvent())
	record.Payload = append(record.Payload, '!')
	if _, err := j.db.Exec(`INSERT INTO accounting_outbox(event_id,epoch_uuid,payload,payload_sha256,state,created_at) VALUES(?,?,?,?, 'pending', 1)`, record.EventID, record.EpochUUID, record.Payload, record.PayloadSHA256); err != nil {
		t.Fatal(err)
	}
	if count, err := TransferOutboxToSpool(context.Background(), j, spool, 10); err != ErrInvalidOutboxEvent || count != 0 {
		t.Fatalf("invalid event transferred: count=%d err=%v", count, err)
	}
}

func TestTransferOutboxToSpoolRecoversCrashAfterEnqueueBeforeAck(t *testing.T) {
	j, err := Open(filepath.Join(t.TempDir(), "journal.sqlite"), nodeID, serverID)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	spool, err := nodeagent.NewUnifiedSpool(filepath.Join(t.TempDir(), "spool"))
	if err != nil {
		t.Fatal(err)
	}
	event := validBridgeEvent()
	record := outboxRecordForTest(t, event)
	if _, err := j.db.Exec(`INSERT INTO accounting_outbox(event_id,epoch_uuid,payload,payload_sha256,state,created_at) VALUES(?,?,?,?, 'pending', 1)`, record.EventID, record.EpochUUID, record.Payload, record.PayloadSHA256); err != nil {
		t.Fatal(err)
	}
	// Simulate process death after the durable spool link but before SQLite ACK.
	if err := spool.Enqueue(event); err != nil {
		t.Fatal(err)
	}
	count, err := TransferOutboxToSpool(context.Background(), j, spool, 10)
	if err != nil || count != 1 {
		t.Fatalf("replay did not recover: count=%d err=%v", count, err)
	}
	pending, err := spool.Pending()
	if err != nil || len(pending) != 1 {
		t.Fatalf("replay duplicated or lost event: len=%d err=%v", len(pending), err)
	}
	var state string
	if err := j.db.QueryRow(`SELECT state FROM accounting_outbox WHERE event_id=?`, record.EventID).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != "acknowledged" {
		t.Fatalf("outbox state=%s", state)
	}
}

func TestTransferOutboxToSpoolPreservesEpochSequenceAcrossSmallBatches(t *testing.T) {
	j, err := Open(filepath.Join(t.TempDir(), "journal.sqlite"), nodeID, serverID)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	spool, err := nodeagent.NewUnifiedSpool(filepath.Join(t.TempDir(), "spool"))
	if err != nil {
		t.Fatal(err)
	}
	base := validBridgeEvent()
	start := base
	start.EventID = "123e4567-e89b-42d3-a456-426614174110"
	start.Type, start.EventTime, start.InputBytes, start.OutputBytes = "start", 1760000000, 10, 20
	interim1 := base
	interim1.EventID = "123e4567-e89b-42d3-a456-426614174111"
	interim1.Type, interim1.EventTime, interim1.InputBytes, interim1.OutputBytes = "interim", 1760000000, 15, 30
	interim2 := base
	interim2.EventID = "123e4567-e89b-42d3-a456-426614174112"
	interim2.Type, interim2.EventTime, interim2.InputBytes, interim2.OutputBytes = "interim", 1760000000, 22, 31
	stop := base
	stop.EventID = "123e4567-e89b-42d3-a456-426614174113"
	stop.Type, stop.EventTime, stop.InputBytes, stop.OutputBytes = "stop", 1760000000, 30, 40
	// Deliberately insert reverse chronology with identical created_at values;
	// the UUID order must not dictate the session event order.
	for _, event := range []nodeagent.UnifiedEvent{stop, interim2, interim1, start} {
		record := outboxRecordForTest(t, event)
		if _, err := j.db.Exec(`INSERT INTO accounting_outbox(event_id,epoch_uuid,payload,payload_sha256,state,created_at) VALUES(?,?,?,?, 'pending', 1)`, record.EventID, record.EpochUUID, record.Payload, record.PayloadSHA256); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 4; i++ {
		count, err := TransferOutboxToSpool(context.Background(), j, spool, 1)
		if err != nil || count != 1 {
			t.Fatalf("batch %d: count=%d err=%v", i, count, err)
		}
	}
	pending, err := spool.Pending()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"start", "interim", "interim", "stop"}
	if len(pending) != len(want) {
		t.Fatalf("pending count=%d", len(pending))
	}
	for i, typ := range want {
		if pending[i].Type != typ {
			t.Fatalf("event %d type=%s want=%s", i, pending[i].Type, typ)
		}
	}
	if pending[1].InputBytes > pending[2].InputBytes || pending[1].OutputBytes > pending[2].OutputBytes {
		t.Fatalf("interim cumulative counters reordered: %+v", pending)
	}
}
