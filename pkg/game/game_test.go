package game

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"sneeder/pkg/bootstrap"
	"sneeder/pkg/combat"
	"sneeder/pkg/enemy"
	"sneeder/pkg/player"
)

func TestPushLogNonBlocking(t *testing.T) {
	mgr := &Manager{
		LogChan: make(chan LogEvent, 5), // Tiny buffer to easily trigger overflow
	}

	// Push 20 events. This MUST NOT deadlock or block.
	for i := 1; i <= 20; i++ {
		mgr.PushLog(LogEvent{
			Type:      LogSystem,
			SystemMsg: fmt.Sprintf("Event %d", i),
		})
	}

	// Drain what's in the buffer (should be 5 items)
	var received []string
	for {
		select {
		case evt := <-mgr.LogChan:
			received = append(received, evt.SystemMsg)
		default:
			goto Drained
		}
	}
Drained:

	if len(received) != 5 {
		t.Fatalf("Expected 5 events in buffer, got %d", len(received))
	}

	// The newest event (Event 20) must be the last one in the buffer
	if received[len(received)-1] != "Event 20" {
		t.Errorf("Expected latest event to be 'Event 20', got %q", received[len(received)-1])
	}
}

func TestPushLogAndHistory(t *testing.T) {
	mgr := NewManager(nil, nil, nil, 1)

	// Push events
	mgr.PushLog(LogEvent{Type: LogSystem, SystemMsg: "Combat initialized."})
	mgr.PushLog(LogEvent{
		Type: LogCombat,
		CombatEvent: &combat.CombatEvent{
			Type:    combat.EventVictory,
			Message: "Goblin Defeated!",
		},
	})

	// Check LastOutcome
	outcome := mgr.LastOutcome()
	if outcome == nil || outcome.Type != combat.EventVictory || outcome.Message != "Goblin Defeated!" {
		t.Fatalf("LastOutcome mismatch: %+v", outcome)
	}

	// Push defeat
	mgr.PushLog(LogEvent{
		Type: LogCombat,
		CombatEvent: &combat.CombatEvent{
			Type:    combat.EventDefeat,
			Message: "Hero fell in battle!",
		},
	})
	outcome2 := mgr.LastOutcome()
	if outcome2 == nil || outcome2.Type != combat.EventDefeat {
		t.Fatalf("Expected latest outcome to be EventDefeat, got: %+v", outcome2)
	}

	// Check RecentOutcomes
	outcomes := mgr.RecentOutcomes(5)
	if len(outcomes) != 2 {
		t.Fatalf("Expected 2 recent outcomes, got %d", len(outcomes))
	}

	// Check RecentLogs
	recent := mgr.RecentLogs(2)
	if len(recent) != 2 {
		t.Fatalf("Expected 2 recent logs, got %d", len(recent))
	}
	if recent[0].ID >= recent[1].ID || recent[1].ID == 0 {
		t.Errorf("Expected strictly increasing event IDs, got %d, %d", recent[0].ID, recent[1].ID)
	}
}

func TestPushLogMonotonicID(t *testing.T) {
	mgr := NewManager(nil, nil, nil, 1)

	for i := 1; i <= 10; i++ {
		mgr.PushLog(LogEvent{Type: LogSystem, SystemMsg: fmt.Sprintf("Log %d", i)})
	}

	recent := mgr.RecentLogs(10)
	if len(recent) != 10 {
		t.Fatalf("Expected 10 logs, got %d", len(recent))
	}

	for i := 0; i < len(recent); i++ {
		expectedID := uint64(i + 1)
		if recent[i].ID != expectedID {
			t.Errorf("Log %d has ID %d, want %d", i, recent[i].ID, expectedID)
		}
	}

	// Verify LogChan receives the exact same IDs
	for i := 0; i < 10; i++ {
		select {
		case evt := <-mgr.LogChan:
			expectedID := uint64(i + 1)
			if evt.ID != expectedID {
				t.Errorf("LogChan evt %d has ID %d, want %d", i, evt.ID, expectedID)
			}
		default:
			t.Fatalf("Expected evt %d in LogChan", i)
		}
	}
}

