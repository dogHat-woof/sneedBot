package ui

import (
	"strings"
	"testing"
	"time"

	"sneeder/pkg/combat"
	"sneeder/pkg/game"
	"sneeder/pkg/player"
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

	// 1. Game Home Menu with outcome and snapshot
	p := player.NewPlayer("Hero")
	p.AddSilver(75)
	p.AddTicket(3)
	snap := p.Snapshot()

	vicOutcome := &combat.CombatEvent{
		Type:    combat.EventVictory,
		Message: "Goblin Scout Defeated!",
	}

	homeMenu := thm.FormatGameHomeMenu("v1.0.0", 80, "Ready", vicOutcome, snap)
	if !strings.Contains(homeMenu, "Start") || !strings.Contains(homeMenu, "Quit") {
		t.Errorf("GameHomeMenu missing options")
	}
	if !strings.Contains(homeMenu, "Goblin Scout Defeated!") {
		t.Errorf("GameHomeMenu missing recent encounter outcome")
	}
	if !strings.Contains(homeMenu, "75 Silver") {
		t.Errorf("GameHomeMenu missing player silver")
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

func TestThemedEventFormatters(t *testing.T) {
	thm := NewTheme("pastel")

	// 1. Hit Event
	hitEvt := &combat.CombatEvent{
		Type: combat.EventHit,
		HitData: &combat.HitContext{
			AttackerName: "Hero",
			TargetName:   "Goblin",
			DamageDealt:  42,
			TargetHP:     18,
			Lifesteal:    6,
		},
	}
	hitStr := thm.FormatCombatEvent(hitEvt)
	if !strings.Contains(hitStr, "Hero") || !strings.Contains(hitStr, "Goblin") || !strings.Contains(hitStr, "42 dmg") {
		t.Errorf("FormatCombatEvent(Hit) missing elements, got: %s", hitStr)
	}

	// 2. Miss Event
	missEvt := &combat.CombatEvent{
		Type:    combat.EventMiss,
		Message: "Goblin missed!",
	}
	missStr := thm.FormatCombatEvent(missEvt)
	if !strings.Contains(missStr, "Goblin missed!") {
		t.Errorf("FormatCombatEvent(Miss) mismatch, got: %s", missStr)
	}

	// 3. Victory Event
	vicEvt := &combat.CombatEvent{
		Type:    combat.EventVictory,
		Message: "Boss Defeated!",
	}
	vicStr := thm.FormatCombatEvent(vicEvt)
	if !strings.Contains(vicStr, "VICTORY") || !strings.Contains(vicStr, "Boss Defeated!") {
		t.Errorf("FormatCombatEvent(Victory) mismatch, got: %s", vicStr)
	}

	// 4. Defeat Event
	defEvt := &combat.CombatEvent{
		Type:    combat.EventDefeat,
		Message: "Hero was defeated!",
	}
	defStr := thm.FormatCombatEvent(defEvt)
	if !strings.Contains(defStr, "DEFEAT") || !strings.Contains(defStr, "Hero was defeated!") {
		t.Errorf("FormatCombatEvent(Defeat) mismatch, got: %s", defStr)
	}

	// 5. System Logs (Heal, Save, General)
	healLog := game.LogEvent{Type: game.LogSystem, SystemMsg: "Passive Healer restored player to full HP."}
	healStr := thm.FormatLogEvent(healLog)
	if !strings.Contains(healStr, "restored player") {
		t.Errorf("FormatLogEvent(Heal) mismatch, got: %s", healStr)
	}

	saveLog := game.LogEvent{Type: game.LogSystem, SystemMsg: "Game saved on shutdown."}
	saveStr := thm.FormatLogEvent(saveLog)
	if !strings.Contains(saveStr, "Game saved") {
		t.Errorf("FormatLogEvent(Save) mismatch, got: %s", saveStr)
	}
}

func TestOutcomeBlocks(t *testing.T) {
	thm := NewTheme("pastel")

	// Nil outcome
	nilBlock := thm.FormatOutcomeBlock(nil, 80)
	if !strings.Contains(nilBlock, "Recent Encounter") || !strings.Contains(nilBlock, "awaiting first encounter") {
		t.Errorf("FormatOutcomeBlock(nil) mismatch, got: %s", nilBlock)
	}

	// Victory outcome
	vic := &combat.CombatEvent{Type: combat.EventVictory, Message: "Gladiator Defeated!"}
	vicBlock := thm.FormatOutcomeBlock(vic, 80)
	if !strings.Contains(vicBlock, "Gladiator Defeated!") {
		t.Errorf("FormatOutcomeBlock(vic) mismatch, got: %s", vicBlock)
	}

	// Recent outcomes block
	events := []combat.CombatEvent{*vic}
	recentBlock := thm.FormatRecentOutcomesBlock(events, 80)
	if !strings.Contains(recentBlock, "Recent Encounters") || !strings.Contains(recentBlock, "Gladiator Defeated!") {
		t.Errorf("FormatRecentOutcomesBlock mismatch, got: %s", recentBlock)
	}
}
