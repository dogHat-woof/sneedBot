package save

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"sneeder/pkg/player"
)

func TestAcquireAndReleaseSlotLock(t *testing.T) {
	tempDir := t.TempDir()
	mgr := NewManager(tempDir)

	// Initially, slot 1 should not be locked
	locked, pid := mgr.IsSlotLocked(1)
	if locked {
		t.Fatalf("Expected slot 1 initially unlocked, got locked by %d", pid)
	}

	// 1. Acquire lock on slot 1
	lock1, err := mgr.LockSlot(1)
	if err != nil {
		t.Fatalf("Failed to acquire lock on slot 1: %v", err)
	}
	defer func() { _ = lock1.Close() }()

	if lock1.PID() != os.Getpid() {
		t.Errorf("Expected lock PID %d, got %d", os.Getpid(), lock1.PID())
	}

	// 2. Second attempt from same/different handle should fail with ErrAlreadyLocked
	lock1Dup, err := mgr.LockSlot(1)
	if err == nil {
		_ = lock1Dup.Close()
		t.Fatalf("Expected second lock on slot 1 to fail, but it succeeded")
	}

	lockErr, ok := errors.AsType[*LockError](err)
	if !ok {
		t.Errorf("Expected error to be *LockError, got %T: %v", err, err)
	}
	if !errors.Is(err, ErrAlreadyLocked) {
		t.Errorf("Expected error to wrap ErrAlreadyLocked, got %v", err)
	}
	if lockErr.PID != os.Getpid() {
		t.Errorf("Expected lockErr.PID %d, got %d", os.Getpid(), lockErr.PID)
	}

	// 3. Different slot (slot 2) can be locked concurrently without conflict
	lock2, err := mgr.LockSlot(2)
	if err != nil {
		t.Fatalf("Expected slot 2 to be lockable independently: %v", err)
	}
	defer func() { _ = lock2.Close() }()

	// 4. Close lock on slot 1, should now be unlocked
	if err := lock1.Close(); err != nil {
		t.Fatalf("Failed to close lock1: %v", err)
	}

	locked, _ = mgr.IsSlotLocked(1)
	if locked {
		t.Errorf("Expected slot 1 to be unlocked after Close()")
	}

	// 5. Slot 1 can now be re-acquired
	lock1Reacquired, err := mgr.LockSlot(1)
	if err != nil {
		t.Fatalf("Failed to re-acquire lock on slot 1: %v", err)
	}
	_ = lock1Reacquired.Close()
}

func TestInstanceLock(t *testing.T) {
	tempDir := t.TempDir()
	mgr := NewManager(tempDir)

	// 1. Acquire directory-level instance lock
	instLock, err := mgr.LockInstance()
	if err != nil {
		t.Fatalf("Failed to acquire instance lock: %v", err)
	}
	defer func() { _ = instLock.Close() }()

	// 2. Second instance attempting to lock same directory fails
	instLock2, err := mgr.LockInstance()
	if err == nil {
		_ = instLock2.Close()
		t.Fatalf("Expected second instance lock to fail, but it succeeded")
	}

	if _, ok := errors.AsType[*LockError](err); !ok {
		t.Errorf("Expected *LockError, got: %v", err)
	}

	// 3. Release instance lock
	if err := instLock.Close(); err != nil {
		t.Fatalf("Failed closing instance lock: %v", err)
	}

	// 4. Can be acquired again
	instLock3, err := mgr.LockInstance()
	if err != nil {
		t.Fatalf("Expected instance lock to be re-acquirable: %v", err)
	}
	_ = instLock3.Close()
}

