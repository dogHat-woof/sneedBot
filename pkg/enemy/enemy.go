// Package enemy provides monster entity definitions, template hydration,
// loot drop specifications, and dynamic runtime enemy instances.
package enemy

import (
	"math"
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

	// Elemental spellcasting capability (Strictly damage/DoT, enemies never heal)
	SpellName     string        `json:"spell_name,omitempty"`
	SpellSchool   string        `json:"spell_school,omitempty"`
	SpellInterval time.Duration `json:"spell_interval,omitempty"`
	SpellHit      int64         `json:"spell_hit,omitempty"`
	SpellDoT      int64         `json:"spell_dot,omitempty"`
	SpellTicks    int           `json:"spell_ticks,omitempty"`
	IsBoss        bool          `json:"is_boss,omitempty"`
	IsPrestige    bool          `json:"is_prestige,omitempty"`
}

// Enemy is the immutable cached template (never mutated during combat)
type Enemy struct {
	Identity
	BaseStats
}

// Instance is an active runtime enemy spawned for a specific combat session
type Instance struct {
	mu             sync.RWMutex
	*Enemy                // Embedded reference to static template data
	CurrentHP      int64  // Ephemeral state for this single fight
	ScaledMaxHP    int64  // Scaled max health (used in Enigmatic Abysm)
	ScaledHit      int64  // Scaled attack damage (used in Enigmatic Abysm)
	ScaledSpellHit int64  // Scaled spell damage (used in Enigmatic Abysm)
}

// ApplyAbysmScaling scales enemy health and damage based on the consecutive victory streak in Enigmatic Abysm.
func (ei *Instance) ApplyAbysmScaling(streak int64) {
	if streak <= 0 {
		return
	}
	ei.mu.Lock()
	defer ei.mu.Unlock()

	// Foes grow progressively stronger: +10% HP, +8% Atk & Spell Hit per streak victory
	scaleFactor := 1.0 + float64(streak)*0.10
	ei.ScaledMaxHP = int64(math.Round(float64(ei.MaxHP) * scaleFactor))
	ei.ScaledHit = int64(math.Round(float64(ei.Hit) * (1.0 + float64(streak)*0.08)))
	if ei.SpellHit > 0 {
		ei.ScaledSpellHit = int64(math.Round(float64(ei.SpellHit) * (1.0 + float64(streak)*0.08)))
	}
	ei.CurrentHP = ei.ScaledMaxHP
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
	maxHP := ei.MaxHP
	if ei.ScaledMaxHP > 0 {
		maxHP = ei.ScaledMaxHP
	}
	if maxHP > 0 {
		ei.CurrentHP = min(maxHP, ei.CurrentHP)
	}
	return ei.CurrentHP
}

// Snapshot converts active Instance state into a flat read-only struct for combat processing
type Snapshot struct {
	ID            string
	Name          string
	CurrentHP     int64
	MaxHP         int64
	Hit           int64
	Chance        float64
	CritChance    float64
	CritDamage    float64
	Lifesteal     float64
	DoubleHit     float64
	Interval      time.Duration
	XP            float64
	Iron          int64
	Silver        int64
	Gold          int64
	Ticket        int64
	Weight        int
	SpellName     string
	SpellSchool   string
	SpellInterval time.Duration
	SpellHit      int64
	SpellDoT      int64
	SpellTicks    int
	IsBoss        bool
	IsPrestige    bool
}

// Snapshot returns an immutable point-in-time copy of the enemy instance state.
func (ei *Instance) Snapshot() Snapshot {
	ei.mu.RLock()
	defer ei.mu.RUnlock()
	maxHP := ei.MaxHP
	if ei.ScaledMaxHP > 0 {
		maxHP = ei.ScaledMaxHP
	}
	hit := ei.Hit
	if ei.ScaledHit > 0 {
		hit = ei.ScaledHit
	}
	spellHit := ei.SpellHit
	if ei.ScaledSpellHit > 0 {
		spellHit = ei.ScaledSpellHit
	}

	return Snapshot{
		ID:            ei.ID,
		Name:          ei.Name,
		CurrentHP:     ei.CurrentHP,
		MaxHP:         maxHP,
		Hit:           hit,
		Chance:        ei.Chance,
		CritChance:    ei.CritChance,
		CritDamage:    ei.CritDamage,
		Lifesteal:     ei.Lifesteal,
		DoubleHit:     ei.DoubleHit,
		Interval:      ei.Interval,
		XP:            ei.XP,
		Iron:          ei.Iron,
		Silver:        ei.Silver,
		Gold:          ei.Gold,
		Ticket:        ei.Ticket,
		Weight:        ei.Weight,
		SpellName:     ei.SpellName,
		SpellSchool:   ei.SpellSchool,
		SpellInterval: ei.SpellInterval,
		SpellHit:      spellHit,
		SpellDoT:      ei.SpellDoT,
		SpellTicks:    ei.SpellTicks,
		IsBoss:        ei.IsBoss,
		IsPrestige:    ei.IsPrestige,
	}
}

// Rarity defines the rarity tier of an enemy based on its spawn weight.
type Rarity string

const (
	// RarityCommon represents ubiquitous monsters with spawn weight >= 75.
	RarityCommon Rarity = "Common"
	// RarityUncommon represents intermediate foes with spawn weight 36 to 74.
	RarityUncommon Rarity = "Uncommon"
	// RarityRare represents formidable enemies with spawn weight 16 to 35.
	RarityRare Rarity = "Rare"
	// RarityEpic represents elite, dangerous creatures with spawn weight 6 to 15.
	RarityEpic Rarity = "Epic"
	// RarityMythic represents apex, elusive creatures with spawn weight <= 5.
	RarityMythic Rarity = "Mythic"
)

// RarityFromWeight maps a monster's spawn weight to its corresponding rarity tier.
func RarityFromWeight(weight int) Rarity {
	switch {
	case weight <= 5:
		return RarityMythic
	case weight <= 15:
		return RarityEpic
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

// HasSpell returns true if the enemy template has configured damage/DoT spell abilities.
func (e *Enemy) HasSpell() bool {
	if e == nil {
		return false
	}
	return e.SpellName != "" && (e.SpellHit > 0 || e.SpellDoT > 0)
}

// IsBossEnemy returns true if the enemy is classified as an apex zone boss.
func (e *Enemy) IsBossEnemy() bool {
	if e == nil {
		return false
	}
	return e.IsBoss
}

// Rarity returns the rarity classification for the enemy snapshot.
func (s Snapshot) Rarity() Rarity {
	return RarityFromWeight(s.Weight)
}

// IsTreasureRat returns true if the enemy snapshot represents a rare mythic treasure rat.
func (s Snapshot) IsTreasureRat() bool {
	return s.Rarity() == RarityMythic || strings.HasPrefix(s.ID, "treasure_rat") || s.Name == "Treasure Rat"
}

// HasSpell returns true if the enemy snapshot has configured damage/DoT spell abilities.
func (s Snapshot) HasSpell() bool {
	return s.SpellName != "" && (s.SpellHit > 0 || s.SpellDoT > 0)
}

// IsBossEnemy returns true if the enemy snapshot is classified as an apex zone boss.
func (s Snapshot) IsBossEnemy() bool {
	return s.IsBoss
}
