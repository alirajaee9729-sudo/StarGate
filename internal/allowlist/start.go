package allowlist

import (
	"context"
	"time"
)

// Start creates a validated allowlist snapshot and starts its background
// watcher. The caller owns ctx and should cancel it during graceful shutdown.
func Start(ctx context.Context, path string, interval time.Duration) (*Store, error) {
	store, err := New(path)
	if err != nil {
		return nil, err
	}
	go store.Watch(ctx, interval)
	return store, nil
}
