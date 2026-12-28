package openvpn

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestReadStatusV3FileParsesCompleteSnapshot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "server.status")
	if err := os.WriteFile(path, []byte(statusV3Fixture), 0600); err != nil {
		t.Fatal(err)
	}

	snapshot, err := ReadStatusV3File(path, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.ServerTime != 1798345460 || len(snapshot.Clients) != 2 {
		t.Fatalf("unexpected snapshot: server_time=%d clients=%d", snapshot.ServerTime, len(snapshot.Clients))
	}
}

func TestReadStatusV3FileRetriesIncompleteSnapshot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "server.status")
	if err := os.WriteFile(path, []byte("TITLE\tOpenVPN 2.6.19\nTIME\tpartial"), 0600); err != nil {
		t.Fatal(err)
	}

	// Replace the deliberately incomplete first observation before the second
	// bounded attempt. This models OpenVPN's truncate/rewrite window.
	timer := time.AfterFunc(15*time.Millisecond, func() {
		_ = os.WriteFile(path, []byte(statusV3Fixture), 0600)
	})
	defer timer.Stop()

	snapshot, err := ReadStatusV3File(path, 5, 40*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Clients) != 2 {
		t.Fatalf("expected complete snapshot after retry, got %d clients", len(snapshot.Clients))
	}
}

func TestReadStatusV3FileRetriesLongTruncateWindow(t *testing.T) {
	path := filepath.Join(t.TempDir(), "server.status")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}

	// Model a longer truncate/rewrite window: the complete snapshot appears
	// after the first retry interval. The default CLI policy must tolerate it.
	timer := time.AfterFunc(1500*time.Millisecond, func() {
		_ = os.WriteFile(path, []byte(statusV3Fixture), 0600)
	})
	defer timer.Stop()

	snapshot, err := ReadStatusV3File(path, 10, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Clients) != 2 {
		t.Fatalf("expected complete snapshot after long retry window, got %d clients", len(snapshot.Clients))
	}
}

func TestReadStatusV3FileFailsClosedAfterBoundedRetries(t *testing.T) {
	path := filepath.Join(t.TempDir(), "server.status")
	if err := os.WriteFile(path, []byte("incomplete"), 0600); err != nil {
		t.Fatal(err)
	}

	_, err := ReadStatusV3File(path, 3, time.Millisecond)
	if !errors.Is(err, ErrOpenVPNStatusSnapshotUnavailable) {
		t.Fatalf("expected bounded unavailable error, got %v", err)
	}
}

func TestReadStatusV3FileRejectsOversizedSnapshot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "server.status")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(maxOpenVPNStatusSnapshotBytes + 1); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	_, err = ReadStatusV3File(path, 1, 0)
	if !errors.Is(err, ErrOpenVPNStatusSnapshotUnavailable) {
		t.Fatalf("expected oversized snapshot rejection, got %v", err)
	}
}

func TestReadStatusV3FileRejectsInvalidRetryPolicy(t *testing.T) {
	for _, tc := range []struct {
		path     string
		attempts int
		delay    time.Duration
	}{
		{"", 1, 0},
		{"/tmp/status", 0, 0},
		{"/tmp/status", maxOpenVPNStatusReadAttempts + 1, 0},
		{"/tmp/status", 1, -time.Millisecond},
		{"/tmp/status", 1, time.Second + time.Millisecond},
	} {
		if _, err := ReadStatusV3File(tc.path, tc.attempts, tc.delay); !errors.Is(err, ErrOpenVPNStatusSnapshotUnavailable) {
			t.Fatalf("invalid policy accepted: %+v, err=%v", tc, err)
		}
	}
}
