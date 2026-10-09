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