func TestFormatLogEvent(t *testing.T) {
	// 1. System Log
	sysEvt := LogEvent{
		Type:      LogSystem,
		SystemMsg: "Game saved successfully.",
	}
	if got := FormatLogEvent(sysEvt); got != "Game saved successfully." {
		t.Errorf("System log format mismatch: got %q", got)
	}

	// 2. Combat Hit
	hitEvt := LogEvent{
		Type: LogCombat,
		CombatEvent: &combat.CombatEvent{
			Type: combat.EventHit,
			HitData: &combat.HitContext{
				AttackerName: "Hero",
				TargetName:   "Goblin",
				DamageDealt:  25,
				TargetHP:     55,
			},
		},
	}
	hitStr := FormatLogEvent(hitEvt)
	if !strings.Contains(hitStr, "Hero -> Goblin") || !strings.Contains(hitStr, "25 dmg") {
		t.Errorf("Combat hit format mismatch: got %q", hitStr)
	}

	// 2b. Combat Hit with negative TargetHP clamped to 0
	overkillEvt := LogEvent{
		Type: LogCombat,
		CombatEvent: &combat.CombatEvent{
			Type: combat.EventHit,
			HitData: &combat.HitContext{
				AttackerName: "Hero",
				TargetName:   "Goblin",
				DamageDealt:  100,
				TargetHP:     -45,
			},
		},
	}
	overkillStr := FormatLogEvent(overkillEvt)
	if !strings.Contains(overkillStr, "0 HP left") {
		t.Errorf("Expected negative TargetHP to be formatted as '0 HP left', got %q", overkillStr)
	}

	// 3. Combat Victory
	vicEvt := LogEvent{
		Type: LogCombat,
		CombatEvent: &combat.CombatEvent{
			Type:    combat.EventVictory,
			Message: "Goblin Defeated!",
		},
	}
	vicStr := FormatLogEvent(vicEvt)
	if !strings.Contains(vicStr, "VICTORY: Goblin Defeated!") {
		t.Errorf("Victory format mismatch: got %q", vicStr)
	}

	// 4. Combat Defeat
	defEvt := LogEvent{
		Type: LogCombat,
		CombatEvent: &combat.CombatEvent{
			Type:    combat.EventDefeat,
			Message: "Hero was defeated!",
		},
	}
	defStr := FormatLogEvent(defEvt)
	if !strings.Contains(defStr, "DEFEAT: Hero was defeated!") {
		t.Errorf("Defeat format mismatch: got %q", defStr)
	}

	// 5. Combat Double Hit
	doubleEvt := LogEvent{
		Type: LogCombat,
		CombatEvent: &combat.CombatEvent{
			Type: combat.EventHit,
			HitData: &combat.HitContext{
				AttackerName: "Hero",
				TargetName:   "Goblin",
				DamageDealt:  35,
				TargetHP:     20,
				IsDoubleHit:  true,
			},
		},
	}
	doubleStr := FormatLogEvent(doubleEvt)
	if !strings.Contains(doubleStr, "[DOUBLE]") || !strings.Contains(doubleStr, "35 dmg") {
		t.Errorf("Double hit format mismatch: got %q", doubleStr)
	}

	// 5b. Combat Double Hit with Crit
	doubleCritEvt := LogEvent{
		Type: LogCombat,
		CombatEvent: &combat.CombatEvent{
			Type: combat.EventHit,
			HitData: &combat.HitContext{
				AttackerName: "Hero",
				TargetName:   "Goblin",
				DamageDealt:  70,
				TargetHP:     5,
				IsDoubleHit:  true,
				IsCrit:       true,
			},
		},
	}
	doubleCritStr := FormatLogEvent(doubleCritEvt)
	if !strings.Contains(doubleCritStr, "[DOUBLE]") || !strings.Contains(doubleCritStr, "[CRIT]") || !strings.Contains(doubleCritStr, "70 dmg") {
		t.Errorf("Double hit crit format mismatch: got %q", doubleCritStr)
	}

	// 5c. Combat Double Hit Miss
	doubleMissEvt := LogEvent{
		Type: LogCombat,
		CombatEvent: &combat.CombatEvent{
			Type:    combat.EventMiss,
			Message: "Hero missed!",
			HitData: &combat.HitContext{
				AttackerName: "Hero",
				TargetName:   "Goblin",
				IsDoubleHit:  true,
				IsMiss:       true,
			},
		},
	}
	doubleMissStr := FormatLogEvent(doubleMissEvt)
	if !strings.Contains(doubleMissStr, "[DOUBLE]") || !strings.Contains(doubleMissStr, "Hero missed!") {
		t.Errorf("Double hit miss format mismatch: got %q", doubleMissStr)
	}

	// 6. Combat Sorcery Event
	sorcEvt := LogEvent{
		Type: LogCombat,
		CombatEvent: &combat.CombatEvent{
			Type:    combat.EventSorcery,
			Message: "💨 [Hero] cast Zephyr Flurry! +35% Speed for 5s!",
		},
	}
	sorcStr := FormatLogEvent(sorcEvt)
	if sorcStr != "💨 [Hero] cast Zephyr Flurry! +35% Speed for 5s!" {
		t.Errorf("Sorcery event format mismatch: got %q", sorcStr)
	}

	// 7. Combat Status Tick Event
	tickEvt := LogEvent{
		Type: LogCombat,
		CombatEvent: &combat.CombatEvent{
			Type:    combat.EventStatusTick,
			Message: "🌿 [Hero] healed +2 HP from Verdant Growth (100 HP)",
		},
	}
	tickStr := FormatLogEvent(tickEvt)
	if tickStr != "🌿 [Hero] healed +2 HP from Verdant Growth (100 HP)" {
		t.Errorf("Status tick format mismatch: got %q", tickStr)
	}
}

