package allowlist

import (
	"context"
	"crypto/sha256"
	"os"
	"time"
)

// Watch reloads a validated allowlist whenever its file contents change.
// The last known-good snapshot remains active if a replacement is invalid.
func (s *Store) Watch(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Zero hash forces one initial reload, covering updates that happen
	// immediately after the watcher goroutine is started.
	var previous [32]byte

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			raw, err := os.ReadFile(s.path)
			if err != nil {
				continue
			}
			current := sha256.Sum256(raw)
			if current == previous {
				continue
			}
			if err := s.Reload(); err == nil {
				previous = current
			}
		}
	}
}
