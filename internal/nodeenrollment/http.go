package nodeenrollment

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	redis "github.com/go-redis/redis/v8"
	"ovl-rebuilt-api/internal/nodeauth"
)

const (
	ChallengePath   = "/internal/node/health/challenge"
	ResponsePath    = "/internal/node/health/response"
	challengePrefix = "ovl:node-health:challenge:"
	maxHealthBody   = 8 * 1024
)

type ChallengeStore interface {
	Issue(context.Context, Challenge, time.Duration) (bool, error)
	Consume(context.Context, Challenge) (bool, error)
}

type RedisChallengeStore struct{ Client *redis.Client }

func (s RedisChallengeStore) Issue(ctx context.Context, ch Challenge, ttl time.Duration) (bool, error) {
	if s.Client == nil {
		return false, errors.New("challenge redis client is nil")
	}
	b, err := json.Marshal(ch)
	if err != nil {
		return false, err
	}
	return s.Client.SetNX(ctx, challengePrefix+ch.Nonce, b, ttl).Result()
}

var consumeChallengeScript = redis.NewScript(`
local current = redis.call('GET', KEYS[1])
if not current then return 0 end
if current ~= ARGV[1] then return -1 end
redis.call('DEL', KEYS[1])
return 1
`)

func (s RedisChallengeStore) Consume(ctx context.Context, ch Challenge) (bool, error) {
	if s.Client == nil {
		return false, errors.New("challenge redis client is nil")
	}
	b, err := json.Marshal(ch)
	if err != nil {
		return false, err
	}
	n, err := consumeChallengeScript.Run(ctx, s.Client, []string{challengePrefix + ch.Nonce}, string(b)).Int()
	if err != nil {
		return false, err
	}
	return n == 1, nil
}

type HealthNode struct {
	UUID, ServerUUID, Status, ServerStatus, PublicKey string
	SourceCIDRs                                       []string
	Capabilities                                      []string
}
type HealthNodeLookup interface {
	LookupHealthNode(context.Context, string) (HealthNode, error)
}
type SQLHealthNodeLookup struct{ DB *sql.DB }

func (s SQLHealthNodeLookup) LookupHealthNode(ctx context.Context, id string) (HealthNode, error) {
	if s.DB == nil {
		return HealthNode{}, errors.New("health node database is nil")
	}
	var n HealthNode
	var sources, capabilities []byte
	err := s.DB.QueryRowContext(ctx, `SELECT n.node_uuid,n.server_uuid,n.status,n.signing_public_key,n.source_cidrs_json,n.capabilities_json,s.status FROM ovl_nodes n JOIN ovl_server_registry s ON s.server_uuid=n.server_uuid WHERE n.node_uuid=? LIMIT 1`, id).Scan(&n.UUID, &n.ServerUUID, &n.Status, &n.PublicKey, &sources, &capabilities, &n.ServerStatus)
	if err != nil {
		return HealthNode{}, err
	}
	if err := json.Unmarshal(sources, &n.SourceCIDRs); err != nil {
		return HealthNode{}, err
	}
	if err := json.Unmarshal(capabilities, &n.Capabilities); err != nil {
		return HealthNode{}, err
	}
	return n, nil
}

type HealthHandler struct {
	Nodes HealthNodeLookup
	Store ChallengeStore
	Now   func() time.Time
}
type challengeRequest struct {
	NodeUUID string `json:"node_uuid"`
}
type challengeResponse struct {
	Challenge Challenge `json:"challenge"`
}
type signedHealthRequest struct {
	Response HealthResponse `json:"response"`
}
type healthOK struct {
	OK              bool   `json:"ok"`
	NodeUUID        string `json:"node_uuid"`
	ServerUUID      string `json:"server_uuid"`
	ObservationOnly bool   `json:"observation_only"`
}

func (h HealthHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if h.Nodes == nil || h.Store == nil {
		http.Error(w, "service unavailable", http.StatusServiceUnavailable)
		return
	}
	now := time.Now()
	if h.Now != nil {
		now = h.Now()
	}
	if r.URL.Path == ChallengePath {
		h.issue(w, r, now)
		return
	}
	if r.URL.Path == ResponsePath {
		h.verify(w, r, now)
		return
	}
	http.NotFound(w, r)
}