func TestPassiveRegen(t *testing.T) {
	p := player.NewPlayer("RegenHero")
	p.ModifyHP(-50) // Damage hero (100 -> 50 HP)
	initialHP := p.Snapshot().HP

	mgr := &Manager{
		Player:  p,
		LogChan: make(chan LogEvent, 50),
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Regen 10% every 5 milliseconds
	mgr.StartPassiveRegen(ctx, 5*time.Millisecond, 0.10)

	// Wait briefly for a few regen ticks
	time.Sleep(25 * time.Millisecond)
	cancel()
	mgr.Wait()

	afterHP := p.Snapshot().HP
	if afterHP <= initialHP {
		t.Errorf("Expected HP to increase from regen; initial=%d, after=%d", initialHP, afterHP)
	}
}

func TestStartAutoCombatZonePooling(t *testing.T) {
	data, err := bootstrap.InitGameData()
	if err != nil {
		t.Fatalf("InitGameData failed: %v", err)
	}

	p := player.NewPlayer("CombatHero")
	// Fast attack and high damage for deterministic rapid battle
	saveData := p.SaveData()
	saveData.Stats.Hit = 999
	saveData.Stats.Interval = 5 * time.Millisecond
	saveData.Stats.Chance = 1.0
	fastHero := player.NewPlayerFromSave(saveData)

	mgr := NewManager(fastHero, data, nil, 1)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	mgr.StartAutoCombat(ctx)

	// Wait for at least one outcome to be logged
	deadline := time.After(1 * time.Second)
	var foundOutcome bool
	for !foundOutcome {
		select {
		case <-deadline:
			t.Fatalf("Timed out waiting for combat victory in auto combat")
		default:
			if mgr.LastOutcome() != nil {
				foundOutcome = true
			}
			time.Sleep(10 * time.Millisecond)
		}
	}

	outcome := mgr.LastOutcome()
	if outcome.Type != combat.EventVictory {
		t.Errorf("Expected victory outcome, got %v", outcome.Type)
	}
}

func TestSelectWeightedEnemy(t *testing.T) {
	// 1. Empty pool returns nil
	if got := SelectWeightedEnemy(nil); got != nil {
		t.Errorf("Expected nil for empty pool, got %v", got)
	}

	// 2. Single item pool returns that item
	single := []*enemy.Enemy{
		{ID: "only_one", Weight: 50},
	}
	if got := SelectWeightedEnemy(single); got == nil || got.ID != "only_one" {
		t.Errorf("Expected only_one, got %v", got)
	}

	// 3. Weighted selection distribution
	common := &enemy.Enemy{ID: "common", Weight: 900}
	rare := &enemy.Enemy{ID: "rare", Weight: 100}
	pool := []*enemy.Enemy{common, rare}

	counts := make(map[string]int)
	const trials = 1000
	for range trials {
		picked := SelectWeightedEnemy(pool)
		counts[picked.ID]++
	}

	if counts["common"] <= counts["rare"] {
		t.Errorf("Expected common enemy to appear far more often than rare enemy: common=%d, rare=%d",
			counts["common"], counts["rare"])
	}
}

func TestSelectWeightedEnemyWithRatMultiplier(t *testing.T) {
	common := &enemy.Enemy{Identity: enemy.Identity{ID: "goblin", Name: "Goblin"}, BaseStats: enemy.BaseStats{Weight: 90}}
	rat := &enemy.Enemy{Identity: enemy.Identity{ID: "treasure_rat_forest", Name: "Treasure Rat"}, BaseStats: enemy.BaseStats{Weight: 10}}
	pool := []*enemy.Enemy{common, rat}

	const trials = 10000

	// 1. Base multiplier (1.0x)
	var countBase int
	for range trials {
		if SelectWeightedEnemyWithMultiplier(pool, 1.0).IsTreasureRat() {
			countBase++
		}
	}

	// 2. Max mastery multiplier (3.0x)
	var countMax int
	for range trials {
		if SelectWeightedEnemyWithMultiplier(pool, 3.0).IsTreasureRat() {
			countMax++
		}
	}

	// Ratio countMax / countBase should be approximately 3.0 (allow range [2.0, 4.0])
	if countBase == 0 {
		t.Fatalf("Expected non-zero base rat encounters in %d trials", trials)
	}
	ratio := float64(countMax) / float64(countBase)
	if ratio < 2.0 || ratio > 4.0 {
		t.Errorf("Expected ~3x multiplier on rat encounters, got ratio %f (base=%d, max=%d)", ratio, countBase, countMax)
	}
}

func TestActiveEnemy(t *testing.T) {
	p := player.NewPlayer("TestHero")
	mgr := NewManager(p, nil, nil, 1)

	if mgr.ActiveEnemy() != nil {
		t.Errorf("Expected nil initial active enemy, got %v", mgr.ActiveEnemy())
	}

	tmpl := &enemy.Enemy{
		Identity: enemy.Identity{ID: "bat", Name: "Bat"},
		BaseStats: enemy.BaseStats{MaxHP: 30},
	}
	inst := tmpl.NewInstance()

	mgr.SetActiveEnemy(inst)
	if mgr.ActiveEnemy() != inst {
		t.Errorf("Expected active enemy to be inst, got %v", mgr.ActiveEnemy())
	}

	mgr.SetActiveEnemy(nil)
	if mgr.ActiveEnemy() != nil {
		t.Errorf("Expected nil active enemy after clear, got %v", mgr.ActiveEnemy())
	}

	// Concurrent race check
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			for range 50 {
				mgr.SetActiveEnemy(inst)
				_ = mgr.ActiveEnemy()
				mgr.SetActiveEnemy(nil)
			}
		})
	}
	wg.Wait()
}

