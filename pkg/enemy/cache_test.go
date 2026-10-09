package enemy

import (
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
	if goblin.Silver <= 0 {
		t.Errorf("Expected goblin to have silver reward, got %d", goblin.Silver)
	}
	if goblin.Iron != 3 {
		t.Errorf("Expected goblin to have 3 iron, got %d", goblin.Iron)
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
	if gladiator.Gold != 1 {
		t.Errorf("Expected gladiator to have 1 gold, got %d", gladiator.Gold)
	}
	if gladiator.CritChance != 0.05 {
		t.Errorf("Expected gladiator crit_chance 0.05, got %f", gladiator.CritChance)
	}
	if gladiator.CritDamage != 0.50 {
		t.Errorf("Expected gladiator crit_damage 0.50, got %f", gladiator.CritDamage)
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
	if len(grasslandEnemies) == 0 {
		t.Errorf("Expected enemies in Grasslands zone")
	}

	arenaEnemies := cache.GetByZone(zone.Arena)
	if len(arenaEnemies) == 0 {
		t.Errorf("Expected enemies in Arena zone")
	}
}

func TestEnemyInstance(t *testing.T) {
	tmpl := &Enemy{
		Identity: Identity{ID: "slime", Name: "Green Slime"},
		BaseStats: BaseStats{
			Level:  1,
			MaxHP:  50,
			Hit:    5,
			Chance: 0.8,
			XP:     15,
			Silver: 2,
		},
	}

	inst := tmpl.NewInstance()
	if inst.CurrentHP != 50 {
		t.Errorf("Expected initial CurrentHP 50, got %d", inst.CurrentHP)
	}

	snap := inst.Snapshot()
	if snap.Name != "Green Slime" || snap.MaxHP != 50 || snap.Silver != 2 {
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
}
