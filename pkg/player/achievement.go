// Package player implements the thread-safe Player actor, combat statistics,
// multi-tiered resource economies, permanent upgrade progression trees, and serialization formats.
package player

import (
	"fmt"
	"math"
)

// MaxAchievementLevel defines the maximum achievable level for any lifetime achievement.
const MaxAchievementLevel = 99

// AchievementID uniquely identifies a lifetime milestone achievement.
type AchievementID string

const (
	// AchievementSlayer boosts Attack (Hit Damage) based on TotalEnemiesDefeated.
	AchievementSlayer AchievementID = "slayer"
	// AchievementTitan boosts Max Health based on TotalXPGained.
	AchievementTitan AchievementID = "titan"
	// AchievementArtisan boosts Critical Strike Chance based on TotalUpgradesPurchased.
	AchievementArtisan AchievementID = "artisan"
	// AchievementDevastator boosts Critical Strike Damage based on TotalDamageDealt.
	AchievementDevastator AchievementID = "devastator"
	// AchievementIron boosts Iron Drops based on IronGained.
	AchievementIron AchievementID = "iron"
	// AchievementSilver boosts Silver Drops based on SilverGained.
	AchievementSilver AchievementID = "silver"
	// AchievementMidas boosts Gold Drops based on GoldGained.
	AchievementMidas AchievementID = "midas"
	// AchievementHighRoller boosts Double Hit Chance based on TicketsRedeemed.
	AchievementHighRoller AchievementID = "high_roller"
	// AchievementScholar boosts XP Gain based on unique enemy discoveries in the Bestiary.
	AchievementScholar AchievementID = "scholar"
	// AchievementArchmage boosts Spell Power based on total spell damage dealt and healing done.
	AchievementArchmage AchievementID = "archmage"
	// AchievementBeastmaster boosts Pet Damage based on CompanionCrystalsSpent.
	AchievementBeastmaster AchievementID = "beastmaster"
)

// Achievement defines the progression metrics, requirement curve, and stat rewards for an achievement.
type Achievement struct {
	ID          AchievementID
	Name        string
	Icon        string
	Category    string
	Description string
	BuffDesc    string
	MetricName  string
	Unit        string
	MaxLevel    int
	ReqFunc     func(level int) float64
	BonusFunc   func(level int) float64
	ValFunc     func(meta MetaStats, snap Snapshot) float64
}

// intSum computes the cumulative requirement from level 1 to level using a monotonically non-decreasing gap function.
func intSum(level int, gapFunc func(l int) int) float64 {
	total := 0
	for l := 1; l <= level; l++ {
		total += gapFunc(l)
	}
	return float64(total)
}