func TestAutoHealerReviveCountdownReporting(t *testing.T) {
	data, err := bootstrap.InitGameData()
	if err != nil {
		t.Fatalf("InitGameData failed: %v", err)
	}
	for _, e := range data.Enemies.All() {
		e.Interval = 5 * time.Millisecond
		e.Hit = 100
		e.Chance = 1.0
	}

	p := player.NewPlayer("DoomedHero")
	saveData := p.SaveData()
	saveData.Stats.HP = 1
	saveData.Stats.MaxHP = 100
	saveData.Stats.Hit = 0
	saveData.Stats.ReviveDelay = 80 * time.Millisecond
	weakHero := player.NewPlayerFromSave(saveData)

	mgr := NewManager(weakHero, data, nil, 1)
	mgr.ReviveIntervalOverride = 15 * time.Millisecond

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	mgr.StartAutoCombat(ctx)

	var sawDefeat, sawCountdown, sawRestored bool
	deadline := time.After(1 * time.Second)

	for !sawRestored {
		select {
		case <-deadline:
			t.Fatalf("Timed out waiting for revive cycle. sawDefeat=%v, sawCountdown=%v, sawRestored=%v",
				sawDefeat, sawCountdown, sawRestored)
		case evt := <-mgr.LogChan:
			if evt.Type == LogSystem {
				if strings.Contains(evt.SystemMsg, "was defeated! Awaiting Auto-Healer") {
					sawDefeat = true
				}
				if strings.Contains(evt.SystemMsg, "remaining before revive...") {
					sawCountdown = true
				}
				if strings.Contains(evt.SystemMsg, "Auto-Healer restored") {
					sawRestored = true
				}
			}
		}
	}

	if !sawDefeat {
		t.Errorf("Expected defeat notification")
	}
	if !sawCountdown {
		t.Errorf("Expected at least one remaining time countdown report before revive")
	}
	if !sawRestored {
		t.Errorf("Expected Auto-Healer restored notification")
	}
	if weakHero.Snapshot().HP != 100 {
		t.Errorf("Expected hero HP restored to 100, got %d", weakHero.Snapshot().HP)
	}
}

