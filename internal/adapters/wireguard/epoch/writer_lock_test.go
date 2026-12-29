package epoch

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func privateStateDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "state")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestWriterLockIsExclusiveAndReacquirable(t *testing.T) {
	dir := privateStateDir(t)
	first, err := AcquireWriterLock(dir)
	if err != nil {
		t.Fatal(err)
	}
	if second, err := AcquireWriterLock(dir); !errors.Is(err, ErrWriterLocked) {
		if second != nil {
			_ = second.Close()
		}
		t.Fatalf("second writer acquired lock: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("second close should be harmless: %v", err)
	}
	third, err := AcquireWriterLock(dir)
	if err != nil {
		t.Fatalf("lock was not reacquired after release: %v", err)
	}
	_ = third.Close()
}

func TestWriterLockRejectsSymlinkAndHardlink(t *testing.T) {
	dir := privateStateDir(t)
	victim := filepath.Join(t.TempDir(), "victim")
	if err := os.WriteFile(victim, []byte("untouched"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(victim, filepath.Join(dir, ".wireguard-writer.lock")); err != nil {
		t.Fatal(err)
	}
	if lock, err := AcquireWriterLock(dir); !errors.Is(err, ErrInvalidLockPath) {
		if lock != nil {
			_ = lock.Close()
		}
		t.Fatalf("symlink lock accepted: %v", err)
	}
	data, err := os.ReadFile(victim)
	if err != nil || string(data) != "untouched" {
		t.Fatalf("symlink target changed: %q, %v", data, err)
	}

	if err := os.Remove(filepath.Join(dir, ".wireguard-writer.lock")); err != nil {
		t.Fatal(err)
	}
	lockPath := filepath.Join(dir, ".wireguard-writer.lock")
	if err := os.WriteFile(lockPath, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(lockPath, filepath.Join(dir, "second-link")); err != nil {
		t.Fatal(err)
	}
	if lock, err := AcquireWriterLock(dir); !errors.Is(err, ErrInvalidLockPath) {
		if lock != nil {
			_ = lock.Close()
		}
		t.Fatalf("hard-linked lock accepted: %v", err)
	}
}

func TestWriterLockRejectsInsecureOrSymlinkDirectory(t *testing.T) {
	parent := t.TempDir()
	insecure := filepath.Join(parent, "insecure")
	if err := os.Mkdir(insecure, 0755); err != nil {
		t.Fatal(err)
	}
	if lock, err := AcquireWriterLock(insecure); !errors.Is(err, ErrInvalidLockPath) {
		if lock != nil {
			_ = lock.Close()
		}
		t.Fatalf("insecure directory accepted: %v", err)
	}
	real := privateStateDir(t)
	alias := filepath.Join(parent, "alias")
	if err := os.Symlink(real, alias); err != nil {
		t.Fatal(err)
	}
	if lock, err := AcquireWriterLock(alias); !errors.Is(err, ErrInvalidLockPath) {
		if lock != nil {
			_ = lock.Close()
		}
		t.Fatalf("symlink directory accepted: %v", err)
	}
}

func TestWriterLockFilePermissions(t *testing.T) {
	dir := privateStateDir(t)
	lock, err := AcquireWriterLock(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	info, err := os.Stat(filepath.Join(dir, ".wireguard-writer.lock"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("lock mode=%o, want 0600", info.Mode().Perm())
	}
}

func TestWriterLockReleasedWhenOwnerProcessExits(t *testing.T) {
	dir := privateStateDir(t)
	if os.Getenv("OVL_WRITER_LOCK_HELPER") == "1" {
		lock, err := AcquireWriterLock(dir)
		if err != nil {
			os.Exit(2)
		}
		_ = lock
		os.Exit(0) // Simulate an unclean process exit; the kernel must drop flock.
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestWriterLockReleasedWhenOwnerProcessExits$")
	cmd.Env = append(os.Environ(), "OVL_WRITER_LOCK_HELPER=1")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("lock-holder helper failed: %v: %s", err, output)
	}
	lock, err := AcquireWriterLock(dir)
	if err != nil {
		t.Fatalf("kernel did not release lock after process exit: %v", err)
	}
	_ = lock.Close()
}
