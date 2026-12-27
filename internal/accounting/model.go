package accounting

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

type Protocol string

const (
	OpenVPN   Protocol = "openvpn"
	WireGuard Protocol = "wireguard"
	Cisco     Protocol = "ocserv"
	L2TP      Protocol = "l2tp"
	IKEv2     Protocol = "ikev2"
)

type EventType string

const (
	Start   EventType = "Start"
	Interim EventType = "Interim-Update"
	Stop    EventType = "Stop"
)

var (
	slugPattern     = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,29}$`)
	uuidPattern     = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[1-8][0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$`)
	ErrInvalidEvent = errors.New("invalid accounting event")
)

type Event struct {
	NodeUUID      string    `json:"node_uuid"`
	NodeID        string    `json:"node_id"`
	Protocol      Protocol  `json:"protocol"`
	SessionID     string    `json:"session_id"`
	SourceEventID string    `json:"source_event_id,omitempty"`
	Username      string    `json:"username"`
	UserID        int64     `json:"user_id,omitempty"`
	Type          EventType `json:"type"`
	InputBytes    uint64    `json:"input_bytes"`
	OutputBytes   uint64    `json:"output_bytes"`
	EventTime     int64     `json:"event_time"`
}

func (e Event) Validate() error {
	if !uuidPattern.MatchString(e.NodeUUID) || !slugPattern.MatchString(e.NodeID) ||
		!e.Protocol.Valid() || strings.TrimSpace(e.SessionID) == "" || len(e.SessionID) > 128 ||
		strings.TrimSpace(e.Username) == "" || len(e.Username) > 128 || e.UserID < 0 ||
		!e.Type.Valid() || e.EventTime < 1 || len(e.SourceEventID) > 128 {
		return ErrInvalidEvent
	}
	return nil
}
func (p Protocol) Valid() bool {
	switch p {
	case OpenVPN, WireGuard, Cisco, L2TP, IKEv2:
		return true
	}
	return false
}
func (t EventType) Valid() bool { return t == Start || t == Interim || t == Stop }
func SessionKey(nodeUUID string, protocol Protocol, externalID string) (string, error) {
	if !uuidPattern.MatchString(nodeUUID) || !protocol.Valid() || strings.TrimSpace(externalID) == "" || len(externalID) > 128 {
		return "", ErrInvalidEvent
	}
	sum := sha256.Sum256([]byte(strings.ToLower(nodeUUID) + "|" + string(protocol) + "|" + externalID))
	return fmt.Sprintf("%s:%s", protocol, hex.EncodeToString(sum[:])), nil
}
func EventKey(e Event) (string, error) {
	if err := e.Validate(); err != nil {
		return "", err
	}
	session, _ := SessionKey(e.NodeUUID, e.Protocol, e.SessionID)
	identity := e.SourceEventID
	if identity == "" {
		identity = fmt.Sprintf("%s|%d|%d|%d|%d", e.Type, e.EventTime, e.InputBytes, e.OutputBytes, e.UserID)
	}
	sum := sha256.Sum256([]byte(session + "|" + identity))
	return hex.EncodeToString(sum[:]), nil
}
func CounterDelta(previous, current uint64) uint64 {
	if current >= previous {
		return current - previous
	}
	return current
}
func DecimalMB(bytes uint64) float64 { return float64(bytes) / 1_000_000.0 }
