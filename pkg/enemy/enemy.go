// Package enemy provides monster entity definitions, template hydration,
// loot drop specifications, and dynamic runtime enemy instances.
package enemy

import (
	"time"

	"sneeder/pkg/zone"
)

// Identity holds static identification data
type Identity struct {
	ID    string    `json:"id"`
	Name  string    `json:"name"`
	Zones []zone.ID `json:"zones"`
}

// BaseStats holds static combat properties from template
type BaseStats struct {
	Level      int64         `json:"level"`
	XP         float64       `json:"xp"`
	Iron       int64         `json:"iron,omitempty"`
	Silver     int64         `json:"silver,omitempty"`
	Gold       int64         `json:"gold,omitempty"`
	MaxHP      int64         `json:"max_hp"`
	Hit        int64         `json:"hit"`
	Chance     float64       `json:"chance"`
	CritChance float64       `json:"crit_chance,omitempty"`
	CritDamage float64       `json:"crit_damage,omitempty"`
	Lifesteal  float64       `json:"lifesteal,omitempty"`
	Interval   time.Duration `json:"interval"`
	Weight     int           `json:"weight,omitempty"`
}

// Enemy is the immutable cached template (never mutated during combat)
type Enemy struct {
	Identity
	BaseStats
}

// Instance is a active runtime enemy spawned for a specific combat session
type Instance struct {
	*Enemy          // Embedded reference to static template data
	CurrentHP int64 // Ephemeral state for this single fight
}

// NewInstance spawns a fresh combat entity from a cached template
func (e *Enemy) NewInstance() *Instance {
	return &Instance{
		Enemy:     e,
		CurrentHP: e.MaxHP,
	}
}

// Snapshot converts active Instance state into a flat read-only struct for combat processing
type Snapshot struct {
	ID         string
	Name       string
	CurrentHP  int64
	MaxHP      int64
	Hit        int64
	Chance     float64
	CritChance float64
	CritDamage float64
	Lifesteal  float64
	Interval   time.Duration
	XP         float64
	Iron       int64
	Silver     int64
	Gold       int64
	Weight     int
}

// Snapshot returns an immutable point-in-time copy of the enemy instance state.
func (ei *Instance) Snapshot() Snapshot {
	return Snapshot{
		ID:         ei.ID,
		Name:       ei.Name,
		CurrentHP:  ei.CurrentHP,
		MaxHP:      ei.MaxHP,
		Hit:        ei.Hit,
		Chance:     ei.Chance,
		CritChance: ei.CritChance,
		CritDamage: ei.CritDamage,
		Lifesteal:  ei.Lifesteal,
		Interval:   ei.Interval,
		XP:         ei.XP,
		Iron:       ei.Iron,
		Silver:     ei.Silver,
		Gold:       ei.Gold,
		Weight:     ei.Weight,
	}
}
