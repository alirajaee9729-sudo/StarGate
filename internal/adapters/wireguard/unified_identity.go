package wireguard

import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"ovl-rebuilt-api/internal/accounting"
)

var ErrInvalidUnifiedWireGuardIdentity = errors.New("invalid unified WireGuard session identity")

var persistedSessionKeyPattern = regexp.MustCompile(`^wireguard:[A-Za-z0-9._-]{1,48}:[a-fA-F0-9]{64}$`)
var stableSourceEventPattern = regexp.MustCompile(`^[a-fA-F0-9]{64}$`)
var wireGuardPublicKeyPattern = regexp.MustCompile(`^[A-Za-z0-9+/]{43}=$`)
var wireGuardServerPattern = regexp.MustCompile(`^[A-Za-z0-9._-]{1,48}$`)

type UnifiedIdentity struct {
	SessionUUID       string
	EventID           string
	ExternalSessionID string
	SourceEventID     string
}

type UnifiedEvent struct {
	EventID           string `json:"event_id"`
	SessionUUID       string `json:"session_uuid"`
	Protocol          string `json:"protocol"`
	ExternalSessionID string `json:"external_session_id"`
	Username          string `json:"username"`
	Type              string `json:"type"`
	EventTime         int64  `json:"event_time"`
	InputBytes        uint64 `json:"input_bytes"`
	OutputBytes       uint64 `json:"output_bytes"`
}

// LegacyAccountingRecord is the read-only projection required by the future
// WireGuard producer. SessionKey MUST come from the matching generation row
// in ovl_vpn_sessions; EventKey comes from ovl_vpn_accounting_events. The
// legacy accounting table's own session_key is a peer-level accounting key,
// not the generation-specific session identity, and must not be used here.
type LegacyAccountingRecord struct {
	SessionKey       string
	EventKey         string
	Username         string
	EventType        string
	InputTotalBytes  uint64
	OutputTotalBytes uint64
	EventTime        int64
}

// ShadowGenerationAssociation is a row from
// ovl_wireguard_shadow_generation_events. Unlike the legacy accounting row,
// it already carries the exact generation-specific session key and a
// generation-scoped source event ID captured inside the legacy transaction.
type ShadowGenerationAssociation struct {
	SourceRowID          uint64 `json:"source_row_id"`
	GenerationSessionKey string `json:"generation_session_key"`
	SourceEventID        string `json:"source_event_id"`
	Username             string `json:"username"`
	EventType            string `json:"event_type"`
	InputTotalBytes      uint64 `json:"input_total_bytes"`
	OutputTotalBytes     uint64 `json:"output_total_bytes"`
	EventTime            int64  `json:"event_time"`
}

// ToUnifiedEventFromShadowAssociation maps only the forward-only association
// captured at accounting time. It does not resolve or infer a generation.
func ToUnifiedEventFromShadowAssociation(nodeUUID string, record ShadowGenerationAssociation) (UnifiedEvent, error) {
	if record.EventType != "Interim-Update" {
		return UnifiedEvent{}, ErrInvalidUnifiedWireGuardIdentity
	}
	return ToUnifiedEventFromLegacyRecord(nodeUUID, LegacyAccountingRecord{
		SessionKey:       record.GenerationSessionKey,
		EventKey:         record.SourceEventID,
		Username:         record.Username,
		EventType:        record.EventType,
		InputTotalBytes:  record.InputTotalBytes,
		OutputTotalBytes: record.OutputTotalBytes,
		EventTime:        record.EventTime,
	})
}

// LegacyAccountingSourceEvent is the read-only projection of one row from
// ovl_vpn_accounting_events. Its SessionKey is peer-scoped, not generation-
// scoped. A producer must resolve it against history before mapping.
type LegacyAccountingSourceEvent struct {
	PeerAccountingKey string
	UserID            uint64
	Server            string
	EventKey          string
	Username          string
	EventType         string
	InputTotalBytes   uint64
	OutputTotalBytes  uint64
	EventTime         int64
}

