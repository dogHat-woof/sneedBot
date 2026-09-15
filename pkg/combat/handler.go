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
	IsMiss       bool

	// Modifiers/Effects populated by handlers
	DamageDealt int64
	Lifesteal   int64
	LootDropped []string // e.g. item IDs or XP
}

func IsMiss(chance float64) bool {
	return rand.Float64() > chance
}

func CalcDamage(max int64, floorPct float64) int64 {
	min := int64(math.Floor(float64(max) * float64(floorPct)))

	if min > max {
		min = max
	}
	return rand.N(max-min+1) + min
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
		ctx.DamageDealt = CalcDamage(ctx.BaseHit, floorPct)
	}
}

// Lifesteal Handler (Applies after basic damage calculation)
func LifestealHandler(pct float64) ActionHandler {
	return func(ctx *HitContext) {
		if ctx.IsMiss || ctx.DamageDealt <= 0 {
			return
		}
		ctx.Lifesteal = int64(float64(ctx.DamageDealt) * pct)
	}
}
