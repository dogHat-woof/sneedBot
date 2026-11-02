// Package sorcery implements elemental magic spells, periodic casting intervals,
// spell upgrade curves, gem unlocking economies, and combat status effects.
package sorcery

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// Element defines an elemental school of sorcery.
type Element string

const (
	Earth Element = "earth"
	Fire  Element = "fire"
	Water Element = "water"
	Wind  Element = "wind"
)

// AllElements lists the available elemental schools.
var AllElements = []Element{Earth, Fire, Water, Wind}

// MaxSpellLevel defines the highest level achievable for any sorcery.
const MaxSpellLevel int64 = 99

// String produces a capitalized name of the element.
func (e Element) String() string {
	switch e {
	case Earth:
		return "Earth"
	case Fire:
		return "Fire"
	case Water:
		return "Water"
	case Wind:
		return "Wind"
	default:
		return string(e)
	}
}

// Icon returns the canonical emoji icon for the elemental school.
func (e Element) Icon() string {
	switch e {
	case Earth:
		return "🪨"
	case Fire:
		return "🔥"
	case Water:
		return "💧"
	case Wind:
		return "🌪️"
	default:
		return "✨"
	}
}

// Spell defines the template properties, costs, and combat scaling for a sorcery.
type Spell struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	School      Element       `json:"school"`
	Icon        string        `json:"icon"`
	Description string        `json:"description"`
	Interval    time.Duration `json:"interval"`
	IntervalMin time.Duration `json:"interval_min,omitempty"`
	UnlockCost  int64         `json:"unlock_cost"`

	// Healing values
	HealBase     int64 `json:"heal_base,omitempty"`
	HealPerLevel int64 `json:"heal_per_level,omitempty"`
	IsHoT        bool  `json:"is_hot,omitempty"`
	HealTicks    int   `json:"heal_ticks,omitempty"`

	// Damage values
	DamageBase         int64   `json:"damage_base,omitempty"`
	DamagePerLevel     int64   `json:"damage_per_level,omitempty"`
	DoTBase            int64   `json:"dot_base,omitempty"`
	DoTPerLevel        int64   `json:"dot_per_level,omitempty"`
	DoTTicks           int     `json:"dot_ticks,omitempty"`
	PassiveProcChance  float64 `json:"passive_proc_chance,omitempty"`

	// Status debuffs
	SlowEnemy    float64       `json:"slow_enemy,omitempty"`
	SlowDuration time.Duration `json:"slow_duration,omitempty"`

	// Buff values
	BuffSpeed      float64       `json:"buff_speed,omitempty"`
	BuffPetSpeed   float64       `json:"buff_pet_speed,omitempty"`
	BuffCritChance float64       `json:"buff_crit_chance,omitempty"`
	BuffCritDamage float64       `json:"buff_crit_damage,omitempty"`
	BuffDuration   time.Duration `json:"buff_duration,omitempty"`
}

// UpgradeCost returns the amount of elemental gems required to advance from level to level+1.
func (s *Spell) UpgradeCost(level int64) int64 {
	if level >= MaxSpellLevel {
		return 0
	}
	level = max(1, level)
	// Base tier scaling: modest gem requirements per level
	cost := 2 + level*2 + (level/10)*5
	if s.UnlockCost >= 50 {
		// Higher-tier spells have slightly higher upgrade cost
		cost += level
	}
	return cost
}

// EffectiveInterval computes the spell's cooldown interval at the specified level.
// Higher levels reduce the cooldown smoothly towards the minimum threshold.
func (s *Spell) EffectiveInterval(level int64) time.Duration {
	level = max(1, level)
	if level <= 1 {
		return s.Interval
	}
	minInterval := s.IntervalMin
	if minInterval <= 0 {
		minInterval = s.Interval / 2
		if minInterval < 3*time.Second {
			minInterval = 3 * time.Second
		}
	}
	if minInterval >= s.Interval {
		return s.Interval
	}

	// Smooth linear reduction across levels 1 to MaxSpellLevel (99)
	reductionSpan := float64(s.Interval - minInterval)
	progress := float64(level-1) / float64(MaxSpellLevel-1)
	current := float64(s.Interval) - (reductionSpan * progress)
	res := time.Duration(current).Round(100 * time.Millisecond)
	if res < minInterval {
		res = minInterval
	}
	return res
}

// EffectiveHeal computes the spell's healing output at the specified level.
func (s *Spell) EffectiveHeal(level int64) int64 {
	if s.HealBase <= 0 {
		return 0
	}
	level = max(1, level)
	return s.HealBase + (level-1)*s.HealPerLevel
}