func TestResumeRevivalFromSaveWithoutCombat(t *testing.T) {
	data, err := bootstrap.InitGameData()
	if err != nil {
		t.Fatalf("InitGameData failed: %v", err)
	}

	p := player.NewPlayer("ResumingHero")
	saveData := p.SaveData()
	saveData.Stats.HP = 0
	saveData.Stats.MaxHP = 100
	saveData.Stats.IsReviving = true
	saveData.Stats.ReviveRemaining = 80 * time.Millisecond
	resumingHero := player.NewPlayerFromSave(saveData)

	mgr := NewManager(resumingHero, data, nil, 1)
	mgr.ReviveIntervalOverride = 20 * time.Millisecond

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	mgr.StartAutoCombat(ctx)

	var sawResumeMsg, sawRestored bool
	deadline := time.After(1 * time.Second)

	for !sawRestored {
		select {
		case <-deadline:
			t.Fatalf("Timed out waiting for revive resume. sawResumeMsg=%v, sawRestored=%v",
				sawResumeMsg, sawRestored)
		case evt := <-mgr.LogChan:
			if evt.Type == LogSystem {
				if strings.Contains(evt.SystemMsg, "Resuming revival for ResumingHero") {
					sawResumeMsg = true
				}
				if strings.Contains(evt.SystemMsg, "Auto-Healer restored ResumingHero") {
					sawRestored = true
				}
			}
		}
	}

	if !sawResumeMsg {
		t.Errorf("Expected 'Resuming revival for ResumingHero' log notification")
	}
	if !sawRestored {
		t.Errorf("Expected Auto-Healer restored notification")
	}
	if resumingHero.Snapshot().HP != 100 {
		t.Errorf("Expected hero HP restored to 100, got %d", resumingHero.Snapshot().HP)
	}
	if resumingHero.Snapshot().Meta.TotalTimesFallen != 0 {
		t.Errorf("Resuming revival must not increment TotalTimesFallen, got %d", resumingHero.Snapshot().Meta.TotalTimesFallen)
	}
}