func (h HealthHandler) issue(w http.ResponseWriter, r *http.Request, now time.Time) {
	var req challengeRequest
	if err := decodeHealthBody(w, r, &req); err != nil || !uuidPattern.MatchString(req.NodeUUID) {
		http.Error(w, "invalid challenge request", http.StatusBadRequest)
		return
	}
	node, err := h.Nodes.LookupHealthNode(r.Context(), req.NodeUUID)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if node.Status != "pending" || node.ServerStatus != "active" || !healthSourceAllowed(r, node.SourceCIDRs) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	ch, err := NewChallenge(node.UUID, node.ServerUUID, now, DefaultChallengeTTL)
	if err != nil {
		http.Error(w, "service unavailable", http.StatusServiceUnavailable)
		return
	}
	ok, err := h.Store.Issue(r.Context(), ch, DefaultChallengeTTL)
	if err != nil || !ok {
		http.Error(w, "challenge unavailable", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(challengeResponse{Challenge: ch})
}

func (h HealthHandler) verify(w http.ResponseWriter, r *http.Request, now time.Time) {
	var req signedHealthRequest
	if err := decodeHealthBody(w, r, &req); err != nil {
		http.Error(w, "invalid health response", http.StatusBadRequest)
		return
	}
	response := req.Response
	timestamp, err := strconv.ParseInt(r.Header.Get("X-OVL-Timestamp"), 10, 64)
	if err != nil || r.Header.Get("X-OVL-Node-UUID") != response.NodeUUID {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	node, err := h.Nodes.LookupHealthNode(r.Context(), response.NodeUUID)
	if err != nil || node.Status != "pending" || node.ServerStatus != "active" || node.ServerUUID != response.ServerUUID || !healthSourceAllowed(r, node.SourceCIDRs) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	pub, err := nodeauth.DecodePublicKey(node.PublicKey)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	ch := Challenge{NodeUUID: response.NodeUUID, ServerUUID: response.ServerUUID, Nonce: response.Nonce}
	// The issued challenge is read from Redis only by nonce; Consume below is
	// the atomic compare-and-delete that makes a valid challenge one-use.
	stored, ok, err := h.loadChallenge(r.Context(), ch.Nonce)
	if err != nil || !ok || stored.NodeUUID != ch.NodeUUID || stored.ServerUUID != ch.ServerUUID {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	body, err := json.Marshal(response)
	if err != nil {
		http.Error(w, "invalid health response", http.StatusBadRequest)
		return
	}
	if err := nodeauth.Verify(ed25519.PublicKey(pub), response.NodeUUID, timestamp, response.Nonce, body, r.Header.Get("X-OVL-Signature"), now, nodeauth.DefaultClockSkew); err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if _, err := VerifyHealthResponse(stored, response, pub, timestamp, r.Header.Get("X-OVL-Signature"), now); err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	consumed, err := h.Store.Consume(r.Context(), stored)
	if err != nil {
		http.Error(w, "service unavailable", http.StatusServiceUnavailable)
		return
	}
	if !consumed {
		http.Error(w, "challenge already consumed", http.StatusConflict)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(healthOK{OK: true, NodeUUID: node.UUID, ServerUUID: node.ServerUUID, ObservationOnly: true})
}

// loadChallenge is deliberately a separate optional capability so challenge
// stores cannot accidentally implement non-atomic consume semantics.
func (h HealthHandler) loadChallenge(ctx context.Context, nonce string) (Challenge, bool, error) {
	reader, ok := h.Store.(interface {
		Load(context.Context, string) (Challenge, bool, error)
	})
	if !ok {
		return Challenge{}, false, errors.New("challenge store does not support load")
	}
	return reader.Load(ctx, nonce)
}

func (s RedisChallengeStore) Load(ctx context.Context, nonce string) (Challenge, bool, error) {
	if s.Client == nil {
		return Challenge{}, false, errors.New("challenge redis client is nil")
	}
	b, err := s.Client.Get(ctx, challengePrefix+nonce).Bytes()
	if err == redis.Nil {
		return Challenge{}, false, nil
	}
	if err != nil {
		return Challenge{}, false, err
	}
	var ch Challenge
	if err := json.Unmarshal(b, &ch); err != nil {
		return Challenge{}, false, err
	}
	return ch, true, nil
}

func decodeHealthBody(w http.ResponseWriter, r *http.Request, dst any) error {
	defer r.Body.Close()
	b, err := io.ReadAll(io.LimitReader(r.Body, maxHealthBody+1))
	if err != nil || len(b) == 0 || len(b) > maxHealthBody {
		return errors.New("invalid body")
	}
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if dec.Decode(new(any)) != io.EOF {
		return errors.New("trailing body")
	}
	return nil
}
func healthSourceAllowed(r *http.Request, cidrs []string) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	peer := net.ParseIP(strings.TrimSpace(host))
	if peer != nil && r.TLS == nil && peer.IsLoopback() && strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		peer = net.ParseIP(strings.TrimSpace(r.Header.Get("X-OVL-Client-IP")))
	}
	if peer == nil {
		return false
	}
	for _, raw := range cidrs {
		_, n, e := net.ParseCIDR(raw)
		if e == nil && n.Contains(peer) {
			return true
		}
	}
	return false
}

func healthCapabilitiesAllowed(got, allowed []string) bool {
	set := make(map[string]struct{}, len(allowed))
	for _, c := range allowed {
		set[c] = struct{}{}
	}
	if len(got) == 0 {
		return false
	}
	for _, c := range got {
		if _, ok := set[c]; !ok {
			return false
		}
	}
	return true
}
