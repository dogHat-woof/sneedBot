package enemy

import (
	"sync"
	"testing"

	"sneeder/pkg/zone"
	"sneeder/resources"
)

func TestLoadFromFS(t *testing.T) {
	cache, err := LoadFromFS(resources.Seeds, "seeds/enemy.json")
	if err != nil {
		t.Fatalf("LoadFromFS failed: %v", err)
	}

	all := cache.All()
	if len(all) < 2 {
		t.Fatalf("Expected at least 2 enemies loaded, got %d", len(all))
	}

	goblin, ok := cache.Get("goblin_scout")
	if !ok || goblin == nil {
		t.Fatalf("Expected to find goblin_scout")
	}
	if goblin.Name != "Goblin Scout" {
		t.Errorf("Expected Goblin Scout, got %s", goblin.Name)
	}
	if goblin.Silver != 55 {
		t.Errorf("Expected early zone goblin scout to have 55 silver, got %d", goblin.Silver)
	}
	if goblin.Iron != 45 {
		t.Errorf("Expected goblin to have 45 iron, got %d", goblin.Iron)
	}
	if goblin.CritChance != 0.05 {
		t.Errorf("Expected goblin crit_chance 0.05, got %f", goblin.CritChance)
	}
	if goblin.CritDamage != 0.50 {
		t.Errorf("Expected goblin crit_damage 0.50, got %f", goblin.CritDamage)
	}

	gladiator, ok := cache.Get("arena_gladiator")
	if !ok || gladiator == nil {
		t.Fatalf("Expected to find arena_gladiator")
	}
	if gladiator.Name != "Gladiator" {
		t.Errorf("Expected Gladiator, got %s", gladiator.Name)
	}
	if gladiator.Silver != 1420 {
		t.Errorf("Expected gladiator to have 1420 silver, got %d", gladiator.Silver)
	}
	if gladiator.Iron != 945 {
		t.Errorf("Expected gladiator to have 945 iron, got %d", gladiator.Iron)
	}
	if gladiator.CritChance != 0.05 {
		t.Errorf("Expected gladiator crit_chance 0.05, got %f", gladiator.CritChance)
	}
	if gladiator.CritDamage != 0.50 {
		t.Errorf("Expected gladiator crit_damage 0.50, got %f", gladiator.CritDamage)
	}
	if gladiator.DoubleHit != 0.10 {
		t.Errorf("Expected gladiator double_hit 0.10, got %f", gladiator.DoubleHit)
	}

	// Non-existent enemy
	_, ok = cache.Get("non_existent_monster")
	if ok {
		t.Errorf("Expected false for non-existent monster")
	}
}

func TestGetByZone(t *testing.T) {
	cache, err := LoadFromFS(resources.Seeds, "seeds/enemy.json")
	if err != nil {
		t.Fatalf("LoadFromFS failed: %v", err)
	}

	grasslandEnemies := cache.GetByZone(zone.Grasslands)
	if len(grasslandEnemies) < 3 {
		t.Errorf("Expected at least 3 enemies in Grasslands, got %d", len(grasslandEnemies))
	}

	forestEnemies := cache.GetByZone(zone.Forest)
	if len(forestEnemies) < 3 {
		t.Errorf("Expected at least 3 enemies in Forest, got %d", len(forestEnemies))
	}

	dungeonEnemies := cache.GetByZone(zone.Dungeon)
	if len(dungeonEnemies) < 3 {
		t.Errorf("Expected at least 3 enemies in Dungeon, got %d", len(dungeonEnemies))
	}

	arenaEnemies := cache.GetByZone(zone.Arena)
	if len(arenaEnemies) < 2 {
		t.Errorf("Expected at least 2 enemies in Arena, got %d", len(arenaEnemies))
	}

	prosperingEnemies := cache.GetByZone(zone.ProsperingGrounds)
	if len(prosperingEnemies) != 9 {
		t.Errorf("Expected 9 enemies in Prospering Grounds (including boss), got %d", len(prosperingEnemies))
	}

	cosmosEnemies := cache.GetByZone(zone.CosmosCanyon)
	if len(cosmosEnemies) != 8 {
		t.Errorf("Expected 8 enemies in Cosmos Canyon (including boss), got %d", len(cosmosEnemies))
	}

	polarEnemies := cache.GetByZone(zone.PolarDesert)
	if len(polarEnemies) != 8 {
		t.Errorf("Expected 8 enemies in Polar Desert (including boss), got %d", len(polarEnemies))
	}

	coralEnemies := cache.GetByZone(zone.CoralJungle)
	if len(coralEnemies) != 8 {
		t.Errorf("Expected 8 enemies in Coral Jungle (including boss), got %d", len(coralEnemies))
	}

	caveEnemies := cache.GetByZone(zone.SusurrousCave)
	if len(caveEnemies) != 8 {
		t.Errorf("Expected 8 enemies in Susurrous Cave (including boss), got %d", len(caveEnemies))
	}

	// Verify multi-zone membership: goblin_scout should be in both Grasslands and Forest
	var foundGrasslandGoblin, foundForestGoblin bool
	for _, e := range grasslandEnemies {
		if e.ID == "goblin_scout" {
			foundGrasslandGoblin = true
		}
	}
	for _, e := range forestEnemies {
		if e.ID == "goblin_scout" {
			foundForestGoblin = true
		}
	}
	if !foundGrasslandGoblin || !foundForestGoblin {
		t.Errorf("Expected goblin_scout in both Grasslands and Forest")
	}
}

