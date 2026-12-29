package epoch

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

const nodeID = "123e4567-e89b-42d3-a456-426614174001"
const serverID = "123e4567-e89b-42d3-a456-426614174002"
const hashA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
const hashB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"

func TestJournalApplyLifecycleAndRecovery(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state", "journal.sqlite")
	j, err := Open(path, nodeID, serverID)
	if err != nil {
		t.Fatal(err)
	}
	tx := ApplyTransaction{ID: "apply-1", DesiredRevision: 7, TargetConfigHash: hashA, BeforeSnapshotHash: hashB}
	if err := j.BeginApply(tx); err != nil {
		t.Fatal(err)
	}
	if err := j.TransitionApply(tx.ID, Applying, ""); err != nil {
		t.Fatal(err)
	}
	if err := j.TransitionApply(tx.ID, Verifying, ""); err != nil {
		t.Fatal(err)
	}
	if err := j.CommitVerifiedApply(tx.ID, hashA); err != nil {
		t.Fatal(err)
	}
	got, err := j.GetApply(tx.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.State != Committed || got.AfterSnapshotHash != hashA {
		t.Fatalf("unexpected committed transaction: %+v", got)
	}
	if err := j.Close(); err != nil {
		t.Fatal(err)
	}

	j, err = Open(path, nodeID, serverID)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	got, err = j.GetApply(tx.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.State != Committed {
		t.Fatalf("state did not survive reopen: %s", got.State)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("journal mode=%o, want 0600", info.Mode().Perm())
	}
}

func TestJournalRejectsIllegalTransitionsAndUnverifiedCommit(t *testing.T) {
	j, err := Open(filepath.Join(t.TempDir(), "journal.sqlite"), nodeID, serverID)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	tx := ApplyTransaction{ID: "apply-2", DesiredRevision: 8, TargetConfigHash: hashA, BeforeSnapshotHash: hashB}
	if err := j.BeginApply(tx); err != nil {
		t.Fatal(err)
	}
	if err := j.CommitVerifiedApply(tx.ID, hashA); !errors.Is(err, ErrApplyNotVerifiable) {
		t.Fatalf("unverified commit accepted: %v", err)
	}
	if err := j.TransitionApply(tx.ID, Committed, ""); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("illegal transition accepted: %v", err)
	}
	if err := j.TransitionApply(tx.ID, RecoveryRequired, "kernel_state_unproven"); err != nil {
		t.Fatal(err)
	}
	if err := j.TransitionApply(tx.ID, Applying, ""); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("recovery state resumed without reconciliation: %v", err)
	}
}

func TestJournalRejectsIdentityMismatchAndSymlink(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "journal.sqlite")
	j, err := Open(path, nodeID, serverID)
	if err != nil {
		t.Fatal(err)
	}
	_ = j.Close()
	if _, err := Open(path, nodeID, "123e4567-e89b-42d3-a456-426614174003"); !errors.Is(err, ErrInvalidJournal) {
		t.Fatalf("identity mismatch accepted: %v", err)
	}
	target := filepath.Join(dir, "target")
	if err := os.WriteFile(target, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link.sqlite")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(link, nodeID, serverID); !errors.Is(err, ErrInvalidJournal) {
		t.Fatalf("symlink journal accepted: %v", err)
	}
}

func TestReconcileApplyFailsClosedOnAmbiguousKernelState(t *testing.T) {
	j, err := Open(filepath.Join(t.TempDir(), "journal.sqlite"), nodeID, serverID)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	tx := ApplyTransaction{ID: "recovery-applying", DesiredRevision: 9, TargetConfigHash: hashA, BeforeSnapshotHash: hashB}
	if err := j.BeginApply(tx); err != nil {
		t.Fatal(err)
	}
	if err := j.TransitionApply(tx.ID, Applying, ""); err != nil {
		t.Fatal(err)
	}
	got, err := j.ReconcileApply(tx.ID, hashA, hashA, true)
	if err != nil {
		t.Fatal(err)
	}
	if got.Outcome != RecoveryManualReview || got.State != RecoveryRequired {
		t.Fatalf("ambiguous apply was guessed: %+v", got)
	}
}

func TestReconcileApplyRecognizesUnchangedKernelSnapshot(t *testing.T) {
	j, err := Open(filepath.Join(t.TempDir(), "journal.sqlite"), nodeID, serverID)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	tx := ApplyTransaction{ID: "recovery-nochange", DesiredRevision: 10, TargetConfigHash: hashA, BeforeSnapshotHash: hashB}
	if err := j.BeginApply(tx); err != nil {
		t.Fatal(err)
	}
	if err := j.TransitionApply(tx.ID, Applying, ""); err != nil {
		t.Fatal(err)
	}
	got, err := j.ReconcileApply(tx.ID, hashB, hashA, true)
	if err != nil {
		t.Fatal(err)
	}
	if got.Outcome != RecoveryNoKernelChange || got.State != Failed {
		t.Fatalf("unchanged kernel not recognized: %+v", got)
	}
}

func TestReconcileApplyCommitsOnlyMatchingVerifiedSnapshot(t *testing.T) {
	j, err := Open(filepath.Join(t.TempDir(), "journal.sqlite"), nodeID, serverID)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	tx := ApplyTransaction{ID: "recovery-verified", DesiredRevision: 11, TargetConfigHash: hashA, BeforeSnapshotHash: hashB}
	if err := j.BeginApply(tx); err != nil {
		t.Fatal(err)
	}
	if err := j.TransitionApply(tx.ID, Applying, ""); err != nil {
		t.Fatal(err)
	}
	if err := j.TransitionApply(tx.ID, Verifying, ""); err != nil {
		t.Fatal(err)
	}
	if err := j.CommitVerifiedApply(tx.ID, hashA); err != nil {
		t.Fatal(err)
	}
	got, err := j.ReconcileApply(tx.ID, hashA, hashA, true)
	if err != nil {
		t.Fatal(err)
	}
	if got.Outcome != RecoveryCommitVerified || got.State != Committed {
		t.Fatalf("verified state not committed: %+v", got)
	}
}
