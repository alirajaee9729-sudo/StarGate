package nodeagent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"ovl-rebuilt-api/internal/nodeauth"
	"ovl-rebuilt-api/internal/nodeenrollment"
)

const (
	HealthChallengePath = "/internal/node/health/challenge"
	HealthResponsePath  = "/internal/node/health/response"
	HealthAgentVersion  = "ovl-node-agent/1"
)

type HealthResult struct {
	OK              bool   `json:"ok"`
	NodeUUID        string `json:"node_uuid"`
	ServerUUID      string `json:"server_uuid"`
	ObservationOnly bool   `json:"observation_only"`
}

type healthChallengeRequest struct {
	NodeUUID string `json:"node_uuid"`
}
type healthChallengeEnvelope struct {
	Challenge nodeenrollment.Challenge `json:"challenge"`
}
type healthResponseEnvelope struct {
	Response nodeenrollment.HealthResponse `json:"response"`
}

// CheckHealth completes the short-lived signed challenge without activating
// the node or changing any VPN/accounting state.
func CheckHealth(ctx context.Context, cfg UnifiedConfig, capabilities []string) (HealthResult, error) {
	if err := cfg.Validate(); err != nil {
		return HealthResult{}, err
	}
	if len(capabilities) == 0 || len(capabilities) > 5 {
		return HealthResult{}, errors.New("invalid health capabilities")
	}
	seen := map[string]bool{}
	for _, c := range capabilities {
		if c != strings.ToLower(strings.TrimSpace(c)) || (c != "openvpn" && c != "wireguard" && c != "ocserv" && c != "l2tp" && c != "ikev2") || seen[c] {
			return HealthResult{}, errors.New("invalid health capabilities")
		}
		seen[c] = true
	}
	privateKey, err := LoadPrivateKey(cfg.PrivateKeyFile)
	if err != nil {
		return HealthResult{}, err
	}
	clientCfg := cfg
	client, err := newUnifiedHTTPClient(clientCfg)
	if err != nil {
		return HealthResult{}, err
	}
	base, err := url.Parse(cfg.Endpoint)
	if err != nil {
		return HealthResult{}, err
	}
	base.Path = HealthChallengePath
	base.RawQuery = ""
	base.Fragment = ""
	challengeBody, _ := json.Marshal(healthChallengeRequest{NodeUUID: cfg.NodeUUID})
	challengeReq, err := http.NewRequestWithContext(ctx, http.MethodPost, base.String(), bytes.NewReader(challengeBody))
	if err != nil {
		return HealthResult{}, err
	}
	challengeReq.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(challengeReq)
	if err != nil {
		return HealthResult{}, err
	}
	data, readErr := io.ReadAll(io.LimitReader(resp.Body, 16*1024))
	_ = resp.Body.Close()
	if readErr != nil {
		return HealthResult{}, readErr
	}
	if resp.StatusCode != http.StatusOK {
		return HealthResult{}, fmt.Errorf("OpenGate health challenge returned HTTP %d", resp.StatusCode)
	}
	var envelope healthChallengeEnvelope
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&envelope); err != nil {
		return HealthResult{}, errors.New("invalid health challenge response")
	}
	ch := envelope.Challenge
	if ch.NodeUUID != cfg.NodeUUID || ch.Nonce == "" || ch.ExpiresAt <= time.Now().Unix() || ch.ExpiresAt-ch.IssuedAt > 120 || ch.IssuedAt > time.Now().Add(5*time.Second).Unix() {
		return HealthResult{}, errors.New("health challenge binding or lifetime invalid")
	}
	response := nodeenrollment.HealthResponse{NodeUUID: cfg.NodeUUID, ServerUUID: ch.ServerUUID, Nonce: ch.Nonce, Agent: HealthAgentVersion, Capabilities: capabilities}
	body, err := json.Marshal(response)
	if err != nil {
		return HealthResult{}, err
	}
	timestamp := time.Now().Unix()
	signature, err := nodeauth.Sign(privateKey, cfg.NodeUUID, timestamp, ch.Nonce, body)
	if err != nil {
		return HealthResult{}, err
	}
	wrapped, err := json.Marshal(healthResponseEnvelope{Response: response})
	if err != nil {
		return HealthResult{}, err
	}
	base.Path = HealthResponsePath
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, base.String(), bytes.NewReader(wrapped))
	if err != nil {
		return HealthResult{}, err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-OVL-Node-UUID", cfg.NodeUUID)
	request.Header.Set("X-OVL-Timestamp", strconv.FormatInt(timestamp, 10))
	request.Header.Set("X-OVL-Signature", signature)
	resp, err = client.Do(request)
	if err != nil {
		return HealthResult{}, err
	}
	data, readErr = io.ReadAll(io.LimitReader(resp.Body, 16*1024))
	_ = resp.Body.Close()
	if readErr != nil {
		return HealthResult{}, readErr
	}
	if resp.StatusCode != http.StatusOK {
		return HealthResult{}, fmt.Errorf("OpenGate health response returned HTTP %d", resp.StatusCode)
	}
	var result HealthResult
	if err := json.Unmarshal(data, &result); err != nil {
		return HealthResult{}, errors.New("invalid health acknowledgement")
	}
	if !result.OK || !result.ObservationOnly || result.NodeUUID != cfg.NodeUUID || result.ServerUUID != ch.ServerUUID {
		return HealthResult{}, errors.New("OpenGate health acknowledgement identity mismatch")
	}
	return result, nil
}
