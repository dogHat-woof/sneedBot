package ui

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/fatih/color"

	"sneeder/pkg/combat"
	"sneeder/pkg/enemy"
	"sneeder/pkg/game"
	"sneeder/pkg/pet"
	"sneeder/pkg/player"
	"sneeder/pkg/renderer"
	"sneeder/pkg/save"
	"sneeder/pkg/sorcery"
	"sneeder/pkg/visualizer"
	"sneeder/pkg/zone"
	"sneeder/resources"
)

func TestNewTheme(t *testing.T) {
	testCases := []struct {
		input    string
		expected string
	}{
		{"pastel", "pastel"},
		{"PASTEL", "pastel"},
		{"neon", "neon"},
		{"NEON", "neon"},
		{"catppuccin", "catppuccin"},
		{"mocha", "catppuccin"},
		{"catppuccin-mocha", "catppuccin"},
		{"tokyonight", "tokyonight"},
		{"tokyo-night", "tokyonight"},
		{"tokyo", "tokyonight"},
		{"unknown_falls_back_to_pastel", "pastel"},
	}

	for _, tc := range testCases {
		thm := NewTheme(tc.input)
		if thm == nil {
			t.Fatalf("NewTheme(%q) returned nil", tc.input)
		}
		if thm.Name != tc.expected {
			t.Errorf("NewTheme(%q).Name = %q, expected %q", tc.input, thm.Name, tc.expected)
		}
		if thm.Blue == nil || thm.Red == nil || thm.Green == nil || thm.Purple == nil || thm.Yellow == nil {
			t.Errorf("Theme %q has uninitialized primary colors", tc.input)
		}
		if thm.Highlight == nil || thm.XPBar == nil || thm.HPBar == nil {
			t.Errorf("Theme %q has uninitialized menu colors", tc.input)
		}
		if thm.OpenBracket == "" || thm.CloseBracket == "" || thm.Pipe == "" || thm.Colon == "" || thm.Tilde == "" {
			t.Errorf("Theme %q has empty bracket/symbol tokens", tc.input)
		}
	}
}