func TestQuitMidRevivalSavesRemainingTime(t *testing.T) {
	data, err := bootstrap.InitGameData()
	if err != nil {
		t.Fatalf("InitGameData failed: %v", err)
	}

	p := player.NewPlayer("FaintingHero")
	p.RecordPlayerDefeat()
	p.SetReviveRemaining(500 * time.Millisecond)

	mgr := NewManager(p, data, nil, 1)
	mgr.ReviveIntervalOverride = 50 * time.Millisecond

	ctx, cancel := context.WithCancel(context.Background())

	// Cancel context after 100ms so revival is interrupted midway
	time.AfterFunc(100*time.Millisecond, cancel)

	success := mgr.RunRevivalSequence(ctx, true)
	if success {
		t.Errorf("Expected RunRevivalSequence to return false when cancelled")
	}

	if !p.IsReviving() {
		t.Errorf("Player should remain in reviving state after quit")
	}

	left := p.ReviveRemaining()
	if left >= 500*time.Millisecond || left <= 0 {
		t.Errorf("Expected remaining revival time to be between 0 and 500ms, got %v", left)
	}

	// Verify SaveData captures accurate remaining time
	sd := p.SaveData()
	if !sd.Stats.IsReviving {
		t.Errorf("SaveData.Stats.IsReviving should be true")
	}
	if sd.Stats.ReviveRemaining >= 500*time.Millisecond || sd.Stats.ReviveRemaining <= 0 {
		t.Errorf("SaveData.Stats.ReviveRemaining should be between 0 and 500ms, got %v", sd.Stats.ReviveRemaining)
	}
}

