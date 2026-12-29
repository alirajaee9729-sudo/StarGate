package nodeagent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
)

// UnifiedSpool is a crash-safe, disk-backed outbox for shadow events.
// A file is removed only after OpenGate has acknowledged the event.
type UnifiedSpool struct {
	Dir    string
	Limits SpoolLimits
}

// SpoolLimits bounds durable queued data. Zero means unlimited only when
// explicitly supplied through NewUnifiedSpoolWithLimits.
type SpoolLimits struct {
	MaxBytes  int64
	MaxEvents int64
}

const (
	DefaultSpoolMaxBytes  int64 = 512 << 20 // 512 MiB
	DefaultSpoolMaxEvents int64 = 100000
)

var (
	ErrSpoolConflict = errors.New("spool event id already exists with different payload")
	ErrSpoolCorrupt  = errors.New("spool contains an invalid event")
	ErrSpoolFull     = errors.New("spool capacity limit reached; event retained by caller for retry")
)

func NewUnifiedSpool(dir string) (*UnifiedSpool, error) {
	return NewUnifiedSpoolWithLimits(dir, SpoolLimits{MaxBytes: DefaultSpoolMaxBytes, MaxEvents: DefaultSpoolMaxEvents})
}

func NewUnifiedSpoolWithLimits(dir string, limits SpoolLimits) (*UnifiedSpool, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, errors.New("spool directory is required")
	}
	if limits.MaxBytes < 0 || limits.MaxEvents < 0 {
		return nil, errors.New("spool limits cannot be negative")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("spool path must be a real directory")
	}
	if err := os.Chmod(dir, 0700); err != nil {
		return nil, err
	}
	return &UnifiedSpool{Dir: dir, Limits: limits}, nil
}

func (s *UnifiedSpool) eventPath(e UnifiedEvent) string {
	return filepath.Join(s.Dir, e.EventID+".json")
}

func eventOrderRank(eventType string) int {
	return map[string]int{"start": 0, "interim": 1, "heartbeat": 2, "stop": 3}[eventType]
}

// acquireMutationLock serializes enqueue, pending recovery and ACK removal
// across processes. It is separate from the sender lock so producers can
// enqueue while a single drainer is delivering events.
func (s *UnifiedSpool) acquireMutationLock() (func(), error) {
	if s == nil || s.Dir == "" {
		return nil, errors.New("unified spool is not initialized")
	}
	path := filepath.Join(s.Dir, ".spool.lock")
	fd, err := syscall.Open(path, syscall.O_CREAT|syscall.O_RDWR|syscall.O_CLOEXEC|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		if errors.Is(err, syscall.ELOOP) {
			return nil, ErrInvalidSpoolLockPath
		}
		return nil, err
	}
	f := os.NewFile(uintptr(fd), path)
	var st syscall.Stat_t
	if err := syscall.Fstat(fd, &st); err != nil {
		_ = f.Close()
		return nil, err
	}
	if st.Mode&syscall.S_IFMT != syscall.S_IFREG || st.Nlink != 1 {
		_ = f.Close()
		return nil, ErrInvalidSpoolLockPath
	}
	if err := f.Chmod(0600); err != nil {
		_ = f.Close()
		return nil, err
	}
	if err := syscall.Flock(fd, syscall.LOCK_EX); err != nil {
		_ = f.Close()
		return nil, err
	}
	return func() { _ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN); _ = f.Close() }, nil
}

func (s *UnifiedSpool) usageLocked() (events, bytes int64, err error) {
	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		return 0, 0, err
	}
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		path := filepath.Join(s.Dir, entry.Name())
		info, statErr := os.Lstat(path)
		if statErr != nil {
			return 0, 0, statErr
		}
		if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
			return 0, 0, ErrSpoolCorrupt
		}
		events++
		bytes += info.Size()
	}
	return events, bytes, nil
}

// Usage reports durable queue files only; temporary files are serialized and
// removed by Pending recovery before they can accumulate across restarts.
func (s *UnifiedSpool) Usage() (events, bytes int64, err error) {
	release, err := s.acquireMutationLock()
	if err != nil {
		return 0, 0, err
	}
	defer release()
	return s.usageLocked()
}

// SpoolStatus is a point-in-time, read-only view of durable queue pressure.
// OldestEventTime is the minimum source EventTime; it is not a trusted wall
// clock when a protocol source clock is known to regress.
type SpoolStatus struct {
	QueuedEvents     int64
	QueuedBytes      int64
	OldestEventTime  int64
	OldestEventAge   time.Duration
	MaxEvents        int64
	MaxBytes         int64
	EventCapacityPct float64
	ByteCapacityPct  float64
	NearCapacity     bool
}

