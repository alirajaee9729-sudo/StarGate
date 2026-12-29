package auth

import (
	"context"
	"testing"
)

func TestAuthenticateWithPolicyRejectsBlockedOrUnavailablePolicy(t *testing.T) {
	db := &fakeRedis{values: map[string]string{"user-radius:alice": "pw", "user:alice": "id", "user-dup:alice": "2"}, errors: map[string]error{}, exists: 0}
	for _, policy := range []AccountPolicy{allowPolicy{allowed: false}, allowPolicy{err: context.DeadlineExceeded}} {
		status, body := AuthenticateWithPolicy(context.Background(), db, policy, "alice", "pw")
		if status != 401 || body != "Error . Sorry: alice" {
			t.Fatalf("got %d %q", status, body)
		}
	}
	status, body := AuthenticateWithPolicy(context.Background(), db, nil, "alice", "pw")
	if status != 500 || body != "Internal Server Error" {
		t.Fatalf("nil policy got %d %q", status, body)
	}
}
