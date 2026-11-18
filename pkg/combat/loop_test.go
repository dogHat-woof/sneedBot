package combat

import (
	"context"
	"strings"
	"testing"
	"time"

	"sneeder/pkg/enemy"
	"sneeder/pkg/pet"
	"sneeder/pkg/player"
	"sneeder/pkg/sorcery"
	"sneeder/pkg/zone"
)

func TestSessionVictory(t *testing.T) {
	// Create player with fast attack and high hit
	p := player.NewPlayer("Hero")
	p.Snapshot() // sanity

	// Modify player stats for deterministic fast victory
	// Buy upgrades or adjust via combat
	enemyTmpl := &enemy.Enemy{
		ID:       "dummy_rat",
		Name:     "Dummy Rat",
		Zones:    []zone.ID{zone.Grasslands},
		Level:    1,
		XP:       25.0,
		Iron:     7,
		Silver:   10,
		Gold:     2,
		MaxHP:    10,
		Hit:      1,
		Chance:   1.0,
		Interval: 100 * time.Millisecond,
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

	var encounterReceived bool
	var victoryReceived bool
	var resourceReceived bool
	for evt := range events {
		if evt.Type == EventEncounter {
			encounterReceived = true
			if evt.HitData == nil || evt.HitData.TargetName != "Dummy Rat" {
				t.Errorf("Expected EventEncounter with TargetName 'Dummy Rat', got %+v", evt.HitData)
			}
		}
		if evt.Type == EventHit && evt.HitData != nil {
			if evt.HitData.TargetHP < 0 {
				t.Errorf("TargetHP was negative: %d", evt.HitData.TargetHP)
			}
		}
		if evt.Type == EventVictory {
			victoryReceived = true
		}
		if evt.Type == EventResource {
			resourceReceived = true
			if evt.ResourceData == nil {
				t.Errorf("Expected ResourceData to be populated on EventResource")
			} else if evt.ResourceData.Iron <= 0 {
				t.Errorf("Expected ResourceData.Iron > 0, got %d", evt.ResourceData.Iron)
			}
		}
	}

	if !encounterReceived {
		t.Fatalf("Expected EventEncounter event, but none was received")
	}
	if !victoryReceived {
		t.Fatalf("Expected EventVictory event, but none was received")
	}
	if !resourceReceived {
		t.Fatalf("Expected EventResource event, but none was received")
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
	if snap.Meta.TotalDamageDealt <= 0 {
		t.Errorf("Expected player TotalDamageDealt > 0 after combat, got %d", snap.Meta.TotalDamageDealt)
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
		ID:   "dragon",
		Name: "Dragon",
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
		ID: "tank", Name: "Tank",
		MaxHP:    1000000,
		Interval: 1 * time.Second,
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
		ID: "dummy", Name: "Dummy",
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
		ID: "leech_bat", Name: "Leech Bat",
		MaxHP:     200,
		Hit:       40,
		Chance:    1.0,
		Lifesteal: 0.50, // 50% Lifesteal
		Interval:  5 * time.Millisecond,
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

func TestSessionDoubleHitPlayer(t *testing.T) {
	p := player.NewPlayer("DoubleStriker")
	saveData := p.SaveData()
	saveData.Stats.Hit = 25
	saveData.Stats.Chance = 1.0
	saveData.Upgrades.DoubleHit = 999
	saveData.Stats.DoubleHit = 1.0 // 100% double hit
	saveData.Stats.Interval = 10 * time.Millisecond
	saveData.Stats.HP = 200
	saveData.Stats.MaxHP = 200
	dPlayer := player.NewPlayerFromSave(saveData)

	enemyTmpl := &enemy.Enemy{
		ID: "punching_bag", Name: "Punching Bag",
		BaseStats: enemy.BaseStats{
			MaxHP:    500,
			Hit:      0,
			Chance:   0.0,
			Interval: 1 * time.Second,
		},
	}
	inst := enemyTmpl.NewInstance()

	events := make(chan CombatEvent, 20)
	session := NewSession(dPlayer, inst, events)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	session.RunBackground(ctx)

	var (
		firstHitData  *HitContext
		secondHitData *HitContext
	)

	for evt := range events {
		if evt.Type == EventHit && evt.HitData != nil && evt.HitData.AttackerName == "DoubleStriker" {
			if !evt.HitData.IsDoubleHit {
				firstHitData = evt.HitData
			} else {
				secondHitData = evt.HitData
				cancel()
				break
			}
		}
	}

	if firstHitData == nil {
		t.Fatalf("Expected primary hit before double hit")
	}
	if secondHitData == nil {
		t.Fatalf("Expected double hit to trigger with 100%% DoubleHit chance")
	}
	if !secondHitData.IsDoubleHit {
		t.Errorf("Expected IsDoubleHit to be true on second hit")
	}
	if firstHitData.TargetHP >= 500 {
		t.Errorf("Expected first hit to reduce enemy HP, got %d", firstHitData.TargetHP)
	}
	expectedHP := firstHitData.TargetHP - secondHitData.DamageDealt
	if secondHitData.TargetHP != expectedHP {
		t.Errorf("Expected second hit TargetHP to be %d, got %d", expectedHP, secondHitData.TargetHP)
	}
}

func TestDoubleHitOnlyOnHit(t *testing.T) {
	p := player.NewPlayer("BlindStriker")
	saveData := p.SaveData()
	saveData.Stats.Hit = 50
	saveData.Stats.Chance = 0.0    // Guaranteed miss
	saveData.Stats.DoubleHit = 1.0 // 100% double hit chance, but first hit misses
	saveData.Stats.Interval = 5 * time.Millisecond
	dPlayer := player.NewPlayerFromSave(saveData)

	enemyTmpl := &enemy.Enemy{
		ID: "dummy", Name: "Dummy",
		BaseStats: enemy.BaseStats{
			MaxHP:    500,
			Hit:      0,
			Chance:   0.0,
			Interval: 1 * time.Second,
		},
	}
	inst := enemyTmpl.NewInstance()

	events := make(chan CombatEvent, 20)
	session := NewSession(dPlayer, inst, events)
	session.PlayerPipeline = []ActionHandler{
		func(ctx *HitContext) {
			ctx.IsMiss = true
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()

	session.RunBackground(ctx)

	for evt := range events {
		if evt.Type == EventHit {
			t.Errorf("Did not expect any EventHit when Chance is 0.0")
		}
		if evt.HitData != nil && evt.HitData.IsDoubleHit {
			t.Errorf("Double hit should not trigger when primary hit is a miss")
		}
	}

	if inst.HP() != 500 {
		t.Errorf("Expected enemy HP to stay at 500, got %d", inst.HP())
	}
}

func TestDoubleHitDoesNotTriggerOnDeadTarget(t *testing.T) {
	p := player.NewPlayer("Executioner")
	saveData := p.SaveData()
	saveData.Stats.Hit = 100
	saveData.Stats.Chance = 1.0
	saveData.Stats.DoubleHit = 1.0 // 100% double hit
	saveData.Stats.Interval = 5 * time.Millisecond
	dPlayer := player.NewPlayerFromSave(saveData)

	enemyTmpl := &enemy.Enemy{
		ID: "fragile_rat", Name: "Fragile Rat",
		BaseStats: enemy.BaseStats{
			MaxHP:    10, // Dies on first hit (10 - 100 <= 0)
			Hit:      0,
			Interval: 1 * time.Second,
		},
	}
	inst := enemyTmpl.NewInstance()

	events := make(chan CombatEvent, 20)
	session := NewSession(dPlayer, inst, events)

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	session.RunBackground(ctx)

	var hitCount int
	var victorySeen bool
	for evt := range events {
		if evt.Type == EventHit {
			hitCount++
			if evt.HitData != nil && evt.HitData.IsDoubleHit {
				t.Errorf("Double hit should not trigger on an enemy that died on the primary hit")
			}
		}
		if evt.Type == EventVictory {
			victorySeen = true
		}
	}

	if hitCount != 1 {
		t.Errorf("Expected exactly 1 hit before victory, got %d", hitCount)
	}
	if !victorySeen {
		t.Errorf("Expected victory event")
	}
}

func TestSessionDoubleHitEnemy(t *testing.T) {
	p := player.NewPlayer("DefendingHero")
	saveData := p.SaveData()
	saveData.Stats.MaxHP = 500
	saveData.Stats.HP = 500
	saveData.Stats.Interval = 1 * time.Second // Slow player
	defPlayer := player.NewPlayerFromSave(saveData)

	doubleEnemyTmpl := &enemy.Enemy{
		ID: "berserker", Name: "Berserker",
		BaseStats: enemy.BaseStats{
			MaxHP:     500,
			Hit:       30,
			Chance:    1.0,
			DoubleHit: 1.0, // 100% double hit
			Interval:  10 * time.Millisecond,
		},
	}
	inst := doubleEnemyTmpl.NewInstance()

	events := make(chan CombatEvent, 20)
	session := NewSession(defPlayer, inst, events)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	session.RunBackground(ctx)

	var (
		firstHitData  *HitContext
		secondHitData *HitContext
	)

	for evt := range events {
		if evt.Type == EventHit && evt.HitData != nil && evt.HitData.AttackerName == "Berserker" {
			if !evt.HitData.IsDoubleHit {
				firstHitData = evt.HitData
			} else {
				secondHitData = evt.HitData
				cancel()
				break
			}
		}
	}

	if firstHitData == nil {
		t.Fatalf("Expected primary enemy hit before double hit")
	}
	if secondHitData == nil {
		t.Fatalf("Expected enemy double hit to trigger with 100%% DoubleHit")
	}
	if firstHitData.TargetHP >= 500 {
		t.Errorf("Expected first hit to reduce player HP, got %d", firstHitData.TargetHP)
	}
	expectedHP := firstHitData.TargetHP - secondHitData.DamageDealt
	if secondHitData.TargetHP != expectedHP {
		t.Errorf("Expected second hit TargetHP to be %d, got %d", expectedHP, secondHitData.TargetHP)
	}
}

func TestDoubleHitSecondHitCanMiss(t *testing.T) {
	p := player.NewPlayer("Hero")
	saveData := p.SaveData()
	saveData.Upgrades.DoubleHit = 999
	saveData.Stats.DoubleHit = 1.0 // 100% double hit
	saveData.Stats.Interval = 5 * time.Millisecond
	dPlayer := player.NewPlayerFromSave(saveData)

	enemyTmpl := &enemy.Enemy{
		ID: "dummy", Name: "Dummy",
		BaseStats: enemy.BaseStats{
			MaxHP:    500,
			Interval: 1 * time.Second,
		},
	}
	inst := enemyTmpl.NewInstance()

	events := make(chan CombatEvent, 20)
	session := NewSession(dPlayer, inst, events)
	// Pipeline: First hit lands, second hit (double) misses
	session.PlayerPipeline = []ActionHandler{
		func(ctx *HitContext) {
			if !ctx.IsDoubleHit {
				ctx.IsMiss = false
				ctx.DamageDealt = 20
			} else {
				ctx.IsMiss = true
			}
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	session.RunBackground(ctx)

	var (
		firstHitEvent *CombatEvent
		secondMissEvt *CombatEvent
	)

	for evt := range events {
		if evt.Type == EventHit && evt.HitData != nil && !evt.HitData.IsDoubleHit {
			evtCopy := evt
			firstHitEvent = &evtCopy
		}
		if evt.Type == EventMiss && evt.HitData != nil && evt.HitData.IsDoubleHit {
			evtCopy := evt
			secondMissEvt = &evtCopy
			cancel()
			break
		}
	}

	if firstHitEvent == nil {
		t.Fatalf("Expected first hit to land")
	}
	if secondMissEvt == nil {
		t.Fatalf("Expected second double hit to miss")
	}
	if !secondMissEvt.HitData.IsDoubleHit {
		t.Errorf("Expected second miss to be flagged as double hit")
	}
}

func TestDoubleHitIndependentCrit(t *testing.T) {
	p := player.NewPlayer("Hero")
	saveData := p.SaveData()
	saveData.Upgrades.DoubleHit = 999
	saveData.Stats.DoubleHit = 1.0 // 100% double hit
	saveData.Stats.Interval = 5 * time.Millisecond
	dPlayer := player.NewPlayerFromSave(saveData)

	enemyTmpl := &enemy.Enemy{
		ID: "dummy", Name: "Dummy",
		BaseStats: enemy.BaseStats{
			MaxHP:    500,
			Interval: 1 * time.Second,
		},
	}
	inst := enemyTmpl.NewInstance()

	events := make(chan CombatEvent, 20)
	session := NewSession(dPlayer, inst, events)
	// Pipeline: First hit does not crit, second hit (double) crits
	session.PlayerPipeline = []ActionHandler{
		func(ctx *HitContext) {
			ctx.IsMiss = false
			if !ctx.IsDoubleHit {
				ctx.IsCrit = false
				ctx.DamageDealt = 20
			} else {
				ctx.IsCrit = true
				ctx.DamageDealt = 40
			}
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	session.RunBackground(ctx)

	var (
		firstHitEvent  *CombatEvent
		secondCritEvt *CombatEvent
	)

	for evt := range events {
		if evt.Type == EventHit && evt.HitData != nil && !evt.HitData.IsDoubleHit {
			evtCopy := evt
			firstHitEvent = &evtCopy
		}
		if evt.Type == EventHit && evt.HitData != nil && evt.HitData.IsDoubleHit {
			evtCopy := evt
			secondCritEvt = &evtCopy
			cancel()
			break
		}
	}

	if firstHitEvent == nil {
		t.Fatalf("Expected first hit")
	}
	if firstHitEvent.HitData.IsCrit {
		t.Errorf("Expected first hit not to crit")
	}
	if secondCritEvt == nil {
		t.Fatalf("Expected second double hit")
	}
	if !secondCritEvt.HitData.IsCrit {
		t.Errorf("Expected second hit to crit independently")
	}
	if !secondCritEvt.HitData.IsDoubleHit {
		t.Errorf("Expected second hit to be marked as double hit")
	}
}

func TestZoneMasteryCombatRewards(t *testing.T) {
	p := player.NewPlayer("BuffedHero")
	// Level up Prospering Grounds to Level 50 (gives 10% bonus)
	p.AddZoneXP(zone.ProsperingGrounds, 500_000.0)
	for p.GetZoneProgress(zone.ProsperingGrounds).Level < 50 {
		p.AddZoneXP(zone.ProsperingGrounds, 50_000.0)
	}
	// Reset player resources and XP for clean assertions
	p.AddXP(-p.Snapshot().XP)

	saveData := p.SaveData()
	saveData.Stats.HP = 500
	saveData.Stats.MaxHP = 500
	saveData.Stats.Interval = 10 * time.Millisecond
	saveData.Stats.Hit = 100
	saveData.Stats.Chance = 1.0
	saveData.Resources = player.Resources{}
	testPlayer := player.NewPlayerFromSave(saveData)

	// Enemy with 10 Iron, 20 Silver, 30 Gold, 100 XP
	e := &enemy.Enemy{
		ID:       "dummy_goblin",
		Name:     "Dummy Goblin",
		MaxHP:    10,
		Hit:      1,
		Chance:   1.0,
		Interval: 1 * time.Second,
		XP:       100.0,
		Iron:     10,
		Silver:   20,
		Gold:     30,
	}
	eInst := e.NewInstance()

	events := make(chan CombatEvent, 20)
	session := NewSession(testPlayer, eInst, events)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	session.RunBackground(ctx)

	for range events {
	}

	snap := testPlayer.Snapshot()
	// Level 50 bonus is 10%
	// Iron: 10 * 1.10 = 11
	// Silver: 20 * 1.10 = 22
	// Gold: 30 * 1.10 = 33
	// Player XP: 100 * 1.10 = 110 (which triggers player level up with 10 leftover XP)
	if snap.Iron != 11 {
		t.Errorf("Expected 11 Iron with 10%% zone bonus, got %d", snap.Iron)
	}
	if snap.Silver != 22 {
		t.Errorf("Expected 22 Silver with 10%% zone bonus, got %d", snap.Silver)
	}
	if snap.Gold != 33 {
		t.Errorf("Expected 33 Gold with 10%% zone bonus, got %d", snap.Gold)
	}
	if snap.Meta.TotalXPGained < 110.0 {
		t.Errorf("Expected at least 110 XP gained with 10%% zone bonus, got %f", snap.Meta.TotalXPGained)
	}
}

func TestZoneLevelUpEvent(t *testing.T) {
	p := player.NewPlayer("LevelUpHero")
	// Set zone XP to 60 (Level 1 requires 67 XP, so 7 more needed to reach Level 2)
	p.AddZoneXP(zone.ProsperingGrounds, 60.0)

	saveData := p.SaveData()
	saveData.Stats.HP = 500
	saveData.Stats.MaxHP = 500
	saveData.Stats.Interval = 10 * time.Millisecond
	saveData.Stats.Hit = 100
	saveData.Stats.Chance = 1.0
	testPlayer := player.NewPlayerFromSave(saveData)

	e := &enemy.Enemy{
		ID:       "level_rat",
		Name:     "Level Rat",
		MaxHP:    10,
		Hit:      1,
		Chance:   1.0,
		Interval: 1 * time.Second,
		XP:       10.0, // Grants 10 XP, bringing zone to 70 XP >= 67 XP (Level 2)
	}
	eInst := e.NewInstance()

	events := make(chan CombatEvent, 20)
	session := NewSession(testPlayer, eInst, events)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	session.RunBackground(ctx)

	var (
		zoneLevelUpEvt *CombatEvent
		victoryEvt     *CombatEvent
	)

	for evt := range events {
		if evt.Type == EventZoneLevelUp {
			evtCopy := evt
			zoneLevelUpEvt = &evtCopy
		}
		if evt.Type == EventVictory {
			evtCopy := evt
			victoryEvt = &evtCopy
		}
	}

	if zoneLevelUpEvt == nil {
		t.Fatalf("Expected EventZoneLevelUp event when zone leveled up, but none was received")
	}
	if victoryEvt == nil {
		t.Fatalf("Expected EventVictory event, but none was received")
	}
	if zoneLevelUpEvt.Message == "" {
		t.Errorf("Expected non-empty message in EventZoneLevelUp")
	}
	if testPlayer.GetZoneProgress(zone.ProsperingGrounds).Level != 2 {
		t.Errorf("Expected zone to reach Level 2, got %d", testPlayer.GetZoneProgress(zone.ProsperingGrounds).Level)
	}
}

func TestPetCombatAttackAndLevelUp(t *testing.T) {
	testPet := &pet.Pet{
		ID:            "test_pup",
		Name:          "Test Pup",
		Description:   "A fierce testing pup",
		UnlockPercent: 0,
		BaseHit:       50,
		HitPerLevel:   2,
		Chance:        1.0,
		CritChance:    0.50,
		CritDamage:    0.50,
		DoubleHit:     0.25,
		Interval:      5 * time.Millisecond,
	}
	petCache := pet.NewCache([]*pet.Pet{testPet})

	p := player.NewPlayer("PetTrainer")
	p.SetPetCache(petCache)
	ok, _ := p.EquipPet("test_pup", 100.0)
	if !ok {
		t.Fatalf("Failed to equip test_pup")
	}

	// Player has slow attack, so pet does the fighting
	saveData := p.SaveData()
	saveData.Stats.Interval = 1 * time.Second
	saveData.Stats.Hit = 1
	saveData.Stats.HP = 1000
	saveData.Stats.MaxHP = 1000
	testPlayer := player.NewPlayerFromSave(saveData)
	testPlayer.SetPetCache(petCache)

	e := &enemy.Enemy{
		ID:       "pet_target",
		Name:     "Target Dummy",
		MaxHP:    100,
		Hit:      1,
		Chance:   1.0,
		Interval: 1 * time.Second,
		XP:       200.0, // Enough to level up pet (level 1 requires 150 XP)
	}
	eInst := e.NewInstance()

	events := make(chan CombatEvent, 50)
	session := NewSession(testPlayer, eInst, events)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	session.RunBackground(ctx)

	var (
		petAttacksSeen int
		petLevelUpSeen bool
		victorySeen    bool
	)

	for evt := range events {
		if evt.Type == EventHit && evt.HitData != nil && evt.HitData.IsPet {
			petAttacksSeen++
			if evt.HitData.AttackerName != "Test Pup" {
				t.Errorf("Expected pet attacker name 'Test Pup', got %s", evt.HitData.AttackerName)
			}
		}
		if evt.Type == EventPetLevelUp {
			petLevelUpSeen = true
		}
		if evt.Type == EventVictory {
			victorySeen = true
		}
	}

	if petAttacksSeen == 0 {
		t.Errorf("Expected at least 1 pet attack, got 0")
	}
	if !victorySeen {
		t.Errorf("Expected victory against Target Dummy")
	}
	if !petLevelUpSeen {
		t.Errorf("Expected EventPetLevelUp event when pet gained 200 XP >= 150 XP")
	}

	prog := testPlayer.GetPetProgress("test_pup")
	if prog.Level != 2 {
		t.Errorf("Expected pet level 2, got %d", prog.Level)
	}
}

func TestPetDoesNotAttackWhenPlayerDown(t *testing.T) {
	testPet := &pet.Pet{
		ID:          "watchdog",
		Name:        "Watchdog",
		Interval:    5 * time.Millisecond,
		BaseHit:     10,
		Chance:      1.0,
	}
	petCache := pet.NewCache([]*pet.Pet{testPet})

	p := player.NewPlayer("DownedHero")
	p.SetPetCache(petCache)
	p.EquipPet("watchdog", 0.0)

	// Set player HP to 0 (downed)
	saveData := p.SaveData()
	saveData.Stats.HP = 0
	testPlayer := player.NewPlayerFromSave(saveData)
	testPlayer.SetPetCache(petCache)

	e := &enemy.Enemy{
		ID:       "lurker",
		Name:     "Lurker",
		MaxHP:    100,
		Hit:      1,
		Chance:   1.0,
		Interval: 1 * time.Second,
	}
	eInst := e.NewInstance()

	events := make(chan CombatEvent, 20)
	session := NewSession(testPlayer, eInst, events)

	// Session will immediately end with EventDefeat because player HP <= 0
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	session.RunBackground(ctx)

	for evt := range events {
		if evt.Type == EventHit && evt.HitData != nil && evt.HitData.IsPet {
			t.Errorf("Pet attacked while player was downed! Evt: %+v", evt)
		}
	}
}

func TestTreasureRatDefeatDropsTicketAndReward(t *testing.T) {
	p := player.NewPlayer("RatHunter")
	saveData := p.SaveData()
	saveData.Stats.Hit = 500
	saveData.Stats.Chance = 1.0
	saveData.Stats.Interval = 2 * time.Millisecond
	testPlayer := player.NewPlayerFromSave(saveData)

	initialIron := testPlayer.Snapshot().Iron
	initialSilver := testPlayer.Snapshot().Silver
	initialGold := testPlayer.Snapshot().Gold

	rat := &enemy.Enemy{
		Identity: enemy.Identity{
			ID:    "treasure_rat_prospering_grounds",
			Name:  "Treasure Rat",
			Zones: []zone.ID{zone.ProsperingGrounds},
		},
		BaseStats: enemy.BaseStats{
			Level:    2,
			MaxHP:    10,
			Hit:      1,
			Chance:   0.80,
			Interval: 1 * time.Second,
			XP:       36.0,
			Iron:     9,
			Silver:   21,
			Gold:     1,
			Ticket:   5, // Even if template has >1, drop is capped at max 1 with 50/50 chance
			Weight:   2,
		},
	}

	const trials = 30
	var dropsZero, dropsOne int
	var ticketEventFound bool

	for i := range trials {
		if i > 0 {
			rat.XP = 0 // Avoid player level-up ticket rewards confounding enemy drop ticket counts
		}
		beforeTickets := testPlayer.Snapshot().Ticket
		inst := rat.NewInstance()
		events := make(chan CombatEvent, 20)
		session := NewSession(testPlayer, inst, events)

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		session.RunBackground(ctx)

		var victoryCount int
		for evt := range events {
			if evt.Type == EventVictory {
				victoryCount++
				if strings.Contains(evt.Message, "dropped 1 Ticket") {
					ticketEventFound = true
				}
			}
		}
		cancel()

		if victoryCount < 1 {
			t.Fatalf("Expected victory event against Treasure Rat")
		}

		gained := testPlayer.Snapshot().Ticket - beforeTickets
		switch gained {
		case 0:
			dropsZero++
		case 1:
			dropsOne++
		default:
			t.Fatalf("Expected ticket drop to be capped at 0 or 1, got %d", gained)
		}
	}

	if dropsZero == 0 || dropsOne == 0 {
		t.Errorf("Expected 50/50 chance to yield both 0 and 1 ticket outcomes over %d trials, got zero=%d, one=%d", trials, dropsZero, dropsOne)
	}
	if !ticketEventFound {
		t.Errorf("Expected ticket drop victory event message when ticket dropped, but none received")
	}

	snap := testPlayer.Snapshot()
	if snap.Iron <= initialIron {
		t.Errorf("Expected player iron to increase, got %d", snap.Iron)
	}
	if snap.Silver <= initialSilver {
		t.Errorf("Expected player silver to increase, got %d", snap.Silver)
	}
	if snap.Gold <= initialGold {
		t.Errorf("Expected player gold to increase, got %d", snap.Gold)
	}
}

func TestResourceMasteryDropMultipliers(t *testing.T) {
	p := player.NewPlayer("MasteryCombatTester")
	// Give high lifetime iron, silver, gold to unlock mastery levels
	p.AddIron(100000)
	p.AddSilver(50000)
	p.AddGold(1000)

	saveData := p.SaveData()
	saveData.Stats.Interval = 5 * time.Millisecond
	saveData.Stats.Hit = 100
	fastPlayer := player.NewPlayerFromSave(saveData)

	snapBefore := fastPlayer.Snapshot()
	if snapBefore.AchievementBonuses.IronBonusPct <= 0 ||
		snapBefore.AchievementBonuses.SilverBonusPct <= 0 ||
		snapBefore.AchievementBonuses.GoldBonusPct <= 0 {
		t.Fatalf("Expected positive mastery bonuses, got Iron: %f, Silver: %f, Gold: %f",
			snapBefore.AchievementBonuses.IronBonusPct,
			snapBefore.AchievementBonuses.SilverBonusPct,
			snapBefore.AchievementBonuses.GoldBonusPct)
	}

	enemyTmpl := &enemy.Enemy{
		ID:       "loot_goblin",
		Name:     "Loot Goblin",
		MaxHP:    10,
		Hit:      1,
		Chance:   1.0,
		Iron:     100,
		Silver:   100,
		Gold:     100,
		Interval: 1 * time.Second,
	}
	inst := enemyTmpl.NewInstance()

	events := make(chan CombatEvent, 20)
	session := NewSession(fastPlayer, inst, events)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	session.RunBackground(ctx)

	for evt := range events {
		if evt.Type == EventVictory {
			break
		}
	}

	snapAfter := fastPlayer.Snapshot()
	ironGained := snapAfter.Iron - snapBefore.Iron
	silverGained := snapAfter.Silver - snapBefore.Silver
	goldGained := snapAfter.Gold - snapBefore.Gold

	// Base was 100 for each. With positive mastery bonuses, gained amounts must be > 100
	if ironGained <= 100 {
		t.Errorf("Expected Iron gained > 100 with Iron Mastery, got %d", ironGained)
	}
	if silverGained <= 100 {
		t.Errorf("Expected Silver gained > 100 with Silver Mastery, got %d", silverGained)
	}
	if goldGained <= 100 {
		t.Errorf("Expected Gold gained > 100 with Gold Mastery, got %d", goldGained)
	}
}

func TestCombatPlayerSorcerySpellcast(t *testing.T) {
	p := player.NewPlayer("Archmage")
	// Configure test spell
	testSpell := &sorcery.Spell{
		ID:          "test_fire_dart",
		Name:        "Fire Dart",
		School:      sorcery.Fire,
		Icon:        "🔥",
		Interval:    50 * time.Millisecond,
		DamageBase:  15,
		DoTBase:     5,
		DoTTicks:    2,
	}
	sc := sorcery.NewCache([]*sorcery.Spell{testSpell})
	p.SetSorceryCache(sc)
	p.AddGemsByElement(sorcery.Fire, 100)
	p.UnlockSorcery("test_fire_dart")

	enemyTmpl := &enemy.Enemy{
		Identity: enemy.Identity{
			ID:    "target_dummy",
			Name:  "Target Dummy",
			Zones: []zone.ID{zone.Grasslands},
		},
		BaseStats: enemy.BaseStats{
			MaxHP:    50,
			Hit:      0,
			Chance:   0.0,
			Interval: 1 * time.Second,
		},
	}
	inst := enemyTmpl.NewInstance()

	events := make(chan CombatEvent, 50)
	session := NewSession(p, inst, events)

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	session.RunBackground(ctx)

	var sawSorceryCast bool
	for evt := range events {
		if evt.Type == EventSorcery && evt.SorceryData != nil && evt.SorceryData.SpellName == "Fire Dart" {
			sawSorceryCast = true
		}
		if evt.Type == EventVictory {
			break
		}
	}

	if !sawSorceryCast {
		t.Errorf("Expected to observe Fire Dart sorcery cast event")
	}

	snap := p.Snapshot()
	if snap.Meta.TotalSpellsCast == 0 {
		t.Errorf("Expected TotalSpellsCast > 0, got %d", snap.Meta.TotalSpellsCast)
	}
	if snap.Meta.TotalSpellDamageDealt == 0 {
		t.Errorf("Expected TotalSpellDamageDealt > 0, got %d", snap.Meta.TotalSpellDamageDealt)
	}
	if snap.Meta.SpellStats["test_fire_dart"].Casts == 0 {
		t.Errorf("Expected test_fire_dart casts > 0, got %d", snap.Meta.SpellStats["test_fire_dart"].Casts)
	}
}

func TestCombatZephyrFlurrySpeedBuff(t *testing.T) {
	p := player.NewPlayer("WindRunner")
	zephyr := &sorcery.Spell{
		ID:           "wind_zephyr_flurry",
		Name:         "Zephyr Flurry",
		School:       sorcery.Wind,
		Icon:         "💨",
		Interval:     40 * time.Millisecond,
		BuffSpeed:    0.35,
		BuffDuration: 500 * time.Millisecond,
	}
	sc := sorcery.NewCache([]*sorcery.Spell{zephyr})
	p.SetSorceryCache(sc)
	p.AddGemsByElement(sorcery.Wind, 100)
	p.UnlockSorcery("wind_zephyr_flurry")

	enemyTmpl := &enemy.Enemy{
		Identity: enemy.Identity{
			ID:    "target_dummy",
			Name:  "Target Dummy",
			Zones: []zone.ID{zone.Grasslands},
		},
		BaseStats: enemy.BaseStats{
			MaxHP:    500,
			Hit:      0,
			Chance:   0.0,
			Interval: 1 * time.Second,
		},
	}
	inst := enemyTmpl.NewInstance()

	events := make(chan CombatEvent, 50)
	session := NewSession(p, inst, events)

	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()

	session.RunBackground(ctx)

	var sawZephyrCast bool
	for evt := range events {
		if evt.Type == EventSorcery && evt.SorceryData != nil && evt.SorceryData.SpellName == "Zephyr Flurry" {
			sawZephyrCast = true
			if !strings.Contains(evt.Message, "+35% Speed") {
				t.Errorf("Expected Zephyr Flurry message to contain '+35%% Speed', got %q", evt.Message)
			}
			if strings.Contains(evt.Message, "Crit") {
				t.Errorf("Zephyr Flurry message must NOT contain 'Crit', got %q", evt.Message)
			}
			if evt.SorceryData.BuffDesc != "+35% Speed" {
				t.Errorf("Expected BuffDesc '+35%% Speed', got %q", evt.SorceryData.BuffDesc)
			}
			break
		}
	}

	if !sawZephyrCast {
		t.Errorf("Expected to observe Zephyr Flurry cast event")
	}
}

func TestCombatTailwindSurgeCritBuff(t *testing.T) {
	p := player.NewPlayer("TempestMage")
	tailwind := &sorcery.Spell{
		ID:             "wind_tailwind_surge",
		Name:           "Tailwind Surge",
		School:         sorcery.Wind,
		Icon:           "🌪️",
		Interval:       40 * time.Millisecond,
		BuffCritChance: 0.15,
		BuffCritDamage: 0.35,
		BuffDuration:   500 * time.Millisecond,
	}
	sc := sorcery.NewCache([]*sorcery.Spell{tailwind})
	p.SetSorceryCache(sc)
	p.AddGemsByElement(sorcery.Wind, 100)
	p.UnlockSorcery("wind_tailwind_surge")

	enemyTmpl := &enemy.Enemy{
		Identity: enemy.Identity{
			ID:    "target_dummy",
			Name:  "Target Dummy",
			Zones: []zone.ID{zone.Grasslands},
		},
		BaseStats: enemy.BaseStats{
			MaxHP:    500,
			Hit:      0,
			Chance:   0.0,
			Interval: 1 * time.Second,
		},
	}
	inst := enemyTmpl.NewInstance()

	events := make(chan CombatEvent, 50)
	session := NewSession(p, inst, events)

	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()

	session.RunBackground(ctx)

	var sawTailwindCast bool
	for evt := range events {
		if evt.Type == EventSorcery && evt.SorceryData != nil && evt.SorceryData.SpellName == "Tailwind Surge" {
			sawTailwindCast = true
			if !strings.Contains(evt.Message, "+15% Crit / +35% Crit Dmg") {
				t.Errorf("Expected Tailwind Surge message to contain '+15%% Crit / +35%% Crit Dmg', got %q", evt.Message)
			}
			if strings.Contains(evt.Message, "Speed") {
				t.Errorf("Tailwind Surge message must NOT contain 'Speed', got %q", evt.Message)
			}
			if evt.SorceryData.BuffDesc != "+15% Crit / +35% Crit Dmg" {
				t.Errorf("Expected BuffDesc '+15%% Crit / +35%% Crit Dmg', got %q", evt.SorceryData.BuffDesc)
			}
			break
		}
	}

	if !sawTailwindCast {
		t.Errorf("Expected to observe Tailwind Surge cast event")
	}
}

func TestCombatEnemySpellcastNoHealing(t *testing.T) {
	p := player.NewPlayer("SturdyHero")
	enemyTmpl := &enemy.Enemy{
		Identity: enemy.Identity{
			ID:    "boss_sorcerer",
			Name:  "Boss Sorcerer",
			Zones: []zone.ID{zone.Dungeon},
		},
		BaseStats: enemy.BaseStats{
			MaxHP:         100,
			Hit:           0,
			Chance:        0.0,
			Interval:      1 * time.Second,
			SpellName:     "Shadow Blast",
			SpellSchool:   "fire",
			SpellInterval: 40 * time.Millisecond,
			SpellHit:      12,
			SpellDoT:      4,
			SpellTicks:    2,
			IsBoss:        true,
		},
	}
	inst := enemyTmpl.NewInstance()

	initialPlayerHP := p.Snapshot().HP
	initialEnemyHP := inst.HP()

	events := make(chan CombatEvent, 50)
	session := NewSession(p, inst, events)

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	session.RunBackground(ctx)

	var sawEnemySpell bool
	for evt := range events {
		if evt.Type == EventSorcery && evt.SorceryData != nil && evt.SorceryData.IsEnemy {
			sawEnemySpell = true
			if evt.SorceryData.Damage <= 0 {
				t.Errorf("Expected enemy spell to deal positive damage")
			}
			if evt.SorceryData.Heal > 0 {
				t.Errorf("ENEMIES MUST NEVER HEAL! Saw heal: %d", evt.SorceryData.Heal)
			}
			// Verify enemy HP never exceeded initial HP
			if inst.HP() > initialEnemyHP {
				t.Errorf("Enemy HP exceeded initial HP (healing detected!): %d > %d", inst.HP(), initialEnemyHP)
			}
		}
	}

	if !sawEnemySpell {
		t.Errorf("Expected to observe enemy spellcast event")
	}
	if p.Snapshot().HP >= initialPlayerHP {
		t.Errorf("Expected player HP to be reduced by enemy spell, got %d vs %d", p.Snapshot().HP, initialPlayerHP)
	}
}

func TestCombatGemDropsAndRatBonus(t *testing.T) {
	p := player.NewPlayer("RatHunter")
	saveData := p.SaveData()
	saveData.Stats.Interval = 5 * time.Millisecond
	saveData.Stats.Hit = 100
	saveData.Stats.Chance = 1.0
	fastPlayer := player.NewPlayerFromSave(saveData)

	// 1. Treasure rat in Earth zone (Prospering Grounds)
	ratTmpl := &enemy.Enemy{
		Identity: enemy.Identity{
			ID:    "treasure_rat_prospering_grounds",
			Name:  "Treasure Rat",
			Zones: []zone.ID{zone.ProsperingGrounds},
		},
		BaseStats: enemy.BaseStats{
			MaxHP:    1,
			Hit:      0,
			Chance:   0.0,
			Interval: 1 * time.Second,
			Weight:   2,
		},
	}
	ratInst := ratTmpl.NewInstance()

	events := make(chan CombatEvent, 20)
	session := NewSession(fastPlayer, ratInst, events)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	session.RunBackground(ctx)

	var resEvt *CombatEvent
	for evt := range events {
		if evt.Type == EventResource {
			resEvt = &evt
			break
		}
	}

	if resEvt == nil || resEvt.ResourceData == nil {
		t.Fatalf("Expected Resource event with loot")
	}

	gemsGained := fastPlayer.Snapshot().Gems
	if gemsGained.Total() < 15 {
		t.Errorf("Expected Treasure Rat to drop at least 15 gems, got %d", gemsGained.Total())
	}
	if gemsGained.Earth <= 0 {
		t.Errorf("Expected Treasure Rat in Prospering Grounds to drop Earth gems, got %d", gemsGained.Earth)
	}
}

func TestRollZoneGemSchoolDistribution(t *testing.T) {
	const trials = 2000

	// 1. Single-gem zone: Arena -> Fire
	counts := make(map[sorcery.Element]int)
	for i := 0; i < trials; i++ {
		counts[rollZoneGemSchool(zone.Arena, "")]++
	}
	if float64(counts[sorcery.Fire])/trials < 0.75 {
		t.Errorf("Expected Arena Fire gem drop rate >= 75%%, got %.2f%% (%+v)", float64(counts[sorcery.Fire])*100/trials, counts)
	}
	for _, el := range []sorcery.Element{sorcery.Earth, sorcery.Water, sorcery.Wind} {
		if float64(counts[el])/trials > 0.12 {
			t.Errorf("Expected Arena %s gem drop rate <= 12%%, got %.2f%%", el, float64(counts[el])*100/trials)
		}
	}

	// 2. Dual-gem zone: Dungeon -> Water & Earth
	counts = make(map[sorcery.Element]int)
	for i := 0; i < trials; i++ {
		counts[rollZoneGemSchool(zone.Dungeon, "")]++
	}
	favoredTotal := counts[sorcery.Water] + counts[sorcery.Earth]
	if float64(favoredTotal)/trials < 0.75 {
		t.Errorf("Expected Dungeon Water+Earth gem drop rate >= 75%%, got %.2f%% (%+v)", float64(favoredTotal)*100/trials, counts)
	}
	if float64(counts[sorcery.Water])/trials < 0.30 || float64(counts[sorcery.Earth])/trials < 0.30 {
		t.Errorf("Expected Dungeon Water and Earth each >= 30%%, got %+v", counts)
	}
	for _, el := range []sorcery.Element{sorcery.Fire, sorcery.Wind} {
		if float64(counts[el])/trials > 0.15 {
			t.Errorf("Expected Dungeon %s gem drop rate <= 15%%, got %.2f%%", el, float64(counts[el])*100/trials)
		}
	}

	// 3. Enigmatic Abysm boss favors its own SpellSchool
	counts = make(map[sorcery.Element]int)
	for i := 0; i < trials; i++ {
		counts[rollZoneGemSchool(zone.EnigmaticAbysm, "fire")]++
	}
	if float64(counts[sorcery.Fire])/trials < 0.70 {
		t.Errorf("Expected Enigmatic Abysm fire boss to drop Fire >= 70%%, got %.2f%% (%+v)", float64(counts[sorcery.Fire])*100/trials, counts)
	}
}

func TestVerdantGrowthCooldownPersistsAcrossMonstersAndBuffDelaysCooldown(t *testing.T) {
	p := player.NewPlayer("DruidHero")
	saveData := p.SaveData()
	saveData.Stats.Interval = 15 * time.Millisecond
	saveData.Stats.Hit = 100
	saveData.Stats.Chance = 1.0
	saveData.Stats.MaxHP = 200
	saveData.Stats.HP = 100
	druid := player.NewPlayerFromSave(saveData)

	// Verdant Growth with 120ms cooldown (longer than any single 15ms monster fight!)
	verdant := &sorcery.Spell{
		ID:           "earth_verdant_growth",
		Name:         "Verdant Growth",
		School:       sorcery.Earth,
		Icon:         "🌿",
		Interval:     120 * time.Millisecond,
		HealBase:     5,
		HealPerLevel: 1,
		IsHoT:        true,
		HealTicks:    2,
	}
	sc := sorcery.NewCache([]*sorcery.Spell{verdant})
	druid.SetSorceryCache(sc)
	druid.AddGemsByElement(sorcery.Earth, 100)
	druid.UnlockSorcery("earth_verdant_growth")

	// Fight a sequence of weak monsters that each die in ~15-30ms (much shorter than the 120ms spell cooldown).
	// Because the player spell system persists cooldown across monsters, Verdant Growth MUST trigger!
	weakEnemyTmpl := &enemy.Enemy{
		Identity: enemy.Identity{
			ID:    "sprout_bug",
			Name:  "Sprout Bug",
			Zones: []zone.ID{zone.ProsperingGrounds},
		},
		BaseStats: enemy.BaseStats{
			MaxHP:    50, // Dies in 1 hit (15ms)
			Hit:      0,
			Chance:   0.0,
			Interval: 1 * time.Second,
		},
	}

	var sawVerdantCast bool
	for range 12 {
		inst := weakEnemyTmpl.NewInstance()
		events := make(chan CombatEvent, 50)
		session := NewSession(druid, inst, events)

		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		session.RunBackground(ctx)

		for evt := range events {
			if evt.Type == EventSorcery && evt.SorceryData != nil && evt.SorceryData.SpellName == "Verdant Growth" {
				sawVerdantCast = true
			}
		}
		cancel()
		if sawVerdantCast {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}

	if !sawVerdantCast {
		t.Fatalf("Expected Verdant Growth to trigger across short monster fights without cooldown resetting")
	}

	// Verify ActiveSpellBuff is set on the player for Verdant Growth AND survives after the monster died!
	snap := druid.Snapshot()
	if snap.ActiveSpellBuff == nil {
		t.Fatalf("Expected ActiveSpellBuff to be active for Verdant Growth and persist after monster death")
	}
	if snap.ActiveSpellBuff.SpellName != "Verdant Growth" || !snap.ActiveSpellBuff.IsHoT {
		t.Errorf("Expected ActiveSpellBuff for Verdant Growth HoT, got %+v", snap.ActiveSpellBuff)
	}
	if snap.ActiveSpellBuff.Description != "+5 HP/s" {
		t.Errorf("Expected Verdant Growth buff description '+5 HP/s', got %q", snap.ActiveSpellBuff.Description)
	}
	// While buff is active, cooldown must NOT have started yet (remains at full 120ms Interval)
	if snap.SpellCooldownRemaining != 120*time.Millisecond {
		t.Errorf("Expected SpellCooldownRemaining to stay at full %v while buff is active, got %v",
			120*time.Millisecond, snap.SpellCooldownRemaining)
	}
}

func TestCombatEnigmaticAbysmScalingAndDrops(t *testing.T) {
	p := player.NewPlayer("AbysmChallenger")
	p.SetZone(zone.EnigmaticAbysm)

	// Set combat stats to one-shot target quickly and unlock prestige
	sd := p.SaveData()
	sd.Stats.Level = 99
	sd.Stats.Interval = 5 * time.Millisecond
	sd.Stats.Hit = 1000
	sd.Stats.Chance = 1.0
	sd.Upgrades = player.UpgradeLevels{
		MaxHP:       99,
		Hit:         99,
		HitChance:   99,
		Speed:       99,
		CritChance:  99,
		CritDamage:  99,
		AutoHealer:  99,
		Lifesteal:   99,
		DoubleHit:   99,
		XPBonus:     99,
		SpellPower:  99,
		SpellDamage: 99,
		SpellVamp:   99,
	}
	fastPlayer := player.NewPlayerFromSave(sd)
	ok, msg := fastPlayer.SetZone(zone.EnigmaticAbysm)
	if !ok {
		t.Fatalf("Failed to set zone to EnigmaticAbysm: %s", msg)
	}

	abysmEnemyTmpl := &enemy.Enemy{
		Identity: enemy.Identity{
			ID:    "othila_eidolon",
			Name:  "ᛗ Othila Eidolon",
			Zones: []zone.ID{zone.EnigmaticAbysm},
		},
		BaseStats: enemy.BaseStats{
			MaxHP:         100,
			Hit:           20,
			Chance:        0.5,
			Interval:      1 * time.Second,
			SpellName:     "Void Rend",
			SpellSchool:   "fire",
			SpellHit:      15,
			SpellInterval: 500 * time.Millisecond,
			IsBoss:        true,
			IsPrestige:    true,
		},
	}
	inst := abysmEnemyTmpl.NewInstance()

	// Verify scaling logic at streak = 5
	// +10% HP per streak = +50% -> 150
	// +8% Atk & Spells per streak = +40% -> 28, 21
	inst.ApplyAbysmScaling(5)
	if inst.ScaledMaxHP != 150 {
		t.Errorf("Expected scaled MaxHP 150, got %d", inst.ScaledMaxHP)
	}
	if inst.ScaledHit != 28 {
		t.Errorf("Expected scaled Hit 28, got %d", inst.ScaledHit)
	}

	snapBefore := fastPlayer.Snapshot()

	events := make(chan CombatEvent, 50)
	session := NewSession(fastPlayer, inst, events)

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	session.RunBackground(ctx)

	var resEvt *CombatEvent
	for evt := range events {
		if evt.Type == EventResource {
			resCopy := evt
			resEvt = &resCopy
			break
		}
	}

	if resEvt == nil || resEvt.ResourceData == nil {
		t.Fatalf("Expected Resource event with loot")
	}

	// Must drop Night Crystal
	if resEvt.ResourceData.NightCrystal <= 0 {
		t.Errorf("Expected Enigmatic Abysm enemy to drop Night Crystals, got %d", resEvt.ResourceData.NightCrystal)
	}

	// Must NOT drop Iron, Silver, or Gold
	if resEvt.ResourceData.Iron != 0 || resEvt.ResourceData.Silver != 0 || resEvt.ResourceData.Gold != 0 {
		t.Errorf("Enigmatic Abysm enemy must NOT drop Iron/Silver/Gold, got Iron: %d, Silver: %d, Gold: %d",
			resEvt.ResourceData.Iron, resEvt.ResourceData.Silver, resEvt.ResourceData.Gold)
	}

	snapAfter := fastPlayer.Snapshot()
	if snapAfter.NightCrystal <= snapBefore.NightCrystal {
		t.Errorf("Expected player NightCrystal to increase, before: %d, after: %d",
			snapBefore.NightCrystal, snapAfter.NightCrystal)
	}
	if fastPlayer.AbysmStreak() != 1 {
		t.Errorf("Expected player AbysmStreak to be 1 after victory, got %d", fastPlayer.AbysmStreak())
	}
}

func TestSpellCritsAndSpellVamp(t *testing.T) {
	// Test player with 100% crit chance, 50% crit damage, 20% spell vamp
	p := player.NewPlayer("ArchmageCrit")
	p.AddXP(5000)
	sd := p.SaveData()
	sd.Stats.CritChance = 1.0
	sd.Stats.CritDamage = 0.50
	sd.Stats.SpellVamp = 0.20
	sd.Stats.MaxHP = 500
	sd.Stats.HP = 200 // Damaged player to observe healing from burst heal, HoT, and spell vamp
	p = player.NewPlayerFromSave(sd)

	// Create test spells
	strikeSpell := &sorcery.Spell{
		ID:          "test_strike",
		Name:        "Arcane Strike",
		School:      sorcery.Earth,
		Icon:        "💥",
		Interval:    10 * time.Millisecond,
		DamageBase:  100,
	}
	dotSpell := &sorcery.Spell{
		ID:          "test_dot",
		Name:        "Arcane Burn",
		School:      sorcery.Fire,
		Icon:        "🔥",
		Interval:    10 * time.Millisecond,
		DoTBase:     50,
		DoTTicks:    3,
	}
	healSpell := &sorcery.Spell{
		ID:          "test_heal",
		Name:        "Arcane Restoration",
		School:      sorcery.Water,
		Icon:        "💧",
		Interval:    10 * time.Millisecond,
		HealBase:    60,
	}

	sc := sorcery.NewCache([]*sorcery.Spell{strikeSpell, dotSpell, healSpell})
	p.SetSorceryCache(sc)

	// 1. Test direct damage spell crit & spell vamp
	p.UnlockSorcery("test_strike")
	p.EquipSorcery("test_strike")

	dummyTmpl := &enemy.Enemy{
		ID:   "dummy",
		Name: "Training Dummy",
		BaseStats: enemy.BaseStats{
			MaxHP:    1000,
			Hit:      1,
			Interval: 5 * time.Second,
		},
	}
	e := dummyTmpl.NewInstance()

	events := make(chan CombatEvent, 100)
	session := NewSession(p, e, events)
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	hpBefore := p.Snapshot().HP
	session.RunBackground(ctx)

	for evt := range events {
		if evt.Type == EventSorcery && evt.SorceryData != nil && evt.SorceryData.Damage > 0 {
			// Base was 100, with 50% crit should be 150
			if !evt.SorceryData.IsCrit {
				t.Errorf("Expected direct strike spell to crit with 100%% crit chance")
			}
			if evt.SorceryData.Damage != 150 {
				t.Errorf("Expected 150 crit damage (100 base + 50%%), got %d", evt.SorceryData.Damage)
			}
			if !strings.Contains(evt.Message, "CRIT") {
				t.Errorf("Expected event message to mention CRIT, got %q", evt.Message)
			}
			// Spell vamp: 20% of 150 = 30 healed
			snapAfter := p.Snapshot()
			if snapAfter.HP < hpBefore+30 {
				t.Errorf("Expected player HP to increase by at least 30 from Spell Vamp, before=%d, after=%d", hpBefore, snapAfter.HP)
			}
			break
		}
	}
	cancel()

	// 2. Test direct burst heal crit
	p2 := player.NewPlayer("HealCritHero")
	sd2 := p2.SaveData()
	sd2.Stats.CritChance = 1.0
	sd2.Stats.CritDamage = 0.50
	sd2.Stats.MaxHP = 500
	sd2.Stats.HP = 100
	p2 = player.NewPlayerFromSave(sd2)
	p2.SetSorceryCache(sc)
	p2.UnlockSorcery("test_heal")
	p2.EquipSorcery("test_heal")

	e2 := dummyTmpl.NewInstance()

	events2 := make(chan CombatEvent, 100)
	session2 := NewSession(p2, e2, events2)
	ctx2, cancel2 := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel2()

	session2.RunBackground(ctx2)
	for evt := range events2 {
		if evt.Type == EventSorcery && evt.SorceryData != nil && evt.SorceryData.Heal > 0 {
			// Base heal 60 + 50% crit = 90
			if !evt.SorceryData.IsCrit {
				t.Errorf("Expected burst heal spell to crit with 100%% crit chance")
			}
			if evt.SorceryData.Heal != 90 {
				t.Errorf("Expected 90 crit heal (60 base + 50%%), got %d", evt.SorceryData.Heal)
			}
			if !strings.Contains(evt.Message, "CRIT") {
				t.Errorf("Expected event message to mention CRIT, got %q", evt.Message)
			}
			break
		}
	}
	cancel2()
}

func TestNewElementalSpellsCombatMechanics(t *testing.T) {
	// Verify the 4 new spells in combat:
	// - Glacial Grasp (Water): attack slow on enemy
	// - Feral Tempest (Wind): companion pet speed buff
	// - Combustion (Fire): pure damage over time
	// - Seismic Slam (Earth): pure damaging strike
	glacialSpell := &sorcery.Spell{
		ID:           "water_glacial_grasp",
		Name:         "Glacial Grasp",
		School:       sorcery.Water,
		Icon:         "❄️",
		Interval:     20 * time.Millisecond,
		DamageBase:   15,
		SlowEnemy:    0.30,
		SlowDuration: 500 * time.Millisecond,
	}
	feralSpell := &sorcery.Spell{
		ID:           "wind_feral_tempest",
		Name:         "Feral Tempest",
		School:       sorcery.Wind,
		Icon:         "⚡",
		Interval:     20 * time.Millisecond,
		DamageBase:   12,
		BuffPetSpeed: 0.50,
		BuffDuration: 500 * time.Millisecond,
	}
	seismicSpell := &sorcery.Spell{
		ID:         "earth_seismic_slam",
		Name:       "Seismic Slam",
		School:     sorcery.Earth,
		Icon:       "💥",
		Interval:   20 * time.Millisecond,
		DamageBase: 28,
	}
	combustionSpell := &sorcery.Spell{
		ID:       "fire_combustion",
		Name:     "Combustion",
		School:   sorcery.Fire,
		Icon:     "🔥",
		Interval: 20 * time.Millisecond,
		DoTBase:  12,
		DoTTicks: 3,
	}
	cache := sorcery.NewCache([]*sorcery.Spell{glacialSpell, feralSpell, seismicSpell, combustionSpell})

	// 1. Water: Glacial Grasp
	p := player.NewPlayer("GlacialHero")
	p.SetSorceryCache(cache)
	p.UnlockSorcery("water_glacial_grasp")
	p.EquipSorcery("water_glacial_grasp")

	slowTmpl := &enemy.Enemy{
		ID:   "slow_target",
		Name: "Swift Bandit",
		BaseStats: enemy.BaseStats{
			MaxHP:    1000,
			Hit:      1,
			Interval: 500 * time.Millisecond,
		},
	}
	e := slowTmpl.NewInstance()

	events := make(chan CombatEvent, 100)
	session := NewSession(p, e, events)
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()

	session.RunBackground(ctx)
	var sawSlow bool
	for evt := range events {
		if evt.Type == EventSorcery && evt.SorceryData != nil && evt.SorceryData.SpellName == "Glacial Grasp" {
			if strings.Contains(evt.Message, "Slowed") {
				sawSlow = true
				break
			}
		}
	}
	cancel()
	if !sawSlow {
		t.Errorf("Expected Glacial Grasp to slow enemy attack speed and log event")
	}

	// 2. Wind: Feral Tempest with equipped Pet
	p2 := player.NewPlayer("TempestHero")
	p2.SetSorceryCache(cache)
	petTmpl := &pet.Pet{
		ID:          "pup",
		Name:        "Wolf Pup",
		BaseHit:     10,
		HitPerLevel: 1,
		Interval:    200 * time.Millisecond,
	}
	petCache := pet.NewCache([]*pet.Pet{petTmpl})
	p2.SetPetCache(petCache)
	p2.EquipPet("pup", 100.0)

	p2.UnlockSorcery("wind_feral_tempest")
	p2.EquipSorcery("wind_feral_tempest")

	dummyTmpl2 := &enemy.Enemy{
		ID:   "dummy2",
		Name: "Training Dummy 2",
		BaseStats: enemy.BaseStats{
			MaxHP:    1000,
			Hit:      1,
			Interval: 5 * time.Second,
		},
	}
	e2 := dummyTmpl2.NewInstance()

	events2 := make(chan CombatEvent, 100)
	session2 := NewSession(p2, e2, events2)
	ctx2, cancel2 := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel2()

	session2.RunBackground(ctx2)
	var sawPetSpeedBuff bool
	for evt := range events2 {
		if evt.Type == EventSorcery && evt.SorceryData != nil && evt.SorceryData.SpellName == "Feral Tempest" {
			if strings.Contains(evt.Message, "Pet Speed") {
				sawPetSpeedBuff = true
				break
			}
		}
	}
	cancel2()
	if !sawPetSpeedBuff {
		t.Errorf("Expected Feral Tempest to buff pet speed and log event")
	}

	// 3. Earth Seismic Slam pure strike & Fire Combustion pure DoT
	p3 := player.NewPlayer("SeismicHero")
	p3.SetSorceryCache(cache)
	p3.UnlockSorcery("earth_seismic_slam")
	p3.EquipSorcery("earth_seismic_slam")
	e3 := dummyTmpl2.NewInstance()
	events3 := make(chan CombatEvent, 100)
	session3 := NewSession(p3, e3, events3)
	ctx3, cancel3 := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel3()
	session3.RunBackground(ctx3)
	var sawSeismic bool
	for evt := range events3 {
		if evt.Type == EventSorcery && evt.SorceryData != nil && evt.SorceryData.SpellName == "Seismic Slam" {
			if evt.SorceryData.Damage > 0 {
				sawSeismic = true
				break
			}
		}
	}
	cancel3()
	if !sawSeismic {
		t.Errorf("Expected Seismic Slam to deal damage and log event")
	}

	p4 := player.NewPlayer("CombustionHero")
	p4.SetSorceryCache(cache)
	p4.UnlockSorcery("fire_combustion")
	p4.EquipSorcery("fire_combustion")
	e4 := dummyTmpl2.NewInstance()
	events4 := make(chan CombatEvent, 100)
	session4 := NewSession(p4, e4, events4)
	ctx4, cancel4 := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel4()
	session4.RunBackground(ctx4)
	var sawCombustion bool
	for evt := range events4 {
		if (evt.Type == EventSorcery || evt.Type == EventStatusTick) && evt.SorceryData != nil && evt.SorceryData.SpellName == "Combustion" {
			sawCombustion = true
			break
		}
	}
	cancel4()
	if !sawCombustion {
		t.Errorf("Expected Combustion to cast and log event")
	}
}

func TestCombatCompanionCrystalDrops(t *testing.T) {
	// 1. Verify 2-stage roll behavior on Snapshot directly
	snap := enemy.Snapshot{
		MaxHP:               500,
		CompanionCrystalMin: 15,
		CompanionCrystalMax: 20,
		IsBoss:              true,
		IsPrestige:          true,
	}

	var sawDrops bool
	for i := 0; i < 100; i++ {
		amount := snap.RollCompanionCrystals()
		if amount > 0 {
			sawDrops = true
			if amount < 15 || amount > 20 {
				t.Fatalf("Expected amount between 15 and 20, got %d", amount)
			}
		}
	}
	if !sawDrops {
		t.Errorf("Expected at least one crystal drop in 100 iterations with 65%% drop chance")
	}

	// 2. Verify combat session defeat awards Companion Crystals to player
	p := player.NewPlayer("PetLord")
	enemyTmpl := &enemy.Enemy{
		ID:                  "crystal_golem",
		Name:                "Crystal Golem",
		Zones:               []zone.ID{zone.Grasslands},
		Level:               10,
		MaxHP:               10,
		Hit:                 1,
		Chance:              1.0,
		Interval:            100 * time.Millisecond,
		CompanionCrystalMin: 50,
		CompanionCrystalMax: 50,
		IsBoss:              true,
		IsPrestige:          true,
	}

	// Defeat enemy until crystals drop (with 65% drop chance, at least 1 drop is virtually guaranteed within 10 battles)
	var gotCrystals bool
	for attempt := 0; attempt < 10 && !gotCrystals; attempt++ {
		inst := enemyTmpl.NewInstance()
		events := make(chan CombatEvent, 100)
		session := NewSession(p, inst, events)

		saveData := p.SaveData()
		saveData.Stats.Interval = 5 * time.Millisecond
		saveData.Stats.Hit = 100
		saveData.Stats.Chance = 1.0
		fastPlayer := player.NewPlayerFromSave(saveData)
		session.Player = fastPlayer

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		session.RunBackground(ctx)

		for evt := range events {
			if evt.Type == EventResource && evt.ResourceData != nil {
				if evt.ResourceData.CompanionCrystal > 0 {
					gotCrystals = true
					if evt.ResourceData.CompanionCrystal != 50 {
						t.Errorf("Expected 50 companion crystals, got %d", evt.ResourceData.CompanionCrystal)
					}
					if fastPlayer.Snapshot().CompanionCrystal < 50 {
						t.Errorf("Expected player to have >= 50 companion crystals, got %d", fastPlayer.Snapshot().CompanionCrystal)
					}
				}
			}
		}
		cancel()
	}

	if !gotCrystals {
		t.Errorf("Expected to receive companion crystals from defeating crystal golem")
	}
}





