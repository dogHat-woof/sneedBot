package combat

import (
	"context"
	"testing"
	"time"

	"sneeder/pkg/enemy"
	"sneeder/pkg/player"
	"sneeder/pkg/zone"
)

func TestSessionVictory(t *testing.T) {
	// Create player with fast attack and high hit
	p := player.NewPlayer("Hero")
	p.Snapshot() // sanity

	// Modify player stats for deterministic fast victory
	// Buy upgrades or adjust via combat
	enemyTmpl := &enemy.Enemy{
		Identity: enemy.Identity{
			ID:    "dummy_rat",
			Name:  "Dummy Rat",
			Zones: []zone.ID{zone.Grasslands},
		},
		BaseStats: enemy.BaseStats{
			Level:    1,
			XP:       25.0,
			Iron:     7,
			Silver:   10,
			Gold:     2,
			MaxHP:    10,
			Hit:      1,
			Chance:   1.0,
			Interval: 100 * time.Millisecond,
		},
	}
	inst := enemyTmpl.NewInstance()

	events := make(chan CombatEvent, 100)
	session := NewSession(p, inst, events)

	// Override player interval in session for test speed
	// Since Interval is read from snapshot, we can create player from save or override
	saveData := p.SaveData()
	saveData.Stats.Interval = 5 * time.Millisecond
	saveData.Stats.Hit = 100 // One-shot the 10 HP enemy
	saveData.Stats.Chance = 1.0
	fastPlayer := player.NewPlayerFromSave(saveData)
	session.Player = fastPlayer

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	session.RunBackground(ctx)

	var victoryReceived bool
	for evt := range events {
		if evt.Type == EventHit && evt.HitData != nil {
			if evt.HitData.TargetHP < 0 {
				t.Errorf("TargetHP was negative: %d", evt.HitData.TargetHP)
			}
		}
		if evt.Type == EventVictory {
			victoryReceived = true
		}
	}

	if !victoryReceived {
		t.Fatalf("Expected EventVictory event, but none was received")
	}

	snap := fastPlayer.Snapshot()
	if snap.XP < 25.0 {
		t.Errorf("Expected player to gain at least 25 XP, got %f", snap.XP)
	}
	if snap.Iron != 7 {
		t.Errorf("Expected player to receive 7 iron, got %d", snap.Iron)
	}
	if snap.Silver != 10 {
		t.Errorf("Expected player to receive 10 silver, got %d", snap.Silver)
	}
	if snap.Gold != 2 {
		t.Errorf("Expected player to receive 2 gold, got %d", snap.Gold)
	}
}

func TestSessionDefeat(t *testing.T) {
	p := player.NewPlayer("Fragile")
	saveData := p.SaveData()
	saveData.Stats.HP = 1
	saveData.Stats.MaxHP = 100
	saveData.Stats.Interval = 1 * time.Second // Slow player
	fragilePlayer := player.NewPlayerFromSave(saveData)

	enemyTmpl := &enemy.Enemy{
		Identity: enemy.Identity{
			ID:   "dragon",
			Name: "Dragon",
		},
		BaseStats: enemy.BaseStats{
			Level:    50,
			MaxHP:    10000,
			Hit:      999,
			Chance:   1.0,
			Interval: 5 * time.Millisecond, // Fast enemy
		},
	}
	inst := enemyTmpl.NewInstance()

	events := make(chan CombatEvent, 100)
	session := NewSession(fragilePlayer, inst, events)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	session.RunBackground(ctx)

	var defeatReceived bool
	for evt := range events {
		if evt.Type == EventDefeat {
			defeatReceived = true
		}
	}

	if !defeatReceived {
		t.Fatalf("Expected EventDefeat event, but none was received")
	}
}

