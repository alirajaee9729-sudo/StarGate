package nodeenrollment

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"ovl-rebuilt-api/internal/nodeauth"
)

const (
	DefaultChallengeTTL = 60 * time.Second
	MaxChallengeTTL     = 2 * time.Minute
)

var (
	ErrInvalidChallenge = errors.New("invalid node health challenge")
	ErrChallengeExpired = errors.New("node health challenge expired")
)

// Challenge is server-issued and must be retained by the control plane until
// it is claimed. A successful signature alone is not replay protection.
type Challenge struct {
	NodeUUID   string `json:"node_uuid"`
	ServerUUID string `json:"server_uuid"`
	Nonce      string `json:"nonce"`
	IssuedAt   int64  `json:"issued_at"`
	ExpiresAt  int64  `json:"expires_at"`
}

// HealthResponse is serialized once and those exact bytes are signed by the
// Node Agent. Keep fields explicit and avoid maps to preserve canonical order.
type HealthResponse struct {
	NodeUUID     string   `json:"node_uuid"`
	ServerUUID   string   `json:"server_uuid"`
	Nonce        string   `json:"nonce"`
	Agent        string   `json:"agent"`
	Capabilities []string `json:"capabilities"`
}

// NewChallenge creates a short-lived, node- and server-bound nonce.
func NewChallenge(nodeUUID, serverUUID string, now time.Time, ttl time.Duration) (Challenge, error) {
	if !uuidPattern.MatchString(nodeUUID) || !uuidPattern.MatchString(serverUUID) {
		return Challenge{}, ErrInvalidChallenge
	}
	if ttl <= 0 {
		ttl = DefaultChallengeTTL
	}
	if ttl > MaxChallengeTTL {
		return Challenge{}, ErrInvalidChallenge
	}
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return Challenge{}, err
	}
	return Challenge{NodeUUID: strings.ToLower(nodeUUID), ServerUUID: strings.ToLower(serverUUID), Nonce: base64.RawURLEncoding.EncodeToString(raw), IssuedAt: now.Unix(), ExpiresAt: now.Add(ttl).Unix()}, nil
}

// VerifyHealthResponse validates the exact challenge binding, short lifetime,
// canonical JSON body and Ed25519 signature. The caller MUST atomically claim
// challenge.Nonce in Redis/SQL (SET NX) before accepting the health result.
func VerifyHealthResponse(ch Challenge, response HealthResponse, publicKey ed25519.PublicKey, timestamp int64, signature string, now time.Time) ([]byte, error) {
	if !uuidPattern.MatchString(ch.NodeUUID) || !uuidPattern.MatchString(ch.ServerUUID) ||
		!uuidPattern.MatchString(response.NodeUUID) || !uuidPattern.MatchString(response.ServerUUID) ||
		ch.Nonce == "" || len(ch.Nonce) < 32 || ch.IssuedAt < 1 || ch.ExpiresAt <= ch.IssuedAt ||
		time.Duration(ch.ExpiresAt-ch.IssuedAt)*time.Second > MaxChallengeTTL {
		return nil, ErrInvalidChallenge
	}
	if now.Unix() < ch.IssuedAt || now.Unix() > ch.ExpiresAt {
		return nil, ErrChallengeExpired
	}
	if !strings.EqualFold(response.NodeUUID, ch.NodeUUID) || !strings.EqualFold(response.ServerUUID, ch.ServerUUID) || response.Nonce != ch.Nonce {
		return nil, ErrInvalidChallenge
	}
	if strings.TrimSpace(response.Agent) == "" || len(response.Agent) > 64 || len(response.Capabilities) == 0 || len(response.Capabilities) > len(allowedCapabilities) {
		return nil, ErrInvalidChallenge
	}
	seen := make(map[string]struct{}, len(response.Capabilities))
	for _, capability := range response.Capabilities {
		if capability != strings.ToLower(strings.TrimSpace(capability)) {
			return nil, ErrInvalidChallenge
		}
		if _, ok := allowedCapabilities[capability]; !ok {
			return nil, ErrInvalidChallenge
		}
		if _, duplicate := seen[capability]; duplicate {
			return nil, ErrInvalidChallenge
		}
		seen[capability] = struct{}{}
	}
	body, err := json.Marshal(response)
	if err != nil {
		return nil, ErrInvalidChallenge
	}
	if err := nodeauth.Verify(publicKey, ch.NodeUUID, timestamp, ch.Nonce, body, signature, now, nodeauth.DefaultClockSkew); err != nil {
		return nil, err
	}
	return body, nil
}