func TestStaleLockFileOverwriting(t *testing.T) {
	tempDir := t.TempDir()
	mgr := NewManager(tempDir)

	lockPath := mgr.GetLockPath(1)
	// Write a dead/stale lock file without holding an OS flock
	if err := os.WriteFile(lockPath, []byte("999999\n2020-01-01T00:00:00Z\n"), 0o644); err != nil {
		t.Fatalf("Failed writing simulated stale lock file: %v", err)
	}

	// CheckFileLocked should recognize that no active process holds the flock
	locked, _ := CheckFileLocked(lockPath)
	if locked {
		t.Errorf("Expected stale file with no OS flock to report unlocked")
	}

	// Acquiring lock should succeed and overwrite PID
	lock, err := mgr.LockSlot(1)
	if err != nil {
		t.Fatalf("Expected to acquire lock over stale file: %v", err)
	}
	defer func() { _ = lock.Close() }()

	if lock.PID() != os.Getpid() {
		t.Errorf("Expected current PID %d, got %d", os.Getpid(), lock.PID())
	}
}

func TestBackupRecoveryOnCorruptedSave(t *testing.T) {
	tempDir := t.TempDir()
	mgr := NewManager(tempDir)

	p := player.NewPlayer("RecoverMe")
	p.AddIron(500)
	p.AddSilver(250)

	// Save initial state to slot 1
	if err := mgr.SaveAtomic(1, p); err != nil {
		t.Fatalf("Initial save failed: %v", err)
	}

	// Second save creates .bak backup
	p.AddSilver(50)
	if err := mgr.SaveAtomic(1, p); err != nil {
		t.Fatalf("Second save failed: %v", err)
	}

	savePath := mgr.GetSavePath(1)
	bakPath := savePath + ".bak"

	// Verify .bak exists
	if _, err := os.Stat(bakPath); err != nil {
		t.Fatalf("Expected .bak file to exist: %v", err)
	}

	// Corrupt primary save file
	if err := os.WriteFile(savePath, []byte("CORRUPTED_JSON_DATA_GARBAGE"), 0o644); err != nil {
		t.Fatalf("Failed corrupting primary save: %v", err)
	}

	// ScanSaveSlots should recognize valid backup exists
	slots := mgr.ScanSaveSlots()
	if !slots[0].Exists {
		t.Errorf("Expected slot 1 to exist via backup")
	}
	if slots[0].IsCorrupt {
		t.Errorf("Expected slot 1 not to be marked corrupt since valid backup exists")
	}
	if !slots[0].HasBackup {
		t.Errorf("Expected slot 1 HasBackup to be true")
	}
	if slots[0].Name != "RecoverMe" {
		t.Errorf("Expected preview name 'RecoverMe', got %q", slots[0].Name)
	}

	// LoadFromFile should automatically recover from backup
	recovered, err := mgr.LoadFromFile(1)
	if err != nil {
		t.Fatalf("LoadFromFile failed to recover from backup: %v", err)
	}
	rSnap := recovered.Snapshot()
	if rSnap.Name != "RecoverMe" {
		t.Errorf("Expected recovered player name 'RecoverMe', got %q", rSnap.Name)
	}
	if rSnap.Iron != 500 {
		t.Errorf("Expected recovered player iron 500, got %d", rSnap.Iron)
	}

	// Verify primary file was restored with valid data and checksum
	restoredData, err := os.ReadFile(savePath)
	if err != nil {
		t.Fatalf("Failed reading restored save: %v", err)
	}
	if string(restoredData) == "CORRUPTED_JSON_DATA_GARBAGE" {
		t.Errorf("Primary save file was not restored from backup")
	}
}

func TestSaveAtomicUniqueTempFiles(t *testing.T) {
	tempDir := t.TempDir()
	mgr := NewManager(tempDir)

	p := player.NewPlayer("TempChecker")
	if err := mgr.SaveAtomic(1, p); err != nil {
		t.Fatalf("SaveAtomic failed: %v", err)
	}

	// Ensure no dangling .tmp files remain in saveDir
	entries, err := os.ReadDir(tempDir)
	if err != nil {
		t.Fatalf("ReadDir failed: %v", err)
	}
	for _, e := range entries {
		if filepath.Ext(e.Name()) == ".tmp" {
			t.Errorf("Dangling temporary file found after successful save: %s", e.Name())
		}
	}
}