// LegacySessionCandidate is a row from ovl_vpn_sessions joined to the peer
// identity. The public key is the value stored in external_session_id.
type LegacySessionCandidate struct {
	SessionKey string
	UserID     uint64
	Server     string
	PublicKey  string
	StartedAt  int64
	LastUpdate int64
}

var ErrWireGuardGenerationUnmatched = errors.New("WireGuard accounting event has no matching session generation")
var ErrWireGuardGenerationAmbiguous = errors.New("WireGuard accounting event matches multiple session generations")

// ResolveLegacySessionGeneration binds a peer-scoped accounting row to one
// and only one persisted generation row. It validates the legacy peer key,
// user/server/public-key relation and event-time interval. Zero or multiple
// matches fail closed; callers must quarantine rather than guess.
func ResolveLegacySessionGeneration(event LegacyAccountingSourceEvent, candidates []LegacySessionCandidate) (LegacyAccountingRecord, error) {
	if event.UserID == 0 || !wireGuardServerPattern.MatchString(event.Server) ||
		!stableSourceEventPattern.MatchString(event.EventKey) || event.EventTime < 1 ||
		strings.TrimSpace(event.Username) == "" || len(event.Username) > 128 ||
		event.EventType != "Interim-Update" {
		return LegacyAccountingRecord{}, ErrInvalidUnifiedWireGuardIdentity
	}

	var matched *LegacySessionCandidate
	for i := range candidates {
		c := &candidates[i]
		if c.UserID != event.UserID || c.Server != event.Server || c.StartedAt < 1 ||
			c.LastUpdate < c.StartedAt || event.EventTime < c.StartedAt || event.EventTime > c.LastUpdate {
			continue
		}
		if !wireGuardPublicKeyPattern.MatchString(c.PublicKey) {
			continue
		}
		decodedPublicKey, decodeErr := base64.StdEncoding.DecodeString(c.PublicKey)
		if decodeErr != nil || len(decodedPublicKey) != 32 {
			continue
		}
		sum := sha256.Sum256([]byte(c.PublicKey))
		peerKey := "wireguard:" + c.Server + ":" + hex.EncodeToString(sum[:])
		if event.PeerAccountingKey != peerKey || !persistedSessionKeyPattern.MatchString(c.SessionKey) ||
			!strings.HasPrefix(c.SessionKey, "wireguard:"+c.Server+":") {
			continue
		}
		if matched != nil {
			return LegacyAccountingRecord{}, ErrWireGuardGenerationAmbiguous
		}
		matched = c
	}
	if matched == nil {
		return LegacyAccountingRecord{}, ErrWireGuardGenerationUnmatched
	}
	return LegacyAccountingRecord{
		SessionKey: matched.SessionKey, EventKey: event.EventKey,
		Username: event.Username, EventType: event.EventType,
		InputTotalBytes: event.InputTotalBytes, OutputTotalBytes: event.OutputTotalBytes,
		EventTime: event.EventTime,
	}, nil
}

// ToUnifiedEventFromLegacyRecord converts one joined legacy accounting row
// into a cumulative unified shadow event. It deliberately accepts only the
// existing Interim-Update rows; it does not invent Start/Stop lifecycle events.
func ToUnifiedEventFromLegacyRecord(nodeUUID string, record LegacyAccountingRecord) (UnifiedEvent, error) {
	if record.EventType != "Interim-Update" {
		return UnifiedEvent{}, ErrInvalidUnifiedWireGuardIdentity
	}
	identity, err := ToUnifiedIdentity(nodeUUID, record.SessionKey, record.EventKey)
	if err != nil {
		return UnifiedEvent{}, err
	}
	payload := Payload{
		SessionID: record.SessionKey, SourceEventID: record.EventKey,
		Username: record.Username, Type: accounting.Interim,
		RXBytes: record.InputTotalBytes, TXBytes: record.OutputTotalBytes,
		EventTime: record.EventTime,
	}
	return ToUnifiedEvent(nodeUUID, "wireguard-shadow", payload, identity)
}

