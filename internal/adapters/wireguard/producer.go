package wireguard

import (
	"errors"
	"sort"
)

var ErrInvalidShadowBatch = errors.New("invalid WireGuard shadow producer batch")

// ValidateShadowPage verifies the exporter's keyset pagination envelope before
// any event is mapped or persisted. It deliberately does not create or store a
// checkpoint; callers must retain the page's next_after_id only for the
// bounded snapshot identified by until_id.
func ValidateShadowPage(afterID, untilID, nextAfterID uint64, hasMore bool, records []ShadowGenerationAssociation) error {
	if nextAfterID < afterID || nextAfterID > untilID {
		return ErrInvalidShadowBatch
	}
	seen := make(map[uint64]struct{}, len(records))
	var maxID uint64
	for _, record := range records {
		if record.SourceRowID <= afterID || record.SourceRowID > untilID {
			return ErrInvalidShadowBatch
		}
		if _, ok := seen[record.SourceRowID]; ok {
			return ErrInvalidShadowBatch
		}
		seen[record.SourceRowID] = struct{}{}
		if record.SourceRowID > maxID {
			maxID = record.SourceRowID
		}
	}
	if len(records) == 0 {
		if nextAfterID != afterID || hasMore {
			return ErrInvalidShadowBatch
		}
		return nil
	}
	if maxID != nextAfterID || (hasMore && nextAfterID >= untilID) || (!hasMore && len(records) == 0) {
		return ErrInvalidShadowBatch
	}
	return nil
}

// BuildUnifiedShadowBatch maps only immutable forward-only generation
// associations. It never resolves peer-level history or invents lifecycle
// events. Repeated source IDs are accepted only when their complete mapped
// event payloads are identical; conflicting duplicates fail closed.
func BuildUnifiedShadowBatch(nodeUUID string, records []ShadowGenerationAssociation) ([]UnifiedEvent, error) {
	if len(records) == 0 {
		return []UnifiedEvent{}, nil
	}
	out := make([]UnifiedEvent, 0, len(records))
	byEventID := make(map[string]UnifiedEvent, len(records))
	for _, record := range records {
		event, err := ToUnifiedEventFromShadowAssociation(nodeUUID, record)
		if err != nil {
			return nil, err
		}
		if prior, ok := byEventID[event.EventID]; ok {
			if prior != event {
				return nil, ErrInvalidShadowBatch
			}
			continue
		}
		byEventID[event.EventID] = event
		out = append(out, event)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].EventTime != out[j].EventTime {
			return out[i].EventTime < out[j].EventTime
		}
		if out[i].SessionUUID != out[j].SessionUUID {
			return out[i].SessionUUID < out[j].SessionUUID
		}
		return out[i].EventID < out[j].EventID
	})
	return out, nil
}
