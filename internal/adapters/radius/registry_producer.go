package radius

import (
	"errors"

	"ovl-rebuilt-api/internal/accounting"
	"ovl-rebuilt-api/internal/nodeagent"
)

var ErrRadiusBindingMismatch = errors.New("RADIUS source binding does not match node identity")

// DecodeAndMapFreeRADIUSExecArgs is the mandatory identity-aware path for
// decoded FreeRADIUS exec input: it resolves the exact protocol/NAS-ID/NAS-IP
// triple, verifies the enrolled node, and scopes the unified session UUID by
// the trusted endpoint UUID. It is pure and performs no I/O or delivery.
func DecodeAndMapFreeRADIUSExecArgs(nodeUUID string, registry *SourceRegistry, protocol accounting.Protocol, args []string) (nodeagent.UnifiedEvent, error) {
	record, nasIdentifier, nasIP, err := DecodeFreeRADIUSExecArgs(protocol, args)
	if err != nil {
		return nodeagent.UnifiedEvent{}, err
	}
	binding, err := registry.Resolve(protocol, nasIdentifier, nasIP)
	if err != nil {
		return nodeagent.UnifiedEvent{}, err
	}
	if binding.NodeUUID != nodeUUID {
		return nodeagent.UnifiedEvent{}, ErrRadiusBindingMismatch
	}
	record.EndpointUUID = binding.EndpointUUID
	return ToUnifiedEvent(nodeUUID, record)
}
