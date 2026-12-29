package radius

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"

	"ovl-rebuilt-api/internal/accounting"
)

var ErrInvalidSourceRegistry = errors.New("invalid RADIUS source identity registry")
var ErrUnknownSource = errors.New("RADIUS source is not registered and active")

type SourceBinding struct {
	EndpointUUID  string              `json:"endpoint_uuid"`
	Protocol      accounting.Protocol `json:"protocol"`
	NASIdentifier string              `json:"nas_identifier"`
	NASIP         string              `json:"nas_ip"`
	NodeUUID      string              `json:"node_uuid"`
	ServerUUID    string              `json:"server_uuid"`
	Enabled       bool                `json:"enabled"`
}

type SourceRegistry struct {
	bindings map[string]SourceBinding
}

// LoadSourceRegistry parses a strict, operator-managed snapshot of the
// canonical OpenGate identity registry. Unknown fields, duplicate protocol/NAS
// keys, invalid UUIDs and inactive bindings fail closed.
func LoadSourceRegistry(data []byte) (*SourceRegistry, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var rawBindings []json.RawMessage
	if err := decoder.Decode(&rawBindings); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidSourceRegistry, err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return nil, ErrInvalidSourceRegistry
	}
	if len(rawBindings) == 0 || len(rawBindings) > 256 {
		return nil, ErrInvalidSourceRegistry
	}
	bindings := make([]SourceBinding, len(rawBindings))
	for i, raw := range rawBindings {
		if err := DecodeStrictSourceObject(raw, &bindings[i]); err != nil {
			return nil, ErrInvalidSourceRegistry
		}
	}
	registry := &SourceRegistry{bindings: make(map[string]SourceBinding, len(bindings))}
	endpointIDs := make(map[string]struct{}, len(bindings))
	serverNodes := make(map[string]string, len(bindings))
	for _, binding := range bindings {
		if binding.NASIdentifier != strings.TrimSpace(binding.NASIdentifier) {
			return nil, ErrInvalidSourceRegistry
		}
		binding.Protocol = accounting.Protocol(strings.ToLower(strings.TrimSpace(string(binding.Protocol))))
		if !validSourceProtocol(binding.Protocol) || binding.NASIdentifier == "" || len(binding.NASIdentifier) > 128 || !validCanonicalUUID(binding.EndpointUUID) || !validCanonicalUUID(binding.NodeUUID) || !validCanonicalUUID(binding.ServerUUID) || !validNASIP(binding.NASIP) {
			return nil, ErrInvalidSourceRegistry
		}
		if _, exists := endpointIDs[binding.EndpointUUID]; exists {
			return nil, fmt.Errorf("%w: duplicate endpoint UUID", ErrInvalidSourceRegistry)
		}
		endpointIDs[binding.EndpointUUID] = struct{}{}
		if node, exists := serverNodes[binding.ServerUUID]; exists && node != binding.NodeUUID {
			return nil, fmt.Errorf("%w: server UUID maps to multiple node UUIDs", ErrInvalidSourceRegistry)
		}
		serverNodes[binding.ServerUUID] = binding.NodeUUID
		key := sourceKey(binding.Protocol, binding.NASIdentifier, binding.NASIP)
		if _, exists := registry.bindings[key]; exists {
			return nil, fmt.Errorf("%w: duplicate protocol/NAS binding", ErrInvalidSourceRegistry)
		}
		registry.bindings[key] = binding
	}
	return registry, nil
}

func (r *SourceRegistry) Resolve(protocol accounting.Protocol, nasIdentifier, nasIP string) (SourceBinding, error) {
	if r == nil {
		return SourceBinding{}, ErrUnknownSource
	}
	protocol = accounting.Protocol(strings.ToLower(strings.TrimSpace(string(protocol))))
	binding, ok := r.bindings[sourceKey(protocol, nasIdentifier, nasIP)]
	if !ok || !binding.Enabled {
		return SourceBinding{}, ErrUnknownSource
	}
	return binding, nil
}

func sourceKey(protocol accounting.Protocol, nas, ip string) string {
	return string(protocol) + "\x00" + nas + "\x00" + ip
}

func validNASIP(value string) bool {
	return net.ParseIP(value) != nil
}

func validSourceProtocol(protocol accounting.Protocol) bool {
	return protocol == accounting.Cisco || protocol == accounting.L2TP || protocol == accounting.IKEv2
}

func validCanonicalUUID(value string) bool {
	if len(value) != 36 || strings.ToLower(value) != value {
		return false
	}
	for i, c := range value {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if c != '-' {
				return false
			}
			continue
		}
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}
