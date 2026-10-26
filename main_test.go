package main

import (
	"errors"
	"os"
	"testing"
	"time"

	"sneeder/pkg/save"
)

func TestMainVersion(t *testing.T) {
	if Version == "" {
		t.Errorf("Expected Version to be non-empty")
	}
}

func TestStartGameCustomSaveDir(t *testing.T) {
	tempDir := t.TempDir()
	customSaves := tempDir + "/my_custom_onedrive/saves"

	nf, cleanup := startGame(false, "pastel", customSaves)
	defer cleanup()
	defer nf.stopGame()

	if nf.Save == nil {
		t.Fatalf("Expected Save manager to be initialized")
	}
	if nf.Save.SaveDir != customSaves {
		t.Errorf("Expected SaveDir = %q, got %q", customSaves, nf.Save.SaveDir)
	}
	if nf.Theme.SaveDir != customSaves {
		t.Errorf("Expected Theme.SaveDir = %q, got %q", customSaves, nf.Theme.SaveDir)
	}

	// Verify saving into slot 1 writes to the custom directory
	if err := nf.Save.SaveAtomic(1, nf.Player); err != nil {
		t.Fatalf("SaveAtomic into custom dir failed: %v", err)
	}
	expectedFile := customSaves + "/save_slot_1.json"
	if _, err := os.Stat(expectedFile); err != nil {
		t.Errorf("Expected save file %s to exist: %v", expectedFile, err)
	}
}

func TestStartGameThemes(t *testing.T) {
	themesToTest := []struct {
		themeName string
		expected  string
	}{
		{"pastel", "pastel"},
		{"neon", "neon"},
		{"catppuccin", "catppuccin"},
		{"tokyonight", "tokyonight"},
		{"unknown", "pastel"},
	}

	for _, tt := range themesToTest {
		t.Run(tt.themeName, func(t *testing.T) {
			t.Setenv("SNEEDBOT", t.TempDir())
			nf, cleanup := startGame(false, tt.themeName)
			defer cleanup()
			defer nf.stopGame()

			if nf.Theme == nil {
				t.Fatalf("Expected Theme to be initialized")
			}
			if nf.Theme.Name != tt.expected {
				t.Errorf("Expected theme %q, got %q", tt.expected, nf.Theme.Name)
			}
		})
	}
}

func TestProcessInputString(t *testing.T) {
	t.Run("direct qa, :qa, and quit", func(t *testing.T) {
		nf := &Sneed{}
		cleaned, quit := nf.processInputString("  qa  ")
		if !quit {
			t.Errorf("Expected 'qa' to be quit command")
		}
		if cleaned != "" {
			t.Errorf("Expected empty cleaned string on quit, got %q", cleaned)
		}

		_, quit = nf.processInputString(":qa")
		if !quit {
			t.Errorf("Expected ':qa' to be quit command")
		}

		_, quit = nf.processInputString("  QUIT  ")
		if !quit {
			t.Errorf("Expected 'QUIT' to be quit command")
		}
	})

	t.Run("single q primes pending quit without quitting", func(t *testing.T) {
		nf := &Sneed{}
		cleaned, quit := nf.processInputString("  q  ")
		if quit {
			t.Errorf("Expected single 'q' not to quit immediately")
		}
		if cleaned != "q" {
			t.Errorf("Expected cleaned string 'q', got %q", cleaned)
		}
		if !nf.pendingQuit {
			t.Errorf("Expected pendingQuit to be true after 'q'")
		}
		if nf.inputBuffer != "q" {
			t.Errorf("Expected inputBuffer to be 'q', got %q", nf.inputBuffer)
		}
	})

	t.Run("sequential q then a quits within window", func(t *testing.T) {
		nf := &Sneed{}
		_, quit1 := nf.processInputString("q")
		if quit1 {
			t.Fatalf("First keystroke 'q' should not quit")
		}
		cleaned2, quit2 := nf.processInputString("a")
		if !quit2 {
			t.Errorf("Second keystroke 'a' should confirm quit")
		}
		if cleaned2 != "" {
			t.Errorf("Expected empty cleaned string on quit, got %q", cleaned2)
		}
		if nf.pendingQuit {
			t.Errorf("Expected pendingQuit to be cleared after quit confirmation")
		}
		if nf.inputBuffer != "" {
			t.Errorf("Expected inputBuffer to be empty after quit confirmation, got %q", nf.inputBuffer)
		}
	})

	t.Run("sequential q then other key cancels pending quit", func(t *testing.T) {
		nf := &Sneed{}
		_, _ = nf.processInputString("q")
		cleaned, quit := nf.processInputString("c")
		if quit {
			t.Errorf("Did not expect 'c' to quit")
		}
		if cleaned != "c" {
			t.Errorf("Expected cleaned 'c', got %q", cleaned)
		}
		if nf.pendingQuit {
			t.Errorf("Expected pendingQuit to be disarmed on key 'c'")
		}
		if nf.inputBuffer != "" {
			t.Errorf("Expected inputBuffer to be cleared on key 'c', got %q", nf.inputBuffer)
		}
	})

	t.Run("sequential q then backspace or escape cancels pending quit", func(t *testing.T) {
		nf := &Sneed{}
		_, _ = nf.processInputString("q")
		cleaned, quit := nf.processInputString("\x7f")
		if quit {
			t.Errorf("Did not expect backspace to quit")
		}
		if cleaned != "" {
			t.Errorf("Expected empty cleaned on backspace, got %q", cleaned)
		}
		if nf.pendingQuit {
			t.Errorf("Expected pendingQuit to be cleared on backspace")
		}
		if nf.inputBuffer != "" {
			t.Errorf("Expected inputBuffer to be cleared on backspace, got %q", nf.inputBuffer)
		}

		// Escape test
		_, _ = nf.processInputString("q")
		_, _ = nf.processInputString("\x1b")
		if nf.pendingQuit || nf.inputBuffer != "" {
			t.Errorf("Expected pendingQuit and inputBuffer to be cleared on escape")
		}
	})

	t.Run("sequential q expires after window", func(t *testing.T) {
		nf := &Sneed{}
		_, _ = nf.processInputString("q")
		// Artificially expire the pending quit window
		nf.pendingQuitTime = time.Now().Add(-7 * time.Second)
		cleaned, quit := nf.processInputString("a")
		if quit {
			t.Errorf("Expected 'a' after timeout not to confirm quit")
		}
		if cleaned != "a" {
			t.Errorf("Expected cleaned 'a', got %q", cleaned)
		}
	})

	t.Run("ordinary keys do not quit", func(t *testing.T) {
		nf := &Sneed{}
		cleaned, quit := nf.processInputString("  c  ")
		if quit {
			t.Errorf("Did not expect 'c' to be quit command")
		}
		if cleaned != "c" {
			t.Errorf("Expected cleaned string 'c', got %q", cleaned)
		}
	})
}

