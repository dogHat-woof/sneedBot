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
		{ProsperingGrounds, "ProsperingGrounds"},
		{Arena, "Arena"},
		{Grasslands, "Grasslands"},
		{Dungeon, "Dungeon"},
		{Forest, "Forest"},
		{CosmosCanyon, "CosmosCanyon"},
		{PolarDesert, "PolarDesert"},
		{CoralJungle, "CoralJungle"},
		{SusurrousCave, "SusurrousCave"},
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
		{`"prospering_grounds"`, ProsperingGrounds, false},
		{`"grasslands"`, Grasslands, false},
		{`"forest"`, Forest, false},
		{`"arena"`, Arena, false},
		{`"dungeon"`, Dungeon, false},
		{`"cosmos_canyon"`, CosmosCanyon, false},
		{`"polar_desert"`, PolarDesert, false},
		{`"coral_jungle"`, CoralJungle, false},
		{`"susurrous_cave"`, SusurrousCave, false},
		{`"sussorous_cave"`, SusurrousCave, false},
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
	zones := []ID{
		ProsperingGrounds,
		Grasslands,
		Forest,
		Dungeon,
		Arena,
		CosmosCanyon,
		PolarDesert,
		CoralJungle,
		SusurrousCave,
		Unknown,
	}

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
	// Level 1: Prospering Grounds and Grasslands (2 zones)
	lvl1 := GetAvailableZones(1)
	if len(lvl1) != 2 || lvl1[0].ID != ProsperingGrounds || lvl1[1].ID != Grasslands {
		t.Errorf("Expected Prospering Grounds and Grasslands for Level 1, got %v", lvl1)
	}

	// Level 3: Prospering Grounds, Grasslands, Forest (3 zones)
	lvl3 := GetAvailableZones(3)
	if len(lvl3) != 3 {
		t.Errorf("Expected 3 zones for Level 3, got %d", len(lvl3))
	}

	// Level 5: + Dungeon (4 zones)
	lvl5 := GetAvailableZones(5)
	if len(lvl5) != 4 {
		t.Errorf("Expected 4 zones for Level 5, got %d", len(lvl5))
	}

	// Level 10: + Arena (5 zones)
	lvl10 := GetAvailableZones(10)
	if len(lvl10) != 5 {
		t.Errorf("Expected 5 zones for Level 10, got %d", len(lvl10))
	}

	// Level 15: + Cosmos Canyon (6 zones)
	lvl15 := GetAvailableZones(15)
	if len(lvl15) != 6 || lvl15[5].ID != CosmosCanyon {
		t.Errorf("Expected 6 zones for Level 15, got %d", len(lvl15))
	}

	// Level 20: + Polar Desert (7 zones)
	lvl20 := GetAvailableZones(20)
	if len(lvl20) != 7 || lvl20[6].ID != PolarDesert {
		t.Errorf("Expected 7 zones for Level 20, got %d", len(lvl20))
	}

	// Level 25: + Coral Jungle (8 zones)
	lvl25 := GetAvailableZones(25)
	if len(lvl25) != 8 || lvl25[7].ID != CoralJungle {
		t.Errorf("Expected 8 zones for Level 25, got %d", len(lvl25))
	}

	// Level 30: + Susurrous Cave (all 9 zones)
	lvl30 := GetAvailableZones(30)
	if len(lvl30) != 9 || lvl30[8].ID != SusurrousCave {
		t.Errorf("Expected all 9 zones for Level 30, got %d", len(lvl30))
	}
}

func TestGetZoneInfo(t *testing.T) {
	info, ok := GetZoneInfo(Forest)
	if !ok || info.Name != "Dark Forest" || info.MinLevel != 3 {
		t.Errorf("GetZoneInfo(Forest) mismatch: %+v, ok=%v", info, ok)
	}

	infoCave, ok := GetZoneInfo(SusurrousCave)
	if !ok || infoCave.Name != "Susurrous Cave" || infoCave.MinLevel != 30 {
		t.Errorf("GetZoneInfo(SusurrousCave) mismatch: %+v, ok=%v", infoCave, ok)
	}

	_, ok = GetZoneInfo(Unknown)
	if ok {
		t.Errorf("Expected false for Unknown zone info")
	}
}