func TestAllowsLogFilter(t *testing.T) {
	// Default configuration: Autosave is OFF, all others ON
	def := player.DefaultLogFilterConfig()
	if def.ShowAutosave {
		t.Errorf("DefaultLogFilterConfig must have ShowAutosave=false")
	}
	if !def.ShowEncounters || !def.ShowEnemy || !def.ShowPet || !def.ShowPlayer || !def.ShowRewards || !def.ShowResources || !def.ShowSystem {
		t.Errorf("DefaultLogFilterConfig must have combat categories enabled")
	}

	// 1. Autosave logs
	saveEvt := LogEvent{Type: LogSystem, SystemMsg: "Autosaved successfully."}
	if AllowsLog(saveEvt, def) {
		t.Errorf("Expected autosave log to be filtered out with default config")
	}
	def.ShowAutosave = true
	if !AllowsLog(saveEvt, def) {
		t.Errorf("Expected autosave log to be allowed when ShowAutosave=true")
	}

	// 2. System logs
	sysEvt := LogEvent{Type: LogSystem, SystemMsg: "Auto-Healer restored Hero."}
	filters := player.DefaultLogFilterConfig()
	if !AllowsLog(sysEvt, filters) {
		t.Errorf("Expected system log to be allowed by default")
	}
	filters.ShowSystem = false
	if AllowsLog(sysEvt, filters) {
		t.Errorf("Expected system log to be filtered out when ShowSystem=false")
	}

	// 3. Enemy attack logs
	enemyHit := LogEvent{
		Type: LogCombat,
		CombatEvent: &combat.CombatEvent{
			Type: combat.EventHit,
			HitData: &combat.HitContext{
				IsEnemy:      true,
				AttackerName: "Goblin",
				TargetName:   "Hero",
				DamageDealt:  15,
			},
		},
	}
	filters = player.DefaultLogFilterConfig()
	if !AllowsLog(enemyHit, filters) {
		t.Errorf("Expected enemy attack to be allowed by default")
	}
	filters.ShowEnemy = false
	if AllowsLog(enemyHit, filters) {
		t.Errorf("Expected enemy attack to be filtered when ShowEnemy=false")
	}

	// 4. Pet attack logs
	petHit := LogEvent{
		Type: LogCombat,
		CombatEvent: &combat.CombatEvent{
			Type: combat.EventHit,
			HitData: &combat.HitContext{
				IsPet:        true,
				AttackerName: "Dire Wolf",
				TargetName:   "Goblin",
				DamageDealt:  20,
			},
		},
	}
	filters = player.DefaultLogFilterConfig()
	if !AllowsLog(petHit, filters) {
		t.Errorf("Expected pet attack to be allowed by default")
	}
	filters.ShowPet = false
	if AllowsLog(petHit, filters) {
		t.Errorf("Expected pet attack to be filtered when ShowPet=false")
	}

	// 5. Player attack logs
	playerHit := LogEvent{
		Type: LogCombat,
		CombatEvent: &combat.CombatEvent{
			Type: combat.EventHit,
			HitData: &combat.HitContext{
				AttackerName: "Hero",
				TargetName:   "Goblin",
				DamageDealt:  30,
			},
		},
	}
	filters = player.DefaultLogFilterConfig()
	if !AllowsLog(playerHit, filters) {
		t.Errorf("Expected player attack to be allowed by default")
	}
	filters.ShowPlayer = false
	if AllowsLog(playerHit, filters) {
		t.Errorf("Expected player attack to be filtered when ShowPlayer=false")
	}

	// 6. Rewards logs
	victoryEvt := LogEvent{
		Type: LogCombat,
		CombatEvent: &combat.CombatEvent{
			Type:    combat.EventVictory,
			Message: "Victory over Goblin!",
		},
	}
	filters = player.DefaultLogFilterConfig()
	if !AllowsLog(victoryEvt, filters) {
		t.Errorf("Expected victory reward to be allowed by default")
	}
	filters.ShowRewards = false
	if AllowsLog(victoryEvt, filters) {
		t.Errorf("Expected victory reward to be filtered when ShowRewards=false")
	}

	// 7. Resource gain logs
	lootEvt := LogEvent{
		Type: LogCombat,
		CombatEvent: &combat.CombatEvent{
			Type:    combat.EventResource,
			Message: "Loot: +12 XP, ⛏️ 5 Iron",
		},
	}
	filters = player.DefaultLogFilterConfig()
	if !AllowsLog(lootEvt, filters) {
		t.Errorf("Expected resource loot to be allowed by default")
	}
	filters.ShowResources = false
	if AllowsLog(lootEvt, filters) {
		t.Errorf("Expected resource loot to be filtered when ShowResources=false")
	}

	// 8. Enemy encounter logs
	encEvt := LogEvent{
		Type: LogCombat,
		CombatEvent: &combat.CombatEvent{
			Type:    combat.EventEncounter,
			Message: "Cave Bat encountered!",
		},
	}
	filters = player.DefaultLogFilterConfig()
	if !AllowsLog(encEvt, filters) {
		t.Errorf("Expected encounter log to be allowed by default")
	}
	filters.ShowEncounters = false
	if AllowsLog(encEvt, filters) {
		t.Errorf("Expected encounter log to be filtered when ShowEncounters=false")
	}
}

