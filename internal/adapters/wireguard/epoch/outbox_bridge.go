package epoch

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"sort"

	"ovl-rebuilt-api/internal/nodeagent"
)

var ErrInvalidOutboxEvent = errors.New("invalid WireGuard epoch outbox event")

// DecodeOutboxEvent verifies the journal's payload digest and binds its event
// and epoch identifiers to the immutable unified event before it can enter the
// node-agent spool. Payloads are never reconstructed or assigned new IDs.
func DecodeOutboxEvent(record OutboxRecord) (nodeagent.UnifiedEvent, error) {
	var event nodeagent.UnifiedEvent
	if record.State != "pending" || !uuidRE.MatchString(record.EventID) || !uuidRE.MatchString(record.EpochUUID) || len(record.Payload) == 0 || !hashRE.MatchString(record.PayloadSHA256) {
		return event, ErrInvalidOutboxEvent
	}
	sum := sha256.Sum256(record.Payload)
	if hex.EncodeToString(sum[:]) != record.PayloadSHA256 {
		return event, ErrInvalidOutboxEvent
	}
	decoder := json.NewDecoder(bytes.NewReader(record.Payload))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&event); err != nil {
		return nodeagent.UnifiedEvent{}, ErrInvalidOutboxEvent
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return nodeagent.UnifiedEvent{}, ErrInvalidOutboxEvent
	}
	if event.Validate() != nil || event.EventID != record.EventID || event.SessionUUID != record.EpochUUID || event.Protocol != "wireguard" {
		return nodeagent.UnifiedEvent{}, ErrInvalidOutboxEvent
	}
	return event, nil
}

// TransferOutboxToSpool is local-only: it does not contact OpenGate. It first
// fsyncs each event into the existing durable node-agent spool, then acknowledges
// the SQLite outbox row. A crash between those steps is safe because Enqueue is
// idempotent for identical event IDs and payloads.
func TransferOutboxToSpool(ctx context.Context, journal *Journal, spool *nodeagent.UnifiedSpool, limit int) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if journal == nil || spool == nil || limit < 1 || limit > 1000 {
		return 0, ErrInvalidJournal
	}
	// Read a bounded window first, then validate and order the complete window
	// before applying the caller's transfer limit. This prevents a one-record
	// transfer from selecting an Interim ahead of its Start merely because
	// SQLite's created_at/event_id order is unrelated to session chronology.
	records, err := journal.PendingOutbox(1000)
	if err != nil {
		return 0, err
	}
	type queued struct {
		record OutboxRecord
		event  nodeagent.UnifiedEvent
	}
	ordered := make([]queued, 0, len(records))
	for _, record := range records {
		event, err := DecodeOutboxEvent(record)
		if err != nil {
			return 0, err
		}
		ordered = append(ordered, queued{record: record, event: event})
	}
	rank := func(kind string) int {
		switch kind {
		case "start":
			return 0
		case "interim":
			return 1
		case "heartbeat":
			return 2
		case "stop":
			return 3
		default:
			return 4
		}
	}
	sort.SliceStable(ordered, func(i, k int) bool {
		a, b := ordered[i].event, ordered[k].event
		if a.SessionUUID != b.SessionUUID {
			return a.SessionUUID < b.SessionUUID
		}
		if a.EventTime != b.EventTime {
			return a.EventTime < b.EventTime
		}
		if rank(a.Type) != rank(b.Type) {
			return rank(a.Type) < rank(b.Type)
		}
		if a.InputBytes != b.InputBytes {
			return a.InputBytes < b.InputBytes
		}
		if a.OutputBytes != b.OutputBytes {
			return a.OutputBytes < b.OutputBytes
		}
		return a.EventID < b.EventID
	})
	// Validate each epoch's ordered subsequence. Sorting is not permission to
	// repair impossible chronology or decreasing cumulative counters.
	type sequenceState struct {
		lastTime        int64
		lastIn, lastOut uint64
		seen            bool
		stopped         bool
	}
	states := make(map[string]sequenceState)
	for _, item := range ordered {
		e := item.event
		st := states[e.SessionUUID]
		if st.stopped || (st.seen && e.EventTime < st.lastTime) ||
			(st.seen && (e.InputBytes < st.lastIn || e.OutputBytes < st.lastOut)) ||
			(e.Type == "start" && st.seen) {
			return 0, ErrInvalidOutboxEvent
		}
		if e.Type == "stop" {
			st.stopped = true
		}
		st.lastTime, st.lastIn, st.lastOut, st.seen = e.EventTime, e.InputBytes, e.OutputBytes, true
		states[e.SessionUUID] = st
	}
	if len(ordered) > limit {
		ordered = ordered[:limit]
	}
	transferred := 0
	for _, item := range ordered {
		if err := ctx.Err(); err != nil {
			return transferred, err
		}
		if err := spool.Enqueue(item.event); err != nil {
			return transferred, err
		}
		if err := journal.AckOutbox(item.record.EventID); err != nil {
			return transferred, err
		}
		transferred++
	}
	return transferred, nil
}