// EffectiveDamage computes the spell's direct strike damage at the specified level.
func (s *Spell) EffectiveDamage(level int64) int64 {
	if s.DamageBase <= 0 {
		return 0
	}
	level = max(1, level)
	return s.DamageBase + (level-1)*s.DamagePerLevel
}

// EffectiveDoT computes the spell's damage over time tick value at the specified level.
func (s *Spell) EffectiveDoT(level int64) int64 {
	if s.DoTBase <= 0 {
		return 0
	}
	level = max(1, level)
	return s.DoTBase + (level-1)*s.DoTPerLevel
}

// EffectiveBuffSpeed computes the spell's attack interval reduction percentage.
func (s *Spell) EffectiveBuffSpeed(level int64) float64 {
	if s.BuffSpeed <= 0 {
		return 0
	}
	level = max(1, level)
	bonus := s.BuffSpeed + float64(level-1)*0.002
	if bonus > 0.60 {
		return 0.60 // Cap at 60% interval reduction
	}
	return bonus
}

// EffectiveBuffPetSpeed computes companion attack interval reduction percentage.
func (s *Spell) EffectiveBuffPetSpeed(level int64) float64 {
	if s.BuffPetSpeed <= 0 {
		return 0
	}
	level = max(1, level)
	bonus := s.BuffPetSpeed + float64(level-1)*0.002
	if bonus > 0.85 {
		return 0.85 // Cap at 85% pet interval reduction
	}
	return bonus
}

// EffectiveSlowEnemy computes the enemy attack interval increase percentage.
func (s *Spell) EffectiveSlowEnemy(level int64) float64 {
	if s.SlowEnemy <= 0 {
		return 0
	}
	level = max(1, level)
	bonus := s.SlowEnemy + float64(level-1)*0.002
	if bonus > 0.60 {
		return 0.60 // Cap at 60% slow
	}
	return bonus
}

// EffectiveBuffCritChance computes temporary bonus critical strike chance.
func (s *Spell) EffectiveBuffCritChance(level int64) float64 {
	if s.BuffCritChance <= 0 {
		return 0
	}
	level = max(1, level)
	bonus := s.BuffCritChance + float64(level-1)*0.002
	if bonus > 0.40 {
		return 0.40
	}
	return bonus
}

// EffectiveBuffCritDamage computes temporary bonus critical strike multiplier.
func (s *Spell) EffectiveBuffCritDamage(level int64) float64 {
	if s.BuffCritDamage <= 0 {
		return 0
	}
	level = max(1, level)
	return s.BuffCritDamage + float64(level-1)*0.005
}

// EffectSummary produces a readable breakdown of the spell's combat benefits.
func (s *Spell) EffectSummary(level int64) string {
	return s.EffectSummaryWithBonus(level, 0)
}

// EffectSummaryWithBonus produces a readable breakdown of the spell's combat benefits
// including an optional percentage spell power bonus (e.g. 1.00 = +100% damage & healing).
func (s *Spell) EffectSummaryWithBonus(level int64, powerBonus float64) string {
	level = max(1, level)
	var parts []string

	if s.HealBase > 0 {
		heal := s.EffectiveHeal(level)
		if powerBonus > 0 {
			heal = int64(math.Round(float64(heal) * (1.0 + powerBonus)))
		}
		if s.IsHoT {
			parts = append(parts, fmt.Sprintf("Heal %d HP over %d ticks", heal*int64(max(1, s.HealTicks)), max(1, s.HealTicks)))
		} else {
			parts = append(parts, fmt.Sprintf("Burst Heal %d HP", heal))
		}
	}
	if s.DamageBase > 0 {
		dmg := s.EffectiveDamage(level)
		if powerBonus > 0 {
			dmg = int64(math.Round(float64(dmg) * (1.0 + powerBonus)))
		}
		parts = append(parts, fmt.Sprintf("%d Strike Dmg", dmg))
	}
	if s.DoTBase > 0 {
		dot := s.EffectiveDoT(level)
		if powerBonus > 0 {
			dot = int64(math.Round(float64(dot) * (1.0 + powerBonus)))
		}
		ticks := max(1, s.DoTTicks)
		var dotName string
		switch s.School {
		case Earth:
			dotName = "Poison"
		case Fire:
			dotName = "Burn"
		default:
			dotName = "DoT"
		}
		parts = append(parts, fmt.Sprintf("%d %s Dmg over %d ticks", dot*int64(ticks), dotName, ticks))
	}
	if s.BuffSpeed > 0 {
		parts = append(parts, fmt.Sprintf("+%.1f%% Speed (%vs)", s.EffectiveBuffSpeed(level)*100, s.BuffDuration.Seconds()))
	}
	if s.BuffPetSpeed > 0 {
		parts = append(parts, fmt.Sprintf("+%.0f%% Pet Speed (%vs)", s.EffectiveBuffPetSpeed(level)*100, s.BuffDuration.Seconds()))
	}
	if s.SlowEnemy > 0 {
		parts = append(parts, fmt.Sprintf("Slow Foe %.0f%% (%vs)", s.EffectiveSlowEnemy(level)*100, s.SlowDuration.Seconds()))
	}
	if s.BuffCritChance > 0 || s.BuffCritDamage > 0 {
		parts = append(parts, fmt.Sprintf("+%.1f%% Crit / +%.1f%% Dmg (%vs)",
			s.EffectiveBuffCritChance(level)*100, s.EffectiveBuffCritDamage(level)*100, s.BuffDuration.Seconds()))
	}

	if len(parts) == 0 {
		return "No Active Effects"
	}
	return strings.Join(parts, ", ")
}

