package allowlist

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func writeConfig(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestDynamicReload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "allowlist.json")
	writeConfig(t, path, `{"allowed_ips":["192.0.2.10"]}`)
	s, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	if !s.Allowed("192.0.2.10") {
		t.Fatal("initial IP should be allowed")
	}
	writeConfig(t, path, `{"allowed_ips":["198.51.100.20"]}`)
	if err := s.Reload(); err != nil {
		t.Fatal(err)
	}
	if s.Allowed("192.0.2.10") || !s.Allowed("198.51.100.20") {
		t.Fatal("reload did not atomically replace IP set")
	}
}

func TestInvalidReloadKeepsLastGoodSnapshot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "allowlist.json")
	writeConfig(t, path, `{"allowed_ips":["192.0.2.10"]}`)
	s, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	writeConfig(t, path, `{"allowed_ips":["not-an-ip"]}`)
	if err := s.Reload(); err == nil {
		t.Fatal("expected invalid config error")
	}
	if !s.Allowed("192.0.2.10") {
		t.Fatal("invalid reload must preserve last good snapshot")
	}
}

func TestMiddleware(t *testing.T) {
	path := filepath.Join(t.TempDir(), "allowlist.json")
	writeConfig(t, path, `{"allowed_ips":["192.0.2.10"]}`)
	s, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	hit := false
	h := s.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hit = true; w.WriteHeader(http.StatusNoContent) }))
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	req.RemoteAddr = "192.0.2.10:43210"
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if !hit || rr.Code != http.StatusNoContent {
		t.Fatal("allowed request did not reach handler")
	}
	hit = false
	req.RemoteAddr = "203.0.113.8:43210"
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if hit || rr.Code != http.StatusForbidden {
		t.Fatal("denied request was not rejected")
	}
}

func TestReadConfigAcceptsTwentyDistinctIPv4Addresses(t *testing.T) {
	body := `{"allowed_ips":["192.0.2.1","192.0.2.2","192.0.2.3","192.0.2.4","192.0.2.5","192.0.2.6","192.0.2.7","192.0.2.8","192.0.2.9","192.0.2.10","192.0.2.11","192.0.2.12","192.0.2.13","192.0.2.14","192.0.2.15","192.0.2.16","192.0.2.17","192.0.2.18","192.0.2.19","192.0.2.20"]}`
	got, err := readConfig([]byte(body))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 20 {
		t.Fatalf("got %d entries, want 20", len(got))
	}
}

func TestReadConfigEmptyListDeniesAll(t *testing.T) {
	got, err := readConfig([]byte(`{"allowed_ips":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("got %d entries, want 0", len(got))
	}
}

func TestReadConfigRejectsInvalidDocuments(t *testing.T) {
	cases := []string{
		`{"allowed_ips":["192.0.2.1","192.0.2.1"]}`,
		`{"allowed_ips":["2001:db8::1"]}`,
		`{"allowed_ips":["192.0.2.01"]}`,
		`{"allowed_ips":["bad"]}`,
		`{"allowed_ips":["192.0.2.1"],"unexpected":true}`,
		`{"allowed_ips":[]} {"allowed_ips":["192.0.2.1"]}`,
	}
	for _, body := range cases {
		if _, err := readConfig([]byte(body)); err == nil {
			t.Errorf("accepted invalid config: %s", body)
		}
	}
}

func TestConcurrentReadAndReload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "allowlist.json")
	writeConfig(t, path, `{"allowed_ips":["192.0.2.10"]}`)
	s, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 500; j++ {
				_ = s.Allowed("192.0.2.10")
			}
		}()
	}
	for i := 0; i < 20; i++ {
		writeConfig(t, path, `{"allowed_ips":["192.0.2.10","192.0.2.11"]}`)
		if err := s.Reload(); err != nil {
			t.Fatal(err)
		}
		writeConfig(t, path, `{"allowed_ips":["192.0.2.11"]}`)
		if err := s.Reload(); err != nil {
			t.Fatal(err)
		}
	}
	wg.Wait()
}
