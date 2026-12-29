package radius

import (
	"errors"
	"strings"

	"ovl-rebuilt-api/internal/accounting"
	"ovl-rebuilt-api/internal/nodeagent"
)

var ErrInvalidUnifiedRadiusEvent = errors.New("invalid unified RADIUS observation")

// ToUnifiedEvent converts one already-decoded RADIUS accounting observation
// into an observation-only node event. It performs no I/O, quota decision,
// lifecycle inference, or delivery. EventTime must be the source
// Event-Timestamp; packet arrival time is never substituted.
func ToUnifiedEvent(nodeUUID string, record Record) (nodeagent.UnifiedEvent, error) {
	identity, err := ToUnifiedIdentity(nodeUUID, record)
	if err != nil {
		return nodeagent.UnifiedEvent{}, ErrInvalidUnifiedRadiusEvent
	}

	var eventType string
	switch strings.ToLower(strings.TrimSpace(record.Status)) {
	case "start":
		eventType = "start"
	case "interim-update", "interimupdate":
		eventType = "interim"
	case "stop":
		eventType = "stop"
	default:
		return nodeagent.UnifiedEvent{}, ErrInvalidUnifiedRadiusEvent
	}

	protocol := string(record.Protocol)
	if record.Protocol != accounting.Cisco && record.Protocol != accounting.L2TP && record.Protocol != accounting.IKEv2 {
		return nodeagent.UnifiedEvent{}, ErrInvalidUnifiedRadiusEvent
	}
	event := nodeagent.UnifiedEvent{
		EventID: identity.EventID, SessionUUID: identity.SessionUUID,
		Protocol: protocol, ExternalSessionID: identity.ExternalSessionID,
		Username: record.Username, Type: eventType, EventTime: record.EventTime,
		InputBytes:  (uint64(record.InputGigawords) << 32) | uint64(record.InputOctets),
		OutputBytes: (uint64(record.OutputGigawords) << 32) | uint64(record.OutputOctets),
	}
	if err := event.Validate(); err != nil {
		return nodeagent.UnifiedEvent{}, ErrInvalidUnifiedRadiusEvent
	}
	return event, nil
}
