package epoch

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"strings"
	"time"
)

var (
	ErrEpochConflict     = errors.New("WireGuard counter epoch conflict")
	ErrActiveEpochExists = errors.New("WireGuard peer already has an active counter epoch")
	ErrCounterRegression = errors.New("WireGuard counter regressed within an epoch")
	ErrOutboxNotFound    = errors.New("WireGuard outbox event not found")
	ErrCloseNotProven    = errors.New("WireGuard peer removal is not proven")
)

type StartEvidence string

type CloseEvidence string

const (
	ConfirmedPeerAdd    StartEvidence = "confirmed_peer_add"
	BaselineOnly        StartEvidence = "baseline_only"
	ConfirmedPeerRemove CloseEvidence = "confirmed_peer_remove"
)

type StartRequest struct {
	EventID           string
	EpochUUID         string
	InterfaceIdentity string
	PublicKeyHash     string
	RXBytes           uint64
	TXBytes           uint64
	Evidence          StartEvidence
	Payload           []byte
}

type InterimResult struct {
	DeltaRX     uint64
	DeltaTX     uint64
	Duplicate   bool
	Quarantined bool
}

type OutboxRecord struct {
	EventID       string
	EpochUUID     string
	Payload       []byte
	PayloadSHA256 string
	State         string
}

type CloseRequest struct {
	EventID      string
	EpochUUID    string
	FinalRXBytes uint64
	FinalTXBytes uint64
	Evidence     CloseEvidence
	Payload      []byte
}

type CloseResult struct {
	DeltaRX   uint64
	DeltaTX   uint64
	Duplicate bool
}

