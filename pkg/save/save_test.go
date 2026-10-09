package save

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"sneeder/pkg/player"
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
