package shadowapi

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"ovl-rebuilt-api/internal/accounting"
	"ovl-rebuilt-api/internal/nodeauth"
)

type fakeNodes struct {
	node Node
	err  error
}

func (f fakeNodes) LookupNode(context.Context, string) (Node, error) { return f.node, f.err }

type fakeNonces struct{ used map[string]bool }

func (f *fakeNonces) Claim(_ context.Context, key, _ string, _ time.Duration) (bool, error) {
	if f.used == nil {
		f.used = map[string]bool{}
	}
	if f.used[key] {
		return false, nil
	}
	f.used[key] = true
	return true, nil
}

type fakeIngestor struct{ calls int }

func (f *fakeIngestor) IngestShadow(_ context.Context, _ string, _ accounting.Event) (accounting.IngestResult, error) {
	f.calls++
	return accounting.IngestResult{DeltaInputBytes: 12, DeltaOutputBytes: 34}, nil
}

func signedRequest(t *testing.T, priv ed25519.PrivateKey, nodeUUID string, now time.Time, nonce string, event accounting.Event) *http.Request {
	t.Helper()
	body, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	sig, err := nodeauth.Sign(priv, nodeUUID, now.Unix(), nonce, body)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/internal/accounting/shadow", bytes.NewReader(body))
	req.RemoteAddr = "127.0.0.1:1234"
	req.Header.Set("X-OVL-Client-IP", "192.0.2.10")
	req.Header.Set("X-Forwarded-Proto", "https")
	req.Header.Set(NodeHeader, nodeUUID)
	req.Header.Set(TimestampHeader, strconv.FormatInt(now.Unix(), 10))
	req.Header.Set(NonceHeader, nonce)
	req.Header.Set(SignatureHeader, sig)
	return req
}

func TestShadowHandlerAcceptsSignedEventAndRejectsReplay(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1800000000, 0)
	nodeUUID := "123e4567-e89b-42d3-a456-426614174000"
	node := Node{Slug: "node-eu-01", Status: "active", PublicKey: base64.StdEncoding.EncodeToString(pub), SourceCIDRs: []string{"192.0.2.10/32"}}
	nonces := &fakeNonces{}
	store := &fakeIngestor{}
	h := Handler{Nodes: fakeNodes{node: node}, Nonces: nonces, Store: store, Now: func() time.Time { return now }}
	event := accounting.Event{NodeUUID: nodeUUID, NodeID: node.Slug, Protocol: accounting.OpenVPN,
		SessionID: "s-123", Username: "test", UserID: 10, Type: accounting.Start, InputBytes: 100, OutputBytes: 200, EventTime: now.Unix()}
	nonce := "nonce_0123456789abcdef"
	req := signedRequest(t, priv, nodeUUID, now, nonce, event)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("valid event status=%d body=%s", rec.Code, rec.Body.String())
	}
	if store.calls != 1 {
		t.Fatalf("expected one ingest call, got %d", store.calls)
	}

	replay := signedRequest(t, priv, nodeUUID, now, nonce, event)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, replay)
	if rec.Code != http.StatusConflict {
		t.Fatalf("replay status=%d, want 409", rec.Code)
	}
	if store.calls != 1 {
		t.Fatalf("replayed request reached store; calls=%d", store.calls)
	}
}

func TestShadowHandlerRejectsInvalidSignature(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1800000000, 0)
	nodeUUID := "123e4567-e89b-42d3-a456-426614174000"
	node := Node{Slug: "node-eu-01", Status: "active", PublicKey: base64.StdEncoding.EncodeToString(pub), SourceCIDRs: []string{"192.0.2.10/32"}}
	nonces := &fakeNonces{}
	store := &fakeIngestor{}
	h := Handler{Nodes: fakeNodes{node: node}, Nonces: nonces, Store: store, Now: func() time.Time { return now }}
	event := accounting.Event{NodeUUID: nodeUUID, NodeID: node.Slug, Protocol: accounting.WireGuard,
		SessionID: "s-456", Username: "test", UserID: 10, Type: accounting.Interim, EventTime: now.Unix()}
	req := signedRequest(t, priv, nodeUUID, now, "nonce_abcdef0123456789", event)
	req.Header.Set(SignatureHeader, "invalid")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("bad signature status=%d, want 401", rec.Code)
	}
	if store.calls != 0 {
		t.Fatal("invalid signature reached accounting store")
	}
}

func TestShadowHandlerRejectsUnregisteredSourceNetwork(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1800000000, 0)
	nodeUUID := "123e4567-e89b-42d3-a456-426614174000"
	node := Node{Slug: "node-eu-01", Status: "active", PublicKey: base64.StdEncoding.EncodeToString(pub), SourceCIDRs: []string{"192.0.2.10/32"}}
	store := &fakeIngestor{}
	h := Handler{Nodes: fakeNodes{node: node}, Nonces: &fakeNonces{}, Store: store, Now: func() time.Time { return now }}
	event := accounting.Event{NodeUUID: nodeUUID, NodeID: node.Slug, Protocol: accounting.L2TP,
		SessionID: "s-789", Username: "test", UserID: 10, Type: accounting.Start, EventTime: now.Unix()}
	req := signedRequest(t, priv, nodeUUID, now, "nonce_0123456789abcdef", event)
	req.Header.Set("X-OVL-Client-IP", "198.51.100.10")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("unregistered source status=%d, want 403", rec.Code)
	}
	if store.calls != 0 {
		t.Fatal("unregistered source reached accounting store")
	}
}

func TestShadowHandlerRequiresTLS(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1800000000, 0)
	nodeUUID := "123e4567-e89b-42d3-a456-426614174000"
	node := Node{Slug: "node-eu-01", Status: "active", PublicKey: base64.StdEncoding.EncodeToString(pub), SourceCIDRs: []string{"192.0.2.10/32"}}
	store := &fakeIngestor{}
	h := Handler{Nodes: fakeNodes{node: node}, Nonces: &fakeNonces{}, Store: store, Now: func() time.Time { return now }}
	event := accounting.Event{NodeUUID: nodeUUID, NodeID: node.Slug, Protocol: accounting.Cisco,
		SessionID: "s-tls", Username: "test", UserID: 10, Type: accounting.Start, EventTime: now.Unix()}
	req := signedRequest(t, priv, nodeUUID, now, "nonce_tls_0123456789", event)
	req.RemoteAddr = "192.0.2.10:1234"
	req.Header.Del("X-Forwarded-Proto")
	req.Header.Del("X-OVL-Client-IP")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUpgradeRequired {
		t.Fatalf("plain HTTP status=%d, want 426", rec.Code)
	}
	if store.calls != 0 {
		t.Fatal("plain HTTP request reached accounting store")
	}
}
