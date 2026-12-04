package save

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"sneeder/pkg/player"
	"sneeder/pkg/sorcery"
)

func TestSaveAndLoad(t *testing.T) {
	tempDir := t.TempDir()
	mgr := NewManager(tempDir)

	p := player.NewPlayer("Tester")
	p.AddSilver(500)
	p.AddPlayTime(42 * time.Minute)

	// Save to slot 1
	err := mgr.SaveAtomic(1, p)
	if err != nil {
		t.Fatalf("SaveAtomic failed: %v", err)
	}

	// Verify file exists
	savePath := mgr.GetSavePath(1)
	if _, err := os.Stat(savePath); os.IsNotExist(err) {
		t.Fatalf("Save file was not created at %s", savePath)
	}

	// Load from slot 1
	loaded, err := mgr.LoadFromFile(1)
	if err != nil {
		t.Fatalf("LoadFromFile failed: %v", err)
	}

	snapOriginal := p.Snapshot()
	snapLoaded := loaded.Snapshot()

	if snapLoaded.Name != snapOriginal.Name {
		t.Errorf("Name mismatch: got %s, want %s", snapLoaded.Name, snapOriginal.Name)
	}
	if snapLoaded.Silver != snapOriginal.Silver {
		t.Errorf("Silver mismatch: got %d, want %d", snapLoaded.Silver, snapOriginal.Silver)
	}
	if snapLoaded.Metadata.LastSaved.IsZero() {
		t.Errorf("Expected snapLoaded.Metadata.LastSaved to be non-zero after SaveAtomic")
	}
	if snapOriginal.Metadata.LastSaved.IsZero() {
		t.Errorf("Expected snapOriginal.Metadata.LastSaved to be non-zero after SaveAtomic")
	}
}

func TestScanSaveSlots(t *testing.T) {
	tempDir := t.TempDir()
	mgr := NewManager(tempDir)

	// Initially all 3 slots should be empty
	initialSlots := mgr.ScanSaveSlots()
	if len(initialSlots) != MaxSaveSlots {
		t.Fatalf("Expected %d slots, got %d", MaxSaveSlots, len(initialSlots))
	}
	for _, s := range initialSlots {
		if s.Exists {
			t.Errorf("Slot %d should not exist initially", s.Slot)
		}
	}

	// Save into Slot 2
	p := player.NewPlayer("SlotTwoHero")
	if err := mgr.SaveAtomic(2, p); err != nil {
		t.Fatalf("Failed to save into slot 2: %v", err)
	}

	// Scan again
	slots := mgr.ScanSaveSlots()
	if slots[0].Exists || slots[2].Exists {
		t.Errorf("Slot 1 and 3 should be empty")
	}
	if !slots[1].Exists {
		t.Fatalf("Slot 2 should exist")
	}
	if slots[1].Name != "SlotTwoHero" {
		t.Errorf("Slot 2 name = %s, want SlotTwoHero", slots[1].Name)
	}
	if slots[1].CompletionPct <= 0.0 || slots[1].CompletionPct > 100.0 {
		t.Errorf("Expected positive CompletionPct in scan preview, got %f", slots[1].CompletionPct)
	}
}

