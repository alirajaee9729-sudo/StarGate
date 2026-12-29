package epoch

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

var (
	ErrLiveApplyDisabled      = errors.New("WireGuard live apply is disabled")
	ErrKernelSnapshotMismatch = errors.New("WireGuard effective kernel snapshot differs from requested snapshot")
)

type DumpSource interface {
	ReadDump(context.Context, string) (string, error)
}

type ConfigApplyFunc func(context.Context, string, []byte) error

// KernelBackend has no shell runner. Apply is inert unless an executor is explicitly injected.
type KernelBackend struct {
	Interface string
	Source    DumpSource
	ApplyFunc ConfigApplyFunc
}

func (b *KernelBackend) Snapshot(ctx context.Context) ([]byte, error) {
	if b == nil || b.Source == nil || !validInterfaceName(b.Interface) {
		return nil, ErrInvalidKernelDump
	}
	dump, err := b.Source.ReadDump(ctx, b.Interface)
	if err != nil {
		return nil, fmt.Errorf("read WireGuard dump: %w", err)
	}
	snapshot, err := ParseKernelDump(dump)
	if err != nil {
		return nil, err
	}
	return snapshot.CanonicalBytes()
}

func (b *KernelBackend) Apply(ctx context.Context, config []byte) error {
	if b == nil || b.ApplyFunc == nil {
		return ErrLiveApplyDisabled
	}
	if !validInterfaceName(b.Interface) || len(config) == 0 {
		return ErrInvalidKernelDump
	}
	if _, err := decodeExpectedSnapshot(config); err != nil {
		return err
	}
	return b.ApplyFunc(ctx, b.Interface, append([]byte(nil), config...))
}

func (b *KernelBackend) Verify(ctx context.Context, config []byte) error {
	expected, err := decodeExpectedSnapshot(config)
	if err != nil {
		return err
	}
	actualBytes, err := b.Snapshot(ctx)
	if err != nil {
		return err
	}
	expectedBytes, err := expected.CanonicalBytes()
	if err != nil {
		return err
	}
	if !bytes.Equal(expectedBytes, actualBytes) {
		return ErrKernelSnapshotMismatch
	}
	return nil
}

func decodeExpectedSnapshot(config []byte) (KernelSnapshot, error) {
	var expected KernelSnapshot
	if len(config) == 0 {
		return KernelSnapshot{}, ErrInvalidKernelDump
	}
	decoder := json.NewDecoder(bytes.NewReader(config))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&expected); err != nil {
		return KernelSnapshot{}, ErrInvalidKernelDump
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return KernelSnapshot{}, ErrInvalidKernelDump
	}
	if !validWGKey(expected.InterfacePublicKey) {
		return KernelSnapshot{}, ErrInvalidKernelDump
	}
	seen := make(map[string]struct{}, len(expected.Peers))
	for i := range expected.Peers {
		peer := &expected.Peers[i]
		if !validWGKey(peer.PublicKey) {
			return KernelSnapshot{}, ErrInvalidKernelDump
		}
		if _, ok := seen[peer.PublicKey]; ok {
			return KernelSnapshot{}, ErrInvalidKernelDump
		}
		seen[peer.PublicKey] = struct{}{}
		endpoint, err := canonicalEndpoint(peer.Endpoint)
		if err != nil {
			return KernelSnapshot{}, ErrInvalidKernelDump
		}
		peer.Endpoint = endpoint
		allowed, err := canonicalAllowedIPs(strings.Join(peer.AllowedIPs, ","))
		if err != nil {
			return KernelSnapshot{}, ErrInvalidKernelDump
		}
		peer.AllowedIPs = allowed
	}
	return expected, nil
}

func validInterfaceName(name string) bool {
	if len(name) < 1 || len(name) > 15 {
		return false
	}
	for _, r := range name {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-' || r == '.') {
			return false
		}
	}
	return true
}
