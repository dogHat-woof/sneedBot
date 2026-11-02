// Package sorcery implements the in-memory template cache and thread-safe registry for elemental magic.
package sorcery

import (
	"embed"
	"encoding/json"
	"fmt"
	"slices"
	"sync"
	"time"
)

// Cache holds in-memory maps and categorized lists of sorcery spells.
type Cache struct {
	mu       sync.RWMutex
	all      []*Spell
	byID     map[string]*Spell
	bySchool map[Element][]*Spell
}

// LoadFromFS reads and parses sorcery definitions from an embedded filesystem.
func LoadFromFS(fs embed.FS, path string) (*Cache, error) {
	file, err := fs.Open(path)
	if err != nil {
		return nil, fmt.Errorf("unable to read embedded sorcery file %s: %w", path, err)
	}
	defer func() { _ = file.Close() }()

	var rawSpells []*Spell
	if err := json.NewDecoder(file).Decode(&rawSpells); err != nil {
		return nil, fmt.Errorf("failed parsing sorcery json: %w", err)
	}

	return NewCache(rawSpells), nil
}

// NewCache constructs an in-memory Cache from a slice of Spell templates.
func NewCache(spells []*Spell) *Cache {
	c := &Cache{
		all:      spells,
		byID:     make(map[string]*Spell, len(spells)),
		bySchool: make(map[Element][]*Spell),
	}
	for _, s := range spells {
		c.byID[s.ID] = s
		c.bySchool[s.School] = append(c.bySchool[s.School], s)
	}
	return c
}

