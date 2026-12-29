package nodeauth

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"testing"
	"time"
)

func TestSignedRequestVerification(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1800000000, 0)
	body := []byte("{\"protocol\":\"openvpn\",\"bytes\":100}")
	nonce := "nonce_0123456789abcdef"
	sig, err := Sign(priv, "123e4567-e89b-42d3-a456-426614174000", now.Unix(), nonce, body)
	if err != nil {
		t.Fatal(err)
	}
	if err := Verify(pub, "123e4567-e89b-42d3-a456-426614174000", now.Unix(), nonce, body, sig, now, 0); err != nil {
		t.Fatal(err)
	}
	if err := Verify(pub, "123e4567-e89b-42d3-a456-426614174000", now.Unix(), nonce, append(body, '!'), sig, now, 0); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("tampered body accepted: %v", err)
	}
}
func TestRejectsOldTimestamp(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	now := time.Unix(1800000000, 0)
	sig, _ := Sign(priv, "123e4567-e89b-42d3-a456-426614174000", now.Add(-5*time.Minute).Unix(), "nonce_0123456789abcdef", nil)
	err := Verify(pub, "123e4567-e89b-42d3-a456-426614174000", now.Add(-5*time.Minute).Unix(), "nonce_0123456789abcdef", nil, sig, now, DefaultClockSkew)
	if !errors.Is(err, ErrInvalidTimestamp) {
		t.Fatalf("expected timestamp rejection, got %v", err)
	}
}
func TestRejectsInvalidNodeAndNonce(t *testing.T) {
	if _, err := Message("ger1", 1, "short", nil); !errors.Is(err, ErrInvalidIdentity) {
		t.Fatalf("expected identity error, got %v", err)
	}
}

func TestRejectsMaxInt64TimestampWithoutOverflow(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	const node = "123e4567-e89b-42d3-a456-426614174000"
	now := time.Unix(1800000000, 0)
	const extreme = int64(1<<63 - 1)
	nonce := "nonce_0123456789abcdef"
	signature, err := Sign(priv, node, extreme, nonce, []byte("{}"))
	if err != nil {
		t.Fatal(err)
	}
	if err := Verify(pub, node, extreme, nonce, []byte("{}"), signature, now, DefaultClockSkew); !errors.Is(err, ErrInvalidTimestamp) {
		t.Fatalf("extreme timestamp bypassed clock-skew check: %v", err)
	}
}