func TestAvailableThemesAndCycling(t *testing.T) {
	themes := AvailableThemes()
	if len(themes) != 8 {
		t.Fatalf("Expected 8 themes, got %d", len(themes))
	}
	expectedThemes := []string{"pastel", "neon", "catppuccin", "tokyonight", "gruvbox", "gotham", "panda", "grayscale"}
	for i, exp := range expectedThemes {
		if themes[i] != exp {
			t.Errorf("AvailableThemes[%d] = %q, expected %q", i, themes[i], exp)
		}
	}

	// Test NextTheme cycling
	if NextTheme("pastel") != "neon" {
		t.Errorf("NextTheme(pastel) expected neon, got %s", NextTheme("pastel"))
	}
	if NextTheme("neon") != "catppuccin" {
		t.Errorf("NextTheme(neon) expected catppuccin, got %s", NextTheme("neon"))
	}
	if NextTheme("catppuccin") != "tokyonight" {
		t.Errorf("NextTheme(catppuccin) expected tokyonight, got %s", NextTheme("catppuccin"))
	}
	if NextTheme("tokyonight") != "gruvbox" {
		t.Errorf("NextTheme(tokyonight) expected gruvbox, got %s", NextTheme("tokyonight"))
	}
	if NextTheme("gruvbox") != "gotham" {
		t.Errorf("NextTheme(gruvbox) expected gotham, got %s", NextTheme("gruvbox"))
	}
	if NextTheme("gotham") != "panda" {
		t.Errorf("NextTheme(gotham) expected panda, got %s", NextTheme("gotham"))
	}
	if NextTheme("panda") != "grayscale" {
		t.Errorf("NextTheme(panda) expected grayscale, got %s", NextTheme("panda"))
	}
	if NextTheme("grayscale") != "pastel" {
		t.Errorf("NextTheme(grayscale) expected pastel, got %s", NextTheme("grayscale"))
	}
	if NextTheme("unknown") != "neon" {
		t.Errorf("NextTheme(unknown) expected neon, got %s", NextTheme("unknown"))
	}

	// Test Display Names & Descriptions
	for _, name := range themes {
		disp := ThemeDisplayName(name)
		if disp == "" {
			t.Errorf("ThemeDisplayName(%q) is empty", name)
		}
		desc := ThemeDescription(name)
		if desc == "" {
			t.Errorf("ThemeDescription(%q) is empty", name)
		}
		swatch := ThemeSwatch(name)
		if !strings.Contains(swatch, "■") {
			t.Errorf("ThemeSwatch(%q) missing swatch block", name)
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

	// 1. Character Selection Menu
	slots := []save.SaveSlotPreview{
		{Slot: 1, Exists: true, Name: "Tester", Level: 5, TimePlayed: 10 * time.Minute},
		{Slot: 2, Exists: false},
		{Slot: 3, Exists: false},
	}
	charMenu := thm.FormatCharacterSelectionMenu(slots, "v1.0.0", 80, "")
	if !strings.Contains(charMenu, "Tester") || !strings.Contains(charMenu, "EMPTY SLOT") {
		t.Errorf("CharacterSelectionMenu missing slot data")
	}

	// 2. Upgrades Menu
	p := player.NewPlayer("Hero")
	p.AddIron(100)
	p.AddGold(5)
	upgradesMenu := thm.FormatUpgradesMenu("v1.0.0", 80, "Upgrade available", p.Snapshot())
	if !strings.Contains(upgradesMenu, "Permanent Upgrades") ||
		!strings.Contains(upgradesMenu, "Max Health") ||
		!strings.Contains(upgradesMenu, "Hit Damage") ||
		!strings.Contains(upgradesMenu, "Crit Chance") ||
		!strings.Contains(upgradesMenu, "Crit Damage") ||
		!strings.Contains(upgradesMenu, "Auto-Healer") ||
		!strings.Contains(upgradesMenu, "Lifesteal") ||
		!strings.Contains(upgradesMenu, "Double Hit") ||
		!strings.Contains(upgradesMenu, "Upgrade [→]") {
		t.Errorf("FormatUpgradesMenu missing upgrade options")
	}
	if !strings.Contains(upgradesMenu, "100 Iron") || !strings.Contains(upgradesMenu, "5 Gold") {
		t.Errorf("FormatUpgradesMenu missing player currencies")
	}
	if !strings.Contains(upgradesMenu, "60s / 1.0%") {
		t.Errorf("FormatUpgradesMenu missing seconds-formatted auto-healer stat: %s", upgradesMenu)
	}

	// Verify pipe alignment across all 9 upgrade rows
	pipeCol := -1
	for line := range strings.SplitSeq(upgradesMenu, "\n") {
		idx := strings.Index(line, "|")
		// Check rows that contain an upgrade key like [1] .. [9]
		if idx != -1 && strings.Contains(line, "Lvl") && strings.Contains(line, "Buy →") {
			// Calculate visible column index of pipe
			pipePos := renderer.VisibleLen(line[:idx])
			if pipeCol == -1 {
				pipeCol = pipePos
			} else if pipePos != pipeCol {
				t.Errorf("Pipe misalignment in line %q: expected col %d, got %d", line, pipeCol, pipePos)
			}
		}
	}

	// 5. Zone Menu
	// Initial player: Prospering Grounds unlocked, Grasslands locked
	lvl1Zones := zone.GetAvailableZones(p.Snapshot().Meta.EnemyDefeats)
	zoneMenuLvl1 := thm.FormatZoneMenu("v1.0.0", 80, "Choose a zone", p.Snapshot(), lvl1Zones)
	if !strings.Contains(zoneMenuLvl1, "World Zones") ||
		!strings.Contains(zoneMenuLvl1, "Prospering Grounds") ||
		!strings.Contains(zoneMenuLvl1, "ACTIVE") {
		t.Errorf("FormatZoneMenu missing basic zone elements for lvl 1")
	}
	if strings.Contains(zoneMenuLvl1, "Whispering Grasslands") || strings.Contains(zoneMenuLvl1, "Dark Forest") || strings.Contains(zoneMenuLvl1, "Gladiator Arena") {
		t.Errorf("FormatZoneMenu displayed locked zones for lvl 1 player")
	}

	// Player who defeated bosses 1-3: Prospering Grounds, Grasslands, Forest, Dungeon unlocked; Arena locked
	p35 := player.NewPlayerFromSave(player.SaveData{
		Base:  player.BaseStats{Name: "Hero", CurrentZone: zone.ProsperingGrounds},
		Stats: player.CombatStats{Level: 35, MaxHP: 100, HP: 100},
	})
	p35.RecordEnemyDefeat("boss_meadow_colossus")
	p35.RecordEnemyDefeat("boss_grasslands_zephyr_chieftain")
	p35.RecordEnemyDefeat("boss_forest_ancient")
	lvl35Zones := zone.GetAvailableZones(p35.Snapshot().Meta.EnemyDefeats)
	zoneMenuLvl35 := thm.FormatZoneMenu("v1.0.0", 80, "", p35.Snapshot(), lvl35Zones)
	if !strings.Contains(zoneMenuLvl35, "Prospering Grounds") ||
		!strings.Contains(zoneMenuLvl35, "Whispering Grasslands") ||
		!strings.Contains(zoneMenuLvl35, "Dark Forest") ||
		!strings.Contains(zoneMenuLvl35, "Sunken Dungeon") {
		t.Errorf("FormatZoneMenu missing unlocked zones for lvl 35 player")
	}
	if strings.Contains(zoneMenuLvl35, "Gladiator Arena") || strings.Contains(zoneMenuLvl35, "Cosmos Canyon") {
		t.Errorf("FormatZoneMenu unexpectedly showed locked zones for lvl 35 player")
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

	// 1b. Crit Hit Event
	critEvt := &combat.CombatEvent{
		Type: combat.EventHit,
		HitData: &combat.HitContext{
			AttackerName: "Hero",
			TargetName:   "Goblin",
			DamageDealt:  85,
			TargetHP:     10,
			IsCrit:       true,
		},
	}
	critStr := thm.FormatCombatEvent(critEvt)
	if !strings.Contains(critStr, "CRIT") || !strings.Contains(critStr, "85 dmg") {
		t.Errorf("FormatCombatEvent(Crit) missing elements, got: %s", critStr)
	}

	// 1c. Double Hit Event
	doubleEvt := &combat.CombatEvent{
		Type: combat.EventHit,
		HitData: &combat.HitContext{
			AttackerName: "Hero",
			TargetName:   "Goblin",
			DamageDealt:  30,
			TargetHP:     25,
			IsDoubleHit:  true,
		},
	}
	doubleStr := thm.FormatCombatEvent(doubleEvt)
	if !strings.Contains(doubleStr, "DOUBLE HIT") || !strings.Contains(doubleStr, "30 dmg") {
		t.Errorf("FormatCombatEvent(DoubleHit) missing elements, got: %s", doubleStr)
	}

	// 1d. Double Hit + Crit Event
	doubleCritEvt := &combat.CombatEvent{
		Type: combat.EventHit,
		HitData: &combat.HitContext{
			AttackerName: "Hero",
			TargetName:   "Goblin",
			DamageDealt:  60,
			TargetHP:     5,
			IsDoubleHit:  true,
			IsCrit:       true,
		},
	}
	doubleCritStr := thm.FormatCombatEvent(doubleCritEvt)
	if !strings.Contains(doubleCritStr, "DOUBLE") || !strings.Contains(doubleCritStr, "CRIT") || !strings.Contains(doubleCritStr, "60 dmg") {
		t.Errorf("FormatCombatEvent(DoubleCrit) missing elements, got: %s", doubleCritStr)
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

	// 2b. Double Hit Miss Event
	doubleMissEvt := &combat.CombatEvent{
		Type:    combat.EventMiss,
		Message: "Hero missed!",
		HitData: &combat.HitContext{
			AttackerName: "Hero",
			TargetName:   "Goblin",
			IsDoubleHit:  true,
			IsMiss:       true,
		},
	}
	doubleMissStr := thm.FormatCombatEvent(doubleMissEvt)
	if !strings.Contains(doubleMissStr, "[DOUBLE]") || !strings.Contains(doubleMissStr, "Hero") || !strings.Contains(doubleMissStr, "missed!") {
		t.Errorf("FormatCombatEvent(DoubleMiss) mismatch, got: %s", doubleMissStr)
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

func TestFormatCost(t *testing.T) {
	thm := NewTheme("pastel")

	// Max level
	maxCost := thm.FormatCost(player.UpgradeCost{}, 99, 99)
	if !strings.Contains(maxCost, "MAX") {
		t.Errorf("Expected MAX for max level, got: %s", maxCost)
	}

	// Multi-resource cost
	c := player.UpgradeCost{
		Iron:   238,
		Silver: 5,
		Gold:   1,
		Ticket: 2,
	}
	costStr := thm.FormatCost(c, 10, 99)
	if !strings.Contains(costStr, "238 Iron") ||
		!strings.Contains(costStr, "5 Silver") ||
		!strings.Contains(costStr, "1 Gold") ||
		!strings.Contains(costStr, "2 Ticket") {
		t.Errorf("FormatCost missing cost components: %s", costStr)
	}
}

func TestFormatCostCompact(t *testing.T) {
	thm := NewTheme("pastel")

	// Max level
	maxCost := thm.FormatCostCompact(player.UpgradeCost{}, 99, 99)
	if !strings.Contains(maxCost, "MAX") {
		t.Errorf("Expected MAX for max level, got: %s", maxCost)
	}

	// Multi-resource cost without word labels
	c := player.UpgradeCost{
		Iron:   238,
		Silver: 5,
		Gold:   1,
		Ticket: 2,
	}
	costStr := thm.FormatCostCompact(c, 10, 99)
	clean := ansiPattern.ReplaceAllString(costStr, "")
	if !strings.Contains(clean, "238") || !strings.Contains(clean, "5") ||
		!strings.Contains(clean, "1") || !strings.Contains(clean, "2") {
		t.Errorf("FormatCostCompact missing numbers: %s", clean)
	}
	// Verify word labels are omitted in compact mode
	if strings.Contains(clean, "Iron") || strings.Contains(clean, "Silver") ||
		strings.Contains(clean, "Gold") || strings.Contains(clean, "Ticket") {
		t.Errorf("FormatCostCompact should not contain currency word labels: %s", clean)
	}
}

func TestUpgradeCostLayoutAndAlignment(t *testing.T) {
	thm := NewTheme("pastel")

	// 1. Recreate the scenario from the user screenshot:
	// Rows with mixed digit lengths: 450 Iron vs 1725 Iron, 3 Silver vs 82 Silver.
	items := []UpgradeDisplayItem{
		{
			Key:         "1",
			Name:        "Max Health",
			Level:       19,
			MaxLevel:    99,
			CurrentStat: "100 HP",
			Cost:        player.UpgradeCost{Iron: 450, Silver: 23},
		},
		{
			Key:         "3",
			Name:        "Hit Chance",
			Level:       10,
			MaxLevel:    99,
			CurrentStat: "65.0%",
			Cost:        player.UpgradeCost{Iron: 200, Silver: 3},
		},
		{
			Key:         "7",
			Name:        "Auto-Healer",
			Level:       27,
			MaxLevel:    99,
			CurrentStat: "30s / 1.0%",
			Cost:        player.UpgradeCost{Iron: 1725, Silver: 82},
		},
	}

	// Test constrained width (e.g. side-by-side card innerWidth 55) where compact mode is required
	layoutConstrained := thm.ComputeCostLayout(items, 55)
	if !layoutConstrained.UseCompact {
		t.Errorf("Expected UseCompact to be true on constrained width 55")
	}
	if layoutConstrained.MaxIronLen != 4 {
		t.Errorf("Expected MaxIronLen to be 4 (for 1725), got %d", layoutConstrained.MaxIronLen)
	}
	if layoutConstrained.MaxSilverLen != 2 {
		t.Errorf("Expected MaxSilverLen to be 2 (for 82), got %d", layoutConstrained.MaxSilverLen)
	}

	// Verify formatted strings in compact mode
	cost1 := thm.FormatCostAligned(items[0].Cost, items[0].Level, items[0].MaxLevel, layoutConstrained)
	cost2 := thm.FormatCostAligned(items[1].Cost, items[1].Level, items[1].MaxLevel, layoutConstrained)
	cost3 := thm.FormatCostAligned(items[2].Cost, items[2].Level, items[2].MaxLevel, layoutConstrained)

	clean1 := ansiPattern.ReplaceAllString(cost1, "")
	clean2 := ansiPattern.ReplaceAllString(cost2, "")
	clean3 := ansiPattern.ReplaceAllString(cost3, "")

	// In compact mode, word labels like "Iron" and "Silver" should not appear
	for _, clean := range []string{clean1, clean2, clean3} {
		if strings.Contains(clean, "Iron") || strings.Contains(clean, "Silver") {
			t.Errorf("Expected emoji and number only without currency labels, got: %q", clean)
		}
	}

	// Verify that the silver icon 🪙 starts at the exact same visual column in all 3 rows
	idx1 := renderer.VisibleLen(clean1[:strings.Index(clean1, "🪙")])
	idx2 := renderer.VisibleLen(clean2[:strings.Index(clean2, "🪙")])
	idx3 := renderer.VisibleLen(clean3[:strings.Index(clean3, "🪙")])

	if idx1 == -1 || idx2 == -1 || idx3 == -1 {
		t.Fatalf("Missing 🪙 icon in cleaned cost strings: %q, %q, %q", clean1, clean2, clean3)
	}
	if idx1 != idx3 || idx2 != idx3 {
		t.Errorf("Misaligned 🪙 columns: row 1 index %d, row 2 index %d, row 3 index %d (row 1: %q, row 3: %q)",
			idx1, idx2, idx3, clean1, clean3)
	}

	// Test ample width (e.g. single card innerWidth 84) where full names should remain regardless of silver > 0
	layoutWide := thm.ComputeCostLayout(items, 84)
	if layoutWide.UseCompact {
		t.Errorf("Expected UseCompact to be false when ample width (84) is available, regardless of silver > 0")
	}
	costWide1 := thm.FormatCostAligned(items[0].Cost, items[0].Level, items[0].MaxLevel, layoutWide)
	cleanWide1 := ansiPattern.ReplaceAllString(costWide1, "")
	if !strings.Contains(cleanWide1, "Iron") || !strings.Contains(cleanWide1, "Silver") {
		t.Errorf("Expected full currency names on wide display, got: %q", cleanWide1)
	}

	// 2. Full Upgrades Menu layout alignment test
	snap := player.Snapshot{
		BaseStats: player.BaseStats{
			Name: "Tester",
		},
		Resources: player.Resources{
			Iron:   5000,
			Silver: 100,
		},
		Upgrades: player.UpgradeLevels{
			MaxHP:      19,
			Hit:        19,
			HitChance:  10,
			Speed:      10,
			CritChance: 10,
			CritDamage: 10,
			AutoHealer: 27,
			Lifesteal:  10,
			DoubleHit:  10,
		},
	}

	rendered := thm.FormatUpgradesMenu("v1.0.0", 88, "", snap)
	lines := strings.Split(rendered, "\n")

	var row1Clean, row7Clean string
	for _, l := range lines {
		clean := ansiPattern.ReplaceAllString(l, "")
		if strings.Contains(clean, "Max Health") {
			row1Clean = clean
		}
		if strings.Contains(clean, "Auto-Healer") {
			row7Clean = clean
		}
	}

	if row1Clean == "" || row7Clean == "" {
		t.Fatalf("Could not locate upgrade rows in rendered menu")
	}

	colSilver1 := renderer.VisibleLen(row1Clean[:strings.Index(row1Clean, "🪙")])
	colSilver7 := renderer.VisibleLen(row7Clean[:strings.Index(row7Clean, "🪙")])
	if colSilver1 != colSilver7 {
		t.Errorf("Full menu: Silver coin icon misaligned! Row 1 at col %d, Row 7 at col %d\nRow 1: %s\nRow 7: %s",
			colSilver1, colSilver7, row1Clean, row7Clean)
	}

	colBuy1 := renderer.VisibleLen(row1Clean[:strings.Index(row1Clean, "[ Buy → ]")])
	colBuy7 := renderer.VisibleLen(row7Clean[:strings.Index(row7Clean, "[ Buy → ]")])
	if colBuy1 != colBuy7 {
		t.Errorf("Full menu: Buy button misaligned! Row 1 at col %d, Row 7 at col %d", colBuy1, colBuy7)
	}

	// 3. Early game test: Iron only, numbers < 1000, wide display (innerWidth >= 80)
	earlyItems := []UpgradeDisplayItem{
		{
			Key:         "1",
			Name:        "Max Health",
			Level:       1,
			MaxLevel:    99,
			CurrentStat: "15 HP",
			Cost:        player.UpgradeCost{Iron: 10},
		},
		{
			Key:         "2",
			Name:        "Hit Damage",
			Level:       5,
			MaxLevel:    99,
			CurrentStat: "8 Atk",
			Cost:        player.UpgradeCost{Iron: 70},
		},
	}
	earlyLayout := thm.ComputeCostLayout(earlyItems, 84)
	if earlyLayout.UseCompact {
		t.Errorf("Early game with small Iron-only costs on wide screen should retain full currency label")
	}
	earlyCost1 := thm.FormatCostAligned(earlyItems[0].Cost, earlyItems[0].Level, earlyItems[0].MaxLevel, earlyLayout)
	cleanEarly1 := ansiPattern.ReplaceAllString(earlyCost1, "")
	if !strings.Contains(cleanEarly1, "Iron") {
		t.Errorf("Early game should include 'Iron' label when not compact, got: %s", cleanEarly1)
	}

	// 4. Endgame test with Gold and Ticket
	endgameItems := []UpgradeDisplayItem{
		{
			Key:         "1",
			Name:        "Max Health",
			Level:       55,
			MaxLevel:    99,
			CurrentStat: "250 HP",
			Cost:        player.UpgradeCost{Iron: 7600, Silver: 1900, Gold: 2},
		},
		{
			Key:         "2",
			Name:        "Hit Damage",
			Level:       80,
			MaxLevel:    99,
			CurrentStat: "120 Atk",
			Cost:        player.UpgradeCost{Iron: 10900, Silver: 7000, Gold: 20, Ticket: 2},
		},
	}
	endgameLayout := thm.ComputeCostLayout(endgameItems, 84)
	if !endgameLayout.UseCompact {
		t.Errorf("Endgame with Gold and Tickets must be compact")
	}
	if !endgameLayout.HasGold || !endgameLayout.HasTicket {
		t.Errorf("Endgame layout should detect HasGold and HasTicket")
	}
	costGold := thm.FormatCostAligned(endgameItems[0].Cost, endgameItems[0].Level, endgameItems[0].MaxLevel, endgameLayout)
	costTicket := thm.FormatCostAligned(endgameItems[1].Cost, endgameItems[1].Level, endgameItems[1].MaxLevel, endgameLayout)
	cleanGold := ansiPattern.ReplaceAllString(costGold, "")
	cleanTicket := ansiPattern.ReplaceAllString(costTicket, "")

	goldIdx1 := renderer.VisibleLen(cleanGold[:strings.Index(cleanGold, "👑")])
	goldIdx2 := renderer.VisibleLen(cleanTicket[:strings.Index(cleanTicket, "👑")])
	if goldIdx1 != goldIdx2 {
		t.Errorf("Gold icon misaligned: %d vs %d (cleanGold: %q, cleanTicket: %q)", goldIdx1, goldIdx2, cleanGold, cleanTicket)
	}

	// 5. Constrained & Centered Treasury Card test
	treasuryCard := thm.formatTreasuryCard(snap, 140, 160)
	if len(treasuryCard) < 3 {
		t.Fatalf("Expected at least 3 lines for treasury card, got %d", len(treasuryCard))
	}
	cleanBoxTop := ansiPattern.ReplaceAllString(treasuryCard[0], "")
	boxW := renderer.VisibleLen(cleanBoxTop)
	if boxW > 90 {
		t.Errorf("Treasury box should be constrained snugly around currencies, but got width %d", boxW)
	}
	cleanContent := ansiPattern.ReplaceAllString(treasuryCard[1], "")
	trimmedContent := strings.Trim(cleanContent, "│ ")
	if !strings.Contains(trimmedContent, "Iron") || !strings.Contains(trimmedContent, "Silver") {
		t.Errorf("Treasury content missing currencies: %s", trimmedContent)
	}

	// 6. Verify ticket redemption is removed from Permanent Upgrades and moved to Casino tab
	wideMenu := thm.FormatUpgradesMenu("v1.0.0", 180, "", snap)
	wideLines := strings.Split(wideMenu, "\n")
	for _, l := range wideLines {
		clean := ansiPattern.ReplaceAllString(l, "")
		if strings.Contains(clean, "Lucky Ticket Redemption") {
			t.Errorf("Expected Lucky Ticket Redemption to be decoupled from FormatUpgradesMenu")
		}
	}

	// 7. Verify side-by-side cards use extra space on 180-width fullscreen (cutting unused space in half)
	for _, l := range wideLines {
		clean := ansiPattern.ReplaceAllString(l, "")
		if strings.Contains(clean, "Core Attributes") && strings.Contains(clean, "Combat Masteries") {
			combinedWidth := renderer.VisibleLen(strings.TrimSpace(clean))
			// With boxWidth = 140 + (180-140)/2 = 160, combined card header width should be ~160 (well above previous 140 cap)
			if combinedWidth < 155 {
				t.Errorf("Expected side-by-side cards to expand into unused space (>= 155 cols), got: %d", combinedWidth)
			}
			break
		}
	}

	// 8. Constrained & Centered Gem Pouch & Focus Card in Sorcery Menu on wide display
	sc := sorcery.NewCache(sorcery.DefaultSpells())
	snap.SorceryCache = sc
	sorceryMenu := thm.FormatSorceryMenu("v1.0.0", 180, "", snap, sc.All(), 0, 35)
	foundPouchCardTop := false
	for _, l := range strings.Split(sorceryMenu, "\n") {
		clean := ansiPattern.ReplaceAllString(l, "")
		if strings.Contains(clean, "Elemental Gem Pouch & Focus") {
			foundPouchCardTop = true
			cardTop := strings.TrimSpace(clean)
			pouchCardWidth := renderer.VisibleLen(cardTop)
			if pouchCardWidth > 85 {
				t.Errorf("Gem pouch & focus card should be constrained snugly (<= 85 cols), got width %d", pouchCardWidth)
			}
			break
		}
	}
	if !foundPouchCardTop {
		t.Errorf("Expected to find Elemental Gem Pouch & Focus card in wide sorcery menu")
	}
}

func TestFormatBestiaryMenu(t *testing.T) {
	thm := NewTheme("pastel")
	eCache, err := enemy.LoadFromFS(resources.Seeds, "seeds/enemy.json")
	if err != nil {
		t.Fatalf("Failed to load enemy seeds: %v", err)
	}

	p := player.NewPlayerFromSave(player.SaveData{
		Base:  player.BaseStats{Name: "Collector", CurrentZone: zone.ProsperingGrounds},
		Stats: player.CombatStats{Level: 8, MaxHP: 100, HP: 100},
	})
	// Unlock Grasslands and record some kills across pages
	p.RecordEnemyDefeat("boss_meadow_colossus")
	p.RecordEnemyDefeat("bird")
	p.RecordEnemyDefeat("piglet")
	p.RecordEnemyDefeat("meadow_slime")
	snap := p.Snapshot()

	// 1. Standard Height (24 lines): Paginated (9 Prospering Grounds + 8 Grasslands = 17 enemies -> 4 pages at 5/page)
	frame24Page0, totalPages24 := thm.FormatBestiaryMenu("v1.0.0", 80, 24, 0, "", snap, eCache)
	if !strings.Contains(frame24Page0, "Truffle Rooter") || !strings.Contains(frame24Page0, "Suncrest Warbler") {
		t.Errorf("Expected discovered Common foes Truffle Rooter and Suncrest Warbler on Page 0")
	}
	if !strings.Contains(frame24Page0, "??? (Undiscovered)") {
		t.Errorf("Expected undiscovered enemies on Page 0")
	}
	if totalPages24 != 4 {
		t.Errorf("Expected 4 pages for 17 enemies at 5/page, got %d", totalPages24)
	}

	frame24Page1, _ := thm.FormatBestiaryMenu("v1.0.0", 80, 24, 1, "", snap, eCache)
	if !strings.Contains(frame24Page1, "Meadow Behemoth") || !strings.Contains(frame24Page1, "Meadow Slime") {
		t.Errorf("Expected discovered Meadow Behemoth (Prospering Grounds Mythic) and Meadow Slime (Grasslands Common) on Page 1")
	}

	if !strings.Contains(frame24Page0, "[N/P]") {
		t.Errorf("Expected [N/P] pagination control when totalPages > 1")
	}

	// 2. Tall Height (80 lines): Fits all items on 1 page (N/P omitted)
	frame80, totalPages80 := thm.FormatBestiaryMenu("v1.0.0", 80, 80, 0, "", snap, eCache)
	if totalPages80 != 1 {
		t.Errorf("Expected 1 page on tall terminal, got %d", totalPages80)
	}
	if !strings.Contains(frame80, "Truffle Rooter") || !strings.Contains(frame80, "Suncrest Warbler") {
		t.Errorf("Tall frame missing enemies: %s", frame80)
	}
	if strings.Contains(frame80, "[N/P]") {
		t.Errorf("Expected [N/P] to be omitted when totalPages == 1")
	}

	// 3. Wide Terminal (120 cols): Side-by-side blocks double capacity per page
	frameWide, totalPagesWide := thm.FormatBestiaryMenu("v1.0.0", 120, 30, 0, "", snap, eCache)
	if totalPagesWide >= totalPages24 {
		t.Errorf("Expected fewer pages in wide side-by-side mode (wide=%d vs narrow=%d)", totalPagesWide, totalPages24)
	}
	// Check that lines have two card borders side-by-side
	foundSideBySide := false
	for _, l := range strings.Split(frameWide, "\n") {
		if strings.Count(l, "Bestiary Compendium") >= 2 {
			foundSideBySide = true
			break
		}
	}
	if !foundSideBySide {
		t.Errorf("Expected side-by-side dual Bestiary Compendium headers in wide terminal:\n%s", frameWide)
	}
}

func TestBestiaryRarityDisplay(t *testing.T) {
	themes := []string{"pastel", "neon", "catppuccin", "tokyonight"}
	eCache, err := enemy.LoadFromFS(resources.Seeds, "seeds/enemy.json")
	if err != nil {
		t.Fatalf("Failed to load enemy seeds: %v", err)
	}

	p := player.NewPlayer("RarityChecker")
	// Discover a common (Piglet), uncommon (Fox), rare (Briar Boar), epic (Golden Stag), and mythic (Treasure Rat)
	p.RecordEnemyDefeat("piglet")
	p.RecordEnemyDefeat("fox")
	p.RecordEnemyDefeat("briar_boar")
	p.RecordEnemyDefeat("golden_stag")
	p.RecordEnemyDefeat("treasure_rat_prospering_grounds")
	snap := p.Snapshot()

	for _, themeName := range themes {
		thm := NewTheme(themeName)

		// Test FormatRarity method
		if !strings.Contains(thm.FormatRarity(enemy.RarityCommon), "Common") {
			t.Errorf("[%s] Expected Common rarity text", themeName)
		}
		if !strings.Contains(thm.FormatRarity(enemy.RarityUncommon), "Uncommon") {
			t.Errorf("[%s] Expected Uncommon rarity text", themeName)
		}
		if !strings.Contains(thm.FormatRarity(enemy.RarityRare), "Rare") {
			t.Errorf("[%s] Expected Rare rarity text", themeName)
		}
		if !strings.Contains(thm.FormatRarity(enemy.RarityEpic), "Epic") {
			t.Errorf("[%s] Expected Epic rarity text", themeName)
		}
		if !strings.Contains(thm.FormatRarity(enemy.RarityMythic), "Mythic") {
			t.Errorf("[%s] Expected Mythic rarity text", themeName)
		}

		// Test Bestiary rendering
		frame, _ := thm.FormatBestiaryMenu("v1.0.0", 100, 80, 0, "", snap, eCache)

		// Discovered common (Piglet) should display Rarity: Common
		if !strings.Contains(frame, "Rarity:") || !strings.Contains(frame, "Common") {
			t.Errorf("[%s] Expected Rarity: Common in bestiary", themeName)
		}
		// Discovered uncommon (Fox) should display Rarity: Uncommon
		if !strings.Contains(frame, "Uncommon") {
			t.Errorf("[%s] Expected Rarity: Uncommon in bestiary", themeName)
		}
		// Discovered rare (Briar Boar) and epic (Golden Stag)
		if !strings.Contains(frame, "Rare") {
			t.Errorf("[%s] Expected Rarity: Rare in bestiary", themeName)
		}
		if !strings.Contains(frame, "◆ Golden Stag") || !strings.Contains(frame, "Epic") {
			t.Errorf("[%s] Expected ◆ Golden Stag and Epic in bestiary", themeName)
		}
		// Discovered mythic (Treasure Rat) should display ★ Treasure Rat and Mythic
		if !strings.Contains(frame, "★ Treasure Rat") || !strings.Contains(frame, "Mythic") {
			t.Errorf("[%s] Expected ★ Treasure Rat and Mythic in bestiary", themeName)
		}
		// Undiscovered enemies should display Rarity: Unknown
		if !strings.Contains(frame, "Rarity: Unknown") {
			t.Errorf("[%s] Expected Rarity: Unknown for undiscovered enemies in bestiary", themeName)
		}
	}
}

func TestBestiaryFormattingFoxAndWhisperingGrasslands(t *testing.T) {
	eCache, err := enemy.LoadFromFS(resources.Seeds, "seeds/enemy.json")
	if err != nil {
		t.Fatalf("Failed to load enemy seeds: %v", err)
	}

	p := player.NewPlayerFromSave(player.SaveData{
		Base:  player.BaseStats{Name: "BestiaryTester", CurrentZone: zone.ProsperingGrounds},
		Stats: player.CombatStats{Level: 8, MaxHP: 100, HP: 100},
	})
	p.RecordEnemyDefeat("boss_meadow_colossus")
	// Discover Fox with 5 defeats
	for range 5 {
		p.RecordEnemyDefeat("fox")
	}
	snap := p.Snapshot()
	thm := NewTheme("pastel")

	testWidths := []int{80, 65, 50, 45}

	for _, w := range testWidths {
		frame, totalPages := thm.FormatBestiaryMenu("v1.0.0", w, 60, 0, "", snap, eCache)

		lines := strings.Split(frame, "\n")
		for lineIdx, line := range lines {
			visLen := renderer.VisibleLen(line)
			if visLen > w {
				t.Errorf("[Width %d] Line %d exceeds width limit (%d > %d): %q", w, lineIdx, visLen, w, line)
			}

			// Ensure "Defeated:" is never orphaned on a line by itself
			clean := ansiPattern.ReplaceAllString(line, "")
			trimmed := strings.TrimSpace(clean)
			if trimmed == "Defeated:" {
				t.Errorf("[Width %d] 'Defeated:' was orphaned on its own line: %q", w, line)
			}
		}

		// On width 80, Fox's detail line must be intact on a single line containing Defeated, Rarity, HP, Atk, and Double Hit
		if w == 80 {
			foxDetailFound := false
			for _, line := range lines {
				clean := ansiPattern.ReplaceAllString(line, "")
				if strings.Contains(clean, "Defeated: 5") && strings.Contains(clean, "Rarity: Uncommon") && strings.Contains(clean, "Double Hit:") {
					foxDetailFound = true
					break
				}
			}
			if !foxDetailFound {
				t.Errorf("[Width 80] Expected Fox details to fit on a single line with Defeated, Rarity, and Double Hit")
			}
		}

		// Whispering Grasslands undiscovered text check:
		// Make sure all parts of "Defeat in Whispering Grasslands to reveal!" are present across pages without exceeding width
		foundUndiscoveredGrasslands := false
		for page := range totalPages {
			pFrame, _ := thm.FormatBestiaryMenu("v1.0.0", w, 60, page, "", snap, eCache)
			pLines := strings.Split(pFrame, "\n")
			for pLineIdx, pLine := range pLines {
				vis := renderer.VisibleLen(pLine)
				if vis > w {
					t.Errorf("[Width %d Page %d] Line %d exceeds terminal width (%d > %d): %q", w, page, pLineIdx, vis, w, pLine)
				}
			}
			if strings.Contains(pFrame, "Defeat in Whispering Grasslands to reveal!") ||
				(strings.Contains(pFrame, "Whispering Grasslands") && strings.Contains(pFrame, "reveal!")) {
				foundUndiscoveredGrasslands = true
			}
		}
		if !foundUndiscoveredGrasslands {
			t.Errorf("[Width %d] Expected to find full undiscovered text 'Defeat in Whispering Grasslands to reveal!'", w)
		}
	}
}

func TestFormatPlayerStatsMenu(t *testing.T) {
	thm := NewTheme("pastel")
	eCache, err := enemy.LoadFromFS(resources.Seeds, "seeds/enemy.json")
	if err != nil {
		t.Fatalf("Failed to load enemy seeds: %v", err)
	}

	p := player.NewPlayer("StatMaster")
	p.AddXP(250)
	p.AddIron(50)
	p.AddSilver(20)
	p.RecordEnemyDefeat("goblin_scout")
	p.RecordPlayerDefeat()
	snap := p.Snapshot()

	// 1. First page (Page 0 of 2 in 24-line terminal)
	frameP0, totalPages := thm.FormatPlayerStatsMenu("v1.0.0", 80, 24, 0, "", snap, eCache)
	if !strings.Contains(frameP0, "StatMaster") {
		t.Errorf("Expected player name in PlayerStatsMenu")
	}
	if !strings.Contains(frameP0, "Total Damage Dealt") {
		t.Errorf("Expected Total Damage Dealt in PlayerStatsMenu Page 0")
	}
	if !strings.Contains(frameP0, "Total Enemies Defeated") {
		t.Errorf("Expected enemies defeated in PlayerStatsMenu Page 0")
	}
	if !strings.Contains(frameP0, "Total Times Fallen") {
		t.Errorf("Expected deaths in PlayerStatsMenu Page 0")
	}
	if totalPages < 2 {
		t.Errorf("Expected at least 2 pages on 24-line terminal, got %d", totalPages)
	}
	if !strings.Contains(frameP0, "[N/P]") {
		t.Errorf("Expected [N/P] pagination control when totalPages > 1")
	}

	// 2. Second page (Page 1) contains Sorcery stats, and later page contains resource economy stats
	frameP1, _ := thm.FormatPlayerStatsMenu("v1.0.0", 80, 24, 1, "", snap, eCache)
	if !strings.Contains(frameP1, "Verdant Growth") {
		t.Errorf("Expected Verdant Growth on PlayerStatsMenu Page 1")
	}
	frameEcon, _ := thm.FormatPlayerStatsMenu("v1.0.0", 80, 24, 3, "", snap, eCache)
	if !strings.Contains(frameEcon, "Total Iron Gained") {
		t.Errorf("Expected iron gained on PlayerStatsMenu Economy Page")
	}

	// 3. Tall terminal (80 lines): Fits all stats on a single page (N/P omitted)
	frameTall, totalPagesTall := thm.FormatPlayerStatsMenu("v1.0.0", 80, 80, 0, "", snap, eCache)
	if totalPagesTall != 1 {
		t.Errorf("Expected 1 page on tall terminal, got %d", totalPagesTall)
	}
	if !strings.Contains(frameTall, "Total Iron Gained") {
		t.Errorf("Expected iron gained on tall terminal frame")
	}
	if strings.Contains(frameTall, "[N/P]") {
		t.Errorf("Expected [N/P] to be omitted when totalPages == 1")
	}

	// 4. Height boundary verification: standard 24-height terminal fits without overflow
	p0Lines := len(strings.Split(strings.TrimRight(frameP0, "\r\n"), "\n"))
	if p0Lines > 24 {
		t.Errorf("Page 0 of PlayerStatsMenu on 24-height terminal exceeded 24 lines (%d)", p0Lines)
	}
	p1Lines := len(strings.Split(strings.TrimRight(frameP1, "\r\n"), "\n"))
	if p1Lines > 24 {
		t.Errorf("Page 1 of PlayerStatsMenu on 24-height terminal exceeded 24 lines (%d)", p1Lines)
	}

	// 5. Short height terminal (20 lines): dynamic pagination creates >= 4 pages, each fitting <= 20 lines
	frame20, totalPages20 := thm.FormatPlayerStatsMenu("v1.0.0", 80, 20, 0, "", snap, eCache)
	if totalPages20 < 4 {
		t.Errorf("Expected at least 4 pages on 20-height terminal, got %d", totalPages20)
	}
	lines20 := len(strings.Split(strings.TrimRight(frame20, "\r\n"), "\n"))
	if lines20 > 20 {
		t.Errorf("PlayerStatsMenu on 20-height terminal exceeded 20 lines (%d)", lines20)
	}

	// 6. Unconstrained height (0): fits on single page
	_, totalPages0 := thm.FormatPlayerStatsMenu("v1.0.0", 80, 0, 0, "", snap, eCache)
	if totalPages0 != 1 {
		t.Errorf("Expected 1 page on 0-height terminal, got %d", totalPages0)
	}
}

func TestFormatPlayerStatsMenuHorizontalAlignmentAndNarrowDropdown(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("dog")
	p.AddXP(112)
	p.AddIron(169)
	snap := p.Snapshot()
	snap.Level = 4

	// 1. On 80-width terminal: verify horizontal alignment of results (dog, Level 4, Prospering)
	frame80, _ := thm.FormatPlayerStatsMenu("v1.0.0", 80, 40, 0, "", snap, nil)
	lines80 := strings.Split(frame80, "\n")

	cleanHeroLine := ""
	cleanLevelLine := ""
	cleanZoneLine := ""

	for _, l := range lines80 {
		clean := ansiPattern.ReplaceAllString(l, "")
		if strings.Contains(clean, "Hero Name") && strings.Contains(clean, "dog") {
			cleanHeroLine = clean
		}
		if strings.Contains(clean, "Current Level") && strings.Contains(clean, "Level 4") {
			cleanLevelLine = clean
		}
		if strings.Contains(clean, "Active Zone") && strings.Contains(clean, "Prospering") {
			cleanZoneLine = clean
		}
		w := renderer.VisibleLen(l)
		if w > 80 {
			t.Errorf("Line exceeds 80 columns (%d): %s", w, l)
		}
	}

	if cleanHeroLine == "" || cleanLevelLine == "" || cleanZoneLine == "" {
		t.Fatalf("Could not find Hero Name, Current Level, or Active Zone lines in frame80:\n%s", frame80)
	}

	posDog := strings.Index(cleanHeroLine, "dog")
	posLevel := strings.Index(cleanLevelLine, "Level 4")
	posZone := strings.Index(cleanZoneLine, "Prospering")

	if posDog != posLevel || posLevel != posZone {
		t.Errorf("Results not horizontally aligned! posDog=%d, posLevel=%d, posZone=%d\nHero:  %s\nLevel: %s\nZone:  %s",
			posDog, posLevel, posZone, cleanHeroLine, cleanLevelLine, cleanZoneLine)
	}

	// 2. On 50-width narrow terminal: verify details drop down to next line and no line exceeds 50 columns
	frame50, _ := thm.FormatPlayerStatsMenu("v1.0.0", 50, 40, 0, "", snap, nil)
	lines50 := strings.Split(frame50, "\n")

	foundDroppedDetails := false
	for i, l := range lines50 {
		w := renderer.VisibleLen(l)
		if w > 50 {
			t.Errorf("Line %d on 50-width terminal exceeds 50 columns (%d): %s", i, w, l)
		}
		clean := ansiPattern.ReplaceAllString(l, "")
		if strings.Contains(clean, "Hero Name:") && i+1 < len(lines50) {
			nextClean := ansiPattern.ReplaceAllString(lines50[i+1], "")
			if strings.Contains(nextClean, "dog") {
				foundDroppedDetails = true
			}
		}
	}

	if !foundDroppedDetails {
		t.Errorf("Expected details (dog) to drop down to next line under 'Hero Name:' on 50-width terminal")
	}

	// 3. Wide terminal (100 cols): verify table is centered with leftIndent > 2 spaces
	frame100, _ := thm.FormatPlayerStatsMenu("v1.0.0", 100, 40, 0, "", snap, nil)
	for l := range strings.SplitSeq(frame100, "\n") {
		clean := ansiPattern.ReplaceAllString(l, "")
		if strings.Contains(clean, "Hero Name") && strings.Contains(clean, "dog") {
			// Find leading spaces
			leadingSpaces := len(clean) - len(strings.TrimLeft(clean, " "))
			if leadingSpaces <= 2 {
				t.Errorf("Expected centered indentation > 2 spaces on 100-width terminal, got %d", leadingSpaces)
			}
		}
	}
}


func TestMenuRowFormatterStacking(t *testing.T) {
	thm := NewTheme("pastel")
	keys := []string{"1/2", "N/P", "L", "U", "Z", "C", "H", "Esc"}
	labels := []string{"Tabs", "Page", "Logs", "Upgrades", "Zones", "Themes", "Help", "Back"}

	// Wide terminal (120 cols): fits on 1 line
	wideMenu := thm.menuRowFormatter(keys, labels, 120)
	if strings.Contains(wideMenu, "\n") {
		t.Errorf("Expected single line on 120 width terminal, got multiple lines: %q", wideMenu)
	}

	// Standard terminal (80 cols): stacks onto 2 lines
	stdMenu := thm.menuRowFormatter(keys, labels, 80)
	if !strings.Contains(stdMenu, "\n") {
		t.Errorf("Expected stacking onto multiple lines on 80 width terminal, got single line: %q", stdMenu)
	}
	lines80 := strings.Split(stdMenu, "\n")
	if len(lines80) != 2 {
		t.Errorf("Expected exactly 2 lines on 80 width, got %d", len(lines80))
	}
	for i, l := range lines80 {
		w := renderer.VisibleLen(l)
		if w > 76 {
			t.Errorf("Line %d width %d exceeds maxLineWidth 76: %s", i, w, l)
		}
	}

	// Narrow terminal (50 cols): stacks onto 3 lines
	narrowMenu := thm.menuRowFormatter(keys, labels, 50)
	lines50 := strings.Split(narrowMenu, "\n")
	if len(lines50) < 3 {
		t.Errorf("Expected at least 3 lines on 50 width terminal, got %d", len(lines50))
	}
	for i, l := range lines50 {
		w := renderer.VisibleLen(l)
		if w > 46 {
			t.Errorf("Narrow line %d width %d exceeds maxLineWidth 46: %s", i, w, l)
		}
	}

	// Centering multi-line output
	centered := thm.formatTextCenter(stdMenu, 80)
	centeredLines := strings.Split(centered, "\n")
	for i, l := range centeredLines {
		if renderer.VisibleLen(l) != 80 {
			t.Errorf("Expected centered line %d to have visual width 80, got %d", i, renderer.VisibleLen(l))
		}
	}
}

func TestFormatCovertTopMenu(t *testing.T) {
	thm := NewTheme("pastel")

	p := player.NewPlayer("CovertHero")
	p.RecordEnemyDefeat("goblin_scout")
	p.RecordEnemyDefeat("cave_bat")
	p.RecordPlayerDefeat()
	p.AddIron(55)
	p.AddSilver(12)
	p.AddGold(1)
	p.AddTicket(3)
	p.AddXP(120.0)

	snap := p.Snapshot()

	// 1. With Active Enemy
	activeEnemy := &enemy.Snapshot{
		ID:        "cave_bat",
		Name:      "Cave Bat",
		CurrentHP: 25,
		MaxHP:     40,
		Hit:       10,
		Iron:      5,
	}

	recentLogs := []game.LogEvent{
		{
			Type: game.LogCombat,
			CombatEvent: &combat.CombatEvent{
				Type: combat.EventHit,
				HitData: &combat.HitContext{
					AttackerName: "CovertHero",
					TargetName:   "Cave Bat",
					DamageDealt:  15,
					TargetHP:     25,
					IsCrit:       true,
				},
			},
		},
		{
			Type: game.LogCombat,
			CombatEvent: &combat.CombatEvent{
				Type:    combat.EventVictory,
				Message: "Cave Bat Defeated!",
			},
		},
		{
			Type: game.LogCombat,
			CombatEvent: &combat.CombatEvent{
				Type:    combat.EventResource,
				Message: "Loot: +20 XP  15 Iron",
				ResourceData: &combat.ResourceContext{
					XP:   20,
					Iron: 15,
				},
			},
		},
		{
			Type: game.LogCombat,
			CombatEvent: &combat.CombatEvent{
				Type:    combat.EventSorcery,
				Message: "💨 [CovertHero] cast Zephyr Flurry! +35% Speed for 5s!",
				SorceryData: &combat.SorceryContext{
					CasterName: "CovertHero",
					TargetName: "CovertHero",
					SpellName:  "Zephyr Flurry",
					Icon:       "💨",
					BuffDesc:   "+35% Speed",
				},
			},
		},
		{
			Type: game.LogCombat,
			CombatEvent: &combat.CombatEvent{
				Type:    combat.EventStatusTick,
				Message: "🌿 [CovertHero] healed +2 HP from Verdant Growth (100 HP)",
				SorceryData: &combat.SorceryContext{
					CasterName: "CovertHero",
					TargetName: "CovertHero",
					SpellName:  "Verdant Growth",
					Icon:       "🌿",
					Heal:       2,
					TargetHP:   100,
					IsHoT:      true,
				},
			},
		},
		{
			Type: game.LogCombat,
			CombatEvent: &combat.CombatEvent{
				Type:    combat.EventMiss,
				Message: "Cave Bat missed!",
				HitData: &combat.HitContext{
					AttackerName: "Cave Bat",
					TargetName:   "CovertHero",
					IsEnemy:      true,
					IsMiss:       true,
				},
			},
		},
		{
			Type:      game.LogSystem,
			SystemMsg: "Entering Sunken Ruins...",
		},
	}

	frame := thm.FormatCovertTopMenu(100, 24, snap, recentLogs, activeEnemy)

	// Verify top-like disguise: no game logo or rainbow title
	if strings.Contains(frame, "sneedBot") {
		t.Errorf("Covert top menu should not display game logo")
	}
	if strings.Contains(frame, "OPTIONS:") {
		t.Errorf("Covert top menu should not display standard game menu options")
	}

	// Verify Session Statistics in Header
	if !strings.Contains(frame, "Processes:") || !strings.Contains(frame, "2 defeated, 1 fallen") {
		t.Errorf("Expected session defeats/fallen in Processes line: %s", frame)
	}
	if !strings.Contains(frame, "SharedLibs:") || !strings.Contains(frame, "55 Iron, 12 Silver, 1 Gold, 4 Tickets gained") {
		t.Errorf("Expected session currencies in SharedLibs line: %s", frame)
	}
	if !strings.Contains(frame, "MemRegions:") || !strings.Contains(frame, "120.0 XP gained") {
		t.Errorf("Expected session XP in MemRegions line: %s", frame)
	}
	if !strings.Contains(frame, "PhysMem:") {
		t.Errorf("Expected PhysMem line in top menu: %s", frame)
	}
	if !strings.Contains(frame, "Commands: [c] clear session stats, [q/b/esc] exit") {
		t.Errorf("Expected commands hint in top menu: %s", frame)
	}

	// Verify Table Header in Reverse Video
	if !strings.Contains(frame, "\033[7m") || !strings.Contains(frame, "COMMAND") || !strings.Contains(frame, "%CPU") {
		t.Errorf("Expected reverse video process table header: %s", frame)
	}

	// Verify Player & Active Enemy rows
	if !strings.Contains(frame, "CovertHero") || !strings.Contains(frame, "1001") {
		t.Errorf("Expected player row with PID 1001 in process table: %s", frame)
	}
	if !strings.Contains(frame, "Cave Bat") || !strings.Contains(frame, "2001") {
		t.Errorf("Expected active enemy row with PID 2001 in process table: %s", frame)
	}

	// Verify Log rows mapped to processes
	if !strings.Contains(frame, "CRIT") || !strings.Contains(frame, "VICTORY") {
		t.Errorf("Expected combat log events mapped to process entries: %s", frame)
	}

	// Verify Sorcery & Status Tick events are NOT blank in the top menu ACTION column!
	if !strings.Contains(frame, "Zephyr Flurry") || !strings.Contains(frame, "magic") {
		t.Errorf("Expected sorcery cast event with 'magic' state in top menu: %s", frame)
	}
	if !strings.Contains(frame, "Verdant Growth") || !strings.Contains(frame, "tick") {
		t.Errorf("Expected status tick event with 'tick' state in top menu: %s", frame)
	}
	if !strings.Contains(frame, "loot_daemon") || !strings.Contains(frame, "drop") {
		t.Errorf("Expected resource loot event with 'loot_daemon' and 'drop' state: %s", frame)
	}

	// Verify no emojis are present in the covert top menu
	for _, emoji := range []string{"💨", "🌿", "🔥", "💧", "🌪️", "☄️", "✨", "⛏️", "🪙", "👑", "🎟️", "🪨"} {
		if strings.Contains(frame, emoji) {
			t.Errorf("Covert top menu must not contain emoji %s:\n%s", emoji, frame)
		}
	}

	// Verify column alignment across table rows
	stripAnsi := regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)
	for _, line := range strings.Split(frame, "\n") {
		clean := stripAnsi.ReplaceAllString(line, "")
		if len(clean) >= 52 && (strings.HasPrefix(clean, "  PID") || strings.HasPrefix(clean, " 1001") || strings.HasPrefix(clean, " 2001") || strings.HasPrefix(clean, " 300")) {
			// Check spaces at column boundaries:
			// PID (0..4), ' ' (5), COMMAND (6..17), ' ' (18), %CPU (19..23), ' ' (24), %MEM (25..29), ' ' (30), TIME (31..39), "  " (40, 41), STATE (42..49), "  " (50, 51)
			if clean[5] != ' ' || clean[18] != ' ' || clean[24] != ' ' || clean[30] != ' ' || clean[40] != ' ' || clean[41] != ' ' || clean[50] != ' ' || clean[51] != ' ' {
				t.Errorf("Row columns misaligned: %q", clean)
			}
		}
	}
	if !strings.Contains(frame, "[Cave Bat] missed!") {
		t.Errorf("Expected miss event with brackets '[Cave Bat] missed!' in top menu, got:\n%s", frame)
	}
	if !strings.Contains(frame, "[CovertHero] cast Zephyr Flurry!") {
		t.Errorf("Expected spell cast without emoji in top menu, got:\n%s", frame)
	}
	if !strings.Contains(frame, "[CovertHero] healed +2 HP from Verdant Growth") {
		t.Errorf("Expected status tick without emoji in top menu, got:\n%s", frame)
	}

	// Verify narrow terminal width truncation with trailing ellipsis '...'
	narrowWidths := []int{70, 60, 50}
	for _, nw := range narrowWidths {
		frameNarrow := thm.FormatCovertTopMenu(nw, 24, snap, recentLogs, activeEnemy)
		narrowLines := strings.Split(strings.TrimRight(frameNarrow, "\n"), "\n")
		var sawEllipsis bool
		for lineIdx, line := range narrowLines {
			visLen := renderer.VisibleLen(line)
			if visLen > nw {
				t.Errorf("At width %d, line %d exceeds terminal width: visLen=%d > %d, line=%q", nw, lineIdx, visLen, nw, line)
			}
			if strings.Contains(line, "...") {
				sawEllipsis = true
			}
		}
		if !sawEllipsis {
			t.Errorf("Expected at least one line to be cleanly truncated with '...' at width %d", nw)
		}
	}

	// 2. Without Active Enemy (Idle Spawner)
	frameIdle := thm.FormatCovertTopMenu(80, 24, snap, nil, nil)
	if !strings.Contains(frameIdle, "[spawner]") || !strings.Contains(frameIdle, "2000") {
		t.Errorf("Expected [spawner] when no enemy is active: %s", frameIdle)
	}

	// 3. Dynamic terminal height adaptation
	frameShort := thm.FormatCovertTopMenu(80, 12, snap, recentLogs, activeEnemy)
	linesShort := strings.Split(strings.TrimRight(frameShort, "\n"), "\n")
	linesFull := strings.Split(strings.TrimRight(frame, "\n"), "\n")
	if len(linesShort) >= len(linesFull) {
		t.Errorf("Short terminal height should render fewer lines: got %d vs %d", len(linesShort), len(linesFull))
	}
}

func TestFormatHelpMenu(t *testing.T) {
	thm := NewTheme("pastel")
	snap := player.Snapshot{
		BaseStats: player.BaseStats{Name: "GuideHero"},
		CombatStats: player.CombatStats{
			Level: 5,
			HP:    100,
			MaxHP: 100,
		},
	}

	frame, totalPages := thm.FormatHelpMenu("v1.0.0", 80, 0, 0, "Help active", snap)
	if totalPages != 1 {
		t.Errorf("Expected 1 page when termHeight is 0, got %d", totalPages)
	}
	if !strings.Contains(frame, "Game Guide & Help") {
		t.Errorf("FormatHelpMenu missing title header")
	}
	if !strings.Contains(frame, "Universal Navigation") {
		t.Errorf("FormatHelpMenu missing navigation section")
	}
	if !strings.Contains(frame, "[L] Logs") || !strings.Contains(frame, "[U] Upgrades") ||
		!strings.Contains(frame, "[Z] Zones") || !strings.Contains(frame, "[S] Stats") ||
		!strings.Contains(frame, "[C] Themes") || !strings.Contains(frame, "[H] Help") ||
		!strings.Contains(frame, "[Tab] Tabs") ||
		!strings.Contains(frame, "[Esc] Back") || !strings.Contains(frame, "[qa] Quit") {
		t.Errorf("FormatHelpMenu missing navigation hotkey explanations")
	}
	if !strings.Contains(frame, "The Gameplay Loop") ||
		!strings.Contains(frame, "Battles never stop!") ||
		!strings.Contains(frame, "Level up your pet!") ||
		!strings.Contains(frame, "Spend resources on upgrades and spells!") ||
		!strings.Contains(frame, "Try your luck at the casino!") ||
		!strings.Contains(frame, "Clear zone bosses to unlock more zones!") ||
		!strings.Contains(frame, "Max out upgrades to take on the greatest challenge!") {
		t.Errorf("FormatHelpMenu missing simplified gameplay loop explanations")
	}
	// Bracketed stats removed from help menu per user requirement
	if strings.Contains(frame, "[HP 100/100]") {
		t.Errorf("FormatHelpMenu should not display bracketed stats")
	}

	// Test without player snapshot
	emptyFrame, _ := thm.FormatHelpMenu("v1.0.0", 80, 0, 0, "", player.Snapshot{})
	if !strings.Contains(emptyFrame, "Game Guide & Help") {
		t.Errorf("FormatHelpMenu empty player snapshot missing title header")
	}
}

func TestFormatHelpMenuWordWrappingAndWidthAwareness(t *testing.T) {
	thm := NewTheme("pastel")
	snap := player.Snapshot{
		BaseStats: player.BaseStats{Name: "GuideHero"},
		CombatStats: player.CombatStats{
			Level: 5,
			HP:    100,
			MaxHP: 100,
		},
	}

	testWidths := []int{120, 100, 80, 65, 50, 45}

	for _, w := range testWidths {
		frame, _ := thm.FormatHelpMenu("v1.0.0", w, 0, 0, "", snap)
		lines := strings.Split(frame, "\n")

		for lineIdx, line := range lines {
			visLen := renderer.VisibleLen(line)
			if visLen > w {
				t.Errorf("[Width %d] Line %d exceeds terminal width (%d > %d):\n%q", w, lineIdx, visLen, w, line)
			}
		}

		// Ensure all essential content remains discoverable in the output
		clean := ansiPattern.ReplaceAllString(frame, "")
		requiredSnippets := []string{
			"Universal Navigation",
			"[L] Logs",
			"[U] Upgrades",
			"[Tab] Tabs",
			"[R] Roll Tickets",
			"The Gameplay Loop",
			"Battles never stop!",
			"Level up your pet!",
			"resources on upgrades",
			"casino!",
			"Clear zone bosses",
			"greatest challenge!",
		}

		for _, snippet := range requiredSnippets {
			if !strings.Contains(clean, snippet) {
				t.Errorf("[Width %d] Expected to find snippet %q in formatted help menu frame", w, snippet)
			}
		}
	}

	// Detailed verification on standard 80-column terminal
	frame80, _ := thm.FormatHelpMenu("v1.0.0", 80, 0, 0, "", snap)
	clean80 := ansiPattern.ReplaceAllString(frame80, "")

	// 1. Verify gameplay loop simplified lines are rendered cleanly
	loopSnippets := []string{
		"Battles never stop!",
		"Level up your pet!",
		"Spend resources on upgrades and spells!",
		"Try your luck at the casino!",
		"Clear zone bosses to unlock more zones!",
		"Max out upgrades to take on the greatest challenge!",
	}
	for _, ls := range loopSnippets {
		if !strings.Contains(clean80, ls) {
			t.Errorf("[Width 80] Expected gameplay loop line %q in Help menu", ls)
		}
	}

	// 2. Verify [U] Upgrades description wrapped with hanging indent and contains [R] Roll Tickets
	lines80 := strings.Split(clean80, "\n")
	foundUpgradesRollWrapped := false
	for i, l := range lines80 {
		if strings.Contains(l, "[U] Upgrades") {
			for j := i; j < min(len(lines80), i+3); j++ {
				if strings.Contains(lines80[j], "[R] Roll Tickets") {
					foundUpgradesRollWrapped = true
					break
				}
			}
		}
	}
	if !foundUpgradesRollWrapped {
		t.Errorf("[Width 80] Expected [U] Upgrades description to wrap with '[R] Roll Tickets'")
	}

	// 4. Verify centered indentation on wide terminal (100 cols)
	frame100, _ := thm.FormatHelpMenu("v1.0.0", 100, 0, 0, "", snap)
	clean100 := ansiPattern.ReplaceAllString(frame100, "")
	for _, l := range strings.Split(clean100, "\n") {
		if strings.Contains(l, "Universal Navigation") {
			leadingSpaces := len(l) - len(strings.TrimLeft(l, " "))
			if leadingSpaces < 4 {
				t.Errorf("[Width 100] Expected centered guide indentation >= 4 spaces, got %d", leadingSpaces)
			}
			break
		}
	}
}

func TestFormatHelpMenuPaginationAndSmallHeights(t *testing.T) {
	thm := NewTheme("pastel")
	snap := player.Snapshot{
		BaseStats: player.BaseStats{Name: "GuideHero"},
		CombatStats: player.CombatStats{
			Level: 5,
			HP:    100,
			MaxHP: 100,
		},
	}

	testCases := []struct {
		width       int
		height      int
		minPages    int
		checkSingle bool
	}{
		{width: 80, height: 24, minPages: 2, checkSingle: false},
		{width: 80, height: 20, minPages: 3, checkSingle: false},
		{width: 80, height: 30, minPages: 2, checkSingle: false},
		{width: 60, height: 24, minPages: 2, checkSingle: false},
		{width: 50, height: 20, minPages: 3, checkSingle: false},
		{width: 100, height: 90, minPages: 1, checkSingle: true},
	}

	for _, tc := range testCases {
		_, totalPages := thm.FormatHelpMenu("v1.0.0", tc.width, tc.height, 0, "", snap)
		if tc.checkSingle && totalPages != 1 {
			t.Errorf("[Width %d Height %d] Expected single unified page on tall screen, got %d", tc.width, tc.height, totalPages)
		}
		if totalPages < tc.minPages {
			t.Errorf("[Width %d Height %d] Expected at least %d pages, got %d", tc.width, tc.height, tc.minPages, totalPages)
		}

		allPagesContent := ""
		for p := 0; p < totalPages; p++ {
			pFrame, pagesCount := thm.FormatHelpMenu("v1.0.0", tc.width, tc.height, p, "", snap)
			if pagesCount != totalPages {
				t.Errorf("[Width %d Height %d Page %d] Inconsistent totalPages: %d vs %d", tc.width, tc.height, p, pagesCount, totalPages)
			}

			lines := strings.Split(pFrame, "\n")
			if len(lines) > tc.height {
				t.Errorf("[Width %d Height %d Page %d] Frame line count %d exceeds terminal height %d", tc.width, tc.height, p, len(lines), tc.height)
			}

			for lineIdx, line := range lines {
				visLen := renderer.VisibleLen(line)
				if visLen > tc.width {
					t.Errorf("[Width %d Height %d Page %d] Line %d width %d exceeds termWidth %d: %q", tc.width, tc.height, p, lineIdx, visLen, tc.width, line)
				}
			}

			if totalPages > 1 {
				expectedTracker := fmt.Sprintf("Page %d of %d", p+1, totalPages)
				if !strings.Contains(pFrame, expectedTracker) {
					t.Errorf("[Width %d Height %d Page %d] Expected page tracker %q in frame", tc.width, tc.height, p, expectedTracker)
				}
				if !strings.Contains(pFrame, "N/P") {
					t.Errorf("[Width %d Height %d Page %d] Expected footer pagination hotkey [N/P] in multi-page frame", tc.width, tc.height, p)
				}
			}

			allPagesContent += "\n" + ansiPattern.ReplaceAllString(pFrame, "")
		}

		// Ensure all essential content is preserved across the paginated pages
		requiredContent := []string{
			"Universal Navigation",
			"[L] Logs",
			"[U] Upgrades",
			"[Z] Zones",
			"[S] Stats",
			"[P] Pets",
			"[qa] Quit",
			"The Gameplay Loop",
			"Battles never stop!",
			"Level up your pet!",
			"resources on upgrades",
			"casino!",
			"Clear zone bosses",
			"greatest challenge!",
		}
		for _, req := range requiredContent {
			if !strings.Contains(allPagesContent, req) {
				t.Errorf("[Width %d Height %d] Missing essential content %q across paginated pages", tc.width, tc.height, req)
			}
		}
	}
}

func TestFormatHelpMenuWidescreenSideBySide(t *testing.T) {
	thm := NewTheme("pastel")
	snap := player.Snapshot{
		BaseStats: player.BaseStats{Name: "WidescreenHero"},
		CombatStats: player.CombatStats{
			Level: 10,
			HP:    250,
			MaxHP: 250,
		},
	}

	// 1. Maximized/Wide display (width 140, height 75) -> Side-by-side mode, single page (totalPages == 1)
	frame, totalPages := thm.FormatHelpMenu("v1.0.0", 140, 75, 0, "", snap)
	if totalPages != 1 {
		t.Errorf("Expected totalPages == 1 for wide tall display (140x75), got %d", totalPages)
	}

	cleanFrame := ansiPattern.ReplaceAllString(frame, "")
	if !strings.Contains(cleanFrame, "Universal Navigation") {
		t.Errorf("Missing Universal Navigation in widescreen Help menu")
	}
	if !strings.Contains(cleanFrame, "The Gameplay Loop") {
		t.Errorf("Missing The Gameplay Loop in widescreen Help menu")
	}

	// Verify line lengths do not exceed 140 visual columns
	for lineIdx, line := range strings.Split(frame, "\n") {
		visLen := renderer.VisibleLen(line)
		if visLen > 140 {
			t.Errorf("Line %d visual length %d exceeds width 140: %q", lineIdx, visLen, line)
		}
	}

	// 2. Unconstrained height (width 120, height 0) -> Side-by-side mode, single page (totalPages == 1)
	frameUnconstrained, totalPagesUnconstrained := thm.FormatHelpMenu("v1.0.0", 120, 0, 0, "", snap)
	if totalPagesUnconstrained != 1 {
		t.Errorf("Expected totalPages == 1 for unconstrained height, got %d", totalPagesUnconstrained)
	}
	cleanUnconstrained := ansiPattern.ReplaceAllString(frameUnconstrained, "")
	if !strings.Contains(cleanUnconstrained, "Universal Navigation") || !strings.Contains(cleanUnconstrained, "The Gameplay Loop") {
		t.Errorf("Missing sections in unconstrained widescreen Help menu")
	}

	// 3. Wide but short display (width 120, height 24) -> Fallback to pagination so content isn't clipped
	_, shortPages := thm.FormatHelpMenu("v1.0.0", 120, 24, 0, "", snap)
	if shortPages <= 1 {
		t.Errorf("Expected multiple pages for short height 24, got %d", shortPages)
	}
}

func TestFormatConfigMenuWidescreen(t *testing.T) {
	thm := NewTheme("pastel")
	filters := player.DefaultLogFilterConfig()
	snap := player.Snapshot{
		BaseStats: player.BaseStats{Name: "ConfigHero"},
		CombatStats: player.CombatStats{
			Level: 15,
			HP:    300,
			MaxHP: 300,
		},
	}

	// Tab 1: Themes on wide display (width 120)
	tab1 := thm.FormatConfigMenu("v1.0.0", 120, 1, "", "pastel", filters, snap)
	cleanTab1 := ansiPattern.ReplaceAllString(tab1, "")
	if !strings.Contains(cleanTab1, "Color Themes") || strings.Contains(cleanTab1, "Color Themes [1-4]") {
		t.Errorf("Config Tab 1 expected unnumbered side-by-side theme cards, got:\n%s", cleanTab1)
	}
	if !strings.Contains(cleanTab1, "Theme Preview") {
		t.Errorf("Config Tab 1 missing Theme Preview card")
	}
	// Verify Theme Preview card wraps snugly around content
	for _, l := range strings.Split(cleanTab1, "\n") {
		if strings.Contains(l, "Theme Preview") {
			previewCardWidth := renderer.VisibleLen(strings.TrimSpace(l))
			if previewCardWidth > 85 {
				t.Errorf("Expected Theme Preview card to wrap snugly (<= 85 cols), got: %d", previewCardWidth)
			}
			break
		}
	}
	for lineIdx, line := range strings.Split(tab1, "\n") {
		if visLen := renderer.VisibleLen(line); visLen > 120 {
			t.Errorf("Tab 1 line %d length %d exceeds width 120: %q", lineIdx, visLen, line)
		}
	}

	// Tab 2: Log Filters on wide display (width 120)
	tab2 := thm.FormatConfigMenu("v1.0.0", 120, 2, "", "pastel", filters, snap)
	cleanTab2 := ansiPattern.ReplaceAllString(tab2, "")
	if !strings.Contains(cleanTab2, "Combat & Entity Filters") || !strings.Contains(cleanTab2, "Rewards & System Filters") || strings.Contains(cleanTab2, "[1-4]") {
		t.Errorf("Config Tab 2 expected unnumbered side-by-side filter cards, got:\n%s", cleanTab2)
	}
	if !strings.Contains(cleanTab2, "Reset All Filters to Default") {
		t.Errorf("Config Tab 2 missing reset filter line")
	}
	for lineIdx, line := range strings.Split(tab2, "\n") {
		if visLen := renderer.VisibleLen(line); visLen > 120 {
			t.Errorf("Tab 2 line %d length %d exceeds width 120: %q", lineIdx, visLen, line)
		}
	}

	// Tab 3: Modular Blocks on wide display (width 120)
	tab3 := thm.FormatConfigMenu("v1.0.0", 120, 3, "", "pastel", filters, snap, 45, 0)
	cleanTab3 := ansiPattern.ReplaceAllString(tab3, "")
	if !strings.Contains(cleanTab3, "Log Viewer Display Settings") {
		t.Errorf("Config Tab 3 missing Display Settings card, got:\n%s", cleanTab3)
	}
	// Verify Display Settings card wraps snugly around content
	for _, l := range strings.Split(cleanTab3, "\n") {
		if strings.Contains(l, "Log Viewer Display Settings") {
			settingsCardWidth := renderer.VisibleLen(strings.TrimSpace(l))
			if settingsCardWidth > 85 {
				t.Errorf("Expected Log Viewer Display Settings card to wrap snugly (<= 85 cols), got: %d", settingsCardWidth)
			}
			break
		}
	}
	if !strings.Contains(cleanTab3, "Modular Blocks") || strings.Contains(cleanTab3, "Modular Blocks [1-6]") {
		t.Errorf("Config Tab 3 expected unnumbered side-by-side modular block cards, got:\n%s", cleanTab3)
	}

	// Tab 3 with Prestige Unlocked: shows 12 blocks including Abyssal Masteries
	maxedHero := player.CreateMaxedTestHero("MaxPrestigeTester")
	maxSnap := maxedHero.Snapshot()
	tab3Max := thm.FormatConfigMenu("v1.0.0", 120, 3, "", "pastel", filters, maxSnap, 45, 0)
	cleanTab3Max := ansiPattern.ReplaceAllString(tab3Max, "")
	if !strings.Contains(cleanTab3Max, "Modular Blocks") || strings.Contains(cleanTab3Max, "Modular Blocks [1-6]") {
		t.Errorf("Config Tab 3 expected unnumbered side-by-side modular block cards for unlocked prestige, got:\n%s", cleanTab3Max)
	}
	if !strings.Contains(cleanTab3Max, "Abyssal Masteries") {
		t.Errorf("Config Tab 3 should show Abyssal Masteries when prestige is unlocked")
	}
	if !strings.Contains(cleanTab3, "[Full]") || !strings.Contains(cleanTab3, "[Side]") {
		t.Errorf("Config Tab 3 missing width badges [Full] or [Side]")
	}
	if !strings.Contains(cleanTab3, "Clash Visualizer (Full Width)") {
		t.Errorf("Expected Clash Visualizer to be displayed as (Full Width) in preview")
	}
	for lineIdx, line := range strings.Split(tab3, "\n") {
		if visLen := renderer.VisibleLen(line); visLen > 120 {
			t.Errorf("Tab 3 line %d length %d exceeds width 120: %q", lineIdx, visLen, line)
		}
	}

	// Verify Tab 3 at tighter side-by-side widths (104, 110) has no cut-off brackets or mid-word truncations
	for _, w := range []int{104, 110, 116} {
		t3Tight := ansiPattern.ReplaceAllString(thm.FormatConfigMenu("v1.0.0", w, 3, "", "pastel", filters, snap, 45, 0), "")
		if !strings.Contains(t3Tight, "Closest Achievements") || !strings.Contains(t3Tight, "Companion Pet Stats") ||
			!strings.Contains(t3Tight, "Location & Mastery") || !strings.Contains(t3Tight, "Equipped Sorcery") {
			t.Errorf("[Width %d] Expected clean un-truncated block names in Tab 3:\n%s", w, t3Tight)
		}
		if strings.Contains(t3Tight, "[Side] [│") || strings.Contains(t3Tight, "[Full] [│") || strings.Contains(t3Tight, "[▲│") {
			t.Errorf("[Width %d] Expected no cut-off button brackets at right border of Tab 3:\n%s", w, t3Tight)
		}
	}
}


func TestInputBufferFormatting(t *testing.T) {
	thm := NewTheme("pastel")

	// Default empty buffer
	emptyPrompt := thm.inputFormatter(">>")
	if strings.Contains(emptyPrompt, "q") {
		t.Errorf("Expected empty prompt not to contain 'q', got %q", emptyPrompt)
	}

	// Non-empty buffer
	thm.InputBuffer = "q"
	bufferedPrompt := thm.inputFormatter(">>")
	if !strings.Contains(bufferedPrompt, "q") {
		t.Errorf("Expected buffered prompt to contain 'q', got %q", bufferedPrompt)
	}

	// Verify menu frame contains input buffer
	frame := thm.FormatUpgradesMenu("v1.0.0", 80, "", player.Snapshot{})
	if !strings.Contains(frame, "q") {
		t.Errorf("Expected menu frame to include active input buffer 'q'")
	}
}

func TestFormatZoneMenuWithMastery(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayerFromSave(player.SaveData{
		Base:  player.BaseStats{Name: "ZoneExplorer", CurrentZone: zone.ProsperingGrounds},
		Stats: player.CombatStats{Level: 8, MaxHP: 100, HP: 100},
	})
	p.AddZoneXP(zone.ProsperingGrounds, 50.0) // Lvl 1, 50 XP
	p.AddZoneXP(zone.Grasslands, 100_000_000.0) // Maxed out Lvl 99
	p.RecordEnemyDefeat("boss_meadow_colossus")

	snap := p.Snapshot()
	zones := zone.GetAvailableZones(snap.Meta.EnemyDefeats)

	// Wide terminal test
	menu := thm.FormatZoneMenu("v1.0.0", 80, "", snap, zones)
	if !strings.Contains(menu, "World Zones") {
		t.Errorf("FormatZoneMenu missing title")
	}
	if !strings.Contains(menu, "Mastery:") {
		t.Errorf("FormatZoneMenu missing Mastery label")
	}
	if !strings.Contains(menu, "Lvl 1/99") {
		t.Errorf("FormatZoneMenu missing Lvl 1/99 for Prospering Grounds")
	}
	if !strings.Contains(menu, "50/67") {
		t.Errorf("FormatZoneMenu missing XP progress 50/67")
	}
	if !strings.Contains(menu, "★ Mastered (Lvl 99)") {
		t.Errorf("FormatZoneMenu missing Mastered badge for maxed Grasslands")
	}
	if !strings.Contains(menu, "+20.0% XP & Drops") {
		t.Errorf("FormatZoneMenu missing +20.0%% XP & Drops for maxed Grasslands")
	}

	// Narrow terminal test (< 65 cols)
	narrowMenu := thm.FormatZoneMenu("v1.0.0", 60, "", snap, zones)
	if !strings.Contains(narrowMenu, "World Zones") {
		t.Errorf("FormatZoneMenu missing title in narrow layout")
	}
	if !strings.Contains(narrowMenu, "Lvl 1") {
		t.Errorf("FormatZoneMenu missing Lvl 1 in narrow layout")
	}

	// Wide terminal test (>= 108 cols, side-by-side dual blocks without numbering)
	wideMenu := thm.FormatZoneMenu("v1.0.0", 120, "", snap, zones)
	if !strings.Contains(wideMenu, "World Zones") || strings.Contains(wideMenu, "World Zones [1-") {
		t.Errorf("Expected unnumbered side-by-side World Zones cards in wide terminal:\n%s", wideMenu)
	}
	if !strings.Contains(wideMenu, "Travel [Enter]") {
		t.Errorf("Expected 'Travel [Enter]' in Zone menu footer:\n%s", wideMenu)
	}
}

func TestFormatZoneMenuSpawnRateNoTruncation(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("NarrowZoneTester")
	p.AddZoneXP(zone.ProsperingGrounds, 150.0) // Lvl 4
	snap := p.Snapshot()
	zones := zone.GetAvailableZones(snap.Meta.EnemyDefeats)

	// Test across challenging widths where truncation previously happened (60, 68, 72, 75, 80, 88)
	for _, w := range []int{60, 68, 72, 75, 80, 88} {
		frame := thm.FormatZoneMenu("v1.0.0", w, "", snap, zones)
		lines := strings.Split(frame, "\n")

		foundRatBuff := false
		for lineIdx, line := range lines {
			visLen := renderer.VisibleLen(line)
			if visLen > w {
				t.Errorf("[Width %d] Line %d exceeds width limit (%d > %d): %q", w, lineIdx, visLen, w, line)
			}

			clean := ansiPattern.ReplaceAllString(line, "")
			if strings.Contains(clean, "Rats)") {
				foundRatBuff = true
			}
			// Verify that "Rats)" was not truncated to "R" or "(1.06x"
			if strings.Contains(clean, "(1.0") && !strings.Contains(clean, "Rats)") && strings.Contains(clean, "Buff") {
				t.Errorf("[Width %d] Rat buff line was truncated: %q", w, clean)
			}
		}

		if !foundRatBuff {
			t.Errorf("[Width %d] Expected to find full 'Rats)' in frame:\n%s", w, frame)
		}

		// Ensure description words are preserved across wrapped lines
		if !strings.Contains(frame, "gentle") || !strings.Contains(frame, "critters") {
			t.Errorf("[Width %d] Expected description words 'gentle' and 'critters' in frame", w)
		}
	}
}

func TestFormatCombatEventZoneLevelUp(t *testing.T) {
	thm := NewTheme("pastel")
	evt := &combat.CombatEvent{
		Type:    combat.EventZoneLevelUp,
		Message: "ZONE LEVEL UP: Prospering Grounds reached Level 2 (+0.2% XP & Resources)!",
	}

	res := thm.FormatCombatEvent(evt)
	if !strings.Contains(res, "🌟") || !strings.Contains(res, "ZONE LEVEL UP") {
		t.Errorf("Expected star icon and level up message, got %q", res)
	}

	// Also verify FormatLogEvent
	logEvt := game.LogEvent{
		Type:        game.LogCombat,
		CombatEvent: evt,
	}
	logRes := thm.FormatLogEvent(logEvt)
	if !strings.Contains(logRes, "🌟") || !strings.Contains(logRes, "ZONE LEVEL UP") {
		t.Errorf("Expected star icon in FormatLogEvent, got %q", logRes)
	}

	// System log variant
	sysEvt := game.LogEvent{
		Type:      game.LogSystem,
		SystemMsg: "ZONE LEVEL UP: Grasslands reached Level 50 (+10.0% XP & Resources)!",
	}
	sysRes := thm.FormatLogEvent(sysEvt)
	if !strings.Contains(sysRes, "🌟") || !strings.Contains(sysRes, "ZONE LEVEL UP") {
		t.Errorf("Expected star icon in system FormatLogEvent, got %q", sysRes)
	}
}

func TestFormatPlayerStatsZoneMastery(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("MasteryHero")
	p.AddZoneXP(zone.ProsperingGrounds, 500_000.0) // Reach level 50+
	snap := p.Snapshot()

	rows := BuildPlayerStats(snap, nil)
	var foundMastery bool
	for _, r := range rows {
		if r.Label == "Active Zone Mastery" {
			foundMastery = true
			if !strings.Contains(r.Value, "Level") || !strings.Contains(r.Value, "%") {
				t.Errorf("Expected Level and %% in Active Zone Mastery, got %q", r.Value)
			}
		}
	}
	if !foundMastery {
		t.Errorf("Active Zone Mastery row not found in BuildPlayerStats")
	}

	menu, _ := thm.FormatPlayerStatsMenu("v1.0.0", 80, 80, 0, "", snap, nil)
	if !strings.Contains(menu, "Active Zone Mastery") {
		t.Errorf("FormatPlayerStatsMenu missing Active Zone Mastery row")
	}
}

func TestFormatPetMenu(t *testing.T) {
	thm := NewTheme("pastel")

	pets := []*pet.Pet{
		{
			ID:            "trusty_mouse",
			Name:          "Trusty Mouse",
			Description:   "A loyal little companion.",
			UnlockPercent: 0.0,
			BaseHit:       3,
			HitPerLevel:   1,
			Chance:        0.65,
			CritChance:    0.02,
			CritDamage:    0.20,
			Interval:      12 * time.Second,
		},
		{
			ID:             "friendly_bat",
			Name:           "Friendly Bat",
			Description:    "Flits through shadows with acute hearing.",
			UnlockPercent:  20.0,
			BaseHit:        6,
			HitPerLevel:    1,
			Chance:         0.75,
			CritChance:     0.05,
			CritDamage:     0.25,
			DoubleHit:      0.03,
			Interval:       9500 * time.Millisecond,
			BuffChance:     0.05,
		},
	}
	petCache := pet.NewCache(pets)

	p := player.NewPlayer("PetMaster")
	p.SetPetCache(petCache)
	p.EquipPet("trusty_mouse", 0.0)
	snap := p.Snapshot()

	// 1. Standard layout test
	frame := thm.FormatPetMenu("v1.0.0", 80, "Pet selected!", snap, pets, 10.0)
	if !strings.Contains(frame, "Pet Companions") {
		t.Errorf("FormatPetMenu missing title header")
	}
	if !strings.Contains(frame, "Trusty Mouse") {
		t.Errorf("FormatPetMenu missing Trusty Mouse")
	}
	if !strings.Contains(frame, "EQUIPPED") {
		t.Errorf("FormatPetMenu missing EQUIPPED badge")
	}
	if strings.Contains(frame, "Friendly Bat") {
		t.Errorf("FormatPetMenu should obfuscate name of locked companion Friendly Bat")
	}
	if strings.Contains(frame, "+5.0% Hit") {
		t.Errorf("FormatPetMenu should obfuscate buffs of locked companion Friendly Bat")
	}
	if strings.Contains(frame, "Flits through shadows") {
		t.Errorf("FormatPetMenu should obfuscate description of locked companion Friendly Bat")
	}
	if !strings.Contains(frame, "??? (Locked Companion)") {
		t.Errorf("FormatPetMenu missing obfuscated placeholder for locked companion")
	}
	if !strings.Contains(frame, "Requires 20% Bestiary") {
		t.Errorf("FormatPetMenu missing unlock requirement for locked companion")
	}
	if !strings.Contains(frame, "Pet selected!") {
		t.Errorf("FormatPetMenu missing status message")
	}
	if !strings.Contains(frame, "Equip") || !strings.Contains(frame, "Unequip") {
		t.Errorf("FormatPetMenu missing menu controls")
	}

	// 2. Unlocked pet test at 25% Bestiary
	frameUnlocked := thm.FormatPetMenu("v1.0.0", 80, "", snap, pets, 25.0)
	if strings.Contains(frameUnlocked, "Requires 20% Bestiary") {
		t.Errorf("Friendly Bat should be unlocked at 25%% bestiary")
	}
	if !strings.Contains(frameUnlocked, "Friendly Bat") {
		t.Errorf("Friendly Bat should be revealed when unlocked")
	}
	if !strings.Contains(frameUnlocked, "+5.0% Hit") {
		t.Errorf("FormatPetMenu missing buff summary for Friendly Bat when unlocked")
	}
	if !strings.Contains(frameUnlocked, "Flits through shadows") {
		t.Errorf("FormatPetMenu missing description for Friendly Bat when unlocked")
	}

	// 3. Narrow layout test
	narrowFrame := thm.FormatPetMenu("v1.0.0", 55, "", snap, pets, 0.0)
	if !strings.Contains(narrowFrame, "Pet Companions") || !strings.Contains(narrowFrame, "Trusty Mouse") {
		t.Errorf("FormatPetMenu narrow layout missing essential elements")
	}

	// 4. Wide layout test (side-by-side blocks without numbering, with XP bar, and Chuck's [Requires ???])
	allSeedPetsCache, err := pet.LoadFromFS(resources.Seeds, "seeds/pet.json")
	if err != nil {
		t.Fatalf("Failed to load seed pets: %v", err)
	}
	allSeedPets := allSeedPetsCache.All()
	p.SetPetCache(allSeedPetsCache)
	snapSeed := p.Snapshot()

	for _, w := range []int{76, 80, 90, 100, 104, 110, 120} {
		frameSeed := thm.FormatPetMenu("v1.0.0", w, "", snapSeed, allSeedPets, 9.2)
		if strings.Contains(frameSeed, "Bestiary: 9.2%") || strings.Contains(frameSeed, "Bestiary Progress:") {
			t.Errorf("[Width %d] Expected Bestiary %% to be removed from FormatPetMenu:\n%s", w, frameSeed)
		}
		if !strings.Contains(frameSeed, "[Requires ???]") || strings.Contains(frameSeed, "999%") {
			t.Errorf("[Width %d] Expected Chuck (#7) to display '[Requires ???]' instead of '999%%':\n%s", w, frameSeed)
		}
		if !strings.Contains(frameSeed, "★ EQUIPPED") || !strings.Contains(frameSeed, "(x1.2)") || !strings.Contains(frameSeed, "faithfully") || !strings.Contains(frameSeed, "side.") {
			t.Errorf("[Width %d] Expected full non-truncated pet stats and description in FormatPetMenu:\n%s", w, frameSeed)
		}
		if !strings.Contains(frameSeed, "[Requires 20% Bestiary]") || !strings.Contains(frameSeed, "[Requires 100% Bestiary]") {
			t.Errorf("[Width %d] Expected non-truncated Bestiary requirement tags in FormatPetMenu:\n%s", w, frameSeed)
		}
		if strings.Contains(frameSeed, "Companions [1-") || strings.Contains(frameSeed, "Unequip [0]") {
			t.Errorf("[Width %d] Expected numbering and [0] unequip to be removed from FormatPetMenu:\n%s", w, frameSeed)
		}
	}
}

func TestPetUpgradesAbyssalAndCasinoUI(t *testing.T) {
	thm := NewTheme("tokyonight")
	pets := []*pet.Pet{
		{
			ID:            "trusty_mouse",
			Name:          "Trusty Mouse",
			UnlockPercent: 0.0,
			BaseHit:       10,
			Interval:      3 * time.Second,
			BuffHPPct:     0.03,
		},
	}
	petCache := pet.NewCache(pets)

	p := player.NewPlayer("PetLord")
	p.SetPetCache(petCache)
	p.EquipPet("trusty_mouse", 0.0)
	p.AddCompanionCrystals(1500)
	p.AddTicket(10)
	p.AddNightCrystals(25)

	// 1. Check Pet Companions Roster displays the upgrade percentage tracker
	snap := p.Snapshot()
	rosterFrame := thm.FormatPetMenu("v1.0.0", 80, "", snap, pets, 0.0)
	if !strings.Contains(rosterFrame, "Upgrades:") || !strings.Contains(rosterFrame, "0.0% (0/693)") {
		t.Errorf("FormatPetMenu missing initial upgrade tracker '0.0%% (0/693)', got:\n%s", rosterFrame)
	}

	// Buy 1 upgrade and check tracker updates
	p.BuyPetUpgrade(pet.UpgradeAttack)
	snap = p.Snapshot()
	rosterFrameAfter := thm.FormatPetMenu("v1.0.0", 80, "", snap, pets, 0.0)
	if !strings.Contains(rosterFrameAfter, "Upgrades:") || !strings.Contains(rosterFrameAfter, "0.1% (1/693)") {
		t.Errorf("FormatPetMenu missing updated upgrade tracker '0.1%% (1/693)', got:\n%s", rosterFrameAfter)
	}

	// 2. FormatPetUpgradesMenu
	upgradesFrame := thm.FormatPetUpgradesMenu("v1.0.0", 80, "Purchased attack upgrade!", snap, 0)
	if !strings.Contains(upgradesFrame, "💎 Companion Resources") {
		t.Errorf("FormatPetUpgradesMenu missing centered Companion Resources treasury block")
	}
	if !strings.Contains(upgradesFrame, "Companion Crystals") {
		t.Errorf("FormatPetUpgradesMenu missing Companion Crystals count")
	}
	if !strings.Contains(upgradesFrame, "Purchased attack upgrade!") {
		t.Errorf("FormatPetUpgradesMenu missing status message")
	}
	for _, u := range pet.AllPetUpgradeTypes {
		if !strings.Contains(upgradesFrame, u.Name()) {
			t.Errorf("FormatPetUpgradesMenu missing upgrade stat: %s", u.Name())
		}
	}

	// 3. FormatPetCasinoMenu (Standard Lucky Casino mode when pet not maxed)
	casinoFrame := thm.FormatPetCasinoMenu("v1.0.0", 80, "", snap, 0)
	if !strings.Contains(casinoFrame, "The Lucky Pet Casino") {
		t.Errorf("FormatPetCasinoMenu expected The Lucky Pet Casino, got:\n%s", casinoFrame)
	}
	if !strings.Contains(casinoFrame, "Roll 1 Ticket") || !strings.Contains(casinoFrame, "Roll 5 Tickets") {
		t.Errorf("FormatPetCasinoMenu missing standard roll options")
	}
	if !strings.Contains(casinoFrame, thm.AltText.Sprint("upgrades!")) {
		t.Errorf("FormatPetCasinoMenu expected wrapped 'upgrades!' to be styled with AltText theme color")
	}

	// 4. FormatPetAbyssalMenu (Locked when pet not maxed)
	abyssalLockedFrame := thm.FormatPetAbyssalMenu("v1.0.0", 80, "", snap, 0)
	if !strings.Contains(abyssalLockedFrame, "Abyssal Realm Locked") {
		t.Errorf("FormatPetAbyssalMenu expected Abyssal Realm Locked for unmaxed pet")
	}

	// Now max out pet
	p.AddCompanionCrystals(1000000)
	for _, u := range pet.AllPetUpgradeTypes {
		for lvl := 0; lvl < 99; lvl++ {
			p.BuyPetUpgrade(u)
		}
	}
	snapMaxed := p.Snapshot()
	if !snapMaxed.IsEquippedPetMaxed() {
		t.Fatalf("Expected pet to be maxed")
	}

	// 5. FormatPetAbyssalMenu (Unlocked for maxed pet)
	abyssalUnlockedFrame := thm.FormatPetAbyssalMenu("v1.0.0", 80, "", snapMaxed, 0)
	if !strings.Contains(abyssalUnlockedFrame, "🔮 Abyssal Treasury") {
		t.Errorf("FormatPetAbyssalMenu missing Abyssal Treasury card")
	}
	if !strings.Contains(abyssalUnlockedFrame, "Smelt 50% Companion Crystals") {
		t.Errorf("FormatPetAbyssalMenu missing Smelt 50%% Companion Crystals option")
	}
	if !strings.Contains(abyssalUnlockedFrame, "5,000 💎 : 1 🔮") {
		t.Errorf("FormatPetAbyssalMenu missing 5,000 💎 : 1 🔮 exchange rate notice")
	}
	if !strings.Contains(abyssalUnlockedFrame, "The Abyssal Pet Casino") {
		t.Errorf("FormatPetAbyssalMenu missing embedded The Abyssal Pet Casino box")
	}
	for _, pu := range pet.AllPetPrestigeUpgradeTypes {
		if !strings.Contains(abyssalUnlockedFrame, pu.Name()) {
			t.Errorf("FormatPetAbyssalMenu missing abyssal mastery: %s", pu.Name())
		}
	}

	// 6. FormatPetCasinoMenu (Abyssal Casino mode when pet is maxed)
	abyssalCasinoFrame := thm.FormatPetCasinoMenu("v1.0.0", 80, "", snapMaxed, 0)
	if !strings.Contains(abyssalCasinoFrame, "The Abyssal Pet Casino") {
		t.Errorf("FormatPetCasinoMenu expected The Abyssal Pet Casino for maxed pet, got:\n%s", abyssalCasinoFrame)
	}
	if !strings.Contains(abyssalCasinoFrame, "Roll ALL Tickets") {
		t.Errorf("FormatPetCasinoMenu missing Roll ALL Tickets in Abyssal mode")
	}
	if !strings.Contains(abyssalCasinoFrame, "10% Success") {
		t.Errorf("FormatPetCasinoMenu missing 10%% Success notice in Abyssal mode")
	}
}

func TestFormatCombatEventCritAfterNames(t *testing.T) {
	thm := NewTheme("tokyonight")

	// 1. Physical attack crit
	hitEvt := &combat.CombatEvent{
		Type: combat.EventHit,
		HitData: &combat.HitContext{
			AttackerName: "Hero",
			TargetName:   "Boss",
			DamageDealt:  500,
			TargetHP:     1000,
			IsCrit:       true,
		},
	}
	hitStr := thm.FormatCombatEvent(hitEvt)
	closeBracketIdx := strings.Index(hitStr, "]")
	critIdx := strings.Index(hitStr, "⚡ CRIT!")
	if closeBracketIdx == -1 || critIdx == -1 || critIdx < closeBracketIdx {
		t.Errorf("Expected '⚡ CRIT!' to appear AFTER closing bracket in physical hit, got: %s", hitStr)
	}

	// 2. Direct spell strike crit
	sorcEvt := &combat.CombatEvent{
		Type: combat.EventSorcery,
		SorceryData: &combat.SorceryContext{
			CasterName: "Hero",
			TargetName: "Boss",
			SpellName:  "Flame Dart",
			Icon:       "🔥",
			School:     sorcery.Fire,
			Damage:     750,
			TargetHP:   250,
			IsCrit:     true,
		},
	}
	sorcStr := thm.FormatCombatEvent(sorcEvt)
	closeBracketIdx = strings.Index(sorcStr, "]")
	critIdx = strings.Index(sorcStr, "⚡ CRIT!")
	if closeBracketIdx == -1 || critIdx == -1 || critIdx < closeBracketIdx {
		t.Errorf("Expected '⚡ CRIT!' to appear AFTER closing bracket in spell strike, got: %s", sorcStr)
	}

	// 3. Status DoT tick crit (e.g. Pyroclasm burn tick)
	dotEvt := &combat.CombatEvent{
		Type: combat.EventStatusTick,
		SorceryData: &combat.SorceryContext{
			TargetName: "Boss",
			SpellName:  "Pyroclasm",
			Icon:       "☄️",
			School:     sorcery.Fire,
			Damage:     2552,
			TargetHP:   924,
			IsDoT:      true,
			IsCrit:     true,
		},
	}
	dotStr := thm.FormatCombatEvent(dotEvt)
	closeBracketIdx = strings.Index(dotStr, "]")
	critIdx = strings.Index(dotStr, "⚡ CRIT!")
	if closeBracketIdx == -1 || critIdx == -1 || critIdx < closeBracketIdx {
		t.Errorf("Expected '⚡ CRIT!' to appear AFTER closing bracket in DoT tick, got: %s", dotStr)
	}

	// 4. Status HoT tick crit
	hotEvt := &combat.CombatEvent{
		Type: combat.EventStatusTick,
		SorceryData: &combat.SorceryContext{
			CasterName: "Hero",
			TargetName: "Hero",
			SpellName:  "Verdant Growth",
			Icon:       "🌿",
			School:     sorcery.Earth,
			Heal:       150,
			TargetHP:   1000,
			IsHoT:      true,
			IsCrit:     true,
		},
	}
	hotStr := thm.FormatCombatEvent(hotEvt)
	closeBracketIdx = strings.Index(hotStr, "]")
	critIdx = strings.Index(hotStr, "⚡ CRIT!")
	if closeBracketIdx == -1 || critIdx == -1 || critIdx < closeBracketIdx {
		t.Errorf("Expected '⚡ CRIT!' to appear AFTER closing bracket in HoT tick, got: %s", hotStr)
	}
}

func TestFormatCombatEventUniqueCombatantHighlighting(t *testing.T) {
	themes := []string{"pastel", "neon", "catppuccin", "tokyonight"}

	for _, themeName := range themes {
		thm := NewTheme(themeName)

		// 1. Player attack hit: 🗡️ icon, Player in SneedBold (Blue), Enemy in MonsterBold (Red)
		playerHit := thm.FormatCombatEvent(&combat.CombatEvent{
			Type: combat.EventHit,
			HitData: &combat.HitContext{
				AttackerName: "Hero",
				TargetName:   "Goblin",
				DamageDealt:  35,
				TargetHP:     15,
			},
		})
		if !strings.Contains(playerHit, "🗡️ ") {
			t.Errorf("[%s] Expected player hit to start with 🗡️, got: %s", themeName, playerHit)
		}
		if !strings.Contains(playerHit, thm.SneedBold.Sprint("Hero")) {
			t.Errorf("[%s] Expected player attacker 'Hero' styled with SneedBold, got: %s", themeName, playerHit)
		}
		if !strings.Contains(playerHit, thm.MonsterBold.Sprint("Goblin")) {
			t.Errorf("[%s] Expected monster target 'Goblin' styled with MonsterBold, got: %s", themeName, playerHit)
		}

		// 2. Pet attack hit: 🐾 icon, Pet in PetBold (Green), Enemy in MonsterBold (Red)
		petHit := thm.FormatCombatEvent(&combat.CombatEvent{
			Type: combat.EventHit,
			HitData: &combat.HitContext{
				AttackerName: "Trusty Mouse",
				TargetName:   "Goblin",
				DamageDealt:  6,
				TargetHP:     9,
				IsPet:        true,
			},
		})
		if !strings.Contains(petHit, "🐾 ") {
			t.Errorf("[%s] Expected pet hit to start with 🐾, got: %s", themeName, petHit)
		}
		if !strings.Contains(petHit, thm.PetBold.Sprint("Trusty Mouse")) {
			t.Errorf("[%s] Expected pet attacker 'Trusty Mouse' styled with PetBold, got: %s", themeName, petHit)
		}
		if !strings.Contains(petHit, thm.MonsterBold.Sprint("Goblin")) {
			t.Errorf("[%s] Expected monster target 'Goblin' styled with MonsterBold, got: %s", themeName, petHit)
		}

		// 3. Enemy attack hit: 👾 icon, Enemy in MonsterBold (Red), Player in SneedBold (Blue)
		enemyHit := thm.FormatCombatEvent(&combat.CombatEvent{
			Type: combat.EventHit,
			HitData: &combat.HitContext{
				AttackerName: "Goblin",
				TargetName:   "Hero",
				DamageDealt:  12,
				TargetHP:     88,
				IsEnemy:      true,
			},
		})
		if !strings.Contains(enemyHit, "👾 ") {
			t.Errorf("[%s] Expected enemy hit to start with 👾, got: %s", themeName, enemyHit)
		}
		if !strings.Contains(enemyHit, thm.MonsterBold.Sprint("Goblin")) {
			t.Errorf("[%s] Expected enemy attacker 'Goblin' styled with MonsterBold, got: %s", themeName, enemyHit)
		}
		if !strings.Contains(enemyHit, thm.SneedBold.Sprint("Hero")) {
			t.Errorf("[%s] Expected player target 'Hero' styled with SneedBold, got: %s", themeName, enemyHit)
		}

		// 4. Player miss: 🗡️ [Hero] 💨 missed!, Player in SneedBold
		playerMiss := thm.FormatCombatEvent(&combat.CombatEvent{
			Type: combat.EventMiss,
			HitData: &combat.HitContext{
				AttackerName: "Hero",
				TargetName:   "Goblin",
				IsMiss:       true,
			},
		})
		if !strings.Contains(playerMiss, "🗡️") || !strings.Contains(playerMiss, "[") || !strings.Contains(playerMiss, "💨 missed!") {
			t.Errorf("[%s] Expected player miss format with brackets and 💨 missed!, got: %s", themeName, playerMiss)
		}
		if !strings.Contains(playerMiss, thm.SneedBold.Sprint("Hero")) {
			t.Errorf("[%s] Expected player 'Hero' styled with SneedBold on miss, got: %s", themeName, playerMiss)
		}

		// 5. Pet miss: 🐾 [Trusty Mouse] 💨 missed!, Pet in PetBold
		petMiss := thm.FormatCombatEvent(&combat.CombatEvent{
			Type: combat.EventMiss,
			HitData: &combat.HitContext{
				AttackerName: "Trusty Mouse",
				TargetName:   "Goblin",
				IsMiss:       true,
				IsPet:        true,
			},
		})
		if !strings.Contains(petMiss, "🐾") || !strings.Contains(petMiss, "[") || !strings.Contains(petMiss, "💨 missed!") {
			t.Errorf("[%s] Expected pet miss format with brackets and 💨 missed!, got: %s", themeName, petMiss)
		}
		if !strings.Contains(petMiss, thm.PetBold.Sprint("Trusty Mouse")) {
			t.Errorf("[%s] Expected pet 'Trusty Mouse' styled with PetBold on miss, got: %s", themeName, petMiss)
		}

		// 6. Enemy miss: 👾 [Goblin] 💨 missed!, Enemy in MonsterBold
		enemyMiss := thm.FormatCombatEvent(&combat.CombatEvent{
			Type: combat.EventMiss,
			HitData: &combat.HitContext{
				AttackerName: "Goblin",
				TargetName:   "Hero",
				IsMiss:       true,
				IsEnemy:      true,
			},
		})
		if !strings.Contains(enemyMiss, "👾") || !strings.Contains(enemyMiss, "[") || !strings.Contains(enemyMiss, "💨 missed!") {
			t.Errorf("[%s] Expected enemy miss format with brackets and 💨 missed!, got: %s", themeName, enemyMiss)
		}
		if !strings.Contains(enemyMiss, thm.MonsterBold.Sprint("Goblin")) {
			t.Errorf("[%s] Expected enemy 'Goblin' styled with MonsterBold on miss, got: %s", themeName, enemyMiss)
		}

		// 7. Enemy encounter: ⚔️ [Monster in MonsterBold] encountered! (in Combat bold)
		encEvt := thm.FormatCombatEvent(&combat.CombatEvent{
			Type:    combat.EventEncounter,
			Message: "Goblin encountered!",
			HitData: &combat.HitContext{
				TargetName: "Goblin",
				IsEnemy:    true,
			},
		})
		if !strings.Contains(encEvt, "⚔️") {
			t.Errorf("[%s] Expected encounter to contain ⚔️, got: %s", themeName, encEvt)
		}
		if !strings.Contains(encEvt, thm.MonsterBold.Sprint("Goblin")) {
			t.Errorf("[%s] Expected monster name 'Goblin' styled with MonsterBold, got: %s", themeName, encEvt)
		}
		if !strings.Contains(encEvt, thm.Combat.Sprint("encountered!")) {
			t.Errorf("[%s] Expected 'encountered!' styled with Combat bold, got: %s", themeName, encEvt)
		}
	}
}

func TestFormatUpgradesMenuWithTickets(t *testing.T) {
	thm := NewTheme("tokyonight")
	p := player.NewPlayer("Upgrader")
	p.AddTicket(3)

	// Permanent Upgrades should now include embedded Smelter and Lucky Casino boxes underneath
	upgStr := thm.FormatUpgradesMenu("v1.0.0", 80, "", p.Snapshot())
	if !strings.Contains(upgStr, "The Smelter") || !strings.Contains(upgStr, "Smelt 50% Iron") || !strings.Contains(upgStr, "Smelt 50% Silver") {
		t.Errorf("Expected embedded 50%% Smelter box in FormatUpgradesMenu, got:\n%s", upgStr)
	}
	if !strings.Contains(upgStr, "The Lucky Casino") || !strings.Contains(upgStr, "Roll 1 Ticket") || !strings.Contains(upgStr, "Roll 5 Tickets") {
		t.Errorf("Expected embedded Lucky Casino box in FormatUpgradesMenu, got:\n%s", upgStr)
	}

	// Casino menu should display standard ticket rolling and milestone progress
	casinoStr := thm.FormatCasinoMenu("v1.0.0", 80, "", p.Snapshot(), 0, 35)
	if !strings.Contains(casinoStr, "The Lucky Casino") {
		t.Errorf("FormatCasinoMenu missing 'The Lucky Casino', got: %s", casinoStr)
	}
	if !strings.Contains(casinoStr, "Roll 1 Ticket") || !strings.Contains(casinoStr, "Roll 5 Tickets") {
		t.Errorf("FormatCasinoMenu missing ticket roll options, got: %s", casinoStr)
	}
	if !strings.Contains(casinoStr, "3 Tickets Available") {
		t.Errorf("FormatCasinoMenu missing '3 Tickets Available', got: %s", casinoStr)
	}
	if !strings.Contains(casinoStr, "3+ Bonus: 0/5") {
		t.Errorf("FormatCasinoMenu missing milestone progress '3+ Bonus: 0/5', got: %s", casinoStr)
	}
	if !strings.Contains(casinoStr, "Roll [→]") {
		t.Errorf("FormatCasinoMenu missing 'Roll [→]' in footer, got: %s", casinoStr)
	}

	// Redeem 4 tickets to test 4/5 bonus imminent message in Casino
	p.AddTicket(1)
	for range 4 {
		_, err := p.RedeemTicket()
		if err != nil {
			t.Fatalf("RedeemTicket failed: %v", err)
		}
	}
	snap4 := p.Snapshot()
	if snap4.Meta.TicketsRedeemed != 4 {
		t.Fatalf("Expected 4 tickets redeemed, got %d", snap4.Meta.TicketsRedeemed)
	}
	casinoStr4 := thm.FormatCasinoMenu("v1.0.0", 80, "", snap4, 0, 35)
	if !strings.Contains(casinoStr4, "3+ BONUS NEXT! (4/5)") {
		t.Errorf("FormatCasinoMenu missing bonus next message, got: %s", casinoStr4)
	}
}

func TestTicketLogEventFormatting(t *testing.T) {
	thm := NewTheme("neon")

	// Case 1: Message without leading icon
	evt := game.LogEvent{
		Type:      game.LogSystem,
		SystemMsg: "Ticket Roll! Granted 3 Upgrade(s): Max Health +2 (Lvl 3), Hit Damage +1 (Lvl 2)",
	}
	formatted := thm.FormatLogEvent(evt)
	if !strings.Contains(formatted, "🎟️") {
		t.Errorf("Expected ticket icon in formatted log, got: %s", formatted)
	}
	if !strings.Contains(formatted, "Ticket Roll!") {
		t.Errorf("Expected Ticket Roll! in formatted log, got: %s", formatted)
	}
	if strings.Count(formatted, "🎟️") != 1 {
		t.Errorf("Expected exactly 1 ticket icon, got: %s", formatted)
	}

	// Case 2: Message already containing leading 🎟️ emoji (e.g. from bannerText in ui.go)
	evtWithEmoji := game.LogEvent{
		Type:      game.LogSystem,
		SystemMsg: "🎟️ Ticket Roll! Granted 1 Upgrade(s): Auto-Healer +1 (Lvl 5)",
	}
	formattedWithEmoji := thm.FormatLogEvent(evtWithEmoji)
	if strings.Count(formattedWithEmoji, "🎟️") != 1 {
		t.Errorf("Expected duplicate ticket emoji to be cleaned up, got: %s", formattedWithEmoji)
	}
	if !strings.Contains(formattedWithEmoji, "Ticket Roll! Granted 1 Upgrade(s): Auto-Healer +1 (Lvl 5)") {
		t.Errorf("Expected message text preserved, got: %s", formattedWithEmoji)
	}
}

func TestWrapStatusMessageWidthAwareness(t *testing.T) {
	thm := NewTheme("pastel")

	// 1. ANSI-styled reward notification exceeding 80 columns: drops down after colon into 2 lines
	banner := "🎟️ Ticket Roll! Granted 2 Upgrade(s): Hit Damage +1 (Lvl 2), Max Health +1 (Lvl 2)"
	ansiBanner := "\x1b[32;1m" + banner + "\x1b[0m"

	// On 80-width terminal (maxWidth = 76), banner (visLen 84) must drop down into 2 lines
	wrapped80 := thm.WrapStatusMessage(ansiBanner, 80)
	lines80 := strings.Split(wrapped80, "\n")
	if len(lines80) != 2 {
		t.Fatalf("Expected 2 lines on 80-width terminal, got %d:\n%s", len(lines80), wrapped80)
	}
	if !strings.Contains(lines80[0], "🎟️ Ticket Roll! Granted 2 Upgrade(s):") {
		t.Errorf("Expected line 1 to contain header, got: %s", lines80[0])
	}
	if !strings.Contains(lines80[1], "Hit Damage +1 (Lvl 2), Max Health +1 (Lvl 2)") {
		t.Errorf("Expected line 2 to contain upgrades, got: %s", lines80[1])
	}
	// Check that both lines preserve ANSI styling (have escape codes and reset)
	for i, l := range lines80 {
		if !strings.Contains(l, "\x1b[32;1m") || !strings.Contains(l, "\x1b[0m") {
			t.Errorf("Line %d missing ANSI styling or reset: %q", i, l)
		}
		if renderer.VisibleLen(l) > 76 {
			t.Errorf("Line %d visual length %d exceeds maxWidth 76: %s", i, renderer.VisibleLen(l), l)
		}
	}

	// On 120-width terminal (maxWidth = 116), banner (visLen 84) fits on 1 line
	wrapped120 := thm.WrapStatusMessage(ansiBanner, 120)
	lines120 := strings.Split(wrapped120, "\n")
	if len(lines120) != 1 {
		t.Errorf("Expected 1 line on 120-width terminal, got %d:\n%s", len(lines120), wrapped120)
	}

	// On narrow 40-width terminal (maxWidth = 36), banner wraps across 3 or more lines cleanly
	wrapped40 := thm.WrapStatusMessage(ansiBanner, 40)
	lines40 := strings.Split(wrapped40, "\n")
	if len(lines40) < 3 {
		t.Fatalf("Expected at least 3 lines on 40-width terminal, got %d:\n%s", len(lines40), wrapped40)
	}
	for i, l := range lines40 {
		w := renderer.VisibleLen(l)
		if w > 36 {
			t.Errorf("Narrow line %d width %d exceeds 36: %s", i, w, l)
		}
	}

	// 2. Long 5-ticket redemption message wrapping
	longBanner := "\x1b[32;1m🎟️ 5 Tickets Redeemed! Granted 5 Upgrades: Hit Damage +2 (Lvl 4), Max Health +2 (Lvl 4), Crit Chance +1 (Lvl 2), Speed +1 (Lvl 2)\x1b[0m"
	wrapped60 := thm.WrapStatusMessage(longBanner, 60)
	lines60 := strings.Split(wrapped60, "\n")
	if len(lines60) != 3 {
		t.Fatalf("Expected 3 lines on 60-width terminal, got %d:\n%s", len(lines60), wrapped60)
	}
	for i, l := range lines60 {
		w := renderer.VisibleLen(l)
		if w > 56 {
			t.Errorf("Line %d width %d exceeds 56: %s", i, w, l)
		}
	}
}

func TestFormatUpgradesMenuWidthAwareStatusNotification(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("RollTester")
	p.AddTicket(5)

	banner := thm.Success.Sprint("🎟️ Ticket Roll! Granted 2 Upgrade(s): Hit Damage +1 (Lvl 2), Max Health +1 (Lvl 2)")

	// Format upgrades menu with the banner on 80-column terminal
	frame := thm.FormatUpgradesMenu("v1.0.0", 80, banner, p.Snapshot())
	lines := strings.Split(frame, "\n")

	// Verify no line in the entire frame exceeds 80 columns visual width
	for i, l := range lines {
		w := renderer.VisibleLen(l)
		if w > 80 {
			t.Errorf("Frame line %d exceeds 80 columns (width %d): %s", i, w, l)
		}
	}

	// Verify the status notification was rendered across 2 lines in the frame
	foundHeader := false
	foundDetails := false
	for _, l := range lines {
		if strings.Contains(l, "🎟️ Ticket Roll! Granted 2 Upgrade(s):") {
			foundHeader = true
		}
		if strings.Contains(l, "Hit Damage +1 (Lvl 2), Max Health +1 (Lvl 2)") {
			foundDetails = true
		}
	}
	if !foundHeader || !foundDetails {
		t.Errorf("Expected both header and details lines in upgrades menu frame, foundHeader=%v, foundDetails=%v", foundHeader, foundDetails)
	}

	// Frame without status banner shows waiting-for-input indicator
	frameNoStatus := thm.FormatUpgradesMenu("v1.0.0", 80, "", p.Snapshot())
	cleanNoStatus := ansiPattern.ReplaceAllString(frameNoStatus, "")
	if !strings.Contains(cleanNoStatus, "Waiting for input...") {
		t.Errorf("Expected 'Waiting for input...' indicator in menu when statusMsg is empty, got:\n%s", cleanNoStatus)
	}
}

func TestFormatTextCenterAutoWraps(t *testing.T) {
	thm := NewTheme("pastel")
	longText := thm.Error.Sprint("This is a very long error message that definitely exceeds forty terminal character columns")

	centered := thm.formatTextCenter(longText, 40)
	lines := strings.Split(centered, "\n")
	if len(lines) < 2 {
		t.Errorf("Expected formatTextCenter to wrap long line into multiple lines, got %d", len(lines))
	}
	for i, l := range lines {
		if renderer.VisibleLen(l) != 40 {
			t.Errorf("Expected centered wrapped line %d to have visual width 40, got %d", i, renderer.VisibleLen(l))
		}
	}
}

func TestFormatCharacterSelectionMenuLockedSlots(t *testing.T) {
	thm := NewTheme("pastel")
	slots := []save.SaveSlotPreview{
		{Slot: 1, Exists: true, Name: "ActiveHero", Level: 12, TimePlayed: 30 * time.Minute, IsLocked: true, LockPID: 4321},
		{Slot: 2, Exists: false, IsLocked: true, LockPID: 9876},
		{Slot: 3, Exists: false},
	}
	frame := thm.FormatCharacterSelectionMenu(slots, "v1.0.0", 80, "")

	if !strings.Contains(frame, "ActiveHero") {
		t.Errorf("Expected ActiveHero in locked slot 1")
	}
	if !strings.Contains(frame, "[IN USE - PID 4321]") {
		t.Errorf("Expected [IN USE - PID 4321] badge for slot 1")
	}
	if !strings.Contains(frame, "[IN USE - PID 9876]") {
		t.Errorf("Expected [IN USE - PID 9876] badge for slot 2")
	}
	if !strings.Contains(frame, "[3] [ EMPTY SLOT ]") {
		t.Errorf("Expected empty slot 3 to be formatted normally")
	}
}

func TestFormatCharacterSelectionMenuDynamicSlotsAndSaveDir(t *testing.T) {
	thm := NewTheme("pastel")
	thm.SaveDir = "/Users/dog/OneDrive/sneed_saves"

	slots := []save.SaveSlotPreview{
		{Slot: 1, Exists: true, Name: "HeroOne", Level: 10, TimePlayed: 1 * time.Hour, Silver: 500},
		{Slot: 2, Exists: true, Name: "HeroTwo", Level: 5, TimePlayed: 30 * time.Minute, Silver: 150},
		{Slot: 3, Exists: true, Name: "HeroThree", Level: 20, TimePlayed: 5 * time.Hour, Silver: 2000},
		{Slot: 4, Exists: true, Name: "HeroFour", Level: 1, TimePlayed: 5 * time.Minute, Silver: 10},
		{Slot: 5, Exists: false},
	}

	frame := thm.FormatCharacterSelectionMenu(slots, "v1.0.0", 100, "")

	// 1. Verify SaveDir hint is displayed (collapsed home path)
	expectedDisplay := save.CollapseHomePath(thm.SaveDir)
	if !strings.Contains(frame, expectedDisplay) {
		t.Errorf("Expected SaveDir in character selection menu header: %s", frame)
	}

	// 2. Verify all 5 slots are rendered (1-4 populated, 5 empty)
	if !strings.Contains(frame, "HeroOne") || !strings.Contains(frame, "HeroFour") {
		t.Errorf("Expected slots 1 and 4 in rendered output")
	}
	if !strings.Contains(frame, "[5] [ EMPTY SLOT ]") {
		t.Errorf("Expected slot 5 to be rendered as EMPTY SLOT")
	}

	// 3. Verify footer controls include [O] Dir
	if !strings.Contains(frame, "Dir") || !strings.Contains(frame, "Play") {
		t.Errorf("Expected Dir and Play options in footer controls")
	}

	// 4. Verify input prompt for setting path
	framePath := thm.FormatCharacterSelectionMenu(slots, "v1.0.0", 100, "", true, true)
	if !strings.Contains(framePath, "Path") {
		t.Errorf("Expected Path prompt when setting save directory: %s", framePath)
	}

	// 5. Verify input prompt for character name
	frameName := thm.FormatCharacterSelectionMenu(slots, "v1.0.0", 100, "", true, false)
	if !strings.Contains(frameName, "Name") {
		t.Errorf("Expected Name prompt when creating character: %s", frameName)
	}
}

func TestCharacterSelectionMenuCompletionRateAndAtmosphere(t *testing.T) {
	thm := NewTheme("pastel")

	slots := []save.SaveSlotPreview{
		{
			Slot:                 1,
			Exists:               true,
			Name:                 "Gandalf",
			Level:                50,
			TimePlayed:           10 * time.Hour,
			LastSaved:            time.Now().Add(-15 * time.Minute),
			CompletionPct:        42.5,
			CurrentZoneName:      "Sunken Dungeon",
			CurrentZoneLevel:     28,
			ZonesUnlocked:        4,
			ZonesTotal:           9,
			MaxHP:                1850,
			Hit:                  245,
			Interval:             2100 * time.Millisecond,
			CritChance:           0.32,
			CritDamage:           1.4,
			DoubleHit:            0.18,
			Lifesteal:            0.08,
			EquippedPetName:      "Trusty Mouse",
			EquippedPetLevel:     14,
			EquippedSorceryName:  "Fireball",
			EquippedSorceryIcon:  "🔥",
			EquippedSorceryLevel: 22,
			Iron:                 14200,
			Silver:               9999,
			Gold:                 420,
			Ticket:               12,
			BestiaryDiscovered:   18,
			BestiaryTotal:        34,
			BestiaryPct:          52.9,
			PetsUnlocked:         4,
			PetsTotal:            6,
			PetsPct:              66.7,
			SorceryPct:           32.0,
			SpellsUnlocked:       5,
			SpellsTotal:          8,
			AchievementsPct:      19.3,
			AchievementsMaxRanks: 1089,
			UpgradesPurchased:    537,
			UpgradesMax:          1188,
			UpgradesPct:          45.2,
			TotalEnemiesDefeated: 12400,
		},
		{
			Slot:                 2,
			Exists:               true,
			Name:                 "Frodo",
			Level:                15,
			TimePlayed:           2 * time.Hour,
			CompletionPct:        14.8,
			CurrentZoneName:      "Whispering Grasslands",
			CurrentZoneLevel:     9,
			ZonesUnlocked:        2,
			ZonesTotal:           9,
			MaxHP:                420,
			Hit:                  52,
			Interval:             3500 * time.Millisecond,
			Silver:               300,
			BestiaryDiscovered:   5,
			BestiaryTotal:        34,
			BestiaryPct:          14.7,
			PetsUnlocked:         1,
			PetsTotal:            6,
			PetsPct:              16.7,
			UpgradesMax:          1188,
			UpgradesPct:          12.0,
			AchievementsMaxRanks: 1089,
			AchievementsPct:      8.5,
			TotalEnemiesDefeated: 420,
		},
		{Slot: 3, Exists: false},
	}

	// 1. Standard width (84 columns): single slots card + stacked hovered Slot 1 Analysis card, NO Realm Intel
	frameStandard := thm.FormatCharacterSelectionMenu(slots, "v1.0.0", 84, "", 0)

	// Must NOT display Realm Intel & Features
	if strings.Contains(frameStandard, "Realm Intel & Features") {
		t.Errorf("Expected Realm Intel & Features to be removed, found in standard frame: %s", frameStandard)
	}

	// Must NOT display verbose "9999 Silver" in character select peek
	if strings.Contains(frameStandard, "9999 Silver") || strings.Contains(frameStandard, "300 Silver") {
		t.Errorf("Expected silver text to stay removed from character select peek, found in frame: %s", frameStandard)
	}

	// Must display Total Game Completion % and trophy icon
	if !strings.Contains(frameStandard, "42.5%") || !strings.Contains(frameStandard, "14.8%") {
		t.Errorf("Expected Total Game Completion percentages in character select: %s", frameStandard)
	}
	if !strings.Contains(frameStandard, "🏆") {
		t.Errorf("Expected trophy icon for completion rate: %s", frameStandard)
	}

	// Must display arrow focus cursor and hovered Character Details card
	if !strings.Contains(frameStandard, "►") {
		t.Errorf("Expected arrow focus cursor ► in character selection menu: %s", frameStandard)
	}
	if !strings.Contains(frameStandard, "🔍 Character Details") {
		t.Errorf("Expected hovered Character Details card in standard view: %s", frameStandard)
	}
	if !strings.Contains(frameStandard, "🎮 Save Slots") || strings.Contains(frameStandard, "Save Slots & Characters") {
		t.Errorf("Expected header '🎮 Save Slots' without '& Characters': %s", frameStandard)
	}
	if !strings.Contains(frameStandard, "Sunken Dungeon") || !strings.Contains(frameStandard, "Trusty Mouse") || !strings.Contains(frameStandard, "Fireball") {
		t.Errorf("Expected detailed hovered hero stats (zone/pet/spell) in Character Details card: %s", frameStandard)
	}
	if !strings.Contains(frameStandard, "Bestiary:") || !strings.Contains(frameStandard, "Upgrades:") {
		t.Errorf("Expected completion breakdown in Character Details card: %s", frameStandard)
	}
	if !strings.Contains(frameStandard, "↑/↓") || !strings.Contains(frameStandard, "Enter") {
		t.Errorf("Expected arrow and Enter navigation hints in footer: %s", frameStandard)
	}

	// 2. Widescreen (110 columns): side-by-side Save Slots + hovered Character Details (no Realm Intel)
	frameWideSlot1 := thm.FormatCharacterSelectionMenu(slots, "v1.0.0", 110, "", 0)
	if strings.Contains(frameWideSlot1, "Realm Intel & Features") {
		t.Errorf("Expected widescreen NOT to render Realm Intel & Features card: %s", frameWideSlot1)
	}
	if !strings.Contains(frameWideSlot1, "🎮 Save Slots") || strings.Contains(frameWideSlot1, "Save Slots & Characters") {
		t.Errorf("Expected Save Slots card header in widescreen: %s", frameWideSlot1)
	}
	if !strings.Contains(frameWideSlot1, "🔍 Character Details") || !strings.Contains(frameWideSlot1, "Sunken Dungeon") {
		t.Errorf("Expected Character Details card with zone info in widescreen: %s", frameWideSlot1)
	}

	// 3. Moving focus to Slot 2 updates the Character Details card to Frodo
	frameWideSlot2 := thm.FormatCharacterSelectionMenu(slots, "v1.0.0", 120, "", 1)
	if !strings.Contains(frameWideSlot2, "🔍 Character Details") || !strings.Contains(frameWideSlot2, "Whispering Grasslands") {
		t.Errorf("Expected focusing slot 2 to show Character Details for Frodo: %s", frameWideSlot2)
	}
	if strings.Contains(frameWideSlot2, "Sunken Dungeon") {
		t.Errorf("Did not expect Slot 1 zone in Slot 2 Character Details card: %s", frameWideSlot2)
	}

	// 4. Moving focus to empty Slot 3 shows empty slot creation details
	frameWideSlot3 := thm.FormatCharacterSelectionMenu(slots, "v1.0.0", 120, "", 2)
	if !strings.Contains(frameWideSlot3, "🔍 Character Details") || !strings.Contains(frameWideSlot3, "Empty Slot") || !strings.Contains(frameWideSlot3, "Enter") {
		t.Errorf("Expected focusing empty slot 3 to show Empty Slot creation details: %s", frameWideSlot3)
	}

	// 5. Focusing corrupt slot shows corruption analysis & reset hint
	corruptSlots := []save.SaveSlotPreview{
		{Slot: 1, Exists: true, IsCorrupt: true},
	}
	frameCorrupt := thm.FormatCharacterSelectionMenu(corruptSlots, "v1.0.0", 110, "", 0)
	if !strings.Contains(frameCorrupt, "Corrupt / Tampered") || !strings.Contains(frameCorrupt, "[D]") {
		t.Errorf("Expected corrupt slot analysis details and delete hint: %s", frameCorrupt)
	}
}

func TestCharacterSelectionMenuWidescreenSizingAndProgressBars(t *testing.T) {
	thm := NewTheme("pastel")

	slots := []save.SaveSlotPreview{
		{
			Slot:                 1,
			Exists:               true,
			Name:                 "sneed",
			Level:                15,
			TimePlayed:           11*time.Hour + 14*time.Minute,
			LastSaved:            time.Now().Add(-3 * time.Hour),
			CompletionPct:        19.4,
			CurrentZoneName:      "Dark Forest",
			CurrentZoneLevel:     12,
			ZonesUnlocked:        3,
			ZonesTotal:           9,
			MaxHP:                650,
			Hit:                  84,
			Interval:             2800 * time.Millisecond,
			CritChance:           0.15,
			CritDamage:           0.8,
			DoubleHit:            0.05,
			EquippedPetName:      "Trusty Mouse",
			EquippedPetLevel:     9,
			Iron:                 4200,
			Silver:               1300,
			Gold:                 25,
			Ticket:               4,
			BestiaryDiscovered:   8,
			BestiaryTotal:        34,
			BestiaryPct:          23.5,
			PetsUnlocked:         2,
			PetsTotal:            6,
			PetsPct:              33.3,
			SorceryPct:           10.0,
			AchievementsPct:      12.4,
			AchievementsMaxRanks: 1089,
			UpgradesMax:          1188,
			UpgradesPct:          18.0,
			TotalEnemiesDefeated: 1850,
		},
		{
			Slot:                 2,
			Exists:               true,
			Name:                 "Transcended Sneed",
			Level:                99,
			TimePlayed:           26 * time.Minute,
			LastSaved:            time.Now().Add(-2 * time.Minute),
			CompletionPct:        92.9,
			CurrentZoneName:      "Enigmatic Abysm",
			CurrentZoneLevel:     99,
			ZonesUnlocked:        10,
			ZonesTotal:           10,
			MaxHP:                98500,
			Hit:                  14200,
			Interval:             800 * time.Millisecond,
			CritChance:           0.85,
			CritDamage:           4.5,
			DoubleHit:            0.45,
			Lifesteal:            0.25,
			EquippedPetName:      "Chuck",
			EquippedPetLevel:     105,
			EquippedSorceryName:  "Solar Flare",
			EquippedSorceryIcon:  "🔥",
			EquippedSorceryLevel: 120,
			Iron:                 950000,
			Silver:               420000,
			Gold:                 180000,
			Ticket:               99,
			NightCrystal:         250000,
			BestiaryDiscovered:   34,
			BestiaryTotal:        34,
			BestiaryPct:          100.0,
			PetsUnlocked:         6,
			PetsTotal:            6,
			PetsPct:              100.0,
			SorceryPct:           100.0,
			AchievementsPct:      64.5,
			AchievementsMaxRanks: 1089,
			UpgradesMax:          1188,
			UpgradesPct:          100.0,
			TotalEnemiesDefeated: 250000,
			PrestigeUnlocked:     true,
			PrestigeUpgrades:     42,
			AbysmBestStreak:      312,
		},
		{Slot: 3, Exists: false},
	}

	widths := []int{80, 84, 100, 104, 110, 119, 130, 140, 150, 160}
	for _, w := range widths {
		for sel := 0; sel < len(slots); sel++ {
			frame := thm.FormatCharacterSelectionMenu(slots, "v1.0.0", w, "", sel)

			// Check that lines do not exceed terminal width
			for lineIdx, line := range strings.Split(frame, "\n") {
				vLen := renderer.VisibleLen(line)
				if vLen > w {
					t.Errorf("Width %d (sel %d): line %d exceeded terminal width: %d > %d: %q", w, sel, lineIdx, vLen, w, line)
				}
			}

			// Realm Intel & Features must never appear
			if strings.Contains(frame, "Realm Intel & Features") {
				t.Errorf("Width %d (sel %d): Realm Intel & Features should not appear", w, sel)
			}

			// Both 19.4% and 92.9% must be present without truncation at w >= 104
			if w >= 104 {
				if !strings.Contains(frame, "19.4%") || !strings.Contains(frame, "92.9%") {
					t.Errorf("Width %d (sel %d): expected completion percentages in slot rows", w, sel)
				}
			}

			// Ensure progress bar / trophy columns align vertically using visual columns
			if w >= 119 {
				var troCol1, troCol2 int = -1, -1
				for _, line := range strings.Split(frame, "\n") {
					plain := ansiPattern.ReplaceAllString(line, "")
					if strings.Contains(plain, "[1] sneed") && strings.Contains(plain, "🏆") {
						idx := strings.Index(plain, "🏆")
						troCol1 = renderer.VisibleLen(plain[:idx])
					}
					if strings.Contains(plain, "[2] Transcended Sneed") && strings.Contains(plain, "🏆") {
						idx := strings.Index(plain, "🏆")
						troCol2 = renderer.VisibleLen(plain[:idx])
					}
				}
				if troCol1 != -1 && troCol2 != -1 && troCol1 != troCol2 {
					t.Errorf("Width %d (sel %d): trophy column misaligned! Slot 1 at col %d, Slot 2 at col %d", w, sel, troCol1, troCol2)
				}
			}
		}
	}
}

func TestCharacterSelectionMenuHeightFitting(t *testing.T) {
	thm := NewTheme("pastel")
	thm.SaveDir = "/Users/dog/.local/share/sneedBot/saves"

	slots := []save.SaveSlotPreview{
		{
			Slot:                 1,
			Exists:               true,
			Name:                 "goobs",
			Level:                53,
			TimePlayed:           31*time.Hour + 50*time.Minute + 10*time.Second,
			LastSaved:            time.Now().Add(-15 * time.Minute),
			CompletionPct:        46.2,
			CurrentZoneName:      "Gladiator Arena",
			CurrentZoneLevel:     41,
			ZonesUnlocked:        6,
			ZonesTotal:           9,
			MaxHP:                14000,
			Hit:                  204,
			Interval:             3200 * time.Millisecond,
			CritChance:           0.45,
			CritDamage:           2.5,
			DoubleHit:            0.10,
			Lifesteal:            0.11,
			EquippedPetName:      "Rumble Rodent",
			EquippedPetLevel:     93,
			EquippedSorceryName:  "Combustion",
			EquippedSorceryIcon:  "🔥",
			EquippedSorceryLevel: 20,
			Iron:                 211000,
			Silver:               210000,
			Gold:                 670000,
			Ticket:               2,
			BestiaryDiscovered:   38,
			BestiaryTotal:        76,
			BestiaryPct:          50.0,
			PetsUnlocked:         3,
			PetsTotal:            6,
			PetsPct:              50.0,
			SorceryPct:           11.0,
			AchievementsPct:      70.0,
			AchievementsMaxRanks: 1089,
			UpgradesMax:          1188,
			UpgradesPct:          50.1,
			TotalEnemiesDefeated: 3900,
		},
		{Slot: 2, Exists: false},
		{Slot: 3, Exists: false},
	}

	sizes := []struct {
		w, h int
	}{
		{105, 26}, // Exact terminal dimensions from user screenshot
		{105, 24},
		{105, 20},
		{105, 18},
		{120, 30},
		{120, 38},
		{84, 26},
		{84, 22},
		{84, 18},
	}

	for _, sz := range sizes {
		for _, statusMsg := range []string{"", "Theme switched to Pastel!"} {
			frame := thm.FormatCharacterSelectionMenu(slots, "00d2cc9", sz.w, statusMsg, 0, sz.h)
			lines := strings.Split(frame, "\n")
			if len(lines) > sz.h {
				t.Errorf("Size %dx%d (status=%q): rendered %d lines, exceeding terminal height %d:\n%s",
					sz.w, sz.h, statusMsg, len(lines), sz.h, frame)
			}
			if !strings.Contains(frame, "└") || !strings.Contains(frame, "┘") {
				t.Errorf("Size %dx%d: expected intact bottom box border", sz.w, sz.h)
			}
			if !strings.Contains(frame, "Quit") || !strings.Contains(frame, "Enter") {
				t.Errorf("Size %dx%d: expected footer controls to remain visible", sz.w, sz.h)
			}
			for idx, l := range lines {
				if vLen := renderer.VisibleLen(l); vLen > sz.w {
					t.Errorf("Size %dx%d: line %d exceeded width %d (got %d): %q", sz.w, sz.h, idx, sz.w, vLen, l)
				}
			}
		}
	}
}

func TestFormatAchievementsMenu(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("AchieveTester")
	for range 60 {
		p.RecordEnemyDefeat("goblin_scout")
	}
	p.AddXP(500)
	p.AddGold(50)
	snap := p.Snapshot()

	// 1. Standard Height (24 lines): Paginated
	frame24Page0, totalPages24 := thm.FormatAchievementsMenu("v1.0.0", 80, 24, 0, "", snap)
	if !strings.Contains(frame24Page0, "Foe Slayer") {
		t.Errorf("Expected Foe Slayer on Page 0")
	}
	if !strings.Contains(frame24Page0, "Progress:") {
		t.Errorf("Expected Progress: bar on Page 0")
	}
	if totalPages24 < 2 {
		t.Errorf("Expected at least 2 pages on 24-height terminal, got %d", totalPages24)
	}
	if !strings.Contains(frame24Page0, "[N/P]") {
		t.Errorf("Expected [N/P] pagination control when totalPages > 1")
	}

	frame24Page1, _ := thm.FormatAchievementsMenu("v1.0.0", 80, 24, 1, "", snap)
	if !strings.Contains(frame24Page1, "Grand Devastator") && !strings.Contains(frame24Page1, "Iron Prospector") {
		t.Errorf("Expected subsequent achievements on Page 1")
	}

	// 2. Tall Height (65 lines): Fits all achievements on 1 page
	frame60, totalPages60 := thm.FormatAchievementsMenu("v1.0.0", 80, 65, 0, "", snap)
	if totalPages60 != 1 {
		t.Errorf("Expected 1 page on tall terminal, got %d", totalPages60)
	}
	for _, expected := range []string{"Foe Slayer", "Titan's Vigor", "Master Artisan", "Grand Devastator", "Iron Prospector", "Silver Merchant", "Midas Touch", "High Roller", "Arcane Spellweaver", "Grand Archmage", "Beastmaster"} {
		if !strings.Contains(frame60, expected) {
			t.Errorf("Tall achievements frame missing %q", expected)
		}
	}
	if strings.Contains(frame60, "[N/P]") {
		t.Errorf("Expected [N/P] to be omitted when totalPages == 1")
	}

	// 3. Wide Terminal (120 cols): Side-by-side blocks double capacity per page
	frameWide, totalPagesWide := thm.FormatAchievementsMenu("v1.0.0", 120, 30, 0, "", snap)
	if totalPagesWide >= totalPages24 {
		t.Errorf("Expected fewer pages in wide side-by-side mode (wide=%d vs narrow=%d)", totalPagesWide, totalPages24)
	}
	foundSideBySide := false
	for _, l := range strings.Split(frameWide, "\n") {
		if strings.Count(l, "Hero Lifetime Milestones") >= 2 {
			foundSideBySide = true
			break
		}
	}
	if !foundSideBySide {
		t.Errorf("Expected side-by-side dual Hero Lifetime Milestones headers in wide terminal:\n%s", frameWide)
	}
}

func TestArcaneSpellweaverProgressBarNonEmpty(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("SpellweaverVisualTester")
	// Cast 4 spells (req for lvl 1 is 5)
	p.RecordSpellCast("fireball")
	p.RecordSpellCast("toxic_spores")
	p.RecordSpellCast("water_surge")
	p.RecordSpellCast("fireball")
	snap := p.Snapshot()

	frame, _ := thm.FormatAchievementsMenu("v1.0.0", 80, 60, 0, "", snap)
	lines := strings.Split(frame, "\n")

	foundSpellweaverProgress := false
	for _, l := range lines {
		clean := ansiPattern.ReplaceAllString(l, "")
		if strings.Contains(clean, "4/5 spells") || strings.Contains(clean, "4 / 5 spells") {
			foundSpellweaverProgress = true
			if !strings.Contains(clean, "█") {
				t.Errorf("Expected filled progress blocks (█) for 4/5 spells, got empty bar: %s", clean)
			}
			// With 20 bar width, 4/5 (80.0%) should have ~16 filled blocks
			filledCount := strings.Count(clean, "█")
			if filledCount < 10 {
				t.Errorf("Expected at least 10 filled blocks for 4/5 spells, got %d in: %s", filledCount, clean)
			}
		}
	}
	if !foundSpellweaverProgress {
		t.Fatalf("Did not find Arcane Spellweaver 4/5 progress line in achievements menu:\n%s", frame)
	}
}

func TestFormatAchievementsMenuWrappingAndBoxBorders(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("FullAchiever")
	p.AddXP(202)
	p.AddGold(1)
	for range 26 {
		p.RecordEnemyDefeat("goblin_scout")
	}
	p.BuyUpgrade(player.UpgradeMaxHP)
	snap := p.Snapshot()

	for _, w := range []int{75, 80, 84, 88, 100} {
		frame, _ := thm.FormatAchievementsMenu("v1.0.0", w, 60, 0, "", snap)
		lines := strings.Split(frame, "\n")

		inBox := false
		for idx, line := range lines {
			if strings.Contains(line, "┌") && strings.Contains(line, "Hero Lifetime Milestones") {
				inBox = true
				continue
			}
			if inBox && strings.Contains(line, "└") {
				inBox = false
				continue
			}
			if inBox {
				// Strip ANSI to verify border structure
				cleanLine := ansiPattern.ReplaceAllString(line, "")
				cleanLineTrimmed := strings.TrimSpace(cleanLine)
				if !strings.HasPrefix(cleanLineTrimmed, "│") || !strings.HasSuffix(cleanLineTrimmed, "│") {
					t.Errorf("[Width %d Line %d] Box row missing enclosing borders:\n%q", w, idx, cleanLine)
				}
			}
		}

		cleanFrame := ansiPattern.ReplaceAllString(frame, "")
		for _, requiredWord := range []string{"constitution", "precision", "battle.", "foes", "XP"} {
			if !strings.Contains(cleanFrame, requiredWord) {
				t.Errorf("[Width %d] Expected achievement word %q not to be truncated: %s", w, requiredWord, cleanFrame)
			}
		}
	}
}

func TestStatsTabBarActiveBold(t *testing.T) {
	thm := NewTheme("pastel")
	tabBar := thm.formatLifetimeStatsTabBar(3, 80)

	// Tab 3 Achievements must have bold SGR code
	if !strings.Contains(tabBar, "[ Achievements (Active) ]") {
		t.Errorf("Expected active tab 3 in tab bar")
	}

	// Verify that LavenderBold has bold attribute while Lavender does not
	if !thm.LavenderBold.Equals(thm.Lavender.Add(color.Bold)) {
		t.Errorf("LavenderBold should be Lavender with Bold attribute")
	}
}

func TestFormatPlayerAttributesMenu(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("AttrMaster")
	p.AddXP(1000)
	p.AddIron(500)
	p.BuyUpgrade(player.UpgradeMaxHP)
	p.BuyUpgrade(player.UpgradeHit)
	p.BuyUpgrade(player.UpgradeHitChance)
	p.BuyUpgrade(player.UpgradeSpeed)
	p.BuyUpgrade(player.UpgradeCritChance)
	p.BuyUpgrade(player.UpgradeDoubleHit)
	for range 30 {
		p.RecordEnemyDefeat("goblin_scout")
	}
	snap := p.Snapshot()

	// 1. Tall terminal (60 lines): Shows all sections on single page
	frameTall, totalPages := thm.FormatPlayerAttributesMenu("v1.0.0", 80, 60, 0, "", snap)
	if totalPages != 1 {
		t.Errorf("Expected 1 page on tall terminal, got %d", totalPages)
	}
	sections := []string{
		"OFFENSIVE COMBAT ATTRIBUTES",
		"DEFENSE & SUSTAIN ATTRIBUTES",
		"ACTIVE COMPANION DETAILS",
		"WORLD & ECONOMY MULTIPLIERS",
		"Attack Damage",
		"Maximum Health",
		"Zone Mastery",
		"Resource Drops",
	}
	for _, sec := range sections {
		if !strings.Contains(frameTall, sec) {
			t.Errorf("Attributes menu missing section or attribute: %q", sec)
		}
	}

	// 2. Compact height (24 lines): Paginated into 2 pages
	frameP0, totalPages24 := thm.FormatPlayerAttributesMenu("v1.0.0", 80, 24, 0, "", snap)
	if totalPages24 != 2 {
		t.Errorf("Expected 2 pages on 24-height terminal, got %d", totalPages24)
	}
	if !strings.Contains(frameP0, "OFFENSIVE COMBAT ATTRIBUTES") {
		t.Errorf("Expected Offense on Page 0")
	}
	if !strings.Contains(frameP0, "[N/P]") {
		t.Errorf("Expected [N/P] pagination control on Page 0")
	}

	frameP1, _ := thm.FormatPlayerAttributesMenu("v1.0.0", 80, 24, 1, "", snap)
	if !strings.Contains(frameP1, "WORLD & ECONOMY MULTIPLIERS") {
		t.Errorf("Expected World Multipliers on Page 1")
	}

	// 3. Short height terminal (20 lines): Paginated into 4 pages
	frame20, totalPages20 := thm.FormatPlayerAttributesMenu("v1.0.0", 80, 20, 0, "", snap)
	if totalPages20 != 4 {
		t.Errorf("Expected 4 pages on 20-height terminal, got %d", totalPages20)
	}

	// 4. Wide terminal (120 cols, 35 lines): Shows side-by-side dual cards on single page
	frameWide, totalPagesWide := thm.FormatPlayerAttributesMenu("v1.0.0", 120, 35, 0, "", snap)
	if totalPagesWide != 1 {
		t.Errorf("Expected 1 page on wide terminal with side-by-side cards, got %d", totalPagesWide)
	}
	if !strings.Contains(frameWide, "Combat Attributes (Offense & Defense)") || !strings.Contains(frameWide, "Companion & World Multipliers") {
		t.Errorf("Expected side-by-side dual attribute cards in wide terminal:\n%s", frameWide)
	}
	lines20 := len(strings.Split(strings.TrimRight(frame20, "\r\n"), "\n"))
	if lines20 > 20 {
		t.Errorf("PlayerAttributesMenu on 20-height terminal exceeded 20 lines (%d)", lines20)
	}
}

func TestPlayerAttributesBreakdownWrappingNoLeftPush(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("BreakdownTester")
	// Buy upgrades so breakdowns are long and detailed
	p.AddXP(5000)
	p.AddIron(5000)
	p.BuyUpgrade(player.UpgradeCritChance)
	p.BuyUpgrade(player.UpgradeCritDamage)
	p.BuyUpgrade(player.UpgradeDoubleHit)
	p.BuyUpgrade(player.UpgradeHitChance)
	snap := p.Snapshot()

	widths := []int{80, 70, 60}
	for _, w := range widths {
		frame, _ := thm.FormatPlayerAttributesMenu("v1.0.0", w, 40, 0, "", snap)
		lines := strings.Split(frame, "\n")
		for lineIdx, line := range lines {
			clean := ansiPattern.ReplaceAllString(line, "")
			// If this line is part of a box border row containing "│"
			trimmed := strings.TrimSpace(clean)
			if strings.HasPrefix(trimmed, "│") && strings.HasSuffix(trimmed, "│") {
				// Trim the outer box vertical bars safely with UTF-8 rune trimming
				inner := strings.TrimPrefix(trimmed, "│")
				inner = strings.TrimSuffix(inner, "│")

				// Verify no content touches the left vertical border directly
				if len(inner) > 0 && inner[0] != ' ' {
					t.Errorf("[Width %d] Line %d touches left box border: %q", w, lineIdx, line)
				}
				// Verify that any line mentioning "Breakdown" has at least 4 leading spaces of padding
				if strings.Contains(inner, "Breakdown:") {
					leadingSpaces := len(inner) - len(strings.TrimLeft(inner, " "))
					if leadingSpaces < 4 {
						t.Errorf("[Width %d] Breakdown line %d has insufficient left indent (%d < 4): %q", w, lineIdx, leadingSpaces, line)
					}
				}
			}
		}
	}
}

func TestBestiaryPaginationStandardHeight(t *testing.T) {
	thm := NewTheme("pastel")
	eCache, err := enemy.LoadFromFS(resources.Seeds, "seeds/enemy.json")
	if err != nil {
		t.Fatalf("Failed to load enemy seeds: %v", err)
	}

	p := player.NewPlayer("MidgameHunter")
	p.AddXP(5000)
	p.RecordEnemyDefeat("boss_meadow_colossus") // Unlocks Grasslands
	snap := p.Snapshot()

	// In standard laptop terminal height (~40-48 lines), 15+ enemies must paginate cleanly
	frame44, totalPages44 := thm.FormatBestiaryMenu("v1.0.0", 80, 44, 0, "", snap, eCache)
	if totalPages44 <= 1 {
		t.Errorf("Expected multiple pages on 44-height terminal for level 5 bestiary, got %d", totalPages44)
	}
	if !strings.Contains(frame44, "[N/P]") {
		t.Errorf("Expected [N/P] pagination control on 44-height bestiary frame")
	}

	// Bottom frame border and controls footer must be present
	lines := strings.Split(frame44, "\n")
	hasBottomBorder := false
	hasFooterControls := false
	for _, l := range lines {
		clean := ansiPattern.ReplaceAllString(l, "")
		if strings.Contains(clean, "└─") && strings.Contains(clean, "─┘") {
			hasBottomBorder = true
		}
		if strings.Contains(clean, "Tabs [Tab]") && strings.Contains(clean, "Quit [qa]") {
			hasFooterControls = true
		}
	}
	if !hasBottomBorder {
		t.Errorf("44-height bestiary frame missing bottom box border")
	}
	if !hasFooterControls {
		t.Errorf("44-height bestiary frame missing footer controls")
	}
}

func TestLifetimeStatsTabBarWidthsAndHighlight(t *testing.T) {
	thm := NewTheme("pastel")

	for tab := 1; tab <= 4; tab++ {
		bar := thm.formatLifetimeStatsTabBar(tab, 80)
		if !strings.Contains(bar, "(Active)") {
			t.Errorf("Expected active badge in tab bar for tab %d", tab)
		}
		if !strings.Contains(bar, "Attributes") {
			t.Errorf("Expected Attributes in tab bar for tab %d", tab)
		}
		if !strings.Contains(bar, "Player Records") {
			t.Errorf("Expected Player Records in tab bar for tab %d", tab)
		}
		if !strings.Contains(bar, "Achievements") {
			t.Errorf("Expected Achievements in tab bar for tab %d", tab)
		}
		if !strings.Contains(bar, "Bestiary") {
			t.Errorf("Expected Bestiary in tab bar for tab %d", tab)
		}
		if strings.Contains(bar, "[1]") || strings.Contains(bar, "[2]") || strings.Contains(bar, "[3]") || strings.Contains(bar, "[4]") {
			t.Errorf("Expected no numeric prefixes in tab bar for tab %d, got: %s", tab, bar)
		}
	}

	// Compact width (< 55 cols): two lines
	narrowBar := thm.formatLifetimeStatsTabBar(1, 50)
	if !strings.Contains(narrowBar, "\n") {
		t.Errorf("Expected compact tab bar to wrap onto multiple lines")
	}
}

func TestBuildBestiaryEntriesZoneAndRarityOrder(t *testing.T) {
	eCache, err := enemy.LoadFromFS(resources.Seeds, "seeds/enemy.json")
	if err != nil {
		t.Fatalf("Failed to load enemy seeds: %v", err)
	}

	// Unlock all zones and prestige
	p := player.CreateMaxedTestHero("BestiaryOrderHero")
	snap := p.Snapshot()

	entries, _, _ := BuildBestiaryEntries(snap, eCache)
	if len(entries) == 0 {
		t.Fatalf("Expected non-empty bestiary entries")
	}

	// Verify zones appear in progression order and within each zone entries are ordered by rarity ascending (Common -> Mythic)
	var prevZone zone.ID
	var prevRarityRank int
	for i, entry := range entries {
		rank := bestiaryRarityRank(entry.Rarity)
		if i > 0 {
			if entry.ZoneID < prevZone {
				t.Errorf("Entry %d (%s in %s) has ZoneID %d < previous ZoneID %d", i, entry.EnemyName, entry.ZoneName, entry.ZoneID, prevZone)
			}
			if entry.ZoneID == prevZone && rank < prevRarityRank {
				t.Errorf("Entry %d (%s, %v) in zone %s appeared after higher rarity rank %d", i, entry.EnemyName, entry.Rarity, entry.ZoneName, prevRarityRank)
			}
		}
		prevZone = entry.ZoneID
		prevRarityRank = rank
	}
}

func TestZoneMenuCleanFooter(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("Explorer")
	snap := p.Snapshot()
	zones := zone.GetAvailableZones(snap.Meta.EnemyDefeats)

	frame := thm.FormatZoneMenu("v1.0.0", 80, "", snap, zones)
	if !strings.Contains(frame, "World Zones") {
		t.Errorf("Expected World Zones in Zone menu header")
	}
	if !strings.Contains(frame, "Back") || !strings.Contains(frame, "Quit") {
		t.Errorf("Expected Back and Quit navigation keys in Zone menu controls: %s", frame)
	}
	if strings.Contains(frame, "Bestiary") || strings.Contains(frame, "Themes") || strings.Contains(frame, "Config") {
		t.Errorf("Zone menu should not display cross-nav to isolated menus: %s", frame)
	}
}

func TestPlayerRecordsLastSavedDate(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("SavedHero")
	enemies, err := enemy.LoadFromFS(resources.Seeds, "seeds/enemy.json")
	if err != nil {
		t.Fatalf("Failed to load enemy seeds: %v", err)
	}

	// 1. Before save: displays session in progress
	snap := p.Snapshot()
	frame0, _ := thm.FormatPlayerStatsMenu("v1.0.0", 80, 24, 0, "", snap, enemies)
	if !strings.Contains(frame0, "Last Saved") || !strings.Contains(frame0, "Session in progress") {
		t.Errorf("Expected initial player records to show Last Saved: Session in progress: %s", frame0)
	}

	// 2. Set saved timestamp
	t0 := time.Date(2026, 10, 19, 15, 30, 45, 0, time.UTC)
	p.SetLastSaved(t0)
	snap2 := p.Snapshot()
	frame1, _ := thm.FormatPlayerStatsMenu("v1.0.0", 80, 24, 0, "", snap2, enemies)
	if !strings.Contains(frame1, "Last Saved") || !strings.Contains(frame1, "2026-10-19 15:30:45") {
		t.Errorf("Expected player records to show formatted date 2026-10-19 15:30:45: %s", frame1)
	}
}

func TestFormatConfigMenu(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("ConfigHero")
	snap := p.Snapshot()
	filters := p.LogFilters()

	// Tab 1: Themes
	tab1 := thm.FormatConfigMenu("v1.0.0", 80, 1, "", "pastel", filters, snap)
	if !strings.Contains(tab1, "Game Configuration") {
		t.Errorf("ConfigMenu Tab 1 missing title")
	}
	if !strings.Contains(tab1, "Color Themes (Active)") {
		t.Errorf("ConfigMenu Tab 1 missing active theme tab indicator")
	}
	if !strings.Contains(tab1, "Log Filters") {
		t.Errorf("ConfigMenu Tab 1 missing Log Filters tab")
	}
	if !strings.Contains(tab1, "Sample Preview") {
		t.Errorf("ConfigMenu Tab 1 missing live theme preview")
	}
	if !strings.Contains(tab1, "Tokyo Night") || !strings.Contains(tab1, "Catppuccin") ||
		!strings.Contains(tab1, "Gruvbox") || !strings.Contains(tab1, "Gotham") ||
		!strings.Contains(tab1, "Panda") || !strings.Contains(tab1, "Grayscale") {
		t.Errorf("ConfigMenu Tab 1 missing theme list options")
	}

	// Tab 2: Log Filters
	tab2 := thm.FormatConfigMenu("v1.0.0", 80, 2, "", "pastel", filters, snap)
	if !strings.Contains(tab2, "Game Configuration") {
		t.Errorf("ConfigMenu Tab 2 missing title")
	}
	if !strings.Contains(tab2, "Log Filters (Active)") {
		t.Errorf("ConfigMenu Tab 2 missing active filters tab indicator")
	}
	if !strings.Contains(tab2, "Autosave Logs") || !strings.Contains(tab2, "Enemy Attack Logs") ||
		!strings.Contains(tab2, "Companion Pet Logs") || !strings.Contains(tab2, "Player Attack Logs") ||
		!strings.Contains(tab2, "Rewards & Drops") || !strings.Contains(tab2, "Resource Gain Logs") ||
		!strings.Contains(tab2, "System & Recovery") || !strings.Contains(tab2, "Enemy Encounter Logs") {
		t.Errorf("ConfigMenu Tab 2 missing filter categories")
	}
	// By default, Autosave is OFF, while combat streams are ON
	if !strings.Contains(tab2, "[ OFF ]") || !strings.Contains(tab2, "[ ON  ]") {
		t.Errorf("ConfigMenu Tab 2 missing ON/OFF badges")
	}
	if !strings.Contains(tab2, "Reset All Filters") {
		t.Errorf("ConfigMenu Tab 2 missing reset option")
	}
}

func TestStatsMenuIsolatedNavigation(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("PetTester")
	snap := p.Snapshot()
	enemies, err := enemy.LoadFromFS(resources.Seeds, "seeds/enemy.json")
	if err != nil {
		t.Fatalf("Failed to load enemy seeds: %v", err)
	}

	// Test Bestiary Menu
	bestiary, _ := thm.FormatBestiaryMenu("v1.0.0", 80, 24, 0, "", snap, enemies)
	if !strings.Contains(bestiary, "Back") || !strings.Contains(bestiary, "Tabs") {
		t.Errorf("FormatBestiaryMenu missing 'Back' or 'Tabs' in footer controls: %s", bestiary)
	}

	// Test Player Records Menu
	records, _ := thm.FormatPlayerStatsMenu("v1.0.0", 80, 24, 0, "", snap, enemies)
	if !strings.Contains(records, "Back") || !strings.Contains(records, "Tabs") {
		t.Errorf("FormatPlayerStatsMenu missing 'Back' or 'Tabs' in footer controls: %s", records)
	}

	// Test Achievements Menu
	achievements, _ := thm.FormatAchievementsMenu("v1.0.0", 80, 24, 0, "", snap)
	if !strings.Contains(achievements, "Back") || !strings.Contains(achievements, "Tabs") {
		t.Errorf("FormatAchievementsMenu missing 'Back' or 'Tabs' in footer controls: %s", achievements)
	}

	// Test Player Attributes Menu
	attributes, _ := thm.FormatPlayerAttributesMenu("v1.0.0", 80, 24, 0, "", snap)
	if !strings.Contains(attributes, "Back") || !strings.Contains(attributes, "Tabs") {
		t.Errorf("FormatPlayerAttributesMenu missing 'Back' or 'Tabs' in footer controls: %s", attributes)
	}
}

func TestExtendedThemesPalette(t *testing.T) {
	newThemes := []struct {
		id          string
		displayName string
		aliases     []string
	}{
		{"gruvbox", "Gruvbox", []string{"gruv", "Gruvbox"}},
		{"gotham", "Gotham", []string{"Gotham"}},
		{"panda", "Panda", []string{"pandasyntax", "Panda"}},
		{"grayscale", "Grayscale", []string{"monochrome", "mono", "grey", "gray", "Grayscale"}},
	}

	for _, th := range newThemes {
		// Test constructor
		instance := NewTheme(th.id)
		if instance.Name != th.id {
			t.Errorf("NewTheme(%q).Name = %q, want %q", th.id, instance.Name, th.id)
		}

		// Test display name
		if disp := ThemeDisplayName(th.id); disp != th.displayName {
			t.Errorf("ThemeDisplayName(%q) = %q, want %q", th.id, disp, th.displayName)
		}

		// Test description
		if desc := ThemeDescription(th.id); desc == "" {
			t.Errorf("ThemeDescription(%q) must not be empty", th.id)
		}

		// Test swatch
		if swatch := ThemeSwatch(th.id); swatch == "" {
			t.Errorf("ThemeSwatch(%q) must not be empty", th.id)
		}

		// Test normalization aliases
		for _, alias := range th.aliases {
			if norm := NormalizeThemeName(alias); norm != th.id {
				t.Errorf("NormalizeThemeName(%q) = %q, want %q", alias, norm, th.id)
			}
		}
	}

	// Test height-aware compact mode in FormatConfigThemeTab
	snap := player.Snapshot{}
	thm := NewTheme("pastel")

	// Standard height (40): includes descriptions
	tallFrame := thm.FormatConfigThemeTab("v1.0.0", 80, "", "gruvbox", snap, 40)
	if !strings.Contains(tallFrame, "Warm retro groove") {
		t.Errorf("Tall frame missing theme description")
	}

	// Compact height (24): omits descriptions to fit small screens
	compactFrame := thm.FormatConfigThemeTab("v1.0.0", 80, "", "gruvbox", snap, 24)
	if strings.Contains(compactFrame, "Warm retro groove") {
		t.Errorf("Compact frame should omit descriptions to fit smaller heights")
	}
	if !strings.Contains(compactFrame, "Gruvbox") || !strings.Contains(compactFrame, "Gotham") {
		t.Errorf("Compact frame missing theme names")
	}
}

func TestThemeAuditRegistryAndCaching(t *testing.T) {
	themes := AvailableThemes()
	expectedThemes := []string{
		"pastel", "neon", "catppuccin", "tokyonight",
		"gruvbox", "gotham", "panda", "grayscale",
	}

	if len(themes) != len(expectedThemes) {
		t.Fatalf("AvailableThemes() returned %d themes, want %d", len(themes), len(expectedThemes))
	}

	for i, expected := range expectedThemes {
		if themes[i] != expected {
			t.Errorf("AvailableThemes()[%d] = %q, want %q", i, themes[i], expected)
		}
	}

	// Verify RGB type and methods
	rgb := RGB{10, 20, 30}
	if rgb.R() != 10 || rgb.G() != 20 || rgb.B() != 30 {
		t.Errorf("RGB getters failed: got (%d, %d, %d)", rgb.R(), rgb.G(), rgb.B())
	}
	if rgb.Color() == nil || rgb.Bold() == nil {
		t.Errorf("RGB.Color() or RGB.Bold() returned nil")
	}

	// Verify all themes, non-nil colors, and semantic additions
	for _, name := range themes {
		thm := NewTheme(name)
		if thm == nil {
			t.Fatalf("NewTheme(%q) returned nil", name)
		}

		// Semantic currencies
		if thm.Iron == nil || thm.IronBold == nil {
			t.Errorf("Theme %q missing Iron / IronBold", name)
		}
		if thm.Ticket == nil || thm.TicketBold == nil {
			t.Errorf("Theme %q missing Ticket / TicketBold", name)
		}
		if thm.Silver == nil || thm.SilverBold == nil {
			t.Errorf("Theme %q missing Silver / SilverBold", name)
		}
		if thm.Gold == nil || thm.GoldBold == nil {
			t.Errorf("Theme %q missing Gold / GoldBold", name)
		}

		// Semantic aliases and casing
		if thm.Gray == nil || thm.GrayBold == nil {
			t.Errorf("Theme %q missing Gray / GrayBold alias", name)
		}
		if thm.Gray != thm.Grey || thm.GrayBold != thm.GreyBold {
			t.Errorf("Theme %q Gray/GrayBold does not match Grey/GreyBold", name)
		}
		if thm.Lifesteal == nil || thm.LifestealBold == nil {
			t.Errorf("Theme %q missing Lifesteal / LifestealBold", name)
		}
		if thm.Lifesteal != thm.LifeSteal || thm.LifestealBold != thm.LifeStealBold {
			t.Errorf("Theme %q Lifesteal does not match LifeSteal", name)
		}
		if thm.AutoHealer == nil || thm.AutoHealerBold == nil {
			t.Errorf("Theme %q missing AutoHealer / AutoHealerBold", name)
		}
		if thm.AutoHealer != thm.Heal || thm.AutoHealerBold != thm.HealBold {
			t.Errorf("Theme %q AutoHealer does not match Heal", name)
		}
		if thm.Victory == nil || thm.VictoryBold == nil {
			t.Errorf("Theme %q missing Victory / VictoryBold", name)
		}

		// Swatch and descriptions
		swatch := ThemeSwatch(name)
		if swatch == "" {
			t.Errorf("ThemeSwatch(%q) is empty", name)
		}
		if ThemeDisplayName(name) == "" {
			t.Errorf("ThemeDisplayName(%q) is empty", name)
		}
		if ThemeDescription(name) == "" {
			t.Errorf("ThemeDescription(%q) is empty", name)
		}
	}

	// Verify shallow copy isolation for mutable fields
	t1 := NewTheme("pastel")
	t2 := NewTheme("pastel")
	t1.InputBuffer = "test_input"
	if t2.InputBuffer != "" {
		t.Errorf("Mutating t1.InputBuffer affected t2: got %q", t2.InputBuffer)
	}

	// Verify NextTheme cyclic ordering
	for i := 0; i < len(themes); i++ {
		current := themes[i]
		expectedNext := themes[(i+1)%len(themes)]
		actualNext := NextTheme(current)
		if actualNext != expectedNext {
			t.Errorf("NextTheme(%q) = %q, want %q", current, actualNext, expectedNext)
		}
	}

	// Verify NextTheme on unknown defaults to the theme following "pastel" (i.e. themes[1])
	if NextTheme("unknown-theme") != themes[1] {
		t.Errorf("NextTheme(unknown) = %q, want %q", NextTheme("unknown-theme"), themes[1])
	}

	// Verify Palette.Gray() method
	if PastelPalette.Gray() != PastelPalette.Grey {
		t.Errorf("PastelPalette.Gray() does not equal PastelPalette.Grey")
	}
}

func BenchmarkNewTheme(b *testing.B) {
	themes := AvailableThemes()
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = NewTheme(themes[i%len(themes)])
	}
}

func BenchmarkThemeSwatch(b *testing.B) {
	themes := AvailableThemes()
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = ThemeSwatch(themes[i%len(themes)])
	}
}

func BenchmarkFormatDelim(b *testing.B) {
	thm := NewTheme("pastel")
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = thm.formatDelim(80)
	}
}

func BenchmarkFormatModularLogViewer(b *testing.B) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("BenchPlayer")
	snap := p.Snapshot()
	logs := []string{
		"[Combat] Player struck Goblin for 12 dmg",
		"[Combat] Goblin struck Player for 3 dmg",
		"[Victory] Goblin defeated! +15 XP",
	}
	sess := player.SessionStats{}
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = thm.FormatModularLogViewer("v1.0.0", 80, 35, logs, snap, nil, sess)
	}
}