func TestEnemyInstance(t *testing.T) {
	tmpl := &Enemy{
		ID:     "slime",
		Name:   "Green Slime",
		Level:  1,
		MaxHP:  50,
		Hit:    5,
		Chance: 0.8,
		XP:        15,
		Silver:    2,
		DoubleHit: 0.15,
	}

	inst := tmpl.NewInstance()
	if inst.CurrentHP != 50 {
		t.Errorf("Expected initial CurrentHP 50, got %d", inst.CurrentHP)
	}

	snap := inst.Snapshot()
	if snap.Name != "Green Slime" || snap.MaxHP != 50 || snap.Silver != 2 || snap.DoubleHit != 0.15 {
		t.Errorf("Snapshot mismatch: %+v", snap)
	}

	// Mutate instance HP
	inst.CurrentHP -= 20
	if inst.CurrentHP != 30 {
		t.Errorf("Expected CurrentHP 30 after damage, got %d", inst.CurrentHP)
	}
	// Template remains untouched
	if tmpl.MaxHP != 50 {
		t.Errorf("Template MaxHP corrupted: %d", tmpl.MaxHP)
	}

	// ModifyHP and HP() methods
	if got := inst.ModifyHP(-15); got != 15 || inst.HP() != 15 {
		t.Errorf("Expected 15 HP after ModifyHP(-15), got %d (HP: %d)", got, inst.HP())
	}
	// Underflow clamping
	if got := inst.ModifyHP(-30); got != 0 || inst.HP() != 0 {
		t.Errorf("Expected 0 HP clamped after underflow, got %d", got)
	}
	// Overflow clamping
	if got := inst.ModifyHP(100); got != 50 || inst.HP() != 50 {
		t.Errorf("Expected 50 HP clamped to MaxHP after overflow, got %d", got)
	}
}

func TestEnemyInstanceThreadSafety(t *testing.T) {
	tmpl := &Enemy{
		Identity:  Identity{ID: "orc", Name: "Orc"},
		BaseStats: BaseStats{MaxHP: 100},
	}
	inst := tmpl.NewInstance()

	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			for range 100 {
				inst.ModifyHP(-5)
				_ = inst.HP()
				_ = inst.Snapshot()
				inst.ModifyHP(5)
			}
		})
	}
	wg.Wait()

	if inst.HP() != 100 {
		t.Errorf("Expected HP to be 100 after balanced concurrent operations, got %d", inst.HP())
	}
}

func TestMythicTreasureRatsAndRarity(t *testing.T) {
	cache, err := LoadFromFS(resources.Seeds, "seeds/enemy.json")
	if err != nil {
		t.Fatalf("LoadFromFS failed: %v", err)
	}

	// 1. Verify RarityFromWeight mapping
	if RarityFromWeight(2) != RarityMythic {
		t.Errorf("Expected weight 2 to be Mythic, got %s", RarityFromWeight(2))
	}
	if RarityFromWeight(10) != RarityEpic {
		t.Errorf("Expected weight 10 to be Epic, got %s", RarityFromWeight(10))
	}
	if RarityFromWeight(25) != RarityRare {
		t.Errorf("Expected weight 25 to be Rare, got %s", RarityFromWeight(25))
	}
	if RarityFromWeight(60) != RarityUncommon {
		t.Errorf("Expected weight 60 to be Uncommon, got %s", RarityFromWeight(60))
	}
	if RarityFromWeight(100) != RarityCommon {
		t.Errorf("Expected weight 100 to be Common, got %s", RarityFromWeight(100))
	}

	// 2. Verify all 9 zones contain a Mythic Treasure Rat
	zones := []zone.ID{
		zone.ProsperingGrounds,
		zone.Grasslands,
		zone.Forest,
		zone.Dungeon,
		zone.Arena,
		zone.CosmosCanyon,
		zone.PolarDesert,
		zone.CoralJungle,
		zone.SusurrousCave,
	}

	for _, zID := range zones {
		enemies := cache.GetByZone(zID)
		var foundRat *Enemy
		for _, e := range enemies {
			if e.Name == "Treasure Rat" {
				foundRat = e
				break
			}
		}

		if foundRat == nil {
			t.Fatalf("Zone %s is missing Treasure Rat", zID)
		}
		if foundRat.Rarity() != RarityMythic {
			t.Errorf("Treasure Rat in %s must be Mythic rarity, got %s", zID, foundRat.Rarity())
		}
		if foundRat.Weight > 5 {
			t.Errorf("Treasure Rat in %s must have mythic weight <= 5, got %d", zID, foundRat.Weight)
		}
		if foundRat.Ticket != 1 {
			t.Errorf("Treasure Rat in %s must drop 1 ticket, got %d", zID, foundRat.Ticket)
		}
		if foundRat.MaxHP < 200 {
			t.Errorf("Treasure Rat in %s must be hearty (high HP), got %d", zID, foundRat.MaxHP)
		}

		if !foundRat.IsTreasureRat() {
			t.Errorf("Treasure Rat in %s must return IsTreasureRat() == true", zID)
		}

		// Snapshot check
		inst := foundRat.NewInstance()
		snap := inst.Snapshot()
		if snap.Ticket != 1 || snap.Rarity() != RarityMythic || !snap.IsTreasureRat() {
			t.Errorf("Snapshot for %s Treasure Rat mismatch: Ticket=%d, Rarity=%s, IsTreasureRat=%v",
				zID, snap.Ticket, snap.Rarity(), snap.IsTreasureRat())
		}
	}

	// 3. Verify every zone has Common, Uncommon, Rare, Epic, and Mythic enemies
	allRarities := []Rarity{RarityCommon, RarityUncommon, RarityRare, RarityEpic, RarityMythic}
	for _, zID := range zones {
		enemies := cache.GetByZone(zID)
		seen := make(map[Rarity]bool)
		for _, e := range enemies {
			seen[e.Rarity()] = true
		}
		for _, r := range allRarities {
			if !seen[r] {
				t.Errorf("Zone %s is missing %s rarity enemy", zID, r)
			}
		}
	}
}