// Status returns queue size and age indicators without changing queue data.
// The caller supplies now so monitoring and tests use an explicit clock.
func (s *UnifiedSpool) Status(now time.Time) (SpoolStatus, error) {
	release, err := s.acquireMutationLock()
	if err != nil {
		return SpoolStatus{}, err
	}
	defer release()
	count, usedBytes, err := s.usageLocked()
	if err != nil {
		return SpoolStatus{}, err
	}
	status := SpoolStatus{QueuedEvents: count, QueuedBytes: usedBytes, MaxEvents: s.Limits.MaxEvents, MaxBytes: s.Limits.MaxBytes}
	if count > 0 {
		entries, err := os.ReadDir(s.Dir)
		if err != nil {
			return SpoolStatus{}, err
		}
		oldestSet := false
		for _, entry := range entries {
			if !strings.HasSuffix(entry.Name(), ".json") {
				continue
			}
			path := filepath.Join(s.Dir, entry.Name())
			info, err := os.Lstat(path)
			if err != nil {
				return SpoolStatus{}, err
			}
			if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
				return SpoolStatus{}, ErrSpoolCorrupt
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return SpoolStatus{}, err
			}
			var event UnifiedEvent
			if json.Unmarshal(data, &event) != nil || event.Validate() != nil || entry.Name() != filepath.Base(s.eventPath(event)) {
				return SpoolStatus{}, fmt.Errorf("%w: %s", ErrSpoolCorrupt, entry.Name())
			}
			if !oldestSet || event.EventTime < status.OldestEventTime {
				status.OldestEventTime = event.EventTime
				oldestSet = true
			}
		}
		if oldestSet {
			age := now.Sub(time.Unix(status.OldestEventTime, 0))
			if age > 0 {
				status.OldestEventAge = age
			}
		}
	}
	if s.Limits.MaxEvents > 0 {
		status.EventCapacityPct = float64(count) * 100 / float64(s.Limits.MaxEvents)
	}
	if s.Limits.MaxBytes > 0 {
		status.ByteCapacityPct = float64(usedBytes) * 100 / float64(s.Limits.MaxBytes)
	}
	status.NearCapacity = status.EventCapacityPct >= 80 || status.ByteCapacityPct >= 80
	return status, nil
}

// Enqueue writes and fsyncs a temporary file, links it into the queue without
// replacing an existing event, then fsyncs the directory entry.
func (s *UnifiedSpool) Enqueue(e UnifiedEvent) error {
	if s == nil || s.Dir == "" {
		return errors.New("unified spool is not initialized")
	}
	if err := e.Validate(); err != nil {
		return err
	}
	release, err := s.acquireMutationLock()
	if err != nil {
		return err
	}
	defer release()
	payload, err := json.Marshal(e)
	if err != nil {
		return err
	}
	finalPath := s.eventPath(e)
	if existing, readErr := os.ReadFile(finalPath); readErr == nil {
		if !bytes.Equal(existing, payload) {
			return ErrSpoolConflict
		}
		return nil
	} else if !errors.Is(readErr, os.ErrNotExist) {
		return readErr
	}
	events, usedBytes, err := s.usageLocked()
	if err != nil {
		return err
	}
	if (s.Limits.MaxEvents > 0 && events+1 > s.Limits.MaxEvents) || (s.Limits.MaxBytes > 0 && usedBytes+int64(len(payload)) > s.Limits.MaxBytes) {
		return ErrSpoolFull
	}
	tmp, err := os.CreateTemp(s.Dir, ".pending-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(payload); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Link(tmpName, finalPath); err != nil {
		if errors.Is(err, os.ErrExist) {
			existing, readErr := os.ReadFile(finalPath)
			if readErr != nil {
				return readErr
			}
			if !bytes.Equal(existing, payload) {
				return ErrSpoolConflict
			}
			return nil
		}
		return err
	}
	return syncDirectory(s.Dir)
}

