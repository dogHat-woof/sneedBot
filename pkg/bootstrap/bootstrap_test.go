package bootstrap

import "testing"

func TestInitGameData(t *testing.T) {
	data, err := InitGameData()
	if err != nil {
		t.Fatalf("InitGameData failed: %v", err)
	}
	if data == nil || data.Enemies == nil {
		t.Fatalf("InitGameData returned nil data or nil enemies")
	}

	enemies := data.Enemies.All()
	if len(enemies) == 0 {
		t.Errorf("Expected enemies to be loaded, got 0")
	}
}