func TestDynamicSaveSlotGrowth(t *testing.T) {
	tempDir := t.TempDir()
	mgr := NewManager(tempDir)

	// 1. Initially empty: shows exactly 3 slots
	s0 := mgr.ScanSaveSlots()
	if len(s0) != 3 {
		t.Fatalf("Expected 3 initial slots, got %d", len(s0))
	}
	for i, s := range s0 {
		if s.Exists || s.Slot != i+1 {
			t.Errorf("Slot %d mismatch: %+v", i+1, s)
		}
	}

	// 2. Save into slot 1: still 3 slots
	_ = mgr.SaveAtomic(1, player.NewPlayer("Hero1"))
	s1 := mgr.ScanSaveSlots()
	if len(s1) != 3 || !s1[0].Exists || s1[1].Exists || s1[2].Exists {
		t.Fatalf("Expected 3 slots with slot 1 occupied, got %+v", s1)
	}

	// 3. Save into slot 2: still 3 slots
	_ = mgr.SaveAtomic(2, player.NewPlayer("Hero2"))
	s2 := mgr.ScanSaveSlots()
	if len(s2) != 3 || !s2[0].Exists || !s2[1].Exists || s2[2].Exists {
		t.Fatalf("Expected 3 slots with slots 1 & 2 occupied, got %+v", s2)
	}

	// 4. Save into slot 3: naturally grows to 4 slots!
	_ = mgr.SaveAtomic(3, player.NewPlayer("Hero3"))
	s3 := mgr.ScanSaveSlots()
	if len(s3) != 4 {
		t.Fatalf("Expected 4 slots after filling slot 3, got %d", len(s3))
	}
	if !s3[0].Exists || !s3[1].Exists || !s3[2].Exists {
		t.Errorf("Slots 1-3 should all exist")
	}
	if s3[3].Exists || s3[3].Slot != 4 {
		t.Errorf("Slot 4 should be empty and available for creation: %+v", s3[3])
	}

	// 5. Save into slot 4: naturally grows to 5 slots!
	_ = mgr.SaveAtomic(4, player.NewPlayer("Hero4"))
	s4 := mgr.ScanSaveSlots()
	if len(s4) != 5 {
		t.Fatalf("Expected 5 slots after filling slot 4, got %d", len(s4))
	}
	if !s4[3].Exists || s4[4].Exists || s4[4].Slot != 5 {
		t.Errorf("Slot 5 should be empty and available: %+v", s4[4])
	}

	// 6. Delete slot 4: shrinks back to 4 slots!
	_ = mgr.DeleteSave(4)
	sAfterDel4 := mgr.ScanSaveSlots()
	if len(sAfterDel4) != 4 {
		t.Fatalf("Expected 4 slots after deleting slot 4, got %d", len(sAfterDel4))
	}
	if sAfterDel4[3].Exists {
		t.Errorf("Slot 4 should now be empty after deletion")
	}

	// 7. Delete slot 3: shrinks back to minimum 3 slots!
	_ = mgr.DeleteSave(3)
	sAfterDel3 := mgr.ScanSaveSlots()
	if len(sAfterDel3) != 3 {
		t.Fatalf("Expected 3 slots after deleting slot 3, got %d", len(sAfterDel3))
	}
}

func TestCorruptSaveFile(t *testing.T) {
	tempDir := t.TempDir()
	mgr := NewManager(tempDir)

	// Write invalid JSON to slot 1
	badFilePath := mgr.GetSavePath(1)
	if err := os.WriteFile(badFilePath, []byte("{not valid json!"), 0o644); err != nil {
		t.Fatalf("Failed to write corrupt test file: %v", err)
	}

	slots := mgr.ScanSaveSlots()
	if !slots[0].Exists || !slots[0].IsCorrupt {
		t.Errorf("Expected slot 1 to be Exists=true and IsCorrupt=true, got %+v", slots[0])
	}

	// Attempting to load should return an error
	_, err := mgr.LoadFromFile(1)
	if err == nil {
		t.Errorf("Expected error loading corrupted file, but got nil")
	}
}

func TestDeleteSave(t *testing.T) {
	tempDir := t.TempDir()
	mgr := NewManager(tempDir)

	p := player.NewPlayer("Doomed")
	if err := mgr.SaveAtomic(3, p); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// Create backup file as well
	bakFile := filepath.Join(tempDir, "save_slot_3.json.bak")
	_ = os.WriteFile(bakFile, []byte("backup"), 0o644)

	// Delete
	if err := mgr.DeleteSave(3); err != nil {
		t.Fatalf("DeleteSave failed: %v", err)
	}

	// Verify both primary and backup are gone
	if _, err := os.Stat(mgr.GetSavePath(3)); !os.IsNotExist(err) {
		t.Errorf("Save file still exists after DeleteSave")
	}
	if _, err := os.Stat(bakFile); !os.IsNotExist(err) {
		t.Errorf("Backup file still exists after DeleteSave")
	}
}

