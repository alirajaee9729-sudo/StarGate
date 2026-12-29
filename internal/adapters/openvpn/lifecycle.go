package openvpn

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sort"
	"strings"

	"ovl-rebuilt-api/internal/accounting"
)

var (
	ErrInvalidOpenVPNLifecycleCheckpoint = errors.New("invalid OpenVPN lifecycle checkpoint")
	ErrOpenVPNLifecycleEpochChanged      = errors.New("OpenVPN daemon epoch changed; explicit recovery required")
	ErrOpenVPNLifecycleTimeRegression    = errors.New("OpenVPN lifecycle snapshot time regressed")
	ErrOpenVPNLifecycleCounterRegression = errors.New("OpenVPN lifecycle byte counters regressed")
)

// LifecycleSession is the durable state required to safely infer Start/Stop
// from status snapshots. Persist the whole checkpoint atomically with any
// events emitted from it; this package deliberately provides no storage.
type LifecycleSession struct {
	SessionUUID       string `json:"session_uuid"`
	ExternalSessionID string `json:"external_session_id"`
	Username          string `json:"username"`
	LastSeenAt        int64  `json:"last_seen_at"`
	InputBytes        uint64 `json:"input_bytes"`
	OutputBytes       uint64 `json:"output_bytes"`
	MissedSnapshots   uint32 `json:"missed_snapshots"`
}

type LifecycleCheckpoint struct {
	NodeUUID       string                      `json:"node_uuid"`
	DaemonEpoch    string                      `json:"daemon_epoch"`
	LastSnapshotAt int64                       `json:"last_snapshot_at"`
	SnapshotDigest string                      `json:"snapshot_digest"`
	Sessions       map[string]LifecycleSession `json:"sessions"`
}

type LifecyclePolicy struct {
	MissedSnapshotsBeforeStop uint32
	MaxSnapshotGapSeconds     int64
}

