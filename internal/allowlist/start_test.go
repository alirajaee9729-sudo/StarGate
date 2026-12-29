package allowlist

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStartLoadsInitialConfigAndWatchesUpdates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "allowlist.json")
	if err := os.WriteFile(path, []byte(`{"allowed_ips":["203.0.113.1"]}`), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	store, err := Start(ctx, path, 10*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if !store.Allowed("203.0.113.1") {
		t.Fatal("initial allowlist was not loaded")
	}
	if err := os.WriteFile(path, []byte(`{"allowed_ips":["203.0.113.1","203.0.113.2"]}`), 0600); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if store.Allowed("203.0.113.2") {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("started watcher did not apply updated config")
}