// AllAchievements contains the registry of all available lifetime achievements.
var AllAchievements = []Achievement{
	{
		ID:          AchievementSlayer,
		Name:        "Foe Slayer",
		Icon:        "⚔️",
		Category:    "Combat",
		Description: "Defeat monsters in battle to hone your offensive edge.",
		BuffDesc:    "+1.0% Attack Damage per level",
		MetricName:  "Enemies Defeated",
		Unit:        "foes",
		MaxLevel:    MaxAchievementLevel,
		ReqFunc: func(l int) float64 {
			return intSum(l, func(i int) int {
				return 10 + 8*i + i*i
			})
		},
		BonusFunc: func(l int) float64 {
			return float64(l) * 0.01
		},
		ValFunc: func(meta MetaStats, snap Snapshot) float64 {
			return float64(meta.TotalEnemiesDefeated)
		},
	},
	{
		ID:          AchievementTitan,
		Name:        "Titan's Vigor",
		Icon:        "❤️",
		Category:    "Vitality",
		Description: "Accumulate lifetime experience to permanently temper your constitution.",
		BuffDesc:    "+1.0% Max Health per level (+3% every 3 levels)",
		MetricName:  "Total XP Gained",
		Unit:        "XP",
		MaxLevel:    MaxAchievementLevel,
		ReqFunc: func(l int) float64 {
			return intSum(l, func(i int) int {
				return 40 + 20*i + i*i
			})
		},
		BonusFunc: func(l int) float64 {
			return float64(l) * 0.01
		},
		ValFunc: func(meta MetaStats, snap Snapshot) float64 {
			return meta.TotalXPGained
		},
	},
	{
		ID:          AchievementArtisan,
		Name:        "Master Artisan",
		Icon:        "🔨",
		Category:    "Mastery",
		Description: "Purchase permanent stat upgrades to master weapon balance and precision.",
		BuffDesc:    "+0.2% Critical Hit Chance per level",
		MetricName:  "Upgrades Purchased",
		Unit:        "upgrades",
		MaxLevel:    MaxAchievementLevel,
		ReqFunc: func(l int) float64 {
			return intSum(l, func(i int) int {
				return 2 + (i-1)/6
			})
		},
		BonusFunc: func(l int) float64 {
			return float64(l) * 0.002
		},
		ValFunc: func(meta MetaStats, snap Snapshot) float64 {
			return float64(meta.TotalUpgradesPurchased)
		},
	},
	{
		ID:          AchievementDevastator,
		Name:        "Grand Devastator",
		Icon:        "💥",
		Category:    "Combat",
		Description: "Inflict massive lifetime damage upon enemies in combat to maximize your critical strike power.",
		BuffDesc:    "+2.0% Critical Damage per level (up to +200%)",
		MetricName:  "Total Damage Dealt",
		Unit:        "DMG",
		MaxLevel:    MaxAchievementLevel,
		ReqFunc: func(l int) float64 {
			return intSum(l, func(i int) int {
				return 100 + 50*i + 5*i*i
			})
		},
		BonusFunc: func(l int) float64 {
			if l >= MaxAchievementLevel {
				return 2.0
			}
			return (float64(l) / float64(MaxAchievementLevel)) * 2.0
		},
		ValFunc: func(meta MetaStats, snap Snapshot) float64 {
			return float64(meta.TotalDamageDealt)
		},
	},
	{
		ID:          AchievementIron,
		Name:        "Iron Prospector",
		Icon:        "⛏️",
		Category:    "Industry",
		Description: "Gather and haul raw iron ore from defeated foes to refine your metallurgy.",
		BuffDesc:    "+0.5% Iron Drops per level",
		MetricName:  "Lifetime Iron Gained",
		Unit:        "Iron",
		MaxLevel:    MaxAchievementLevel,
		ReqFunc: func(l int) float64 {
			return intSum(l, func(i int) int {
				return 15 + 10*i + 2*i*i
			})
		},
		BonusFunc: func(l int) float64 {
			return float64(l) * 0.005
		},
		ValFunc: func(meta MetaStats, snap Snapshot) float64 {
			return float64(meta.IronGained)
		},
	},
	{
		ID:          AchievementSilver,
		Name:        "Silver Merchant",
		Icon:        "🪙",
		Category:    "Commerce",
		Description: "Acquire precious silver coin to grease the wheels of marketplace trade.",
		BuffDesc:    "+0.5% Silver Drops per level",
		MetricName:  "Lifetime Silver Gained",
		Unit:        "Silver",
		MaxLevel:    MaxAchievementLevel,
		ReqFunc: func(l int) float64 {
			return intSum(l, func(i int) int {
				return 5 + 4*i + (i*i)/2
			})
		},
		BonusFunc: func(l int) float64 {
			return float64(l) * 0.005
		},
		ValFunc: func(meta MetaStats, snap Snapshot) float64 {
			return float64(meta.SilverGained)
		},
	},
	{
		ID:          AchievementMidas,
		Name:        "Midas Touch",
		Icon:        "👑",
		Category:    "Economy",
		Description: "Amass royal gold wealth to unlock richer resource discovery rates.",
		BuffDesc:    "+0.5% Gold Drops per level",
		MetricName:  "Lifetime Gold Gained",
		Unit:        "Gold",
		MaxLevel:    MaxAchievementLevel,
		ReqFunc: func(l int) float64 {
			return intSum(l, func(i int) int {
				return 1 + i + (i*i)/20
			})
		},
		BonusFunc: func(l int) float64 {
			return float64(l) * 0.005
		},
		ValFunc: func(meta MetaStats, snap Snapshot) float64 {
			return float64(meta.GoldGained)
		},
	},
	{
		ID:          AchievementHighRoller,
		Name:        "High Roller",
		Icon:        "🎟️",
		Category:    "Fortune",
		Description: "Redeem lucky upgrade tickets to channel chaotic swiftness in battle.",
		BuffDesc:    "+0.1% Double Hit Chance per level",
		MetricName:  "Tickets Redeemed",
		Unit:        "tickets",
		MaxLevel:    MaxAchievementLevel,
		ReqFunc: func(l int) float64 {
			return intSum(l, func(i int) int {
				return 2 + (i-1)/5
			})
		},
		BonusFunc: func(l int) float64 {
			return float64(l) * 0.001
		},
		ValFunc: func(meta MetaStats, snap Snapshot) float64 {
			return float64(meta.TicketsRedeemed)
		},
	},
	{
		ID:          AchievementScholar,
		Name:        "Arcane Spellweaver",
		Icon:        "✨",
		Category:    "Sorcery",
		Description: "Channel the arcane forces of elemental magic in combat to expand your spell mastery.",
		BuffDesc:    "+0.5% XP Gain per level",
		MetricName:  "Spells Cast",
		Unit:        "spells",
		MaxLevel:    MaxAchievementLevel,
		ReqFunc: func(l int) float64 {
			return intSum(l, func(i int) int {
				return 3 + 2*i + (i*i)/4
			})
		},
		BonusFunc: func(l int) float64 {
			return float64(l) * 0.005
		},
		ValFunc: func(meta MetaStats, snap Snapshot) float64 {
			return float64(meta.TotalSpellsCast)
		},
	},
	{
		ID:          AchievementArchmage,
		Name:        "Grand Archmage",
		Icon:        "🔮",
		Category:    "Sorcery",
		Description: "Channel destructive spell damage and restorative healing in battle to empower your arcane potency.",
		BuffDesc:    "+1.0% Spell Power per level (up to +100%)",
		MetricName:  "Spell Potency",
		Unit:        "potency",
		MaxLevel:    MaxAchievementLevel,
		ReqFunc: func(l int) float64 {
			return intSum(l, func(i int) int {
				return 40 + 25*i + 3*i*i
			})
		},
		BonusFunc: func(l int) float64 {
			if l >= MaxAchievementLevel {
				return 1.0
			}
			return float64(l) * 0.01
		},
		ValFunc: func(meta MetaStats, snap Snapshot) float64 {
			return float64(meta.TotalSpellDamageDealt + meta.TotalSpellHealingDone)
		},
	},
	{
		ID:          AchievementBeastmaster,
		Name:        "Beastmaster",
		Icon:        "🐾",
		Category:    "Companions",
		Description: "Empower pet companions with companion crystals to deepen their battle bond and strike potency.",
		BuffDesc:    "+1.0% Pet Damage per level (up to +100%)",
		MetricName:  "Crystals Spent",
		Unit:        "crystals",
		MaxLevel:    MaxAchievementLevel,
		ReqFunc: func(l int) float64 {
			return intSum(l, func(i int) int {
				return 15 + 10*i + 2*i*i
			})
		},
		BonusFunc: func(l int) float64 {
			if l >= MaxAchievementLevel {
				return 1.0
			}
			return float64(l) * 0.01
		},
		ValFunc: func(meta MetaStats, snap Snapshot) float64 {
			return float64(meta.CompanionCrystalsSpent)
		},
	},
}

