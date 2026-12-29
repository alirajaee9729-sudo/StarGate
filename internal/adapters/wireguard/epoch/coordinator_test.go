package epoch

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

type fakeApplyBackend struct {
	snapshot   []byte
	applyErr   error
	verifyErr  error
	applyCalls int
}

func (f *fakeApplyBackend) Snapshot(context.Context) ([]byte, error) {
	return append([]byte(nil), f.snapshot...), nil
}
func (f *fakeApplyBackend) Apply(_ context.Context, config []byte) error {
	f.applyCalls++
	if f.applyErr != nil {
		return f.applyErr
	}
	f.snapshot = append([]byte("effective:"), config...)
	return nil
}
func (f *fakeApplyBackend) Verify(context.Context, []byte) error { return f.verifyErr }

func newCoordinator(t *testing.T, backend ApplyBackend) (*ApplyCoordinator, *Journal) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "state")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	j, err := Open(filepath.Join(dir, "journal.sqlite"), nodeID, serverID)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = j.Close() })
	return &ApplyCoordinator{Journal: j, StateDir: dir, Backend: backend}, j
}

func TestCoordinatorCompletesVerifiedApply(t *testing.T) {
	backend := &fakeApplyBackend{snapshot: []byte("before")}
	c, j := newCoordinator(t, backend)
	got, err := c.Apply(context.Background(), ApplyRequest{ID: "123e4567-e89b-42d3-a456-426614174101", DesiredRevision: 1, Config: []byte("desired config")})
	if err != nil {
		t.Fatal(err)
	}
	if got.Transaction.State != Committed || got.AfterHash == "" || backend.applyCalls != 1 {
		t.Fatalf("unexpected result: %+v calls=%d", got, backend.applyCalls)
	}
	stored, err := j.GetApply(got.Transaction.ID)
	if err != nil || stored.State != Committed || stored.AfterSnapshotHash != got.AfterHash {
		t.Fatalf("journal mismatch: %+v %v", stored, err)
	}
}

func TestCoordinatorFailsClosedAfterApplyError(t *testing.T) {
	backend := &fakeApplyBackend{snapshot: []byte("before"), applyErr: errors.New("partial write")}
	c, j := newCoordinator(t, backend)
	id := "123e4567-e89b-42d3-a456-426614174102"
	if _, err := c.Apply(context.Background(), ApplyRequest{ID: id, DesiredRevision: 2, Config: []byte("desired")}); err == nil {
		t.Fatal("apply error hidden")
	}
	stored, err := j.GetApply(id)
	if err != nil || stored.State != RecoveryRequired {
		t.Fatalf("partial apply not quarantined: %+v %v", stored, err)
	}
}

func TestCoordinatorFailsClosedOnVerificationError(t *testing.T) {
	backend := &fakeApplyBackend{snapshot: []byte("before"), verifyErr: errors.New("effective config differs")}
	c, j := newCoordinator(t, backend)
	id := "123e4567-e89b-42d3-a456-426614174103"
	if _, err := c.Apply(context.Background(), ApplyRequest{ID: id, DesiredRevision: 3, Config: []byte("desired")}); !errors.Is(err, ErrApplyVerification) {
		t.Fatalf("verification error not returned: %v", err)
	}
	stored, err := j.GetApply(id)
	if err != nil || stored.State != RecoveryRequired {
		t.Fatalf("verification failure not quarantined: %+v %v", stored, err)
	}
}

func TestCoordinatorRejectsConcurrentWriterBeforeBackend(t *testing.T) {
	backend := &fakeApplyBackend{snapshot: []byte("before")}
	c, _ := newCoordinator(t, backend)
	lock, err := AcquireWriterLock(c.StateDir)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	if _, err := c.Apply(context.Background(), ApplyRequest{ID: "123e4567-e89b-42d3-a456-426614174104", DesiredRevision: 4, Config: []byte("desired")}); !errors.Is(err, ErrWriterLocked) {
		t.Fatalf("concurrent writer was not rejected: %v", err)
	}
	if backend.applyCalls != 0 {
		t.Fatalf("backend called despite lock conflict: %d", backend.applyCalls)
	}
}
