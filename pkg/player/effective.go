// Package player implements the thread-safe Player actor, combat statistics,
// multi-tiered resource economies, permanent upgrade progression trees, and serialization formats.
package player

import (
	"math"
	"time"
)

// EffectiveStats aggregates the final calculated attributes and breakdown across
// base values, permanent upgrades, active companion buffs, zone mastery, and lifetime achievements.
type EffectiveStats struct {
	// Combat Offense
	Hit                      int64         `json:"hit"`
	BaseHit                  int64         `json:"base_hit"`
	UpgradeHit               int64         `json:"upgrade_hit"`
	PetBuffHit               int64         `json:"pet_buff_hit"`
	AttackAchievementPct     float64       `json:"attack_achievement_pct"`

	Chance                   float64       `json:"chance"`
	BaseChance               float64       `json:"base_chance"`
	UpgradeChance            float64       `json:"upgrade_chance"`
	PetBuffChance            float64       `json:"pet_buff_chance"`

	Interval                 time.Duration `json:"interval"`
	BaseInterval             time.Duration `json:"base_interval"`
	UpgradeIntervalReduction time.Duration `json:"upgrade_interval_reduction"`

	CritChance               float64       `json:"crit_chance"`
	BaseCritChance           float64       `json:"base_crit_chance"`
	UpgradeCritChance        float64       `json:"upgrade_crit_chance"`
	PetBuffCritChance        float64       `json:"pet_buff_crit_chance"`
	AchCritChance            float64       `json:"ach_crit_chance"`

	CritDamage               float64       `json:"crit_damage"`
	BaseCritDamage           float64       `json:"base_crit_damage"`
	UpgradeCritDamage        float64       `json:"upgrade_crit_damage"`
	PetBuffCritDamage        float64       `json:"pet_buff_crit_damage"`
	AchCritDamage            float64       `json:"ach_crit_damage"`

	DoubleHit                float64       `json:"double_hit"`
	UpgradeDoubleHit         float64       `json:"upgrade_double_hit"`
	PetBuffDoubleHit         float64       `json:"pet_buff_double_hit"`
	AchDoubleHit             float64       `json:"ach_double_hit"`

	SpellDamage              float64       `json:"spell_damage"`
	UpgradeSpellDamage       float64       `json:"upgrade_spell_damage"`
	SpellPower               float64       `json:"spell_power,omitempty"`
	UpgradeSpellPower        float64       `json:"upgrade_spell_power,omitempty"`
	AchSpellPowerPct         float64       `json:"ach_spell_power_pct,omitempty"`

	// Combat Defense & Recovery
	MaxHP                    int64         `json:"max_hp"`
	BaseMaxHP                int64         `json:"base_max_hp"`
	UpgradeMaxHP             int64         `json:"upgrade_max_hp"`
	HPAchievementPct         float64       `json:"hp_achievement_pct"`
	CurrentHP                int64         `json:"current_hp"`

	Lifesteal                float64       `json:"lifesteal"`
	UpgradeLifesteal         float64       `json:"upgrade_lifesteal"`
	SpellVamp                float64       `json:"spell_vamp,omitempty"`
	UpgradeSpellVamp         float64       `json:"upgrade_spell_vamp,omitempty"`

	ReviveDelay              time.Duration `json:"revive_delay"`
	RegenInterval            time.Duration `json:"regen_interval"`
	RegenRate                float64       `json:"regen_rate"`

	// Active Companion
	PetName                  string        `json:"pet_name,omitempty"`
	PetLevel                 int64         `json:"pet_level,omitempty"`
	PetAttack                int64         `json:"pet_attack,omitempty"`
	PetInterval              time.Duration `json:"pet_interval,omitempty"`
	PetBuffHPPct             float64       `json:"pet_buff_hp_pct,omitempty"`
	PetAchievementPct        float64       `json:"pet_achievement_pct,omitempty"`

	// World & Economy Modifiers
	ZoneLevel                int64         `json:"zone_level"`
	ZoneBonusPct             float64       `json:"zone_bonus_pct"`
	ZoneRatMultiplier        float64       `json:"zone_rat_multiplier"`
	DropAchievementPct       float64       `json:"drop_achievement_pct"`
	IronAchievementPct       float64       `json:"iron_achievement_pct"`
	SilverAchievementPct     float64       `json:"silver_achievement_pct"`
	GoldAchievementPct       float64       `json:"gold_achievement_pct"`
	TotalDropMultiplier      float64       `json:"total_drop_multiplier"`
	TotalIronMultiplier      float64       `json:"total_iron_multiplier"`
	TotalSilverMultiplier    float64       `json:"total_silver_multiplier"`
	TotalGoldMultiplier      float64       `json:"total_gold_multiplier"`

	UpgradeXPPct             float64       `json:"upgrade_xp_pct"`
	XPAchievementPct         float64       `json:"xp_achievement_pct"`
	TotalXPMultiplier        float64       `json:"total_xp_multiplier"`
}

