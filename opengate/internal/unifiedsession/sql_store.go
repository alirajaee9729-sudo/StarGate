package unifiedsession

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type Store struct{ DB *sql.DB }

func (s Store) check() error {
	if s.DB == nil {
		return errors.New("unified-session SQL database is nil")
	}
	return nil
}

// ReserveCapacity serializes every admission decision for a user on an InnoDB
// guard row. The legacy users table is never written or locked by this package.
func (s Store) ReserveCapacity(ctx context.Context, req ReservationRequest) (ReservationResult, error) {
	if err := s.check(); err != nil {
		return ReservationResult{}, err
	}
	if err := req.Validate(); err != nil {
		return ReservationResult{}, err
	}
	now := req.Now
	if now.IsZero() {
		now = time.Now()
	}
	nowUnix := now.Unix()
	expires := now.Add(req.TTL).Unix()
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return ReservationResult{}, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `INSERT INTO ovl_unified_user_guards(user_id) VALUES (?) ON DUPLICATE KEY UPDATE lock_version=lock_version+1`, req.UserID); err != nil {
		return ReservationResult{}, err
	}
	var lockVersion uint64
	if err = tx.QueryRowContext(ctx, `SELECT lock_version FROM ovl_unified_user_guards WHERE user_id=? FOR UPDATE`, req.UserID).Scan(&lockVersion); err != nil {
		return ReservationResult{}, err
	}

	var oldUser uint64
	var oldReservation, oldState string
	var oldExpiry int64
	var oldLimit uint32
	err = tx.QueryRowContext(ctx, `SELECT user_id,reservation_uuid,reservation_state,lease_expires_at,configured_limit FROM ovl_unified_capacity_reservations WHERE session_uuid=? FOR UPDATE`, req.SessionUUID).Scan(&oldUser, &oldReservation, &oldState, &oldExpiry, &oldLimit)
	if err == nil {
		if oldUser != req.UserID {
			return ReservationResult{}, ErrSessionIdentity
		}
		if oldState == "pending" && oldExpiry > nowUnix {
			if oldReservation != req.ReservationUUID {
				return ReservationResult{}, ErrSessionIdentity
			}
			var active, pending uint32
			if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM ovl_unified_shadow_sessions WHERE user_id=? AND state='active' AND (lease_expires_at IS NULL OR lease_expires_at>?)`, req.UserID, nowUnix).Scan(&active); err != nil {
				return ReservationResult{}, err
			}
			if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM ovl_unified_capacity_reservations WHERE user_id=? AND reservation_state='pending' AND lease_expires_at>?`, req.UserID, nowUnix).Scan(&pending); err != nil {
				return ReservationResult{}, err
			}
			if err = tx.Commit(); err != nil {
				return ReservationResult{}, err
			}
			return ReservationResult{Allowed: true, Reason: "already_reserved", ActiveSessions: active, PendingReservations: pending, SessionLimit: oldLimit, LeaseExpiresAt: oldExpiry}, nil
		}
		return ReservationResult{}, ErrReservationClosed
	} else if !errors.Is(err, sql.ErrNoRows) {
		return ReservationResult{}, err
	}

	var active, pending uint32
	if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM ovl_unified_shadow_sessions WHERE user_id=? AND state='active' AND (lease_expires_at IS NULL OR lease_expires_at>?)`, req.UserID, nowUnix).Scan(&active); err != nil {
		return ReservationResult{}, err
	}
	if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM ovl_unified_capacity_reservations WHERE user_id=? AND reservation_state='pending' AND lease_expires_at>?`, req.UserID, nowUnix).Scan(&pending); err != nil {
		return ReservationResult{}, err
	}
	result := ReservationResult{ActiveSessions: active, PendingReservations: pending, SessionLimit: req.SessionLimit, LeaseExpiresAt: expires}
	if active+pending >= req.SessionLimit {
		result.Reason = "limit_reached"
		if err = tx.Commit(); err != nil {
			return ReservationResult{}, err
		}
		return result, nil
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO ovl_unified_capacity_reservations(reservation_uuid,user_id,session_uuid,reservation_state,configured_limit,lease_expires_at) VALUES (?,?,?,'pending',?,?)`, req.ReservationUUID, req.UserID, req.SessionUUID, req.SessionLimit, expires)
	if err != nil {
		return ReservationResult{}, err
	}
	result.Allowed, result.Reason = true, "reserved"
	if err = tx.Commit(); err != nil {
		return ReservationResult{}, fmt.Errorf("commit capacity reservation: %w", err)
	}
	return result, nil
}

// ReleaseReservation is idempotent and only releases the exact user's session.
func (s Store) ReleaseReservation(ctx context.Context, userID uint64, sessionUUID string) error {
	if err := s.check(); err != nil {
		return err
	}
	if userID == 0 || !validUUID(sessionUUID) {
		return ErrInvalidRequest
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `INSERT INTO ovl_unified_user_guards(user_id) VALUES (?) ON DUPLICATE KEY UPDATE lock_version=lock_version+1`, userID); err != nil {
		return err
	}
	var version uint64
	if err = tx.QueryRowContext(ctx, `SELECT lock_version FROM ovl_unified_user_guards WHERE user_id=? FOR UPDATE`, userID).Scan(&version); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE ovl_unified_capacity_reservations SET reservation_state='released' WHERE user_id=? AND session_uuid=? AND reservation_state='pending'`, userID, sessionUUID)
	if err != nil {
		return err
	}
	return tx.Commit()
}

