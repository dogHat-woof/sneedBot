package sorcery

import (
	"testing"
	"time"
)

func TestSorceryCacheAndDefaults(t *testing.T) {
	cache := DefaultCache()
	if cache == nil {
		t.Fatalf("Expected DefaultCache() to be non-nil")
	}

	all := cache.All()
	if len(all) != 8 {
		t.Fatalf("Expected 8 spells across 4 schools, got %d", len(all))
	}

	// 2 spells per school
	for _, el := range AllElements {
		schoolSpells := cache.GetBySchool(el)
		if len(schoolSpells) != 2 {
			t.Errorf("Expected 2 spells for school %s, got %d", el, len(schoolSpells))
		}
	}

	// Verify specific spell properties
	verdant, ok := cache.Get("earth_verdant_growth")
	if !ok || verdant == nil {
		t.Fatalf("Expected to find earth_verdant_growth")
	}
	if !verdant.IsHoT || verdant.HealTicks != 5 {
		t.Errorf("Expected Verdant Growth to be HoT with 5 ticks")
	}

	// Upgrade cost scaling
	cost1 := verdant.UpgradeCost(1)
	cost10 := verdant.UpgradeCost(10)
	cost99 := verdant.UpgradeCost(99)
	if cost1 <= 0 || cost10 <= cost1 {
		t.Errorf("Expected upgrade cost to scale: cost1=%d, cost10=%d", cost1, cost10)
	}
	if cost99 != 0 {
		t.Errorf("Expected level 99 upgrade cost to be 0 (maxed), got %d", cost99)
	}

	// Snapshot generation
	prog := Progress{Unlocked: true, Level: 5}
	snap := verdant.Snapshot(prog)
	if snap.Level != 5 {
		t.Errorf("Expected snapshot level 5, got %d", snap.Level)
	}
	if snap.Heal != verdant.EffectiveHeal(5) {
		t.Errorf("Expected snapshot heal %d, got %d", verdant.EffectiveHeal(5), snap.Heal)
	}
	if snap.Interval != verdant.EffectiveInterval(5) {
		t.Errorf("Expected snapshot interval %v, got %v", verdant.EffectiveInterval(5), snap.Interval)
	}
}

func TestEffectiveIntervalCooldownScaling(t *testing.T) {
	cache := DefaultCache()
	verdant, _ := cache.Get("earth_verdant_growth")

	// Lvl 1 should be base interval: 60s
	iv1 := verdant.EffectiveInterval(1)
	if iv1 != 60*time.Second {
		t.Errorf("Expected level 1 interval 60s, got %v", iv1)
	}

	// Lvl 50 should be between 60s and 10s
	iv50 := verdant.EffectiveInterval(50)
	if iv50 >= 60*time.Second || iv50 <= 10*time.Second {
		t.Errorf("Expected level 50 interval between 60s and 10s, got %v", iv50)
	}

	// Lvl 99 should reach minimum threshold: 10s
	iv99 := verdant.EffectiveInterval(99)
	if iv99 != 10*time.Second {
		t.Errorf("Expected level 99 interval 10s, got %v", iv99)
	}

	// Verify cooldown strictly decreases monotonically with level
	prev := iv1
	for lvl := int64(2); lvl <= 99; lvl++ {
		cur := verdant.EffectiveInterval(lvl)
		if cur > prev {
			t.Errorf("Interval increased at level %d: cur=%v, prev=%v", lvl, cur, prev)
		}
		prev = cur
	}
}

func TestSorceryEffectsScaling(t *testing.T) {
	pyro := &Spell{
		ID:             "test_pyro",
		Name:           "Test Pyro",
		School:         Fire,
		DamageBase:     20,
		DamagePerLevel: 3,
		DoTBase:        6,
		DoTPerLevel:    2,
		DoTTicks:       4,
		Interval:       10 * time.Second,
	}

	// Level 1
	if pyro.EffectiveDamage(1) != 20 {
		t.Errorf("Expected lvl 1 damage 20, got %d", pyro.EffectiveDamage(1))
	}
	if pyro.EffectiveDoT(1) != 6 {
		t.Errorf("Expected lvl 1 DoT 6, got %d", pyro.EffectiveDoT(1))
	}

	// Level 10
	if pyro.EffectiveDamage(10) != 20+9*3 {
		t.Errorf("Expected lvl 10 damage 47, got %d", pyro.EffectiveDamage(10))
	}
	if pyro.EffectiveDoT(10) != 6+9*2 {
		t.Errorf("Expected lvl 10 DoT 24, got %d", pyro.EffectiveDoT(10))
	}

	summary := pyro.EffectSummary(10)
	if summary == "" {
		t.Errorf("Expected non-empty effect summary")
	}
}