func TestSessionCancellation(t *testing.T) {
	p := player.NewPlayer("Hero")
	enemyTmpl := &enemy.Enemy{
		Identity: enemy.Identity{ID: "tank", Name: "Tank"},
		BaseStats: enemy.BaseStats{
			MaxHP:    1000000,
			Interval: 1 * time.Second,
		},
	}
	inst := enemyTmpl.NewInstance()

	events := make(chan CombatEvent, 10)
	session := NewSession(p, inst, events)

	ctx, cancel := context.WithCancel(context.Background())
	session.RunBackground(ctx)

	// Cancel immediately
	cancel()

	// Ensure events channel is closed cleanly and does not block forever
	done := make(chan struct{})
	go func() {
		for range events {
		}
		close(done)
	}()

	select {
	case <-done:
		// Success! Channel was closed
	case <-time.After(1 * time.Second):
		t.Fatalf("RunBackground failed to terminate within 1s after context cancellation")
	}
}

func TestSessionLifestealPlayerAndEnemy(t *testing.T) {
	// 1. Test Player Lifesteal
	p := player.NewPlayer("VampireHero")
	saveData := p.SaveData()
	saveData.Stats.MaxHP = 200
	saveData.Stats.HP = 50 // Wounded player
	saveData.Stats.Hit = 40
	saveData.Stats.Chance = 1.0
	saveData.Stats.Lifesteal = 0.50 // 50% Lifesteal
	saveData.Stats.Interval = 5 * time.Millisecond
	vampPlayer := player.NewPlayerFromSave(saveData)

	enemyTmpl := &enemy.Enemy{
		Identity: enemy.Identity{ID: "dummy", Name: "Dummy"},
		BaseStats: enemy.BaseStats{
			MaxHP:    500,
			Hit:      0,
			Chance:   0.0,
			Interval: 1 * time.Second, // Passive enemy
		},
	}
	inst := enemyTmpl.NewInstance()

	events := make(chan CombatEvent, 10)
	session := NewSession(vampPlayer, inst, events)

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	session.RunBackground(ctx)

	for evt := range events {
		if evt.Type == EventHit && evt.HitData != nil && evt.HitData.AttackerName == "VampireHero" {
			if evt.HitData.Lifesteal <= 0 {
				t.Errorf("Expected player lifesteal > 0, got %d", evt.HitData.Lifesteal)
			}
			cancel() // Stop after first verified hit
			break
		}
	}
	if vampPlayer.Snapshot().HP <= 50 {
		t.Errorf("Expected player HP to increase from lifesteal (was 50, now %d)", vampPlayer.Snapshot().HP)
	}

	// 2. Test Enemy Lifesteal
	p2 := player.NewPlayer("TargetHero")
	saveData2 := p2.SaveData()
	saveData2.Stats.MaxHP = 500
	saveData2.Stats.HP = 500
	saveData2.Stats.Interval = 1 * time.Second // Slow hero
	targetPlayer := player.NewPlayerFromSave(saveData2)

	leechEnemyTmpl := &enemy.Enemy{
		Identity: enemy.Identity{ID: "leech_bat", Name: "Leech Bat"},
		BaseStats: enemy.BaseStats{
			MaxHP:     200,
			Hit:       40,
			Chance:    1.0,
			Lifesteal: 0.50, // 50% Lifesteal
			Interval:  5 * time.Millisecond,
		},
	}
	leechInst := leechEnemyTmpl.NewInstance()
	leechInst.CurrentHP = 50 // Wounded enemy

	events2 := make(chan CombatEvent, 10)
	session2 := NewSession(targetPlayer, leechInst, events2)

	ctx2, cancel2 := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel2()

	session2.RunBackground(ctx2)

	for evt := range events2 {
		if evt.Type == EventHit && evt.HitData != nil && evt.HitData.AttackerName == "Leech Bat" {
			if evt.HitData.Lifesteal <= 0 {
				t.Errorf("Expected enemy lifesteal > 0, got %d", evt.HitData.Lifesteal)
			}
			cancel2() // Stop after first verified hit
			break
		}
	}
	if leechInst.CurrentHP <= 50 {
		t.Errorf("Expected enemy CurrentHP to increase from lifesteal (was 50, now %d)", leechInst.CurrentHP)
	}
}
