package epoch

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
)

var ErrApplyVerification = errors.New("WireGuard apply verification failed")

// ApplyBackend is the only boundary allowed to observe or mutate kernel state.
// Production implementations must provide a fresh canonical snapshot and
// verify the effective kernel configuration against the requested config.
// This package intentionally ships no live-kernel implementation.
type ApplyBackend interface {
	Snapshot(context.Context) ([]byte, error)
	Apply(context.Context, []byte) error
	Verify(context.Context, []byte) error
}

type ApplyRequest struct {
	ID                 string
	DesiredRevision    uint64
	Config             []byte
	PreviousConfigHash string
}

type ApplyResult struct {
	Transaction ApplyTransaction
	BeforeHash  string
	AfterHash   string
}

type ApplyCoordinator struct {
	Journal  *Journal
	StateDir string
	Backend  ApplyBackend
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// Apply serializes the complete snapshot -> journal -> backend -> verify ->
// commit sequence under one process-wide writer lock. Any backend-side failure
// after APPLYING is durable is classified as RECOVERY_REQUIRED, never FAILED,
// because a partial kernel mutation cannot safely be ruled out.
func (c *ApplyCoordinator) Apply(ctx context.Context, req ApplyRequest) (ApplyResult, error) {
	var result ApplyResult
	if c == nil || c.Journal == nil || c.StateDir == "" || c.Backend == nil || len(req.Config) == 0 {
		return result, ErrInvalidJournal
	}
	lock, err := AcquireWriterLock(c.StateDir)
	if err != nil {
		return result, err
	}
	defer lock.Close()
	if err := ctx.Err(); err != nil {
		return result, err
	}

	before, err := c.Backend.Snapshot(ctx)
	if err != nil {
		return result, fmt.Errorf("read pre-apply snapshot: %w", err)
	}
	if len(before) == 0 {
		return result, errors.New("empty pre-apply snapshot")
	}
	tx := ApplyTransaction{
		ID: req.ID, DesiredRevision: req.DesiredRevision,
		TargetConfigHash: sha256Hex(req.Config), PreviousConfigHash: req.PreviousConfigHash,
		BeforeSnapshotHash: sha256Hex(before),
	}
	if err := c.Journal.BeginApply(tx); err != nil {
		return result, err
	}
	result.Transaction, result.BeforeHash = tx, tx.BeforeSnapshotHash
	if err := c.Journal.TransitionApply(tx.ID, Applying, ""); err != nil {
		return result, err
	}

	if err := c.Backend.Apply(ctx, append([]byte(nil), req.Config...)); err != nil {
		_ = c.Journal.TransitionApply(tx.ID, RecoveryRequired, "backend_apply_error")
		return result, fmt.Errorf("kernel apply requires reconciliation: %w", err)
	}
	if err := c.Journal.TransitionApply(tx.ID, Verifying, ""); err != nil {
		_ = c.Journal.TransitionApply(tx.ID, RecoveryRequired, "journal_verify_transition_error")
		return result, err
	}
	if err := c.Backend.Verify(ctx, append([]byte(nil), req.Config...)); err != nil {
		_ = c.Journal.TransitionApply(tx.ID, RecoveryRequired, "backend_verification_failed")
		return result, fmt.Errorf("%w: %v", ErrApplyVerification, err)
	}
	after, err := c.Backend.Snapshot(ctx)
	if err != nil || len(after) == 0 {
		_ = c.Journal.TransitionApply(tx.ID, RecoveryRequired, "post_apply_snapshot_unavailable")
		if err != nil {
			return result, fmt.Errorf("post-apply snapshot requires reconciliation: %w", err)
		}
		return result, errors.New("post-apply snapshot is empty; reconciliation required")
	}
	result.AfterHash = sha256Hex(after)
	if err := c.Journal.CommitVerifiedApply(tx.ID, result.AfterHash); err != nil {
		_ = c.Journal.TransitionApply(tx.ID, RecoveryRequired, "journal_commit_failed")
		return result, err
	}
	result.Transaction.State = Committed
	result.Transaction.AfterSnapshotHash = result.AfterHash
	return result, nil
}