func TestTamperedSaveFile(t *testing.T) {
	tempDir := t.TempDir()
	mgr := NewManager(tempDir)

	p := player.NewPlayer("LegitHero")
	p.AddSilver(500)

	// Save to slot 1
	if err := mgr.SaveAtomic(1, p); err != nil {
		t.Fatalf("SaveAtomic failed: %v", err)
	}

	savePath := mgr.GetSavePath(1)
	origBytes, err := os.ReadFile(savePath)
	if err != nil {
		t.Fatalf("Failed to read save file: %v", err)
	}

	// Subtest 1: Altering resources (silver)
	t.Run("TamperSilver", func(t *testing.T) {
		tampered := strings.Replace(string(origBytes), `"silver": 500`, `"silver": 999999`, 1)
		if tampered == string(origBytes) {
			t.Fatalf("Failed to tamper silver in test string")
		}
		if err := os.WriteFile(savePath, []byte(tampered), 0o644); err != nil {
			t.Fatalf("Failed to write tampered file: %v", err)
		}

		slots := mgr.ScanSaveSlots()
		if !slots[0].Exists || !slots[0].IsCorrupt {
			t.Errorf("Expected ScanSaveSlots to flag slot 1 as corrupt after silver tampering")
		}

		_, err = mgr.LoadFromFile(1)
		if err == nil {
			t.Errorf("Expected LoadFromFile to fail on tampered silver, got nil")
		}
	})

	// Subtest 2: Altering level
	t.Run("TamperLevel", func(t *testing.T) {
		tampered := strings.Replace(string(origBytes), `"level": 1`, `"level": 99`, 1)
		if tampered == string(origBytes) {
			t.Fatalf("Failed to tamper level in test string")
		}
		if err := os.WriteFile(savePath, []byte(tampered), 0o644); err != nil {
			t.Fatalf("Failed to write tampered file: %v", err)
		}

		slots := mgr.ScanSaveSlots()
		if !slots[0].Exists || !slots[0].IsCorrupt {
			t.Errorf("Expected ScanSaveSlots to flag slot 1 as corrupt after level tampering")
		}

		_, err = mgr.LoadFromFile(1)
		if err == nil {
			t.Errorf("Expected LoadFromFile to fail on tampered level, got nil")
		}
	})

	// Subtest 3: Altering checksum
	t.Run("TamperChecksum", func(t *testing.T) {
		tampered := strings.Replace(string(origBytes), `"checksum": "`, `"checksum": "badc0de`, 1)
		if tampered == string(origBytes) {
			t.Fatalf("Failed to tamper checksum in test string")
		}
		if err := os.WriteFile(savePath, []byte(tampered), 0o644); err != nil {
			t.Fatalf("Failed to write tampered file: %v", err)
		}

		slots := mgr.ScanSaveSlots()
		if !slots[0].Exists || !slots[0].IsCorrupt {
			t.Errorf("Expected ScanSaveSlots to flag slot 1 as corrupt after checksum tampering")
		}

		_, err = mgr.LoadFromFile(1)
		if err == nil {
			t.Errorf("Expected LoadFromFile to fail on tampered checksum, got nil")
		}
	})

	// Subtest 4: Missing checksum
	t.Run("MissingChecksum", func(t *testing.T) {
		// Restore valid original, then remove checksum line
		lines := strings.Split(string(origBytes), "\n")
		var noChecksumLines []string
		for _, l := range lines {
			if !strings.Contains(l, `"checksum"`) {
				noChecksumLines = append(noChecksumLines, l)
			}
		}
		noChecksum := strings.Join(noChecksumLines, "\n")
		// remove possible trailing comma before closing brace
		noChecksum = strings.Replace(noChecksum, ",\n}", "\n}", 1)

		if err := os.WriteFile(savePath, []byte(noChecksum), 0o644); err != nil {
			t.Fatalf("Failed to write no-checksum file: %v", err)
		}

		slots := mgr.ScanSaveSlots()
		if !slots[0].Exists || !slots[0].IsCorrupt {
			t.Errorf("Expected ScanSaveSlots to flag slot 1 as corrupt when checksum is missing")
		}

		_, err = mgr.LoadFromFile(1)
		if err == nil {
			t.Errorf("Expected LoadFromFile to fail when checksum is missing, got nil")
		}
	})
}

