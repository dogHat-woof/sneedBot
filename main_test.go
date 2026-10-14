package main

import (
	"testing"
	"time"
)

func TestMainVersion(t *testing.T) {
	if Version == "" {
		t.Errorf("Expected Version to be non-empty")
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

		cleaned, quit = nf.processInputString(":qa")
		if !quit {
			t.Errorf("Expected ':qa' to be quit command")
		}

		cleaned, quit = nf.processInputString("  QUIT  ")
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