func TestFrameBlock(t *testing.T) {
	thm := NewTheme("pastel")
	title := "Test Frame"
	lines := []string{"Line 1", "Line 2 is somewhat longer and might get truncated if width is small"}
	width := 30
	height := 4

	framed := thm.FrameBlock(title, lines, width, height)
	if len(framed) != height {
		t.Fatalf("FrameBlock height = %d, want %d", len(framed), height)
	}

	// Verify border widths
	for idx, l := range framed {
		vLen := renderer.VisibleLen(l)
		if vLen != width {
			t.Errorf("Frame line %d VisibleLen = %d, want %d", idx, vLen, width)
		}
	}

	// Check header contains title
	if !strings.Contains(framed[0], title) {
		t.Errorf("Header border does not contain title: %s", framed[0])
	}

	// Test framing with emoji headers and multi-emoji combat content lines across various widths
	testCases := []struct {
		name   string
		title  string
		lines  []string
		width  int
		height int
	}{
		{
			name:  "Combat logs with attack, miss, and victory",
			title: "📜 Live Combat Logs",
			lines: []string{
				"[10:14:15] 🗡️ Hero sneeded Bird for 10 dmg (Bird HP: 0/14)",
				"[10:14:15] 👾 💨 Hero missed Bird",
				"🏆 VICTORY: Bird Defeated!",
			},
			width:  77,
			height: 5,
		},
		{
			name:  "Closest achievements with emojis",
			title: "🏆 Closest Achievements",
			lines: []string{
				"⚔️ Foe Slayer [████░░░░] 50% L2",
				"❤️ Titan's Vi [██░░░░░░] 25% L1",
				"🔨 Master Art [░░░░░░░░] 0% L1",
			},
			width:  37,
			height: 5,
		},
		{
			name:  "Session overview with loot emojis",
			title: "🕒 Session Overview",
			lines: []string{
				"02m 36s  •  Slain: 2  •  Falls: 1",
				"Loot: ⛏️9  🪙0  👑0  🎟️0",
				"XP: +11 • Pet: Trusty Mouse",
			},
			width:  38,
			height: 5,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			block := thm.FrameBlock(tc.title, tc.lines, tc.width, tc.height)
			if len(block) != tc.height {
				t.Fatalf("FrameBlock height = %d, want %d", len(block), tc.height)
			}
			for lineIdx, line := range block {
				vLen := renderer.VisibleLen(line)
				if vLen != tc.width {
					t.Errorf("line %d visible length = %d, want %d (content: %s)", lineIdx, vLen, tc.width, line)
				}
			}
		})
	}

	// Test side-by-side row composition alignment
	wA := (77 - 2) / 2
	wB := 77 - 2 - wA
	cardA := thm.FrameBlock("🏆 Closest Achievements", testCases[1].lines, wA, 5)
	cardB := thm.FrameBlock("🕒 Session Overview", testCases[2].lines, wB, 5)
	for i := 0; i < 5; i++ {
		row := cardA[i] + "  " + cardB[i]
		if vLen := renderer.VisibleLen(row); vLen != 77 {
			t.Errorf("Side-by-side row %d visible length = %d, want 77", i, vLen)
		}
	}
}

