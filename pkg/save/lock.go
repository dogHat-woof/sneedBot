package save

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

var (
	// ErrAlreadyLocked indicates an OS-level lock is held by another process.
	ErrAlreadyLocked = errors.New("file is locked by another process")
)

// LockError provides detailed diagnostic information when a lock cannot be acquired.
type LockError struct {
	Path string
	PID  int
	Err  error
}

func (e *LockError) Error() string {
	if e.PID > 0 {
		return fmt.Sprintf("lock on %s held by process (PID %d): %v", filepath.Base(e.Path), e.PID, e.Err)
	}
	return fmt.Sprintf("lock on %s failed: %v", filepath.Base(e.Path), e.Err)
}

func (e *LockError) Unwrap() error {
	return e.Err
}

// FileLock represents an actively held exclusive advisory lock on disk.
type FileLock struct {
	file *os.File
	path string
	pid  int
}

// Path returns the filesystem path of the lockfile.
func (l *FileLock) Path() string {
	if l == nil {
		return ""
	}
	return l.path
}

// PID returns the process ID recorded in the lockfile.
func (l *FileLock) PID() int {
	if l == nil {
		return 0
	}
	return l.pid
}

// Close releases the advisory lock and closes the underlying file descriptor.
func (l *FileLock) Close() error {
	if l == nil || l.file == nil {
		return nil
	}
	_ = unlockFile(l.file)
	err := l.file.Close()
	l.file = nil
	return err
}

// AcquireFileLock attempts to acquire an exclusive, non-blocking lock on targetPath.
// If another process holds the lock, it reads the holder's PID and returns a LockError.
func AcquireFileLock(targetPath string) (*FileLock, error) {
	if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
		return nil, fmt.Errorf("failed creating lock directory: %w", err)
	}

	f, err := os.OpenFile(targetPath, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, fmt.Errorf("failed opening lock file %s: %w", targetPath, err)
	}

	if err := lockFile(f); err != nil {
		_ = f.Close()
		holderPID := readLockPID(targetPath)
		return nil, &LockError{
			Path: targetPath,
			PID:  holderPID,
			Err:  ErrAlreadyLocked,
		}
	}

	// Lock acquired: truncate and record our PID and timestamp
	pid := os.Getpid()
	_ = f.Truncate(0)
	_, _ = f.Seek(0, 0)
	_, _ = fmt.Fprintf(f, "%d\n%s\n", pid, time.Now().UTC().Format(time.RFC3339))
	_ = f.Sync()

	return &FileLock{
		file: f,
		path: targetPath,
		pid:  pid,
	}, nil
}

// CheckFileLocked returns whether targetPath is actively locked by another process,
// along with the holder's PID if known.
func CheckFileLocked(targetPath string) (bool, int) {
	f, err := os.OpenFile(targetPath, os.O_RDWR, 0o644)
	if err != nil {
		if os.IsNotExist(err) {
			return false, 0
		}
		// If sharing violation or permission error, file is held
		return true, readLockPID(targetPath)
	}
	defer func() { _ = f.Close() }()

	if isFileLocked(f) {
		return true, readLockPID(targetPath)
	}
	return false, 0
}

func readLockPID(targetPath string) int {
	data, err := os.ReadFile(targetPath)
	if err != nil || len(data) == 0 {
		return 0
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) > 0 {
		if pid, err := strconv.Atoi(strings.TrimSpace(lines[0])); err == nil {
			return pid
		}
	}
	return 0
}
