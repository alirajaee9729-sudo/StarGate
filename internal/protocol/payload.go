package protocol

import (
	"bytes"
	"encoding/json"
	"errors"
)

// AuthRequest mirrors main.RequestData recovered from authapi DWARF metadata
// and the JSON field-name strings embedded in that binary.
type AuthRequest struct {
	Rule     string `json:"rule"`
	Username string `json:"username"`
	Password string `json:"password"`
}

// ClientData mirrors main.ClientData recovered from status_api DWARF metadata.
// IP, Rule, Br, and Bs use the exact JSON tags recovered from the Go type
// metadata. Br and Bs are int64 fields (confirmed by DWARF).
type ClientData struct {
	ProfileName string `json:"profile_name"`
	Server      string `json:"server"`
	IP          string `json:"ip"`
	Rule        string `json:"rule"`
	Br          int64  `json:"br"`
	Bs          int64  `json:"bs"`
}

// StatusRequest is the outer JSON object decoded by status_api: one or more
// operation-named keys whose values are ClientData objects.
type StatusRequest map[string]ClientData

var ErrInvalidStatusEnvelope = errors.New("invalid status request envelope")

type StatusOperation struct {
	Name string
	Data ClientData
}

func DecodeAuthRequest(data []byte) (AuthRequest, error) {
	var req AuthRequest
	// The deployed auth handler calls json.Decoder.Decode exactly once.
	// Preserve that wire behavior: a valid first JSON value is decoded even
	// when additional bytes follow it in the request body.
	decoder := json.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(&req); err != nil {
		return AuthRequest{}, err
	}
	return req, nil
}

// DecodeStatusRequest mirrors the deployed dispatcher: it decodes an outer
// JSON object and returns every recognized operation found in the map.
// Unknown operation names are ignored by the original dispatch loop. Map
// iteration order is intentionally not promised.
func DecodeStatusRequest(data []byte) ([]StatusOperation, error) {
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(data, &envelope); err != nil {
		return nil, err
	}
	if len(envelope) > 3 {
		return nil, ErrInvalidStatusEnvelope
	}
	operations := make([]StatusOperation, 0, len(envelope))
	for operation, raw := range envelope {
		if _, err := ParseStatusOperation(operation); err != nil {
			continue
		}
		var payload ClientData
		if err := json.Unmarshal(raw, &payload); err != nil {
			return nil, err
		}
		operations = append(operations, StatusOperation{Name: operation, Data: payload})
	}
	return operations, nil
}
