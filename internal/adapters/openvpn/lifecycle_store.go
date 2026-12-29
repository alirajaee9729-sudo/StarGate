package openvpn

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"

	"ovl-rebuilt-api/internal/nodeagent"
)

var ErrInvalidOpenVPNLifecycleStore = errors.New("invalid OpenVPN lifecycle store")

// LifecycleStore commits generated events to the existing durable unified
// spool before atomically advancing the checkpoint. Replaying after a crash
// is safe because spool Enqueue is idempotent for identical EventID+payload.
// This type performs no polling, sending, timer scheduling, or live I/O.
type LifecycleStore struct {
	CheckpointPath string
	Spool          *nodeagent.UnifiedSpool
	saveCheckpoint func(LifecycleCheckpoint) error    // injectable only by package tests
	enqueueEvent   func(nodeagent.UnifiedEvent) error // injectable only by package tests
}

func NewLifecycleStore(checkpointPath string, spool *nodeagent.UnifiedSpool) (*LifecycleStore, error) {
	if checkpointPath == "" || spool == nil || spool.Dir == "" {
		return nil, ErrInvalidOpenVPNLifecycleStore
	}
	if filepath.Clean(checkpointPath) == filepath.Clean(spool.Dir) {
		return nil, ErrInvalidOpenVPNLifecycleStore
	}
	if err := os.MkdirAll(filepath.Dir(checkpointPath), 0700); err != nil {
		return nil, err
	}
	return &LifecycleStore{CheckpointPath: checkpointPath, Spool: spool}, nil
}

// Process serializes one complete snapshot transition across processes.
// Events are durably enqueued first; only then is the checkpoint advanced.
func (s *LifecycleStore) Process(nodeUUID, nodeSlug, daemonEpoch string, snapshot StatusSnapshot, policy LifecyclePolicy) ([]UnifiedEvent, error) {
	if s == nil || s.CheckpointPath == "" || s.Spool == nil {
		return nil, ErrInvalidOpenVPNLifecycleStore
	}
	unlock, err := s.lock()
	if err != nil {
		return nil, err
	}
	defer unlock()
	previous, err := s.load()
	if err != nil {
		return nil, err
	}
	events, next, err := BuildLifecycleBatch(nodeUUID, nodeSlug, daemonEpoch, snapshot, previous, policy)
	if err != nil {
		return nil, err
	}
	enqueue := s.enqueueEvent
	if enqueue == nil {
		enqueue = s.Spool.Enqueue
	}
	for _, event := range events {
		queued := nodeagent.UnifiedEvent{EventID: event.EventID, SessionUUID: event.SessionUUID, Protocol: event.Protocol, ExternalSessionID: event.ExternalSessionID, Username: event.Username, Type: event.Type, EventTime: event.EventTime, InputBytes: event.InputBytes, OutputBytes: event.OutputBytes}
		if err := enqueue(queued); err != nil {
			return nil, fmt.Errorf("enqueue OpenVPN lifecycle event: %w", err)
		}
	}
	save := s.saveCheckpoint
	if save == nil {
		save = s.save
	}
	if err := save(next); err != nil {
		return nil, err
	}
	return events, nil
}

func (s *LifecycleStore) load() (LifecycleCheckpoint, error) {
	info, err := os.Lstat(s.CheckpointPath)
	if errors.Is(err, os.ErrNotExist) {
		return LifecycleCheckpoint{}, nil
	}
	if err != nil {
		return LifecycleCheckpoint{}, err
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 || info.Size() > 4<<20 || info.Mode().Perm()&0077 != 0 {
		return LifecycleCheckpoint{}, ErrInvalidOpenVPNLifecycleStore
	}
	data, err := os.ReadFile(s.CheckpointPath)
	if err != nil {
		return LifecycleCheckpoint{}, err
	}
	var cp LifecycleCheckpoint
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cp); err != nil {
		return LifecycleCheckpoint{}, ErrInvalidOpenVPNLifecycleStore
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return LifecycleCheckpoint{}, ErrInvalidOpenVPNLifecycleStore
	}
	if cp.NodeUUID == "" || cp.DaemonEpoch == "" || !validOpenVPNDaemonEpoch(cp.DaemonEpoch) || cp.LastSnapshotAt < 1 || cp.SnapshotDigest == "" || len(cp.SnapshotDigest) != 64 || cp.Sessions == nil {
		return LifecycleCheckpoint{}, ErrInvalidOpenVPNLifecycleStore
	}
	for key, session := range cp.Sessions {
		if key == "" || key != session.SessionUUID || session.ExternalSessionID == "" || session.Username == "" || session.LastSeenAt < 1 || session.MissedSnapshots > 10 {
			return LifecycleCheckpoint{}, ErrInvalidOpenVPNLifecycleStore
		}
	}
	return cp, nil
}

func (s *LifecycleStore) save(cp LifecycleCheckpoint) error {
	if err := os.MkdirAll(filepath.Dir(s.CheckpointPath), 0700); err != nil {
		return err
	}
	payload, err := json.Marshal(cp)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.CheckpointPath), ".openvpn-checkpoint-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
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
	if err := os.Rename(tmpPath, s.CheckpointPath); err != nil {
		return err
	}
	dir, err := os.Open(filepath.Dir(s.CheckpointPath))
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}

func (s *LifecycleStore) lock() (func(), error) {
	if s == nil || s.CheckpointPath == "" {
		return nil, ErrInvalidOpenVPNLifecycleStore
	}
	path := s.CheckpointPath + ".lock"
	fd, err := syscall.Open(path, syscall.O_CREAT|syscall.O_RDWR|syscall.O_CLOEXEC|syscall.O_NOFOLLOW, 0600)
	if err != nil {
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
		return nil, ErrInvalidOpenVPNLifecycleStore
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
