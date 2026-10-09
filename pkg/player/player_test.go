package player

import (
	"sync"
	"testing"
	"time"
)

func TestNewPlayer(t *testing.T) {
	p := NewPlayer("TestHero")
	snap := p.Snapshot()

	if snap.Name != "TestHero" {
		t.Errorf("Expected name TestHero, got %s", snap.Name)
	}
	if snap.Level != 1 {
		t.Errorf("Expected initial level 1, got %d", snap.Level)
	}
	if snap.HP != snap.MaxHP || snap.HP <= 0 {
		t.Errorf("Expected HP == MaxHP > 0, got HP=%d, MaxHP=%d", snap.HP, snap.MaxHP)
	}
}

func TestModifyHP(t *testing.T) {
	p := NewPlayer("Hero")
	maxHP := p.Snapshot().MaxHP

	// Damage
	newHP := p.ModifyHP(-50)
	if newHP != maxHP-50 {
		t.Errorf("Expected HP to be %d, got %d", maxHP-50, newHP)
	}

	// Clamping to MaxHP
	overHealHP := p.ModifyHP(500)
	if overHealHP != maxHP {
		t.Errorf("Expected HP clamped to MaxHP (%d), got %d", maxHP, overHealHP)
	}

	// Clamping to 0 (death)
	lethalHP := p.ModifyHP(-(maxHP * 2))
	if lethalHP != 0 {
		t.Errorf("Expected HP clamped to 0 on lethal damage, got %d", lethalHP)
	}
}

func TestAddXPAndLevelUp(t *testing.T) {
	p := NewPlayer("Hero")

	// Initial state: Level 1, 0 XP, 0 Tickets
	snap := p.Snapshot()
	if snap.Level != 1 || snap.XP != 0 || snap.Ticket != 0 {
		t.Fatalf("Unexpected initial state: %+v", snap)
	}

	// Add 50 XP (Level 1 requires 100 XP) -> No level up
	leveled := p.AddXP(50.0)
	if leveled {
		t.Errorf("Did not expect level up with 50 XP")
	}
	if p.Snapshot().Level != 1 || p.Snapshot().XP != 50.0 {
		t.Errorf("Expected Level 1 with 50 XP, got Level %d with %f XP", p.Snapshot().Level, p.Snapshot().XP)
	}

	// Add 60 XP (Total 110 XP -> 100 spent, 10 remaining, reaches Level 2)
	leveled = p.AddXP(60.0)
	if !leveled {
		t.Errorf("Expected level up when reaching 110 XP")
	}
	snap2 := p.Snapshot()
	if snap2.Level != 2 {
		t.Errorf("Expected Level 2, got %d", snap2.Level)
	}
	if snap2.XP != 10.0 {
		t.Errorf("Expected 10.0 leftover XP, got %f", snap2.XP)
	}
	if snap2.Ticket != 1 {
		t.Errorf("Expected 1 ticket awarded on level up, got %d", snap2.Ticket)
	}

	// Multi-level jump: Level 2 needs 200 XP, Level 3 needs 300 XP (Total 500 needed from 10 XP)
	// Add 600 XP -> Reaches Level 4 with 110 XP remaining
	p.AddXP(600.0)
	snap4 := p.Snapshot()
	if snap4.Level != 4 {
		t.Errorf("Expected Level 4 after 600 XP jump, got Level %d", snap4.Level)
	}
	if snap4.Ticket != 3 { // Level 2, 3, 4 = 3 tickets total
		t.Errorf("Expected 3 tickets total, got %d", snap4.Ticket)
	}
}

func TestUpgrades(t *testing.T) {
	p := NewPlayer("Hero")
	p.AddSilver(100)

	// Buy Hit Upgrade (Cost 50, +10 hit)
	initialHit := p.Snapshot().Hit
	if !p.BuyHitUpgrade(50, 10) {
		t.Errorf("Expected BuyHitUpgrade to succeed")
	}
	if p.Snapshot().Hit != initialHit+10 {
		t.Errorf("Expected Hit to increase by 10, got %d", p.Snapshot().Hit)
	}
	if p.Snapshot().Silver != 50 {
		t.Errorf("Expected 50 silver remaining, got %d", p.Snapshot().Silver)
	}

	// Fail when insufficient silver (costs 100, only have 50)
	if p.BuyHitUpgrade(100, 10) {
		t.Errorf("Expected BuyHitUpgrade to fail due to lack of silver")
	}

	// Speed Upgrade
	initialInterval := p.Snapshot().Interval
	if !p.BuySpeedUpgrade(25, 100*time.Millisecond) {
		t.Errorf("Expected BuySpeedUpgrade to succeed")
	}
	if p.Snapshot().Interval != initialInterval-(100*time.Millisecond) {
		t.Errorf("Expected interval reduced, got %v", p.Snapshot().Interval)
	}

	// Speed Upgrade capped at 50ms
	p.AddSilver(1000)
	p.BuySpeedUpgrade(10, 10*time.Second) // Huge reduction
	if p.Snapshot().Interval != 50*time.Millisecond {
		t.Errorf("Expected interval clamped at 50ms, got %v", p.Snapshot().Interval)
	}

	// MaxHP Upgrade with Silver
	initialMaxHP := p.Snapshot().MaxHP
	if !p.BuyMaxHPUpgradeSilver(10, 50) {
		t.Errorf("Expected BuyMaxHPUpgradeSilver to succeed")
	}
	if p.Snapshot().MaxHP != initialMaxHP+50 {
		t.Errorf("Expected MaxHP to increase by 50, got %d", p.Snapshot().MaxHP)
	}
}

func TestConcurrentPlayer(t *testing.T) {
	p := NewPlayer("ConcurrentHero")
	var wg sync.WaitGroup

	// Concurrently invoke various methods to test thread safety and race conditions
	for i := 0; i < 50; i++ {
		wg.Add(4)

		go func() {
			defer wg.Done()
			p.ModifyHP(-5)
			p.ModifyHP(5)
		}()

		go func() {
			defer wg.Done()
			p.AddXP(10.0)
		}()

		go func() {
			defer wg.Done()
			p.AddSilver(5)
		}()

		go func() {
			defer wg.Done()
			_ = p.Snapshot()
			_ = p.SaveData()
		}()
	}

	wg.Wait()

	snap := p.Snapshot()
	if snap.Silver != 250 {
		t.Errorf("Expected 250 silver from 50x5 goroutines, got %d", snap.Silver)
	}
}
