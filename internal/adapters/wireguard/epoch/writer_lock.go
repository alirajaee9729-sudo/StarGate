package epoch

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"syscall"
)

var (
	ErrWriterLocked    = errors.New("another process owns the WireGuard writer lock")
	ErrInvalidLockPath = errors.New("invalid WireGuard writer lock path")
)

// WriterLock holds process-wide exclusive ownership of the WireGuard apply
// path. The lock file is deliberately persistent: flock ownership, not file
// existence, determines whether a writer is active. The kernel releases the
// lock automatically when the owning process exits or crashes.
type WriterLock struct {
	file *os.File
	once sync.Once
}

// AcquireWriterLock obtains the exclusive lock in an existing private state
// directory. It does not create or change the directory and rejects symlinks,
// non-regular lock files, and lock files with multiple hard links.
func AcquireWriterLock(stateDir string) (*WriterLock, error) {
	if stateDir == "" {
		return nil, ErrInvalidLockPath
	}
	dirInfo, err := os.Lstat(stateDir)
	if err != nil {
		return nil, err
	}
	if !dirInfo.IsDir() || dirInfo.Mode()&os.ModeSymlink != 0 || dirInfo.Mode().Perm()&0077 != 0 {
		return nil, ErrInvalidLockPath
	}

	path := filepath.Join(stateDir, ".wireguard-writer.lock")
	fd, err := syscall.Open(path, syscall.O_CREAT|syscall.O_RDWR|syscall.O_CLOEXEC|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		if errors.Is(err, syscall.ELOOP) {
			return nil, ErrInvalidLockPath
		}
		return nil, err
	}
	file := os.NewFile(uintptr(fd), path)
	fail := func(e error) (*WriterLock, error) {
		_ = file.Close()
		return nil, e
	}
	var st syscall.Stat_t
	if err := syscall.Fstat(fd, &st); err != nil {
		return fail(err)
	}
	if st.Mode&syscall.S_IFMT != syscall.S_IFREG || st.Nlink != 1 {
		return fail(ErrInvalidLockPath)
	}
	if err := file.Chmod(0600); err != nil {
		return fail(err)
	}
	if err := syscall.Flock(fd, syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {
			return fail(ErrWriterLocked)
		}
		return fail(fmt.Errorf("acquire WireGuard writer lock: %w", err))
	}
	return &WriterLock{file: file}, nil
}

// Close releases ownership. It is safe to call more than once.
func (l *WriterLock) Close() error {
	if l == nil || l.file == nil {
		return nil
	}
	var closeErr error
	l.once.Do(func() {
		_ = syscall.Flock(int(l.file.Fd()), syscall.LOCK_UN)
		closeErr = l.file.Close()
	})
	return closeErr
}
