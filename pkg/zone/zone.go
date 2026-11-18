// Package zone defines game world regions, zone identifiers, level requirements,
// and JSON serialization mappings.
package zone

import (
	"fmt"
	"strings"

	"sneeder/pkg/sorcery"
)

// ID represents a unique identifier for a game world region.
type ID int

const (
	// Unknown represents an uninitialized or unrecognized zone.
	Unknown ID = iota
	// ProsperingGrounds represents the Prospering Grounds starting zone.
	ProsperingGrounds
	// Grasslands represents the Whispering Grasslands zone.
	Grasslands
	// Forest represents the Dark Forest wilderness zone.
	Forest
	// Dungeon represents the Sunken Dungeon subterranean zone.
	Dungeon
	// Arena represents the Gladiator Arena combat zone.
	Arena
	// CosmosCanyon represents the Cosmos Canyon celestial canyon zone.
	CosmosCanyon
	// PolarDesert represents the Polar Desert sub-zero wasteland zone.
	PolarDesert
	// CoralJungle represents the Coral Jungle sunken oceanic zone.
	CoralJungle
	// SusurrousCave represents the Susurrous Cave arcane cavern zone.
	SusurrousCave
	// EnigmaticAbysm represents the Enigmatic Abysm endgame prestige zone.
	EnigmaticAbysm
)

// String implementation provides human-readable output and JSON serialization support
func (z ID) String() string {
	switch z {
	case ProsperingGrounds:
		return "ProsperingGrounds"
	case Arena:
		return "Arena"
	case Grasslands:
		return "Grasslands"
	case Dungeon:
		return "Dungeon"
	case Forest:
		return "Forest"
	case CosmosCanyon:
		return "CosmosCanyon"
	case PolarDesert:
		return "PolarDesert"
	case CoralJungle:
		return "CoralJungle"
	case SusurrousCave:
		return "SusurrousCave"
	case EnigmaticAbysm:
		return "EnigmaticAbysm"
	default:
		return "Unknown"
	}
}

// MarshalJSON serializes the zone ID as a lowercase snake_case string
func (z ID) MarshalJSON() ([]byte, error) {
	switch z {
	case ProsperingGrounds:
		return []byte(`"prospering_grounds"`), nil
	case Grasslands:
		return []byte(`"grasslands"`), nil
	case Forest:
		return []byte(`"forest"`), nil
	case Dungeon:
		return []byte(`"dungeon"`), nil
	case Arena:
		return []byte(`"arena"`), nil
	case CosmosCanyon:
		return []byte(`"cosmos_canyon"`), nil
	case PolarDesert:
		return []byte(`"polar_desert"`), nil
	case CoralJungle:
		return []byte(`"coral_jungle"`), nil
	case SusurrousCave:
		return []byte(`"susurrous_cave"`), nil
	case EnigmaticAbysm:
		return []byte(`"enigmatic_abysm"`), nil
	default:
		return []byte(`"unknown"`), nil
	}
}

// UnmarshalJSON deserializes a JSON string into a corresponding zone ID.
func (z *ID) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	norm := strings.ToLower(strings.ReplaceAll(s, "_", ""))

	switch norm {
	case "prosperinggrounds":
		*z = ProsperingGrounds
	case "grasslands":
		*z = Grasslands
	case "forest":
		*z = Forest
	case "dungeon":
		*z = Dungeon
	case "arena":
		*z = Arena
	case "cosmoscanyon":
		*z = CosmosCanyon
	case "polardesert":
		*z = PolarDesert
	case "coraljungle":
		*z = CoralJungle
	case "susurrouscave", "sussorouscave":
		*z = SusurrousCave
	case "enigmaticabysm", "abysm":
		*z = EnigmaticAbysm
	case "unknown":
		*z = Unknown
	default:
		return fmt.Errorf("unknown zone string: %s", s)
	}
	return nil
}

