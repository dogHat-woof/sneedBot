package main

import (
	"testing"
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