func TestStatusBanner(t *testing.T) {
	t.Run("empty initially", func(t *testing.T) {
		var s statusBanner
		if got := s.Get(); got != "" {
			t.Errorf("Expected empty string, got %q", got)
		}
	})

	t.Run("default duration retains message and expires", func(t *testing.T) {
		var s statusBanner
		s.Set("Already on the last page.")
		if got := s.Get(); got != "Already on the last page." {
			t.Errorf("Expected active message, got %q", got)
		}
		// Manually expire
		s.expiresAt = time.Now().Add(-1 * time.Second)
		if got := s.Get(); got != "" {
			t.Errorf("Expected empty string after expiration, got %q", got)
		}
	})

	t.Run("persistent duration 0 does not expire by time", func(t *testing.T) {
		var s statusBanner
		s.SetWithDuration("Persistent Prompt", 0)
		if got := s.Get(); got != "Persistent Prompt" {
			t.Errorf("Expected active message, got %q", got)
		}
		time.Sleep(10 * time.Millisecond)
		if got := s.Get(); got != "Persistent Prompt" {
			t.Errorf("Expected persistent message to remain, got %q", got)
		}
	})

	t.Run("clear immediately wipes message", func(t *testing.T) {
		var s statusBanner
		s.Set("Temporary warning")
		s.Clear()
		if got := s.Get(); got != "" {
			t.Errorf("Expected empty string after clear, got %q", got)
		}
	})

	t.Run("overwrite replaces message and resets expiration", func(t *testing.T) {
		var s statusBanner
		s.Set("First message")
		s.Set("Second message")
		if got := s.Get(); got != "Second message" {
			t.Errorf("Expected overwritten message, got %q", got)
		}
	})
}

func TestInstanceLockingPreventsConcurrentInstances(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("SNEEDBOT", tempDir)

	nf1, cleanup1 := startGame(false, "pastel")
	defer cleanup1()
	defer nf1.stopGame()

	// 1. Acquire instance lock in instance 1
	lock1, err := nf1.Save.LockInstance()
	if err != nil {
		t.Fatalf("Failed to acquire instance lock for instance 1: %v", err)
	}
	defer func() { _ = lock1.Close() }()

	// 2. Second instance starts in same directory
	nf2, cleanup2 := startGame(false, "pastel")
	defer cleanup2()
	defer nf2.stopGame()

	// 3. Second instance tries to acquire instance lock -> must fail with LockError
	lock2, err := nf2.Save.LockInstance()
	if err == nil {
		_ = lock2.Close()
		t.Fatalf("Expected instance 2 to fail acquiring directory instance lock, but succeeded")
	}

	if _, ok := errors.AsType[*save.LockError](err); !ok {
		t.Errorf("Expected *save.LockError, got: %v", err)
	}

	// 4. Close first instance lock -> now second instance can acquire it
	if err := lock1.Close(); err != nil {
		t.Fatalf("Failed closing lock1: %v", err)
	}

	lock2After, err := nf2.Save.LockInstance()
	if err != nil {
		t.Fatalf("Expected instance 2 to acquire lock after instance 1 released: %v", err)
	}
	_ = lock2After.Close()
}

func TestSlotLockingPreventsConcurrentPlaySameSlot(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("SNEEDBOT", tempDir)

	nf1, cleanup1 := startGame(false, "pastel")
	defer cleanup1()
	defer nf1.stopGame()

	// Instance 1 claims slot 1
	lock1, err := nf1.Save.LockSlot(1)
	if err != nil {
		t.Fatalf("Instance 1 failed to lock slot 1: %v", err)
	}
	defer func() { _ = lock1.Close() }()

	// Instance 2 attempts to lock slot 1 -> must fail
	nf2, cleanup2 := startGame(false, "pastel")
	defer cleanup2()
	defer nf2.stopGame()

	lock2, err := nf2.Save.LockSlot(1)
	if err == nil {
		_ = lock2.Close()
		t.Fatalf("Instance 2 should not be able to lock slot 1 while held by Instance 1")
	}

	// But Instance 2 CAN lock slot 2 without conflict!
	lockSlot2, err := nf2.Save.LockSlot(2)
	if err != nil {
		t.Fatalf("Instance 2 should be able to lock slot 2 independently: %v", err)
	}
	_ = lockSlot2.Close()
}

