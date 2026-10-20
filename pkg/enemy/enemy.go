// Package enemy provides monster entity definitions, template hydration,
// loot drop specifications, and dynamic runtime enemy instances.
package enemy

import (
	"strings"
	"sync"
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
	Ticket     int64         `json:"ticket,omitempty"`
	MaxHP      int64         `json:"max_hp"`
	Hit        int64         `json:"hit"`
	Chance     float64       `json:"chance"`
	CritChance float64       `json:"crit_chance,omitempty"`
	CritDamage float64       `json:"crit_damage,omitempty"`
	Lifesteal  float64       `json:"lifesteal,omitempty"`
	DoubleHit  float64       `json:"double_hit,omitempty"`
	Interval   time.Duration `json:"interval"`
	Weight     int           `json:"weight,omitempty"`
}

// Enemy is the immutable cached template (never mutated during combat)
type Enemy struct {
	Identity
	BaseStats
}

// Instance is an active runtime enemy spawned for a specific combat session
type Instance struct {
	mu        sync.RWMutex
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

// HP returns the current hit points safely (Thread-Safe).
func (ei *Instance) HP() int64 {
	ei.mu.RLock()
	defer ei.mu.RUnlock()
	return ei.CurrentHP
}

// ModifyHP applies a delta to CurrentHP and clamps between 0 and MaxHP (Thread-Safe).
func (ei *Instance) ModifyHP(delta int64) int64 {
	ei.mu.Lock()
	defer ei.mu.Unlock()
	ei.CurrentHP += delta
	ei.CurrentHP = max(0, ei.CurrentHP)
	if ei.MaxHP > 0 {
		ei.CurrentHP = min(ei.MaxHP, ei.CurrentHP)
	}
	return ei.CurrentHP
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
	DoubleHit  float64
	Interval   time.Duration
	XP         float64
	Iron       int64
	Silver     int64
	Gold       int64
	Ticket     int64
	Weight     int
}

// Snapshot returns an immutable point-in-time copy of the enemy instance state.
func (ei *Instance) Snapshot() Snapshot {
	ei.mu.RLock()
	defer ei.mu.RUnlock()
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
		DoubleHit:  ei.DoubleHit,
		Interval:   ei.Interval,
		XP:         ei.XP,
		Iron:       ei.Iron,
		Silver:     ei.Silver,
		Gold:       ei.Gold,
		Ticket:     ei.Ticket,
		Weight:     ei.Weight,
	}
}

// Rarity defines the rarity tier of an enemy based on its spawn weight.
type Rarity string

const (
	// RarityCommon represents ubiquitous monsters with spawn weight >= 75.
	RarityCommon Rarity = "Common"
	// RarityUncommon represents intermediate foes with spawn weight 36 to 74.
	RarityUncommon Rarity = "Uncommon"
	// RarityRare represents formidable enemies with spawn weight 6 to 35.
	RarityRare Rarity = "Rare"
	// RarityMythic represents apex, elusive creatures with spawn weight <= 5.
	RarityMythic Rarity = "Mythic"
)

// RarityFromWeight maps a monster's spawn weight to its corresponding rarity tier.
func RarityFromWeight(weight int) Rarity {
	switch {
	case weight <= 5:
		return RarityMythic
	case weight <= 35:
		return RarityRare
	case weight < 75:
		return RarityUncommon
	default:
		return RarityCommon
	}
}

// Rarity returns the rarity classification for the enemy template.
func (e *Enemy) Rarity() Rarity {
	return RarityFromWeight(e.Weight)
}

// IsTreasureRat returns true if the enemy template represents a rare mythic treasure rat.
func (e *Enemy) IsTreasureRat() bool {
	if e == nil {
		return false
	}
	return e.Rarity() == RarityMythic || strings.HasPrefix(e.ID, "treasure_rat") || e.Name == "Treasure Rat"
}

// Rarity returns the rarity classification for the enemy snapshot.
func (s Snapshot) Rarity() Rarity {
	return RarityFromWeight(s.Weight)
}

// IsTreasureRat returns true if the enemy snapshot represents a rare mythic treasure rat.
func (s Snapshot) IsTreasureRat() bool {
	return s.Rarity() == RarityMythic || strings.HasPrefix(s.ID, "treasure_rat") || s.Name == "Treasure Rat"
}