func TestRenderBarsBlock(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("Hero")
	snap := p.Snapshot()
	snap.HP = 50
	snap.MaxHP = 100

	// 1. With active enemy
	enemySnap := &enemy.Snapshot{
		Name:      "Spotted Rat",
		CurrentHP: 20,
		MaxHP:     30,
	}
	barsWithEnemy := thm.RenderBarsBlock(40, snap, enemySnap)
	if len(barsWithEnemy) != 3 {
		t.Fatalf("RenderBarsBlock returned %d lines, want 3", len(barsWithEnemy))
	}
	if !strings.Contains(barsWithEnemy[0], "HP:") {
		t.Errorf("Line 0 missing HP gauge: %s", barsWithEnemy[0])
	}
	if !strings.Contains(barsWithEnemy[1], "XP:") {
		t.Errorf("Line 1 missing XP gauge: %s", barsWithEnemy[1])
	}
	if !strings.Contains(barsWithEnemy[1], "XP: [") {
		t.Errorf("Line 1 expected clean 'XP: [' without extra spaces, got: %s", barsWithEnemy[1])
	}
	if strings.Contains(barsWithEnemy[1], "XP:  ") {
		t.Errorf("Line 1 has unwanted extra spacing after XP:, got: %s", barsWithEnemy[1])
	}
	if !strings.Contains(barsWithEnemy[2], "Spotted Rat") || !strings.Contains(barsWithEnemy[2], "20/30") {
		t.Errorf("Line 2 missing enemy details: %s", barsWithEnemy[2])
	}

	// 2. Long enemy name at typical half-screen width (46 cols) - must fit percentage without cut off
	longEnemies := []string{"Truffle Rooter", "Bristleback Urchin", "Thunderhoof Stallion", "Grand Champion Ignis"}
	for _, name := range longEnemies {
		eSnap := &enemy.Snapshot{
			Name:      name,
			CurrentHP: 193,
			MaxHP:     220,
		}
		lines := thm.RenderBarsBlock(46, snap, eSnap)
		if len(lines) != 3 {
			t.Fatalf("Expected 3 lines, got %d", len(lines))
		}
		for lineIdx, line := range lines {
			if vLen := renderer.VisibleLen(line); vLen > 46 {
				t.Errorf("[%s Line %d] Exceeds inner width 46 (%d > 46): %s", name, lineIdx, vLen, line)
			}
		}
		// Percentage must be intact on Line 2 (Foe)
		if !strings.Contains(lines[2], "(87%)") {
			t.Errorf("[%s] Expected percentage (87%%) intact on Foe line, got: %s", name, lines[2])
		}
	}

	// 3. Without active enemy (nil or dead)
	barsNoEnemy := thm.RenderBarsBlock(40, snap, nil)
	if !strings.Contains(barsNoEnemy[2], "Awaiting next encounter") {
		t.Errorf("Line 2 expected awaiting enemy message, got: %s", barsNoEnemy[2])
	}
}

