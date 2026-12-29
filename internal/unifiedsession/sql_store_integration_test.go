package unifiedsession

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func randomUUID(t *testing.T) string {
	t.Helper()
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
func digest(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }

func TestUnifiedSessionSQLIntegration(t *testing.T) {
	dsn := os.Getenv("OVL_TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("OVL_TEST_MYSQL_DSN is not set; integration test requires an explicitly supplied test DSN")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	if err = db.PingContext(ctx); err != nil {
		t.Fatal(err)
	}
	var serverUUID string
	if err = db.QueryRowContext(ctx, `SELECT server_uuid FROM ovl_server_registry ORDER BY legacy_server_id LIMIT 1`).Scan(&serverUUID); err != nil {
		t.Fatal(err)
	}
	nodeUUID := randomUUID(t)
	nodeSlug := "unified-test-" + nodeUUID[:8]
	pub := make([]byte, 32)
	if _, err = rand.Read(pub); err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, `INSERT INTO ovl_nodes(node_uuid,server_uuid,slug,display_name,signing_public_key,capabilities_json,status) VALUES(?,?,?,?,?,'{}','active')`, nodeUUID, serverUUID, nodeSlug, "Temporary unified-session integration test", base64.StdEncoding.EncodeToString(pub))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_, _ = db.Exec(`DELETE FROM ovl_unified_event_ledger WHERE node_uuid=?`, nodeUUID)
		_, _ = db.Exec(`DELETE FROM ovl_unified_shadow_sessions WHERE node_uuid=?`, nodeUUID)
		_, _ = db.Exec(`DELETE FROM ovl_unified_capacity_reservations WHERE user_id IN (910000000000001,910000000000002,910000000000003,910000000000004)`)
		_, _ = db.Exec(`DELETE FROM ovl_unified_user_guards WHERE user_id IN (910000000000001,910000000000002,910000000000003,910000000000004)`)
		_, _ = db.Exec(`DELETE FROM ovl_nodes WHERE node_uuid=?`, nodeUUID)
	}()
	store := Store{DB: db}

	// A Start without a valid capacity reservation must never create a session.
	unreserved := Event{NodeUUID: nodeUUID, EventKey: digest("unreserved-start"), SessionUUID: randomUUID(t), Protocol: OpenVPN, ExternalSessionID: "unreserved", UserID: 910000000000001, Username: "unified-integration-user", Type: Start, EventTime: time.Now().Unix(), ReceivedAt: time.Now().Unix(), LeaseTTL: 90 * time.Second, PayloadSHA256: digest("unreserved-payload")}
	if _, e := store.ApplyEvent(ctx, unreserved); e != ErrReservationMissing {
		t.Fatalf("expected Start without reservation to fail, got %v", e)
	}
	var unreservedCount int
	if e := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM ovl_unified_shadow_sessions WHERE session_uuid=?`, unreserved.SessionUUID).Scan(&unreservedCount); e != nil || unreservedCount != 0 {
		t.Fatalf("unreserved Start created a session: count=%d err=%v", unreservedCount, e)
	}

	// 100 concurrent admissions for one account with a global limit of three.
	const userID uint64 = 910000000000001
	const workers = 100
	var wg sync.WaitGroup
	var mu sync.Mutex
	allowed := 0
	var admittedSession string
	errCh := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			session := randomUUID(t)
			req := ReservationRequest{ReservationUUID: randomUUID(t), SessionUUID: session, UserID: userID, SessionLimit: 3, TTL: 2 * time.Minute}
			res, e := store.ReserveCapacity(ctx, req)
			if e != nil {
				errCh <- e
				return
			}
			if res.Allowed {
				mu.Lock()
				allowed++
				if admittedSession == "" {
					admittedSession = session
				}
				mu.Unlock()
			} else if res.Reason != "limit_reached" {
				errCh <- fmt.Errorf("unexpected denial reason: %s", res.Reason)
			}
		}(i)
	}
	wg.Wait()
	close(errCh)
	for e := range errCh {
		t.Fatal(e)
	}
	if allowed != 3 {
		t.Fatalf("100 concurrent attempts admitted %d sessions; want exactly 3", allowed)
	}

	// A separate account validates atomic Start/reservation commit, idempotency,
	// monotonic interim counters and exact-session Stop.
	const eventUser uint64 = 910000000000002
	sessionUUID := randomUUID(t)
	reservationUUID := randomUUID(t)
	now := time.Now().Unix()
	reservationRequest := ReservationRequest{ReservationUUID: reservationUUID, SessionUUID: sessionUUID, UserID: eventUser, SessionLimit: 2, TTL: 2 * time.Minute, Now: time.Unix(now, 0)}
	res, err := store.ReserveCapacity(ctx, reservationRequest)
	if err != nil || !res.Allowed {
		t.Fatalf("reserve before Start: %+v %v", res, err)
	}
	res, err = store.ReserveCapacity(ctx, reservationRequest)
	if err != nil || !res.Allowed || res.Reason != "already_reserved" {
		t.Fatalf("reservation retry was not idempotent: %+v %v", res, err)
	}
	mkEvent := func(typ EventType, at int64, in, out uint64, tag string) Event {
		return Event{NodeUUID: nodeUUID, EventKey: digest(nodeUUID + "|" + tag), SessionUUID: sessionUUID, Protocol: OpenVPN, ExternalSessionID: "integration-session", UserID: eventUser, Username: "unified-integration-user", Type: typ, EventTime: at, ReceivedAt: time.Now().Unix(), LeaseTTL: 90 * time.Second, InputBytes: in, OutputBytes: out, PayloadSHA256: digest(tag)}
	}
	start := mkEvent(Start, now, 100, 200, "start")
	// Simultaneous retries must see the winning transaction even under
	// InnoDB REPEATABLE READ. Exactly one Start may consume the reservation.
	const attempts = 12
	type outcome struct {
		result EventResult
		err    error
	}
	outcomes := make(chan outcome, attempts)
	begin := make(chan struct{})
	for i := 0; i < attempts; i++ {
		go func() {
			<-begin
			result, err := store.ApplyEvent(ctx, start)
			outcomes <- outcome{result, err}
		}()
	}
	close(begin)
	applied := 0
	var got EventResult
	for i := 0; i < attempts; i++ {
		o := <-outcomes
		if o.err != nil || o.result.State != "active" {
			t.Errorf("concurrent Start: %+v %v", o.result, o.err)
		} else if !o.result.Duplicate {
			applied++
		}
	}
	if applied != 1 || t.Failed() {
		t.Fatalf("applied %d of %d concurrent starts, want one and %d duplicates", applied, attempts, attempts-1)
	}
	var reservationState string
	if err = db.QueryRowContext(ctx, `SELECT reservation_state FROM ovl_unified_capacity_reservations WHERE session_uuid=?`, sessionUUID).Scan(&reservationState); err != nil || reservationState != "committed" {
		t.Fatalf("reservation not committed atomically: %s %v", reservationState, err)
	}
	// The active OpenVPN session consumes the same account-wide capacity as
	// reservations arriving from any other protocol/server.
	otherA := ReservationRequest{ReservationUUID: randomUUID(t), SessionUUID: randomUUID(t), UserID: eventUser, SessionLimit: 2, TTL: time.Minute}
	otherB := ReservationRequest{ReservationUUID: randomUUID(t), SessionUUID: randomUUID(t), UserID: eventUser, SessionLimit: 2, TTL: time.Minute}
	capacityA, err := store.ReserveCapacity(ctx, otherA)
	if err != nil || !capacityA.Allowed {
		t.Fatalf("first cross-protocol capacity reservation: %+v %v", capacityA, err)
	}
	capacityB, err := store.ReserveCapacity(ctx, otherB)
	if err != nil || capacityB.Allowed || capacityB.Reason != "limit_reached" {
		t.Fatalf("global capacity was not enforced: %+v %v", capacityB, err)
	}

	// Expired pending leases do not consume capacity after their deadline.
	const expiryUser uint64 = 910000000000003
	expiredReq := ReservationRequest{ReservationUUID: randomUUID(t), SessionUUID: randomUUID(t), UserID: expiryUser, SessionLimit: 1, TTL: time.Second}
	if expired, e := store.ReserveCapacity(ctx, expiredReq); e != nil || !expired.Allowed {
		t.Fatalf("initial short reservation: %+v %v", expired, e)
	}
	time.Sleep(1100 * time.Millisecond)
	replacement, e := store.ReserveCapacity(ctx, ReservationRequest{ReservationUUID: randomUUID(t), SessionUUID: randomUUID(t), UserID: expiryUser, SessionLimit: 1, TTL: time.Minute})
	if e != nil || !replacement.Allowed {
		t.Fatalf("expired reservation still consumed capacity: %+v %v", replacement, e)
	}
	// The bounded expiry worker must transition both stale active sessions
	// and pending reservations, and the operation must be idempotent.
	const leaseUser uint64 = 910000000000004
	leaseNow := time.Now().Truncate(time.Second)
	leaseSession := randomUUID(t)
	leaseReservation := ReservationRequest{ReservationUUID: randomUUID(t), SessionUUID: leaseSession, UserID: leaseUser, SessionLimit: 1, TTL: time.Minute}
	if res, e := store.ReserveCapacity(ctx, leaseReservation); e != nil || !res.Allowed {
		t.Fatalf("lease reservation: %+v %v", res, e)
	}
	leaseStart := Event{NodeUUID: nodeUUID, EventKey: digest("lease-start"), SessionUUID: leaseSession, Protocol: OpenVPN, ExternalSessionID: "lease-session", UserID: leaseUser, Username: "unified-integration-user", Type: Start, EventTime: leaseNow.Unix(), ReceivedAt: leaseNow.Unix(), LeaseTTL: time.Second, PayloadSHA256: digest("lease-start-payload")}
	if _, e := store.ApplyEvent(ctx, leaseStart); e != nil {
		t.Fatalf("lease Start: %v", e)
	}
	lateHeartbeat := Event{NodeUUID: nodeUUID, EventKey: digest("lease-late-heartbeat"), SessionUUID: leaseSession, Protocol: OpenVPN, ExternalSessionID: "lease-session", UserID: leaseUser, Username: "unified-integration-user", Type: Heartbeat, EventTime: leaseNow.Unix() + 2, ReceivedAt: leaseNow.Unix() + 2, LeaseTTL: 90 * time.Second, PayloadSHA256: digest("lease-late-heartbeat-payload")}
	lateResult, e := store.ApplyEvent(ctx, lateHeartbeat)
	if e != nil || !lateResult.Stale {
		t.Fatalf("late heartbeat unexpectedly renewed expired lease: %+v %v", lateResult, e)
	}
	var heartbeatStatus, heartbeatError string
	if e = db.QueryRowContext(ctx, `SELECT processing_status,error_code FROM ovl_unified_event_ledger WHERE node_uuid=? AND event_key=?`, nodeUUID, lateHeartbeat.EventKey).Scan(&heartbeatStatus, &heartbeatError); e != nil || heartbeatStatus != "quarantined" || heartbeatError != "event_after_lease_expiry" {
		t.Fatalf("late heartbeat ledger status=%s error=%s err=%v", heartbeatStatus, heartbeatError, e)
	}
	expiryResult, e := store.ExpireLeases(ctx, leaseNow.Add(2*time.Second), 100)
	if e != nil || expiryResult.SessionsExpired != 1 || expiryResult.ReservationsExpired != 1 {
		t.Fatalf("lease expiry batch: %+v %v", expiryResult, e)
	}
	var leaseState string
	if e = db.QueryRowContext(ctx, `SELECT state FROM ovl_unified_shadow_sessions WHERE session_uuid=?`, leaseSession).Scan(&leaseState); e != nil || leaseState != "expired" {
		t.Fatalf("session lease state=%s err=%v", leaseState, e)
	}
	if e = db.QueryRowContext(ctx, `SELECT reservation_state FROM ovl_unified_capacity_reservations WHERE session_uuid=?`, expiredReq.SessionUUID).Scan(&reservationState); e != nil || reservationState != "expired" {
		t.Fatalf("reservation state=%s err=%v", reservationState, e)
	}
	repeatedExpiry, e := store.ExpireLeases(ctx, leaseNow.Add(2*time.Second), 100)
	if e != nil || repeatedExpiry.SessionsExpired != 0 || repeatedExpiry.ReservationsExpired != 0 {
		t.Fatalf("expiry was not idempotent: %+v %v", repeatedExpiry, e)
	}
	if _, e = store.ApplyEvent(ctx, Event{NodeUUID: nodeUUID, EventKey: digest("lease-late-interim"), SessionUUID: leaseSession, Protocol: OpenVPN, ExternalSessionID: "lease-session", UserID: leaseUser, Username: "unified-integration-user", Type: Interim, EventTime: leaseNow.Unix() + 3, ReceivedAt: leaseNow.Unix() + 3, PayloadSHA256: digest("lease-late-payload")}); e != ErrSessionStopped {
		t.Fatalf("expired session accepted late Interim: %v", e)
	}
	got, err = store.ApplyEvent(ctx, start)
	if err != nil || !got.Duplicate {
		t.Fatalf("duplicate Start: %+v %v", got, err)
	}
	newStartIdentity := start
	newStartIdentity.EventKey = digest(nodeUUID + "|start-with-new-event-id")
	newStartIdentity.PayloadSHA256 = digest("start-with-new-event-id")
	if _, err = store.ApplyEvent(ctx, newStartIdentity); err != ErrSessionAlreadyStarted {
		t.Fatalf("new Start event key must not replay an existing session Start: %v", err)
	}
	conflictingRetry := start
	conflictingRetry.PayloadSHA256 = digest("changed-payload-with-same-event-key")
	if _, err = store.ApplyEvent(ctx, conflictingRetry); err != ErrEventKeyConflict {
		t.Fatalf("expected event-key content conflict, got %v", err)
	}
	interim := mkEvent(Interim, now+1, 150, 260, "interim")
	got, err = store.ApplyEvent(ctx, interim)
	if err != nil || got.DeltaInputBytes != 50 || got.DeltaOutputBytes != 60 {
		t.Fatalf("Interim: %+v %v", got, err)
	}
	stop := mkEvent(Stop, now+2, 180, 300, "stop")
	got, err = store.ApplyEvent(ctx, stop)
	if err != nil || got.State != "stopped" || got.DeltaInputBytes != 30 || got.DeltaOutputBytes != 40 {
		t.Fatalf("Stop: %+v %v", got, err)
	}
	if _, err = store.ApplyEvent(ctx, mkEvent(Interim, now+3, 200, 350, "late-interim")); err != ErrSessionStopped {
		t.Fatalf("expected stopped-session guard, got %v", err)
	}
	var state string
	var totalIn, totalOut uint64
	if err = db.QueryRowContext(ctx, `SELECT state,total_input_bytes,total_output_bytes FROM ovl_unified_shadow_sessions WHERE session_uuid=?`, sessionUUID).Scan(&state, &totalIn, &totalOut); err != nil {
		t.Fatal(err)
	}
	if state != "stopped" || totalIn != 180 || totalOut != 300 {
		t.Fatalf("final session state/totals: %s %d %d", state, totalIn, totalOut)
	}

	// Shadow ingestion reservations must not gate observations using an
	// incomplete shadow inventory. This account already has three pending
	// capacity reservations while the configured limit supplied here is one.
	observedSession := randomUUID(t)
	observedReservation := randomUUID(t)
	observedReq := ReservationRequest{ReservationUUID: observedReservation, SessionUUID: observedSession, UserID: userID, SessionLimit: 1, TTL: 2 * time.Minute}
	observed, e := store.ReserveObservedStart(ctx, observedReq)
	if e != nil || !observed.Allowed || observed.Reason != "observation_only" {
		t.Fatalf("shadow observation was incorrectly capacity-gated: %+v %v", observed, e)
	}
	observed, e = store.ReserveObservedStart(ctx, observedReq)
	if e != nil || !observed.Allowed || observed.Reason != "observed_pending_retry" {
		t.Fatalf("observed reservation retry is not idempotent: %+v %v", observed, e)
	}
}