// ToUnifiedIdentity accepts the immutable session_key string already persisted
// by the legacy WireGuard poller for one continuous online period. The current
// format is opaque text such as "wireguard:ger1:<sha256>" (not a bare 64-char
// hex digest). It also requires a stable source event key from the existing
// accounting ledger. Neither identity is derived from a peer key, handshake
// timestamp, poll arrival time, username, or counters.
func ToUnifiedIdentity(nodeUUID, persistedSessionKey, sourceEventID string) (UnifiedIdentity, error) {
	namespace, err := parseNodeUUID(nodeUUID)
	if err != nil || !persistedSessionKeyPattern.MatchString(persistedSessionKey) ||
		strings.TrimSpace(persistedSessionKey) != persistedSessionKey ||
		!stableSourceEventPattern.MatchString(sourceEventID) || strings.TrimSpace(sourceEventID) != sourceEventID {
		return UnifiedIdentity{}, ErrInvalidUnifiedWireGuardIdentity
	}

	// Preserve the exact persisted key. It is an opaque legacy identifier;
	// changing case or stripping its prefix could merge distinct generations.
	sessionUUID := uuidV5(namespace, "ovl-wireguard-session\x00"+persistedSessionKey)
	eventUUID := uuidV5(namespace, "ovl-wireguard-event\x00"+persistedSessionKey+"\x00"+sourceEventID)
	return UnifiedIdentity{
		SessionUUID:       sessionUUID,
		EventID:           eventUUID,
		ExternalSessionID: persistedSessionKey,
		SourceEventID:     sourceEventID,
	}, nil
}

// ToUnifiedEvent converts a cumulative snapshot only when its identity has
// already been established by the durable WireGuard session/event records.
func ToUnifiedEvent(nodeUUID, nodeSlug string, p Payload, identity UnifiedIdentity) (UnifiedEvent, error) {
	if identity.SessionUUID == "" || identity.EventID == "" || identity.ExternalSessionID != p.SessionID {
		return UnifiedEvent{}, ErrInvalidUnifiedWireGuardIdentity
	}
	if _, err := ToEvent(nodeUUID, nodeSlug, p); err != nil {
		return UnifiedEvent{}, err
	}
	if strings.TrimSpace(p.SourceEventID) == "" || p.SourceEventID != identity.SourceEventID {
		return UnifiedEvent{}, ErrInvalidUnifiedWireGuardIdentity
	}
	var eventType string
	switch p.Type {
	case accounting.Start:
		eventType = "start"
	case accounting.Interim:
		eventType = "interim"
	case accounting.Stop:
		eventType = "stop"
	default:
		return UnifiedEvent{}, ErrInvalidUnifiedWireGuardIdentity
	}
	return UnifiedEvent{
		EventID: identity.EventID, SessionUUID: identity.SessionUUID,
		Protocol: string(accounting.WireGuard), ExternalSessionID: identity.ExternalSessionID,
		Username: p.Username, Type: eventType, EventTime: p.EventTime,
		InputBytes: p.RXBytes, OutputBytes: p.TXBytes,
	}, nil
}

func parseNodeUUID(value string) ([16]byte, error) {
	var out [16]byte
	compact := strings.ReplaceAll(strings.TrimSpace(value), "-", "")
	if len(compact) != 32 {
		return out, ErrInvalidUnifiedWireGuardIdentity
	}
	decoded, err := hex.DecodeString(compact)
	if err != nil || len(decoded) != len(out) {
		return out, ErrInvalidUnifiedWireGuardIdentity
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
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", id[0:4], id[4:6], id[6:8], id[8:10], id[10:16])
}