// CloseEpoch closes an epoch only when the caller supplies affirmative evidence
// that the peer was removed from the kernel. Missing handshakes are not evidence.
func (j *Journal) CloseEpoch(req CloseRequest) (CloseResult, error) {
	var result CloseResult
	if j == nil || j.db == nil || !uuidRE.MatchString(req.EventID) || !uuidRE.MatchString(req.EpochUUID) || len(req.Payload) == 0 {
		return result, ErrInvalidJournal
	}
	if req.Evidence != ConfirmedPeerRemove {
		return result, ErrCloseNotProven
	}
	sum := sha256.Sum256(req.Payload)
	payloadHash := hex.EncodeToString(sum[:])
	err := withTx(j.db, func(t *sql.Tx) error {
		var priorHash, priorEpoch string
		err := t.QueryRow(`SELECT payload_sha256,epoch_uuid FROM accounting_outbox WHERE event_id=?`, req.EventID).Scan(&priorHash, &priorEpoch)
		if err == nil {
			if priorHash != payloadHash || priorEpoch != req.EpochUUID {
				return ErrEpochConflict
			}
			result.Duplicate = true
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		var lastRX, lastTX uint64
		var state, ifaceID, peerHash string
		if err := t.QueryRow(`SELECT last_rx,last_tx,state,interface_identity,public_key_hash FROM peer_counter_epochs WHERE epoch_uuid=?`, req.EpochUUID).Scan(&lastRX, &lastTX, &state, &ifaceID, &peerHash); err != nil {
			return err
		}
		if state != "active" {
			return ErrEpochConflict
		}
		var confidence string
		if err := t.QueryRow(`SELECT confidence,active_epoch_uuid FROM peer_kernel_state WHERE interface_identity=? AND public_key_hash=?`, ifaceID, peerHash).Scan(&confidence, &state); err != nil {
			return err
		}
		if confidence != "confirmed" || state != req.EpochUUID {
			return ErrCloseNotProven
		}
		if req.FinalRXBytes < lastRX || req.FinalTXBytes < lastTX {
			return ErrCounterRegression
		}
		result.DeltaRX = req.FinalRXBytes - lastRX
		result.DeltaTX = req.FinalTXBytes - lastTX
		now := time.Now().Unix()
		if _, err := t.Exec(`UPDATE peer_counter_epochs SET last_rx=?,last_tx=?,state='closed',closed_at=? WHERE epoch_uuid=? AND state='active'`, req.FinalRXBytes, req.FinalTXBytes, now, req.EpochUUID); err != nil {
			return err
		}
		if _, err := t.Exec(`UPDATE peer_kernel_state SET present=0,last_rx=?,last_tx=?,active_epoch_uuid='',confidence='confirmed',updated_at=? WHERE interface_identity=? AND public_key_hash=? AND active_epoch_uuid=?`, req.FinalRXBytes, req.FinalTXBytes, now, ifaceID, peerHash, req.EpochUUID); err != nil {
			return err
		}
		_, err = t.Exec(`INSERT INTO accounting_outbox(event_id,epoch_uuid,payload,payload_sha256,state,created_at) VALUES(?,?,?,?, 'pending', ?)`, req.EventID, req.EpochUUID, req.Payload, payloadHash, now)
		return err
	})
	return result, err
}

func (j *Journal) StartEpoch(req StartRequest) error {
	if j == nil || j.db == nil || !uuidRE.MatchString(req.EventID) || !uuidRE.MatchString(req.EpochUUID) ||
		!hashRE.MatchString(req.InterfaceIdentity) || !hashRE.MatchString(req.PublicKeyHash) ||
		(req.Evidence != ConfirmedPeerAdd && req.Evidence != BaselineOnly) || len(req.Payload) == 0 {
		return ErrInvalidJournal
	}
	sum := sha256.Sum256(req.Payload)
	payloadHash := hex.EncodeToString(sum[:])
	now := time.Now().Unix()
	return withTx(j.db, func(t *sql.Tx) error {
		// Resolve an exact retry before checking the peer's active epoch.
		// A committed Start naturally leaves the epoch active, so checking
		// active state first incorrectly rejected a safe retry after a crash.
		var priorHash, priorEpoch string
		priorErr := t.QueryRow(`SELECT payload_sha256,epoch_uuid FROM accounting_outbox WHERE event_id=?`, req.EventID).Scan(&priorHash, &priorEpoch)
		if priorErr == nil {
			if priorHash != payloadHash || priorEpoch != req.EpochUUID {
				return ErrEpochConflict
			}
			return nil
		}
		if !errors.Is(priorErr, sql.ErrNoRows) {
			return priorErr
		}
		var active string
		err := t.QueryRow(`SELECT active_epoch_uuid FROM peer_kernel_state WHERE interface_identity=? AND public_key_hash=?`, req.InterfaceIdentity, req.PublicKeyHash).Scan(&active)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if active != "" {
			return ErrActiveEpochExists
		}
		if _, err := t.Exec(`INSERT INTO peer_counter_epochs(epoch_uuid,interface_identity,public_key_hash,start_rx,start_tx,last_rx,last_tx,start_evidence,state,started_at) VALUES(?,?,?,?,?,?,?,?,?,?)`,
			req.EpochUUID, req.InterfaceIdentity, req.PublicKeyHash, req.RXBytes, req.TXBytes, req.RXBytes, req.TXBytes, string(req.Evidence), "active", now); err != nil {
			return err
		}
		_, err = t.Exec(`INSERT INTO peer_kernel_state(interface_identity,public_key_hash,present,last_rx,last_tx,active_epoch_uuid,confidence,updated_at) VALUES(?,?,1,?,?,?,'confirmed',?) ON CONFLICT(interface_identity,public_key_hash) DO UPDATE SET present=1,last_rx=excluded.last_rx,last_tx=excluded.last_tx,active_epoch_uuid=excluded.active_epoch_uuid,confidence='confirmed',updated_at=excluded.updated_at`,
			req.InterfaceIdentity, req.PublicKeyHash, req.RXBytes, req.TXBytes, req.EpochUUID, now)
		if err != nil {
			return err
		}
		_, err = t.Exec(`INSERT INTO accounting_outbox(event_id,epoch_uuid,payload,payload_sha256,state,created_at) VALUES(?,?,?,?, 'pending', ?)`,
			req.EventID, req.EpochUUID, req.Payload, payloadHash, now)
		return err
	})
}

// ApplyInterim applies cumulative counters only inside the named active epoch.
// A repeated event ID with the same payload is idempotent; a changed payload is
// a conflict. Regressions are durably quarantined and never produce a delta.
func (j *Journal) ApplyInterim(eventID, epochUUID string, rx, txBytes uint64, payload []byte) (InterimResult, error) {
	var result InterimResult
	if j == nil || j.db == nil || !uuidRE.MatchString(eventID) || !uuidRE.MatchString(epochUUID) || len(payload) == 0 {
		return result, ErrInvalidJournal
	}
	sum := sha256.Sum256(payload)
	payloadHash := hex.EncodeToString(sum[:])
	err := withTx(j.db, func(t *sql.Tx) error {
		var priorHash string
		err := t.QueryRow(`SELECT payload_sha256 FROM accounting_outbox WHERE event_id=?`, eventID).Scan(&priorHash)
		if err == nil {
			if priorHash != payloadHash {
				return ErrEpochConflict
			}
			result.Duplicate = true
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		// Quarantined events are also part of the idempotency ledger. A retry
		// with identical bytes must remain quarantined; a changed payload is a conflict.
		var quarantinedHash string
		err = t.QueryRow(`SELECT payload_sha256 FROM accounting_quarantine WHERE event_id=?`, eventID).Scan(&quarantinedHash)
		if err == nil {
			if quarantinedHash != payloadHash {
				return ErrEpochConflict
			}
			result.Duplicate = true
			result.Quarantined = true
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		var lastRX, lastTX uint64
		var state string
		if err := t.QueryRow(`SELECT last_rx,last_tx,state FROM peer_counter_epochs WHERE epoch_uuid=?`, epochUUID).Scan(&lastRX, &lastTX, &state); err != nil {
			return err
		}
		if state != "active" {
			return ErrEpochConflict
		}
		if rx < lastRX || txBytes < lastTX {
			if _, err := t.Exec(`INSERT INTO accounting_quarantine(event_id,epoch_uuid,reason_code,payload,payload_sha256,created_at) VALUES(?,?,?,?,?,?)`,
				eventID, epochUUID, "counter_regression", payload, payloadHash, time.Now().Unix()); err != nil {
				return err
			}
			if _, err := t.Exec(`UPDATE peer_counter_epochs SET state='uncertain' WHERE epoch_uuid=?`, epochUUID); err != nil {
				return err
			}
			if _, err := t.Exec(`UPDATE peer_kernel_state SET confidence='uncertain',updated_at=? WHERE active_epoch_uuid=?`, time.Now().Unix(), epochUUID); err != nil {
				return err
			}
			result.Quarantined = true
			return nil
		}
		result.DeltaRX = rx - lastRX
		result.DeltaTX = txBytes - lastTX
		if _, err := t.Exec(`UPDATE peer_counter_epochs SET last_rx=?,last_tx=? WHERE epoch_uuid=?`, rx, txBytes, epochUUID); err != nil {
			return err
		}
		if _, err := t.Exec(`UPDATE peer_kernel_state SET last_rx=?,last_tx=?,updated_at=? WHERE active_epoch_uuid=?`, rx, txBytes, time.Now().Unix(), epochUUID); err != nil {
			return err
		}
		_, err = t.Exec(`INSERT INTO accounting_outbox(event_id,epoch_uuid,payload,payload_sha256,state,created_at) VALUES(?,?,?,?, 'pending', ?)`,
			eventID, epochUUID, payload, payloadHash, time.Now().Unix())
		return err
	})
	return result, err
}

func (j *Journal) PendingOutbox(limit int) ([]OutboxRecord, error) {
	if j == nil || j.db == nil || limit < 1 || limit > 1000 {
		return nil, ErrInvalidJournal
	}
	rows, err := j.db.Query(`SELECT event_id,epoch_uuid,payload,payload_sha256,state FROM accounting_outbox WHERE state='pending' ORDER BY created_at,event_id LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]OutboxRecord, 0)
	for rows.Next() {
		var r OutboxRecord
		if err := rows.Scan(&r.EventID, &r.EpochUUID, &r.Payload, &r.PayloadSHA256, &r.State); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (j *Journal) AckOutbox(eventID string) error {
	if j == nil || j.db == nil || strings.TrimSpace(eventID) == "" {
		return ErrInvalidJournal
	}
	res, err := j.db.Exec(`UPDATE accounting_outbox SET state='acknowledged',acknowledged_at=? WHERE event_id=? AND state='pending'`, time.Now().Unix(), eventID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrOutboxNotFound
	}
	return nil
}