// LeaseExpiryResult reports bounded, idempotent cleanup of expired shadow
// sessions and pending capacity reservations. Expiry is based on the stored
// lease deadline, never on a worker's local iteration timing.
type LeaseExpiryResult struct {
	SessionsExpired     int64
	ReservationsExpired int64
}

// ExpireLeases marks at most batchSize expired sessions and pending
// reservations in one transaction. It is safe to run repeatedly. It does not
// delete rows, alter legacy accounting, or affect live authentication.
func (s Store) ExpireLeases(ctx context.Context, now time.Time, batchSize uint32) (LeaseExpiryResult, error) {
	if err := s.check(); err != nil {
		return LeaseExpiryResult{}, err
	}
	if now.IsZero() || batchSize == 0 || batchSize > 10000 {
		return LeaseExpiryResult{}, ErrInvalidRequest
	}
	cutoff := now.Unix()
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return LeaseExpiryResult{}, err
	}
	defer tx.Rollback()
	var result LeaseExpiryResult
	res, err := tx.ExecContext(ctx, `UPDATE ovl_unified_shadow_sessions SET state='expired',stopped_at=lease_expires_at WHERE state='active' AND lease_expires_at IS NOT NULL AND lease_expires_at<=? ORDER BY lease_expires_at,session_uuid LIMIT ?`, cutoff, batchSize)
	if err != nil {
		return LeaseExpiryResult{}, fmt.Errorf("expire shadow session leases: %w", err)
	}
	result.SessionsExpired, err = res.RowsAffected()
	if err != nil {
		return LeaseExpiryResult{}, err
	}
	res, err = tx.ExecContext(ctx, `UPDATE ovl_unified_capacity_reservations SET reservation_state='expired' WHERE reservation_state='pending' AND lease_expires_at<=? ORDER BY lease_expires_at,reservation_uuid LIMIT ?`, cutoff, batchSize)
	if err != nil {
		return LeaseExpiryResult{}, fmt.Errorf("expire pending capacity reservations: %w", err)
	}
	result.ReservationsExpired, err = res.RowsAffected()
	if err != nil {
		return LeaseExpiryResult{}, err
	}
	if err = tx.Commit(); err != nil {
		return LeaseExpiryResult{}, fmt.Errorf("commit lease expiry batch: %w", err)
	}
	return result, nil
}