func TestZoneResourceDropTiers(t *testing.T) {
	cache, err := LoadFromFS(resources.Seeds, "seeds/enemy.json")
	if err != nil {
		t.Fatalf("LoadFromFS failed: %v", err)
	}

	// 1. Early zones must NOT drop premature gold
	earlyZones := []zone.ID{zone.ProsperingGrounds, zone.Grasslands}
	for _, z := range earlyZones {
		enemies := cache.GetByZone(z)
		for _, e := range enemies {
			if e.Iron <= 0 {
				t.Errorf("Enemy %s in early zone %s must drop positive iron, got %d", e.ID, z, e.Iron)
			}
			if e.Gold != 0 {
				t.Errorf("Enemy %s in early zone %s must not drop gold (got %d)", e.ID, z, e.Gold)
			}
		}
	}

	// 2. Grasslands introduces silver drops
	grasslandsEnemies := cache.GetByZone(zone.Grasslands)
	var hasSilver bool
	for _, e := range grasslandsEnemies {
		if e.Silver > 0 {
			hasSilver = true
		}
	}
	if !hasSilver {
		t.Errorf("Grasslands zone should introduce early silver drops")
	}

	// 3. Dungeon must drop silver, but no premature gold
	dungeonEnemies := cache.GetByZone(zone.Dungeon)
	for _, e := range dungeonEnemies {
		if e.Silver <= 0 {
			t.Errorf("Dungeon enemy %s must drop silver, got %d", e.ID, e.Silver)
		}
		if e.Gold != 0 {
			t.Errorf("Dungeon enemy %s should not drop premature gold, got %d", e.ID, e.Gold)
		}
	}

	// 4. Verify Iron per 100 HP increases strictly across Zones 1-9 and Silver > Iron in Zones 2-9
	orderedZones := []zone.ID{
		zone.ProsperingGrounds,
		zone.Grasslands,
		zone.Forest,
		zone.Dungeon,
		zone.Arena,
		zone.CosmosCanyon,
		zone.PolarDesert,
		zone.CoralJungle,
		zone.SusurrousCave,
	}
	var prevIronPer100HP float64
	for idx, z := range orderedZones {
		enemies := cache.GetByZone(z)
		var totalHP, totalIron, totalSilver, totalGold int64
		var totalWeight int
		for _, e := range enemies {
			w := max(1, e.Weight)
			totalWeight += w
			totalHP += e.MaxHP * int64(w)
			totalIron += e.Iron * int64(w)
			totalSilver += e.Silver * int64(w)
			totalGold += e.Gold * int64(w)
			if idx >= 1 && e.Silver <= e.Iron {
				t.Errorf("Zone %s enemy %s should drop more Silver (%d) than Iron (%d)", z, e.ID, e.Silver, e.Iron)
			}
			if idx >= 4 && e.ID != "stone_golem" && e.Gold <= e.Silver {
				t.Errorf("Zone %s enemy %s should drop more Gold (%d) than Silver (%d)", z, e.ID, e.Gold, e.Silver)
			}
		}
		ironPer100HP := float64(totalIron) / float64(totalHP) * 100.0
		if ironPer100HP <= prevIronPer100HP {
			t.Errorf("Zone %s Iron/100HP (%.2f) must be strictly higher than previous zone (%.2f)", z, ironPer100HP, prevIronPer100HP)
		}
		prevIronPer100HP = ironPer100HP
	}

	// 5. Enigmatic Abysm bosses must drop scaled Night Crystals
	abysmEnemies := cache.GetByZone(zone.EnigmaticAbysm)
	for _, e := range abysmEnemies {
		if e.NightCrystal < 60000 {
			t.Errorf("Enigmatic Abysm boss %s must drop >= 60000 Night Crystals, got %d", e.ID, e.NightCrystal)
		}
	}
}


