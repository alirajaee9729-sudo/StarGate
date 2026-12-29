package openvpn

import (
	"errors"
	"sort"
	"strings"

	"ovl-rebuilt-api/internal/accounting"
)

var ErrInvalidOpenVPNShadowBatch = errors.New("invalid OpenVPN shadow producer batch")

// BuildStatusObservationBatch maps a single validated status-v3 snapshot to
// forward-only Interim observations. It never synthesizes Start or Stop:
// absence from one snapshot is not proof of disconnect, and Start/Stop require
// durable lifecycle state plus an explicit recovery/freshness policy.
func BuildStatusObservationBatch(nodeUUID, nodeSlug, daemonEpoch string, snapshot StatusSnapshot) ([]UnifiedEvent, error) {
	if snapshot.ServerTime < 1 || len(nodeUUID) == 0 || strings.TrimSpace(nodeSlug) == "" ||
		!validOpenVPNDaemonEpoch(daemonEpoch) {
		return nil, ErrInvalidOpenVPNShadowBatch
	}
	out := make([]UnifiedEvent, 0, len(snapshot.Clients))
	seenSessions := make(map[string]struct{}, len(snapshot.Clients))
	seenEvents := make(map[string]UnifiedEvent, len(snapshot.Clients))
	for _, client := range snapshot.Clients {
		if strings.TrimSpace(client.Username) == "" || len(client.Username) > 128 ||
			client.ConnectedSinceAt < 1 || client.ConnectedSinceAt > snapshot.ServerTime {
			return nil, ErrInvalidOpenVPNShadowBatch
		}
		identity, err := StatusClientIdentity(nodeUUID, daemonEpoch, client)
		if err != nil {
			return nil, ErrInvalidOpenVPNShadowBatch
		}
		if _, exists := seenSessions[identity.SessionUUID]; exists {
			return nil, ErrInvalidOpenVPNShadowBatch
		}
		seenSessions[identity.SessionUUID] = struct{}{}
		sourceEventID, err := StatusClientObservationEventID(identity.ExternalSessionID, "interim", uint64(snapshot.ServerTime), client.BytesReceived, client.BytesSent)
		if err != nil {
			return nil, ErrInvalidOpenVPNShadowBatch
		}
		identity, err = ToUnifiedIdentity(nodeUUID, identity.ExternalSessionID, sourceEventID)
		if err != nil {
			return nil, ErrInvalidOpenVPNShadowBatch
		}
		payload := Payload{
			SessionID: identity.ExternalSessionID, SourceEventID: sourceEventID,
			Username: client.Username, Type: accounting.Interim,
			InputBytes: client.BytesReceived, OutputBytes: client.BytesSent,
			EventTime: snapshot.ServerTime,
		}
		event, err := ToUnifiedEvent(nodeUUID, nodeSlug, payload, identity)
		if err != nil {
			return nil, ErrInvalidOpenVPNShadowBatch
		}
		if prior, exists := seenEvents[event.EventID]; exists {
			if prior != event {
				return nil, ErrInvalidOpenVPNShadowBatch
			}
			continue
		}
		seenEvents[event.EventID] = event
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
