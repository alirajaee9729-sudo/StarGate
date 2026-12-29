package openvpn

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"time"
)

var ErrOpenVPNStatusSnapshotUnavailable = errors.New("complete OpenVPN status snapshot unavailable")

const maxOpenVPNStatusSnapshotBytes int64 = 4 << 20
const maxOpenVPNStatusReadAttempts = 10

// ReadStatusV3File reads one complete status-v3 snapshot from OpenVPN's
// periodically rewritten status file. It retries empty, partial, or changing
// reads, and returns only a snapshot that parses and whose file metadata stayed
// stable during the read. It does not retain cursors or infer lifecycle events.
// Attempts must be 1..10; retryDelay must be between zero and one second.
func ReadStatusV3File(path string, attempts int, retryDelay time.Duration) (StatusSnapshot, error) {
	if path == "" || attempts < 1 || attempts > maxOpenVPNStatusReadAttempts ||
		retryDelay < 0 || retryDelay > time.Second {
		return StatusSnapshot{}, ErrOpenVPNStatusSnapshotUnavailable
	}

	var lastErr error
	for attempt := 0; attempt < attempts; attempt++ {
		snapshot, err := readStableStatusV3File(path)
		if err == nil {
			return snapshot, nil
		}
		lastErr = err
		if attempt+1 < attempts && retryDelay > 0 {
			time.Sleep(retryDelay)
		}
	}
	return StatusSnapshot{}, fmt.Errorf("%w: %v", ErrOpenVPNStatusSnapshotUnavailable, lastErr)
}

func readStableStatusV3File(path string) (StatusSnapshot, error) {
	f, err := os.Open(path)
	if err != nil {
		return StatusSnapshot{}, err
	}
	defer f.Close()

	before, err := f.Stat()
	if err != nil {
		return StatusSnapshot{}, err
	}
	if !before.Mode().IsRegular() || before.Size() <= 0 || before.Size() > maxOpenVPNStatusSnapshotBytes {
		return StatusSnapshot{}, ErrInvalidOpenVPNStatusV3
	}

	data, err := io.ReadAll(io.LimitReader(f, maxOpenVPNStatusSnapshotBytes+1))
	if err != nil {
		return StatusSnapshot{}, err
	}
	if int64(len(data)) > maxOpenVPNStatusSnapshotBytes {
		return StatusSnapshot{}, ErrInvalidOpenVPNStatusV3
	}

	afterFD, err := f.Stat()
	if err != nil {
		return StatusSnapshot{}, err
	}
	afterPath, err := os.Stat(path)
	if err != nil {
		return StatusSnapshot{}, err
	}
	if !os.SameFile(before, afterFD) || !os.SameFile(afterFD, afterPath) ||
		before.Size() != afterFD.Size() || !before.ModTime().Equal(afterFD.ModTime()) ||
		int64(len(data)) != afterFD.Size() {
		return StatusSnapshot{}, ErrInvalidOpenVPNStatusV3
	}

	return ParseStatusV3(bytes.NewReader(data))
}
