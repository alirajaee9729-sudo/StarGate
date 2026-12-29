package unifiedsession

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

var (
	uuidRE                   = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[1-8][0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$`)
	digestRE                 = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)
	ErrInvalidRequest        = errors.New("invalid unified-session request")
	ErrCapacityReached       = errors.New("unified session capacity reached")
	ErrReservationClosed     = errors.New("reservation is closed; use a new session UUID")
	ErrNodeNotActive         = errors.New("unified-session node is not active and mapped")
	ErrSessionIdentity       = errors.New("unified-session identity mismatch")
	ErrSessionStopped        = errors.New("unified session is already stopped")
	ErrSessionAlreadyStarted = errors.New("unified session already has a Start event")
	ErrEventKeyConflict      = errors.New("event key was reused with different event content")
	ErrReservationMissing    = errors.New("a valid pending capacity reservation is required before Start")
)

type Protocol string

const (
	OpenVPN   Protocol = "openvpn"
	WireGuard Protocol = "wireguard"
	OCserv    Protocol = "ocserv"
	L2TP      Protocol = "l2tp"
	IKEv2     Protocol = "ikev2"
)

func (p Protocol) Valid() bool {
	return p == OpenVPN || p == WireGuard || p == OCserv || p == L2TP || p == IKEv2
}

type EventType string

const (
	Start     EventType = "start"
	Interim   EventType = "interim"
	Heartbeat EventType = "heartbeat"
	Stop      EventType = "stop"
	Reconcile EventType = "reconcile"
)

func (t EventType) Valid() bool {
	return t == Start || t == Interim || t == Heartbeat || t == Stop || t == Reconcile
}

type ReservationRequest struct {
	ReservationUUID string
	SessionUUID     string
	UserID          uint64
	SessionLimit    uint32
	TTL             time.Duration
	Now             time.Time
}
type ReservationResult struct {
	Allowed             bool
	Reason              string
	ActiveSessions      uint32
	PendingReservations uint32
	SessionLimit        uint32
	LeaseExpiresAt      int64
}

type Event struct {
	NodeUUID          string
	EventKey          string
	SessionUUID       string
	Protocol          Protocol
	ExternalSessionID string
	UserID            uint64
	Username          string
	ServerUUID        string // optional assertion; when set it must match the node mapping
	Type              EventType
	EventTime         int64
	ReceivedAt        int64
	LeaseTTL          time.Duration
	InputBytes        uint64
	OutputBytes       uint64
	PayloadSHA256     string
}
type EventResult struct {
	Duplicate        bool
	Stale            bool
	State            string
	DeltaInputBytes  uint64
	DeltaOutputBytes uint64
}

func validUUID(v string) bool   { return uuidRE.MatchString(v) }
func validDigest(v string) bool { return digestRE.MatchString(v) }
func SessionKey(nodeUUID string, protocol Protocol, externalID string) (string, error) {
	if !validUUID(nodeUUID) || !protocol.Valid() || strings.TrimSpace(externalID) == "" || len(externalID) > 128 {
		return "", ErrInvalidRequest
	}
	sum := sha256.Sum256([]byte(strings.ToLower(nodeUUID) + "|" + string(protocol) + "|" + externalID))
	return hex.EncodeToString(sum[:]), nil
}

// SessionKeyForIdentity includes the immutable Session UUID so that two
// independently scoped endpoints may legitimately reuse an external
// Acct-Session-Id without colliding on the shadow table's unique session_key.
func SessionKeyForIdentity(nodeUUID string, protocol Protocol, externalID, sessionUUID string) (string, error) {
	if !validUUID(sessionUUID) {
		return "", ErrInvalidRequest
	}
	base, err := SessionKey(nodeUUID, protocol, externalID)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(base + "|" + strings.ToLower(sessionUUID)))
	return hex.EncodeToString(sum[:]), nil
}

func (r ReservationRequest) Validate() error {
	if !validUUID(r.ReservationUUID) || !validUUID(r.SessionUUID) || r.UserID == 0 || r.SessionLimit == 0 || r.TTL <= 0 || r.TTL > 24*time.Hour {
		return ErrInvalidRequest
	}
	return nil
}
func (e Event) Validate() error {
	if !validUUID(e.NodeUUID) || !validUUID(e.SessionUUID) || !e.Protocol.Valid() || !e.Type.Valid() || e.UserID == 0 || strings.TrimSpace(e.Username) == "" || len(e.Username) > 128 || strings.TrimSpace(e.ExternalSessionID) == "" || len(e.ExternalSessionID) > 128 || e.EventTime <= 0 || e.ReceivedAt <= 0 || e.LeaseTTL < 0 || e.LeaseTTL > 24*time.Hour || !validDigest(e.EventKey) || !validDigest(e.PayloadSHA256) || (e.ServerUUID != "" && !validUUID(e.ServerUUID)) {
		return fmt.Errorf("%w: event fields", ErrInvalidRequest)
	}
	if e.Type == Start && e.LeaseTTL <= 0 {
		return fmt.Errorf("%w: start requires a positive lease", ErrInvalidRequest)
	}
	return nil
}
func CounterDelta(previous, current uint64) uint64 {
	if current >= previous {
		return current - previous
	}
	return current
}
