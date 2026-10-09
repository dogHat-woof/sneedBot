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
	zones := []ID{Arena, Grasslands, Dungeon, Unknown}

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
