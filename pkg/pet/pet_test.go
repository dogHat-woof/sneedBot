package pet

import (
	"testing"
	"time"

	"sneeder/resources"
)

func TestPetCacheAndLoading(t *testing.T) {
	cache, err := LoadFromFS(resources.Seeds, "seeds/pet.json")
	if err != nil {
		t.Fatalf("Failed to load pet cache: %v", err)
	}

	all := cache.All()
	if len(all) != 7 {
		t.Fatalf("Expected 7 pets, got %d", len(all))
	}

	// Verify exact order and IDs
	expectedIDs := []string{
		"trusty_mouse",
		"friendly_bat",
		"rumble_rodent",
		"regal_hawk",
		"black_snake",
		"loyal_wolf",
		"chuck",
	}

	for i, id := range expectedIDs {
		if all[i].ID != id {
			t.Errorf("Pet %d ID mismatch: expected %s, got %s", i, id, all[i].ID)
		}
	}

	// Test Trusty Mouse
	mouse, ok := cache.Get("trusty_mouse")
	if !ok {
		t.Fatalf("Trusty mouse not found")
	}
	if mouse.UnlockPercent != 0.0 {
		t.Errorf("Expected trusty mouse unlock percent 0.0, got %f", mouse.UnlockPercent)
	}
	if !mouse.IsUnlocked(0.0, false) {
		t.Errorf("Expected trusty mouse unlocked at 0.0%% bestiary")
	}
	if mouse.Interval != 12*time.Second {
		t.Errorf("Expected trusty mouse interval 12s, got %v", mouse.Interval)
	}
	if mouse.BuffSummary() != "No Player Buffs (Companion Attack Only)" {
		t.Errorf("Expected trusty mouse to have no player buffs, got %q", mouse.BuffSummary())
	}

	// Verify other unlock thresholds
	thresholds := map[string]float64{
		"friendly_bat":  20.0,
		"rumble_rodent": 40.0,
		"regal_hawk":    60.0,
		"black_snake":   80.0,
		"loyal_wolf":    100.0,
	}

	for id, thresh := range thresholds {
		p, ok := cache.Get(id)
		if !ok {
			t.Fatalf("Pet %s not found", id)
		}
		if p.UnlockPercent != thresh {
			t.Errorf("Pet %s expected unlock %.1f%%, got %.1f%%", id, thresh, p.UnlockPercent)
		}
		if p.IsUnlocked(thresh-0.1, false) {
			t.Errorf("Pet %s should not be unlocked at %.1f%%", id, thresh-0.1)
		}
		if !p.IsUnlocked(thresh, false) {
			t.Errorf("Pet %s should be unlocked at %.1f%%", id, thresh)
		}
	}

	// Test Chuck
	chuck, ok := cache.Get("chuck")
	if !ok {
		t.Fatalf("Chuck not found in cache")
	}
	if chuck.Name != "Chuck" || chuck.Description != "Formerly Sneed" {
		t.Errorf("Chuck name/description mismatch: %s / %s", chuck.Name, chuck.Description)
	}
	chuckSnap := chuck.Snapshot(Progress{Level: 150, XP: 0})
	if chuckSnap.Level != 150 {
		t.Errorf("Expected Chuck to have unlimited level (150), got %d", chuckSnap.Level)
	}
}

func TestPetProgressionAndEffectiveHit(t *testing.T) {
	p := &Pet{
		ID:          "friendly_bat",
		Name:        "Friendly Bat",
		BaseHit:     6,
		HitPerLevel: 1,
		Chance:      0.75,
		CritChance:  0.05,
		CritDamage:  0.25,
		Interval:    9500 * time.Millisecond,
		BuffChance:  0.05,
	}

	if hit1 := p.EffectiveHit(1); hit1 != 6 {
		t.Errorf("Expected Level 1 hit to be 6, got %d", hit1)
	}
	if hit2 := p.EffectiveHit(2); hit2 != 7 {
		t.Errorf("Expected Level 2 hit to be 7, got %d", hit2)
	}
	if hit10 := p.EffectiveHit(10); hit10 != 15 {
		t.Errorf("Expected Level 10 hit to be 15, got %d", hit10)
	}

	snap := p.Snapshot(Progress{Level: 3, XP: 45})
	if snap.Level != 3 || snap.Hit != 8 || snap.ReqXP != 450 {
		t.Errorf("Snapshot mismatch: %+v", snap)
	}
	if snap.BuffDesc == "" {
		t.Errorf("Expected non-empty BuffDesc")
	}
}
