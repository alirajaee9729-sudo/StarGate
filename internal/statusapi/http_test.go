package statusapi

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ovl-rebuilt-api/internal/allowlist"
	"ovl-rebuilt-api/internal/protocol"
)

func newTestAllowlist(t *testing.T, ip string) *allowlist.Store {
	t.Helper()
	path := filepath.Join(t.TempDir(), "allowlist.json")
	if err := os.WriteFile(path, []byte(`{"allowed_ips":["`+ip+`"]}`), 0600); err != nil {
		t.Fatal(err)
	}
	s, err := allowlist.New(path)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestRouterRequiresAllowlistedPOSTAndDispatchesOperations(t *testing.T) {
	called := false
	router := Router{Allowlist: newTestAllowlist(t, "192.0.2.1"), Handlers: map[string]OperationHandler{
		protocol.OperationUpClient: OperationHandlerFunc(func(w http.ResponseWriter, _ *http.Request, d protocol.ClientData) {
			called = d.ProfileName == "p"
			w.WriteHeader(http.StatusNoContent)
		}),
	}}
	cases := []struct {
		method, path, body string
		status             int
	}{
		{"GET", "/getstatusapi", "{}", http.StatusMethodNotAllowed},
		{"POST", "/wrong", "{}", http.StatusNotFound},
		{"POST", "/getstatusapi", `{}`, http.StatusOK},
		{"POST", "/getstatusapi", `{"unknown":{}}`, http.StatusBadRequest},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		req.RemoteAddr = "192.0.2.1:1234"
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != tc.status {
			t.Errorf("%s %s => %d want %d", tc.method, tc.path, rec.Code, tc.status)
		}
	}
	req := httptest.NewRequest("POST", "/getstatusapi", strings.NewReader(`{"up_client":{"profile_name":"p"}}`))
	req.RemoteAddr = "192.0.2.1:1234"
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent || !called {
		t.Fatalf("valid request failed: status=%d called=%v", rec.Code, called)
	}

	trailing := httptest.NewRequest("POST", "/getstatusapi", strings.NewReader(`{"up_client":{"profile_name":"p"}} trailing-data`))
	trailing.RemoteAddr = "192.0.2.1:1234"
	trailingRec := httptest.NewRecorder()
	router.ServeHTTP(trailingRec, trailing)
	if trailingRec.Code != http.StatusNoContent || !called {
		t.Fatalf("single-decode compatibility failed: status=%d called=%v", trailingRec.Code, called)
	}

	upCalled, downCalled := false, false
	multi := Router{Allowlist: newTestAllowlist(t, "192.0.2.1"), Handlers: map[string]OperationHandler{
		protocol.OperationUpClient:   OperationHandlerFunc(func(http.ResponseWriter, *http.Request, protocol.ClientData) { upCalled = true }),
		protocol.OperationDownClient: OperationHandlerFunc(func(http.ResponseWriter, *http.Request, protocol.ClientData) { downCalled = true }),
	}}
	multiReq := httptest.NewRequest("POST", "/getstatusapi", strings.NewReader(`{"up_client":{},"down_client":{}}`))
	multiReq.RemoteAddr = "192.0.2.1:1234"
	multiRec := httptest.NewRecorder()
	multi.ServeHTTP(multiRec, multiReq)
	if multiRec.Code != http.StatusOK || !upCalled || !downCalled {
		t.Fatalf("multi-operation dispatch failed: status=%d up=%v down=%v", multiRec.Code, upCalled, downCalled)
	}
}

func TestRouterAcceptsFlatRulePayloadFromOpenVPNScripts(t *testing.T) {
	called := false
	router := Router{Allowlist: newTestAllowlist(t, "192.0.2.1"), Handlers: map[string]OperationHandler{
		protocol.OperationUpClientRadius: OperationHandlerFunc(func(w http.ResponseWriter, _ *http.Request, d protocol.ClientData) {
			called = d.ProfileName == "client-a" && d.Server == "ger2" && d.IP == "10.2.0.2" && d.Rule == protocol.OperationUpClientRadius
			w.Write([]byte("success"))
		}),
	}}
	req := httptest.NewRequest(http.MethodPost, "/getstatusapi", strings.NewReader(`{"profile_name":"client-a","server":"ger2","ip":"10.2.0.2","rule":"up_client_radius"}`))
	req.RemoteAddr = "192.0.2.1:1234"
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.String() != "success" || !called {
		t.Fatalf("flat OpenVPN payload failed: status=%d body=%q called=%v", rec.Code, rec.Body.String(), called)
	}
}

func TestRouterRejectsUnlistedPeer(t *testing.T) {
	router := Router{Allowlist: newTestAllowlist(t, "192.0.2.2"), Handlers: map[string]OperationHandler{}}
	req := httptest.NewRequest("POST", "/getstatusapi", strings.NewReader(`{"up_client":{}}`))
	req.RemoteAddr = "198.51.100.2:1"
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("got %d", rec.Code)
	}
}

func TestRouterDispatchesShadowEndpointToPerNodeGuard(t *testing.T) {
	called := false
	shadow := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusAccepted)
	})
	router := Router{Allowlist: newTestAllowlist(t, "192.0.2.1"), ShadowHandler: shadow}
	req := httptest.NewRequest(http.MethodPost, "/internal/accounting/shadow", strings.NewReader("{}"))
	req.RemoteAddr = "192.0.2.1:1234"
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusAccepted || !called {
		t.Fatalf("shadow route failed: status=%d called=%v", rec.Code, called)
	}

	called = false
	req = httptest.NewRequest(http.MethodPost, "/internal/accounting/shadow", strings.NewReader("{}"))
	req.RemoteAddr = "198.51.100.2:1234"
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusAccepted || !called {
		t.Fatalf("shadow route should delegate to per-node CIDR/signature guard: status=%d called=%v", rec.Code, called)
	}
}

func TestRouterDispatchesUnifiedShadowEndpointSeparately(t *testing.T) {
	called := false
	unified := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusAccepted)
	})
	router := Router{Allowlist: newTestAllowlist(t, "192.0.2.1"), UnifiedShadowHandler: unified}
	req := httptest.NewRequest(http.MethodPost, "/internal/unified/session-event", strings.NewReader("{}"))
	req.RemoteAddr = "198.51.100.2:1234"
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusAccepted || !called {
		t.Fatalf("unified shadow route failed: status=%d called=%v", rec.Code, called)
	}
}
