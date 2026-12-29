package nodeagent

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"ovl-rebuilt-api/internal/nodeauth"
	"ovl-rebuilt-api/internal/nodeenrollment"
)

func TestCheckHealthCompletesSignedChallenge(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	keyPath := filepath.Join(dir, "node.key")
	caPath := filepath.Join(dir, "ca.pem")
	if err := os.WriteFile(keyPath, []byte(base64.StdEncoding.EncodeToString(priv)), 0600); err != nil {
		t.Fatal(err)
	}
	serverUUID := "123e4567-e89b-42d3-a456-426614174001"
	nodeUUID := "123e4567-e89b-42d3-a456-426614174002"
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case HealthChallengePath:
			var req healthChallengeRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.NodeUUID != nodeUUID {
				t.Errorf("bad challenge request: %+v %v", req, err)
				w.WriteHeader(400)
				return
			}
			ch, err := nodeenrollment.NewChallenge(nodeUUID, serverUUID, time.Now(), nodeenrollment.DefaultChallengeTTL)
			if err != nil {
				t.Error(err)
				return
			}
			_ = json.NewEncoder(w).Encode(healthChallengeEnvelope{Challenge: ch})
		case HealthResponsePath:
			var req healthResponseEnvelope
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Error(err)
				w.WriteHeader(400)
				return
			}
			body, _ := json.Marshal(req.Response)
			ts, err := strconv.ParseInt(r.Header.Get("X-OVL-Timestamp"), 10, 64)
			if err != nil {
				t.Error(err)
				w.WriteHeader(400)
				return
			}
			if r.Header.Get("X-OVL-Node-UUID") != nodeUUID || nodeauth.Verify(pub, nodeUUID, ts, req.Response.Nonce, body, r.Header.Get("X-OVL-Signature"), time.Now(), nodeauth.DefaultClockSkew) != nil {
				t.Error("invalid signed health response")
				w.WriteHeader(401)
				return
			}
			_ = json.NewEncoder(w).Encode(HealthResult{OK: true, NodeUUID: nodeUUID, ServerUUID: serverUUID, ObservationOnly: true})
		default:
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	certDER := server.TLS.Certificates[0].Certificate[0]
	cert, err := x509.ParseCertificate(certDER)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(caPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Raw}), 0600); err != nil {
		t.Fatal(err)
	}
	endpoint := server.URL + UnifiedEndpointPath
	cfg := UnifiedConfig{NodeUUID: nodeUUID, Endpoint: endpoint, CAFile: caPath, PrivateKeyFile: keyPath}
	result, err := CheckHealth(context.Background(), cfg, []string{"wireguard", "openvpn"})
	if err != nil {
		t.Fatal(err)
	}
	if !result.OK || !result.ObservationOnly || result.ServerUUID != serverUUID {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestCheckHealthRejectsInvalidCapabilities(t *testing.T) {
	cfg := UnifiedConfig{NodeUUID: "123e4567-e89b-42d3-a456-426614174002", Endpoint: "https://127.0.0.1" + UnifiedEndpointPath, CAFile: "/no/ca", PrivateKeyFile: "/no/key"}
	if _, err := CheckHealth(context.Background(), cfg, []string{"wireguard", "wireguard"}); err == nil {
		t.Fatal("duplicate capabilities accepted")
	}
}
