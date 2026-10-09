package zone

import (
	"encoding/json"
	"testing"
)

func TestZoneString(t *testing.T) {
	tests := []struct {
		id   ID
		want string
	}{
		{Arena, "Arena"},
		{Grasslands, "Grasslands"},
		{Dungeon, "Dungeon"},
		{Forest, "Forest"},
		{Unknown, "Unknown"},
		{ID(999), "Unknown"},
	}

	for _, tt := range tests {
		if got := tt.id.String(); got != tt.want {
			t.Errorf("ID(%d).String() = %q, want %q", tt.id, got, tt.want)
		}
	}
}

func TestZoneJSON(t *testing.T) {
	tests := []struct {
		jsonStr string
		wantID  ID
		wantErr bool
	}{
		{`"grasslands"`, Grasslands, false},
		{`"forest"`, Forest, false},
		{`"arena"`, Arena, false},
		{`"dungeon"`, Dungeon, false},
		{`"unknown"`, Unknown, false},
		{`"invalid_zone"`, Unknown, true},
	}

	for _, tt := range tests {
		var z ID
		err := json.Unmarshal([]byte(tt.jsonStr), &z)
		if (err != nil) != tt.wantErr {
			t.Errorf("UnmarshalJSON(%s) error = %v, wantErr %v", tt.jsonStr, err, tt.wantErr)
			continue
		}
		if !tt.wantErr && z != tt.wantID {
			t.Errorf("UnmarshalJSON(%s) = %v, want %v", tt.jsonStr, z, tt.wantID)
		}
	}
}

func TestZoneMarshalRoundtrip(t *testing.T) {
	zones := []ID{Arena, Grasslands, Dungeon, Forest, Unknown}

	for _, z := range zones {
		data, err := json.Marshal(z)
		if err != nil {
			t.Fatalf("Marshal(%v) failed: %v", z, err)
		}

		var decoded ID
		if err := json.Unmarshal(data, &decoded); err != nil {
			t.Fatalf("Unmarshal(%s) failed: %v", string(data), err)
		}

		if decoded != z {
			t.Errorf("Roundtrip mismatch: got %v, want %v", decoded, z)
		}
	}
}

func TestAvailableZones(t *testing.T) {
	// Level 1: Only Grasslands
	lvl1 := GetAvailableZones(1)
	if len(lvl1) != 1 || lvl1[0].ID != Grasslands {
		t.Errorf("Expected only Grasslands for Level 1, got %v", lvl1)
	}

	// Level 3: Grasslands and Forest
	lvl3 := GetAvailableZones(3)
	if len(lvl3) != 2 {
		t.Errorf("Expected 2 zones for Level 3, got %d", len(lvl3))
	}

	// Level 5: Grasslands, Forest, Dungeon
	lvl5 := GetAvailableZones(5)
	if len(lvl5) != 3 {
		t.Errorf("Expected 3 zones for Level 5, got %d", len(lvl5))
	}

	// Level 10: All 4 zones unlocked
	lvl10 := GetAvailableZones(10)
	if len(lvl10) != 4 {
		t.Errorf("Expected all 4 zones for Level 10, got %d", len(lvl10))
	}
}

func TestGetZoneInfo(t *testing.T) {
	info, ok := GetZoneInfo(Forest)
	if !ok || info.Name != "Dark Forest" || info.MinLevel != 3 {
		t.Errorf("GetZoneInfo(Forest) mismatch: %+v, ok=%v", info, ok)
	}

	_, ok = GetZoneInfo(Unknown)
	if ok {
		t.Errorf("Expected false for Unknown zone info")
	}
}
