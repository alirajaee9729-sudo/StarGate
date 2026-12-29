package radius

import (
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"ovl-rebuilt-api/internal/accounting"
)

var ErrInvalidUnifiedRadiusIdentity = errors.New("invalid unified RADIUS session identity")

// UnifiedIdentity contains deterministic identifiers for one RADIUS
// accounting observation. Acct-Session-Id is scoped by node and protocol;
// EventID is stable across delivery retries of the same source observation.
type UnifiedIdentity struct {
	SessionUUID       string
	EndpointUUID      string
	EventID           string
	ExternalSessionID string
	Protocol          accounting.Protocol
}

// ToUnifiedIdentity derives RFC 4122 UUIDv5 identifiers from trusted node,
// optional registry endpoint, protocol and stable RADIUS attributes. The
// registry-bound entrypoint always supplies EndpointUUID. It never uses packet
// arrival time.
// EventTime must be the source Event-Timestamp and remain unchanged on retry.
func ToUnifiedIdentity(nodeUUID string, r Record) (UnifiedIdentity, error) {
	if _, err := ToEvent(nodeUUID, "radius-node", r); err != nil {
		return UnifiedIdentity{}, ErrInvalidUnifiedRadiusIdentity
	}
	if strings.TrimSpace(r.SessionID) == "" || len(r.SessionID) > 128 || r.EventTime < 1 {
		return UnifiedIdentity{}, ErrInvalidUnifiedRadiusIdentity
	}

	namespace, err := parseUUID(nodeUUID)
	if err != nil {
		return UnifiedIdentity{}, ErrInvalidUnifiedRadiusIdentity
	}
	endpointUUID := strings.ToLower(strings.TrimSpace(r.EndpointUUID))
	if endpointUUID != "" && !validCanonicalUUID(endpointUUID) {
		return UnifiedIdentity{}, ErrInvalidUnifiedRadiusIdentity
	}
	sessionName := "ovl-radius-session\x00" + endpointUUID + "\x00" + string(r.Protocol) + "\x00" + r.SessionID
	sessionUUID := uuidV5(namespace, sessionName)

	eventIdentity := strings.TrimSpace(r.SourceEventID)
	if eventIdentity == "" {
		eventIdentity = fmt.Sprintf("%s\x00%s\x00%s\x00%d\x00%d\x00%d\x00%s",
			string(r.Protocol), r.SessionID, strings.TrimSpace(r.Username), r.EventTime,
			uint64(r.InputGigawords)<<32|uint64(r.InputOctets),
			uint64(r.OutputGigawords)<<32|uint64(r.OutputOctets), radiusEventType(r.Status))
	}
	eventUUID := uuidV5(namespace, "ovl-radius-event\x00"+endpointUUID+"\x00"+string(r.Protocol)+"\x00"+r.SessionID+"\x00"+eventIdentity)
	return UnifiedIdentity{
		SessionUUID:       sessionUUID,
		EndpointUUID:      endpointUUID,
		EventID:           eventUUID,
		ExternalSessionID: r.SessionID,
		Protocol:          r.Protocol,
	}, nil
}

func radiusEventType(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "start":
		return "start"
	case "interim-update", "interimupdate":
		return "interim"
	case "stop":
		return "stop"
	default:
		return "invalid"
	}
}

func parseUUID(value string) ([16]byte, error) {
	var out [16]byte
	compact := strings.ReplaceAll(strings.TrimSpace(value), "-", "")
	if len(compact) != 32 {
		return out, ErrInvalidUnifiedRadiusIdentity
	}
	decoded, err := hex.DecodeString(compact)
	if err != nil || len(decoded) != len(out) {
		return out, ErrInvalidUnifiedRadiusIdentity
	}
	copy(out[:], decoded)
	return out, nil
}

func uuidV5(namespace [16]byte, name string) string {
	input := make([]byte, 0, len(namespace)+len(name))
	input = append(input, namespace[:]...)
	input = append(input, name...)
	sum := sha1.Sum(input)
	var id [16]byte
	copy(id[:], sum[:16])
	id[6] = (id[6] & 0x0f) | 0x50
	id[8] = (id[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		id[0:4], id[4:6], id[6:8], id[8:10], id[10:16])
}