// DefaultSpells returns the canonical 12 baseline sorceries (3 per school).
func DefaultSpells() []*Spell {
	return []*Spell{
		// 1. Earth School
		{
			ID:           "earth_verdant_growth",
			Name:         "Verdant Growth",
			School:       Earth,
			Icon:         "🌿",
			Description:  "Summons creeping healing vines that soothe wounds and restore health over time.",
			Interval:     60 * time.Second,
			IntervalMin:  10 * time.Second,
			UnlockCost:   25,
			HealBase:     2,
			HealPerLevel: 1,
			IsHoT:        true,
			HealTicks:    5,
		},
		{
			ID:             "earth_toxic_spores",
			Name:           "Toxic Spores",
			School:         Earth,
			Icon:           "🍃",
			Description:    "Releases virulent noxious spores, dealing earth damage and afflicting the foe with lingering poison.",
			Interval:       12 * time.Second,
			IntervalMin:    5 * time.Second,
			UnlockCost:     50,
			DamageBase:     8,
			DamagePerLevel: 2,
			DoTBase:        3,
			DoTPerLevel:    1,
			DoTTicks:       4,
		},
		{
			ID:             "earth_seismic_slam",
			Name:           "Seismic Slam",
			School:         Earth,
			Icon:           "💥",
			Description:    "Slams the ground with tectonic force, sundering the foe with pure earth strike damage.",
			Interval:       14 * time.Second,
			IntervalMin:    6 * time.Second,
			UnlockCost:     40,
			DamageBase:     40,
			DamagePerLevel: 11,
		},

		// 2. Fire School
		{
			ID:             "fire_flame_dart",
			Name:           "Flame Dart",
			School:         Fire,
			Icon:           "🔥",
			Description:    "Hurls a concentrated bolt of searing fire that burns the target over time.",
			Interval:       9 * time.Second,
			IntervalMin:    4 * time.Second,
			UnlockCost:     30,
			DamageBase:     10,
			DamagePerLevel: 2,
			DoTBase:        4,
			DoTPerLevel:    1,
			DoTTicks:       3,
		},
		{
			ID:             "fire_pyroclasm",
			Name:           "Pyroclasm",
			School:         Fire,
			Icon:           "☄️",
			Description:    "Calls down a blazing celestial meteor that detonates for heavy fire damage and scorching blaze.",
			Interval:       16 * time.Second,
			IntervalMin:    7 * time.Second,
			UnlockCost:     65,
			DamageBase:     24,
			DamagePerLevel: 4,
			DoTBase:        7,
			DoTPerLevel:    2,
			DoTTicks:       5,
		},
		{
			ID:          "fire_combustion",
			Name:        "Combustion",
			School:      Fire,
			Icon:        "🔥",
			Description: "Ignites the foe in pure blazing fire, dealing heavy lingering burn damage over time.",
			Interval:    12 * time.Second,
			IntervalMin: 6 * time.Second,
			UnlockCost:  45,
			DoTBase:     8,
			DoTPerLevel: 2,
			DoTTicks:    6,
		},

		// 3. Water School
		{
			ID:           "water_tidal_surge",
			Name:         "Tidal Surge",
			School:       Water,
			Icon:         "🌊",
			Description:  "Surges a crashing wave of enchanted water, providing an immediate burst of restoration.",
			Interval:     60 * time.Second,
			IntervalMin:  12 * time.Second,
			UnlockCost:   35,
			HealBase:     10,
			HealPerLevel: 4,
			IsHoT:        false,
		},
		{
			ID:           "water_ocean_embrace",
			Name:         "Ocean Embrace",
			School:       Water,
			Icon:         "💧",
			Description:  "Channels the immense restorative depth of the sunken abyss for a massive direct heal.",
			Interval:     65 * time.Second,
			IntervalMin:  12 * time.Second,
			UnlockCost:   75,
			HealBase:     16,
			HealPerLevel: 6,
			IsHoT:        false,
		},
		{
			ID:             "water_glacial_grasp",
			Name:           "Glacial Grasp",
			School:         Water,
			Icon:           "❄️",
			Description:    "Freezes the foe in bitter cold ice, dealing water strike damage and crippling their attack speed.",
			Interval:       15 * time.Second,
			IntervalMin:    7 * time.Second,
			UnlockCost:     55,
			DamageBase:     20,
			DamagePerLevel: 5,
			SlowEnemy:      0.30,
			SlowDuration:   6 * time.Second,
		},

		// 4. Wind School
		{
			ID:           "wind_zephyr_flurry",
			Name:         "Zephyr Flurry",
			School:       Wind,
			Icon:         "💨",
			Description:  "Envelops the hero in brisk swirling winds, temporarily hastening attack speed.",
			Interval:     15 * time.Second,
			IntervalMin:  7 * time.Second,
			UnlockCost:   30,
			BuffSpeed:    0.35,
			BuffDuration: 5 * time.Second,
		},
		{
			ID:             "wind_tailwind_surge",
			Name:           "Tailwind Surge",
			School:         Wind,
			Icon:           "🌪️",
			Description:    "Rouses ferocious tempest gales, temporarily amplifying critical strike chance and critical multiplier.",
			Interval:       18 * time.Second,
			IntervalMin:    8 * time.Second,
			UnlockCost:     70,
			BuffCritChance: 0.15,
			BuffCritDamage: 0.35,
			BuffDuration:   6 * time.Second,
		},
		{
			ID:             "wind_feral_tempest",
			Name:           "Feral Tempest",
			School:         Wind,
			Icon:           "⚡",
			Description:    "Summons roaring gale winds around your companion pet, dealing wind strike damage and granting extreme attack speed.",
			Interval:       18 * time.Second,
			IntervalMin:    8 * time.Second,
			UnlockCost:     60,
			DamageBase:     18,
			DamagePerLevel: 5,
			BuffPetSpeed:   0.50,
			BuffDuration:   6 * time.Second,
		},
	}
}

// DefaultCache constructs a Cache populated with the canonical 8 baseline spells.
func DefaultCache() *Cache {
	return NewCache(DefaultSpells())
}

// Get safely retrieves a single spell template by unique ID.
func (c *Cache) Get(id string) (*Spell, bool) {
	if c == nil {
		return nil, false
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	s, ok := c.byID[id]
	return s, ok
}

// All safely returns a copy of all loaded spell templates.
func (c *Cache) All() []*Spell {
	if c == nil {
		return nil
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	return slices.Clone(c.all)
}

// GetBySchool safely retrieves all spell templates belonging to a specific elemental school.
func (c *Cache) GetBySchool(e Element) []*Spell {
	if c == nil {
		return nil
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	return slices.Clone(c.bySchool[e])
}
