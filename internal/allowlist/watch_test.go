package allowlist

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWatchReloadsArbitraryNumberOfIPs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "allowlist.json")
	if err := os.WriteFile(path, []byte(`{"allowed_ips":["185.129.203.147"]}`), 0600); err != nil {
		t.Fatal(err)
	}
	store, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go store.Watch(ctx, 10*time.Millisecond)

	const updated = `{"allowed_ips":["185.129.203.147","185.129.203.143","185.129.203.148","192.0.2.10","192.0.2.11","192.0.2.12","192.0.2.13","192.0.2.14","192.0.2.15","192.0.2.16"]}`
	if err := os.WriteFile(path, []byte(updated), 0600); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if store.Allowed("192.0.2.16") {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("watcher did not load the 10-IP configuration")
}

func TestWatchKeepsLastKnownGoodSnapshot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "allowlist.json")
	if err := os.WriteFile(path, []byte(`{"allowed_ips":["185.129.203.147"]}`), 0600); err != nil {
		t.Fatal(err)
	}
	store, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go store.Watch(ctx, 10*time.Millisecond)
	if err := os.WriteFile(path, []byte(`{"allowed_ips":["not-an-ip"]}`), 0600); err != nil {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond)
	if !store.Allowed("185.129.203.147") {
		t.Fatal("invalid update replaced the last known-good snapshot")
	}
}
