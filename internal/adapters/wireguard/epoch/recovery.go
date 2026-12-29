package epoch

import (
	"context"
	"errors"
)

var ErrConfigProofUnavailable = errors.New("trusted applied-config proof is unavailable")

// AppliedConfigProof must independently prove which desired configuration is
// represented by the current effective kernel state. It must not merely echo
// the journal's target hash. No implementation is provided by this package.
type AppliedConfigProof interface {
	ProveAppliedConfigHash(context.Context, ApplyTransaction, []byte) (string, error)
}

// ReconcileFromBackend obtains a fresh canonical kernel snapshot and delegates
// config identity proof to a separately trusted verifier. Kernel state alone
// cannot establish the hash of the original requested config bytes.
func ReconcileFromBackend(ctx context.Context, journal *Journal, id string, backend ApplyBackend, proof AppliedConfigProof) (RecoveryResult, error) {
	var empty RecoveryResult
	if journal == nil || backend == nil || id == "" {
		return empty, ErrInvalidJournal
	}
	if err := ctx.Err(); err != nil {
		return empty, err
	}
	tx, err := journal.GetApply(id)
	if err != nil {
		return empty, err
	}
	snapshot, err := backend.Snapshot(ctx)
	if err != nil || len(snapshot) == 0 {
		result, reconcileErr := journal.ReconcileApply(id, "", "", false)
		if reconcileErr != nil {
			return result, reconcileErr
		}
		if err != nil {
			return result, err
		}
		return result, errors.New("empty observed kernel snapshot")
	}
	configHash := ""
	if tx.State == AppliedVerified {
		if proof == nil {
			result, reconcileErr := journal.ReconcileApply(id, sha256Hex(snapshot), "", true)
			if reconcileErr != nil {
				return result, reconcileErr
			}
			return result, ErrConfigProofUnavailable
		}
		configHash, err = proof.ProveAppliedConfigHash(ctx, tx, append([]byte(nil), snapshot...))
		if err != nil {
			result, reconcileErr := journal.ReconcileApply(id, sha256Hex(snapshot), "", true)
			if reconcileErr != nil {
				return result, reconcileErr
			}
			return result, err
		}
	}
	return journal.ReconcileApply(id, sha256Hex(snapshot), configHash, true)
}