// Key returns the canonical lowercase snake_case string for the zone.
func (z ID) Key() string {
	switch z {
	case ProsperingGrounds:
		return "prospering_grounds"
	case Grasslands:
		return "grasslands"
	case Forest:
		return "forest"
	case Dungeon:
		return "dungeon"
	case Arena:
		return "arena"
	case CosmosCanyon:
		return "cosmos_canyon"
	case PolarDesert:
		return "polar_desert"
	case CoralJungle:
		return "coral_jungle"
	case SusurrousCave:
		return "susurrous_cave"
	case EnigmaticAbysm:
		return "enigmatic_abysm"
	default:
		return "unknown"
	}
}

// MarshalText implements encoding.TextMarshaler for map key serialization.
func (z ID) MarshalText() ([]byte, error) {
	return []byte(z.Key()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler for map key deserialization.
func (z *ID) UnmarshalText(text []byte) error {
	*z = FromString(string(text))
	return nil
}

// FromString resolves a string name or identifier back to its zone ID.
func FromString(s string) ID {
	norm := strings.ToLower(strings.ReplaceAll(s, "_", ""))
	switch norm {
	case "prosperinggrounds":
		return ProsperingGrounds
	case "grasslands":
		return Grasslands
	case "forest":
		return Forest
	case "dungeon":
		return Dungeon
	case "arena":
		return Arena
	case "cosmoscanyon":
		return CosmosCanyon
	case "polardesert":
		return PolarDesert
	case "coraljungle":
		return CoralJungle
	case "susurrouscave", "sussorouscave":
		return SusurrousCave
	case "enigmaticabysm", "abysm":
		return EnigmaticAbysm
	default:
		return Unknown
	}
}

// ZoneInfo defines world region metadata, display names, and unlock requirements.
type ZoneInfo struct {
	ID             ID     `json:"id"`
	Name           string `json:"name"`
	Description    string `json:"description"`
	MinLevel       int64  `json:"min_level"`
	UnlockBossID   string `json:"unlock_boss_id,omitempty"`
	UnlockBossName string `json:"unlock_boss_name,omitempty"`
}

// AllZones contains the static catalogue of all explorable regions in the game world.
var AllZones = []ZoneInfo{
	{
		ID:          ProsperingGrounds,
		Name:        "Prospering Grounds",
		Description: "Peaceful sun-drenched meadows and rolling pastures teeming with gentle critters.",
		MinLevel:    1,
	},
	{
		ID:             Grasslands,
		Name:           "Whispering Grasslands",
		Description:    "Peaceful sunlit plains teeming with scouts and wild beasts.",
		MinLevel:       8,
		UnlockBossID:   "boss_meadow_colossus",
		UnlockBossName: "Meadow Behemoth",
	},
	{
		ID:             Forest,
		Name:           "Dark Forest",
		Description:    "Overgrown ancient woodlands sheltered by thick, shadowy canopies.",
		MinLevel:       20,
		UnlockBossID:   "boss_grasslands_zephyr_chieftain",
		UnlockBossName: "Gale Chieftain",
	},
	{
		ID:             Dungeon,
		Name:           "Sunken Dungeon",
		Description:    "Subterranean stone crypts echoing with bats, slimes, and golems.",
		MinLevel:       35,
		UnlockBossID:   "boss_forest_ancient",
		UnlockBossName: "Elder Treant",
	},
	{
		ID:             Arena,
		Name:           "Gladiator Arena",
		Description:    "Brutal proving grounds where seasoned warriors duel to the death.",
		MinLevel:       48,
		UnlockBossID:   "boss_dungeon_crypt_lord",
		UnlockBossName: "Crypt Overlord",
	},
	{
		ID:             CosmosCanyon,
		Name:           "Cosmos Canyon",
		Description:    "Ancient stone canyons echoing under celestial starlight and spectral winds.",
		MinLevel:       62,
		UnlockBossID:   "boss_arena_ignis",
		UnlockBossName: "Grand Champion Ignis",
	},
	{
		ID:             PolarDesert,
		Name:           "Polar Desert",
		Description:    "Frozen dunes and glacial wastelands prowled by hardened apex predators.",
		MinLevel:       75,
		UnlockBossID:   "boss_canyon_stellar_drake",
		UnlockBossName: "Cosmic Leviathan",
	},
	{
		ID:             CoralJungle,
		Name:           "Coral Jungle",
		Description:    "Submerged labyrinth of calcified reefs and titan aquatic behemoths.",
		MinLevel:       85,
		UnlockBossID:   "boss_polar_sovereign",
		UnlockBossName: "Glacial Sovereign",
	},
	{
		ID:             SusurrousCave,
		Name:           "Susurrous Cave",
		Description:    "Perilous subterranean sanctum whispering with forbidden arcane sorcery.",
		MinLevel:       95,
		UnlockBossID:   "boss_coral_abyssal_kraken",
		UnlockBossName: "Abyssal Kraken",
	},
	{
		ID:          EnigmaticAbysm,
		Name:        "Enigmatic Abysm",
		Description: "Shifting eldritch void of endless glyphs and runaway entropy where foes grow ceaselessly stronger.",
		MinLevel:    99,
	},
}

// IsZoneUnlocked checks whether the player has unlocked a given zone.
// Prospering Grounds is always unlocked; Zones 2-9 unlock upon defeating the previous zone's boss;
// Enigmatic Abysm requires hasPrestige to be true.
func IsZoneUnlocked(z ZoneInfo, enemyDefeats map[string]int64, hasPrestige ...bool) bool {
	prestigeUnlocked := len(hasPrestige) > 0 && hasPrestige[0]
	if z.ID == EnigmaticAbysm {
		return prestigeUnlocked
	}
	if z.UnlockBossID == "" {
		return true
	}
	return enemyDefeats != nil && enemyDefeats[z.UnlockBossID] > 0
}

// GetAvailableZones returns only the zones the player meets unlock requirements for.
// Core zones unlock by defeating the previous zone's boss; Enigmatic Abysm requires hasPrestige to be true.
func GetAvailableZones(enemyDefeats map[string]int64, hasPrestige ...bool) []ZoneInfo {
	var available []ZoneInfo
	for _, z := range AllZones {
		if IsZoneUnlocked(z, enemyDefeats, hasPrestige...) {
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

// GemSchools returns the 1 or 2 elemental sorcery schools most prevalent in this zone.
// Enigmatic Abysm spans all four elemental schools.
func (z ID) GemSchools() []sorcery.Element {
	switch z {
	case ProsperingGrounds:
		return []sorcery.Element{sorcery.Earth}
	case Grasslands:
		return []sorcery.Element{sorcery.Wind}
	case Forest:
		return []sorcery.Element{sorcery.Earth}
	case Dungeon:
		return []sorcery.Element{sorcery.Water, sorcery.Earth}
	case Arena:
		return []sorcery.Element{sorcery.Fire}
	case CosmosCanyon:
		return []sorcery.Element{sorcery.Wind, sorcery.Fire}
	case PolarDesert:
		return []sorcery.Element{sorcery.Water, sorcery.Wind}
	case CoralJungle:
		return []sorcery.Element{sorcery.Water}
	case SusurrousCave:
		return []sorcery.Element{sorcery.Fire, sorcery.Wind}
	case EnigmaticAbysm:
		return []sorcery.Element{sorcery.Earth, sorcery.Fire, sorcery.Water, sorcery.Wind}
	default:
		return []sorcery.Element{sorcery.Earth}
	}
}

// PrimaryGemSchool returns the primary elemental sorcery school favored by this zone's ambient energies.
func (z ID) PrimaryGemSchool() sorcery.Element {
	schools := z.GemSchools()
	if len(schools) > 0 {
		return schools[0]
	}
	return sorcery.Earth
}
