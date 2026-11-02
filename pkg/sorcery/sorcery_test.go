package sorcery

import (
	"strings"
	"testing"
	"time"
)

func TestSorceryCacheAndDefaults(t *testing.T) {
	cache := DefaultCache()
	if cache == nil {
		t.Fatalf("Expected DefaultCache() to be non-nil")
	}

	all := cache.All()
	if len(all) != 12 {
		t.Fatalf("Expected 12 spells across 4 schools, got %d", len(all))
	}

	// 3 spells per school
	for _, el := range AllElements {
		schoolSpells := cache.GetBySchool(el)
		if len(schoolSpells) != 3 {
			t.Errorf("Expected 3 spells for school %s, got %d", el, len(schoolSpells))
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

	// Verify Water spells are balanced in line with Verdant Growth
	tidal, ok := cache.Get("water_tidal_surge")
	if !ok || tidal == nil {
		t.Fatalf("Expected to find water_tidal_surge")
	}
	if tidal.Interval != 60*time.Second || tidal.IntervalMin != 12*time.Second || tidal.HealBase != 10 || tidal.HealPerLevel != 4 {
		t.Errorf("Unexpected Tidal Surge balance values: %+v", tidal)
	}

	ocean, ok := cache.Get("water_ocean_embrace")
	if !ok || ocean == nil {
		t.Fatalf("Expected to find water_ocean_embrace")
	}
	if ocean.Interval != 65*time.Second || ocean.IntervalMin != 12*time.Second || ocean.HealBase != 16 || ocean.HealPerLevel != 6 {
		t.Errorf("Unexpected Ocean Embrace balance values: %+v", ocean)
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

func TestAllDefaultSpellsEffectsAndPrintouts(t *testing.T) {
	cache := DefaultCache()
	spells := cache.All()
	if len(spells) != 12 {
		t.Fatalf("Expected 12 default spells, got %d", len(spells))
	}

	for _, s := range spells {
		for lvl := int64(1); lvl <= 20; lvl += 5 {
			snap := s.Snapshot(Progress{Unlocked: true, Level: lvl})

			switch s.ID {
			case "earth_verdant_growth":
				if snap.Heal <= 0 || !snap.IsHoT || snap.HealTicks <= 0 {
					t.Errorf("earth_verdant_growth: expected HoT heal > 0, got %d", snap.Heal)
				}
				if snap.Damage != 0 || snap.DoT != 0 || snap.BuffSpeed != 0 || snap.BuffCritChance != 0 || snap.BuffCritDamage != 0 {
					t.Errorf("earth_verdant_growth: unexpected non-heal effects at lvl %d: %+v", lvl, snap)
				}
				if !strings.Contains(snap.EffectDesc, "Heal") {
					t.Errorf("earth_verdant_growth: unexpected effect desc %q", snap.EffectDesc)
				}

			case "earth_toxic_spores":
				if snap.Damage <= 0 || snap.DoT <= 0 || snap.DoTTicks <= 0 {
					t.Errorf("earth_toxic_spores: expected damage and DoT > 0")
				}
				if snap.Heal != 0 || snap.BuffSpeed != 0 || snap.BuffCritChance != 0 || snap.BuffCritDamage != 0 {
					t.Errorf("earth_toxic_spores: unexpected non-damage effects at lvl %d: %+v", lvl, snap)
				}
				if !strings.Contains(snap.EffectDesc, "Poison") || !strings.Contains(snap.EffectDesc, "Strike") {
					t.Errorf("earth_toxic_spores: unexpected effect desc %q", snap.EffectDesc)
				}

			case "fire_flame_dart", "fire_pyroclasm":
				if snap.Damage <= 0 || snap.DoT <= 0 || snap.DoTTicks <= 0 {
					t.Errorf("%s: expected damage and DoT > 0", s.ID)
				}
				if snap.Heal != 0 || snap.BuffSpeed != 0 || snap.BuffCritChance != 0 || snap.BuffCritDamage != 0 {
					t.Errorf("%s: unexpected non-fire effects at lvl %d: %+v", s.ID, lvl, snap)
				}
				if !strings.Contains(snap.EffectDesc, "Burn") || !strings.Contains(snap.EffectDesc, "Strike") {
					t.Errorf("%s: unexpected effect desc %q", s.ID, snap.EffectDesc)
				}

			case "water_tidal_surge", "water_ocean_embrace":
				if snap.Heal <= 0 || snap.IsHoT {
					t.Errorf("%s: expected burst heal > 0 and IsHoT=false", s.ID)
				}
				if snap.Damage != 0 || snap.DoT != 0 || snap.BuffSpeed != 0 || snap.BuffCritChance != 0 || snap.BuffCritDamage != 0 {
					t.Errorf("%s: unexpected non-heal effects at lvl %d: %+v", s.ID, lvl, snap)
				}
				if !strings.Contains(snap.EffectDesc, "Burst Heal") {
					t.Errorf("%s: unexpected effect desc %q", s.ID, snap.EffectDesc)
				}

			case "wind_zephyr_flurry":
				if snap.BuffSpeed <= 0 || snap.BuffDuration <= 0 {
					t.Errorf("wind_zephyr_flurry: expected BuffSpeed > 0, got %f", snap.BuffSpeed)
				}
				// CRITICAL CHECK: Zephyr Flurry MUST NEVER have crit chance or crit damage!
				if snap.BuffCritChance != 0 {
					t.Errorf("wind_zephyr_flurry: expected 0 BuffCritChance at lvl %d, got %f", lvl, snap.BuffCritChance)
				}
				if snap.BuffCritDamage != 0 {
					t.Errorf("wind_zephyr_flurry: expected 0 BuffCritDamage at lvl %d, got %f", lvl, snap.BuffCritDamage)
				}
				if snap.Heal != 0 || snap.Damage != 0 || snap.DoT != 0 {
					t.Errorf("wind_zephyr_flurry: unexpected damage/heal at lvl %d: %+v", lvl, snap)
				}
				if !strings.Contains(snap.EffectDesc, "Speed") || strings.Contains(snap.EffectDesc, "Crit") {
					t.Errorf("wind_zephyr_flurry: effect desc should mention Speed and NOT Crit, got %q", snap.EffectDesc)
				}

			case "wind_tailwind_surge":
				if snap.BuffCritChance <= 0 || snap.BuffCritDamage <= 0 || snap.BuffDuration <= 0 {
					t.Errorf("wind_tailwind_surge: expected CritChance and CritDamage > 0")
				}
				// CRITICAL CHECK: Tailwind Surge MUST NEVER have speed buff!
				if snap.BuffSpeed != 0 {
					t.Errorf("wind_tailwind_surge: expected 0 BuffSpeed at lvl %d, got %f", lvl, snap.BuffSpeed)
				}
				if snap.Heal != 0 || snap.Damage != 0 || snap.DoT != 0 {
					t.Errorf("wind_tailwind_surge: unexpected damage/heal at lvl %d: %+v", lvl, snap)
				}
				if !strings.Contains(snap.EffectDesc, "Crit") || strings.Contains(snap.EffectDesc, "Speed") {
					t.Errorf("wind_tailwind_surge: effect desc should mention Crit and NOT Speed, got %q", snap.EffectDesc)
				}

			case "earth_seismic_slam":
				if snap.Damage <= 0 || snap.DoT != 0 || snap.Heal != 0 {
					t.Errorf("earth_seismic_slam: expected pure damage strike > 0 at lvl %d, got dmg=%d dot=%d heal=%d", lvl, snap.Damage, snap.DoT, snap.Heal)
				}
				if !strings.Contains(snap.EffectDesc, "Strike") {
					t.Errorf("earth_seismic_slam: effect desc should mention Strike, got %q", snap.EffectDesc)
				}

			case "fire_combustion":
				if snap.Damage != 0 || snap.DoT <= 0 || snap.DoTTicks <= 0 {
					t.Errorf("fire_combustion: expected pure DoT burn at lvl %d, got dmg=%d dot=%d ticks=%d", lvl, snap.Damage, snap.DoT, snap.DoTTicks)
				}
				if !strings.Contains(snap.EffectDesc, "Burn") {
					t.Errorf("fire_combustion: effect desc should mention Burn, got %q", snap.EffectDesc)
				}

			case "water_glacial_grasp":
				if snap.Damage <= 0 || snap.SlowEnemy <= 0 || snap.SlowDuration <= 0 {
					t.Errorf("water_glacial_grasp: expected damage strike + slow at lvl %d, got dmg=%d slow=%f", lvl, snap.Damage, snap.SlowEnemy)
				}

			case "wind_feral_tempest":
				if snap.Damage <= 0 || snap.BuffPetSpeed <= 0 || snap.BuffDuration <= 0 {
					t.Errorf("wind_feral_tempest: expected damage strike + companion speed buff at lvl %d, got dmg=%d petSpeed=%f", lvl, snap.Damage, snap.BuffPetSpeed)
				}
			}
		}
	}
}

func TestZeroGuardsOnEffectiveBuffs(t *testing.T) {
	emptySpell := &Spell{
		ID:   "blank",
		Name: "Blank",
	}

	for lvl := int64(1); lvl <= 50; lvl++ {
		if emptySpell.EffectiveHeal(lvl) != 0 {
			t.Errorf("Expected 0 heal at lvl %d, got %d", lvl, emptySpell.EffectiveHeal(lvl))
		}
		if emptySpell.EffectiveDamage(lvl) != 0 {
			t.Errorf("Expected 0 damage at lvl %d, got %d", lvl, emptySpell.EffectiveDamage(lvl))
		}
		if emptySpell.EffectiveDoT(lvl) != 0 {
			t.Errorf("Expected 0 DoT at lvl %d, got %d", lvl, emptySpell.EffectiveDoT(lvl))
		}
		if emptySpell.EffectiveBuffSpeed(lvl) != 0 {
			t.Errorf("Expected 0 BuffSpeed at lvl %d, got %f", lvl, emptySpell.EffectiveBuffSpeed(lvl))
		}
		if emptySpell.EffectiveBuffCritChance(lvl) != 0 {
			t.Errorf("Expected 0 BuffCritChance at lvl %d, got %f", lvl, emptySpell.EffectiveBuffCritChance(lvl))
		}
		if emptySpell.EffectiveBuffCritDamage(lvl) != 0 {
			t.Errorf("Expected 0 BuffCritDamage at lvl %d, got %f", lvl, emptySpell.EffectiveBuffCritDamage(lvl))
		}
	}
}
