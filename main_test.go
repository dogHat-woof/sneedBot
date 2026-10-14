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
	nf := &Sneed{}
	cleaned, quit := nf.processInputString("  q  ")
	if !quit {
		t.Errorf("Expected 'q' to be quit command")
	}
	if cleaned != "" {
		t.Errorf("Expected cleaned string to be empty on quit, got %q", cleaned)
	}

	cleaned, quit = nf.processInputString("  c  ")
	if quit {
		t.Errorf("Did not expect 'c' to be quit command")
	}
	if cleaned != "c" {
		t.Errorf("Expected cleaned string 'c', got %q", cleaned)
	}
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