// ApplyEvent atomically writes the unified session and node-scoped event ledger.
// A Start also commits its pending reservation in the same transaction.
func (s Store) ApplyEvent(ctx context.Context, e Event) (EventResult, error) {
	if err := s.check(); err != nil {
		return EventResult{}, err
	}
	if err := e.Validate(); err != nil {
		return EventResult{}, err
	}
	if e.LeaseTTL == 0 {
		e.LeaseTTL = 90 * time.Second
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return EventResult{}, err
	}
	defer tx.Rollback()
	if e.Type == Start {
		// Acquire the same user guard as ReserveCapacity before the first
		// consistent read. Under REPEATABLE READ a snapshot taken before
		// waiting would hide another sender's just-committed Start.
		if _, err = tx.ExecContext(ctx, `INSERT INTO ovl_unified_user_guards(user_id) VALUES (?) ON DUPLICATE KEY UPDATE lock_version=lock_version+1`, e.UserID); err != nil {
			return EventResult{}, err
		}
		var lockVersion uint64
		if err = tx.QueryRowContext(ctx, `SELECT lock_version FROM ovl_unified_user_guards WHERE user_id=? FOR UPDATE`, e.UserID).Scan(&lockVersion); err != nil {
			return EventResult{}, err
		}
	}
	var nodeStatus, serverStatus string
	var mappedServer sql.NullString
	if err = tx.QueryRowContext(ctx, `SELECT n.status,n.server_uuid,s.status FROM ovl_nodes n JOIN ovl_server_registry s ON s.server_uuid=n.server_uuid WHERE n.node_uuid=?`, e.NodeUUID).Scan(&nodeStatus, &mappedServer, &serverStatus); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return EventResult{}, ErrNodeNotActive
		}
		return EventResult{}, err
	}
	if nodeStatus != "active" || serverStatus != "active" || !mappedServer.Valid || (e.ServerUUID != "" && e.ServerUUID != mappedServer.String) {
		return EventResult{}, ErrNodeNotActive
	}
	serverUUID := mappedServer.String
	// Check idempotency before any session mutation. Reusing an event key with
	// a different payload or session identity is a conflict, not a duplicate.
	var priorSession, priorPayload string
	priorErr := tx.QueryRowContext(ctx, `SELECT session_uuid,payload_sha256 FROM ovl_unified_event_ledger WHERE node_uuid=? AND event_key=?`, e.NodeUUID, e.EventKey).Scan(&priorSession, &priorPayload)
	if priorErr == nil {
		if priorSession != e.SessionUUID || priorPayload != e.PayloadSHA256 {
			return EventResult{}, ErrEventKeyConflict
		}
		var priorState string
		if err = tx.QueryRowContext(ctx, `SELECT state FROM ovl_unified_shadow_sessions WHERE session_uuid=?`, e.SessionUUID).Scan(&priorState); err != nil {
			return EventResult{}, err
		}
		// Deferred rollback releases the lock and discards any guard
		// version increment for this already-applied observation.
		return EventResult{Duplicate: true, State: priorState}, nil
	} else if !errors.Is(priorErr, sql.ErrNoRows) {
		return EventResult{}, priorErr
	}
	if e.Type == Start {
		var reservedUser uint64
		var reservationState string
		var reservationExpiry int64
		reserveErr := tx.QueryRowContext(ctx, `SELECT user_id,reservation_state,lease_expires_at FROM ovl_unified_capacity_reservations WHERE session_uuid=? FOR UPDATE`, e.SessionUUID).Scan(&reservedUser, &reservationState, &reservationExpiry)
		if errors.Is(reserveErr, sql.ErrNoRows) {
			return EventResult{}, ErrReservationMissing
		}
		if reserveErr != nil {
			return EventResult{}, reserveErr
		}
		if reservedUser != e.UserID {
			return EventResult{}, ErrSessionIdentity
		}
		// A session UUID represents one connection epoch. Once its Start has
		// been applied, a different event key must not replay Start as if it
		// were an Interim and silently add counter deltas a second time. Exact
		// retries were handled by the event-ledger check above.
		var existingSession string
		existingErr := tx.QueryRowContext(ctx, `SELECT session_uuid FROM ovl_unified_shadow_sessions WHERE session_uuid=? FOR UPDATE`, e.SessionUUID).Scan(&existingSession)
		if existingErr == nil {
			return EventResult{}, ErrSessionAlreadyStarted
		}
		if !errors.Is(existingErr, sql.ErrNoRows) {
			return EventResult{}, existingErr
		}
		if reservationState != "pending" || reservationExpiry <= e.ReceivedAt {
			return EventResult{}, ErrReservationClosed
		}
		sessionKey, _ := SessionKeyForIdentity(e.NodeUUID, e.Protocol, e.ExternalSessionID, e.SessionUUID)
		_, err = tx.ExecContext(ctx, `INSERT INTO ovl_unified_shadow_sessions(session_uuid,session_key,user_id,username,protocol,server_uuid,node_uuid,external_session_id,state,started_at,last_seen_at,lease_expires_at,last_input_bytes,last_output_bytes,total_input_bytes,total_output_bytes,source_event_key) VALUES (?,?,?,?,?,?,?,?,'active',?,?,?,?,?,?,?,?) ON DUPLICATE KEY UPDATE session_uuid=session_uuid`, e.SessionUUID, sessionKey, e.UserID, e.Username, string(e.Protocol), serverUUID, e.NodeUUID, e.ExternalSessionID, e.EventTime, e.EventTime, e.EventTime+int64(e.LeaseTTL.Seconds()), e.InputBytes, e.OutputBytes, e.InputBytes, e.OutputBytes, e.EventKey)
		if err != nil {
			return EventResult{}, err
		}
	}
	var userID uint64
	var username, protocol, nodeUUID, serverStored, externalID, state string
	var lastSeen int64
	var lastIn, lastOut, totalIn, totalOut uint64
	var lease sql.NullInt64
	var stopped sql.NullInt64
	err = tx.QueryRowContext(ctx, `SELECT user_id,username,protocol,node_uuid,server_uuid,external_session_id,state,last_seen_at,lease_expires_at,last_input_bytes,last_output_bytes,total_input_bytes,total_output_bytes,stopped_at FROM ovl_unified_shadow_sessions WHERE session_uuid=? FOR UPDATE`, e.SessionUUID).Scan(&userID, &username, &protocol, &nodeUUID, &serverStored, &externalID, &state, &lastSeen, &lease, &lastIn, &lastOut, &totalIn, &totalOut, &stopped)
	if err != nil {
		return EventResult{}, err
	}
	if userID != e.UserID || username != e.Username || protocol != string(e.Protocol) || nodeUUID != e.NodeUUID || serverStored != serverUUID || externalID != e.ExternalSessionID {
		return EventResult{}, ErrSessionIdentity
	}
	if state == "stopped" || state == "expired" {
		return EventResult{}, ErrSessionStopped
	}
	stale := e.EventTime < lastSeen
	leaseElapsed := lease.Valid && e.ReceivedAt > lease.Int64
	result := EventResult{Stale: stale || (leaseElapsed && e.Type != Stop), State: state}
	status := "applied"
	errorCode := any(nil)
	if leaseElapsed && e.Type != Stop {
		// A delayed heartbeat/interim cannot resurrect a lease that had
		// already expired when OpenGate received it, even if the expiry
		// worker has not yet transitioned the row to expired.
		status = "quarantined"
		errorCode = "event_after_lease_expiry"
	} else if stale && e.Type != Stop {
		status = "quarantined"
		errorCode = "stale_event"
	}
	if e.Type == Stop && stale {
		status = "applied"
		errorCode = "stale_stop_counters_ignored"
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO ovl_unified_event_ledger(node_uuid,event_key,session_uuid,event_type,event_time,received_at,payload_sha256,processing_status,error_code) VALUES (?,?,?,?,?,?,?,?,?)`, e.NodeUUID, e.EventKey, e.SessionUUID, string(e.Type), e.EventTime, e.ReceivedAt, e.PayloadSHA256, status, errorCode)
	if err != nil {
		return EventResult{}, err
	}
	if status == "applied" {
		if e.Type == Stop {
			if !stale {
				result.DeltaInputBytes = CounterDelta(lastIn, e.InputBytes)
				result.DeltaOutputBytes = CounterDelta(lastOut, e.OutputBytes)
			}
			_, err = tx.ExecContext(ctx, `UPDATE ovl_unified_shadow_sessions SET state='stopped',stopped_at=?,last_seen_at=GREATEST(last_seen_at,?),total_input_bytes=total_input_bytes+?,total_output_bytes=total_output_bytes+? WHERE session_uuid=?`, e.EventTime, e.EventTime, result.DeltaInputBytes, result.DeltaOutputBytes, e.SessionUUID)
			result.State = "stopped"
		} else if e.Type == Heartbeat {
			_, err = tx.ExecContext(ctx, `UPDATE ovl_unified_shadow_sessions SET last_seen_at=GREATEST(last_seen_at,?),lease_expires_at=GREATEST(COALESCE(lease_expires_at,0),?) WHERE session_uuid=?`, e.EventTime, e.EventTime+int64(e.LeaseTTL.Seconds()), e.SessionUUID)
		} else if !stale {
			result.DeltaInputBytes = CounterDelta(lastIn, e.InputBytes)
			result.DeltaOutputBytes = CounterDelta(lastOut, e.OutputBytes)
			_, err = tx.ExecContext(ctx, `UPDATE ovl_unified_shadow_sessions SET last_seen_at=?,lease_expires_at=GREATEST(COALESCE(lease_expires_at,0),?),last_input_bytes=?,last_output_bytes=?,total_input_bytes=total_input_bytes+?,total_output_bytes=total_output_bytes+? WHERE session_uuid=?`, e.EventTime, e.EventTime+int64(e.LeaseTTL.Seconds()), e.InputBytes, e.OutputBytes, result.DeltaInputBytes, result.DeltaOutputBytes, e.SessionUUID)
		}
		if err != nil {
			return EventResult{}, err
		}
		if e.Type == Start {
			_, err = tx.ExecContext(ctx, `UPDATE ovl_unified_capacity_reservations SET reservation_state='committed' WHERE user_id=? AND session_uuid=? AND reservation_state='pending'`, e.UserID, e.SessionUUID)
			if err != nil {
				return EventResult{}, err
			}
		}
	}
	if err = tx.Commit(); err != nil {
		return EventResult{}, fmt.Errorf("commit unified event: %w", err)
	}
	if result.State == "" {
		result.State = state
	}
	return result, nil
}
