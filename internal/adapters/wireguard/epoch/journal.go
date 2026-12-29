package epoch

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var (
	ErrInvalidJournal     = errors.New("invalid WireGuard epoch journal")
	ErrInvalidTransition  = errors.New("invalid WireGuard apply state transition")
	ErrApplyNotVerifiable = errors.New("WireGuard apply is not in VERIFYING state")
	uuidRE                = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	hashRE                = regexp.MustCompile(`^[a-f0-9]{64}$`)
)

type ApplyState string

const (
	Prepared         ApplyState = "PREPARED"
	Applying         ApplyState = "APPLYING"
	Verifying        ApplyState = "VERIFYING"
	RecoveryRequired ApplyState = "RECOVERY_REQUIRED"
	AppliedVerified  ApplyState = "APPLIED_VERIFIED"
	Committed        ApplyState = "COMMITTED"
	Failed           ApplyState = "FAILED"
)

type Journal struct {
	db   *sql.DB
	path string
}

type ApplyTransaction struct {
	ID                 string
	DesiredRevision    uint64
	TargetConfigHash   string
	PreviousConfigHash string
	State              ApplyState
	BeforeSnapshotHash string
	AfterSnapshotHash  string
	ErrorCode          string
}

func Open(path, nodeUUID, serverUUID string) (*Journal, error) {
	if strings.TrimSpace(path) == "" || !uuidRE.MatchString(nodeUUID) || !uuidRE.MatchString(serverUUID) {
		return nil, ErrInvalidJournal
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	if err := os.Chmod(dir, 0700); err != nil {
		return nil, err
	}
	if info, err := os.Lstat(path); err == nil {
		if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
			return nil, ErrInvalidJournal
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	dsn := path + "?_journal_mode=WAL&_synchronous=FULL&_busy_timeout=5000&_foreign_keys=on"
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	j := &Journal{db: db, path: path}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := os.Chmod(path, 0600); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := j.migrate(nodeUUID, serverUUID); err != nil {
		_ = db.Close()
		return nil, err
	}
	return j, nil
}

func (j *Journal) Close() error {
	if j == nil || j.db == nil {
		return nil
	}
	return j.db.Close()
}

func (j *Journal) migrate(nodeUUID, serverUUID string) error {
	const schema = `
CREATE TABLE IF NOT EXISTS node_state (
 id INTEGER PRIMARY KEY CHECK(id=1),
 node_uuid TEXT NOT NULL,
 server_uuid TEXT NOT NULL,
 desired_revision INTEGER NOT NULL DEFAULT 0,
 applied_revision INTEGER NOT NULL DEFAULT 0,
 last_verified_config_hash TEXT NOT NULL DEFAULT '',
 writer_generation INTEGER NOT NULL DEFAULT 0,
 updated_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS apply_transactions (
 transaction_id TEXT PRIMARY KEY,
 desired_revision INTEGER NOT NULL,
 target_config_hash TEXT NOT NULL,
 previous_config_hash TEXT NOT NULL,
 state TEXT NOT NULL,
 before_snapshot_hash TEXT NOT NULL,
 after_snapshot_hash TEXT NOT NULL DEFAULT '',
 error_code TEXT NOT NULL DEFAULT '',
 created_at INTEGER NOT NULL,
 applied_at INTEGER NOT NULL DEFAULT 0,
 verified_at INTEGER NOT NULL DEFAULT 0,
 committed_at INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_apply_state_created ON apply_transactions(state, created_at);
CREATE TABLE IF NOT EXISTS peer_kernel_state (
 interface_identity TEXT NOT NULL,
 public_key_hash TEXT NOT NULL,
 present INTEGER NOT NULL CHECK(present IN (0,1)),
 last_seen_boot_id TEXT NOT NULL DEFAULT '',
 last_rx INTEGER NOT NULL DEFAULT 0,
 last_tx INTEGER NOT NULL DEFAULT 0,
 active_epoch_uuid TEXT NOT NULL DEFAULT '',
 confidence TEXT NOT NULL CHECK(confidence IN ('confirmed','uncertain')),
 updated_at INTEGER NOT NULL,
 PRIMARY KEY(interface_identity, public_key_hash)
);
CREATE TABLE IF NOT EXISTS peer_counter_epochs (
 epoch_uuid TEXT PRIMARY KEY,
 interface_identity TEXT NOT NULL,
 public_key_hash TEXT NOT NULL,
 start_rx INTEGER NOT NULL,
 start_tx INTEGER NOT NULL,
 last_rx INTEGER NOT NULL,
 last_tx INTEGER NOT NULL,
 start_evidence TEXT NOT NULL,
 state TEXT NOT NULL CHECK(state IN ('active','closed','uncertain')),
 started_at INTEGER NOT NULL,
 closed_at INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_peer_epoch_active ON peer_counter_epochs(interface_identity, public_key_hash, state);
CREATE TABLE IF NOT EXISTS accounting_quarantine (
 event_id TEXT PRIMARY KEY,
 epoch_uuid TEXT NOT NULL,
 reason_code TEXT NOT NULL,
 payload BLOB NOT NULL,
 payload_sha256 TEXT NOT NULL,
 created_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS accounting_outbox (
 event_id TEXT PRIMARY KEY,
 epoch_uuid TEXT NOT NULL,
 payload BLOB NOT NULL,
 payload_sha256 TEXT NOT NULL,
 state TEXT NOT NULL CHECK(state IN ('pending','acknowledged','quarantined')),
 created_at INTEGER NOT NULL,
 acknowledged_at INTEGER NOT NULL DEFAULT 0
);`
	if _, err := j.db.Exec(schema); err != nil {
		return err
	}
	_, err := j.db.Exec(`INSERT OR IGNORE INTO node_state(id,node_uuid,server_uuid,updated_at) VALUES(1,?,?,?)`, nodeUUID, serverUUID, time.Now().Unix())
	if err != nil {
		return err
	}
	var gotNode, gotServer string
	if err := j.db.QueryRow(`SELECT node_uuid,server_uuid FROM node_state WHERE id=1`).Scan(&gotNode, &gotServer); err != nil {
		return err
	}
	if gotNode != nodeUUID || gotServer != serverUUID {
		return fmt.Errorf("%w: node identity mismatch", ErrInvalidJournal)
	}
	return nil
}

func (j *Journal) BeginApply(tx ApplyTransaction) error {
	if j == nil || j.db == nil || strings.TrimSpace(tx.ID) == "" || tx.DesiredRevision == 0 ||
		!hashRE.MatchString(tx.TargetConfigHash) || !hashRE.MatchString(tx.BeforeSnapshotHash) ||
		(tx.PreviousConfigHash != "" && !hashRE.MatchString(tx.PreviousConfigHash)) {
		return ErrInvalidJournal
	}
	now := time.Now().Unix()
	return withTx(j.db, func(t *sql.Tx) error {
		if _, err := t.Exec(`INSERT INTO apply_transactions(transaction_id,desired_revision,target_config_hash,previous_config_hash,state,before_snapshot_hash,created_at) VALUES(?,?,?,?,?,?,?)`,
			tx.ID, tx.DesiredRevision, tx.TargetConfigHash, tx.PreviousConfigHash, string(Prepared), tx.BeforeSnapshotHash, now); err != nil {
			return err
		}
		_, err := t.Exec(`UPDATE node_state SET desired_revision=?,updated_at=? WHERE id=1`, tx.DesiredRevision, now)
		return err
	})
}

func (j *Journal) TransitionApply(id string, next ApplyState, errorCode string) error {
	if j == nil || j.db == nil || strings.TrimSpace(id) == "" {
		return ErrInvalidJournal
	}
	return withTx(j.db, func(t *sql.Tx) error {
		var current string
		if err := t.QueryRow(`SELECT state FROM apply_transactions WHERE transaction_id=?`, id).Scan(&current); err != nil {
			return err
		}
		if !allowed(ApplyState(current), next) {
			return ErrInvalidTransition
		}
		now := time.Now().Unix()
		_, err := t.Exec(`UPDATE apply_transactions SET state=?,error_code=?,applied_at=CASE WHEN ?='APPLYING' THEN ? ELSE applied_at END,verified_at=CASE WHEN ?='VERIFYING' THEN ? ELSE verified_at END WHERE transaction_id=?`,
			string(next), errorCode, string(next), now, string(next), now, id)
		return err
	})
}

func (j *Journal) CommitVerifiedApply(id, afterSnapshotHash string) error {
	if j == nil || j.db == nil || strings.TrimSpace(id) == "" || !hashRE.MatchString(afterSnapshotHash) {
		return ErrInvalidJournal
	}
	return withTx(j.db, func(t *sql.Tx) error {
		var state string
		var revision uint64
		var configHash string
		if err := t.QueryRow(`SELECT state,desired_revision,target_config_hash FROM apply_transactions WHERE transaction_id=?`, id).Scan(&state, &revision, &configHash); err != nil {
			return err
		}
		if ApplyState(state) == Verifying {
			if _, err := t.Exec(`UPDATE apply_transactions SET state=?,after_snapshot_hash=?,verified_at=? WHERE transaction_id=?`, string(AppliedVerified), afterSnapshotHash, time.Now().Unix(), id); err != nil {
				return err
			}
			state = string(AppliedVerified)
		}
		if ApplyState(state) != AppliedVerified {
			return ErrApplyNotVerifiable
		}
		now := time.Now().Unix()
		if _, err := t.Exec(`UPDATE apply_transactions SET state=?,committed_at=? WHERE transaction_id=?`, string(Committed), now, id); err != nil {
			return err
		}
		_, err := t.Exec(`UPDATE node_state SET applied_revision=?,last_verified_config_hash=?,updated_at=? WHERE id=1`, revision, configHash, now)
		return err
	})
}

type RecoveryOutcome string

const (
	RecoveryNoKernelChange RecoveryOutcome = "NO_KERNEL_CHANGE"
	RecoveryCommitVerified RecoveryOutcome = "COMMIT_VERIFIED"
	RecoveryManualReview   RecoveryOutcome = "MANUAL_REVIEW"
)

type RecoveryResult struct {
	Outcome RecoveryOutcome
	State   ApplyState
}

// ReconcileApply uses only exact persisted hashes and a successful fresh kernel
// observation. Ambiguous APPLYING/VERIFYING states are never guessed as success.
func (j *Journal) ReconcileApply(id, observedSnapshotHash, observedConfigHash string, kernelReadOK bool) (RecoveryResult, error) {
	var result RecoveryResult
	if j == nil || j.db == nil || strings.TrimSpace(id) == "" {
		return result, ErrInvalidJournal
	}
	a, err := j.GetApply(id)
	if err != nil {
		return result, err
	}
	result.State = a.State
	if !kernelReadOK || !hashRE.MatchString(observedSnapshotHash) {
		result.Outcome = RecoveryManualReview
		if a.State != RecoveryRequired && allowed(a.State, RecoveryRequired) {
			if err := j.TransitionApply(id, RecoveryRequired, "kernel_observation_unavailable"); err != nil {
				return result, err
			}
			result.State = RecoveryRequired
		}
		return result, nil
	}
	switch a.State {
	case Prepared:
		// Protocol invariant: no kernel command is issued before APPLYING is durable.
		if err := j.TransitionApply(id, Failed, "crash_before_apply_started"); err != nil {
			return result, err
		}
		result.Outcome, result.State = RecoveryNoKernelChange, Failed
	case Applying, Verifying:
		if observedSnapshotHash == a.BeforeSnapshotHash {
			if err := j.TransitionApply(id, Failed, "kernel_matches_pre_apply_snapshot"); err != nil {
				return result, err
			}
			result.Outcome, result.State = RecoveryNoKernelChange, Failed
		} else {
			if err := j.TransitionApply(id, RecoveryRequired, "kernel_state_differs_from_pre_apply_snapshot"); err != nil {
				return result, err
			}
			result.Outcome, result.State = RecoveryManualReview, RecoveryRequired
		}
	case AppliedVerified:
		if hashRE.MatchString(observedConfigHash) && observedSnapshotHash == a.AfterSnapshotHash && observedConfigHash == a.TargetConfigHash {
			if err := j.CommitVerifiedApply(id, a.AfterSnapshotHash); err != nil {
				return result, err
			}
			result.Outcome, result.State = RecoveryCommitVerified, Committed
		} else {
			if err := j.TransitionApply(id, RecoveryRequired, "verified_state_no_longer_matches_kernel"); err != nil {
				return result, err
			}
			result.Outcome, result.State = RecoveryManualReview, RecoveryRequired
		}
	case RecoveryRequired:
		result.Outcome = RecoveryManualReview
	case Committed:
		result.Outcome = RecoveryCommitVerified
	default:
		result.Outcome = RecoveryNoKernelChange
	}
	return result, nil
}

func (j *Journal) GetApply(id string) (ApplyTransaction, error) {
	var a ApplyTransaction
	err := j.db.QueryRow(`SELECT transaction_id,desired_revision,target_config_hash,previous_config_hash,state,before_snapshot_hash,after_snapshot_hash,error_code FROM apply_transactions WHERE transaction_id=?`, id).
		Scan(&a.ID, &a.DesiredRevision, &a.TargetConfigHash, &a.PreviousConfigHash, &a.State, &a.BeforeSnapshotHash, &a.AfterSnapshotHash, &a.ErrorCode)
	return a, err
}

func allowed(from, to ApplyState) bool {
	switch from {
	case Prepared:
		return to == Applying || to == RecoveryRequired || to == Failed
	case Applying:
		return to == Verifying || to == RecoveryRequired || to == Failed
	case Verifying:
		return to == AppliedVerified || to == RecoveryRequired || to == Failed
	case AppliedVerified:
		return to == Committed || to == RecoveryRequired
	default:
		return false
	}
}

func withTx(db *sql.DB, fn func(*sql.Tx) error) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	if err = fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}