// CalculateAchievementLevel determines the highest milestone achieved given the current metric value.
func CalculateAchievementLevel(value float64, maxLevel int, reqFunc func(int) float64) int {
	if value <= 0 || maxLevel <= 0 {
		return 0
	}
	level := 0
	for l := 1; l <= maxLevel; l++ {
		if value >= reqFunc(l) {
			level = l
		} else {
			break
		}
	}
	return level
}

// AchievementStatus contains the evaluated milestone level, progress to next rank, and active buff.
type AchievementStatus struct {
	Achievement
	CurrentLevel int
	CurrentValue float64
	PrevLevelReq float64
	NextLevelReq float64
	ProgressPct  float64
	CurrentBonus float64
	NextBonus    float64
	IsMaxed      bool
}

// FormatBonus returns the human-readable description of the active stat multiplier.
func (as AchievementStatus) FormatBonus() string {
	if as.CurrentLevel <= 0 {
		return "No active bonus (Lvl 0)"
	}
	switch as.ID {
	case AchievementSlayer:
		return fmt.Sprintf("+%.1f%% Attack Damage", as.CurrentBonus*100.0)
	case AchievementTitan:
		return fmt.Sprintf("+%.1f%% Max Health", as.CurrentBonus*100.0)
	case AchievementArtisan:
		return fmt.Sprintf("+%.2f%% Crit Chance", as.CurrentBonus*100.0)
	case AchievementDevastator:
		return fmt.Sprintf("+%.1f%% Crit Damage", as.CurrentBonus*100.0)
	case AchievementIron:
		return fmt.Sprintf("+%.1f%% Iron Drops", as.CurrentBonus*100.0)
	case AchievementSilver:
		return fmt.Sprintf("+%.1f%% Silver Drops", as.CurrentBonus*100.0)
	case AchievementMidas:
		return fmt.Sprintf("+%.1f%% Gold Drops", as.CurrentBonus*100.0)
	case AchievementHighRoller:
		return fmt.Sprintf("+%.2f%% Double Hit", as.CurrentBonus*100.0)
	case AchievementScholar:
		return fmt.Sprintf("+%.1f%% Experience Gain", as.CurrentBonus*100.0)
	case AchievementArchmage:
		return fmt.Sprintf("+%.1f%% Spell Power", as.CurrentBonus*100.0)
	case AchievementBeastmaster:
		return fmt.Sprintf("+%.1f%% Pet Damage", as.CurrentBonus*100.0)
	default:
		return fmt.Sprintf("+%.1f%% Bonus", as.CurrentBonus*100.0)
	}
}