func TestAutoSaveStatusTracking(t *testing.T) {
	mgr := NewManager(nil, nil, nil, 1)

	// Initial status should be idle
	status := mgr.AutoSaveStatus()
	if status.State != AutoSaveIdle {
		t.Errorf("Expected initial state AutoSaveIdle, got %v", status.State)
	}

	// Transition to saving
	mgr.setAutoSaveSaving()
	status = mgr.AutoSaveStatus()
	if status.State != AutoSaveSaving {
		t.Errorf("Expected state AutoSaveSaving, got %v", status.State)
	}

	// Transition to success
	saveTime := time.Now()
	mgr.setAutoSaveSuccess(saveTime)
	status = mgr.AutoSaveStatus()
	if status.State != AutoSaveSuccess {
		t.Errorf("Expected state AutoSaveSuccess, got %v", status.State)
	}
	if !status.LastSaved.Equal(saveTime) {
		t.Errorf("Expected LastSaved %v, got %v", saveTime, status.LastSaved)
	}

	// Transition to error
	mgr.setAutoSaveError("Disk quota exceeded")
	status = mgr.AutoSaveStatus()
	if status.State != AutoSaveError {
		t.Errorf("Expected state AutoSaveError, got %v", status.State)
	}
	if status.ErrMessage != "Disk quota exceeded" {
		t.Errorf("Expected ErrMessage 'Disk quota exceeded', got %q", status.ErrMessage)
	}

	// Verify concurrent access safety
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(2)
		go func(idx int) {
			defer wg.Done()
			if idx%2 == 0 {
				mgr.setAutoSaveSaving()
			} else {
				mgr.setAutoSaveSuccess(time.Now())
			}
		}(i)
		go func() {
			defer wg.Done()
			_ = mgr.AutoSaveStatus()
		}()
	}
	wg.Wait()
}

func TestSelectEncounterEnemyBossPityAndRareMultiplier(t *testing.T) {
	common := &enemy.Enemy{Identity: enemy.Identity{ID: "common_mob", Name: "Common Mob"}, BaseStats: enemy.BaseStats{Weight: 100}}
	rare := &enemy.Enemy{Identity: enemy.Identity{ID: "rare_mob", Name: "Rare Mob"}, BaseStats: enemy.BaseStats{Weight: 25}}
	boss := &enemy.Enemy{Identity: enemy.Identity{ID: "boss_mob", Name: "Zone Boss"}, BaseStats: enemy.BaseStats{Weight: 4, IsBoss: true}}
	pool := []*enemy.Enemy{common, rare, boss}

	// 1. Boss must not be classified as Treasure Rat, but both Rare and Boss must qualify as RareOrAbove
	if boss.IsTreasureRat() {
		t.Errorf("Expected boss IsTreasureRat() to be false")
	}
	if !boss.IsRareOrAbove() || !rare.IsRareOrAbove() || common.IsRareOrAbove() {
		t.Errorf("Unexpected IsRareOrAbove classifications: boss=%v, rare=%v, common=%v",
			boss.IsRareOrAbove(), rare.IsRareOrAbove(), common.IsRareOrAbove())
	}

	// 2. At 250+ consecutive non-boss encounters, boss spawn is 100% guaranteed
	for range 100 {
		picked := SelectEncounterEnemy(pool, 1.0, player.BossPityThreshold)
		if picked == nil || !picked.IsBossEnemy() {
			t.Fatalf("Expected guaranteed boss at pity threshold %d, got %+v", player.BossPityThreshold, picked)
		}
	}

	// 3. Rare & Boss enemies receive the Zone Mastery multiplier (3.0x vs 1.0x)
	const trials = 10000
	var rareBossBase, rareBossMax int
	for range trials {
		if SelectEncounterEnemy(pool, 1.0, 0).IsRareOrAbove() {
			rareBossBase++
		}
		if SelectEncounterEnemy(pool, 3.0, 0).IsRareOrAbove() {
			rareBossMax++
		}
	}
	if rareBossMax <= int(float64(rareBossBase)*1.8) {
		t.Errorf("Expected 3.0x mastery multiplier to significantly boost rare/boss encounters: base=%d, max=%d", rareBossBase, rareBossMax)
	}
}




