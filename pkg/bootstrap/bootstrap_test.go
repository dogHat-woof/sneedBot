package bootstrap

import "testing"

func TestInitGameData(t *testing.T) {
	data, err := InitGameData()
	if err != nil {
		t.Fatalf("InitGameData failed: %v", err)
	}
	if data == nil || data.Enemies == nil || data.Sorceries == nil {
		t.Fatalf("InitGameData returned nil data or nil registries")
	}

	enemies := data.Enemies.All()
	if len(enemies) == 0 {
		t.Errorf("Expected enemies to be loaded, got 0")
	}

	spells := data.Sorceries.All()
	if len(spells) != 12 {
		t.Errorf("Expected 12 spells to be loaded, got %d", len(spells))
	}
}