// BuildLifecycleBatch is a deterministic, side-effect-free state transition.
// A first sighting emits Start; later sightings emit Interim. Stop is emitted
// only after the configured number of complete snapshots omit a session and
// the last observation is within the bounded gap. Stop time/counters are the
// last actual observation, never an inferred disconnect timestamp or counter.
// Daemon epoch changes fail closed and require explicit recovery/reconciliation.
func BuildLifecycleBatch(nodeUUID, nodeSlug, daemonEpoch string, snapshot StatusSnapshot, previous LifecycleCheckpoint, policy LifecyclePolicy) ([]UnifiedEvent, LifecycleCheckpoint, error) {
	if strings.TrimSpace(nodeUUID) == "" || strings.TrimSpace(nodeSlug) == "" || !validOpenVPNDaemonEpoch(daemonEpoch) ||
		snapshot.ServerTime < 1 || policy.MissedSnapshotsBeforeStop < 1 || policy.MissedSnapshotsBeforeStop > 10 ||
		policy.MaxSnapshotGapSeconds < 1 || policy.MaxSnapshotGapSeconds > 3600 {
		return nil, LifecycleCheckpoint{}, ErrInvalidOpenVPNLifecycleCheckpoint
	}
	digest, err := lifecycleSnapshotDigest(snapshot)
	if err != nil {
		return nil, LifecycleCheckpoint{}, ErrInvalidOpenVPNLifecycleCheckpoint
	}
	if previous.DaemonEpoch != "" {
		if previous.NodeUUID != nodeUUID || previous.DaemonEpoch != daemonEpoch {
			return nil, LifecycleCheckpoint{}, ErrOpenVPNLifecycleEpochChanged
		}
		if previous.LastSnapshotAt == snapshot.ServerTime && previous.SnapshotDigest == digest && previous.SnapshotDigest != "" {
			return nil, previous, nil // exact retry after checkpoint commit
		}
		if previous.LastSnapshotAt < 1 || snapshot.ServerTime <= previous.LastSnapshotAt || previous.Sessions == nil {
			return nil, LifecycleCheckpoint{}, ErrOpenVPNLifecycleTimeRegression
		}
	}
	if previous.Sessions == nil {
		previous.Sessions = make(map[string]LifecycleSession)
	}
	next := LifecycleCheckpoint{NodeUUID: nodeUUID, DaemonEpoch: daemonEpoch, LastSnapshotAt: snapshot.ServerTime, SnapshotDigest: digest, Sessions: make(map[string]LifecycleSession, len(previous.Sessions)+len(snapshot.Clients))}
	for key, session := range previous.Sessions {
		if key == "" || key != session.SessionUUID || session.ExternalSessionID == "" || session.Username == "" || session.LastSeenAt < 1 {
			return nil, LifecycleCheckpoint{}, ErrInvalidOpenVPNLifecycleCheckpoint
		}
		next.Sessions[key] = session
	}
	seen := make(map[string]struct{}, len(snapshot.Clients))
	events := make([]UnifiedEvent, 0, len(snapshot.Clients)+len(previous.Sessions))
	for _, client := range snapshot.Clients {
		identity, err := StatusClientIdentity(nodeUUID, daemonEpoch, client)
		if err != nil || strings.TrimSpace(client.Username) == "" || client.ConnectedSinceAt < 1 || client.ConnectedSinceAt > snapshot.ServerTime {
			return nil, LifecycleCheckpoint{}, ErrInvalidOpenVPNLifecycleCheckpoint
		}
		if _, ok := seen[identity.SessionUUID]; ok {
			return nil, LifecycleCheckpoint{}, ErrInvalidOpenVPNLifecycleCheckpoint
		}
		seen[identity.SessionUUID] = struct{}{}
		prior, exists := next.Sessions[identity.SessionUUID]
		kind := "start"
		if exists {
			if prior.ExternalSessionID != identity.ExternalSessionID || prior.Username != client.Username || snapshot.ServerTime-prior.LastSeenAt > policy.MaxSnapshotGapSeconds {
				return nil, LifecycleCheckpoint{}, ErrInvalidOpenVPNLifecycleCheckpoint
			}
			if client.BytesReceived < prior.InputBytes || client.BytesSent < prior.OutputBytes {
				return nil, LifecycleCheckpoint{}, ErrOpenVPNLifecycleCounterRegression
			}
			kind = "interim"
		}
		var eventID string
		if kind == "interim" {
			eventID, err = StatusClientObservationEventID(identity.ExternalSessionID, kind, uint64(snapshot.ServerTime), client.BytesReceived, client.BytesSent)
		} else {
			eventID, err = StatusClientEventID(identity.ExternalSessionID, kind, client.BytesReceived, client.BytesSent)
		}
		if err != nil {
			return nil, LifecycleCheckpoint{}, err
		}
		fullIdentity, err := ToUnifiedIdentity(nodeUUID, identity.ExternalSessionID, eventID)
		if err != nil {
			return nil, LifecycleCheckpoint{}, err
		}
		eventTime := snapshot.ServerTime
		if kind == "start" {
			eventTime = client.ConnectedSinceAt
		}
		event, err := ToUnifiedEvent(nodeUUID, nodeSlug, Payload{SessionID: identity.ExternalSessionID, SourceEventID: eventID, Username: client.Username, Type: map[string]accounting.EventType{"start": accounting.Start, "interim": accounting.Interim}[kind], InputBytes: client.BytesReceived, OutputBytes: client.BytesSent, EventTime: eventTime}, fullIdentity)
		if err != nil {
			return nil, LifecycleCheckpoint{}, err
		}
		events = append(events, event)
		next.Sessions[identity.SessionUUID] = LifecycleSession{SessionUUID: identity.SessionUUID, ExternalSessionID: identity.ExternalSessionID, Username: client.Username, LastSeenAt: snapshot.ServerTime, InputBytes: client.BytesReceived, OutputBytes: client.BytesSent}
	}
	for key, session := range previous.Sessions {
		if _, present := seen[key]; present {
			continue
		}
		if snapshot.ServerTime-session.LastSeenAt > policy.MaxSnapshotGapSeconds {
			return nil, LifecycleCheckpoint{}, ErrInvalidOpenVPNLifecycleCheckpoint
		}
		session.MissedSnapshots++
		if session.MissedSnapshots >= policy.MissedSnapshotsBeforeStop {
			eventID, err := StatusClientEventID(session.ExternalSessionID, "stop", session.InputBytes, session.OutputBytes)
			if err != nil {
				return nil, LifecycleCheckpoint{}, err
			}
			identity, err := ToUnifiedIdentity(nodeUUID, session.ExternalSessionID, eventID)
			if err != nil {
				return nil, LifecycleCheckpoint{}, err
			}
			event, err := ToUnifiedEvent(nodeUUID, nodeSlug, Payload{SessionID: session.ExternalSessionID, SourceEventID: eventID, Username: session.Username, Type: accounting.Stop, InputBytes: session.InputBytes, OutputBytes: session.OutputBytes, EventTime: session.LastSeenAt}, identity)
			if err != nil {
				return nil, LifecycleCheckpoint{}, err
			}
			events = append(events, event)
			delete(next.Sessions, key)
			continue
		}
		next.Sessions[key] = session
	}
	sort.Slice(events, func(i, j int) bool {
		if events[i].EventTime != events[j].EventTime {
			return events[i].EventTime < events[j].EventTime
		}
		if events[i].SessionUUID != events[j].SessionUUID {
			return events[i].SessionUUID < events[j].SessionUUID
		}
		return events[i].Type < events[j].Type
	})
	return events, next, nil
}

// lifecycleSnapshotDigest canonicalizes client order so a retry of the same
// complete status snapshot remains idempotent even if row ordering changes.
func lifecycleSnapshotDigest(snapshot StatusSnapshot) (string, error) {
	canonical := StatusSnapshot{ServerTime: snapshot.ServerTime, Clients: append([]StatusClient(nil), snapshot.Clients...)}
	sort.Slice(canonical.Clients, func(i, j int) bool {
		a, b := canonical.Clients[i], canonical.Clients[j]
		if a.ClientID != b.ClientID {
			return a.ClientID < b.ClientID
		}
		if a.PeerID != b.PeerID {
			return a.PeerID < b.PeerID
		}
		return a.ConnectedSinceAt < b.ConnectedSinceAt
	})
	payload, err := json.Marshal(canonical)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:]), nil
}
