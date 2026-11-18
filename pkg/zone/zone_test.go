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
	defeats := make(map[string]int64)

	// No bosses defeated: Prospering Grounds (1 zone)
	z0 := GetAvailableZones(defeats)
	if len(z0) != 1 || z0[0].ID != ProsperingGrounds {
		t.Errorf("Expected Prospering Grounds with no boss defeats, got %v", z0)
	}

	// Defeat Meadow Behemoth: + Grasslands (2 zones)
	defeats["boss_meadow_colossus"] = 1
	z1 := GetAvailableZones(defeats)
	if len(z1) != 2 || z1[1].ID != Grasslands {
		t.Errorf("Expected 2 zones after Meadow Behemoth defeat, got %d", len(z1))
	}

	// Defeat Gale Chieftain: + Forest (3 zones)
	defeats["boss_grasslands_zephyr_chieftain"] = 1
	z2 := GetAvailableZones(defeats)
	if len(z2) != 3 || z2[2].ID != Forest {
		t.Errorf("Expected 3 zones after Gale Chieftain defeat, got %d", len(z2))
	}

	// Defeat Elder Treant: + Dungeon (4 zones)
	defeats["boss_forest_ancient"] = 1
	z3 := GetAvailableZones(defeats)
	if len(z3) != 4 || z3[3].ID != Dungeon {
		t.Errorf("Expected 4 zones after Elder Treant defeat, got %d", len(z3))
	}

	// Defeat Crypt Overlord: + Arena (5 zones)
	defeats["boss_dungeon_crypt_lord"] = 1
	z4 := GetAvailableZones(defeats)
	if len(z4) != 5 || z4[4].ID != Arena {
		t.Errorf("Expected 5 zones after Crypt Overlord defeat, got %d", len(z4))
	}

	// Defeat Grand Champion Ignis: + Cosmos Canyon (6 zones)
	defeats["boss_arena_ignis"] = 1
	z5 := GetAvailableZones(defeats)
	if len(z5) != 6 || z5[5].ID != CosmosCanyon {
		t.Errorf("Expected 6 zones after Grand Champion Ignis defeat, got %d", len(z5))
	}

	// Defeat Cosmic Leviathan: + Polar Desert (7 zones)
	defeats["boss_canyon_stellar_drake"] = 1
	z6 := GetAvailableZones(defeats)
	if len(z6) != 7 || z6[6].ID != PolarDesert {
		t.Errorf("Expected 7 zones after Cosmic Leviathan defeat, got %d", len(z6))
	}

	// Defeat Glacial Sovereign: + Coral Jungle (8 zones)
	defeats["boss_polar_sovereign"] = 1
	z7 := GetAvailableZones(defeats)
	if len(z7) != 8 || z7[7].ID != CoralJungle {
		t.Errorf("Expected 8 zones after Glacial Sovereign defeat, got %d", len(z7))
	}

	// Defeat Abyssal Kraken: + Susurrous Cave (all 9 core zones)
	defeats["boss_coral_abyssal_kraken"] = 1
	z8 := GetAvailableZones(defeats)
	if len(z8) != 9 || z8[8].ID != SusurrousCave {
		t.Errorf("Expected all 9 core zones after Abyssal Kraken defeat, got %d", len(z8))
	}

	// Unlock Prestige: + Enigmatic Abysm (10 zones)
	z9 := GetAvailableZones(defeats, true)
	if len(z9) != 10 || z9[9].ID != EnigmaticAbysm {
		t.Errorf("Expected 10 zones with prestige unlocked, got %d", len(z9))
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

func TestZoneGemSchools(t *testing.T) {
	for _, z := range AllZones {
		schools := z.ID.GemSchools()
		if z.ID == EnigmaticAbysm {
			if len(schools) != 4 {
				t.Errorf("EnigmaticAbysm.GemSchools() len = %d, want 4", len(schools))
			}
		} else if len(schools) < 1 || len(schools) > 2 {
			t.Errorf("%s.GemSchools() len = %d, want 1 or 2", z.Name, len(schools))
		}
		if z.ID.PrimaryGemSchool() != schools[0] {
			t.Errorf("%s.PrimaryGemSchool() = %v, want %v", z.Name, z.ID.PrimaryGemSchool(), schools[0])
		}
	}
}
