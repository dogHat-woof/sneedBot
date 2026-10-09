package combat

import (
	"testing"
)

func TestCalcDamage(t *testing.T) {
	// Test non-positive max
	if dmg := CalcDamage(0, 0.5); dmg != 0 {
		t.Errorf("CalcDamage(0, 0.5) = %d, want 0", dmg)
	}
	if dmg := CalcDamage(-10, 0.5); dmg != 0 {
		t.Errorf("CalcDamage(-10, 0.5) = %d, want 0", dmg)
	}

	// Test floorPct boundary values
	if dmg := CalcDamage(100, 1.0); dmg != 100 {
		t.Errorf("CalcDamage(100, 1.0) = %d, want 100", dmg)
	}
	if dmg := CalcDamage(100, 1.5); dmg != 100 {
		t.Errorf("CalcDamage(100, 1.5) = %d, want 100", dmg)
	}

	// Test standard damage range over iterations
	max := int64(100)
	floorPct := 0.2
	expectedMin := int64(20)

	for i := 0; i < 100; i++ {
		dmg := CalcDamage(max, floorPct)
		if dmg < expectedMin || dmg > max {
			t.Fatalf("CalcDamage(%d, %f) = %d; out of range [%d, %d]", max, floorPct, dmg, expectedMin, max)
		}
	}
}

func TestBasicAttackHandler(t *testing.T) {
	handler := BasicAttackHandler(0.5)

	// Test guaranteed miss (chance = 0)
	missCtx := &HitContext{
		BaseHit: 50,
		Chance:  0.0,
	}
	handler(missCtx)
	if !missCtx.IsMiss {
		t.Errorf("Expected missCtx.IsMiss to be true with chance 0.0")
	}
	if missCtx.DamageDealt != 0 {
		t.Errorf("Expected miss damage to be 0, got %d", missCtx.DamageDealt)
	}

	// Test guaranteed hit (chance = 1.0)
	hitCtx := &HitContext{
		BaseHit: 50,
		Chance:  1.0,
	}
	handler(hitCtx)
	if hitCtx.IsMiss {
		t.Errorf("Expected hitCtx.IsMiss to be false with chance 1.0")
	}
	if hitCtx.DamageDealt < 25 || hitCtx.DamageDealt > 50 {
		t.Errorf("Expected hit damage in [25, 50], got %d", hitCtx.DamageDealt)
	}
}

func TestLifestealHandler(t *testing.T) {
	handler := LifestealHandler(0.20) // 20% lifesteal

	// On miss: no lifesteal
	missCtx := &HitContext{
		IsMiss:      true,
		DamageDealt: 0,
	}
	handler(missCtx)
	if missCtx.Lifesteal != 0 {
		t.Errorf("Expected 0 lifesteal on miss, got %d", missCtx.Lifesteal)
	}

	// On 0 damage: no lifesteal
	zeroDmgCtx := &HitContext{
		IsMiss:      false,
		DamageDealt: 0,
	}
	handler(zeroDmgCtx)
	if zeroDmgCtx.Lifesteal != 0 {
		t.Errorf("Expected 0 lifesteal on 0 damage, got %d", zeroDmgCtx.Lifesteal)
	}

	// On positive damage: 20% of 100 = 20
	hitCtx := &HitContext{
		IsMiss:      false,
		DamageDealt: 100,
	}
	handler(hitCtx)
	if hitCtx.Lifesteal != 20 {
		t.Errorf("Expected 20 lifesteal for 100 damage at 20%%, got %d", hitCtx.Lifesteal)
	}

	// Dynamic handler reading ctx.LifestealPct
	dynHandler := LifestealHandler()
	dynCtx := &HitContext{
		IsMiss:       false,
		DamageDealt:  50,
		LifestealPct: 0.10, // 10% dynamic
	}
	dynHandler(dynCtx)
	if dynCtx.Lifesteal != 5 {
		t.Errorf("Expected 5 dynamic lifesteal for 50 damage at 10%%, got %d", dynCtx.Lifesteal)
	}

	// Dynamic handler with 0% lifesteal
	zeroPctCtx := &HitContext{
		IsMiss:       false,
		DamageDealt:  50,
		LifestealPct: 0.0,
	}
	dynHandler(zeroPctCtx)
	if zeroPctCtx.Lifesteal != 0 {
		t.Errorf("Expected 0 lifesteal when LifestealPct is 0, got %d", zeroPctCtx.Lifesteal)
	}
}

func TestBasicAttackHandlerCrit(t *testing.T) {
	handler := BasicAttackHandler(1.0) // 100% floor so base damage is deterministic (equal to BaseHit)

	// Test 1: Guaranteed crit (chance 1.0, crit chance 1.0, 50% crit damage)
	critCtx := &HitContext{
		BaseHit:    100,
		Chance:     1.0,
		CritChance: 1.0,
		CritDamage: 0.50,
	}
	handler(critCtx)

	if !critCtx.IsCrit {
		t.Errorf("Expected IsCrit to be true when CritChance is 1.0")
	}
	if critCtx.DamageDealt != 150 { // 100 + 50% = 150
		t.Errorf("Expected DamageDealt 150 with 50%% crit damage, got %d", critCtx.DamageDealt)
	}

	// Test 2: Zero crit chance (chance 1.0, crit chance 0.0)
	noCritCtx := &HitContext{
		BaseHit:    100,
		Chance:     1.0,
		CritChance: 0.0,
		CritDamage: 0.50,
	}
	handler(noCritCtx)

	if noCritCtx.IsCrit {
		t.Errorf("Expected IsCrit to be false when CritChance is 0.0")
	}
	if noCritCtx.DamageDealt != 100 {
		t.Errorf("Expected DamageDealt 100 with no crit, got %d", noCritCtx.DamageDealt)
	}
}
