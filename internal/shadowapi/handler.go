package shadowapi

import (
	"bytes"
	"context"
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
	"ovl-rebuilt-api/internal/accounting"
	"ovl-rebuilt-api/internal/nodeauth"
)

const (
	NodeHeader      = "X-OVL-Node-UUID"
	TimestampHeader = "X-OVL-Timestamp"
	NonceHeader     = "X-OVL-Nonce"
	SignatureHeader = "X-OVL-Signature"
	MaxBodyBytes    = 64 * 1024
)

type Node struct {
	Slug        string
	ServerUUID  string
	Status      string
	PublicKey   string
	SourceCIDRs []string
}

type NodeLookup interface {
	LookupNode(context.Context, string) (Node, error)
}

type NonceStore interface {
	Claim(context.Context, string, string, time.Duration) (bool, error)
}

type Ingestor interface {
	IngestShadow(context.Context, string, accounting.Event) (accounting.IngestResult, error)
}

type Handler struct {
	Nodes  NodeLookup
	Nonces NonceStore
	Store  Ingestor
	Now    func() time.Time
}

type SQLNodeLookup struct{ DB *sql.DB }

func (s SQLNodeLookup) LookupNode(ctx context.Context, uuid string) (Node, error) {
	if s.DB == nil {
		return Node{}, errors.New("node lookup database is nil")
	}
	var n Node
	var cidrsJSON []byte
	var serverUUID sql.NullString
	err := s.DB.QueryRowContext(ctx,
		`SELECT slug,status,signing_public_key,source_cidrs_json,server_uuid FROM ovl_nodes WHERE node_uuid=? LIMIT 1`,
		uuid,
	).Scan(&n.Slug, &n.Status, &n.PublicKey, &cidrsJSON, &serverUUID)
	if err != nil {
		return Node{}, err
	}
	if err := json.Unmarshal(cidrsJSON, &n.SourceCIDRs); err != nil {
		return Node{}, err
	}
	if serverUUID.Valid {
		n.ServerUUID = serverUUID.String
	}
	return n, nil
}

type RedisNonceStore struct{ Client *redis.Client }

func (s RedisNonceStore) Claim(ctx context.Context, key, value string, ttl time.Duration) (bool, error) {
	if s.Client == nil {
		return false, errors.New("nonce redis client is nil")
	}
	return s.Client.SetNX(ctx, key, value, ttl).Result()
}

type response struct {
	OK               bool   `json:"ok"`
	Duplicate        bool   `json:"duplicate,omitempty"`
	Stale            bool   `json:"stale,omitempty"`
	DeltaInputBytes  uint64 `json:"delta_input_bytes,omitempty"`
	DeltaOutputBytes uint64 `json:"delta_output_bytes,omitempty"`
}

func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if h.Nodes == nil || h.Nonces == nil || h.Store == nil {
		http.Error(w, "service unavailable", http.StatusServiceUnavailable)
		return
	}
	nodeUUID := r.Header.Get(NodeHeader)
	timestamp, err := strconv.ParseInt(r.Header.Get(TimestampHeader), 10, 64)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	nonce := r.Header.Get(NonceHeader)
	signature := r.Header.Get(SignatureHeader)

	body, err := io.ReadAll(io.LimitReader(r.Body, MaxBodyBytes+1))
	if err != nil || len(body) == 0 || len(body) > MaxBodyBytes {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	node, err := h.Nodes.LookupNode(ctx, nodeUUID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
		} else {
			http.Error(w, "service unavailable", http.StatusServiceUnavailable)
		}
		return
	}
	if node.Status != "active" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	sourceIP, secure := requestSourceIP(r)
	if !secure {
		http.Error(w, "TLS required", http.StatusUpgradeRequired)
		return
	}
	if !sourceAllowed(sourceIP, node.SourceCIDRs) {
		http.Error(w, "source network rejected", http.StatusForbidden)
		return
	}
	publicKey, err := nodeauth.DecodePublicKey(node.PublicKey)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	now := time.Now()
	if h.Now != nil {
		now = h.Now()
	}
	if err := nodeauth.Verify(publicKey, nodeUUID, timestamp, nonce, body, signature, now, nodeauth.DefaultClockSkew); err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var event accounting.Event
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&event); err != nil {
		http.Error(w, "invalid event", http.StatusBadRequest)
		return
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		http.Error(w, "invalid event", http.StatusBadRequest)
		return
	}
	if event.NodeUUID != nodeUUID || event.NodeID != node.Slug {
		http.Error(w, "node identity mismatch", http.StatusForbidden)
		return
	}
	if err := event.Validate(); err != nil {
		http.Error(w, "invalid event", http.StatusBadRequest)
		return
	}
	if event.EventTime > now.Unix()+int64(nodeauth.DefaultClockSkew.Seconds()) {
		http.Error(w, "event timestamp is in the future", http.StatusBadRequest)
		return
	}

	claimed, err := h.Nonces.Claim(ctx, "ovl:accounting:nonce:"+nodeUUID+":"+nonce, "1", 3*nodeauth.DefaultClockSkew)
	if err != nil {
		http.Error(w, "service unavailable", http.StatusServiceUnavailable)
		return
	}
	if !claimed {
		http.Error(w, "replayed request", http.StatusConflict)
		return
	}

	result, err := h.Store.IngestShadow(ctx, nodeUUID, event)
	if err != nil {
		switch {
		case errors.Is(err, accounting.ErrNodeNotActive), errors.Is(err, accounting.ErrNodeIdentity), errors.Is(err, accounting.ErrUserIdentity):
			http.Error(w, "node or user identity rejected", http.StatusForbidden)
		case errors.Is(err, accounting.ErrSessionIdentity), errors.Is(err, accounting.ErrSessionAlreadyStop):
			http.Error(w, "session conflict", http.StatusConflict)
		default:
			http.Error(w, "accounting temporarily unavailable", http.StatusServiceUnavailable)
		}
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response{
		OK: true, Duplicate: result.Duplicate, Stale: result.Stale,
		DeltaInputBytes: result.DeltaInputBytes, DeltaOutputBytes: result.DeltaOutputBytes,
	})
}

// requestSourceIP accepts direct TLS peers, or a TLS-terminating local
// reverse proxy that supplies the two trusted headers below. Forwarded
// identity is never trusted from a non-loopback peer.
func requestSourceIP(r *http.Request) (net.IP, bool) {
	peerHost, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		peerHost = r.RemoteAddr
	}
	peerIP := net.ParseIP(strings.TrimSpace(peerHost))
	if peerIP == nil {
		return nil, false
	}
	if r.TLS != nil {
		return peerIP, true
	}
	if !peerIP.IsLoopback() || !strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		return nil, false
	}
	forwarded := net.ParseIP(strings.TrimSpace(r.Header.Get("X-OVL-Client-IP")))
	if forwarded == nil {
		return nil, false
	}
	return forwarded, true
}

// sourceAllowed requires the peer address to match one of the CIDRs enrolled
// for this node. Plain IP entries are treated as exact /32 or /128 matches.
func sourceAllowed(ip net.IP, cidrs []string) bool {
	if ip == nil || len(cidrs) == 0 {
		return false
	}
	for _, entry := range cidrs {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		if strings.Contains(entry, "/") {
			_, network, err := net.ParseCIDR(entry)
			if err == nil && network.Contains(ip) {
				return true
			}
			continue
		}
		exact := net.ParseIP(entry)
		if exact != nil && exact.Equal(ip) {
			return true
		}
	}
	return false
}