func TestRenderLocationBlock(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("Hero")
	snap := p.Snapshot()

	// Initial state (0 defeats): Prospering Grounds has 9 enemies -> 0/9 0%
	lines := thm.RenderLocationBlock(40, snap)
	if len(lines) != 3 {
		t.Fatalf("RenderLocationBlock returned %d lines, want 3", len(lines))
	}
	if !strings.Contains(lines[0], "Zone:") {
		t.Errorf("Line 0 missing Zone: %s", lines[0])
	}
	if strings.Contains(lines[0], "Req. Lvl") || strings.Contains(lines[0], "Lvl 1)") {
		t.Errorf("Line 0 should not contain required level indicator: %s", lines[0])
	}
	if !strings.Contains(lines[0], "0/9 0%") {
		t.Errorf("Line 0 expected discovered enemies indicator '0/9 0%%', got: %s", lines[0])
	}
	if !strings.Contains(lines[1], "Mastery:") {
		t.Errorf("Line 1 missing Mastery: %s", lines[1])
	}
	if !strings.Contains(lines[2], "Prog:") {
		t.Errorf("Line 2 missing Prog gauge: %s", lines[2])
	}

	// Partial discoveries: defeat 4 enemies in Prospering Grounds -> 4/9 44%
	p.RecordEnemyDefeat("piglet")
	p.RecordEnemyDefeat("bird")
	p.RecordEnemyDefeat("snake")
	p.RecordEnemyDefeat("fox")
	snapPartial := p.Snapshot()
	linesPartial := thm.RenderLocationBlock(40, snapPartial)
	if !strings.Contains(linesPartial[0], "4/9 44%") {
		t.Errorf("Line 0 expected '4/9 44%%', got: %s", linesPartial[0])
	}

	// Test narrow width (< 34)
	linesNarrow := thm.RenderLocationBlock(30, snapPartial)
	if !strings.Contains(linesNarrow[0], "4/9") {
		t.Errorf("Narrow line 0 expected '4/9', got: %s", linesNarrow[0])
	}

	// Full discovery: all 9 enemies defeated -> 9/9 100%
	p.RecordEnemyDefeat("hedgehog")
	p.RecordEnemyDefeat("briar_boar")
	p.RecordEnemyDefeat("golden_stag")
	p.RecordEnemyDefeat("treasure_rat_prospering_grounds")
	p.RecordEnemyDefeat("boss_meadow_colossus")
	snapFull := p.Snapshot()
	linesFull := thm.RenderLocationBlock(40, snapFull)
	if !strings.Contains(linesFull[0], "9/9 100%") {
		t.Errorf("Full line 0 expected '9/9 100%%', got: %s", linesFull[0])
	}

	// Boss Pity Danger indicator thresholds (Green < 100, Yellow 100-199, Red >= 200)
	checkDanger := func(pity int64, wantIcon string) {
		t.Helper()
		s := p.Snapshot()
		zp := s.GetZoneProgress(s.CurrentZone)
		zp.BossPityCount = pity
		s.ZoneProgress[s.CurrentZone] = zp
		for _, w := range []int{30, 35, 40, 56} {
			out := thm.RenderLocationBlock(w, s)
			if len(out) != 3 {
				t.Fatalf("Width %d: expected 3 lines, got %d", w, len(out))
			}
			if !strings.Contains(out[2], wantIcon) {
				t.Errorf("Width %d (pity=%d): expected %s in line 2, got: %q", w, pity, wantIcon, out[2])
			}
			if strings.Contains(out[2], "/250") {
				t.Errorf("Width %d (pity=%d): did not expect numerical '/250' in line 2, got: %q", w, pity, out[2])
			}
			if vis := renderer.VisibleLen(out[2]); vis > w {
				t.Errorf("Width %d (pity=%d): line 2 visible length %d exceeds %d: %q", w, pity, vis, w, out[2])
			}
		}
	}
	checkDanger(25, "🟢")
	checkDanger(140, "🟡")
	checkDanger(220, "🔴")
	checkDanger(250, "🔴")
}

func TestRenderAchievementsBlock(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("Hero")
	snap := p.Snapshot()

	lines := thm.RenderAchievementsBlock(40, snap)
	if len(lines) != 3 {
		t.Fatalf("RenderAchievementsBlock returned %d lines, want 3", len(lines))
	}
	// At start, achievements are present and in-progress
	hasContent := false
	for _, l := range lines {
		if strings.Contains(l, "%") || strings.Contains(l, "Lvl") {
			hasContent = true
			break
		}
	}
	if !hasContent {
		t.Errorf("Expected achievement progress lines, got: %v", lines)
	}

	// Test alignment and full names on typical half-screen width (46 cols)
	renderer.SetEmojiProfile(2, 1, 2)
	snapSpecific := p.Snapshot()
	snapSpecific.Achievements = []player.AchievementStatus{
		{Achievement: player.AllAchievements[2], CurrentLevel: 20, ProgressPct: 0.96}, // Master Artisan (🔨)
		{Achievement: player.AllAchievements[1], CurrentLevel: 11, ProgressPct: 0.94}, // Titan's Vigor (❤️)
		{Achievement: player.AllAchievements[3], CurrentLevel: 21, ProgressPct: 0.93}, // Grand Devastator (💥)
	}
	lines46 := thm.RenderAchievementsBlock(46, snapSpecific)
	if len(lines46) != 3 {
		t.Fatalf("Expected 3 lines, got %d", len(lines46))
	}

	// Verify no cut-off strings like "Master Arti" or "Titan's Vig"
	if !strings.Contains(lines46[0], "Master Artisan") {
		t.Errorf("Line 0 expected full 'Master Artisan', got: %s", lines46[0])
	}
	if !strings.Contains(lines46[1], "Titan's Vigor") {
		t.Errorf("Line 1 expected full 'Titan's Vigor', got: %s", lines46[1])
	}
	if !strings.Contains(lines46[2], "Grand Devastator") {
		t.Errorf("Line 2 expected full 'Grand Devastator', got: %s", lines46[2])
	}

	// Verify ❤️ has a space after it and does NOT touch the name
	if strings.Contains(lines46[1], "❤️Titan") {
		t.Errorf("Line 1 heart icon is touching name without proper spacing: %s", lines46[1])
	}

	// Verify bracket '[' visual alignment across lines
	col0 := renderer.VisibleLen(lines46[0][:strings.Index(lines46[0], "[")])
	col1 := renderer.VisibleLen(lines46[1][:strings.Index(lines46[1], "[")])
	col2 := renderer.VisibleLen(lines46[2][:strings.Index(lines46[2], "[")])
	if col0 != col1 || col1 != col2 {
		t.Errorf("Brackets '[' not visually aligned: line0 at col %d, line1 at col %d, line2 at col %d", col0, col1, col2)
	}

	// Verify line lengths do not overflow 46
	for i, l := range lines46 {
		if vLen := renderer.VisibleLen(l); vLen > 46 {
			t.Errorf("Line %d exceeds 46 columns (%d > 46): %s", i, vLen, l)
		}
	}

	// Max out all achievements on snapshot to test maxed message
	snapMax := p.Snapshot()
	snapMax.Achievements = nil
	for _, ach := range player.AllAchievements {
		snapMax.Achievements = append(snapMax.Achievements, player.AchievementStatus{
			Achievement:  ach,
			CurrentLevel: ach.MaxLevel,
			ProgressPct:  1.0,
		})
	}
	maxLines := thm.RenderAchievementsBlock(40, snapMax)
	if !strings.Contains(maxLines[0], "All Achievements Maxed") {
		t.Errorf("Expected 'All Achievements Maxed', got: %s", maxLines[0])
	}
}

func TestRenderSessionBlock(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("Hero")
	snap := p.Snapshot()

	sess := player.SessionStats{
		StartTime:     time.Now().Add(-150 * time.Second),
		EnemyDefeats:  12,
		PlayerDefeats: 1,
		IronGained:    45,
		SilverGained:  10,
		GoldGained:    2,
		TicketsGained: 5,
		XPGained:      250.0,
	}

	lines := thm.RenderSessionBlock(40, snap, sess)
	if len(lines) != 3 {
		t.Fatalf("RenderSessionBlock returned %d lines, want 3", len(lines))
	}
	if !strings.Contains(lines[0], "Slain: 12") || !strings.Contains(lines[0], "Falls: 1") {
		t.Errorf("Line 0 missing slay/fall counts: %s", lines[0])
	}
	if !strings.Contains(lines[1], "45") || !strings.Contains(lines[1], "🪙 10") || !strings.Contains(lines[1], "5") {
		t.Errorf("Line 1 missing loot counters: %s", lines[1])
	}
	if !strings.Contains(lines[2], "+250") {
		t.Errorf("Line 2 missing XP Gained: %s", lines[2])
	}
	if !strings.Contains(lines[2], "Pet: Trusty Mouse") {
		t.Errorf("Line 2 missing Pet Name 'Trusty Mouse': %s", lines[2])
	}
	if strings.Contains(lines[2], "trusty_mouse") {
		t.Errorf("Line 2 should not contain pet ID 'trusty_mouse': %s", lines[2])
	}

	// Test with explicit pet snapshot attached
	snapWithPet := snap
	snapWithPet.Pet = &pet.Snapshot{
		ID:   "treasure_rat_pup",
		Name: "Treasure Rat Pup",
	}
	linesPet := thm.RenderSessionBlock(40, snapWithPet, sess)
	if !strings.Contains(linesPet[2], "Pet: Treasure Rat Pup") {
		t.Errorf("Line 2 missing Pet Name 'Treasure Rat Pup': %s", linesPet[2])
	}

	// Test with no equipped pet
	snapNoPet := snap
	snapNoPet.EquippedPet = ""
	snapNoPet.Pet = nil
	linesNoPet := thm.RenderSessionBlock(40, snapNoPet, sess)
	if strings.Contains(linesNoPet[2], "Pet:") {
		t.Errorf("Line 2 should not show Pet when unequipped: %s", linesNoPet[2])
	}
}

func TestRenderLogsBlock(t *testing.T) {
	thm := NewTheme("pastel")

	// Empty logs
	emptyLogs := thm.RenderLogsBlock(50, 6, nil)
	foundHint := false
	for _, l := range emptyLogs {
		if strings.Contains(l, "Waiting for combat events") {
			foundHint = true
			break
		}
	}
	if !foundHint {
		t.Errorf("RenderLogsBlock with nil logs did not display waiting hint")
	}

	// Populated logs
	logs := []string{"[Combat] Player struck foe for 10 dmg", "[Combat] Enemy defeated!"}
	popLogs := thm.RenderLogsBlock(50, 6, logs)
	foundDefeated := false
	for _, l := range popLogs {
		if strings.Contains(l, "Enemy defeated!") {
			foundDefeated = true
			break
		}
	}
	if !foundDefeated {
		t.Errorf("RenderLogsBlock did not display populated log text")
	}
}

func TestFormatModularLogViewerWideAndNarrow(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("Hero")
	snap := p.Snapshot()
	logs := []string{
		"[Combat] Player struck Rat for 12 dmg",
		"[Loot] Gained 5 Iron",
	}
	sess := player.SessionStats{
		StartTime:    time.Now().Add(-60 * time.Second),
		EnemyDefeats: 3,
	}

	// 1. Wide terminal: >= 78 columns
	wideWidth := 80
	wideHeight := 35
	wideOut := thm.FormatModularLogViewer("v1.0.0", wideWidth, wideHeight, logs, snap, nil, sess)
	if !strings.Contains(wideOut, "Live Combat Logs") {
		t.Errorf("Wide log viewer missing Live Combat Logs block")
	}
	if !strings.Contains(wideOut, "Vitality & Combat") {
		t.Errorf("Wide log viewer missing Vitality block")
	}
	if !strings.Contains(wideOut, "Current Location") {
		t.Errorf("Wide log viewer missing Location block")
	}
	// Verify that lines do not exceed terminal width
	for _, line := range strings.Split(wideOut, "\n") {
		vLen := renderer.VisibleLen(line)
		if vLen > wideWidth {
			t.Errorf("Wide log viewer line exceeds width %d (got %d): %s", wideWidth, vLen, line)
		}
	}

	// 2. Narrow terminal: < 78 columns (e.g. 70)
	narrowWidth := 70
	narrowHeight := 35
	narrowOut := thm.FormatModularLogViewer("v1.0.0", narrowWidth, narrowHeight, logs, snap, nil, sess)
	if !strings.Contains(narrowOut, "Live Combat Logs") {
		t.Errorf("Narrow log viewer missing Live Combat Logs block")
	}
	for _, line := range strings.Split(narrowOut, "\n") {
		vLen := renderer.VisibleLen(line)
		if vLen > narrowWidth {
			t.Errorf("Narrow log viewer line exceeds width %d (got %d): %s", narrowWidth, vLen, line)
		}
	}

	// 3. Stacked Layout Mode even when wide
	pStacked := player.NewPlayer("StackedHero")
	cfg := pStacked.LogViewerConfig()
	cfg.LayoutMode = "stacked"
	pStacked.SetLogViewerConfig(cfg)
	snapStacked := pStacked.Snapshot()

	stackedOut := thm.FormatModularLogViewer("v1.0.0", wideWidth, wideHeight, logs, snapStacked, nil, sess)
	if !strings.Contains(stackedOut, "Live Combat Logs") {
		t.Errorf("Stacked log viewer missing Live Combat Logs block")
	}
	for _, line := range strings.Split(stackedOut, "\n") {
		vLen := renderer.VisibleLen(line)
		if vLen > wideWidth {
			t.Errorf("Stacked log viewer line exceeds width %d (got %d): %s", wideWidth, vLen, line)
		}
	}

	// 4. Short terminal height constraint (e.g. 24 lines)
	shortOut := thm.FormatModularLogViewer("v1.0.0", 80, 24, logs, snap, nil, sess)
	if len(shortOut) == 0 {
		t.Errorf("Short terminal height log viewer returned empty string")
	}

	// 5. Disabled block (disable BlockSession)
	pDisabled := player.NewPlayer("DisabledHero")
	cfgDis := pDisabled.LogViewerConfig()
	cfgDis.Enabled[player.BlockSession] = false
	pDisabled.SetLogViewerConfig(cfgDis)
	snapDis := pDisabled.Snapshot()

	disOut := thm.FormatModularLogViewer("v1.0.0", 80, 35, logs, snapDis, nil, sess)
	if strings.Contains(disOut, "Session Overview") {
		t.Errorf("Log viewer rendered Session Overview block even though it was disabled")
	}
}

func TestFormatConfigBlocksTab(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("ConfigHero")
	snap := p.Snapshot()

	// Tab 3 rendered directly
	tab3 := thm.FormatConfigBlocksTab("v1.0.0", 80, "Layout updated", snap, 2, 35)

	if !strings.Contains(tab3, "Game Configuration") {
		t.Errorf("Tab 3 missing Game Configuration header")
	}
	if !strings.Contains(tab3, "Layout Blocks (Active)") {
		t.Errorf("Tab 3 missing active tab indicator for Layout Blocks")
	}
	if !strings.Contains(tab3, "Layout Mode:") {
		t.Errorf("Tab 3 missing Layout Mode line")
	}
	if !strings.Contains(tab3, "Auto: Side-by-Side if wide") {
		t.Errorf("Tab 3 default layout mode not showing Auto")
	}
	if !strings.Contains(tab3, "Vitality & Combat Bars") || !strings.Contains(tab3, "Location & Zone Mastery") ||
		!strings.Contains(tab3, "Live Combat Logs") || !strings.Contains(tab3, "Closest Achievements") ||
		!strings.Contains(tab3, "Current Session Overview") {
		t.Errorf("Tab 3 missing one or more block names")
	}
	if !strings.Contains(tab3, "►") {
		t.Errorf("Tab 3 missing selection cursor ►")
	}
	if !strings.Contains(tab3, "[ ▲ Up ]") || !strings.Contains(tab3, "[ ▼ Down ]") {
		t.Errorf("Tab 3 missing Up/Down movement buttons")
	}
	if !strings.Contains(tab3, "Sample Stack Preview:") {
		t.Errorf("Tab 3 missing sample stack preview")
	}
	if !strings.Contains(tab3, "Layout updated") {
		t.Errorf("Tab 3 missing status message")
	}

	// Tab 3 rendered via FormatConfigMenu dispatch
	filters := p.LogFilters()
	menuTab3 := thm.FormatConfigMenu("v1.0.0", 80, 3, "", "pastel", filters, snap, 35, 1)
	if !strings.Contains(menuTab3, "Layout Blocks (Active)") {
		t.Errorf("FormatConfigMenu dispatch to tab 3 failed")
	}
	if !strings.Contains(menuTab3, "#1") || !strings.Contains(menuTab3, "#2") {
		t.Errorf("FormatConfigMenu tab 3 missing order badges")
	}

	// Tab 3 in Stacked layout mode
	pStacked := player.NewPlayer("StackedHero")
	cfg := pStacked.LogViewerConfig()
	cfg.LayoutMode = "stacked"
	pStacked.SetLogViewerConfig(cfg)
	snapStacked := pStacked.Snapshot()

	tab3Stacked := thm.FormatConfigBlocksTab("v1.0.0", 80, "", snapStacked, 0, 35)
	if !strings.Contains(tab3Stacked, "Stacked: 1 on top of 1") {
		t.Errorf("Tab 3 missing stacked layout badge when mode is stacked")
	}

	// Verify column alignment between 1-digit (#1..#9) and 2-digit (#10) items
	lines := strings.Split(tab3, "\n")
	var line9Idx, line10Idx int
	var line9Str, line10Str string
	for _, l := range lines {
		if strings.Contains(l, "#9") && strings.Contains(l, "[ ON  ]") {
			line9Str = l
		}
		if strings.Contains(l, "#10") && strings.Contains(l, "[ ON  ]") {
			line10Str = l
		}
	}
	if line9Str == "" || line10Str == "" {
		t.Fatalf("Failed to find lines #9 and #10 in tab3: %s", tab3)
	}
	line9Vis := renderer.VisibleLen(line9Str[:line9Idx])
	line10Vis := renderer.VisibleLen(line10Str[:line10Idx])
	if line9Vis != line10Vis {
		t.Errorf("Toggle badge [ ON  ] not aligned: #9 at visual column %d, #10 at visual column %d", line9Vis, line10Vis)
	}
}

func TestRenderResourcesBlock(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("ResourceHero")
	p.AddIron(250)
	p.AddSilver(15)
	p.AddGold(3)
	p.AddTicket(4)
	snap := p.Snapshot()

	resLines := thm.RenderResourcesBlock(35, snap)
	if len(resLines) != 3 {
		t.Fatalf("RenderResourcesBlock returned %d lines, want 3", len(resLines))
	}
	if !strings.Contains(resLines[0], "250 Iron") || !strings.Contains(resLines[0], "15 Silver") {
		t.Errorf("Line 0 missing Iron or Silver: %s", resLines[0])
	}
	if !strings.Contains(resLines[1], "3 Gold") || !strings.Contains(resLines[1], "4 Tickets") {
		t.Errorf("Line 1 missing Gold or Tickets: %s", resLines[1])
	}
	if !strings.Contains(resLines[2], "Lifetime") {
		t.Errorf("Line 2 missing Lifetime iron info: %s", resLines[2])
	}
}

func TestRenderClosestUpgradeBlock(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("UpgradeHero")
	snap := p.Snapshot()

	// Initial player has 0 iron, cannot afford 5 Iron upgrade
	upgLines := thm.RenderClosestUpgradeBlock(35, snap)
	if len(upgLines) != 3 {
		t.Fatalf("RenderClosestUpgradeBlock returned %d lines, want 3", len(upgLines))
	}
	if !strings.Contains(upgLines[0], "Next:") {
		t.Errorf("Line 0 missing Next upgrade header: %s", upgLines[0])
	}
	if !strings.Contains(upgLines[1], "Prog:") {
		t.Errorf("Line 1 missing progress bar: %s", upgLines[1])
	}
	if !strings.Contains(upgLines[2], "Cost:") {
		t.Errorf("Line 2 missing cost details: %s", upgLines[2])
	}

	// Give enough iron to afford upgrade -> should show READY TO BUY
	p.AddIron(50)
	snapReady := p.Snapshot()
	upgReady := thm.RenderClosestUpgradeBlock(35, snapReady)
	if !strings.Contains(upgReady[0], "READY") {
		t.Errorf("Expected READY indicator when player can afford upgrade, got: %s", upgReady[0])
	}
}

func TestFormatUpgradesMenuSelectionAndBoxStyle(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("BoxHero")
	p.AddIron(50)
	snap := p.Snapshot()

	// Selected index 1 (Hit Damage)
	menuStr := thm.FormatUpgradesMenu("v1.0.0", 80, "", snap, 1, 35)

	// Verify box styling
	if !strings.Contains(menuStr, "┌") || !strings.Contains(menuStr, "┐") ||
		!strings.Contains(menuStr, "└") || !strings.Contains(menuStr, "┘") {
		t.Errorf("FormatUpgradesMenu missing box drawing borders")
	}
	if !strings.Contains(menuStr, "🔨 Permanent Upgrades") {
		t.Errorf("FormatUpgradesMenu missing Permanent Upgrades box title")
	}
	if strings.Contains(menuStr, "Lucky Ticket Redemption") {
		t.Errorf("FormatUpgradesMenu should not contain Lucky Ticket Redemption box (moved to Casino tab)")
	}

	// Verify selection cursor
	if !strings.Contains(menuStr, "►") {
		t.Errorf("FormatUpgradesMenu missing selection cursor ►")
	}
	// Verify buy action button
	if !strings.Contains(menuStr, "[ Buy → ]") {
		t.Errorf("FormatUpgradesMenu missing [ Buy → ] button")
	}
	// Verify footer controls show Tabs [Tab] instead of [Tab [1-2]]
	if !strings.Contains(menuStr, "Tabs [Tab]") {
		t.Errorf("FormatUpgradesMenu expected 'Tabs [Tab]', got:\n%s", menuStr)
	}
	if strings.Contains(menuStr, "Tab [1-2]") {
		t.Errorf("FormatUpgradesMenu should not contain 'Tab [1-2]'")
	}

	// Wide layout test (>= 108 cols, side-by-side dual blocks)
	wideMenu := thm.FormatUpgradesMenu("v1.0.0", 120, "", snap, 0, 30)
	if !strings.Contains(wideMenu, "🔨 Core Attributes") || !strings.Contains(wideMenu, "⚡ Combat Masteries") {
		t.Errorf("Expected side-by-side dual upgrade blocks in wide terminal:\n%s", wideMenu)
	}
}

func TestFormatUpgradesMenuLongRequirementsNoCutoff(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("DoubleHitTester")
	// Set upgrades matching the user's screenshot
	for i := 0; i < 9; i++ {
		p.BuyUpgrade(player.UpgradeDoubleHit) // Level 9 -> Level 10 next (cost 238 Iron, 5 Silver)
	}
	p.AddIron(500)
	p.AddSilver(10)
	snap := p.Snapshot()

	// Test across challenging widths: 76, 80, 88, 105 (user screenshot width)
	for _, w := range []int{76, 80, 88, 105} {
		frame := thm.FormatUpgradesMenu("v1.0.0", w, "", snap, 8, 40)
		lines := strings.Split(frame, "\n")

		foundDoubleHitRow := false
		for lineIdx, line := range lines {
			visLen := renderer.VisibleLen(line)
			if visLen > w {
				t.Errorf("[Width %d] Line %d exceeds width limit (%d > %d): %q", w, lineIdx, visLen, w, line)
			}

			clean := ansiPattern.ReplaceAllString(line, "")
			if strings.Contains(clean, "Double Hit") {
				foundDoubleHitRow = true
				// Must not be truncated to "[ Bu" or "[ Buy"
				if !strings.Contains(clean, "[ Buy → ]") {
					t.Errorf("[Width %d] Double Hit row buy button was truncated: %q", w, clean)
				}
				// Must show silver cost
				if !strings.Contains(clean, "5") {
					t.Errorf("[Width %d] Double Hit row missing silver cost: %q", w, clean)
				}
			}
		}

		if !foundDoubleHitRow {
			t.Errorf("[Width %d] Missing Double Hit row in frame:\n%s", w, frame)
		}
	}

	// Test with endgame Tier 5 upgrade (exponential Iron + Silver + Gold, no Ticket)
	pEnd := player.NewPlayer("EndgameTester")
	pEnd.AddIron(20_000_000)
	pEnd.AddSilver(20_000_000)
	pEnd.AddGold(20_000_000)
	for i := 0; i < 98; i++ {
		if ok, msg := pEnd.BuyUpgrade(player.UpgradeHit); !ok {
			t.Fatalf("Failed to buy UpgradeHit to level %d: %s", i+1, msg)
		}
	}
	snapEnd := pEnd.Snapshot()

	for _, w := range []int{76, 80, 88, 105} {
		frame := thm.FormatUpgradesMenu("v1.0.0", w, "", snapEnd, 1, 40)
		lines := strings.Split(frame, "\n")

		foundHitRow := false
		for lineIdx, line := range lines {
			visLen := renderer.VisibleLen(line)
			if visLen > w {
				t.Errorf("[Tier 5 Width %d] Line %d exceeds width limit (%d > %d): %q", w, lineIdx, visLen, w, line)
			}

			clean := ansiPattern.ReplaceAllString(line, "")
			if strings.Contains(clean, "Hit Damage") {
				foundHitRow = true
				if !strings.Contains(clean, "[ Buy → ]") {
					t.Errorf("[Tier 5 Width %d] Hit Damage row buy button was truncated: %q", w, clean)
				}
			}
		}

		if !foundHitRow {
			t.Errorf("[Tier 5 Width %d] Missing Hit Damage row in frame:\n%s", w, frame)
		}
	}
}

func TestModularLogViewerNoBracketedStatsAndLevelInBars(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("LevelHero")
	snap := p.Snapshot()
	logs := []string{"[Combat] Encounter started"}
	sess := player.SessionStats{}

	out := thm.FormatModularLogViewer("v1.0.0", 80, 48, logs, snap, nil, sess)

	// 1. Bracketed stats line should NOT be at the top of modular log viewer
	if strings.Contains(out, "[HP 50/50]") || strings.Contains(out, "[⛏️ 0 Iron]") {
		t.Errorf("FormatModularLogViewer should not display bracketed stats at the top")
	}

	// 2. Level should be inside Vitality & Combat block
	if !strings.Contains(out, "Lvl 1 • HP:") {
		t.Errorf("FormatModularLogViewer missing Level in Vitality & Combat block: %s", out)
	}

	// 3. Resources and Closest Upgrade blocks should be rendered when enabled
	if !strings.Contains(out, "Total Resources") {
		t.Errorf("FormatModularLogViewer missing Total Resources block")
	}
	if !strings.Contains(out, "Closest Upgrade") {
		t.Errorf("FormatModularLogViewer missing Closest Upgrade block")
	}
}

