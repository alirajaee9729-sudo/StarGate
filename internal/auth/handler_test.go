package auth

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"testing"
)

type fakeRedis struct {
	values map[string]string
	errors map[string]error
	exists int64
	count  int64
	calls  []string
}

func (f *fakeRedis) Get(_ context.Context, key string) (string, error) {
	f.calls = append(f.calls, "GET "+key)
	if err := f.errors[key]; err != nil {
		return "", err
	}
	v, ok := f.values[key]
	if !ok {
		return "", ErrKeyNotFound
	}
	return v, nil
}
func (f *fakeRedis) Exists(_ context.Context, key string) int64 {
	f.calls = append(f.calls, "EXISTS "+key)
	return f.exists
}
func (f *fakeRedis) SCard(_ context.Context, key string) int64 {
	f.calls = append(f.calls, "SCARD "+key)
	return f.count
}

func goodRedis() *fakeRedis {
	return &fakeRedis{values: map[string]string{"user-radius:alice": "pw", "user:alice": "cust-1", "user-dup:alice": "3"}, errors: map[string]error{}, exists: 1, count: 1}
}

func TestAuthenticateWelcomeWhenOnlineSetMissing(t *testing.T) {
	db := goodRedis()
	db.exists = 0
	status, body := Authenticate(context.Background(), db, "alice", "pw")
	if status != http.StatusOK || body != "success . IS welcome: alice" {
		t.Fatalf("got %d %q", status, body)
	}
	want := []string{"GET user-radius:alice", "GET user:alice", "EXISTS on-id:alice"}
	if !reflect.DeepEqual(db.calls, want) {
		t.Fatalf("calls %v want %v", db.calls, want)
	}
}

func TestAuthenticateDuplicateLimitBranches(t *testing.T) {
	cases := []struct {
		count      int64
		wantStatus int
		wantBody   string
	}{{2, http.StatusOK, "success . IS welcome: alice"}, {3, http.StatusUnauthorized, "Error . Sorry: alice"}, {4, http.StatusUnauthorized, "Error . Sorry: alice"}}
	for _, tc := range cases {
		db := goodRedis()
		db.count = tc.count
		status, body := Authenticate(context.Background(), db, "alice", "pw")
		if status != tc.wantStatus || body != tc.wantBody {
			t.Errorf("count %d got %d %q", tc.count, status, body)
		}
	}
}

func TestAuthenticatePasswordAndRedisFailures(t *testing.T) {
	tests := []struct {
		name     string
		db       *fakeRedis
		password string
		status   int
		body     string
	}{
		{"wrong password", goodRedis(), "bad", http.StatusUnauthorized, "Error . Sorry: alice"},
		{"radius key missing", func() *fakeRedis { d := goodRedis(); delete(d.values, "user-radius:alice"); return d }(), "", http.StatusInternalServerError, "Internal Server Error"},
		{"radius unavailable", func() *fakeRedis {
			d := goodRedis()
			d.errors["user-radius:alice"] = errors.New("redis unavailable")
			return d
		}(), "pw", http.StatusInternalServerError, "Internal Server Error"},
		{"user missing", func() *fakeRedis { d := goodRedis(); delete(d.values, "user:alice"); return d }(), "pw", http.StatusUnauthorized, "Error . Sorry: alice"},
		{"duplicate key missing", func() *fakeRedis { d := goodRedis(); delete(d.values, "user-dup:alice"); return d }(), "pw", http.StatusInternalServerError, "Duplication limit key not found for user:alice"},
		{"duplicate parse error", func() *fakeRedis { d := goodRedis(); d.values["user-dup:alice"] = "bad"; return d }(), "pw", http.StatusInternalServerError, "Error parsing duplication limit:"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			status, body := Authenticate(context.Background(), tc.db, "alice", tc.password)
			if status != tc.status || body != tc.body {
				t.Fatalf("got %d %q", status, body)
			}
		})
	}
}

func TestRedisClientAdapterRejectsNilClient(t *testing.T) {
	a := RedisClientAdapter{}
	if _, err := a.Get(context.Background(), "x"); err == nil {
		t.Fatal("Get should reject nil client")
	}
	if got := a.Exists(context.Background(), "x"); got != 0 {
		t.Fatalf("Exists = %d", got)
	}
	if got := a.SCard(context.Background(), "x"); got != 0 {
		t.Fatalf("SCard = %d", got)
	}
}