// CalculateEffectiveStats computes the full breakdown of combat, defense, companion, and economic multipliers.
func CalculateEffectiveStats(snap Snapshot) EffectiveStats {
	es := EffectiveStats{
		CurrentHP:     snap.HP,
		MaxHP:         snap.MaxHP,
		Hit:           snap.Hit,
		Chance:        snap.Chance,
		Interval:      snap.Interval,
		CritChance:    snap.CritChance,
		CritDamage:    snap.CritDamage,
		DoubleHit:     snap.DoubleHit,
		SpellDamage:   snap.SpellDamage,
		SpellPower:    snap.SpellPower,
		Lifesteal:     snap.Lifesteal,
		SpellVamp:     snap.SpellVamp,
		ReviveDelay:   snap.ReviveDelay,
		RegenInterval: snap.RegenInterval,
		RegenRate:     snap.RegenRate,
		BaseInterval:  snap.BaseInterval,
	}

	// Upgrade contributions
	es.UpgradeMaxHP = int64(snap.Upgrades.MaxHP) * 15
	es.UpgradeHit = int64(snap.Upgrades.Hit) * 2
	es.UpgradeChance = float64(snap.Upgrades.HitChance) * 0.005
	es.UpgradeIntervalReduction = time.Duration(snap.Upgrades.Speed) * 50 * time.Millisecond
	es.UpgradeCritChance = float64(snap.Upgrades.CritChance) * 0.005
	es.UpgradeCritDamage = float64(snap.Upgrades.CritDamage) * 0.05
	es.UpgradeDoubleHit = float64(snap.Upgrades.DoubleHit) * 0.15 / float64(MaxUpgradeLevel)
	es.UpgradeLifesteal = float64(snap.Upgrades.Lifesteal) * 0.01
	es.UpgradeSpellVamp = snap.SpellVamp
	es.UpgradeSpellDamage = snap.SpellDamage
	es.UpgradeSpellPower = snap.SpellPower
	es.UpgradeXPPct = snap.XPBonus

	// Pet contributions
	if snap.Pet != nil {
		es.PetName = snap.Pet.Name
		es.PetLevel = snap.Pet.Level
		es.PetAttack = snap.Pet.Hit
		es.PetInterval = snap.Pet.Interval
		es.PetBuffHit = snap.Pet.BuffHit
		es.PetBuffChance = snap.Pet.BuffChance
		es.PetBuffCritChance = snap.Pet.BuffCritChance
		es.PetBuffCritDamage = snap.Pet.BuffCritDamage
		es.PetBuffDoubleHit = snap.Pet.BuffDoubleHit
		es.PetBuffHPPct = snap.Pet.BuffHPPct
	}

	// Achievement contributions
	es.PetAchievementPct = snap.AchievementBonuses.PetDamagePct
	es.AttackAchievementPct = snap.AchievementBonuses.AttackPct
	es.HPAchievementPct = snap.AchievementBonuses.HPPct
	es.AchCritChance = snap.AchievementBonuses.CritChance
	es.AchCritDamage = snap.AchievementBonuses.CritDamage
	es.AchDoubleHit = snap.AchievementBonuses.DoubleHit
	es.DropAchievementPct = snap.AchievementBonuses.DropBonusPct
	es.IronAchievementPct = snap.AchievementBonuses.IronBonusPct
	es.SilverAchievementPct = snap.AchievementBonuses.SilverBonusPct
	es.GoldAchievementPct = snap.AchievementBonuses.GoldBonusPct
	es.XPAchievementPct = snap.AchievementBonuses.XPBonusPct
	es.AchSpellPowerPct = snap.AchievementBonuses.SpellPowerPct

	// Base MaxHP and Hit back-calculated
	if 1.0+es.HPAchievementPct > 0 {
		preAchHP := float64(snap.MaxHP) / (1.0 + es.HPAchievementPct)
		es.BaseMaxHP = max(100, int64(math.Round(preAchHP))-es.UpgradeMaxHP)
	} else {
		es.BaseMaxHP = 100
	}

	if 1.0+es.AttackAchievementPct > 0 {
		preAchHit := float64(snap.Hit) / (1.0 + es.AttackAchievementPct)
		es.BaseHit = max(15, int64(math.Round(preAchHit))-es.UpgradeHit-es.PetBuffHit)
	} else {
		es.BaseHit = 15
	}

	es.BaseChance = 0.75
	es.BaseCritDamage = 1.5

	// Zone mastery and economy multipliers
	zp := snap.GetZoneProgress(snap.CurrentZone)
	es.ZoneLevel = zp.Level
	es.ZoneBonusPct = ZoneBonusPercent(zp.Level)
	es.ZoneRatMultiplier = ZoneRatMultiplier(zp.Level)
	es.TotalIronMultiplier = 1.0 + es.ZoneBonusPct + es.IronAchievementPct
	es.TotalSilverMultiplier = 1.0 + es.ZoneBonusPct + es.SilverAchievementPct
	es.TotalGoldMultiplier = 1.0 + es.ZoneBonusPct + es.GoldAchievementPct
	es.TotalDropMultiplier = 1.0 + es.ZoneBonusPct + es.DropAchievementPct
	es.TotalXPMultiplier = 1.0 + es.UpgradeXPPct + es.ZoneBonusPct + es.XPAchievementPct

	return es
}
