package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type allowPolicy struct {
	allowed bool
	err     error
}

func (p allowPolicy) Allows(context.Context, string) (bool, error) { return p.allowed, p.err }

type httpRedis struct {
	values map[string]string
	exists int64
	count  int64
	errs   map[string]error
}

func (f httpRedis) Get(_ context.Context, k string) (string, error) { return f.values[k], f.errs[k] }
func (f httpRedis) Exists(context.Context, string) int64            { return f.exists }
func (f httpRedis) SCard(context.Context, string) int64             { return f.count }
func TestHTTPHandlerRouteAndDecision(t *testing.T) {
	db := httpRedis{values: map[string]string{"user-radius:u": "pw", "user:u": "id"}, errs: map[string]error{}, exists: 0}
	h := HTTPHandler{Redis: db, Policy: allowPolicy{allowed: true}}
	req := httptest.NewRequest(http.MethodPost, "/ovs_auth_user_pass", strings.NewReader(`{"rule":"ovs_auth_user_pass","username":"u","password":"pw"}`))
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 200 || !strings.Contains(rr.Body.String(), "success . IS welcome: u") {
		t.Fatalf("unexpected response %d %q", rr.Code, rr.Body.String())
	}
	req = httptest.NewRequest(http.MethodGet, "/ovs_auth_user_pass", nil)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 405 {
		t.Fatalf("method status %d", rr.Code)
	}
	req = httptest.NewRequest(http.MethodPost, "/wrong", nil)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 404 {
		t.Fatalf("path status %d", rr.Code)
	}
}
func TestHTTPHandlerLegacyAuthapiAlias(t *testing.T) {
	db := httpRedis{values: map[string]string{"user-radius:u": "pw", "user:u": "id"}, errs: map[string]error{}, exists: 0}
	h := HTTPHandler{Redis: db, Policy: allowPolicy{allowed: true}}
	req := httptest.NewRequest(http.MethodPost, "/authapi", strings.NewReader(`{"rule":"ovs_auth_user_pass","username":"u","password":"pw"}`))
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || rr.Body.String() != "success . IS welcome: u" {
		t.Fatalf("legacy /authapi alias failed: status=%d body=%q", rr.Code, rr.Body.String())
	}
}

func TestHTTPHandlerMalformedAndAuthError(t *testing.T) {
	h := HTTPHandler{Redis: httpRedis{values: map[string]string{}, errs: map[string]error{}}, Policy: allowPolicy{allowed: true}}
	req := httptest.NewRequest(http.MethodPost, "/ovs_auth_user_pass", strings.NewReader("{"))
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 400 {
		t.Fatalf("malformed status %d", rr.Code)
	}
	h.Redis = httpRedis{values: map[string]string{"user-radius:u": "wrong"}, errs: map[string]error{}}
	req = httptest.NewRequest(http.MethodPost, "/ovs_auth_user_pass", strings.NewReader(`{"rule":"ovs_auth_user_pass","username":"u","password":"pw"}`))
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 401 {
		t.Fatalf("denial status %d", rr.Code)
	}
	if rr.Body.String() != "Error . Sorry: u\n" {
		t.Fatalf("legacy denial body mismatch: %q", rr.Body.String())
	}
	if got := rr.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/plain") {
		t.Fatalf("legacy denial content type mismatch: %q", got)
	}
}

func TestHTTPHandlerMatchesSingleDecodeAndRuleGate(t *testing.T) {
	db := httpRedis{values: map[string]string{"user-radius:u": "pw", "user:u": "id"}, errs: map[string]error{}, exists: 0}
	h := HTTPHandler{Redis: db, Policy: allowPolicy{allowed: true}}

	// The legacy decoder consumes one JSON value and does not perform a
	// second decode to reject trailing bytes.
	req := httptest.NewRequest(http.MethodPost, "/ovs_auth_user_pass", strings.NewReader(`{"rule":"ovs_auth_user_pass","username":"u","password":"pw"} trailing`))
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || rr.Body.String() != "success . IS welcome: u" {
		t.Fatalf("single-decode behavior changed: status=%d body=%q", rr.Code, rr.Body.String())
	}

	// Rule is checked by the legacy handler after decoding.
	req = httptest.NewRequest(http.MethodPost, "/ovs_auth_user_pass", strings.NewReader(`{"rule":"wrong","username":"u","password":"pw"}`))
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("wrong rule status=%d", rr.Code)
	}
}
