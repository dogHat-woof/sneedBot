package ui

import (
	"strings"
	"testing"
	"time"

	"sneeder/pkg/renderer"
	"sneeder/pkg/save"
)

func TestNewTheme(t *testing.T) {
	themes := []string{"pastel", "neon", "unknown_falls_back_to_pastel"}

	for _, name := range themes {
		thm := NewTheme(name)
		if thm == nil {
			t.Fatalf("NewTheme(%q) returned nil", name)
		}
		if thm.Blue == nil || thm.Red == nil || thm.Green == nil {
			t.Errorf("Theme %q has uninitialized primary colors", name)
		}
		if thm.OpenBracket == "" || thm.CloseBracket == "" {
			t.Errorf("Theme %q has empty bracket tokens", name)
		}
	}
}

func TestPadRight(t *testing.T) {
	// 1. ASCII padding
	asciiPadded := padRight("Hero", 10)
	if renderer.VisibleLen(asciiPadded) != 10 {
		t.Errorf("Expected visible width 10, got %d", renderer.VisibleLen(asciiPadded))
	}

	// 2. CJK wide character padding (5 characters = 10 visual width)
	cjkPadded := padRight("四川简州猫", 16)
	if renderer.VisibleLen(cjkPadded) != 16 {
		t.Errorf("Expected visible width 16 for CJK, got %d", renderer.VisibleLen(cjkPadded))
	}

	// 3. String already wider than target
	wide := padRight("ExtraLongStringName", 5)
	if wide != "ExtraLongStringName" {
		t.Errorf("Expected string to be returned as-is if wider than target")
	}
}

func TestFormatMenus(t *testing.T) {
	thm := NewTheme("pastel")

	// 1. Game Home Menu
	homeMenu := thm.FormatGameHomeMenu("v1.0.0", 80, "Ready")
	if !strings.Contains(homeMenu, "Start") || !strings.Contains(homeMenu, "Quit") {
		t.Errorf("GameHomeMenu missing options")
	}

	// 2. Character Selection Menu
	slots := []save.SaveSlotPreview{
		{Slot: 1, Exists: true, Name: "Tester", Level: 5, TimePlayed: 10 * time.Minute},
		{Slot: 2, Exists: false},
		{Slot: 3, Exists: false},
	}
	charMenu := thm.FormatCharacterSelectionMenu(slots, "v1.0.0", 80, "")
	if !strings.Contains(charMenu, "Tester") || !strings.Contains(charMenu, "EMPTY SLOT") {
		t.Errorf("CharacterSelectionMenu missing slot data")
	}

	// 3. Log Viewer Menu
	logs := []string{"Combat started", "Hit goblin for 15 dmg"}
	logViewer := thm.FormatLogViewerMenu("v1.0.0", 80, logs, 10)
	if !strings.Contains(logViewer, "Combat started") || !strings.Contains(logViewer, "Hit goblin") {
		t.Errorf("LogViewerMenu missing log contents")
	}
}
