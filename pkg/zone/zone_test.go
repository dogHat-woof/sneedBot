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
	// Level 1: Prospering Grounds (1 zone)
	lvl1 := GetAvailableZones(1)
	if len(lvl1) != 1 || lvl1[0].ID != ProsperingGrounds {
		t.Errorf("Expected Prospering Grounds for Level 1, got %v", lvl1)
	}

	// Level 8: + Grasslands (2 zones)
	lvl8 := GetAvailableZones(8)
	if len(lvl8) != 2 || lvl8[1].ID != Grasslands {
		t.Errorf("Expected 2 zones for Level 8, got %d", len(lvl8))
	}

	// Level 20: + Forest (3 zones)
	lvl20 := GetAvailableZones(20)
	if len(lvl20) != 3 || lvl20[2].ID != Forest {
		t.Errorf("Expected 3 zones for Level 20, got %d", len(lvl20))
	}

	// Level 35: + Dungeon (4 zones)
	lvl35 := GetAvailableZones(35)
	if len(lvl35) != 4 || lvl35[3].ID != Dungeon {
		t.Errorf("Expected 4 zones for Level 35, got %d", len(lvl35))
	}

	// Level 48: + Arena (5 zones)
	lvl48 := GetAvailableZones(48)
	if len(lvl48) != 5 || lvl48[4].ID != Arena {
		t.Errorf("Expected 5 zones for Level 48, got %d", len(lvl48))
	}

	// Level 62: + Cosmos Canyon (6 zones)
	lvl62 := GetAvailableZones(62)
	if len(lvl62) != 6 || lvl62[5].ID != CosmosCanyon {
		t.Errorf("Expected 6 zones for Level 62, got %d", len(lvl62))
	}

	// Level 75: + Polar Desert (7 zones)
	lvl75 := GetAvailableZones(75)
	if len(lvl75) != 7 || lvl75[6].ID != PolarDesert {
		t.Errorf("Expected 7 zones for Level 75, got %d", len(lvl75))
	}

	// Level 85: + Coral Jungle (8 zones)
	lvl85 := GetAvailableZones(85)
	if len(lvl85) != 8 || lvl85[7].ID != CoralJungle {
		t.Errorf("Expected 8 zones for Level 85, got %d", len(lvl85))
	}

	// Level 95: + Susurrous Cave (all 9 core zones)
	lvl95 := GetAvailableZones(95)
	if len(lvl95) != 9 || lvl95[8].ID != SusurrousCave {
		t.Errorf("Expected all 9 zones for Level 95, got %d", len(lvl95))
	}
}

func TestGetZoneInfo(t *testing.T) {
	info, ok := GetZoneInfo(Forest)
	if !ok || info.Name != "Dark Forest" || info.MinLevel != 20 {
		t.Errorf("GetZoneInfo(Forest) mismatch: %+v, ok=%v", info, ok)
	}

	infoCave, ok := GetZoneInfo(SusurrousCave)
	if !ok || infoCave.Name != "Susurrous Cave" || infoCave.MinLevel != 95 {
		t.Errorf("GetZoneInfo(SusurrousCave) mismatch: %+v, ok=%v", infoCave, ok)
	}

	_, ok = GetZoneInfo(Unknown)
	if ok {
		t.Errorf("Expected false for Unknown zone info")
	}
}
