package statusdb

import "testing"

func TestRecoveredRedisKeys(t *testing.T) {
	profile := "profile-123"
	cases := map[string]string{
		UserKey(profile):          "user:profile-123",
		UserRadiusKey(profile):    "user-radius:profile-123",
		UserDuplicateKey(profile): "user-dup:profile-123",
		OnlineIDKey(profile):      "on-id:profile-123",
		DownUserKey(profile):      "down-user:profile-123",
		OnlineKey(profile):        "on:profile-123",
	}
	if len(cases) != 6 {
		t.Fatalf("expected six recovered Redis key families, got %d", len(cases))
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("key mismatch: got %q want %q", got, want)
		}
	}
}
