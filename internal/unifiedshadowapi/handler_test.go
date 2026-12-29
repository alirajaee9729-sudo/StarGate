package unifiedshadowapi

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"ovl-rebuilt-api/internal/nodeauth"
	"ovl-rebuilt-api/internal/unifiedsession"
)

const testNodeUUID = "123e4567-e89b-42d3-a456-426614174000"
const testServerUUID = "33f1d666-aaaa-4bbb-8ccc-000000000001"
const testSessionUUID = "223e4567-e89b-42d3-a456-426614174000"
const testEventUUID = "323e4567-e89b-42d3-a456-426614174000"

type fakeNodeLookup struct {
	node Node
	err  error
}

func (f fakeNodeLookup) LookupNode(context.Context, string) (Node, error) { return f.node, f.err }

type fakeUserResolver struct {
	user User
	err  error
	seen string
}

func (f *fakeUserResolver) ResolveUser(_ context.Context, name string) (User, error) {
	f.seen = name
	return f.user, f.err
}

type fakeNonceStore struct{ seen map[string]bool }

func (f *fakeNonceStore) Claim(_ context.Context, key, _ string, _ time.Duration) (bool, error) {
	if f.seen == nil {
		f.seen = map[string]bool{}
	}
	if f.seen[key] {
		return false, nil
	}
	f.seen[key] = true
	return true, nil
}

type fakeEventStore struct {
	reservations         []unifiedsession.ReservationRequest
	events               []unifiedsession.Event
	reserveErr, errorErr error
}

func (f *fakeEventStore) ReserveObservedStart(_ context.Context, r unifiedsession.ReservationRequest) (unifiedsession.ReservationResult, error) {
	f.reservations = append(f.reservations, r)
	return unifiedsession.ReservationResult{Allowed: true, Reason: "observation_only"}, f.reserveErr
}
func (f *fakeEventStore) ApplyEvent(_ context.Context, e unifiedsession.Event) (unifiedsession.EventResult, error) {
	f.events = append(f.events, e)
	return unifiedsession.EventResult{State: "active"}, f.errorErr
}

func makeSignedRequest(t *testing.T, priv ed25519.PrivateKey, now time.Time, nonce string, body []byte) *http.Request {
	t.Helper()
	sig, err := nodeauth.Sign(priv, testNodeUUID, now.Unix(), nonce, body)
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPost, "/internal/unified/session-event", bytes.NewReader(body))
	r.RemoteAddr = "127.0.0.1:1234"
	r.Header.Set("X-OVL-Client-IP", "192.0.2.147")
	r.Header.Set("X-Forwarded-Proto", "https")
	r.Header.Set(NodeHeader, testNodeUUID)
	r.Header.Set(TimestampHeader, strconv.FormatInt(now.Unix(), 10))
	r.Header.Set(NonceHeader, nonce)
	r.Header.Set(SignatureHeader, sig)
	return r
}
func testHandler(t *testing.T) (Handler, ed25519.PrivateKey, *fakeUserResolver, *fakeEventStore, *fakeNonceStore, time.Time) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1800000000, 0)
	node := Node{Slug: "ger1-agent-01", ServerUUID: testServerUUID, Status: "active", ServerStatus: "active", PublicKey: base64.StdEncoding.EncodeToString(pub), SourceCIDRs: []string{"192.0.2.147/32"}, Capabilities: map[string]bool{"openvpn": true, "wireguard": true, "cisco": true, "l2tp": true, "ikev2": true}}
	users := &fakeUserResolver{user: User{ID: 77, ProfileName: "Exact.Profile", SessionLimit: 4}}
	store := &fakeEventStore{}
	nonces := &fakeNonceStore{}
	h := Handler{Nodes: fakeNodeLookup{node: node}, Users: users, Nonces: nonces, Store: store, Now: func() time.Time { return now }}
	return h, priv, users, store, nonces, now
}

