// Package zone defines game world regions, zone identifiers, level requirements,
// and JSON serialization mappings.
package zone

import (
	"fmt"
	"strings"
)

// ID represents a unique identifier for a game world region.
type ID int

const (
	// Unknown represents an uninitialized or unrecognized zone.
	Unknown ID = iota
	// Arena represents the Gladiator Arena combat zone.
	Arena
	// Grasslands represents the Whispering Grasslands starting zone.
	Grasslands
	// Dungeon represents the Sunken Dungeon subterranean zone.
	Dungeon
	// Forest represents the Dark Forest wilderness zone.
	Forest
)

// String implementation provides human-readable output and JSON serialization support
func (z ID) String() string {
	switch z {
	case Arena:
		return "Arena"
	case Grasslands:
		return "Grasslands"
	case Dungeon:
		return "Dungeon"
	case Forest:
		return "Forest"
	default:
		return "Unknown"
	}
}

// MarshalJSON serializes the zone ID as a lowercase string
func (z ID) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf("%q", strings.ToLower(z.String()))), nil
}

// UnmarshalJSON deserializes a JSON string into a corresponding zone ID.
func (z *ID) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)

	switch strings.ToLower(s) {
	case "grasslands":
		*z = Grasslands
	case "forest":
		*z = Forest
	case "dungeon":
		*z = Dungeon
	case "arena":
		*z = Arena
	case "unknown":
		*z = Unknown
	default:
		return fmt.Errorf("unknown zone string: %s", s)
	}
	return nil
}

// ZoneInfo defines world region metadata, display names, and entry level gates.
type ZoneInfo struct {
	ID          ID     `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	MinLevel    int64  `json:"min_level"`
}

// AllZones contains the static catalogue of all explorable regions in the game world.
var AllZones = []ZoneInfo{
	{
		ID:          Grasslands,
		Name:        "Whispering Grasslands",
		Description: "Peaceful sunlit plains teeming with scouts and wild beasts.",
		MinLevel:    1,
	},
	{
		ID:          Forest,
		Name:        "Dark Forest",
		Description: "Overgrown ancient woodlands sheltered by thick, shadowy canopies.",
		MinLevel:    3,
	},
	{
		ID:          Dungeon,
		Name:        "Sunken Dungeon",
		Description: "Subterranean stone crypts echoing with bats, slimes, and golems.",
		MinLevel:    5,
	},
	{
		ID:          Arena,
		Name:        "Gladiator Arena",
		Description: "Brutal proving grounds where seasoned warriors duel to the death.",
		MinLevel:    10,
	},
}

// GetAvailableZones returns only the zones the player meets level requirements for
func GetAvailableZones(playerLevel int64) []ZoneInfo {
	var available []ZoneInfo
	for _, z := range AllZones {
		if playerLevel >= z.MinLevel {
			available = append(available, z)
		}
	}
	return available
}

// GetZoneInfo retrieves metadata for a given zone ID
func GetZoneInfo(id ID) (ZoneInfo, bool) {
	for _, z := range AllZones {
		if z.ID == id {
			return z, true
		}
	}
	return ZoneInfo{}, false
}
