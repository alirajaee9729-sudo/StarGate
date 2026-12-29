package nodeagent_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"ovl-rebuilt-api/internal/nodeagent"
	"ovl-rebuilt-api/internal/unifiedsession"
	"ovl-rebuilt-api/internal/unifiedshadowapi"
)

type e2eNodes struct{ node unifiedshadowapi.Node }

func (n e2eNodes) LookupNode(context.Context, string) (unifiedshadowapi.Node, error) {
	return n.node, nil
}

type e2eUsers struct{}

func (e2eUsers) ResolveUser(context.Context, string) (unifiedshadowapi.User, error) {
	return unifiedshadowapi.User{ID: 42, ProfileName: "shadow-user", SessionLimit: 3}, nil
}

type e2eNonces struct {
	mu   sync.Mutex
	seen map[string]bool
}

func (n *e2eNonces) Claim(_ context.Context, key, _ string, _ time.Duration) (bool, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.seen == nil {
		n.seen = make(map[string]bool)
	}
	if n.seen[key] {
		return false, nil
	}
	n.seen[key] = true
	return true, nil
}

type e2eStore struct {
	reservations int
	events       []unifiedsession.Event
	seen         map[string]unifiedsession.Event
}

func (s *e2eStore) ReserveObservedStart(_ context.Context, req unifiedsession.ReservationRequest) (unifiedsession.ReservationResult, error) {
	s.reservations++
	return unifiedsession.ReservationResult{Allowed: true, SessionLimit: req.SessionLimit}, nil
}
func (s *e2eStore) ApplyEvent(_ context.Context, event unifiedsession.Event) (unifiedsession.EventResult, error) {
	if s.seen == nil {
		s.seen = make(map[string]unifiedsession.Event)
	}
	key := event.NodeUUID + ":" + event.EventKey
	if prior, ok := s.seen[key]; ok {
		if prior.SessionUUID != event.SessionUUID || prior.PayloadSHA256 != event.PayloadSHA256 {
			return unifiedsession.EventResult{}, unifiedsession.ErrEventKeyConflict
		}
		return unifiedsession.EventResult{Duplicate: true, State: string(event.Type)}, nil
	}
	s.seen[key] = event
	s.events = append(s.events, event)
	return unifiedsession.EventResult{State: string(event.Type), DeltaInputBytes: event.InputBytes, DeltaOutputBytes: event.OutputBytes}, nil
}

func TestUnifiedSenderToShadowAPIEndToEndObservationOnly(t *testing.T) {
	nodeID := "123e4567-e89b-42d3-a456-426614174000"
	serverID := "223e4567-e89b-42d3-a456-426614174000"
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	publicKey := privateKey.Public().(ed25519.PublicKey)
	store := &e2eStore{}
	now := time.Now()
	nonces := &e2eNonces{}
	handler := unifiedshadowapi.Handler{
		Nodes: e2eNodes{node: unifiedshadowapi.Node{Slug: "ger2", ServerUUID: serverID, Status: "active", ServerStatus: "active", PublicKey: base64.StdEncoding.EncodeToString(publicKey), SourceCIDRs: []string{"127.0.0.0/8"}, Capabilities: map[string]bool{"openvpn": true}}},
		Users: e2eUsers{}, Nonces: nonces, Store: store, Now: func() time.Time { return now },
	}
	api := httptest.NewTLSServer(handler)
	defer api.Close()
	ca := x509.NewCertPool()
	ca.AddCert(api.Certificate())
	spoolDir := filepath.Join(t.TempDir(), "spool")
	spool, err := nodeagent.NewUnifiedSpool(spoolDir)
	if err != nil {
		t.Fatal(err)
	}
	caPath := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(caPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: api.Certificate().Raw}), 0600); err != nil {
		t.Fatal(err)
	}
	keyPath := filepath.Join(t.TempDir(), "node.key")
	if err := os.WriteFile(keyPath, []byte(base64.StdEncoding.EncodeToString(privateKey)), 0600); err != nil {
		t.Fatal(err)
	}
	_ = ca
	cfg := nodeagent.UnifiedConfig{NodeUUID: nodeID, Endpoint: api.URL + nodeagent.UnifiedEndpointPath, CAFile: caPath, PrivateKeyFile: keyPath}
	events := []nodeagent.UnifiedEvent{
		{EventID: "323e4567-e89b-42d3-a456-426614174000", SessionUUID: "423e4567-e89b-42d3-a456-426614174000", Protocol: "openvpn", ExternalSessionID: "ovpn-session-1", Username: "shadow-user", Type: "start", EventTime: now.Unix(), InputBytes: 1234, OutputBytes: 5678},
		{EventID: "323e4567-e89b-42d3-a456-426614174001", SessionUUID: "423e4567-e89b-42d3-a456-426614174000", Protocol: "openvpn", ExternalSessionID: "ovpn-session-1", Username: "shadow-user", Type: "interim", EventTime: now.Unix() + 1, InputBytes: 2234, OutputBytes: 6678},
		{EventID: "323e4567-e89b-42d3-a456-426614174002", SessionUUID: "423e4567-e89b-42d3-a456-426614174000", Protocol: "openvpn", ExternalSessionID: "ovpn-session-1", Username: "shadow-user", Type: "stop", EventTime: now.Unix() + 2, InputBytes: 3234, OutputBytes: 7678},
	}
	for i, event := range events {
		if err := spool.Enqueue(event); err != nil {
			t.Fatal(err)
		}
		acked, err := nodeagent.DrainUnified(context.Background(), cfg, spool)
		if err != nil {
			t.Fatalf("drain lifecycle event %d: %v", i, err)
		}
		if acked != 1 {
			t.Fatalf("event %d not acknowledged: %d", i, acked)
		}
	}
	if store.reservations != 1 || len(store.events) != 3 {
		t.Fatalf("unexpected E2E result: reservations=%d events=%d", store.reservations, len(store.events))
	}
	for i, want := range []unifiedsession.EventType{unifiedsession.Start, unifiedsession.Interim, unifiedsession.Stop} {
		if store.events[i].Type != want {
			t.Fatalf("lifecycle order mismatch at %d: got %s want %s", i, store.events[i].Type, want)
		}
	}
	got := store.events[2]
	if got.UserID != 42 || got.ServerUUID != serverID || got.Protocol != unifiedsession.OpenVPN || got.InputBytes != 3234 || got.OutputBytes != 7678 {
		t.Fatalf("shadow event mapping mismatch: %+v", got)
	}
	pending, err := spool.Pending()
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 0 {
		t.Fatalf("acknowledged events remained queued: %d", len(pending))
	}
	// Re-enqueue the exact Stop after its first ACK to model a sender retry
	// after a lost response. A fresh request nonce is accepted, but the
	// node-scoped event ledger key must suppress duplicate application.
	if err := spool.Enqueue(events[2]); err != nil {
		t.Fatal(err)
	}
	acked, err := nodeagent.DrainUnified(context.Background(), cfg, spool)
	if err != nil || acked != 1 {
		t.Fatalf("duplicate retry was not safely acknowledged: acked=%d err=%v", acked, err)
	}
	if len(store.events) != 3 {
		t.Fatalf("duplicate retry applied event more than once: %d", len(store.events))
	}
	pending, err = spool.Pending()
	if err != nil || len(pending) != 0 {
		t.Fatalf("duplicate retry was not removed after duplicate ACK: pending=%d err=%v", len(pending), err)
	}
}
