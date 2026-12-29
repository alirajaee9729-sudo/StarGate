package epoch

import (
	"context"
	"errors"
	"testing"
)

type fakeDumpSource struct {
	dump  string
	err   error
	calls int
	iface string
}

func (f *fakeDumpSource) ReadDump(_ context.Context, iface string) (string, error) {
	f.calls++
	f.iface = iface
	return f.dump, f.err
}

func validTestDump() string {
	priv, pub, peer := testWGKey(1), testWGKey(2), testWGKey(3)
	return priv + "\t" + pub + "\t51820\t0\n" + peer + "\t(none)\t192.0.2.2:51820\t10.0.0.2/32\t123\t50\t70\t0"
}

func TestKernelBackendSnapshotUsesInjectedSourceOnly(t *testing.T) {
	source := &fakeDumpSource{dump: validTestDump()}
	backend := &KernelBackend{Interface: "wg-test", Source: source}
	got, err := backend.Snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := ParseKernelDump(source.dump)
	if err != nil {
		t.Fatal(err)
	}
	want, _ := parsed.CanonicalBytes()
	if string(got) != string(want) || source.calls != 1 || source.iface != "wg-test" {
		t.Fatalf("unexpected snapshot/source state")
	}
}

func TestKernelBackendApplyDisabledWithoutExplicitExecutor(t *testing.T) {
	backend := &KernelBackend{Interface: "wg-test", Source: &fakeDumpSource{dump: validTestDump()}}
	if err := backend.Apply(context.Background(), []byte("{}")); !errors.Is(err, ErrLiveApplyDisabled) {
		t.Fatalf("expected disabled apply, got %v", err)
	}
}

func TestKernelBackendVerifyExactCanonicalSnapshot(t *testing.T) {
	source := &fakeDumpSource{dump: validTestDump()}
	backend := &KernelBackend{Interface: "wg-test", Source: source}
	parsed, err := ParseKernelDump(source.dump)
	if err != nil {
		t.Fatal(err)
	}
	expected, _ := parsed.CanonicalBytes()
	if err := backend.Verify(context.Background(), expected); err != nil {
		t.Fatalf("matching snapshot rejected: %v", err)
	}
	changed := append([]byte(nil), expected...)
	changed = []byte(string(changed[:len(changed)-1]) + ",\"listen_port\":51821}")
	if err := backend.Verify(context.Background(), changed); !errors.Is(err, ErrKernelSnapshotMismatch) {
		t.Fatalf("mismatch not detected: %v", err)
	}
}

func TestKernelBackendRejectsMalformedObservedDump(t *testing.T) {
	source := &fakeDumpSource{dump: "incomplete"}
	backend := &KernelBackend{Interface: "wg-test", Source: source}
	if _, err := backend.Snapshot(context.Background()); !errors.Is(err, ErrInvalidKernelDump) {
		t.Fatalf("malformed dump accepted: %v", err)
	}
}