func TestCustomSaltMismatch(t *testing.T) {
	tempDir := t.TempDir()
	mgr1 := NewManager(tempDir)
	mgr1.Salt = "salt-alpha"

	mgr2 := NewManager(tempDir)
	mgr2.Salt = "salt-beta"

	p := player.NewPlayer("SaltHero")
	if err := mgr1.SaveAtomic(1, p); err != nil {
		t.Fatalf("SaveAtomic with salt-alpha failed: %v", err)
	}

	// mgr1 should load it fine
	if _, err := mgr1.LoadFromFile(1); err != nil {
		t.Fatalf("mgr1 failed to load its own save: %v", err)
	}

	// mgr2 with different salt should flag it as corrupt and fail to load
	slots := mgr2.ScanSaveSlots()
	if !slots[0].Exists || !slots[0].IsCorrupt {
		t.Errorf("Expected mgr2 to treat salt-alpha save as corrupt")
	}

	if _, err := mgr2.LoadFromFile(1); err == nil {
		t.Errorf("Expected mgr2 LoadFromFile to fail due to salt mismatch, got nil")
	}
}

func TestSaveAndLoadSorceryState(t *testing.T) {
	tempDir := t.TempDir()
	mgr := NewManager(tempDir)

	sc := sorcery.NewCache(sorcery.DefaultSpells())
	p := player.NewPlayer("ArchmageSaveTester")
	p.SetSorceryCache(sc)
	p.AddGemsByElement(sorcery.Earth, 150)
	p.AddGemsByElement(sorcery.Fire, 80)
	p.AddGemsByElement(sorcery.Water, 40)
	p.AddGemsByElement(sorcery.Wind, 95)

	ok, msg := p.UnlockSorcery("earth_verdant_growth")
	if !ok {
		t.Fatalf("UnlockSorcery failed: %s", msg)
	}

	if err := mgr.SaveAtomic(1, p); err != nil {
		t.Fatalf("SaveAtomic failed: %v", err)
	}

	loadedPlayer, err := mgr.LoadFromFile(1)
	if err != nil {
		t.Fatalf("LoadFromFile failed: %v", err)
	}

	snap := loadedPlayer.Snapshot()
	if snap.Gems.Earth != 125 { // 150 - 25 unlock cost
		t.Errorf("Expected 125 Earth gems, got %d", snap.Gems.Earth)
	}
	if snap.Gems.Fire != 80 {
		t.Errorf("Expected 80 Fire gems, got %d", snap.Gems.Fire)
	}
	if snap.Gems.Water != 40 {
		t.Errorf("Expected 40 Water gems, got %d", snap.Gems.Water)
	}
	if snap.Gems.Wind != 95 {
		t.Errorf("Expected 95 Wind gems, got %d", snap.Gems.Wind)
	}
	if snap.EquippedSorcery != "earth_verdant_growth" {
		t.Errorf("Expected equipped sorcery earth_verdant_growth, got %s", snap.EquippedSorcery)
	}
	prog := snap.GetSorceryProgress("earth_verdant_growth")
	if !prog.Unlocked || prog.Level != 1 {
		t.Errorf("Expected unlocked Lv 1 earth_verdant_growth, got Unlocked=%v Level=%d", prog.Unlocked, prog.Level)
	}
}

