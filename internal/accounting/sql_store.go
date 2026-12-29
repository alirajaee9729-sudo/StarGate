package accounting

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

var (
	ErrNodeNotActive      = errors.New("accounting node is not active")
	ErrNodeIdentity       = errors.New("accounting node identity mismatch")
	ErrSessionIdentity    = errors.New("accounting session identity mismatch")
	ErrSessionAlreadyStop = errors.New("accounting session is already stopped")
	ErrUserIdentity       = errors.New("accounting user identity mismatch")
)

type IngestResult struct {
	Duplicate        bool
	Stale            bool
	DeltaInputBytes  uint64
	DeltaOutputBytes uint64
}
type SQLStore struct{ DB *sql.DB }

// IngestShadow writes only the shadow ledger. It never changes users, quota,
// Redis, existing usage tables, or active VPN sessions.
func (s SQLStore) IngestShadow(ctx context.Context, nodeUUID string, e Event) (IngestResult, error) {
	if s.DB == nil {
		return IngestResult{}, errors.New("accounting SQL database is nil")
	}
	if err := e.Validate(); err != nil {
		return IngestResult{}, err
	}
	if nodeUUID == "" || nodeUUID != e.NodeUUID {
		return IngestResult{}, ErrNodeIdentity
	}
	sessionKey, err := SessionKey(e.NodeUUID, e.Protocol, e.SessionID)
	if err != nil {
		return IngestResult{}, err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return IngestResult{}, err
	}
	defer tx.Rollback()

	var registeredSlug, nodeStatus string
	var serverUUID sql.NullString
	if err := tx.QueryRowContext(ctx, `SELECT slug,status,server_uuid FROM ovl_nodes WHERE node_uuid=? LIMIT 1`, e.NodeUUID).Scan(&registeredSlug, &nodeStatus, &serverUUID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return IngestResult{}, ErrNodeNotActive
		}
		return IngestResult{}, err
	}
	if registeredSlug != e.NodeID {
		return IngestResult{}, ErrNodeIdentity
	}
	if nodeStatus != "active" {
		return IngestResult{}, ErrNodeNotActive
	}

	var storedUserID int64
	var storedUsername string
	sessionLookupErr := tx.QueryRowContext(ctx,
		"SELECT user_id,username FROM ovl_accounting_shadow_sessions WHERE session_key=? FOR UPDATE",
		sessionKey,
	).Scan(&storedUserID, &storedUsername)
	switch {
	case errors.Is(sessionLookupErr, sql.ErrNoRows):
		rows, err := tx.QueryContext(ctx,
			"SELECT id,profile_name FROM users WHERE BINARY profile_name=BINARY ? LIMIT 2",
			e.Username,
		)
		if err != nil {
			return IngestResult{}, err
		}
		type userMatch struct {
			id   int64
			name string
		}
		var matches []userMatch
		for rows.Next() {
			var m userMatch
			if err := rows.Scan(&m.id, &m.name); err != nil {
				_ = rows.Close()
				return IngestResult{}, err
			}
			matches = append(matches, m)
		}
		rowsErr := rows.Err()
		_ = rows.Close()
		if rowsErr != nil {
			return IngestResult{}, rowsErr
		}
		if len(matches) != 1 || matches[0].name != e.Username {
			return IngestResult{}, ErrUserIdentity
		}
		if e.UserID > 0 && e.UserID != matches[0].id {
			return IngestResult{}, ErrUserIdentity
		}
		e.UserID = matches[0].id
	case sessionLookupErr != nil:
		return IngestResult{}, sessionLookupErr
	default:
		if storedUsername != e.Username || (e.UserID > 0 && e.UserID != storedUserID) {
			return IngestResult{}, ErrSessionIdentity
		}
		e.UserID = storedUserID
	}
	if e.UserID < 1 {
		return IngestResult{}, ErrUserIdentity
	}
	eventKey, err := EventKey(e)
	if err != nil {
		return IngestResult{}, err
	}

	var serverUUIDValue any
	if serverUUID.Valid {
		serverUUIDValue = serverUUID.String
	}
	_, err = tx.ExecContext(ctx, `
  INSERT INTO ovl_accounting_shadow_sessions
   (session_key,node_uuid,server_uuid,node_slug,protocol,external_session_id,user_id,username,status,started_at,last_event_at,last_input_bytes,last_output_bytes,total_input_bytes,total_output_bytes)
  VALUES (?,?,?,?,?,?,?,?,'active',?,?,0,0,0,0)
  ON DUPLICATE KEY UPDATE session_key=VALUES(session_key)`,
		sessionKey, e.NodeUUID, serverUUIDValue, e.NodeID, string(e.Protocol), e.SessionID, e.UserID, e.Username, e.EventTime, e.EventTime)
	if err != nil {
		return IngestResult{}, err
	}

	var userID int64
	var username, status string
	var lastEventAt int64
	var lastInput, lastOutput uint64
	var stoppedAt sql.NullInt64
	if err := tx.QueryRowContext(ctx, `
  SELECT user_id,username,status,last_event_at,last_input_bytes,last_output_bytes,stopped_at
  FROM ovl_accounting_shadow_sessions WHERE session_key=? FOR UPDATE`, sessionKey).
		Scan(&userID, &username, &status, &lastEventAt, &lastInput, &lastOutput, &stoppedAt); err != nil {
		return IngestResult{}, err
	}
	if userID != e.UserID || username != e.Username {
		return IngestResult{}, ErrSessionIdentity
	}

	var existing int
	if err := tx.QueryRowContext(ctx, `SELECT 1 FROM ovl_accounting_shadow_events WHERE event_key=? LIMIT 1`, eventKey).Scan(&existing); err == nil {
		if err := tx.Commit(); err != nil {
			return IngestResult{}, err
		}
		return IngestResult{Duplicate: true}, nil
	} else if !errors.Is(err, sql.ErrNoRows) {
		return IngestResult{}, err
	}
	if status == "stopped" {
		return IngestResult{}, ErrSessionAlreadyStop
	}

	result := IngestResult{}
	stale := e.EventTime < lastEventAt
	if stale {
		result.Stale = true
	} else {
		result.DeltaInputBytes = CounterDelta(lastInput, e.InputBytes)
		result.DeltaOutputBytes = CounterDelta(lastOutput, e.OutputBytes)
	}
	insertResult, err := tx.ExecContext(ctx, `
  INSERT IGNORE INTO ovl_accounting_shadow_events
   (event_key,session_key,node_uuid,server_uuid,node_slug,protocol,source_event_id,user_id,username,event_type,input_bytes,output_bytes,delta_input_bytes,delta_output_bytes,event_time,is_stale)
  VALUES (?,?,?,?,?,?,NULLIF(?,''),?,?,?,?,?,?,?,?,?)`,
		eventKey, sessionKey, e.NodeUUID, serverUUIDValue, e.NodeID, string(e.Protocol), e.SourceEventID, e.UserID, e.Username, string(e.Type),
		e.InputBytes, e.OutputBytes, result.DeltaInputBytes, result.DeltaOutputBytes, e.EventTime, result.Stale)
	if err != nil {
		return IngestResult{}, err
	}
	affected, err := insertResult.RowsAffected()
	if err != nil {
		return IngestResult{}, err
	}
	if affected == 0 {
		if err := tx.Commit(); err != nil {
			return IngestResult{}, err
		}
		return IngestResult{Duplicate: true}, nil
	}
	if !stale {
		var stopSQL any
		newStatus := "active"
		if e.Type == Stop {
			newStatus = "stopped"
			stopSQL = e.EventTime
		}
		_, err = tx.ExecContext(ctx, `
   UPDATE ovl_accounting_shadow_sessions
   SET last_event_at=?,last_input_bytes=?,last_output_bytes=?,
       total_input_bytes=total_input_bytes+?,total_output_bytes=total_output_bytes+?,
       status=?,stopped_at=COALESCE(?,stopped_at)
   WHERE session_key=?`,
			e.EventTime, e.InputBytes, e.OutputBytes, result.DeltaInputBytes, result.DeltaOutputBytes, newStatus, stopSQL, sessionKey)
		if err != nil {
			return IngestResult{}, err
		}
	} else if e.Type == Stop {
		// A delayed Stop still closes the session, but its stale counters are
		// not applied and cannot move the monotonic counters backwards.
		_, err = tx.ExecContext(ctx, `
   UPDATE ovl_accounting_shadow_sessions
   SET status='stopped',stopped_at=COALESCE(stopped_at,?)
   WHERE session_key=?`, e.EventTime, sessionKey)
		if err != nil {
			return IngestResult{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return IngestResult{}, fmt.Errorf("commit shadow accounting event: %w", err)
	}
	return result, nil
}

// UsageTotal is an exact byte total from the shadow session ledger.
type UsageTotal struct {
	UserID      int64
	Protocol    Protocol
	InputBytes  uint64
	OutputBytes uint64
}

// UsageByUser returns per-protocol totals for shadow comparison only.
// It is not wired into the production quota or dashboard path.
func (s SQLStore) UsageByUser(ctx context.Context, userID int64) ([]UsageTotal, error) {
	if s.DB == nil {
		return nil, errors.New("accounting SQL database is nil")
	}
	rows, err := s.DB.QueryContext(ctx, `
		SELECT user_id,protocol,
		       SUM(total_input_bytes),SUM(total_output_bytes)
		FROM ovl_accounting_shadow_sessions
		WHERE user_id=?
		GROUP BY user_id,protocol
		ORDER BY protocol`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var totals []UsageTotal
	for rows.Next() {
		var item UsageTotal
		var protocol string
		if err := rows.Scan(&item.UserID, &protocol, &item.InputBytes, &item.OutputBytes); err != nil {
			return nil, err
		}
		item.Protocol = Protocol(protocol)
		totals = append(totals, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return totals, nil
}