func TestFormatModularLogViewerMacOSTerminalDimensions119x48(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("Sneederer")
	snap := p.Snapshot()
	logs := []string{
		"[Combat] 🗡️ sneederer hit Snake for 7 dmg",
		"[Victory] 🏆 VICTORY: Snake Defeated!",
		"[Combat] 👾 Hedgehog hit sneederer for 3 dmg",
	}
	sess := player.SessionStats{}

	dimensions := [][2]int{
		{119, 48}, // Exact user screenshot dimension
		{120, 48},
		{105, 59}, // macOS Terminal screenshot dimension
		{82, 40},  // Antigravity terminal screenshot dimension
		{100, 35},
		{80, 24},
		{140, 50},
		{77, 30}, // Narrow boundary
	}

	for _, dim := range dimensions {
		termW, termH := dim[0], dim[1]
		out := thm.FormatModularLogViewer("v1.0.0", termW, termH, logs, snap, nil, sess)

		lines := strings.Split(out, "\n")
		if len(lines) > termH {
			t.Errorf("[%dx%d] FormatModularLogViewer produced %d lines, exceeding terminal height %d", termW, termH, len(lines), termH)
		}

		for i, l := range lines {
			vis := renderer.VisibleLen(l)
			if vis > termW {
				t.Errorf("[%dx%d] Line %d exceeds terminal width %d (got %d): %q", termW, termH, i+1, termW, vis, l)
			}
		}

		if !strings.Contains(out, "Upgrades") || !strings.Contains(out, "Quit") {
			t.Errorf("[%dx%d] FormatModularLogViewer missing universal footer navigation", termW, termH)
		}
	}
}

func TestModularBlockAlignmentAcrossAllCards(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("Sneederer")
	p.AddIron(12345)
	p.AddSilver(678)
	p.AddGold(90)
	p.AddTicket(12)
	snap := p.Snapshot()

	sess := player.SessionStats{
		EnemyDefeats:   42,
		PlayerDefeats:  2,
		IronGained:     999,
		SilverGained:   50,
		GoldGained:     5,
		TicketsGained:  3,
		XPGained:       1500,
	}

	termWidths := []int{105, 82, 100, 120}

	for _, termW := range termWidths {
		wA := (termW - 2) / 2
		wB := termW - 2 - wA

		// Test row 1: Bars + Location
		bars := thm.RenderBarsBlock(wA-4, snap, nil)
		loc := thm.RenderLocationBlock(wB-4, snap)
		cardBars := thm.FrameBlock("📊 Vitality & Combat", bars, wA, 5)
		cardLoc := thm.FrameBlock("🧭 Current Location", loc, wB, 5)
		for i := 0; i < 5; i++ {
			row := cardBars[i] + "  " + cardLoc[i]
			if vLen := renderer.VisibleLen(row); vLen != termW {
				t.Errorf("[Width %d] Bars+Location row %d visible length = %d, want %d", termW, i, vLen, termW)
			}
		}

		// Test row 2: Achievements + Session
		ach := thm.RenderAchievementsBlock(wA-4, snap)
		sessLines := thm.RenderSessionBlock(wB-4, snap, sess)
		cardAch := thm.FrameBlock("🏆 Closest Achievements", ach, wA, 5)
		cardSess := thm.FrameBlock("🕒 Session Overview", sessLines, wB, 5)
		for i := 0; i < 5; i++ {
			row := cardAch[i] + "  " + cardSess[i]
			if vLen := renderer.VisibleLen(row); vLen != termW {
				t.Errorf("[Width %d] Ach+Session row %d visible length = %d, want %d", termW, i, vLen, termW)
			}
		}

		// Test row 3: Resources + Upgrades
		resLines := thm.RenderResourcesBlock(wA-4, snap)
		upgLines := thm.RenderClosestUpgradeBlock(wB-4, snap)
		cardRes := thm.FrameBlock("💰 Total Resources", resLines, wA, 5)
		cardUpg := thm.FrameBlock("⚡ Closest Upgrade", upgLines, wB, 5)
		for i := 0; i < 5; i++ {
			row := cardRes[i] + "  " + cardUpg[i]
			if vLen := renderer.VisibleLen(row); vLen != termW {
				t.Errorf("[Width %d] Res+Upgrade row %d visible length = %d, want %d", termW, i, vLen, termW)
			}
		}

		// Test row 4: Combat Stats + Equipped Sorcery
		combatStatsLines := thm.RenderCombatStatsBlock(wA-4, snap)
		sorcLines := thm.RenderSorceryBlock(wB-4, snap)
		cardCombatStats := thm.FrameBlock("⚔️ Combat Stats", combatStatsLines, wA, 5)
		cardSorcery := thm.FrameBlock("🔮 Equipped Sorcery", sorcLines, wB, 5)
		for i := 0; i < 5; i++ {
			row := cardCombatStats[i] + "  " + cardSorcery[i]
			if vLen := renderer.VisibleLen(row); vLen != termW {
				t.Errorf("[Width %d] CombatStats+Sorcery row %d visible length = %d, want %d", termW, i, vLen, termW)
			}
		}
	}
}

func TestVictoryMessageUniqueThemingAndResourceLogs(t *testing.T) {
	thm := NewTheme("pastel")

	// 1. Victory message unique theming
	vicEvt := &combat.CombatEvent{
		Type:    combat.EventVictory,
		Message: "Bird Defeated!",
	}
	vicFormatted := thm.FormatCombatEvent(vicEvt)

	// Must contain gold victory banner
	if !strings.Contains(vicFormatted, thm.VictoryBold.Sprint("VICTORY:")) || !strings.Contains(vicFormatted, "🏆") {
		t.Errorf("Victory message missing gold VICTORY: header or 🏆: %s", vicFormatted)
	}
	// Must highlight enemy name in MonsterBold
	if !strings.Contains(vicFormatted, thm.MonsterBold.Sprint("Bird")) {
		t.Errorf("Victory message missing highlighted MonsterBold name 'Bird': %s", vicFormatted)
	}
	if !strings.Contains(vicFormatted, thm.VictoryBold.Sprint("Defeated!")) {
		t.Errorf("Victory message missing VictoryBold 'Defeated!': %s", vicFormatted)
	}
	// VictoryBold must be distinct from PetBold (gold vs green)
	if thm.VictoryBold == thm.PetBold {
		t.Errorf("VictoryBold must be distinct from PetBold")
	}

	// 2. Pet attack uses PetBold (green)
	petEvt := &combat.CombatEvent{
		Type: combat.EventMiss,
		HitData: &combat.HitContext{
			IsPet:        true,
			AttackerName: "Trusty Mouse",
		},
	}
	petFormatted := thm.FormatCombatEvent(petEvt)
	if !strings.Contains(petFormatted, thm.PetBold.Sprint("Trusty Mouse")) {
		t.Errorf("Pet event should use PetBold color: %s", petFormatted)
	}

	// 3. Resource gain log event formatting
	lootEvt := &combat.CombatEvent{
		Type:    combat.EventResource,
		Message: "Loot: +15 XP  ⛏️ 5 Iron  🪙 1 Silver",
		ResourceData: &combat.ResourceContext{
			XP:     15.0,
			Iron:   5,
			Silver: 1,
		},
	}
	lootFormatted := thm.FormatCombatEvent(lootEvt)
	if !strings.Contains(lootFormatted, "💰 Loot:") {
		t.Errorf("Resource log missing '💰 Loot:': %s", lootFormatted)
	}
	if !strings.Contains(lootFormatted, "+15 XP") || !strings.Contains(lootFormatted, "5 Iron") || !strings.Contains(lootFormatted, "1 Silver") {
		t.Errorf("Resource log missing resource details: %s", lootFormatted)
	}

	// 4. System loot formatting
	sysLoot := game.LogEvent{
		Type:      game.LogSystem,
		SystemMsg: "Loot: Gained 100 Iron",
	}
	sysFormatted := thm.FormatLogEvent(sysLoot)
	if !strings.Contains(sysFormatted, "💰") {
		t.Errorf("System loot log missing 💰 prefix: %s", sysFormatted)
	}
}

func TestCombatLogEmojiSpacingAndAlignment(t *testing.T) {
	thm := NewTheme("pastel")

	// Set 1-cell VS-16 profile (macOS Terminal / POSIX)
	renderer.SetEmojiProfile(2, 1, 2)

	playerHit := &combat.CombatEvent{
		Type: combat.EventHit,
		HitData: &combat.HitContext{
			AttackerName: "sneed",
			TargetName:   "Dire Wolf",
			DamageDealt:  28,
			TargetHP:     82,
		},
	}
	enemyHit := &combat.CombatEvent{
		Type: combat.EventHit,
		HitData: &combat.HitContext{
			AttackerName: "Dire Wolf",
			TargetName:   "sneed",
			DamageDealt:  18,
			TargetHP:     207,
			IsEnemy:      true,
		},
	}
	petHit := &combat.CombatEvent{
		Type: combat.EventHit,
		HitData: &combat.HitContext{
			AttackerName: "Trusty Mouse",
			TargetName:   "Dire Wolf",
			DamageDealt:  5,
			TargetHP:     77,
			IsPet:        true,
		},
	}

	pStr := thm.FormatCombatEvent(playerHit)
	eStr := thm.FormatCombatEvent(enemyHit)
	petStr := thm.FormatCombatEvent(petHit)

	// 1. Verify sword icon does NOT touch the '[' bracket
	if strings.Contains(pStr, "🗡️[") {
		t.Errorf("Player attack has sword touching '[' bracket: %s", pStr)
	}

	// 2. Verify visual column of '[' is identical (3 cells) across player, enemy, and pet attacks
	colP := renderer.VisibleLen(pStr[:strings.Index(pStr, "[")])
	colE := renderer.VisibleLen(eStr[:strings.Index(eStr, "[")])
	colPet := renderer.VisibleLen(petStr[:strings.Index(petStr, "[")])
	if colP != colE || colE != colPet {
		t.Errorf("Brackets '[' not aligned across combat log types: player col %d, enemy col %d, pet col %d", colP, colE, colPet)
	}

	// 3. Double Hit badge does not touch text
	doubleHit := &combat.CombatEvent{
		Type: combat.EventHit,
		HitData: &combat.HitContext{
			AttackerName: "Dire Wolf",
			TargetName:   "sneed",
			DamageDealt:  4,
			TargetHP:     179,
			IsDoubleHit:  true,
			IsEnemy:      true,
		},
	}
	dStr := thm.FormatCombatEvent(doubleHit)
	if strings.Contains(dStr, "⚔️DOUBLE") {
		t.Errorf("Double hit badge touching 'DOUBLE': %s", dStr)
	}

	// 4. Resource loot items have proper spacing
	lootEvt := &combat.CombatEvent{
		Type: combat.EventResource,
		ResourceData: &combat.ResourceContext{
			XP:     19.0,
			Iron:   23,
			Ticket: 1,
			Gems:   player.Gems{Wind: 1},
		},
	}
	lStr := thm.FormatCombatEvent(lootEvt)
	if strings.Contains(lStr, "⛏️23") || strings.Contains(lStr, "🌪️1") || strings.Contains(lStr, "🎟️1") {
		t.Errorf("Loot line has icon touching numbers: %s", lStr)
	}

	// 5. Miss events have brackets and identical 3-column indentation before '['
	pMiss := &combat.CombatEvent{
		Type: combat.EventMiss,
		HitData: &combat.HitContext{
			AttackerName: "sneed",
			TargetName:   "Dire Wolf",
			IsMiss:       true,
		},
	}
	eMiss := &combat.CombatEvent{
		Type: combat.EventMiss,
		HitData: &combat.HitContext{
			AttackerName: "Dire Wolf",
			TargetName:   "sneed",
			IsMiss:       true,
			IsEnemy:      true,
		},
	}
	petMiss := &combat.CombatEvent{
		Type: combat.EventMiss,
		HitData: &combat.HitContext{
			AttackerName: "Trusty Mouse",
			TargetName:   "Dire Wolf",
			IsMiss:       true,
			IsPet:        true,
		},
	}
	pmStr := thm.FormatCombatEvent(pMiss)
	emStr := thm.FormatCombatEvent(eMiss)
	petmStr := thm.FormatCombatEvent(petMiss)

	if strings.Contains(pmStr, "🗡️[") {
		t.Errorf("Player miss has sword touching '[': %s", pmStr)
	}
	colPM := renderer.VisibleLen(pmStr[:strings.Index(pmStr, "[")])
	colEM := renderer.VisibleLen(emStr[:strings.Index(emStr, "[")])
	colPetM := renderer.VisibleLen(petmStr[:strings.Index(petmStr, "[")])
	if colPM != 3 || colEM != 3 || colPetM != 3 {
		t.Errorf("Miss brackets '[' not indented at col 3: player col %d, enemy col %d, pet col %d", colPM, colEM, colPetM)
	}
	if !strings.Contains(pmStr, "[sneed]") || !strings.Contains(pmStr, "💨 missed!") {
		t.Errorf("Player miss formatting unexpected: %s", pmStr)
	}
	if !strings.Contains(pmStr, thm.MissedHit.Sprint("💨 missed!")) {
		t.Errorf("Player miss should use MissedHit theme color: %s", pmStr)
	}
}

func TestBuildPlayerStatsCompletionRatesAndEqualWeighting(t *testing.T) {
	eCache, err := enemy.LoadFromFS(resources.Seeds, "seeds/enemy.json")
	if err != nil {
		t.Fatalf("Failed to load enemy seeds: %v", err)
	}
	petCache, err := pet.LoadFromFS(resources.Seeds, "seeds/pet.json")
	if err != nil {
		t.Fatalf("Failed to load pet seeds: %v", err)
	}

	thm := NewTheme("pastel")
	p := player.NewPlayer("CompletionHero")
	snap := p.Snapshot()

	// 1. Initial State:
	// - Bestiary: 0 / 42 (0.0%)
	// - Pets: Trusty Mouse unlocked at 0% -> 1 / 6 (16.7%)
	// - Achievements: 0 / 891 (0.0%)
	// - Upgrades: 0 / 891 (0.0%)
	// - Total Game Completion: (0 + 16.666 + 0 + 0) / 4 = 4.2%
	rows := BuildPlayerStats(snap, eCache, petCache)
	rowMap := make(map[string]string)
	for _, r := range rows {
		if r.Category == "Records" {
			rowMap[r.Label] = r.Value
		}
	}

	requiredLabels := []string{
		"Total Game Completion",
		"Bestiary Discovery Rate",
		"Pet Discovery Rate",
		"Achievement Completion Rate",
		"Upgrade Completion Rate",
	}
	for _, lbl := range requiredLabels {
		if _, ok := rowMap[lbl]; !ok {
			t.Errorf("Missing expected Records stat row: %q", lbl)
		}
	}
	if _, ok := rowMap["Permanent Upgrades Bought"]; ok {
		t.Errorf("Permanent Upgrades Bought should be removed from Records")
	}

	econMap := make(map[string]string)
	for _, r := range rows {
		if r.Category == "Economy" {
			econMap[r.Label] = r.Value
		}
	}
	if _, ok := econMap["Total Tickets Spent"]; !ok {
		t.Errorf("Economy should retain Total Tickets Spent")
	}
	if _, ok := econMap["Total Tickets Redeemed"]; ok {
		t.Errorf("Total Tickets Redeemed should be removed from Economy")
	}

	if !strings.Contains(rowMap["Total Game Completion"], "3.3%") {
		t.Errorf("Expected Total Game Completion ~3.3%% initially, got: %s", rowMap["Total Game Completion"])
	}
	if !strings.Contains(rowMap["Bestiary Discovery Rate"], "0 / 70 Unique Foes (0.0%)") {
		t.Errorf("Expected Bestiary Discovery Rate 0 / 70 (0.0%%), got: %s", rowMap["Bestiary Discovery Rate"])
	}
	if !strings.Contains(rowMap["Pet Discovery Rate"], "1 / 6 Pets (16.7%)") {
		t.Errorf("Expected Pet Discovery Rate 1 / 6 (16.7%%), got: %s", rowMap["Pet Discovery Rate"])
	}
	if !strings.Contains(rowMap["Sorcery Completion Rate"], "0 / 1188 Spell Levels (0.0%)") {
		t.Errorf("Expected Sorcery Completion Rate 0 / 1188 (0.0%%), got: %s", rowMap["Sorcery Completion Rate"])
	}
	if !strings.Contains(rowMap["Achievement Completion Rate"], "0 / 1089 Total Ranks (0.0%)") {
		t.Errorf("Expected Achievement Completion Rate 0 / 1089 (0.0%%), got: %s", rowMap["Achievement Completion Rate"])
	}
	if !strings.Contains(rowMap["Upgrade Completion Rate"], "0 / 1188 Upgrades (0.0%)") {
		t.Errorf("Expected Upgrade Completion Rate 0 / 1188 (0.0%%), got: %s", rowMap["Upgrade Completion Rate"])
	}

	// 2. Progression & Equal Weighting:
	// Give resources to buy upgrades
	p.AddIron(100000000)
	p.AddSilver(100000000)
	p.AddGold(100000000)
	p.AddTicket(100000)

	// 1st upgrade on MaxHP adds 1 upgrade level
	ok, msg := p.BuyUpgrade(player.UpgradeMaxHP)
	if !ok {
		t.Fatalf("BuyUpgrade failed: %s", msg)
	}
	snap1 := p.Snapshot()
	if snap1.Upgrades.TotalPurchased() != 1 {
		t.Errorf("Expected 1 upgrade purchased, got %d", snap1.Upgrades.TotalPurchased())
	}
	rows1 := BuildPlayerStats(snap1, eCache, petCache)
	for _, r := range rows1 {
		if r.Label == "Upgrade Completion Rate" {
			if !strings.Contains(r.Value, "1 / 1188 Upgrades (0.1%)") {
				t.Errorf("Expected 1 / 1188 Upgrades (0.1%%), got: %s", r.Value)
			}
		}
	}

	// Buy up to 99th upgrade on MaxHP
	for p.Snapshot().Upgrades.MaxHP < 99 {
		ok, msg := p.BuyUpgrade(player.UpgradeMaxHP)
		if !ok {
			t.Fatalf("BuyUpgrade MaxHP failed at lvl %d: %s", p.Snapshot().Upgrades.MaxHP, msg)
		}
	}
	snap99 := p.Snapshot()
	if snap99.Upgrades.MaxHP != 99 || snap99.Upgrades.TotalPurchased() != 99 {
		t.Errorf("Expected 99 upgrades purchased on MaxHP, got %d", snap99.Upgrades.TotalPurchased())
	}
	rows99 := BuildPlayerStats(snap99, eCache, petCache)
	for _, r := range rows99 {
		if r.Label == "Upgrade Completion Rate" {
			// 99 / 1188 = 8.3%
			if !strings.Contains(r.Value, "99 / 1188 Upgrades (8.3%)") {
				t.Errorf("Expected 99 / 1188 Upgrades (8.3%%), got: %s", r.Value)
			}
		}
	}

	// Defeat 15 unique enemies (15 / 70 = 21.4% Bestiary)
	// At >20% Bestiary, Friendly Bat also unlocks! (2 / 6 Pets = 33.3%)
	uniqueEnemies := []string{
		"goblin_scout", "forest_bandit", "sprout_treant", "skeleton_warrior",
		"cave_bat", "stone_golem", "dire_wolf", "arena_gladiator", "bird", "snake", "fox",
		"briar_boar", "golden_stag", "plains_stalker", "razorwing_harpy",
	}
	for _, id := range uniqueEnemies {
		p.RecordEnemyDefeat(id)
	}
	snapEnemies := p.Snapshot()
	rowsEnemies := BuildPlayerStats(snapEnemies, eCache, petCache)
	for _, r := range rowsEnemies {
		if r.Label == "Bestiary Discovery Rate" {
			if !strings.Contains(r.Value, "15 / 70 Unique Foes (21.4%)") {
				t.Errorf("Expected 15 / 70 Unique Foes (21.4%%), got: %s", r.Value)
			}
		}
		if r.Label == "Pet Discovery Rate" {
			if !strings.Contains(r.Value, "2 / 6 Pets (33.3%)") {
				t.Errorf("Expected 2 / 6 Pets (33.3%%) unlocked at 21.4%% bestiary, got: %s", r.Value)
			}
		}
	}

	// 3. Verify FormatPlayerStatsMenu rendering
	// Tall terminal (80 lines): contains all completion rates on single page and subheaders
	frameTall, _ := thm.FormatPlayerStatsMenu("v1.0.0", 80, 80, 0, "", snapEnemies, eCache, petCache)
	for _, lbl := range requiredLabels {
		if !strings.Contains(frameTall, lbl) {
			t.Errorf("Tall menu missing %q in frame", lbl)
		}
	}

	// Verify all category subheaders appear in the frame
	expectedSubheaders := []string{"Character", "Combat", "Sorcery", "Progression", "Records", "Economy"}
	for _, sh := range expectedSubheaders {
		if !strings.Contains(frameTall, sh) {
			t.Errorf("Tall menu missing subheader %q", sh)
		}
	}

	// Verify Active Zone Mastery fits cleanly on a single line on 80-col terminal (no two-line split)
	if strings.Contains(frameTall, "Active Zone Mastery:\n") {
		t.Errorf("Active Zone Mastery wrapped to two lines on 80-width terminal")
	}

	// 24-line terminal: Page 1 contains Sorcery rows, Page 3 contains Records rows
	frameP1, _ := thm.FormatPlayerStatsMenu("v1.0.0", 80, 24, 1, "", snapEnemies, eCache, petCache)
	if !strings.Contains(frameP1, "Verdant Growth") {
		t.Errorf("Page 1 of 24-line menu missing Sorcery rows: %s", frameP1)
	}
	frameP3, _ := thm.FormatPlayerStatsMenu("v1.0.0", 80, 24, 3, "", snapEnemies, eCache, petCache)
	if !strings.Contains(frameP3, "Total Game Completion") || !strings.Contains(frameP3, "Bestiary Discovery Rate") {
		t.Errorf("Page 3 of 24-line menu missing Records completion rows: %s", frameP3)
	}

	// 50-col narrow terminal: no line exceeds 50 columns
	frameNarrow, _ := thm.FormatPlayerStatsMenu("v1.0.0", 50, 40, 1, "", snapEnemies, eCache, petCache)
	for i, line := range strings.Split(frameNarrow, "\n") {
		w := renderer.VisibleLen(line)
		if w > 50 {
			t.Errorf("Line %d on 50-col terminal exceeds 50 cols (%d): %s", i, w, line)
		}
	}
}

func TestFormatPlayerStatsMenuWidescreen(t *testing.T) {
	thm := NewTheme("pastel")
	eCache, err := enemy.LoadFromFS(resources.Seeds, "seeds/enemy.json")
	if err != nil {
		t.Fatalf("Failed to load enemy seeds: %v", err)
	}
	petCache, err := pet.LoadFromFS(resources.Seeds, "seeds/pet.json")
	if err != nil {
		t.Fatalf("Failed to load pet seeds: %v", err)
	}
	p := player.NewPlayer("WideRecordsHero")
	snap := p.Snapshot()

	// 1. Maximized/Tall display (140x75): single page with side-by-side cards
	frameTall, totalPages := thm.FormatPlayerStatsMenu("v1.0.0", 140, 75, 0, "", snap, eCache, petCache)
	if totalPages != 1 {
		t.Errorf("Expected totalPages == 1 on wide display (140x75), got %d", totalPages)
	}
	cleanTall := ansiPattern.ReplaceAllString(frameTall, "")
	if !strings.Contains(cleanTall, "Character, Combat & Sorcery") {
		t.Errorf("Wide tall menu missing left card title 'Character, Combat & Sorcery'")
	}
	if !strings.Contains(cleanTall, "Progression, Records & Economy") {
		t.Errorf("Wide tall menu missing right card title 'Progression, Records & Economy'")
	}
	for i, line := range strings.Split(frameTall, "\n") {
		if w := renderer.VisibleLen(line); w > 140 {
			t.Errorf("Line %d on 140-col terminal exceeds 140 cols (%d): %s", i, w, line)
		}
	}

	// 2. Medium height display (120x32): 2 pages with side-by-side cards
	frameP0, pagesMedium := thm.FormatPlayerStatsMenu("v1.0.0", 120, 32, 0, "", snap, eCache, petCache)
	if pagesMedium != 2 {
		t.Errorf("Expected pagesMedium == 2 on 120x32 display, got %d", pagesMedium)
	}
	cleanP0 := ansiPattern.ReplaceAllString(frameP0, "")
	if !strings.Contains(cleanP0, "Character & Combat") || !strings.Contains(cleanP0, "Progression & Records") {
		t.Errorf("Page 1 of 120x32 display missing expected card headers: %s", cleanP0)
	}

	frameP1, _ := thm.FormatPlayerStatsMenu("v1.0.0", 120, 32, 1, "", snap, eCache, petCache)
	cleanP1 := ansiPattern.ReplaceAllString(frameP1, "")
	if !strings.Contains(cleanP1, "Sorcery Mastery") || !strings.Contains(cleanP1, "Resource Economy") {
		t.Errorf("Page 2 of 120x32 display missing expected card headers: %s", cleanP1)
	}

	// 3. Unconstrained height (120x0): single page
	_, pagesUnconstrained := thm.FormatPlayerStatsMenu("v1.0.0", 120, 0, 0, "", snap, eCache, petCache)
	if pagesUnconstrained != 1 {
		t.Errorf("Expected pagesUnconstrained == 1 on 120x0, got %d", pagesUnconstrained)
	}
}

func TestFormatUpgradesTabBar(t *testing.T) {
	thm := NewTheme("pastel")

	// Without prestige: 2 tabs (Upgrades > Sorcery)
	bar0 := thm.formatUpgradesTabBar(0, 100)
	if !strings.Contains(bar0, "[ Permanent Upgrades (Active) ]") || !strings.Contains(bar0, "[ Sorcery Spellbook ]") || strings.Contains(bar0, "Casino") || strings.Contains(bar0, "Smelter") {
		t.Errorf("TabBar tab 0 mismatch: %s", bar0)
	}

	bar1 := thm.formatUpgradesTabBar(1, 100)
	if !strings.Contains(bar1, "[ Permanent Upgrades ]") || !strings.Contains(bar1, "[ Sorcery Spellbook (Active) ]") {
		t.Errorf("TabBar tab 1 mismatch: %s", bar1)
	}

	// Very narrow width: short names (Upgrades, Sorcery)
	barNarrow := thm.formatUpgradesTabBar(1, 45)
	if !strings.Contains(barNarrow, "[ Upgrades ]") || !strings.Contains(barNarrow, "[ Sorcery (Active) ]") {
		t.Errorf("TabBar narrow mismatch: %s", barNarrow)
	}

	// Prestige tab bar on width 75 (3 tabs: Upgrades > Prestige > Sorcery, single line with short names)
	barPres75 := thm.formatUpgradesTabBar(1, 75, true)
	if !strings.Contains(barPres75, "[ Upgrades ]") || !strings.Contains(barPres75, "[ Prestige (Active) ]") || !strings.Contains(barPres75, "[ Sorcery ]") || strings.Contains(barPres75, "\n") {
		t.Errorf("TabBar prestige on 75 col should be single line with short names in order Upgrades > Prestige > Sorcery: %s", barPres75)
	}

	// Prestige tab bar on width 100 (full names)
	barPres100 := thm.formatUpgradesTabBar(1, 100, true)
	if !strings.Contains(barPres100, "[ Permanent Upgrades ]") || !strings.Contains(barPres100, "[ Abyssal Prestige (Active) ]") || !strings.Contains(barPres100, "[ Sorcery Spellbook ]") {
		t.Errorf("TabBar prestige on 100 col should use full names: %s", barPres100)
	}
}

func TestFormatSmelterMenu(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("Blacksmith")
	p.AddIron(10132)
	p.AddSilver(250)
	p.AddGold(5)
	snap := p.Snapshot()

	testWidths := []int{100, 80, 75, 65}
	for _, w := range testWidths {
		frame := thm.FormatSmelterMenu("v1.0.0", w, "", snap, 3, 35)

		// 1. Check title & treasury
		if !strings.Contains(frame, "The Smelter & Material Exchange") {
			t.Errorf("[Width %d] Expected Smelter title in frame", w)
		}
		if !strings.Contains(frame, "Available Currencies") {
			t.Errorf("[Width %d] Expected treasury card", w)
		}

		// 2. Check Silver and Gold crucibles
		if !strings.Contains(frame, "Silver Crucible") {
			t.Errorf("[Width %d] Expected Silver Crucible section", w)
		}
		if !strings.Contains(frame, "Gold Crucible") {
			t.Errorf("[Width %d] Expected Gold Crucible section", w)
		}

		// 3. Check recipes
		recipes := []string{
			"Smelt 1 Silver",
			"Smelt 10 Silver",
			"Smelt 100 Silver",
			"Smelt Max Silver",
			"Smelt 1 Gold",
			"Smelt 10 Gold",
			"Smelt Max Gold",
		}
		for _, r := range recipes {
			if !strings.Contains(frame, r) {
				t.Errorf("[Width %d] Expected recipe %q in frame", w, r)
			}
		}

		// 4. Check selection cursor on option 3 (Smelt Max Silver)
		if !strings.Contains(frame, "►") {
			t.Errorf("[Width %d] Expected cursor ► on selected recipe", w)
		}

		// 5. Ensure no line overflows width
		for lineNum, l := range strings.Split(frame, "\n") {
			vis := renderer.VisibleLen(l)
			if vis > w {
				t.Errorf("[Width %d] Line %d visible length %d exceeds width %d: %q", w, lineNum, vis, w, l)
			}
		}
	}
}

func TestFormatSorceryMenu(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("Archmage")
	sc := sorcery.NewCache(sorcery.DefaultSpells())
	p.SetSorceryCache(sc)
	allSpells := sc.All()

	// 1. Initial locked state
	p.AddGemsByElement(sorcery.Earth, 50)
	snap := p.Snapshot()

	frame := thm.FormatSorceryMenu("v1.0.0", 80, "", snap, allSpells, 0, 60)

	if !strings.Contains(frame, "Elemental Gem Pouch & Focus") {
		t.Errorf("Expected Gem Pouch card in frame")
	}
	if !strings.Contains(frame, "50 Earth") {
		t.Errorf("Expected 50 Earth gems displayed")
	}
	if !strings.Contains(frame, "Verdant Growth") {
		t.Errorf("Expected Verdant Growth in spellbook")
	}
	if !strings.Contains(frame, "Flame Dart") {
		t.Errorf("Expected Flame Dart in spellbook")
	}
	if !strings.Contains(frame, "Tidal Surge") {
		t.Errorf("Expected Tidal Surge in spellbook")
	}
	if !strings.Contains(frame, "Zephyr Flurry") {
		t.Errorf("Expected Zephyr Flurry in spellbook")
	}
	if !strings.Contains(frame, "Tabs [Tab]") {
		t.Errorf("Expected 'Tabs [Tab]' in sorcery menu footer, got:\n%s", frame)
	}
	if strings.Contains(frame, "Tab [1-2]") {
		t.Errorf("Sorcery menu should not contain 'Tab [1-2]'")
	}

	// 2. Unlock & Equip Verdant Growth
	ok, msg := p.UnlockSorcery("earth_verdant_growth")
	if !ok {
		t.Fatalf("UnlockSorcery failed: %s", msg)
	}
	snapUnlocked := p.Snapshot()
	frameUnlocked := thm.FormatSorceryMenu("v1.0.0", 80, "", snapUnlocked, allSpells, 0, 35)

	if !strings.Contains(frameUnlocked, "[ EQUIPPED ]") {
		t.Errorf("Expected [ EQUIPPED ] badge for unlocked Verdant Growth: %s", frameUnlocked)
	}
	if !strings.Contains(frameUnlocked, "Active Focus: 🌿 Verdant Growth") {
		t.Errorf("Expected active focus in header: %s", frameUnlocked)
	}

	// 3. Width check on 80-col and 65-col terminals
	for _, w := range []int{80, 65} {
		f := thm.FormatSorceryMenu("v1.0.0", w, "", snapUnlocked, allSpells, 0, 35)
		for i, l := range strings.Split(f, "\n") {
			vis := renderer.VisibleLen(l)
			if vis > w {
				t.Errorf("Line %d width %d exceeds %d on %d-col terminal:\n%s", i, vis, w, w, l)
			}
		}
	}
}

func TestFormatSorceryMenuDescriptionWrapping(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("Archmage")
	sc := sorcery.NewCache(sorcery.DefaultSpells())
	p.SetSorceryCache(sc)
	allSpells := sc.All()
	snap := p.Snapshot()

	// Test across varying terminal widths including narrow widths
	testWidths := []int{85, 80, 77, 72, 65, 55, 45}
	for _, w := range testWidths {
		frame := thm.FormatSorceryMenu("v1.0.0", w, "", snap, allSpells, 1, 35)

		// 1. Verify #/99 level indicator is present for spells in the spellbook area
		if !strings.Contains(frame, "Lvl  0/99") {
			t.Errorf("[Width %d] Expected 'Lvl  0/99' level badge in spellbook area", w)
		}

		// 2. Verify Cooldown indicator is present
		if !strings.Contains(frame, "Cooldown:") && !strings.Contains(frame, "CD:") {
			t.Errorf("[Width %d] Expected 'Cooldown:' or 'CD:' in spell rows", w)
		}

		// 3. Verify Verdant Growth updated values: 10 HP heal and 60.0s cooldown
		if !strings.Contains(frame, "Heal 10 HP") || !strings.Contains(frame, "5 ticks") {
			t.Errorf("[Width %d] Expected rebalanced Verdant Growth heal", w)
		}
		if !strings.Contains(frame, "60.0s") {
			t.Errorf("[Width %d] Expected Verdant Growth 60.0s cooldown", w)
		}

		// 4. Verify Toxic Spores damage is preserved
		if !strings.Contains(frame, "8 Strike Dmg") {
			t.Errorf("[Width %d] Expected strike damage preserved", w)
		}
		if !strings.Contains(frame, "12 Poison Dmg over 4 ticks") {
			t.Errorf("[Width %d] Expected DoT damage preserved", w)
		}

		// 5. Verify no line overflows the terminal width
		for lineNum, l := range strings.Split(frame, "\n") {
			vis := renderer.VisibleLen(l)
			if vis > w {
				t.Errorf("[Width %d] Line %d visible length %d exceeds width %d: %q", w, lineNum, vis, w, l)
			}
		}
	}

	// 6. Test direct formatSpellEffectLines helper with cooldown
	toxicDesc := "8 Strike Dmg, 12 Poison Dmg over 4 ticks"
	lines72 := thm.formatSpellEffectLines(12*time.Second, toxicDesc, 72)
	if len(lines72) == 0 {
		t.Fatalf("Expected non-empty lines from formatSpellEffectLines")
	}
	if !strings.Contains(lines72[0], "Cooldown: 12.0s") {
		t.Errorf("Line 0 expected Cooldown: 12.0s, got: %s", lines72[0])
	}
	if !strings.Contains(lines72[0], "8 Strike Dmg") {
		t.Errorf("Line 0 expected 8 Strike Dmg, got: %s", lines72[0])
	}
}

func TestRenderResourcesBlockWithGems(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("GemMiner")
	p.AddGemsByElement(sorcery.Earth, 12)
	p.AddGemsByElement(sorcery.Fire, 5)
	p.AddGemsByElement(sorcery.Water, 3)
	p.AddGemsByElement(sorcery.Wind, 8)
	snap := p.Snapshot()

	// Test with 1-cell VS16 width profile (macOS Terminal, Tabby, Linux)
	renderer.SetEmojiProfile(2, 1, 2)
	lines := thm.RenderResourcesBlock(40, snap)
	if len(lines) < 3 {
		t.Fatalf("Expected 3 lines, got %d", len(lines))
	}
	if !strings.Contains(lines[2], "🪨12") || !strings.Contains(lines[2], "🔥5") || !strings.Contains(lines[2], "🌪️  8") {
		t.Errorf("Expected gem counts with padded wind gem in line 3, got: %s", lines[2])
	}

	// Test with 2-cell VS16 width profile (Windows PowerShell / Windows Terminal)
	renderer.SetEmojiProfile(2, 2, 2)
	linesWin := thm.RenderResourcesBlock(40, snap)
	if !strings.Contains(linesWin[2], "🪨12") || !strings.Contains(linesWin[2], "🌪️ 8") {
		t.Errorf("Expected gem counts in Windows profile, got: %s", linesWin[2])
	}
}

func TestRenderCombatStatsBlock(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("CombatHero")
	p.Snapshot() // prime stats

	// 1. Unbuffed combat stats
	snap := p.Snapshot()
	lines := thm.RenderCombatStatsBlock(40, snap)
	if len(lines) != 3 {
		t.Fatalf("Expected 3 lines, got %d", len(lines))
	}
	if !strings.Contains(lines[0], "15 Hit") || !strings.Contains(lines[0], "Interval") {
		t.Errorf("Expected base hit and interval in line 1, got %q", lines[0])
	}
	if !strings.Contains(lines[1], "Crit:") || !strings.Contains(lines[1], "Double:") {
		t.Errorf("Expected crit and double hit in line 2, got %q", lines[1])
	}
	if !strings.Contains(lines[2], "Buff: None") {
		t.Errorf("Expected unbuffed line 3 to show 'Buff: None', got %q", lines[2])
	}

	// 2. Active Speed Buff (Zephyr Flurry)
	p.SetActiveSpellBuff(player.ActiveSpellBuff{
		SpellID:     "wind_zephyr_flurry",
		SpellName:   "Zephyr Flurry",
		Icon:        "💨",
		Description: "+35% Speed",
		BonusSpeed:  0.35,
		ExpiresAt:   time.Now().Add(5 * time.Second),
	})
	snapBuffed := p.Snapshot()
	buffedLines := thm.RenderCombatStatsBlock(40, snapBuffed)
	if !strings.Contains(buffedLines[0], "+35%") || !strings.Contains(buffedLines[0], "⚡") {
		t.Errorf("Expected hastened attack interval with +35%% in line 1, got %q", buffedLines[0])
	}
	if !strings.Contains(buffedLines[2], "Zephyr Flurry") || !strings.Contains(buffedLines[2], "💨") {
		t.Errorf("Expected active Zephyr Flurry buff in line 3, got %q", buffedLines[2])
	}

	// 3. Active Crit Buff (Tailwind Surge)
	p.SetActiveSpellBuff(player.ActiveSpellBuff{
		SpellID:      "wind_tailwind_surge",
		SpellName:    "Tailwind Surge",
		Icon:         "🌪️",
		Description:  "+15% Crit / +35% Crit Dmg",
		BonusCrit:    0.15,
		BonusCritDmg: 0.35,
		ExpiresAt:    time.Now().Add(5 * time.Second),
	})
	snapCritBuffed := p.Snapshot()
	critBuffedLines := thm.RenderCombatStatsBlock(40, snapCritBuffed)
	// Base crit is 0.0%, with +15% it should be 15.0%
	if !strings.Contains(critBuffedLines[1], "15.0%") {
		t.Errorf("Expected 15.0%% crit chance in line 2, got %q", critBuffedLines[1])
	}
	if !strings.Contains(critBuffedLines[2], "Tailwind Surge") || !strings.Contains(critBuffedLines[2], "🌪️") {
		t.Errorf("Expected active Tailwind Surge buff in line 3, got %q", critBuffedLines[2])
	}

	// 4. Active HoT Buff (Verdant Growth)
	p.SetActiveSpellBuff(player.ActiveSpellBuff{
		SpellID:        "earth_verdant_growth",
		SpellName:      "Verdant Growth",
		Icon:           "🌿",
		Description:    "+2 HP/s",
		IsHoT:          true,
		HealPerTick:    2,
		TicksRemaining: 5,
		ExpiresAt:      time.Now().Add(5 * time.Second),
	})
	snapHoTBuffed := p.Snapshot()
	hotBuffedLines := thm.RenderCombatStatsBlock(46, snapHoTBuffed)
	if !strings.Contains(hotBuffedLines[2], "Verdant Growth") || !strings.Contains(hotBuffedLines[2], "🌿") || !strings.Contains(hotBuffedLines[2], "+2 HP/s") {
		t.Errorf("Expected active Verdant Growth buff in line 3, got %q", hotBuffedLines[2])
	}

	// 5. Narrow width verification
	for _, w := range []int{30, 34, 38} {
		narrowLines := thm.RenderCombatStatsBlock(w, snapCritBuffed)
		for idx, l := range narrowLines {
			if vis := renderer.VisibleLen(l); vis > w {
				t.Errorf("[Width %d] Line %d visible length %d exceeds width %d: %q", w, idx, vis, w, l)
			}
		}
	}
}