func TestScanSaveSlotsExtendedAnalysis(t *testing.T) {
	tempDir := t.TempDir()
	mgr := NewManager(tempDir)

	// Slot 1: Fresh hero with custom stats, pet, and sorcery
	sc := sorcery.NewCache(sorcery.DefaultSpells())
	p := player.NewPlayer("AnalystHero")
	p.SetSorceryCache(sc)
	p.AddIron(1200)
	p.AddSilver(350)
	p.AddGold(42)
	p.AddTicket(3)
	p.AddGemsByElement(sorcery.Earth, 60)
	_, _ = p.UnlockSorcery("earth_verdant_growth")
	p.RecordEnemyDefeat("goblin_scout")
	p.AddPlayTime(95 * time.Minute)
	if err := mgr.SaveAtomic(1, p); err != nil {
		t.Fatalf("SaveAtomic slot 1 failed: %v", err)
	}

	// Slot 2: Maxed Test Hero (prestige unlocked, full progression)
	maxHero := player.CreateMaxedTestHero("Transcended Sneed")
	if err := mgr.SaveAtomic(2, maxHero); err != nil {
		t.Fatalf("SaveAtomic slot 2 failed: %v", err)
	}

	slots := mgr.ScanSaveSlots()
	if len(slots) < 3 {
		t.Fatalf("Expected at least 3 slots, got %d", len(slots))
	}

	s1 := slots[0]
	if !s1.Exists || s1.Name != "AnalystHero" {
		t.Fatalf("Slot 1 unexpected: %+v", s1)
	}
	if s1.CurrentZoneName != "Prospering Grounds" {
		t.Errorf("Expected Slot 1 CurrentZoneName = Prospering Grounds, got %q", s1.CurrentZoneName)
	}
	if s1.ZonesUnlocked < 1 || s1.ZonesTotal < 1 {
		t.Errorf("Expected positive zone counts, got %d/%d", s1.ZonesUnlocked, s1.ZonesTotal)
	}
	if s1.MaxHP <= 0 || s1.Hit <= 0 || s1.Interval <= 0 {
		t.Errorf("Expected positive combat stats, got HP=%d Hit=%d Interval=%v", s1.MaxHP, s1.Hit, s1.Interval)
	}
	if s1.Iron != 1200 || s1.Silver != 350 || s1.Gold != 42 || s1.Ticket != 3 {
		t.Errorf("Resource mismatch: Iron=%d Silver=%d Gold=%d Ticket=%d", s1.Iron, s1.Silver, s1.Gold, s1.Ticket)
	}
	if s1.EquippedSorceryName == "" || s1.EquippedSorceryLevel != 1 {
		t.Errorf("Expected equipped sorcery details, got name=%q lvl=%d", s1.EquippedSorceryName, s1.EquippedSorceryLevel)
	}
	if s1.BestiaryDiscovered < 1 || s1.BestiaryTotal == 0 {
		t.Errorf("Expected bestiary stats, got %d/%d", s1.BestiaryDiscovered, s1.BestiaryTotal)
	}
	if s1.UpgradesMax == 0 || s1.AchievementsMaxRanks == 0 {
		t.Errorf("Expected non-zero max upgrade/achievement totals, got upgMax=%d achMax=%d", s1.UpgradesMax, s1.AchievementsMaxRanks)
	}
	if s1.LastSaved.IsZero() {
		t.Errorf("Expected LastSaved timestamp to be populated")
	}

	s2 := slots[1]
	if !s2.Exists || !s2.PrestigeUnlocked {
		t.Errorf("Expected Slot 2 Maxed Test Hero to have PrestigeUnlocked=true, got %+v", s2)
	}
	if s2.UpgradesPct < 99.0 {
		t.Errorf("Expected Slot 2 maxed upgrades pct >= 99%%, got %.1f%%", s2.UpgradesPct)
	}
	if s2.EquippedPetName == "" {
		t.Errorf("Expected Slot 2 to have equipped pet name populated")
	}
}


