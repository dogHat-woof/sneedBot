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
	if snap.Resources.Gems.Earth != 125 { // 150 - 25 unlock cost
		t.Errorf("Expected 125 Earth gems, got %d", snap.Resources.Gems.Earth)
	}
	if snap.Resources.Gems.Fire != 80 {
		t.Errorf("Expected 80 Fire gems, got %d", snap.Resources.Gems.Fire)
	}
	if snap.Resources.Gems.Water != 40 {
		t.Errorf("Expected 40 Water gems, got %d", snap.Resources.Gems.Water)
	}
	if snap.Resources.Gems.Wind != 95 {
		t.Errorf("Expected 95 Wind gems, got %d", snap.Resources.Gems.Wind)
	}
	if snap.EquippedSorcery != "earth_verdant_growth" {
		t.Errorf("Expected equipped sorcery earth_verdant_growth, got %s", snap.EquippedSorcery)
	}
	prog := snap.GetSorceryProgress("earth_verdant_growth")
	if !prog.Unlocked || prog.Level != 1 {
		t.Errorf("Expected unlocked Lv 1 earth_verdant_growth, got Unlocked=%v Level=%d", prog.Unlocked, prog.Level)
	}
}