// Progress tracks player progression for a specific sorcery.
type Progress struct {
	Unlocked bool  `json:"unlocked"`
	Level    int64 `json:"level"`
}

// Snapshot captures an immutable point-in-time state of an equipped sorcery.
type Snapshot struct {
	ID                string        `json:"id"`
	Name              string        `json:"name"`
	School            Element       `json:"school"`
	Icon              string        `json:"icon"`
	Description       string        `json:"description"`
	Interval          time.Duration `json:"interval"`
	Level             int64         `json:"level"`
	Heal              int64         `json:"heal"`
	IsHoT             bool          `json:"is_hot"`
	HealTicks         int           `json:"heal_ticks"`
	Damage            int64         `json:"damage"`
	DoT               int64         `json:"dot"`
	DoTTicks          int           `json:"dot_ticks"`
	SlowEnemy         float64       `json:"slow_enemy"`
	SlowDuration      time.Duration `json:"slow_duration"`
	PassiveProcChance float64       `json:"passive_proc_chance"`
	BuffSpeed         float64       `json:"buff_speed"`
	BuffPetSpeed      float64       `json:"buff_pet_speed"`
	BuffCritChance    float64       `json:"buff_crit_chance"`
	BuffCritDamage    float64       `json:"buff_crit_damage"`
	BuffDuration      time.Duration `json:"buff_duration"`
	EffectDesc        string        `json:"effect_desc"`
}

// Snapshot creates an immutable point-in-time copy of the spell template and progress.
func (s *Spell) Snapshot(prog Progress) Snapshot {
	return s.SnapshotWithBonus(prog, 0)
}

// SnapshotWithBonus creates an immutable point-in-time copy of the spell template and progress,
// applying an optional percentage spell power bonus (e.g. 1.00 = +100% damage & healing).
func (s *Spell) SnapshotWithBonus(prog Progress, powerBonus float64) Snapshot {
	lvl := min(MaxSpellLevel, max(1, prog.Level))
	dmg := s.EffectiveDamage(lvl)
	dot := s.EffectiveDoT(lvl)
	heal := s.EffectiveHeal(lvl)
	if powerBonus > 0 {
		if dmg > 0 {
			dmg = int64(math.Round(float64(dmg) * (1.0 + powerBonus)))
		}
		if dot > 0 {
			dot = int64(math.Round(float64(dot) * (1.0 + powerBonus)))
		}
		if heal > 0 {
			heal = int64(math.Round(float64(heal) * (1.0 + powerBonus)))
		}
	}
	return Snapshot{
		ID:                s.ID,
		Name:              s.Name,
		School:            s.School,
		Icon:              s.Icon,
		Description:       s.Description,
		Interval:          s.EffectiveInterval(lvl),
		Level:             lvl,
		Heal:              heal,
		IsHoT:             s.IsHoT,
		HealTicks:         s.HealTicks,
		Damage:            dmg,
		DoT:               dot,
		DoTTicks:          s.DoTTicks,
		SlowEnemy:         s.EffectiveSlowEnemy(lvl),
		SlowDuration:      s.SlowDuration,
		PassiveProcChance: 0,
		BuffSpeed:         s.EffectiveBuffSpeed(lvl),
		BuffPetSpeed:      s.EffectiveBuffPetSpeed(lvl),
		BuffCritChance:    s.EffectiveBuffCritChance(lvl),
		BuffCritDamage:    s.EffectiveBuffCritDamage(lvl),
		BuffDuration:      s.BuffDuration,
		EffectDesc:        s.EffectSummaryWithBonus(lvl, powerBonus),
	}
}
