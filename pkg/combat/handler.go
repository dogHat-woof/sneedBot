// handler.go implements the action pipeline middleware for damage calculation,
// hit accuracy, critical hit amplification, and lifesteal siphon mechanics.

package combat

import (
	"math"
	"math/rand/v2"
)

// HitContext carries state for a single attack action across pipeline steps.
type HitContext struct {
	AttackerName string
	TargetName   string
	TargetHP     int64
	BaseHit      int64
	Chance       float64
	CritChance   float64
	CritDamage   float64
	LifestealPct float64
	DoubleHit    float64
	IsMiss       bool
	IsCrit       bool
	IsDoubleHit  bool
	IsPet        bool
	IsEnemy      bool

	// Modifiers/Effects populated by handlers
	DamageDealt int64
	Lifesteal   int64
	LootDropped []string // e.g. item IDs or XP
}

func IsMiss(chance float64) bool {
	return rand.Float64() > chance
}

func CalcDamage(maxVal int64, floorPct float64) int64 {
	if maxVal <= 0 {
		return 0
	}
	floorPct = min(1.0, max(0.0, floorPct))
	minVal := int64(math.Floor(float64(maxVal) * floorPct))
	if minVal >= maxVal {
		return maxVal
	}
	return rand.N(maxVal-minVal+1) + minVal
}

// ActionHandler modifies the HitContext in a chainable step
type ActionHandler func(ctx *HitContext)

// Standard Attack Calculation Handler
func BasicAttackHandler(floorPct float64) ActionHandler {
	return func(ctx *HitContext) {
		if IsMiss(ctx.Chance) {
			ctx.IsMiss = true
			return
		}
		baseDmg := CalcDamage(ctx.BaseHit, floorPct)
		if ctx.CritChance > 0 && rand.Float64() < ctx.CritChance {
			ctx.IsCrit = true
			bonus := int64(math.Round(float64(baseDmg) * ctx.CritDamage))
			if bonus < 1 && ctx.CritDamage > 0 && baseDmg > 0 {
				bonus = 1
			}
			ctx.DamageDealt = baseDmg + bonus
		} else {
			ctx.DamageDealt = baseDmg
		}
		if ctx.DamageDealt < 1 && ctx.BaseHit > 0 {
			ctx.DamageDealt = 1
		}
	}
}

// LifestealHandler applies lifesteal after basic damage calculation.
// If fixedPct is provided and > 0, it uses that fixed percentage.
// Otherwise, it dynamically reads ctx.LifestealPct from the attacker.
func LifestealHandler(fixedPct ...float64) ActionHandler {
	return func(ctx *HitContext) {
		if ctx.IsMiss || ctx.DamageDealt <= 0 {
			return
		}
		pct := ctx.LifestealPct
		if len(fixedPct) > 0 && fixedPct[0] > 0 {
			pct = fixedPct[0]
		}
		if pct <= 0 {
			return
		}
		stolen := int64(math.Round(float64(ctx.DamageDealt) * pct))
		if stolen < 1 && pct > 0 {
			stolen = 1
		}
		ctx.Lifesteal = stolen
	}
}
