package nodeagent

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDrainUnifiedOnlyAcknowledgesObservationOnlyResponse(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"observation_only":false}`))
	}))
	defer server.Close()

	caFile := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(caFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}), 0600); err != nil {
		t.Fatal(err)
	}
	keyFile := filepath.Join(t.TempDir(), "node.key")
	if err := os.WriteFile(keyFile, []byte(base64.StdEncoding.EncodeToString(priv)), 0600); err != nil {
		t.Fatal(err)
	}
	cfg := UnifiedConfig{
		NodeUUID: "123e4567-e89b-42d3-a456-426614174000",
		Endpoint: server.URL + UnifiedEndpointPath, CAFile: caFile, PrivateKeyFile: keyFile,
	}
	spool, err := NewUnifiedSpool(filepath.Join(t.TempDir(), "spool"))
	if err != nil {
		t.Fatal(err)
	}
	event := spoolTestEvent("323e4567-e89b-42d3-a456-426614174010", 700)
	if err := spool.Enqueue(event); err != nil {
		t.Fatal(err)
	}
	if _, err := DrainUnified(context.Background(), cfg, spool); err == nil {
		t.Fatal("non-shadow acknowledgement was accepted")
	}
	pending, err := spool.Pending()
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 1 || pending[0].EventID != event.EventID {
		t.Fatal("event was deleted without a valid shadow acknowledgement")
	}
	_ = pub
}

func TestDrainUnifiedRejectsOversizedAcknowledgementResponse(t *testing.T) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"observation_only":true}` + strings.Repeat(" ", 64*1024)))
	}))
	defer server.Close()
	caFile := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(caFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}), 0600); err != nil {
		t.Fatal(err)
	}
	keyFile := filepath.Join(t.TempDir(), "node.key")
	if err := os.WriteFile(keyFile, []byte(base64.StdEncoding.EncodeToString(priv)), 0600); err != nil {
		t.Fatal(err)
	}
	cfg := UnifiedConfig{NodeUUID: "123e4567-e89b-42d3-a456-426614174000", Endpoint: server.URL + UnifiedEndpointPath, CAFile: caFile, PrivateKeyFile: keyFile}
	spool, err := NewUnifiedSpool(filepath.Join(t.TempDir(), "spool"))
	if err != nil {
		t.Fatal(err)
	}
	event := spoolTestEvent("323e4567-e89b-42d3-a456-426614174023", 703)
	if err := spool.Enqueue(event); err != nil {
		t.Fatal(err)
	}
	if _, err := DrainUnified(context.Background(), cfg, spool); err == nil {
		t.Fatal("oversized ACK response was accepted")
	}
	pending, err := spool.Pending()
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 1 || pending[0].EventID != event.EventID {
		t.Fatal("event was removed after oversized ACK response")
	}
}

func TestDrainUnifiedRetriesWhenServerCommitsButResponseIsLost(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	_ = pub
	var attempts int
	var committedEventID string
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		var received UnifiedEvent
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Errorf("decode event: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if attempts == 1 {
			// Model the server committing the event, followed by a lost
			// response/connection before the client can receive its ACK.
			committedEventID = received.EventID
			hijacker, ok := w.(http.Hijacker)
			if !ok {
				t.Fatal("TLS test response does not support hijacking")
			}
			conn, _, err := hijacker.Hijack()
			if err != nil {
				t.Errorf("hijack response: %v", err)
				return
			}
			_ = conn.Close()
			return
		}
		if received.EventID != committedEventID {
			t.Errorf("retry changed event identity: got %s want %s", received.EventID, committedEventID)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"duplicate":true,"observation_only":true}`))
	}))
	defer server.Close()

	caFile := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(caFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}), 0600); err != nil {
		t.Fatal(err)
	}
	keyFile := filepath.Join(t.TempDir(), "node.key")
	if err := os.WriteFile(keyFile, []byte(base64.StdEncoding.EncodeToString(priv)), 0600); err != nil {
		t.Fatal(err)
	}
	cfg := UnifiedConfig{
		NodeUUID: "123e4567-e89b-42d3-a456-426614174000",
		Endpoint: server.URL + UnifiedEndpointPath, CAFile: caFile, PrivateKeyFile: keyFile,
	}
	spool, err := NewUnifiedSpool(filepath.Join(t.TempDir(), "spool"))
	if err != nil {
		t.Fatal(err)
	}
	event := spoolTestEvent("323e4567-e89b-42d3-a456-426614174022", 702)
	if err := spool.Enqueue(event); err != nil {
		t.Fatal(err)
	}
	acked, err := DrainUnified(context.Background(), cfg, spool)
	if err != nil {
		t.Fatalf("drain after response loss: %v", err)
	}
	if acked != 1 || attempts != 2 {
		t.Fatalf("expected one ack after two attempts, acked=%d attempts=%d", acked, attempts)
	}
	pending, err := spool.Pending()
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 0 {
		t.Fatalf("successfully acknowledged event remained queued: %+v", pending)
	}
}