// Pending returns queued events in event-time order. Corrupt entries fail
// closed; they are never silently skipped or deleted.
func (s *UnifiedSpool) Pending() ([]UnifiedEvent, error) {
	if s == nil || s.Dir == "" {
		return nil, errors.New("unified spool is not initialized")
	}
	release, err := s.acquireMutationLock()
	if err != nil {
		return nil, err
	}
	defer release()
	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	removedTemps := false
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".pending-") {
			path := filepath.Join(s.Dir, entry.Name())
			info, statErr := os.Lstat(path)
			if statErr != nil {
				return nil, statErr
			}
			if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
				return nil, ErrSpoolCorrupt
			}
			if err := os.Remove(path); err != nil {
				return nil, err
			}
			removedTemps = true
			continue
		}
		if entry.IsDir() {
			continue
		}
		if strings.HasSuffix(entry.Name(), ".json") {
			names = append(names, entry.Name())
		}
	}
	if removedTemps {
		if err := syncDirectory(s.Dir); err != nil {
			return nil, err
		}
	}
	sort.Strings(names)
	out := make([]UnifiedEvent, 0, len(names))
	for _, name := range names {
		path := filepath.Join(s.Dir, name)
		info, err := os.Lstat(path)
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("%w: non-regular queue entry", ErrSpoolCorrupt)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		var event UnifiedEvent
		decErr := json.Unmarshal(data, &event)
		if decErr != nil || event.Validate() != nil || name != filepath.Base(s.eventPath(event)) {
			return nil, fmt.Errorf("%w: %s", ErrSpoolCorrupt, name)
		}
		out = append(out, event)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		// Preserve a session's lifecycle before considering wall-clock time.
		// Source clocks can move backwards; allowing a Stop with an earlier
		// timestamp to precede its Start would make delivery unrecoverable.
		if a.SessionUUID == b.SessionUUID {
			ra, rb := eventOrderRank(a.Type), eventOrderRank(b.Type)
			if ra != rb {
				return ra < rb
			}
			// Interim/heartbeat counters are cumulative. Order them monotonically
			// even when source timestamps have equal or regressed values.
			if a.InputBytes != b.InputBytes {
				return a.InputBytes < b.InputBytes
			}
			if a.OutputBytes != b.OutputBytes {
				return a.OutputBytes < b.OutputBytes
			}
			if a.EventTime != b.EventTime {
				return a.EventTime < b.EventTime
			}
			return a.EventID < b.EventID
		}
		if a.EventTime != b.EventTime {
			return a.EventTime < b.EventTime
		}
		if a.SessionUUID != b.SessionUUID {
			return a.SessionUUID < b.SessionUUID
		}
		return a.EventID < b.EventID
	})
	return out, nil
}

// Ack removes one event only after the caller has received a positive server
// acknowledgement. Directory fsync makes the removal durable.
func (s *UnifiedSpool) Ack(e UnifiedEvent) error {
	if s == nil || s.Dir == "" {
		return errors.New("unified spool is not initialized")
	}
	if err := e.Validate(); err != nil {
		return err
	}
	release, err := s.acquireMutationLock()
	if err != nil {
		return err
	}
	defer release()
	path := s.eventPath(e)
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return ErrSpoolCorrupt
	}
	stored, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	expected, err := json.Marshal(e)
	if err != nil {
		return err
	}
	if !bytes.Equal(stored, expected) {
		return ErrSpoolConflict
	}
	if err := os.Remove(path); err != nil {
		return err
	}
	return syncDirectory(s.Dir)
}

func syncDirectory(path string) error {
	dir, err := os.Open(path)
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}

var (
	ErrSpoolLocked          = errors.New("another unified spool drainer holds the lock")
	ErrInvalidSpoolLockPath = errors.New("invalid unified spool lock path")
)

// acquireDrainLock enforces one active sender per spool directory across
// processes. The lock file is persistent; flock ownership is released by the
// kernel when the process exits, including an unclean crash.
func (s *UnifiedSpool) acquireDrainLock() (func(), error) {
	if s == nil || s.Dir == "" {
		return nil, errors.New("unified spool is not initialized")
	}
	path := filepath.Join(s.Dir, ".drain.lock")
	fd, err := syscall.Open(path, syscall.O_CREAT|syscall.O_RDWR|syscall.O_CLOEXEC|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		if errors.Is(err, syscall.ELOOP) {
			return nil, ErrInvalidSpoolLockPath
		}
		return nil, err
	}
	f := os.NewFile(uintptr(fd), path)
	var st syscall.Stat_t
	if err := syscall.Fstat(fd, &st); err != nil {
		_ = f.Close()
		return nil, err
	}
	if st.Mode&syscall.S_IFMT != syscall.S_IFREG || st.Nlink != 1 {
		_ = f.Close()
		return nil, ErrInvalidSpoolLockPath
	}
	if err := f.Chmod(0600); err != nil {
		_ = f.Close()
		return nil, err
	}
	if err := syscall.Flock(fd, syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {
			return nil, ErrSpoolLocked
		}
		return nil, err
	}
	return func() {
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		_ = f.Close()
	}, nil
}

// DrainUnified sends in deterministic order and acknowledges only after the
// endpoint confirms observation_only=true. Any failure leaves the current and
// later events on disk for a subsequent retry.
func DrainUnified(ctx context.Context, cfg UnifiedConfig, spool *UnifiedSpool) (int, error) {
	release, err := spool.acquireDrainLock()
	if err != nil {
		return 0, err
	}
	defer release()

	events, err := spool.Pending()
	if err != nil {
		return 0, err
	}
	acked := 0
	for _, event := range events {
		if _, err := sendUnifiedWithRetry(ctx, cfg, event, SendUnified); err != nil {
			return acked, err
		}
		if err := spool.Ack(event); err != nil {
			return acked, err
		}
		acked++
	}
	return acked, nil
}