func TestRenderSorceryBlockAndClosestUpgrade(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("MageHero")
	sc := sorcery.DefaultCache()
	p.SetSorceryCache(sc)

	// 1. No spell equipped initially
	snap := p.Snapshot()
	lines := thm.RenderSorceryBlock(40, snap)
	if len(lines) != 3 {
		t.Fatalf("Expected 3 lines, got %d", len(lines))
	}
	if !strings.Contains(lines[0], "None Equipped") {
		t.Errorf("Expected 'None Equipped' in line 1, got %q", lines[0])
	}
	if !strings.Contains(lines[1], "Equip magic in [U]pgrades") {
		t.Errorf("Expected equip hint in line 2, got %q", lines[1])
	}
	// Next upgrade should suggest an unlockable spell (e.g. Verdant Growth)
	if !strings.Contains(lines[2], "Next:") {
		t.Errorf("Expected next upgrade suggestion in line 3, got %q", lines[2])
	}

	// 2. Unlock & Equip Verdant Growth
	p.AddGemsByElement(sorcery.Earth, 100)
	ok, msg := p.UnlockSorcery("earth_verdant_growth")
	if !ok {
		t.Fatalf("Failed to unlock Verdant Growth: %s", msg)
	}
	p.EquipSorcery("earth_verdant_growth")

	snapEquipped := p.Snapshot()
	equippedLines := thm.RenderSorceryBlock(40, snapEquipped)
	if !strings.Contains(equippedLines[0], "Verdant Growth") || !strings.Contains(equippedLines[0], "Lvl 1/99") {
		t.Errorf("Expected equipped Verdant Growth Lvl 1/99 in line 1, got %q", equippedLines[0])
	}
	if !strings.Contains(equippedLines[1], "Cooldown:") && !strings.Contains(equippedLines[1], "CD:") {
		t.Errorf("Expected cooldown in line 2, got %q", equippedLines[1])
	}
	if !strings.Contains(equippedLines[1], "60s") {
		t.Errorf("Expected initial 60s cooldown in line 2, got %q", equippedLines[1])
	}

	// Verify dynamic cooldown iteration down in RenderSorceryBlock
	snapCountingDown := snapEquipped
	snapCountingDown.SpellCooldownRemaining = 42 * time.Second
	cdLines42 := thm.RenderSorceryBlock(40, snapCountingDown)
	if !strings.Contains(cdLines42[1], "42s") {
		t.Errorf("Expected dynamic 42s cooldown in line 2, got %q", cdLines42[1])
	}
	// Verify cooldown holds at full 60s while buff is active
	snapBuffActive := snapEquipped
	snapBuffActive.SpellCooldownRemaining = 42 * time.Second
	snapBuffActive.ActiveSpellBuff = &player.ActiveSpellBuff{
		SpellID:   "earth_verdant_growth",
		SpellName: "Verdant Growth",
		Icon:      "🌿",
		ExpiresAt: time.Now().Add(4 * time.Second),
	}
	cdLinesBuff := thm.RenderSorceryBlock(40, snapBuffActive)
	if !strings.Contains(cdLinesBuff[1], "60s") {
		t.Errorf("Expected cooldown to stay at 60s while buff is active, got %q", cdLinesBuff[1])
	}

	// Since we gave 100 Earth gems, upgrade to Lvl 2 should be READY!
	if !strings.Contains(equippedLines[2], "READY") || !strings.Contains(equippedLines[2], "★") {
		t.Errorf("Expected ★ and READY in line 3 for Verdant Growth upgrade, got %q", equippedLines[2])
	}

	// 3. Narrow width verification
	for _, w := range []int{30, 34, 38} {
		narrowLines := thm.RenderSorceryBlock(w, snapEquipped)
		for idx, l := range narrowLines {
			if vis := renderer.VisibleLen(l); vis > w {
				t.Errorf("[Width %d] Line %d visible length %d exceeds width %d: %q", w, idx, vis, w, l)
			}
		}
	}
}

func TestFormatModularLogViewerWithCombatStatsAndSorcery(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("CompleteHero")
	sc := sorcery.DefaultCache()
	p.SetSorceryCache(sc)
	p.AddGemsByElement(sorcery.Earth, 50)
	p.UnlockSorcery("earth_verdant_growth")
	p.EquipSorcery("earth_verdant_growth")

	p.SetActiveSpellBuff(player.ActiveSpellBuff{
		SpellID:     "wind_zephyr_flurry",
		SpellName:   "Zephyr Flurry",
		Icon:        "💨",
		Description: "+35% Speed",
		BonusSpeed:  0.35,
		ExpiresAt:   time.Now().Add(5 * time.Second),
	})

	snap := p.Snapshot()
	logs := []string{"[Combat] Encounter started"}
	sess := player.SessionStats{}

	// 1. Tall screen (height 55): all blocks must render
	outTall := thm.FormatModularLogViewer("v1.0.0", 90, 55, logs, snap, nil, sess)
	if !strings.Contains(outTall, "Combat Stats") {
		t.Errorf("Expected Combat Stats block in tall view: %s", outTall)
	}
	if !strings.Contains(outTall, "Elemental Sorcery") {
		t.Errorf("Expected Elemental Sorcery block in tall view: %s", outTall)
	}
	if !strings.Contains(outTall, "Zephyr Flurry") {
		t.Errorf("Expected active buff in Combat Stats block: %s", outTall)
	}
	if !strings.Contains(outTall, "Verdant Growth") {
		t.Errorf("Expected equipped spell in Elemental Sorcery block: %s", outTall)
	}

	// 2. Reorder blocks so Combat Stats and Sorcery are at top
	p.MoveLogViewerBlock(player.BlockCombatStats, true)
	p.MoveLogViewerBlock(player.BlockCombatStats, true)
	p.MoveLogViewerBlock(player.BlockCombatStats, true)
	p.MoveLogViewerBlock(player.BlockCombatStats, true)
	p.MoveLogViewerBlock(player.BlockCombatStats, true)
	p.MoveLogViewerBlock(player.BlockCombatStats, true)
	p.MoveLogViewerBlock(player.BlockCombatStats, true) // now at index 0

	snapMoved := p.Snapshot()
	outMoved := thm.FormatModularLogViewer("v1.0.0", 90, 35, logs, snapMoved, nil, sess)
	if !strings.Contains(outMoved, "Combat Stats") {
		t.Errorf("Expected moved Combat Stats block to render at 35 height: %s", outMoved)
	}
}

func TestRenderVisualizerBlock(t *testing.T) {
	thm := NewTheme("pastel")

	// Nil visualizer returns standby line
	nilLines := thm.RenderVisualizerBlock(40, nil)
	if len(nilLines) != 1 || !strings.Contains(nilLines[0], "standby") {
		t.Errorf("Expected standby message for nil visualizer, got: %v", nilLines)
	}

	// Active visualizer
	vis := visualizer.NewVisualizer(40, 5)
	vis.ProcessEvent(game.LogEvent{
		CombatEvent: &combat.CombatEvent{
			Type:    combat.EventHit,
			HitData: &combat.HitContext{DamageDealt: 25},
		},
	})
	vis.ProcessEvent(game.LogEvent{
		CombatEvent: &combat.CombatEvent{
			Type:    combat.EventHit,
			HitData: &combat.HitContext{IsEnemy: true, DamageDealt: 12},
		},
	})
	vis.ProcessEvent(game.LogEvent{
		CombatEvent: &combat.CombatEvent{
			Type:    combat.EventHit,
			HitData: &combat.HitContext{IsPet: true, DamageDealt: 8},
		},
	})
	vis.Tick()

	lines := thm.RenderVisualizerBlock(40, vis)
	if len(lines) != 5 { // 1 wave header + 3 wave rows + 1 stat footer
		t.Errorf("Expected 5 lines from RenderVisualizerBlock, got %d", len(lines))
	}

	joined := strings.Join(lines, "\n")
	if !strings.Contains(joined, "Hero") || !strings.Contains(joined, "Enemy") {
		t.Errorf("Expected emitter headers in block, got:\n%s", joined)
	}
	if !strings.Contains(joined, "💥") {
		t.Errorf("Expected stats footer in block, got:\n%s", joined)
	}
}

func TestFormatVisualizerMenu(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("SynthHero")
	pSnap := p.Snapshot()
	eSnap := enemy.Snapshot{
		ID:        "dune_beetle",
		Name:      "Dune Beetle",
		CurrentHP: 50,
		MaxHP:     100,
	}

	vis := visualizer.NewVisualizer(80, 12)
	vis.ProcessEvent(game.LogEvent{
		CombatEvent: &combat.CombatEvent{
			Type:    combat.EventHit,
			HitData: &combat.HitContext{IsCrit: true, DamageDealt: 150},
		},
	})
	vis.ProcessEvent(game.LogEvent{
		CombatEvent: &combat.CombatEvent{
			Type:        combat.EventSorcery,
			SorceryData: &combat.SorceryContext{School: sorcery.Earth, Heal: 30},
		},
	})
	vis.ProcessEvent(game.LogEvent{
		CombatEvent: &combat.CombatEvent{
			Type:    combat.EventHit,
			HitData: &combat.HitContext{IsEnemy: true, DamageDealt: 20},
		},
	})
	vis.Tick()

	// 1. Full height (includes legend)
	outFull := thm.FormatVisualizerMenu("v1.0.0", 80, 32, "Reset confirmed", vis, pSnap, &eSnap)
	if !strings.Contains(outFull, "Clash Visualizer") {
		t.Errorf("Expected title in visualizer menu: %s", outFull)
	}
	if !strings.Contains(outFull, "SynthHero") {
		t.Errorf("Expected hero snapshot: %s", outFull)
	}
	if !strings.Contains(outFull, "Dune Beetle") {
		t.Errorf("Expected enemy snapshot: %s", outFull)
	}
	if !strings.Contains(outFull, "Event Color Key") {
		t.Errorf("Expected color legend at 32 height: %s", outFull)
	}
	if !strings.Contains(outFull, "Reset [R]") {
		t.Errorf("Expected reset hotkey hint: %s", outFull)
	}

	// 2. Compact height (legend omitted for space)
	outCompact := thm.FormatVisualizerMenu("v1.0.0", 60, 20, "", vis, pSnap, nil)
	if !strings.Contains(outCompact, "Clash Visualizer") {
		t.Errorf("Expected title in compact visualizer menu: %s", outCompact)
	}
	if strings.Contains(outCompact, "Event Color Key") {
		t.Errorf("Expected legend omitted at 20 height: %s", outCompact)
	}

	// 3. Wide terminal
	outWide := thm.FormatVisualizerMenu("v1.0.0", 120, 35, "", vis, pSnap, &eSnap)
	if !strings.Contains(outWide, "SynthHero") || !strings.Contains(outWide, "Dune Beetle") {
		t.Errorf("Expected hero and enemy headers in wide visualizer menu: %s", outWide)
	}
	if !strings.Contains(outWide, "Visual Mode [M]") || !strings.Contains(outWide, "Glyph Style [G]") || !strings.Contains(outWide, "Wave Speed [S]") {
		t.Errorf("Expected Visual Mode [M], Glyph Style [G], Wave Speed [S] in footer: %s", outWide)
	}
	if !strings.Contains(outWide, "Full Bars") || !strings.Contains(outWide, "Spectrum Bars") {
		t.Errorf("Expected Full Bars mode and Spectrum Bars glyph style in arena title: %s", outWide)
	}

	// 4. Verify mode, glyph, and speed cycling reflect in arena
	vis.CycleMode()
	vis.CycleGlyphStyle()
	vis.CycleSpeedPreset()
	outCycled := thm.FormatVisualizerMenu("v1.0.0", 90, 32, "", vis, pSnap, &eSnap)
	if !strings.Contains(outCycled, "Top Line") || !strings.Contains(outCycled, "Thin Synth") || !strings.Contains(outCycled, "Chill") {
		t.Errorf("Expected Top Line, Thin Synth, and Chill in arena title after cycle: %s", outCycled)
	}
}

func TestFormatModularLogViewerWithVisualizerBlock(t *testing.T) {
	thm := NewTheme("pastel")
	vis := visualizer.NewVisualizer(80, 6)
	thm.Visualizer = vis

	p := player.NewPlayer("VisHero")
	// Move BlockVisualizer to top position
	for i := 0; i < 10; i++ {
		p.MoveLogViewerBlock(player.BlockVisualizer, true)
	}

	snap := p.Snapshot()
	logs := []string{"[Combat] Encounter started"}
	sess := player.SessionStats{}

	out := thm.FormatModularLogViewer("v1.0.0", 90, 45, logs, snap, nil, sess)
	if !strings.Contains(out, "Clash Visualizer") {
		t.Errorf("Expected Clash Visualizer block in modular log viewer: %s", out)
	}
}

func TestVisualizerThemeAdherence(t *testing.T) {
	vis := visualizer.NewVisualizer(50, 8)
	vis.ProcessEvent(game.LogEvent{
		CombatEvent: &combat.CombatEvent{
			Type:    combat.EventHit,
			HitData: &combat.HitContext{DamageDealt: 50},
		},
	})
	vis.ProcessEvent(game.LogEvent{
		CombatEvent: &combat.CombatEvent{
			Type:    combat.EventHit,
			HitData: &combat.HitContext{IsEnemy: true, DamageDealt: 30},
		},
	})
	vis.Tick()

	// 1. Catppuccin Theme Application
	thmCat := NewTheme("catppuccin")
	thmCat.ApplyVisualizerTheme(vis)

	catHeroEsc := fmt.Sprintf("\033[38;2;%d;%d;%dm", CatppuccinPalette.LightBlue.R(), CatppuccinPalette.LightBlue.G(), CatppuccinPalette.LightBlue.B())
	catEnemyEsc := fmt.Sprintf("\033[38;2;%d;%d;%dm", CatppuccinPalette.Red.R(), CatppuccinPalette.Red.G(), CatppuccinPalette.Red.B())

	if got := vis.AnsiEscape(visualizer.ColorPlayerHit); got != catHeroEsc {
		t.Errorf("Expected Catppuccin Hero hit escape %q, got %q", catHeroEsc, got)
	}
	if got := vis.AnsiEscape(visualizer.ColorEnemyHit); got != catEnemyEsc {
		t.Errorf("Expected Catppuccin Enemy hit escape %q, got %q", catEnemyEsc, got)
	}

	// Render wave lines with Catppuccin
	catWaves := strings.Join(vis.RenderWaveLines(40, 3), "\n")
	if !strings.Contains(catWaves, catHeroEsc) && !strings.Contains(catWaves, catEnemyEsc) {
		t.Errorf("Expected Catppuccin RGB escapes in wave visualizer output: %s", catWaves)
	}

	// Render visualizer block in log viewer with Catppuccin
	blockLines := thmCat.RenderVisualizerBlock(40, vis)
	blockOutput := strings.Join(blockLines, "\n")
	if !strings.Contains(blockOutput, catHeroEsc) && !strings.Contains(blockOutput, catEnemyEsc) {
		t.Errorf("Expected Catppuccin RGB escapes in RenderVisualizerBlock: %s", blockOutput)
	}

	// 2. Grayscale Theme Application (Pure Monochrome)
	thmGray := NewTheme("grayscale")
	thmGray.ApplyVisualizerTheme(vis)

	grayHeroEsc := fmt.Sprintf("\033[38;2;%d;%d;%dm", GrayscalePalette.LightBlue.R(), GrayscalePalette.LightBlue.G(), GrayscalePalette.LightBlue.B())
	grayEnemyEsc := fmt.Sprintf("\033[38;2;%d;%d;%dm", GrayscalePalette.Red.R(), GrayscalePalette.Red.G(), GrayscalePalette.Red.B())

	if got := vis.AnsiEscape(visualizer.ColorPlayerHit); got != grayHeroEsc {
		t.Errorf("Expected Grayscale Hero hit escape %q, got %q", grayHeroEsc, got)
	}
	if got := vis.AnsiEscape(visualizer.ColorEnemyHit); got != grayEnemyEsc {
		t.Errorf("Expected Grayscale Enemy hit escape %q, got %q", grayEnemyEsc, got)
	}

	p := player.NewPlayer("GrayHero")
	grayMenu := thmGray.FormatVisualizerMenu("v1.0.0", 80, 32, "", vis, p.Snapshot(), nil)
	if !strings.Contains(grayMenu, "(Mono)") {
		t.Errorf("Expected '(Mono)' in Grayscale Visualizer legend: %s", grayMenu)
	}

	// 3. Neon Theme Dynamic Switch
	thmNeon := NewTheme("neon")
	thmNeon.ApplyVisualizerTheme(vis)

	neonHeroEsc := fmt.Sprintf("\033[38;2;%d;%d;%dm", NeonPalette.LightBlue.R(), NeonPalette.LightBlue.G(), NeonPalette.LightBlue.B())
	if got := vis.AnsiEscape(visualizer.ColorPlayerHit); got != neonHeroEsc {
		t.Errorf("Expected Neon Hero hit escape %q, got %q", neonHeroEsc, got)
	}

	// Visualizer arena lines should immediately reflect Neon palette
	arenaLines := strings.Join(vis.RenderLines(50, 8), "\n")
	if !strings.Contains(arenaLines, neonHeroEsc) {
		t.Errorf("Expected Neon RGB escapes in visualizer arena lines: %s", arenaLines)
	}
}

func TestBuildPlayerStatsSorcerySection(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("Archmagus")
	p.RecordDamageDealt(5000)

	// Record some sorcery actions
	p.RecordSpellCast("earth_verdant_growth")
	p.RecordSpellCast("earth_verdant_growth")
	p.RecordSpellHealing("earth_verdant_growth", 450)

	p.RecordSpellCast("fire_flame_dart")
	p.RecordSpellDamage("fire_flame_dart", 1250)

	p.RecordSpellCast("wind_zephyr_flurry")

	snap := p.Snapshot()

	rows := BuildPlayerStats(snap, nil)

	// 1. Verify category ordering: Combat comes before Sorcery, Sorcery comes before Progression
	var categories []string
	var lastCat string
	for _, r := range rows {
		if r.Category != lastCat {
			categories = append(categories, r.Category)
			lastCat = r.Category
		}
	}

	expectedOrder := []string{"Character", "Combat", "Sorcery", "Progression", "Records", "Economy"}
	for i, cat := range expectedOrder {
		if i >= len(categories) || categories[i] != cat {
			t.Fatalf("Category order mismatch at %d: got %v, expected %v", i, categories, expectedOrder)
		}
	}

	// 2. Map Sorcery rows
	sorcRows := make(map[string]string)
	for _, r := range rows {
		if r.Category == "Sorcery" {
			sorcRows[r.Label] = r.Value
		}
	}

	// 3. Verify totals
	if sorcRows["Total Spells Cast"] != "4 casts" {
		t.Errorf("Expected 4 casts, got %s", sorcRows["Total Spells Cast"])
	}
	if sorcRows["Total Spell Damage"] != "1250 DMG" {
		t.Errorf("Expected 1250 DMG, got %s", sorcRows["Total Spell Damage"])
	}
	if sorcRows["Total Spell Healing"] != "450 HP" {
		t.Errorf("Expected 450 HP, got %s", sorcRows["Total Spell Healing"])
	}

	// 4. Verify individual spells respective of their types
	if !strings.Contains(sorcRows["🌿 Verdant Growth"], "2 casts • 450 HP healed") {
		t.Errorf("Unexpected Verdant Growth row: %s", sorcRows["🌿 Verdant Growth"])
	}
	if !strings.Contains(sorcRows["🔥 Flame Dart"], "1 cast • 1250 DMG dealt") {
		t.Errorf("Unexpected Flame Dart row: %s", sorcRows["🔥 Flame Dart"])
	}
	if !strings.Contains(sorcRows["💨 Zephyr Flurry"], "1 cast • +35% Speed Buff") {
		t.Errorf("Unexpected Zephyr Flurry row: %s", sorcRows["💨 Zephyr Flurry"])
	}
	if !strings.Contains(sorcRows["🌊 Tidal Surge"], "0 casts • 0 HP healed") {
		t.Errorf("Unexpected Tidal Surge row: %s", sorcRows["🌊 Tidal Surge"])
	}

	// 5. Verify menu rendering has Sorcery header
	frame, _ := thm.FormatPlayerStatsMenu("v1.0.0", 80, 60, 0, "", snap, nil)
	if !strings.Contains(frame, "✨ Sorcery") {
		t.Errorf("Expected Sorcery section header in frame:\n%s", frame)
	}
}

func TestFormatPlayerStatsMenuPaginationAndNoOverflow(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("PageTester")
	snap := p.Snapshot()

	// 1. Verify 60-height terminal (user's window size 103x60)
	frameP0, totalPages := thm.FormatPlayerStatsMenu("v1.0.0", 103, 60, 0, "", snap, nil)
	if totalPages != 2 {
		t.Fatalf("Expected exactly 2 pages on 60-line terminal for 44 stats, got %d", totalPages)
	}
	if !strings.Contains(frameP0, "Page 1 of 2 (Stats 1-22 of 44)") {
		t.Errorf("Page 0 header mismatch: %s", frameP0)
	}
	if !strings.Contains(frameP0, "[N/P]") {
		t.Errorf("Expected [N/P] pagination controls on page 0")
	}
	lineCountP0 := len(strings.Split(frameP0, "\n"))
	if lineCountP0 > 60 {
		t.Errorf("Page 0 has %d lines, exceeding terminal height 60", lineCountP0)
	}

	frameP1, _ := thm.FormatPlayerStatsMenu("v1.0.0", 103, 60, 1, "", snap, nil)
	if !strings.Contains(frameP1, "Page 2 of 2 (Stats 23-44 of 44)") {
		t.Errorf("Page 1 header mismatch: %s", frameP1)
	}
	if !strings.Contains(frameP1, "Total Iron Gained") {
		t.Errorf("Expected Economy stats on page 1")
	}
	lineCountP1 := len(strings.Split(frameP1, "\n"))
	if lineCountP1 > 60 {
		t.Errorf("Page 1 has %d lines, exceeding terminal height 60", lineCountP1)
	}

	// 2. Verify across diverse terminal heights that no frame overflows height
	testHeights := []int{24, 28, 32, 40, 50, 60, 70, 75, 80}
	for _, h := range testHeights {
		f0, numPages := thm.FormatPlayerStatsMenu("v1.0.0", 80, h, 0, "", snap, nil)
		lines := len(strings.Split(f0, "\n"))
		if lines > h {
			t.Errorf("[Height %d] Page 0 has %d lines, exceeding height %d", h, lines, h)
		}
		if numPages > 1 {
			fLast, _ := thm.FormatPlayerStatsMenu("v1.0.0", 80, h, numPages-1, "", snap, nil)
			lastLines := len(strings.Split(fLast, "\n"))
			if lastLines > h {
				t.Errorf("[Height %d] Last page has %d lines, exceeding height %d", h, lastLines, h)
			}
		}
	}
}

func TestFormatSubmenuTopBar(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("sneed")
	p.AddXP(420)
	p.AddIron(500)
	snap := p.Snapshot()

	foe := &enemy.Snapshot{
		Name:      "Meadow Slime",
		CurrentHP: 60,
		MaxHP:     100,
	}
	recentEvent := "🗡️  [sneed → Meadow Slime] Hit 19 dmg (+1 HP) (36 HP left)"

	// 1. Standard / Wide widths (80, 100, 120): Vitality & Combat card on left, Logo pushed to right
	for _, w := range []int{80, 100, 120} {
		topBar := thm.FormatSubmenuTopBar("v1.0.0", w, snap, foe, recentEvent)

		// Must contain card title, bars, and live combat event
		if !strings.Contains(topBar, "Vitality & Combat") {
			t.Errorf("[Width %d] Expected Vitality & Combat card in top bar", w)
		}
		if !strings.Contains(topBar, "HP:") || !strings.Contains(topBar, "XP:") {
			t.Errorf("[Width %d] Expected HP and XP bars in top bar", w)
		}
		if !strings.Contains(topBar, "Foe: Meadow Slime") {
			t.Errorf("[Width %d] Expected Foe name in top bar", w)
		}
		if !strings.Contains(topBar, "sneed") {
			t.Errorf("[Width %d] Expected sneed in top bar", w)
		}
		if w >= 100 && !strings.Contains(topBar, "Hit 19 dmg") {
			t.Errorf("[Width %d] Expected recent combat event damage in top bar", w)
		}

		// Logo elements must be present
		if !strings.Contains(topBar, "| ___ \\") || !strings.Contains(topBar, "| |_/ /") {
			t.Errorf("[Width %d] Expected logo ASCII art in top bar", w)
		}

		// Subtitle must contain version
		if !strings.Contains(topBar, "v1.0.0") {
			t.Errorf("[Width %d] Expected version tag in top bar", w)
		}

		// Every line must stay within w columns
		for lineNum, line := range strings.Split(topBar, "\n") {
			vis := renderer.VisibleLen(line)
			if vis > w {
				t.Errorf("[Width %d Line %d] Line visible length %d exceeds width %d: %q", w, lineNum, vis, w, line)
			}
		}
	}

	// 2. Narrow width (<78 cols): falls back to centered logo
	narrowBar := thm.FormatSubmenuTopBar("v1.0.0", 70, snap)
	if strings.Contains(narrowBar, "Vitality & Combat") {
		t.Errorf("Narrow terminal (<78 cols) should fallback to centered logo without card")
	}
	if !strings.Contains(narrowBar, "| ___ \\") {
		t.Errorf("Narrow terminal should still contain logo")
	}

	// 3. Compact height (<32): omits 6-line banner to preserve vertical space
	compactBar := thm.FormatSubmenuTopBar("v1.0.0", 80, snap, 24)
	if strings.Contains(compactBar, "Vitality & Combat") || strings.Contains(compactBar, "| ___ \\") {
		t.Errorf("Compact terminal height (<32) should omit 6-line banner")
	}
	if !strings.Contains(compactBar, "v1.0.0") {
		t.Errorf("Compact terminal height should still show version")
	}

	// 4. Upgrades menu integration: has top bar and simplified Available Currencies (no duplicate HP/XP)
	thm.ActiveEnemy = foe
	thm.RecentLog = recentEvent
	upgradesFrame := thm.FormatUpgradesMenu("v1.0.0", 80, "", snap, 0, 35)
	if !strings.Contains(upgradesFrame, "Vitality & Combat") {
		t.Errorf("Expected FormatUpgradesMenu to include top bar Vitality & Combat card")
	}
	if !strings.Contains(upgradesFrame, "Available Currencies") {
		t.Errorf("Expected FormatUpgradesMenu to have Available Currencies card")
	}
	// Treasury card should not have duplicate "Available Currencies & Vigor"
	if strings.Contains(upgradesFrame, "Available Currencies & Vigor") {
		t.Errorf("Expected FormatUpgradesMenu not to contain redundant '& Vigor' in treasury card")
	}

	// 5. Adheres to active log filters configured by player
	enemyHitEvt := game.LogEvent{
		Type: game.LogCombat,
		CombatEvent: &combat.CombatEvent{
			Type: combat.EventHit,
			HitData: &combat.HitContext{
				AttackerName: "Meadow Slime",
				TargetName:   "sneed",
				DamageDealt:  8,
				IsEnemy:      true,
			},
		},
	}

	// Case 5a: With ShowEnemy enabled, enemy hit is shown
	filtersWithEnemy := player.LogFilterConfig{ShowPlayer: true, ShowEnemy: true, ShowRewards: true}
	p.SetLogFilters(filtersWithEnemy)
	snapWithEnemy := p.Snapshot()
	topBarWithEnemy := thm.FormatSubmenuTopBar("v1.0.0", 100, snapWithEnemy, foe, enemyHitEvt)
	if !strings.Contains(topBarWithEnemy, "Meadow Slime") {
		t.Errorf("Expected enemy hit to be shown when ShowEnemy is true")
	}

	// Case 5b: With ShowEnemy disabled, enemy hit is filtered out
	filtersNoEnemy := player.LogFilterConfig{ShowPlayer: true, ShowEnemy: false, ShowRewards: true}
	p.SetLogFilters(filtersNoEnemy)
	snapNoEnemy := p.Snapshot()
	topBarNoEnemy := thm.FormatSubmenuTopBar("v1.0.0", 100, snapNoEnemy, foe, enemyHitEvt)
	if strings.Contains(topBarNoEnemy, "Hit 8 dmg") {
		t.Errorf("Expected enemy hit to be filtered out when ShowEnemy is false")
	}
	if !strings.Contains(topBarNoEnemy, "Auto-combat active...") {
		t.Errorf("Expected fallback status when log event is filtered out")
	}

	// 6. Currency icons in Available Currencies card have proper padding and never touch numbers
	if strings.Contains(upgradesFrame, "🎟️0") || strings.Contains(upgradesFrame, "⛏️500") {
		t.Errorf("Expected ticket and iron icons to have padding before numbers in upgrades menu, got:\n%s", upgradesFrame)
	}
}

func TestDefaultModularLogViewerLayoutOrder(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("DefaultHero")
	snap := p.Snapshot()
	logs := []string{"[Combat] Encounter started"}
	sess := player.SessionStats{}

	// Full terminal dimensions so all blocks render without height truncation
	out := thm.FormatModularLogViewer("v1.0.0", 100, 60, logs, snap, nil, sess)

	// Verify paired and full-width block headers appear in exact row order
	idxBars := strings.Index(out, "Vitality & Combat")
	idxLoc := strings.Index(out, "Current Location")
	idxLogs := strings.Index(out, "Live Combat Logs")
	idxCombatStats := strings.Index(out, "Combat Stats")
	idxSorcery := strings.Index(out, "Elemental Sorcery")
	idxSession := strings.Index(out, "Session Overview")
	idxResources := strings.Index(out, "Total Resources")
	idxAchievements := strings.Index(out, "Closest Achievements")
	idxUpgrades := strings.Index(out, "Closest Upgrade")
	idxSand := strings.Index(out, "Clash Visualizer")

	indices := []struct {
		name string
		idx  int
	}{
		{"Vitality & Combat", idxBars},
		{"Current Location", idxLoc},
		{"Live Combat Logs", idxLogs},
		{"Combat Stats", idxCombatStats},
		{"Elemental Sorcery", idxSorcery},
		{"Session Overview", idxSession},
		{"Total Resources", idxResources},
		{"Closest Achievements", idxAchievements},
		{"Closest Upgrade", idxUpgrades},
		{"Clash Visualizer", idxSand},
	}

	for _, item := range indices {
		if item.idx == -1 {
			t.Fatalf("Missing block header %q in output:\n%s", item.name, out)
		}
	}

	// Verify paired blocks appear on the same line
	lines := strings.Split(out, "\n")
	var row1Found, row3Found, row4Found, row5Found bool
	for _, l := range lines {
		if strings.Contains(l, "Vitality & Combat") && strings.Contains(l, "Current Location") {
			row1Found = true
		}
		if strings.Contains(l, "Combat Stats") && strings.Contains(l, "Elemental Sorcery") {
			row3Found = true
		}
		if strings.Contains(l, "Session Overview") && strings.Contains(l, "Total Resources") {
			row4Found = true
		}
		if strings.Contains(l, "Closest Achievements") && strings.Contains(l, "Closest Upgrade") {
			row5Found = true
		}
	}

	if !row1Found {
		t.Errorf("Row 1: Expected Vitality & Combat and Current Location side-by-side")
	}
	if !row3Found {
		t.Errorf("Row 3: Expected Combat Stats and Elemental Sorcery side-by-side")
	}
	if !row4Found {
		t.Errorf("Row 4: Expected Session Overview and Total Resources side-by-side")
	}
	if !row5Found {
		t.Errorf("Row 5: Expected Closest Achievements and Closest Upgrade side-by-side")
	}

	// Verify vertical ordering of rows: Row 1 < Row 2 < Row 3 < Row 4 < Row 5 < Row 6
	if !(idxBars < idxLogs && idxLogs < idxCombatStats && idxCombatStats < idxSession && idxSession < idxAchievements && idxAchievements < idxSand) {
		t.Errorf("Default row ordering incorrect: bars=%d, logs=%d, stats=%d, session=%d, achievements=%d, sand=%d",
			idxBars, idxLogs, idxCombatStats, idxSession, idxAchievements, idxSand)
	}

	// Verify reset defaults restores this exact layout
	p.MoveLogViewerBlock(player.BlockVisualizer, true) // move visualizer up
	p.SetLogViewerConfig(player.DefaultLogViewerConfig())
	resetSnap := p.Snapshot()
	resetCfg := resetSnap.LogViewerConfig()
	defCfg := player.DefaultLogViewerConfig()
	if len(resetCfg.Order) != len(defCfg.Order) {
		t.Fatalf("Reset order length mismatch: got %d, want %d", len(resetCfg.Order), len(defCfg.Order))
	}
	for i := range defCfg.Order {
		if resetCfg.Order[i] != defCfg.Order[i] {
			t.Errorf("Reset block at index %d = %s, want %s", i, resetCfg.Order[i], defCfg.Order[i])
		}
	}
}

func TestWhirlwindEmojiTerminalPadding(t *testing.T) {
	thm := NewTheme("pastel")
	sc := sorcery.DefaultCache()
	allSpells := sc.All()

	p := player.NewPlayer("WindHero")
	p.SetSorceryCache(sc)
	p.AddGemsByElement(sorcery.Wind, 84)
	p.UnlockSorcery("wind_tailwind_surge")
	p.EquipSorcery("wind_tailwind_surge")

	// 1. macOS Terminal profile: VS-16 symbols take 1 terminal cell, requiring extra padding
	renderer.SetEmojiProfile(2, 1, 2)
	defer renderer.SetEmojiWidth(renderer.DetectDefaultEmojiWidth())

	snap := p.Snapshot()
	frameMac := thm.FormatSorceryMenu("v1.0.0", 80, "", snap, allSpells, 0, 35)

	// Gem pouch check: 14 Wind gems must have extra padding ("🌪️  14 Wind") and never touch ("🌪️14")
	if strings.Contains(frameMac, "🌪️14") {
		t.Errorf("Expected padding between whirlwind emoji and 14 Wind in gem pouch, got:\n%s", frameMac)
	}
	if !strings.Contains(frameMac, "🌪️  14 Wind") {
		t.Errorf("Expected '🌪️  14 Wind' with 2 spaces in macOS Terminal profile, got:\n%s", frameMac)
	}

	// Spell row check: Tailwind Surge row must have extra padding ("🌪️  Tailwind Surge") and never touch ("🌪️Tailwind")
	if strings.Contains(frameMac, "🌪️Tailwind") {
		t.Errorf("Whirlwind emoji touching 'Tailwind Surge' in spell list, got:\n%s", frameMac)
	}
	if !strings.Contains(frameMac, "🌪️  Tailwind Surge") {
		t.Errorf("Expected '🌪️  Tailwind Surge' with 2 spaces in spell list under macOS profile, got:\n%s", frameMac)
	}

	// Active focus check: must not touch
	if strings.Contains(frameMac, "Active Focus: 🌪️Tailwind") {
		t.Errorf("Whirlwind emoji touching in Active Focus header, got:\n%s", frameMac)
	}
	if !strings.Contains(frameMac, "Active Focus: 🌪️  Tailwind Surge") {
		t.Errorf("Expected 'Active Focus: 🌪️  Tailwind Surge' with 2 spaces under macOS profile, got:\n%s", frameMac)
	}

	// Modular log viewer: Sorcery block
	sorcLines := thm.RenderSorceryBlock(40, snap)
	if strings.Contains(sorcLines[0], "🌪️Tailwind") {
		t.Errorf("Whirlwind emoji touching in RenderSorceryBlock line 0: %s", sorcLines[0])
	}
	if !strings.Contains(sorcLines[0], "🌪️  Tailwind Surge") {
		t.Errorf("Expected '🌪️  Tailwind Surge' in RenderSorceryBlock under macOS profile: %s", sorcLines[0])
	}

	// Modular log viewer: Combat stats block with active Tailwind Surge buff
	p.SetActiveSpellBuff(player.ActiveSpellBuff{
		SpellID:      "wind_tailwind_surge",
		SpellName:    "Tailwind Surge",
		Icon:         "🌪️",
		Description:  "+15% Crit / +35% Crit Dmg",
		BonusCrit:    0.15,
		BonusCritDmg: 0.35,
		ExpiresAt:    time.Now().Add(5 * time.Second),
	})
	snapBuff := p.Snapshot()
	combatLines := thm.RenderCombatStatsBlock(40, snapBuff)
	if strings.Contains(combatLines[2], "🌪️Tailwind") {
		t.Errorf("Whirlwind emoji touching in RenderCombatStatsBlock buff line: %s", combatLines[2])
	}
	if !strings.Contains(combatLines[2], "🌪️  Tailwind Surge") {
		t.Errorf("Expected '🌪️  Tailwind Surge' in RenderCombatStatsBlock under macOS profile: %s", combatLines[2])
	}

	// Total Resources block check: whirlwind must have extra space before number
	resLines := thm.RenderResourcesBlock(40, snap)
	if strings.Contains(resLines[2], "🌪️14") {
		t.Errorf("Whirlwind touching numbers in Total Resources block line 3: %s", resLines[2])
	}
	if !strings.Contains(resLines[2], "🌪️  14") {
		t.Errorf("Expected '🌪️  14' with 2 spaces in Total Resources block line 3 under macOS profile: %s", resLines[2])
	}

	// Player Records / Stats menu check: Pyroclasm and Tailwind Surge must not touch
	statsMenuMac, _ := thm.FormatPlayerStatsMenu("v1.0.0", 80, 80, 0, "", snap, nil)
	if strings.Contains(statsMenuMac, "☄️Pyroclasm") {
		t.Errorf("Comet emoji touching 'Pyroclasm' in Stats menu under macOS profile:\n%s", statsMenuMac)
	}
	if strings.Contains(statsMenuMac, "🌪️Tailwind") {
		t.Errorf("Whirlwind emoji touching 'Tailwind Surge' in Stats menu under macOS profile:\n%s", statsMenuMac)
	}
	if !strings.Contains(statsMenuMac, "☄️  Pyroclasm") {
		t.Errorf("Expected '☄️  Pyroclasm' in Stats menu under macOS profile:\n%s", statsMenuMac)
	}
	if !strings.Contains(statsMenuMac, "🌪️  Tailwind Surge") {
		t.Errorf("Expected '🌪️  Tailwind Surge' in Stats menu under macOS profile:\n%s", statsMenuMac)
	}

	// Visualizer event color legend check
	legendLines := thm.formatVisualizerLegend(80)
	legendCombined := strings.Join(legendLines, "\n")
	if strings.Contains(legendCombined, "🌪️Wind") {
		t.Errorf("Whirlwind emoji touching 'Wind' in visualizer legend: %s", legendCombined)
	}
	if !strings.Contains(legendCombined, "🌪️  Wind") {
		t.Errorf("Expected '🌪️  Wind' with 2 spaces in visualizer legend under macOS profile: %s", legendCombined)
	}

	// 2. Windows PowerShell / 2-cell profile: VS-16 symbols take 2 terminal cells, needing single space
	renderer.SetEmojiProfile(2, 2, 2)
	snapWin := p.Snapshot()
	frameWin := thm.FormatSorceryMenu("v1.0.0", 80, "", snapWin, allSpells, 0, 35)

	if !strings.Contains(frameWin, "🌪️ 14 Wind") {
		t.Errorf("Expected '🌪️ 14 Wind' with 1 space in 2-cell profile, got:\n%s", frameWin)
	}
	if !strings.Contains(frameWin, "🌪️ Tailwind Surge") {
		t.Errorf("Expected '🌪️ Tailwind Surge' with 1 space in 2-cell profile, got:\n%s", frameWin)
	}

	statsMenuWin, _ := thm.FormatPlayerStatsMenu("v1.0.0", 80, 80, 0, "", snapWin, nil)
	if !strings.Contains(statsMenuWin, "☄️ Pyroclasm") {
		t.Errorf("Expected '☄️ Pyroclasm' with 1 space in Windows profile:\n%s", statsMenuWin)
	}
	if !strings.Contains(statsMenuWin, "🌪️ Tailwind Surge") {
		t.Errorf("Expected '🌪️ Tailwind Surge' with 1 space in Windows profile:\n%s", statsMenuWin)
	}
}

