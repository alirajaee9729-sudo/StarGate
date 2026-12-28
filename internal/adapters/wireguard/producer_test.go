package wireguard

import (
	"errors"
	"testing"
)

func TestBuildUnifiedShadowBatchOrdersAndDeduplicates(t *testing.T) {
	first := ShadowGenerationAssociation{GenerationSessionKey: persistedWGSession, SourceEventID: stableWGEvent,
		Username: "alice", EventType: "Interim-Update", InputTotalBytes: 10, OutputTotalBytes: 20, EventTime: 300}
	second := first
	second.SourceEventID = "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"
	second.EventTime = 200
	batch, err := BuildUnifiedShadowBatch(unifiedTestNode, []ShadowGenerationAssociation{first, second, first})
	if err != nil {
		t.Fatal(err)
	}
	if len(batch) != 2 || batch[0].EventTime != 200 || batch[1].EventTime != 300 {
		t.Fatalf("unexpected batch ordering/deduplication: %+v", batch)
	}
}

func TestBuildUnifiedShadowBatchRejectsConflictingDuplicate(t *testing.T) {
	first := ShadowGenerationAssociation{GenerationSessionKey: persistedWGSession, SourceEventID: stableWGEvent,
		Username: "alice", EventType: "Interim-Update", InputTotalBytes: 10, OutputTotalBytes: 20, EventTime: 300}
	conflict := first
	conflict.InputTotalBytes++
	if _, err := BuildUnifiedShadowBatch(unifiedTestNode, []ShadowGenerationAssociation{first, conflict}); !errors.Is(err, ErrInvalidShadowBatch) {
		t.Fatalf("conflicting duplicate was not rejected: %v", err)
	}
}

func TestBuildUnifiedShadowBatchRejectsNonInterimLifecycle(t *testing.T) {
	record := ShadowGenerationAssociation{GenerationSessionKey: persistedWGSession, SourceEventID: stableWGEvent,
		Username: "alice", EventType: "Start", EventTime: 300}
	if _, err := BuildUnifiedShadowBatch(unifiedTestNode, []ShadowGenerationAssociation{record}); err == nil {
		t.Fatal("producer accepted an unobserved lifecycle event")
	}
}

func TestValidateShadowPageAcceptsOrderedAndSparsePages(t *testing.T) {
	records := []ShadowGenerationAssociation{{SourceRowID: 2}, {SourceRowID: 7}, {SourceRowID: 9}}
	if err := ValidateShadowPage(0, 20, 9, true, records); err != nil {
		t.Fatalf("valid sparse page rejected: %v", err)
	}
	if err := ValidateShadowPage(9, 20, 9, false, nil); err != nil {
		t.Fatalf("valid empty terminal page rejected: %v", err)
	}
}

func TestValidateShadowPageRejectsCursorAndRowInconsistency(t *testing.T) {
	base := []ShadowGenerationAssociation{{SourceRowID: 3}, {SourceRowID: 8}}
	cases := []struct {
		after, until, next uint64
		more               bool
		rows               []ShadowGenerationAssociation
	}{
		{0, 10, 7, true, base}, // next cursor does not equal max source row
		{0, 10, 8, true, []ShadowGenerationAssociation{{SourceRowID: 3}, {SourceRowID: 3}}},
		{8, 10, 9, false, []ShadowGenerationAssociation{{SourceRowID: 8}}},
		{0, 10, 10, true, base},
		{0, 10, 0, true, nil},
	}
	for i, tc := range cases {
		if err := ValidateShadowPage(tc.after, tc.until, tc.next, tc.more, tc.rows); err == nil {
			t.Fatalf("invalid pagination case %d accepted", i)
		}
	}
}
