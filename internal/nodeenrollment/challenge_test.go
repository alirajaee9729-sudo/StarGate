package nodeenrollment

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"ovl-rebuilt-api/internal/nodeauth"
)

func signedHealth(t *testing.T, now time.Time) (Challenge, HealthResponse, ed25519.PublicKey, int64, string) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	ch, err := NewChallenge(nodeID, serverID, now, DefaultChallengeTTL)
	if err != nil {
		t.Fatal(err)
	}
	response := HealthResponse{NodeUUID: nodeID, ServerUUID: serverID, Nonce: ch.Nonce, Agent: "ovl-node-agent/1", Capabilities: []string{"wireguard"}}
	body, err := json.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}
	timestamp := now.Unix()
	sig, err := nodeauth.Sign(priv, nodeID, timestamp, ch.Nonce, body)
	if err != nil {
		t.Fatal(err)
	}
	return ch, response, pub, timestamp, sig
}

func TestVerifyHealthResponseAcceptsValidBoundChallenge(t *testing.T) {
	now := time.Unix(1_798_450_000, 0)
	ch, response, pub, timestamp, sig := signedHealth(t, now)
	body, err := VerifyHealthResponse(ch, response, pub, timestamp, sig, now)
	if err != nil {
		t.Fatalf("valid signed health response rejected: %v", err)
	}
	var decoded HealthResponse
	if err := json.Unmarshal(body, &decoded); err != nil || decoded.Nonce != ch.Nonce {
		t.Fatalf("unexpected canonical body: %s (%v)", body, err)
	}
}

func TestVerifyHealthResponseRejectsTamperAndIdentityMismatch(t *testing.T) {
	now := time.Unix(1_798_450_000, 0)
	ch, response, pub, timestamp, sig := signedHealth(t, now)
	response.Agent = "tampered"
	if _, err := VerifyHealthResponse(ch, response, pub, timestamp, sig, now); !errors.Is(err, nodeauth.ErrInvalidSignature) {
		t.Fatalf("tampered body: got %v", err)
	}
	_, response, pub, timestamp, sig = signedHealth(t, now)
	response.ServerUUID = "00000000-0000-4000-8000-000000000004"
	if _, err := VerifyHealthResponse(ch, response, pub, timestamp, sig, now); !errors.Is(err, ErrInvalidChallenge) {
		t.Fatalf("wrong server binding: got %v", err)
	}
}

func TestVerifyHealthResponseRejectsExpiredAndMalformedChallenge(t *testing.T) {
	now := time.Unix(1_798_450_000, 0)
	ch, response, pub, timestamp, sig := signedHealth(t, now)
	if _, err := VerifyHealthResponse(ch, response, pub, timestamp, sig, now.Add(61*time.Second)); !errors.Is(err, ErrChallengeExpired) {
		t.Fatalf("expired challenge: got %v", err)
	}
	ch.ExpiresAt = ch.IssuedAt + int64((MaxChallengeTTL/time.Second)+1)
	if _, err := VerifyHealthResponse(ch, response, pub, timestamp, sig, now); !errors.Is(err, ErrInvalidChallenge) {
		t.Fatalf("oversized ttl: got %v", err)
	}
}

func TestNewChallengeRejectsInvalidTTLAndBindsIdentity(t *testing.T) {
	now := time.Unix(1_798_450_000, 0)
	if _, err := NewChallenge(nodeID, serverID, now, MaxChallengeTTL+time.Second); !errors.Is(err, ErrInvalidChallenge) {
		t.Fatalf("oversized ttl: got %v", err)
	}
	ch, err := NewChallenge(nodeID, serverID, now, 0)
	if err != nil {
		t.Fatal(err)
	}
	if ch.NodeUUID != nodeID || ch.ServerUUID != serverID || ch.ExpiresAt-ch.IssuedAt != int64(DefaultChallengeTTL/time.Second) {
		t.Fatalf("unexpected challenge: %+v", ch)
	}
}

type memoryChallengeStore struct {
	values   map[string]Challenge
	consumed map[string]bool
}

func (m *memoryChallengeStore) Issue(_ context.Context, ch Challenge, _ time.Duration) (bool, error) {
	if m.values == nil {
		m.values = map[string]Challenge{}
	}
	if _, ok := m.values[ch.Nonce]; ok {
		return false, nil
	}
	m.values[ch.Nonce] = ch
	return true, nil
}
func (m *memoryChallengeStore) Load(_ context.Context, nonce string) (Challenge, bool, error) {
	ch, ok := m.values[nonce]
	return ch, ok, nil
}
func (m *memoryChallengeStore) Consume(_ context.Context, ch Challenge) (bool, error) {
	if m.consumed == nil {
		m.consumed = map[string]bool{}
	}
	v, ok := m.values[ch.Nonce]
	if !ok || v != ch || m.consumed[ch.Nonce] {
		return false, nil
	}
	m.consumed[ch.Nonce] = true
	delete(m.values, ch.Nonce)
	return true, nil
}

func TestMemoryChallengeStoreConsumesExactlyOnce(t *testing.T) {
	now := time.Unix(1_798_450_000, 0)
	ch, err := NewChallenge(nodeID, serverID, now, DefaultChallengeTTL)
	if err != nil {
		t.Fatal(err)
	}
	store := &memoryChallengeStore{}
	ok, err := store.Issue(context.Background(), ch, DefaultChallengeTTL)
	if err != nil || !ok {
		t.Fatalf("issue: %v %v", ok, err)
	}
	loaded, ok, err := store.Load(context.Background(), ch.Nonce)
	if err != nil || !ok || loaded != ch {
		t.Fatalf("load: %v %v", ok, err)
	}
	ok, err = store.Consume(context.Background(), ch)
	if err != nil || !ok {
		t.Fatalf("first consume: %v %v", ok, err)
	}
	ok, err = store.Consume(context.Background(), ch)
	if err != nil || ok {
		t.Fatalf("replay consume unexpectedly succeeded: %v %v", ok, err)
	}
}
