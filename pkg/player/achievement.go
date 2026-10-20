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
	// AchievementMidas boosts Resource Drops based on GoldGained.
	AchievementMidas AchievementID = "midas"
	// AchievementHighRoller boosts Double Hit Chance based on TicketsRedeemed.
	AchievementHighRoller AchievementID = "high_roller"
	// AchievementScholar boosts XP Gain based on unique enemy discoveries in the Bestiary.
	AchievementScholar AchievementID = "scholar"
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
		ID:          AchievementMidas,
		Name:        "Midas Touch",
		Icon:        "👑",
		Category:    "Economy",
		Description: "Amass royal gold wealth to unlock richer resource discovery rates.",
		BuffDesc:    "+0.25% Resource Drops per level (Iron, Silver, Gold)",
		MetricName:  "Lifetime Gold Gained",
		Unit:        "Gold",
		MaxLevel:    MaxAchievementLevel,
		ReqFunc: func(l int) float64 {
			return intSum(l, func(i int) int {
				return 1 + i + (i*i)/20
			})
		},
		BonusFunc: func(l int) float64 {
			return float64(l) * 0.0025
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
		Name:        "Bestiary Scholar",
		Icon:        "📖",
		Category:    "Discovery",
		Description: "Discover and defeat unique monster species across the world.",
		BuffDesc:    "+0.5% XP Gain per unique species discovered",
		MetricName:  "Species Discovered",
		Unit:        "species",
		MaxLevel:    MaxAchievementLevel,
		ReqFunc: func(l int) float64 {
			return float64(l)
		},
		BonusFunc: func(l int) float64 {
			return float64(l) * 0.005
		},
		ValFunc: func(meta MetaStats, snap Snapshot) float64 {
			count := 0
			for _, defeats := range meta.EnemyDefeats {
				if defeats > 0 {
					count++
				}
			}
			return float64(count)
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

// FormatProgress returns a formatted string of current progress vs required next milestone.
func (as AchievementStatus) FormatProgress() string {
	if as.IsMaxed {
		return fmt.Sprintf("%.0f %s (MAX LEVEL %d)", as.CurrentValue, as.Unit, as.MaxLevel)
	}
	needed := math.Max(0, as.NextLevelReq-as.CurrentValue)
	return fmt.Sprintf("%.0f / %.0f %s (%.1f%%, %.0f needed)",
		as.CurrentValue, as.NextLevelReq, as.Unit, as.ProgressPct*100.0, needed)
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
	case AchievementMidas:
		return fmt.Sprintf("+%.2f%% Resource Drops", as.CurrentBonus*100.0)
	case AchievementHighRoller:
		return fmt.Sprintf("+%.2f%% Double Hit", as.CurrentBonus*100.0)
	case AchievementScholar:
		return fmt.Sprintf("+%.1f%% Experience Gain", as.CurrentBonus*100.0)
	default:
		return fmt.Sprintf("+%.1f%% Bonus", as.CurrentBonus*100.0)
	}
}

// AchievementBonuses aggregates all percentage-based combat and economic multipliers granted by achievements.
type AchievementBonuses struct {
	AttackPct    float64 // Multiplicative Attack bonus (e.g. 0.15 = +15% Hit)
	HPPct        float64 // Multiplicative MaxHP bonus (e.g. 0.12 = +12% MaxHP)
	CritChance   float64 // Additive Crit Chance bonus (e.g. 0.02 = +2.0% Crit)
	DropBonusPct float64 // Additive Drop multiplier bonus (e.g. 0.05 = +5.0% Drops)
	DoubleHit    float64 // Additive Double Hit chance bonus (e.g. 0.01 = +1.0% Double)
	XPBonusPct   float64 // Additive Experience gain bonus (e.g. 0.05 = +5.0% XP)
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

		if lvl == 0 {
			prevReq = 0
			nextReq = ach.ReqFunc(1)
			if nextReq > 0 {
				progPct = math.Min(1.0, math.Max(0.0, val/nextReq))
			}
		} else if isMaxed {
			prevReq = ach.ReqFunc(ach.MaxLevel)
			nextReq = prevReq
			progPct = 1.0
		} else {
			prevReq = ach.ReqFunc(lvl)
			nextReq = ach.ReqFunc(lvl + 1)
			span := nextReq - prevReq
			if span > 0 {
				progPct = math.Min(1.0, math.Max(0.0, (val-prevReq)/span))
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
		case AchievementMidas:
			bonuses.DropBonusPct += curBonus
		case AchievementHighRoller:
			bonuses.DoubleHit += curBonus
		case AchievementScholar:
			bonuses.XPBonusPct += curBonus
		}
	}

	return statuses, bonuses
}
