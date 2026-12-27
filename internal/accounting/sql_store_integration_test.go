package accounting

import (
	"context"
	"database/sql"
	"errors"
	_ "github.com/go-sql-driver/mysql"
	"os"
	"testing"
	"time"
)

func TestSQLStoreShadowIntegration(t *testing.T) {
	dsn := os.Getenv("OVL_TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("OVL_TEST_MYSQL_DSN is not set")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		t.Fatal(err)
	}
	const nodeUUID = "123e4567-e89b-42d3-a456-426614174099"
	const nodeSlug = "shadow-test-node-01"
	const publicKey = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	var serverUUID string
	if err := db.QueryRowContext(ctx, `SELECT server_uuid FROM ovl_server_registry ORDER BY legacy_server_id LIMIT 1`).Scan(&serverUUID); err != nil {
		t.Fatalf("find a registered server identity: %v", err)
	}
	_, err = db.ExecContext(ctx, `
  INSERT INTO ovl_nodes (node_uuid,server_uuid,slug,display_name,signing_public_key,capabilities_json,status)
  VALUES (?,?,?,?,?,'{}','active')`, nodeUUID, serverUUID, nodeSlug, "Temporary accounting integration test", publicKey)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_, _ = db.ExecContext(context.Background(), `DELETE FROM ovl_accounting_shadow_events WHERE node_uuid=?`, nodeUUID)
		_, _ = db.ExecContext(context.Background(), `DELETE FROM ovl_accounting_shadow_sessions WHERE node_uuid=?`, nodeUUID)
		_, _ = db.ExecContext(context.Background(), `DELETE FROM ovl_nodes WHERE node_uuid=?`, nodeUUID)
	}()
	store := SQLStore{DB: db}
	var testUserID int64
	var testUsername string
	if err := db.QueryRowContext(ctx, `SELECT id,profile_name FROM users WHERE profile_name<>'' ORDER BY id LIMIT 1`).Scan(&testUserID, &testUsername); err != nil {
		t.Fatalf("find a real panel user for identity validation: %v", err)
	}
	now := time.Now().Unix()
	event := Event{NodeUUID: nodeUUID, NodeID: nodeSlug, Protocol: OpenVPN, SessionID: "test-session-001",
		Username: testUsername, UserID: 0, Type: Start, InputBytes: 100, OutputBytes: 200, EventTime: now}
	if _, err := store.IngestShadow(ctx, nodeUUID, event); err != nil {
		t.Fatalf("start event: %v", err)
	}
	event.Type, event.EventTime = Interim, now+1
	event.InputBytes, event.OutputBytes = 150, 260
	got, err := store.IngestShadow(ctx, nodeUUID, event)
	if err != nil || got.DeltaInputBytes != 50 || got.DeltaOutputBytes != 60 {
		t.Fatalf("interim delta mismatch: result=%+v err=%v", got, err)
	}
	got, err = store.IngestShadow(ctx, nodeUUID, event)
	if err != nil || !got.Duplicate {
		t.Fatalf("retry was not idempotent: result=%+v err=%v", got, err)
	}
	stale := event
	stale.EventTime, stale.InputBytes, stale.OutputBytes = now, 500, 600
	got, err = store.IngestShadow(ctx, nodeUUID, stale)
	if err != nil || !got.Stale || got.DeltaInputBytes != 0 || got.DeltaOutputBytes != 0 {
		t.Fatalf("stale event mismatch: result=%+v err=%v", got, err)
	}
	event.EventTime, event.InputBytes, event.OutputBytes = now+2, 10, 20
	got, err = store.IngestShadow(ctx, nodeUUID, event)
	if err != nil || got.DeltaInputBytes != 10 || got.DeltaOutputBytes != 20 {
		t.Fatalf("counter reset mismatch: result=%+v err=%v", got, err)
	}
	event.Type, event.EventTime = Stop, now+3
	event.InputBytes, event.OutputBytes = 40, 50
	got, err = store.IngestShadow(ctx, nodeUUID, event)
	if err != nil || got.DeltaInputBytes != 30 || got.DeltaOutputBytes != 30 {
		t.Fatalf("stop delta mismatch: result=%+v err=%v", got, err)
	}
	key, _ := SessionKey(nodeUUID, OpenVPN, event.SessionID)
	var status, storedServerUUID string
	var totalIn, totalOut uint64
	if err := db.QueryRowContext(ctx, `SELECT status,total_input_bytes,total_output_bytes,server_uuid FROM ovl_accounting_shadow_sessions WHERE session_key=?`, key).Scan(&status, &totalIn, &totalOut, &storedServerUUID); err != nil {
		t.Fatal(err)
	}
	if status != "stopped" || totalIn != 190 || totalOut != 310 || storedServerUUID != serverUUID {
		t.Fatalf("persisted session mismatch: status=%s input=%d output=%d server_uuid=%s", status, totalIn, totalOut, storedServerUUID)
	}
	closed := event
	closed.Type, closed.EventTime = Interim, now+4
	closed.InputBytes, closed.OutputBytes = 45, 55
	if _, err := store.IngestShadow(ctx, nodeUUID, closed); !errors.Is(err, ErrSessionAlreadyStop) {
		t.Fatalf("expected closed-session rejection, got %v", err)
	}
	wrongIdentity := event
	wrongIdentity.UserID = testUserID + 1000000
	wrongIdentity.Type, wrongIdentity.EventTime = Interim, now+4
	if _, err := store.IngestShadow(ctx, nodeUUID, wrongIdentity); !errors.Is(err, ErrSessionIdentity) {
		t.Fatalf("expected session identity mismatch, got %v", err)
	}

	// A delayed Stop closes the session without applying stale counters.
	delayed := Event{NodeUUID: nodeUUID, NodeID: nodeSlug, Protocol: WireGuard,
		SessionID: "test-session-delayed-stop", Username: testUsername, UserID: 0,
		Type: Start, InputBytes: 100, OutputBytes: 100, EventTime: now + 10}
	if _, err := store.IngestShadow(ctx, nodeUUID, delayed); err != nil {
		t.Fatal(err)
	}
	delayed.Type, delayed.EventTime = Interim, now+20
	delayed.InputBytes, delayed.OutputBytes = 150, 180
	if _, err := store.IngestShadow(ctx, nodeUUID, delayed); err != nil {
		t.Fatal(err)
	}
	delayed.Type, delayed.EventTime = Stop, now+15
	delayed.InputBytes, delayed.OutputBytes = 140, 160
	got, err = store.IngestShadow(ctx, nodeUUID, delayed)
	if err != nil || !got.Stale {
		t.Fatalf("delayed Stop should be stale: result=%+v err=%v", got, err)
	}
	delayedKey, _ := SessionKey(nodeUUID, WireGuard, delayed.SessionID)
	if err := db.QueryRowContext(ctx, `SELECT status,total_input_bytes,total_output_bytes FROM ovl_accounting_shadow_sessions WHERE session_key=?`, delayedKey).Scan(&status, &totalIn, &totalOut); err != nil {
		t.Fatal(err)
	}
	if status != "stopped" || totalIn != 150 || totalOut != 180 {
		t.Fatalf("delayed Stop mismatch: status=%s input=%d output=%d", status, totalIn, totalOut)
	}

	usage, err := store.UsageByUser(ctx, testUserID)
	if err != nil {
		t.Fatal(err)
	}
	byProtocol := map[Protocol]UsageTotal{}
	for _, item := range usage {
		byProtocol[item.Protocol] = item
	}
	if byProtocol[OpenVPN].InputBytes != 190 || byProtocol[OpenVPN].OutputBytes != 310 {
		t.Fatalf("OpenVPN shadow aggregate mismatch: %+v", byProtocol[OpenVPN])
	}
	if byProtocol[WireGuard].InputBytes != 150 || byProtocol[WireGuard].OutputBytes != 180 {
		t.Fatalf("WireGuard shadow aggregate mismatch: %+v", byProtocol[WireGuard])
	}
}