func TestFormatAchievementsMenuEmojiTerminalPadding(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("AchieveHero")
	snap := p.Snapshot()

	// 1. macOS Terminal profile: VS-16 symbols (⚔️, ❤️, ⛏️, 🎟️, 🎖️) take 1 column and require 2-space padding
	renderer.SetEmojiProfile(2, 1, 2)
	defer renderer.SetEmojiWidth(renderer.DetectDefaultEmojiWidth())

	frameMac, _ := thm.FormatAchievementsMenu("v1.0.0", 80, 60, 0, "", snap)

	vs16Achievements := []struct {
		name       string
		icon       string
		touchBad   string
		expectedOK string
	}{
		{"Foe Slayer", "⚔️", "⚔️Foe Slayer", "⚔️  Foe Slayer"},
		{"Titan's Vigor", "❤️", "❤️Titan's Vigor", "❤️  Titan's Vigor"},
		{"Iron Prospector", "⛏️", "⛏️Iron Prospector", "⛏️  Iron Prospector"},
		{"High Roller", "🎟️", "🎟️High Roller", "🎟️  High Roller"},
	}

	for _, a := range vs16Achievements {
		if strings.Contains(frameMac, a.touchBad) {
			t.Errorf("Achievement icon %s touches name %s in macOS profile:\n%s", a.icon, a.name, frameMac)
		}
		if !strings.Contains(frameMac, a.expectedOK) {
			t.Errorf("Expected padded '%s' in macOS profile, got:\n%s", a.expectedOK, frameMac)
		}
	}

	// Card title check: 🎖️ must not touch Hero Lifetime Milestones
	if strings.Contains(frameMac, "🎖️Hero Lifetime Milestones") {
		t.Errorf("Medal emoji touches title in macOS profile:\n%s", frameMac)
	}
	if !strings.Contains(frameMac, "🎖️  Hero Lifetime Milestones") {
		t.Errorf("Expected '🎖️  Hero Lifetime Milestones' with 2 spaces in card title under macOS profile:\n%s", frameMac)
	}

	// 2. Windows profile (2-cell VS-16): single space padding
	renderer.SetEmojiProfile(2, 2, 2)
	frameWin, _ := thm.FormatAchievementsMenu("v1.0.0", 80, 60, 0, "", snap)

	for _, a := range vs16Achievements {
		singleSpace := fmt.Sprintf("%s %s", a.icon, a.name)
		if !strings.Contains(frameWin, singleSpace) {
			t.Errorf("Expected '%s' with 1 space in 2-cell profile, got:\n%s", singleSpace, frameWin)
		}
	}
	if !strings.Contains(frameWin, "🎖️ Hero Lifetime Milestones") {
		t.Errorf("Expected '🎖️ Hero Lifetime Milestones' with 1 space in 2-cell profile, got:\n%s", frameWin)
	}
}

func TestCompactNumberDisplaysInUI(t *testing.T) {
	thm := NewTheme("pastel")

	// 1. Treasury card with large numbers: wide vs narrow
	pSnapLarge := player.Snapshot{
		Name:         "Tester",
		Iron:         250000,
		Silver:       50000,
		Gold:         10000,
		NightCrystal: 5000,
		Ticket:       1200,
	}

	cardWide := strings.Join(thm.formatTreasuryCard(pSnapLarge, 120, 120), "\n")
	if !strings.Contains(cardWide, "250000 Iron") {
		t.Errorf("Expected wide treasury card to contain '250000 Iron', got:\n%s", cardWide)
	}

	cardNarrow := strings.Join(thm.formatTreasuryCard(pSnapLarge, 40, 40), "\n")
	if !strings.Contains(cardNarrow, "250k") {
		t.Errorf("Expected narrow treasury card to contain compact '250k', got:\n%s", cardNarrow)
	}

	// 2. Bars block with large HP and XP: wide vs narrow
	pSnapCombat := player.Snapshot{
		Level: 99,
		HP:    25000,
		MaxHP: 25000,
		XP:    5000000,
	}

	barsWide := thm.RenderBarsBlock(80, pSnapCombat, nil)
	hpLineWide := barsWide[0]
	if !strings.Contains(hpLineWide, "25000/25000") {
		t.Errorf("Expected wide bars to contain '25000/25000', got:\n%s", hpLineWide)
	}

	barsNarrow := thm.RenderBarsBlock(32, pSnapCombat, nil)
	hpLineNarrow := barsNarrow[0]
	xpLineNarrow := barsNarrow[1]
	if !strings.Contains(hpLineNarrow, "25k/25k") {
		t.Errorf("Expected narrow bars to compact HP to '25k/25k', got:\n%s", hpLineNarrow)
	}
	if !strings.Contains(xpLineNarrow, "5M/") {
		t.Errorf("Expected narrow bars to compact XP to '5M/', got:\n%s", xpLineNarrow)
	}

	// 3. Resources block with large resources: wide vs narrow
	resWide := thm.RenderResourcesBlock(80, pSnapLarge)
	if !strings.Contains(resWide[0], "250000 Iron") {
		t.Errorf("Expected wide resources block to show '250000 Iron', got:\n%s", resWide[0])
	}
	resNarrow := thm.RenderResourcesBlock(26, pSnapLarge)
	if !strings.Contains(resNarrow[0], "250k") {
		t.Errorf("Expected narrow resources block to show compact '250k', got:\n%s", resNarrow[0])
	}

	// 4. Upgrade cost layout: wide column vs compact column
	items := []UpgradeDisplayItem{
		{
			Level:    10,
			MaxLevel: 99,
			Cost:     player.UpgradeCost{Iron: 100000, Silver: 25000, Gold: 5000},
		},
	}
	layoutWide := thm.ComputeCostLayout(items, 110, 10)
	if layoutWide.UseCompactNums {
		t.Errorf("Expected wide cost column (110) not to use compact numbers")
	}
	formattedWide := thm.FormatCostAligned(items[0].Cost, items[0].Level, items[0].MaxLevel, layoutWide)
	if !strings.Contains(formattedWide, "100000") {
		t.Errorf("Expected wide formatted cost to contain '100000', got: %s", formattedWide)
	}

	layoutNarrow := thm.ComputeCostLayout(items, 50, 10)
	if !layoutNarrow.UseCompactNums {
		t.Errorf("Expected tight cost column (50) to use compact numbers")
	}
	formattedNarrow := thm.FormatCostAligned(items[0].Cost, items[0].Level, items[0].MaxLevel, layoutNarrow)
	if !strings.Contains(formattedNarrow, "100k") {
		t.Errorf("Expected tight formatted cost to contain '100k', got: %s", formattedNarrow)
	}
}

func TestFormatPrestigeMenuAndCasinoTheming(t *testing.T) {
	thm := NewTheme("pastel")
	sc := sorcery.DefaultCache()
	allSpells := sc.All()

	// Create a maxed player with prestige unlocked and levels matching the user screenshot
	p := player.CreateMaxedTestHero("AbyssalHero")
	p.SetSorceryCache(sc)
	snap := p.Snapshot()
	snap.Prestige = player.PrestigeUpgrades{
		MaxHP:      4,
		Hit:        2,
		Speed:      9, // Cost: 136 Crystals
		CritDamage: 2,
		AutoHealer: 1,
		Lifesteal:  0,
		DoubleHit:  2,
	}
	snap.Spells["earth_verdant_growth"] = sorcery.Progress{Unlocked: true, Level: 99}
	snap.Spells["earth_toxic_spores"] = sorcery.Progress{Unlocked: true, Level: 102}
	snap.Spells["fire_flame_dart"] = sorcery.Progress{Unlocked: true, Level: 101}
	snap.Spells["fire_pyroclasm"] = sorcery.Progress{Unlocked: true, Level: 101}
	snap.Spells["water_tidal_surge"] = sorcery.Progress{Unlocked: true, Level: 101}
	snap.Spells["water_ocean_embrace"] = sorcery.Progress{Unlocked: true, Level: 101}

	expectedSpeedCost := renderer.FormatCompactNumber(player.CalculatePrestigeUpgradeCost(9))

	for _, w := range []int{76, 80, 90, 100, 104, 110, 120} {
		frame := thm.FormatPrestigeMenu("v1.0.0", w, "", snap, allSpells, 12, 60)

		// 1. Ensure Attack Speed crystal cost (136) is never cut off to "13"
		if !strings.Contains(frame, expectedSpeedCost) {
			t.Errorf("[Width %d] Attack Speed prestige crystal cost (%s) was cut off in frame:\n%s", w, expectedSpeedCost, frame)
		}

		// 2. Ensure numbering badges [S1]..[S6] and ticket roll box are removed
		if strings.Contains(frame, "[S1]") || strings.Contains(frame, "Abyssal Lucky Ticket Roll") {
			t.Errorf("[Width %d] Expected [S1] numbering and Ticket Roll box to be removed from FormatPrestigeMenu:\n%s", w, frame)
		}

		// 3. Ensure simplified footer
		if !strings.Contains(frame, "Upgrade [→]") || strings.Contains(frame, "Transcend Spell [U]") {
			t.Errorf("[Width %d] Expected simplified footer with 'Upgrade [→]' in FormatPrestigeMenu:\n%s", w, frame)
		}

		// 4. Verify no line exceeds terminal width
		for idx, l := range strings.Split(frame, "\n") {
			if vis := renderer.VisibleLen(l); vis > w {
				t.Errorf("[Width %d] Line %d exceeds width (%d > %d): %q", w, idx, vis, w, l)
			}
		}
	}

	// Verify Abyssal Casino theming when prestige is unlocked
	abyssalCasino := thm.FormatCasinoMenu("v1.0.0", 90, "", snap, 0, 35)
	if !strings.Contains(abyssalCasino, "The Abyssal Casino") {
		t.Errorf("Expected 'The Abyssal Casino' when prestige is unlocked, got:\n%s", abyssalCasino)
	}
	if !strings.Contains(abyssalCasino, "Roll 1 Ticket") || !strings.Contains(abyssalCasino, "Roll ALL Tickets") {
		t.Errorf("Expected 'Roll 1 Ticket' and 'Roll ALL Tickets' in Abyssal Casino, got:\n%s", abyssalCasino)
	}
	if !strings.Contains(abyssalCasino, "10% Success") || !strings.Contains(abyssalCasino, "90% Fizzle") {
		t.Errorf("Expected 10%% Success / 90%% Fizzle in Abyssal Casino, got:\n%s", abyssalCasino)
	}
}

func TestIssueFixesHeightAndGroupingAndAchievementsCutoff(t *testing.T) {
	thm := NewTheme("pastel")
	eCache, err := enemy.LoadFromFS(resources.Seeds, "seeds/enemy.json")
	if err != nil {
		t.Fatalf("Failed to load enemy seeds: %v", err)
	}
	petCache, err := pet.LoadFromFS(resources.Seeds, "seeds/pet.json")
	if err != nil {
		t.Fatalf("Failed to load pet seeds: %v", err)
	}

	p := player.NewPlayerFromSave(player.SaveData{
		Base:  player.BaseStats{Name: "Hero105x60", CurrentZone: zone.ProsperingGrounds},
		Stats: player.CombatStats{Level: 99, MaxHP: 19850, HP: 19850},
		Upgrades: player.UpgradeLevels{
			MaxHP: 99, Hit: 99, HitChance: 99, Speed: 99,
			CritChance: 99, CritDamage: 99, AutoHealer: 99, Lifesteal: 99,
			DoubleHit: 99, XPBonus: 99, SpellPower: 99, SpellVamp: 99,
		},
		Meta: player.MetaStats{
			TotalDamageDealt:      184004,
			TotalSpellHealingDone: 79185,
			TotalSpellsCast:       50026,
			TotalSpellDamageDealt: 10387215,
			TotalXPGained:         50334755,
			TotalEnemiesDefeated:  500007,
			EnemyDefeats: map[string]int64{
				"boss_meadow_colossus":             1,
				"boss_grasslands_zephyr_chieftain": 1,
				"boss_forest_ancient":              1,
				"boss_cavern_golem":                1,
				"boss_crypt_lich":                  1,
				"boss_inferno_lord":                1,
				"boss_celestial_dragon":            1,
				"boss_abysm_harbinger":             1,
			},
		},
	})
	snap := p.Snapshot()

	// 1. Verify Achievement requirement does not cut off in 105x60
	achFrame, _ := thm.FormatAchievementsMenu("v1.0.0", 105, 60, 0, "", snap)
	for i, l := range strings.Split(achFrame, "\n") {
		vis := renderer.VisibleLen(l)
		if vis > 105 {
			t.Errorf("Achievement line %d exceeds terminal width (%d > 105): %s", i, vis, l)
		}
		clean := ansiPattern.ReplaceAllString(l, "")
		if strings.Contains(clean, "Progress:") && strings.Contains(clean, "DMG") {
			if !strings.Contains(clean, "req)") && !strings.Contains(clean, "req for") && !strings.Contains(clean, "needed") {
				t.Errorf("Expected requirement not to be cut off: %s", clean)
			}
		}
	}

	// 2. Verify Bestiary at 105x60 does not exceed 60 lines
	bestiaryFrame, totalBestiaryPages := thm.FormatBestiaryMenu("v1.0.0", 105, 60, 0, "", snap, eCache)
	bestiaryLines := strings.Split(bestiaryFrame, "\n")
	if len(bestiaryLines) > 60 {
		t.Errorf("Bestiary menu exceeds 60 lines (%d > 60) on 105x60 terminal", len(bestiaryLines))
	}
	if totalBestiaryPages < 2 {
		t.Errorf("Expected Bestiary to paginate on 105x60 terminal, got %d", totalBestiaryPages)
	}
	// Verify bottom bar and controls are intact in Bestiary
	if !strings.Contains(bestiaryFrame, "Tabs [Tab]") || !strings.Contains(bestiaryFrame, "Page [N/P]") {
		t.Errorf("Bestiary missing footer controls: %s", bestiaryFrame)
	}

	// 3. Verify Player Records at 105x60 does not exceed 60 lines and paginates into 2 pages
	recordsFrameP0, totalRecordsPages := thm.FormatPlayerStatsMenu("v1.0.0", 105, 60, 0, "", snap, eCache, petCache)
	recordsLinesP0 := strings.Split(recordsFrameP0, "\n")
	if len(recordsLinesP0) > 60 {
		t.Errorf("Player Records Page 0 exceeds 60 lines (%d > 60) on 105x60 terminal", len(recordsLinesP0))
	}
	if totalRecordsPages != 2 {
		t.Errorf("Expected Player Records to paginate into 2 pages at 105x60, got %d", totalRecordsPages)
	}
	recordsFrameP1, _ := thm.FormatPlayerStatsMenu("v1.0.0", 105, 60, 1, "", snap, eCache, petCache)
	recordsLinesP1 := strings.Split(recordsFrameP1, "\n")
	if len(recordsLinesP1) > 60 {
		t.Errorf("Player Records Page 1 exceeds 60 lines (%d > 60) on 105x60 terminal", len(recordsLinesP1))
	}
	if !strings.Contains(recordsFrameP1, "Sorcery Mastery") || !strings.Contains(recordsFrameP1, "Resource Economy") {
		t.Errorf("Page 1 missing expected headers: %s", recordsFrameP1)
	}

	// 4. Verify Spell order: All spells of the same school must be together (Earth, Fire, Water, Wind)
	sCache, err := sorcery.LoadFromFS(resources.Seeds, "seeds/sorcery.json")
	if err != nil {
		t.Fatalf("Failed to load sorcery seeds: %v", err)
	}
	allSpells := sCache.All()
	if len(allSpells) != 12 {
		t.Fatalf("Expected 12 spells, got %d", len(allSpells))
	}
	expectedOrder := []struct {
		id     string
		school sorcery.Element
	}{
		{"earth_verdant_growth", sorcery.Earth},
		{"earth_toxic_spores", sorcery.Earth},
		{"earth_seismic_slam", sorcery.Earth},
		{"fire_flame_dart", sorcery.Fire},
		{"fire_pyroclasm", sorcery.Fire},
		{"fire_combustion", sorcery.Fire},
		{"water_tidal_surge", sorcery.Water},
		{"water_ocean_embrace", sorcery.Water},
		{"water_glacial_grasp", sorcery.Water},
		{"wind_zephyr_flurry", sorcery.Wind},
		{"wind_tailwind_surge", sorcery.Wind},
		{"wind_feral_tempest", sorcery.Wind},
	}
	for i, exp := range expectedOrder {
		if allSpells[i].ID != exp.id || allSpells[i].School != exp.school {
			t.Errorf("Spell at index %d: expected %s (%s), got %s (%s)", i, exp.id, exp.school, allSpells[i].ID, allSpells[i].School)
		}
	}

	// 5. Verify Prestige menu displays ALL 12 spells including all 3 Wind spells without cutoff
	prestigeFrame := thm.FormatPrestigeMenu("v1.0.0", 105, "", snap, allSpells, 0, 60)
	for _, exp := range expectedOrder {
		sp, _ := sCache.Get(exp.id)
		if !strings.Contains(prestigeFrame, sp.Name) {
			t.Errorf("Prestige menu missing spell %q", sp.Name)
		}
	}
	prestigeLines := strings.Split(prestigeFrame, "\n")
	if len(prestigeLines) > 60 {
		t.Errorf("Prestige menu exceeds 60 lines (%d > 60) on 105x60 terminal", len(prestigeLines))
	}
	for _, windName := range []string{"Zephyr Flurry", "Tailwind Surge", "Feral Tempest"} {
		if !strings.Contains(prestigeFrame, windName) {
			t.Errorf("Prestige menu missing wind spell %q", windName)
		}
	}
}

func TestTabbyEmojiSpacing(t *testing.T) {
	origStd, origVS16, origExtA := renderer.DetectDefaultEmojiProfile()
	defer renderer.SetEmojiProfile(origStd, origVS16, origExtA)

	// Set Tabby profile: 2-cell standard, 1-cell VS-16, 1-cell Extended-A
	renderer.SetEmojiProfile(2, 1, 1)
	thm := NewTheme("pastel")
	p := player.NewPlayer("TabbyTester")
	snap := p.Snapshot()

	// 1. Total Resources block: Silver icon must be followed by 2 spaces under Tabby profile
	resLines := thm.RenderResourcesBlock(40, snap)
	if strings.Contains(resLines[0], "🪙0") {
		t.Errorf("Silver coin touching '0' in Total Resources block line 0: %s", resLines[0])
	}
	if !strings.Contains(resLines[0], "🪙  0 Silver") && !strings.Contains(resLines[0], "🪙  0") {
		t.Errorf("Expected '🪙  0' with 2 spaces in Total Resources line 0 under Tabby profile: %s", resLines[0])
	}

	// 2. Session Overview block: Silver loot must be followed by 2 spaces under Tabby profile
	sessLines := thm.RenderSessionBlock(40, snap, snap.Session)
	if strings.Contains(sessLines[1], "🪙0") {
		t.Errorf("Silver coin touching '0' in Session Overview block line 1: %s", sessLines[1])
	}
	if !strings.Contains(sessLines[1], "🪙  0") {
		t.Errorf("Expected '🪙  0' with 2 spaces in Session Overview line 1 under Tabby profile: %s", sessLines[1])
	}

	// 3. Clash Visualizer block: Clash Zone crossed swords must be followed by 2 spaces under Tabby profile
	waveHdr := thm.formatWaveHeader(80, nil)
	if strings.Contains(waveHdr, "⚔️Clash Zone") {
		t.Errorf("Crossed swords touching 'Clash Zone' in wave header: %s", waveHdr)
	}
	if !strings.Contains(waveHdr, "⚔️  Clash Zone") {
		t.Errorf("Expected '⚔️  Clash Zone' with 2 spaces in wave header under Tabby profile: %s", waveHdr)
	}

	// 4. Closest Upgrade block: Star icon must not touch READY under Tabby profile
	p.AddIron(500)
	snapAfford := p.Snapshot()
	upgLines := thm.RenderClosestUpgradeBlock(40, snapAfford)
	if strings.Contains(upgLines[0], "★READY") {
		t.Errorf("Star touching 'READY' in Closest Upgrade block line 0: %s", upgLines[0])
	}
	if !strings.Contains(upgLines[0], "★  READY") {
		t.Errorf("Expected '★  READY' with 2 spaces in Closest Upgrade line 0 under Tabby profile: %s", upgLines[0])
	}

	// 5. Equipped Sorcery block: Star icon must not touch READY under Tabby profile
	p.AddGemsByElement(sorcery.Earth, 100)
	_, _ = p.UnlockSorcery("earth_verdant_growth")
	p.EquipSorcery("earth_verdant_growth")
	_, _ = p.UpgradeSorcery("earth_verdant_growth")
	snapSorcery := p.Snapshot()
	sorcLines := thm.RenderSorceryBlock(50, snapSorcery)
	if strings.Contains(sorcLines[2], "★READY") || strings.Contains(sorcLines[2], "★UNLOCK") {
		t.Errorf("Star touching tag in Equipped Sorcery block line 2: %s", sorcLines[2])
	}
	if !strings.Contains(sorcLines[2], "★  ") {
		t.Errorf("Expected star with 2 spaces in Equipped Sorcery line 2 under Tabby profile: %s", sorcLines[2])
	}
}

func TestSubmenuTopBarWideGrowth(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("WideTester")
	p.AddXP(500)
	snap := p.Snapshot()

	foe := &enemy.Snapshot{
		Name:      "Bristleback Urchin",
		CurrentHP: 50,
		MaxHP:     100,
	}
	longCombatEvent := "🗡️  [WideTester → Bristleback Urchin] Hit 31 dmg (+1 HP) (19 HP left)"

	// Test across growing terminal widths
	widths := []int{80, 100, 120, 140, 160}
	for _, w := range widths {
		topBar := thm.FormatSubmenuTopBar("v1.0.0", w, snap, foe, longCombatEvent)

		// Every line must remain within terminal width w
		lines := strings.Split(topBar, "\n")
		for idx, l := range lines {
			vis := renderer.VisibleLen(l)
			if vis > w {
				t.Errorf("[Width %d Line %d] Line visible length %d exceeds width %d: %q", w, idx, vis, w, l)
			}
		}

		// On wide screens (140+), the long combat event should fit completely without truncation
		if w >= 140 && !strings.Contains(topBar, "(19 HP left)") {
			t.Errorf("[Width %d] Expected complete combat event '(19 HP left)' in top bar, got:\n%s", w, topBar)
		}
	}
}

func TestSorcerySpellbookUnifiedCostsAndCombustionUpgrade(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayer("CombustionTester")
	sc := sorcery.NewCache(sorcery.DefaultSpells())
	p.SetSorceryCache(sc)
	allSpells := sc.All()

	// Give enough gems to unlock Combustion, level it up to 4, and afford level 5
	p.AddGemsByElement(sorcery.Fire, 100)
	p.AddGemsByElement(sorcery.Earth, 100)
	ok, msg := p.UnlockSorcery("fire_combustion")
	if !ok {
		t.Fatalf("Unlock Combustion failed: %s", msg)
	}
	p.EquipSorcery("fire_combustion")
	// Level up Combustion to level 4
	p.UpgradeSorcery("fire_combustion") // Lvl 2
	p.UpgradeSorcery("fire_combustion") // Lvl 3
	p.UpgradeSorcery("fire_combustion") // Lvl 4

	snap := p.Snapshot()

	// 1. Verify on a 100-col terminal (like the user's test terminal)
	frame100 := thm.FormatSorceryMenu("v1.0.0", 100, "", snap, allSpells, 5, 35)

	// Combustion line must include upgrade text and not be missing
	var combustionLine string
	for _, l := range strings.Split(frame100, "\n") {
		if strings.Contains(l, "Combustion") && strings.Contains(l, "Lvl  4/99") {
			combustionLine = l
			break
		}
	}
	if combustionLine == "" {
		t.Fatalf("Could not find Combustion line in menu:\n%s", frame100)
	}

	// Upgrade text [ Upgrade → ] or [ Upgrade ] must be present (was previously missing)
	if !strings.Contains(combustionLine, "[ Upgrade") {
		t.Errorf("Expected upgrade action text on equipped Combustion row, got: %q", combustionLine)
	}

	// On a 110-col terminal, both upgrade and unequip actions must fit
	frame110 := thm.FormatSorceryMenu("v1.0.0", 110, "", snap, allSpells, 5, 35)
	var combustionLine110 string
	for _, l := range strings.Split(frame110, "\n") {
		if strings.Contains(l, "Combustion") && strings.Contains(l, "Lvl  4/99") {
			combustionLine110 = l
			break
		}
	}
	if !strings.Contains(combustionLine110, "[ Upgrade") || !strings.Contains(combustionLine110, "Unequip") {
		t.Errorf("Expected both upgrade and unequip action badges at 110 cols, got: %q", combustionLine110)
	}

	// Unified cost formatting: Next: 10 🔥 Gems (with emoji and Gems)
	if !strings.Contains(combustionLine, "Next: 10") || !strings.Contains(combustionLine, "🔥") || !strings.Contains(combustionLine, "Gems") {
		t.Errorf("Expected unified 'Next: 10 🔥 Gems' in Combustion row, got: %q", combustionLine)
	}

	// Unlocked spell row check (e.g. Flame Dart or Verdant Growth)
	if !strings.Contains(frame100, "Next:") || !strings.Contains(frame100, "Gems") {
		t.Errorf("Expected Next upgrade with Gems in spellbook:\n%s", frame100)
	}

	// Locked spell row check (e.g. Pyroclasm, Seismic Slam)
	if !strings.Contains(frame100, "Unlock:") || !strings.Contains(frame100, "Gems") {
		t.Errorf("Expected unified 'Unlock: <cost> <icon> Gems' for locked spells:\n%s", frame100)
	}

	// 2. Width overflow check across 75, 85, 100, 120, 140
	for _, w := range []int{75, 85, 100, 120, 140} {
		f := thm.FormatSorceryMenu("v1.0.0", w, "", snap, allSpells, 5, 35)
		for idx, l := range strings.Split(f, "\n") {
			vis := renderer.VisibleLen(l)
			if vis > w {
				t.Errorf("[Width %d Line %d] Line visible length %d exceeds %d: %q", w, idx, vis, w, l)
			}
		}
	}
}

func TestHeightAwarePaginationAcrossUpgradeAndSpellMenus(t *testing.T) {
	thm := NewTheme("pastel")
	sc := sorcery.NewCache(sorcery.DefaultSpells())
	allSpells := sc.All()
	pc, err := pet.LoadFromFS(resources.Seeds, "seeds/pet.json")
	if err != nil {
		t.Fatalf("Failed to load pet seeds: %v", err)
	}
	allPets := pc.All()

	p := player.CreateMaxedTestHero("PageTester")
	p.SetSorceryCache(sc)
	p.SetPetCache(pc)
	snap := p.Snapshot()

	countLines := func(frame string) int {
		trimmed := strings.TrimRight(frame, "\n")
		if trimmed == "" {
			return 0
		}
		return len(strings.Split(trimmed, "\n"))
	}

	// 1. Sorcery Spellbook at 87x50 (user screenshot dimensions)
	sorceryP1 := thm.FormatSorceryMenu("v1.0.0", 87, "", snap, allSpells, 0, 50)
	if lines := countLines(sorceryP1); lines > 50 {
		t.Errorf("Sorcery menu at 87x50 exceeded terminal height: %d > 50\n%s", lines, sorceryP1)
	}
	if !strings.Contains(sorceryP1, "Elemental Spellbook (Page 1/2)") {
		t.Errorf("Expected 'Elemental Spellbook (Page 1/2)' on 87x50 Page 1, got:\n%s", sorceryP1)
	}
	if !strings.Contains(sorceryP1, "Page 1/2 [N/P]") || !strings.Contains(sorceryP1, "Back to Logs [Esc]") {
		t.Errorf("Expected bottom bar with 'Page 1/2 [N/P]' and 'Back to Logs [Esc]' on 87x50 Page 1:\n%s", sorceryP1)
	}

	nextSpellIdx := thm.StepPage(0, 1, len(allSpells)-1)
	if nextSpellIdx <= 0 {
		t.Fatalf("Expected StepPage(0, 1) to advance to Page 2, got %d", nextSpellIdx)
	}
	sorceryP2 := thm.FormatSorceryMenu("v1.0.0", 87, "", snap, allSpells, nextSpellIdx, 50)
	if lines := countLines(sorceryP2); lines > 50 {
		t.Errorf("Sorcery menu Page 2 at 87x50 exceeded terminal height: %d > 50\n%s", lines, sorceryP2)
	}
	if !strings.Contains(sorceryP2, "Feral Tempest") || !strings.Contains(sorceryP2, "Elemental Spellbook (Page 2/2)") {
		t.Errorf("Expected 'Feral Tempest' and 'Elemental Spellbook (Page 2/2)' on Page 2:\n%s", sorceryP2)
	}

	// 2. Permanent Upgrades Menu at 80x35 and compact 80x26 (row-chunking floor)
	upg35 := thm.FormatUpgradesMenu("v1.0.0", 80, "", snap, 0, 35)
	if lines := countLines(upg35); lines > 35 {
		t.Errorf("FormatUpgradesMenu at 80x35 exceeded terminal height: %d > 35\n%s", lines, upg35)
	}
	if !strings.Contains(upg35, "[N/P]") || !strings.Contains(upg35, "Back to Logs [Esc]") {
		t.Errorf("Expected pagination indicator and bottom bar in FormatUpgradesMenu at 80x35:\n%s", upg35)
	}
	smeltIdx := thm.StepPage(0, 1, 15)
	upg35P2 := thm.FormatUpgradesMenu("v1.0.0", 80, "", snap, smeltIdx, 35)
	if !strings.Contains(upg35P2, "The Smelter") || !strings.Contains(upg35P2, "The Lucky Casino") {
		t.Errorf("Expected Page 2 of FormatUpgradesMenu at 80x35 to show The Smelter and The Lucky Casino:\n%s", upg35P2)
	}

	upg26 := thm.FormatUpgradesMenu("v1.0.0", 80, "", snap, 0, 26)
	if lines := countLines(upg26); lines > 26 {
		t.Errorf("FormatUpgradesMenu at 80x26 exceeded terminal height: %d > 26\n%s", lines, upg26)
	}
	if !strings.Contains(upg26, "Max Health") || strings.Contains(upg26, "Spell Vamp") {
		t.Errorf("Expected row-sliced Permanent Upgrades card at 80x26 (Max Health on Page 1, Spell Vamp on Page 2), got:\n%s", upg26)
	}
	upg26P2Idx := thm.StepPage(0, 1, 15)
	upg26P2 := thm.FormatUpgradesMenu("v1.0.0", 80, "", snap, upg26P2Idx, 26)
	if !strings.Contains(upg26P2, "Spell Vamp") {
		t.Errorf("Expected Page 2 of FormatUpgradesMenu at 80x26 to show Spell Vamp, got:\n%s", upg26P2)
	}

	// 3. Abyssal Prestige Menu at 87x50 and 80x35
	pres50 := thm.FormatPrestigeMenu("v1.0.0", 87, "", snap, allSpells, 0, 50)
	if lines := countLines(pres50); lines > 50 {
		t.Errorf("FormatPrestigeMenu at 87x50 exceeded terminal height: %d > 50\n%s", lines, pres50)
	}
	if !strings.Contains(pres50, "[N/P]") || !strings.Contains(pres50, "Back to Logs [Esc]") {
		t.Errorf("Expected pagination controls and bottom bar in FormatPrestigeMenu at 87x50:\n%s", pres50)
	}

	// 4. Pet Roster, Pet Upgrades, and Pet Abyssal at 80x35
	petRoster35 := thm.FormatPetMenu("v1.0.0", 80, "", snap, allPets, 100.0, 0, 35)
	if lines := countLines(petRoster35); lines > 35 {
		t.Errorf("FormatPetMenu at 80x35 exceeded terminal height: %d > 35\n%s", lines, petRoster35)
	}
	petUpg35 := thm.FormatPetUpgradesMenu("v1.0.0", 80, "", snap, 0, 35)
	if lines := countLines(petUpg35); lines > 35 {
		t.Errorf("FormatPetUpgradesMenu at 80x35 exceeded terminal height: %d > 35\n%s", lines, petUpg35)
	}
	petAbyssal35 := thm.FormatPetAbyssalMenu("v1.0.0", 80, "", snap, 0, 35)
	if lines := countLines(petAbyssal35); lines > 35 {
		t.Errorf("FormatPetAbyssalMenu at 80x35 exceeded terminal height: %d > 35\n%s", lines, petAbyssal35)
	}
}

func TestFormatZoneMenuGemEmojis(t *testing.T) {
	thm := NewTheme("pastel")
	p := player.NewPlayerFromSave(player.SaveData{
		Base:  player.BaseStats{Name: "GemFarmer", CurrentZone: zone.EnigmaticAbysm},
		Stats: player.CombatStats{Level: 99, MaxHP: 1000, HP: 1000},
	})
	snap := p.Snapshot()
	zones := zone.AllZones

	menu := thm.FormatZoneMenu("v1.0.0", 120, "", snap, zones, 9)
	clean := ansiPattern.ReplaceAllString(menu, "")

	expectedChecks := []struct {
		zoneName string
		emojis   []string
	}{
		{"Prospering Grounds", []string{"🪨"}},
		{"Whispering Grasslands", []string{"🌪️"}},
		{"Dark Forest", []string{"🪨"}},
		{"Sunken Dungeon", []string{"💧", "🪨"}},
		{"Gladiator Arena", []string{"🔥"}},
		{"Cosmos Canyon", []string{"🌪️", "🔥"}},
		{"Polar Desert", []string{"💧", "🌪️"}},
		{"Coral Jungle", []string{"💧"}},
		{"Susurrous Cave", []string{"🔥", "🌪️"}},
		{"Enigmatic Abysm", []string{"🪨", "🔥", "💧", "🌪️"}},
	}

	lines := strings.Split(clean, "\n")
	for _, chk := range expectedChecks {
		found := false
		for _, line := range lines {
			if strings.Contains(line, chk.zoneName) {
				found = true
				for _, emoji := range chk.emojis {
					if !strings.Contains(line, emoji) {
						t.Errorf("Expected zone line %q to contain gem emoji %q", line, emoji)
					}
				}
			}
		}
		if !found {
			t.Errorf("Expected to find zone %q in menu", chk.zoneName)
		}
	}

	// Verify no line overflows width even on narrow 60-col terminal with Enigmatic Abysm selected
	narrow := thm.FormatZoneMenu("v1.0.0", 60, "", snap, zones, 9)
	for i, line := range strings.Split(narrow, "\n") {
		if w := renderer.VisibleLen(line); w > 60 {
			t.Errorf("Narrow zone menu line %d exceeded width 60 (%d): %q", i, w, line)
		}
	}
}

func TestFormatWaitingForInputIteratesColor(t *testing.T) {
	prevNoColor := color.NoColor
	color.NoColor = false
	defer func() { color.NoColor = prevNoColor }()

	thm := NewTheme("pastel")
	t0 := time.UnixMilli(0)
	t1 := time.UnixMilli(150)

	s0 := thm.FormatWaitingForInput(80, t0)
	s1 := thm.FormatWaitingForInput(80, t1)

	clean0 := ansiPattern.ReplaceAllString(s0, "")
	clean1 := ansiPattern.ReplaceAllString(s1, "")
	if !strings.Contains(clean0, "Waiting for input...") || !strings.Contains(clean1, "Waiting for input...") {
		t.Errorf("Expected 'Waiting for input...' text in both frames, got %q and %q", clean0, clean1)
	}
	if renderer.VisibleLen(s0) != 80 {
		t.Errorf("Expected centered width 80, got %d", renderer.VisibleLen(s0))
	}
	if s0 == s1 {
		t.Errorf("Expected iterating color wave to produce different ANSI output across 150ms ticks")
	}

	// FormatBottomStatus shows status message when non-empty and waiting indicator when empty
	statusOut := thm.FormatBottomStatus("Saved!", 80)
	if !strings.Contains(ansiPattern.ReplaceAllString(statusOut, ""), "Saved!") {
		t.Errorf("Expected status message in FormatBottomStatus, got %q", statusOut)
	}
	idleOut := thm.FormatBottomStatus("", 80)
	if !strings.Contains(ansiPattern.ReplaceAllString(idleOut, ""), "Waiting for input...") {
		t.Errorf("Expected waiting indicator in FormatBottomStatus when idle, got %q", idleOut)
	}

	// Toggling ColorWaveDisabled disables animation for both WaitingForInput and FormatRainbow/logo
	thm.ColorWaveDisabled = true
	disabled0 := thm.FormatWaitingForInput(80, t0)
	disabled1 := thm.FormatWaitingForInput(80, t1)
	if disabled0 != disabled1 {
		t.Errorf("Expected static output when ColorWaveDisabled is true, got %q != %q", disabled0, disabled1)
	}
	if thm.colorWavePhase(t1) != 0 {
		t.Errorf("Expected colorWavePhase to be 0 when ColorWaveDisabled is true, got %d", thm.colorWavePhase(t1))
	}

	// Config Tab 1 displays the Animated Color Wave toggle state
	p := player.NewPlayer("ConfigTester")
	cfgOn := thm.FormatConfigMenu("v1.0.0", 80, 1, "", "pastel", player.DefaultLogFilterConfig(), p.Snapshot())
	if !strings.Contains(ansiPattern.ReplaceAllString(cfgOn, ""), "Animated Color Wave: [● ON]") {
		t.Errorf("Expected Animated Color Wave ON indicator in Config Tab 1:\n%s", ansiPattern.ReplaceAllString(cfgOn, ""))
	}
	p.SetColorWaveEnabled(false)
	cfgOff := thm.FormatConfigMenu("v1.0.0", 80, 1, "", "pastel", player.DefaultLogFilterConfig(), p.Snapshot())
	if !strings.Contains(ansiPattern.ReplaceAllString(cfgOff, ""), "Animated Color Wave: [○ OFF]") {
		t.Errorf("Expected Animated Color Wave OFF indicator in Config Tab 1:\n%s", ansiPattern.ReplaceAllString(cfgOff, ""))
	}
}





