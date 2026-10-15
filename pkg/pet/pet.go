// Package pet implements battle companion definitions, leveling curves,
// passive player buffs, and attack attributes.
package pet

import (
	"fmt"
	"strings"
	"time"
)

// MaxPetLevel defines the highest level a pet companion can reach.
const MaxPetLevel int64 = 99

// RequiredPetXP returns the XP required for a pet to advance from level to level+1.
func RequiredPetXP(level int64) float64 {
	if level < 1 {
		level = 1
	}
	return float64(level) * 150.0
}

// Pet defines the template attributes, unlock conditions, and passive player bonuses for a companion.
type Pet struct {
	ID             string        `json:"id"`
	Name           string        `json:"name"`
	Description    string        `json:"description"`
	UnlockPercent  float64       `json:"unlock_percent"`
	BaseHit        int64         `json:"base_hit"`
	HitPerLevel    int64         `json:"hit_per_level"`
	Chance         float64       `json:"chance"`
	CritChance     float64       `json:"crit_chance"`
	CritDamage     float64       `json:"crit_damage"`
	DoubleHit      float64       `json:"double_hit"`
	Interval       time.Duration `json:"interval"`
	BuffHit        int64         `json:"buff_hit"`
	BuffChance     float64       `json:"buff_chance"`
	BuffCritChance float64       `json:"buff_crit_chance"`
	BuffCritDamage float64       `json:"buff_crit_damage"`
	BuffDoubleHit  float64       `json:"buff_double_hit"`
}

// EffectiveHit calculates the pet's current attack power based on its level.
func (p *Pet) EffectiveHit(level int64) int64 {
	if level < 1 {
		level = 1
	}
	return p.BaseHit + (level-1)*p.HitPerLevel
}

// IsUnlocked returns whether this pet is available based on bestiary percentage or custom unlocks.
func (p *Pet) IsUnlocked(bestiaryPct float64, customUnlocked bool) bool {
	if p.ID == "trusty_mouse" || p.UnlockPercent <= 0 || customUnlocked {
		return true
	}
	return bestiaryPct >= p.UnlockPercent
}

// BuffSummary produces a readable description of the passive bonuses granted to the player.
func (p *Pet) BuffSummary() string {
	var parts []string
	if p.BuffHit > 0 {
		parts = append(parts, fmt.Sprintf("+%d Atk", p.BuffHit))
	}
	if p.BuffChance > 0 {
		parts = append(parts, fmt.Sprintf("+%.1f%% Hit", p.BuffChance*100))
	}
	if p.BuffCritChance > 0 {
		parts = append(parts, fmt.Sprintf("+%.1f%% Crit", p.BuffCritChance*100))
	}
	if p.BuffCritDamage > 0 {
		parts = append(parts, fmt.Sprintf("+%.1f%% Crit Dmg", p.BuffCritDamage*100))
	}
	if p.BuffDoubleHit > 0 {
		parts = append(parts, fmt.Sprintf("+%.1f%% Double Hit", p.BuffDoubleHit*100))
	}
	if len(parts) == 0 {
		return "No Player Buffs (Companion Attack Only)"
	}
	return strings.Join(parts, ", ")
}

// Progress tracks player progress for a specific pet companion.
type Progress struct {
	Level int64   `json:"level"`
	XP    float64 `json:"xp"`
}

// Snapshot captures an immutable point-in-time state of an equipped pet for combat and UI rendering.
type Snapshot struct {
	ID             string        `json:"id"`
	Name           string        `json:"name"`
	Description    string        `json:"description"`
	Level          int64         `json:"level"`
	XP             float64       `json:"xp"`
	ReqXP          float64       `json:"req_xp"`
	Hit            int64         `json:"hit"`
	Chance         float64       `json:"chance"`
	CritChance     float64       `json:"crit_chance"`
	CritDamage     float64       `json:"crit_damage"`
	DoubleHit      float64       `json:"double_hit"`
	Interval       time.Duration `json:"interval"`
	BuffHit        int64         `json:"buff_hit"`
	BuffChance     float64       `json:"buff_chance"`
	BuffCritChance float64       `json:"buff_crit_chance"`
	BuffCritDamage float64       `json:"buff_crit_damage"`
	BuffDoubleHit  float64       `json:"buff_double_hit"`
	BuffDesc       string        `json:"buff_desc"`
}

// Snapshot creates a point-in-time Snapshot from the Pet template and user Progress.
func (p *Pet) Snapshot(prog Progress) Snapshot {
	lvl := prog.Level
	if lvl < 1 {
		lvl = 1
	}
	if lvl > MaxPetLevel {
		lvl = MaxPetLevel
	}

	return Snapshot{
		ID:             p.ID,
		Name:           p.Name,
		Description:    p.Description,
		Level:          lvl,
		XP:             prog.XP,
		ReqXP:          RequiredPetXP(lvl),
		Hit:            p.EffectiveHit(lvl),
		Chance:         p.Chance,
		CritChance:     p.CritChance,
		CritDamage:     p.CritDamage,
		DoubleHit:      p.DoubleHit,
		Interval:       p.Interval,
		BuffHit:        p.BuffHit,
		BuffChance:     p.BuffChance,
		BuffCritChance: p.BuffCritChance,
		BuffCritDamage: p.BuffCritDamage,
		BuffDoubleHit:  p.BuffDoubleHit,
		BuffDesc:       p.BuffSummary(),
	}
}