func TestUnifiedHandlerResolvesUserAndBuildsServerOwnedIdentity(t *testing.T) {
	h, priv, users, store, _, now := testHandler(t)
	payload := EventRequest{EventID: testEventUUID, SessionUUID: testSessionUUID, Protocol: "openvpn", ExternalSessionID: "ovpn-session-123", Username: "Exact.Profile", Type: "start", EventTime: now.Unix(), InputBytes: 10, OutputBytes: 20}
	body, _ := json.Marshal(payload)
	req := makeSignedRequest(t, priv, now, "nonce_unified_0123456789", body)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if users.seen != "Exact.Profile" {
		t.Fatalf("resolver got %q", users.seen)
	}
	if len(store.events) != 1 || store.events[0].UserID != 77 || store.events[0].Username != "Exact.Profile" || store.events[0].ServerUUID != testServerUUID {
		t.Fatalf("untrusted or missing resolved identity: %+v", store.events)
	}
	if len(store.reservations) != 1 || store.reservations[0].UserID != 77 || store.reservations[0].SessionLimit != 4 {
		t.Fatalf("missing observation reservation: %+v", store.reservations)
	}
}

func TestUnifiedHandlerRejectsClientSuppliedUserID(t *testing.T) {
	h, priv, _, store, _, now := testHandler(t)
	body := []byte(`{"event_id":"323e4567-e89b-42d3-a456-426614174000","session_uuid":"223e4567-e89b-42d3-a456-426614174000","protocol":"openvpn","external_session_id":"s1","username":"Exact.Profile","type":"start","event_time":1800000000,"user_id":999}`)
	req := makeSignedRequest(t, priv, now, "nonce_unified_012345678a", body)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("client user_id was not rejected: status=%d body=%s", rec.Code, rec.Body.String())
	}
	if len(store.events) != 0 {
		t.Fatal("invalid event reached store")
	}
}

func TestUnifiedHandlerRejectsInactiveMappedServerAndUnsupportedProtocol(t *testing.T) {
	h, priv, _, store, _, now := testHandler(t)
	node := h.Nodes.(fakeNodeLookup).node
	node.ServerStatus = "disabled"
	h.Nodes = fakeNodeLookup{node: node}
	payload := EventRequest{EventID: testEventUUID, SessionUUID: testSessionUUID, Protocol: "openvpn", ExternalSessionID: "s1", Username: "Exact.Profile", Type: "start", EventTime: now.Unix()}
	body, _ := json.Marshal(payload)
	req := makeSignedRequest(t, priv, now, "nonce_unified_012345678b", body)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized || len(store.events) != 0 {
		t.Fatalf("inactive server accepted: status=%d", rec.Code)
	}
}

func TestUnifiedHandlerRejectsCapabilityMismatch(t *testing.T) {
	h, priv, _, store, _, now := testHandler(t)
	payload := EventRequest{EventID: testEventUUID, SessionUUID: testSessionUUID, Protocol: "wireguard", ExternalSessionID: "wg-peer-generation-1", Username: "Exact.Profile", Type: "start", EventTime: now.Unix()}
	node := h.Nodes.(fakeNodeLookup).node
	delete(node.Capabilities, "wireguard")
	h.Nodes = fakeNodeLookup{node: node}
	body, _ := json.Marshal(payload)
	req := makeSignedRequest(t, priv, now, "nonce_unified_012345678c", body)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden || len(store.events) != 0 {
		t.Fatalf("unsupported capability accepted: status=%d", rec.Code)
	}
}

func TestUnifiedHandlerFailsClosedWhenNonceStoreUnavailable(t *testing.T) {
	h, priv, _, store, _, now := testHandler(t)
	payload := EventRequest{EventID: testEventUUID, SessionUUID: testSessionUUID, Protocol: "openvpn", ExternalSessionID: "s1", Username: "Exact.Profile", Type: "interim", EventTime: now.Unix()}
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	noncesErr := errors.New("simulated Redis outage")
	h.Nonces = failingNonceStore{err: noncesErr}
	req := makeSignedRequest(t, priv, now, "nonce_unified_redis_fail_123", body)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("Redis outage did not fail closed: status=%d", rec.Code)
	}
	if len(store.events) != 0 {
		t.Fatal("event reached store while replay protection was unavailable")
	}
}