// AchievementBonuses aggregates all percentage-based combat and economic multipliers granted by achievements.
type AchievementBonuses struct {
	AttackPct      float64 // Multiplicative Attack bonus (e.g. 0.15 = +15% Hit)
	HPPct          float64 // Multiplicative MaxHP bonus (e.g. 0.12 = +12% MaxHP)
	CritChance     float64 // Additive Crit Chance bonus (e.g. 0.02 = +2.0% Crit)
	CritDamage     float64 // Additive Crit Damage multiplier bonus (e.g. 0.50 = +50% Crit Damage, up to 2.00 = +200%)
	DropBonusPct   float64 // Additive combined Drop multiplier bonus
	IronBonusPct   float64 // Additive Iron drop bonus (e.g. 0.05 = +5.0% Iron)
	SilverBonusPct float64 // Additive Silver drop bonus (e.g. 0.05 = +5.0% Silver)
	GoldBonusPct   float64 // Additive Gold drop bonus (e.g. 0.05 = +5.0% Gold)
	DoubleHit      float64 // Additive Double Hit chance bonus (e.g. 0.01 = +1.0% Double)
	XPBonusPct     float64 // Additive Experience gain bonus (e.g. 0.05 = +5.0% XP)
	SpellPowerPct  float64 // Additive Spell Power bonus (e.g. 0.15 = +15% Spell Power)
	SpellDamagePct float64 // Alias for SpellPowerPct
	PetDamagePct   float64 // Multiplicative Pet Damage bonus (e.g. 0.20 = +20% Pet Damage, up to 1.00 = +100%)
}

// EvaluateAchievements evaluates all achievements against the provided meta statistics and snapshot.
func EvaluateAchievements(meta MetaStats, snap Snapshot) ([]AchievementStatus, AchievementBonuses) {
	statuses := make([]AchievementStatus, len(AllAchievements))
	var bonuses AchievementBonuses

	for i, ach := range AllAchievements {
		val := ach.ValFunc(meta, snap)
		lvl := CalculateAchievementLevel(val, ach.MaxLevel, ach.ReqFunc)

		var prevReq, nextReq float64
		var progPct float64
		isMaxed := lvl >= ach.MaxLevel

		if isMaxed {
			prevReq = ach.ReqFunc(ach.MaxLevel)
			nextReq = prevReq
			progPct = 1.0
		} else {
			if lvl == 0 {
				prevReq = 0
			} else {
				prevReq = ach.ReqFunc(lvl)
			}
			nextReq = ach.ReqFunc(lvl + 1)
			if nextReq > 0 {
				progPct = math.Min(1.0, math.Max(0.0, val/nextReq))
			}
		}

		curBonus := ach.BonusFunc(lvl)
		nextBonus := curBonus
		if !isMaxed {
			nextBonus = ach.BonusFunc(lvl + 1)
		}

		status := AchievementStatus{
			Achievement:  ach,
			CurrentLevel: lvl,
			CurrentValue: val,
			PrevLevelReq: prevReq,
			NextLevelReq: nextReq,
			ProgressPct:  progPct,
			CurrentBonus: curBonus,
			NextBonus:    nextBonus,
			IsMaxed:      isMaxed,
		}
		statuses[i] = status

		switch ach.ID {
		case AchievementSlayer:
			bonuses.AttackPct += curBonus
		case AchievementTitan:
			bonuses.HPPct += curBonus
		case AchievementArtisan:
			bonuses.CritChance += curBonus
		case AchievementDevastator:
			bonuses.CritDamage += curBonus
		case AchievementIron:
			bonuses.IronBonusPct += curBonus
			bonuses.DropBonusPct += curBonus
		case AchievementSilver:
			bonuses.SilverBonusPct += curBonus
			bonuses.DropBonusPct += curBonus
		case AchievementMidas:
			bonuses.GoldBonusPct += curBonus
			bonuses.DropBonusPct += curBonus
		case AchievementHighRoller:
			bonuses.DoubleHit += curBonus
		case AchievementScholar:
			bonuses.XPBonusPct += curBonus
		case AchievementArchmage:
			bonuses.SpellPowerPct += curBonus
			bonuses.SpellDamagePct += curBonus
		case AchievementBeastmaster:
			bonuses.PetDamagePct += curBonus
		}
	}

	return statuses, bonuses
}
