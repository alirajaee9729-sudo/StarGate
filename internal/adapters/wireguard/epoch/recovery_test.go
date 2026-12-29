package epoch

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

type recoveryBackend struct {
	snapshot []byte
	err      error
}

func (b recoveryBackend) Snapshot(context.Context) ([]byte, error) {
	return append([]byte(nil), b.snapshot...), b.err
}
func (recoveryBackend) Apply(context.Context, []byte) error  { return ErrLiveApplyDisabled }
func (recoveryBackend) Verify(context.Context, []byte) error { return ErrLiveApplyDisabled }

type recoveryProof struct {
	hash  string
	err   error
	calls int
}

func (p *recoveryProof) ProveAppliedConfigHash(_ context.Context, _ ApplyTransaction, _ []byte) (string, error) {
	p.calls++
	return p.hash, p.err
}

func recoveryJournal(t *testing.T, id string, state ApplyState) *Journal {
	t.Helper()
	j, err := Open(filepath.Join(t.TempDir(), "journal.sqlite"), nodeID, serverID)
	if err != nil {
		t.Fatal(err)
	}
	tx := ApplyTransaction{ID: id, DesiredRevision: 1, TargetConfigHash: hashA, BeforeSnapshotHash: hashB}
	if err := j.BeginApply(tx); err != nil {
		t.Fatal(err)
	}
	if state != Prepared {
		if err := j.TransitionApply(id, Applying, ""); err != nil {
			t.Fatal(err)
		}
	}
	if state == Verifying || state == AppliedVerified {
		if err := j.TransitionApply(id, Verifying, ""); err != nil {
			t.Fatal(err)
		}
	}
	if state == AppliedVerified {
		if err := j.CommitVerifiedApply(id, hashA); err != nil {
			t.Fatal(err)
		}
		// Reopen transaction state as APPLIED_VERIFIED for recovery testing.
		if _, err := j.db.Exec(`UPDATE apply_transactions SET state=? WHERE transaction_id=?`, string(AppliedVerified), id); err != nil {
			t.Fatal(err)
		}
	}
	return j
}

func TestReconcileFromBackendNoConfigProofNeededBeforeAppliedVerified(t *testing.T) {
	for _, state := range []ApplyState{Prepared, Applying, Verifying} {
		t.Run(string(state), func(t *testing.T) {
			j := recoveryJournal(t, "tx-"+string(state), state)
			defer j.Close()
			got, err := ReconcileFromBackend(context.Background(), j, "tx-"+string(state), recoveryBackend{snapshot: []byte("fresh-state")}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if state == Prepared {
				if got.Outcome != RecoveryNoKernelChange || got.State != Failed {
					t.Fatalf("unexpected prepared result: %+v", got)
				}
			} else if got.Outcome != RecoveryManualReview || got.State != RecoveryRequired {
				t.Fatalf("unexpected result: %+v", got)
			}
		})
	}
}

func TestReconcileFromBackendRequiresIndependentConfigProofToCommit(t *testing.T) {
	j := recoveryJournal(t, "tx-proof", AppliedVerified)
	defer j.Close()
	backend := recoveryBackend{snapshot: []byte("verified-snapshot")}
	if _, err := ReconcileFromBackend(context.Background(), j, "tx-proof", backend, nil); !errors.Is(err, ErrConfigProofUnavailable) {
		t.Fatalf("missing proof accepted: %v", err)
	}
	got, err := j.GetApply("tx-proof")
	if err != nil {
		t.Fatal(err)
	}
	if got.State != RecoveryRequired {
		t.Fatalf("missing proof did not fail closed: %s", got.State)
	}
}

func TestReconcileFromBackendCommitsWithMatchingIndependentProof(t *testing.T) {
	j := recoveryJournal(t, "tx-proof-ok", AppliedVerified)
	defer j.Close()
	snapshot := []byte("verified-snapshot")
	if _, err := j.db.Exec(`UPDATE apply_transactions SET after_snapshot_hash=? WHERE transaction_id=?`, sha256Hex(snapshot), "tx-proof-ok"); err != nil {
		t.Fatal(err)
	}
	proof := &recoveryProof{hash: hashA}
	got, err := ReconcileFromBackend(context.Background(), j, "tx-proof-ok", recoveryBackend{snapshot: snapshot}, proof)
	if err != nil {
		t.Fatal(err)
	}
	if proof.calls != 1 || got.Outcome != RecoveryCommitVerified || got.State != Committed {
		t.Fatalf("matching proof did not commit: %+v calls=%d", got, proof.calls)
	}
}

func TestReconcileFromBackendSnapshotFailureDoesNotCommit(t *testing.T) {
	j := recoveryJournal(t, "tx-read-fail", Applying)
	defer j.Close()
	got, err := ReconcileFromBackend(context.Background(), j, "tx-read-fail", recoveryBackend{err: errors.New("read failed")}, nil)
	if err == nil || got.Outcome != RecoveryManualReview || got.State != RecoveryRequired {
		t.Fatalf("read failure not fail-closed: %+v %v", got, err)
	}
}
