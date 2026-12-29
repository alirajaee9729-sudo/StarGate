package nodeauth

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

const DefaultClockSkew = 90 * time.Second

var (
	ErrInvalidIdentity  = errors.New("invalid node request identity")
	ErrInvalidTimestamp = errors.New("node request timestamp outside allowed window")
	ErrInvalidSignature = errors.New("invalid node request signature")
	uuidPattern         = regexp.MustCompile("^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[1-8][0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$")
	noncePattern        = regexp.MustCompile("^[A-Za-z0-9_-]{16,128}$")
)

// Message binds a request signature to the node UUID, timestamp, one-time
// nonce, and exact body bytes. The caller must enforce nonce uniqueness in
// Redis or another shared store before processing the request.
func Message(nodeUUID string, timestamp int64, nonce string, body []byte) ([]byte, error) {
	if !uuidPattern.MatchString(nodeUUID) || timestamp < 1 || !noncePattern.MatchString(nonce) {
		return nil, ErrInvalidIdentity
	}
	digest := sha256.Sum256(body)
	return []byte(fmt.Sprintf("OVL1\n%s\n%d\n%s\n%x", strings.ToLower(nodeUUID), timestamp, nonce, digest)), nil
}

func Sign(privateKey ed25519.PrivateKey, nodeUUID string, timestamp int64, nonce string, body []byte) (string, error) {
	if len(privateKey) != ed25519.PrivateKeySize {
		return "", ErrInvalidSignature
	}
	msg, err := Message(nodeUUID, timestamp, nonce, body)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(ed25519.Sign(privateKey, msg)), nil
}

func Verify(publicKey ed25519.PublicKey, nodeUUID string, timestamp int64, nonce string, body []byte, signature string, now time.Time, skew time.Duration) error {
	if len(publicKey) != ed25519.PublicKeySize {
		return ErrInvalidSignature
	}
	if skew <= 0 {
		skew = DefaultClockSkew
	}
	nowUnix := now.Unix()
	// Compare against bounded endpoints instead of subtracting attacker-
	// controlled int64 timestamps: subtraction/absolute-value can overflow
	// for MinInt64 and incorrectly admit an out-of-window signed request.
	windowSeconds := int64(skew / time.Second)
	if timestamp < nowUnix-windowSeconds || timestamp > nowUnix+windowSeconds {
		return ErrInvalidTimestamp
	}
	msg, err := Message(nodeUUID, timestamp, nonce, body)
	if err != nil {
		return err
	}
	sig, err := base64.RawURLEncoding.DecodeString(signature)
	if err != nil || len(sig) != ed25519.SignatureSize || !ed25519.Verify(publicKey, msg, sig) {
		return ErrInvalidSignature
	}
	return nil
}

func DecodePublicKey(encoded string) (ed25519.PublicKey, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return nil, ErrInvalidSignature
	}
	return ed25519.PublicKey(raw), nil
}