type failingNonceStore struct{ err error }

func (f failingNonceStore) Claim(context.Context, string, string, time.Duration) (bool, error) {
	return false, f.err
}

func TestUnifiedHandlerDoesNotApplyStartWhenObservationReservationFails(t *testing.T) {
	h, priv, _, store, _, now := testHandler(t)
	store.reserveErr = errors.New("simulated reservation database outage")
	payload := EventRequest{EventID: testEventUUID, SessionUUID: testSessionUUID, Protocol: "openvpn", ExternalSessionID: "s1", Username: "Exact.Profile", Type: "start", EventTime: now.Unix()}
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	req := makeSignedRequest(t, priv, now, "nonce_unified_reserve_fail_12", body)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("reservation failure status=%d", rec.Code)
	}
	if len(store.events) != 0 {
		t.Fatal("Start reached event store without successful observation reservation")
	}
}

func TestUnifiedHandlerRejectsNonceReplay(t *testing.T) {
	h, priv, _, store, _, now := testHandler(t)
	payload := EventRequest{EventID: testEventUUID, SessionUUID: testSessionUUID, Protocol: "openvpn", ExternalSessionID: "s1", Username: "Exact.Profile", Type: "interim", EventTime: now.Unix()}
	body, _ := json.Marshal(payload)
	nonce := "nonce_unified_012345678d"
	for i := 0; i < 2; i++ {
		req := makeSignedRequest(t, priv, now, nonce, body)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if i == 0 && rec.Code != http.StatusOK {
			t.Fatalf("first status=%d", rec.Code)
		}
		if i == 1 && rec.Code != http.StatusConflict {
			t.Fatalf("replay status=%d", rec.Code)
		}
	}
	if len(store.events) != 1 {
		t.Fatalf("replay reached store %d times", len(store.events))
	}
}

func TestUnifiedHandlerMapsOCservToCiscoCapability(t *testing.T) {
	h, priv, _, store, _, now := testHandler(t)
	payload := EventRequest{EventID: testEventUUID, SessionUUID: testSessionUUID, Protocol: "ocserv", ExternalSessionID: "cisco-session-1", Username: "Exact.Profile", Type: "start", EventTime: now.Unix()}
	body, _ := json.Marshal(payload)
	req := makeSignedRequest(t, priv, now, "nonce_unified_cisco_012345", body)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || len(store.events) != 1 || store.events[0].Protocol != unifiedsession.OCserv {
		t.Fatalf("Cisco capability mapping failed: status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestUnifiedHandlerRejectsOCservWithoutCiscoCapability(t *testing.T) {
	h, priv, _, store, _, now := testHandler(t)
	node := h.Nodes.(fakeNodeLookup).node
	delete(node.Capabilities, "cisco")
	h.Nodes = fakeNodeLookup{node: node}
	payload := EventRequest{EventID: testEventUUID, SessionUUID: testSessionUUID, Protocol: "ocserv", ExternalSessionID: "cisco-session-1", Username: "Exact.Profile", Type: "start", EventTime: now.Unix()}
	body, _ := json.Marshal(payload)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, makeSignedRequest(t, priv, now, "nonce_unified_cisco_012346", body))
	if rec.Code != http.StatusForbidden || len(store.events) != 0 {
		t.Fatalf("unexpected Cisco access: %d", rec.Code)
	}
}

func TestUnifiedHandlerReportsSecondStartAsConflict(t *testing.T) {
	rec := httptest.NewRecorder()
	writeStoreError(rec, unifiedsession.ErrSessionAlreadyStarted)
	if rec.Code != http.StatusConflict {
		t.Fatalf("second Start status=%d", rec.Code)
	}
}
