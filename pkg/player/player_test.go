package player

import (
	"math"
	"strings"
	"sync"
	"testing"
	"time"

	"sneeder/pkg/pet"
	"sneeder/pkg/sorcery"
	"sneeder/pkg/zone"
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
	if snap.CritChance != 0.0 {
		t.Errorf("Expected initial CritChance 0.0, got %f", snap.CritChance)
	}
	if snap.CritDamage != 0.20 {
		t.Errorf("Expected initial CritDamage 0.20, got %f", snap.CritDamage)
	}
	if snap.DoubleHit != 0.0 {
		t.Errorf("Expected initial DoubleHit 0.0, got %f", snap.DoubleHit)
	}
	if snap.Iron != 0 || snap.Silver != 0 || snap.Gold != 0 || snap.Ticket != 0 {
		t.Errorf("Expected initial currencies to be 0, got Iron=%d, Silver=%d, Gold=%d, Ticket=%d",
			snap.Iron, snap.Silver, snap.Gold, snap.Ticket)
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

	// Multi-level jump: with gentle early curve (L1: 100, L2: 195, L3: 320, L4: 475, L5: 660, L6: 875)
	// Add 2500 XP -> Reaches Level 6 (5 tickets awarded)
	p.AddXP(2500.0)
	snap4 := p.Snapshot()
	if snap4.Level != 6 {
		t.Errorf("Expected Level 6 after 2500 XP jump, got Level %d", snap4.Level)
	}
	if snap4.Ticket != 5 { // Level 2, 3, 4, 5, 6 = 5 tickets total
		t.Errorf("Expected 5 tickets total, got %d", snap4.Ticket)
	}
}

func TestConcurrentPlayer(t *testing.T) {
	p := NewPlayer("ConcurrentHero")
	var wg sync.WaitGroup

	// Concurrently invoke various methods to test thread safety and race conditions
	for range 50 {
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

func TestCurrencies(t *testing.T) {
	p := NewPlayer("Miner")
	p.AddIron(50)
	p.AddGold(10)

	snap := p.Snapshot()
	if snap.Iron != 50 {
		t.Errorf("Expected 50 Iron, got %d", snap.Iron)
	}
	if snap.Gold != 10 {
		t.Errorf("Expected 10 Gold, got %d", snap.Gold)
	}
}

func TestCalculateUpgradeCost(t *testing.T) {
	// Tier 1 (Level 0): Iron only (5)
	c0 := CalculateUpgradeCost(0)
	if c0.Iron != 5 || c0.Silver != 0 || c0.Gold != 0 || c0.Ticket != 0 {
		t.Errorf("Lvl 0 cost mismatch: %+v", c0)
	}

	// Tier 1 (Level 9): 5 + 27 + 162 = 194 Iron
	c9 := CalculateUpgradeCost(9)
	if c9.Iron != 194 || c9.Silver != 0 {
		t.Errorf("Lvl 9 cost mismatch: %+v", c9)
	}

	// Tier 2 (Level 10): offset = 1 -> Iron = 200 + 35 + 3 = 238, Silver = 220 + 45 + 4 = 269
	c10 := CalculateUpgradeCost(10)
	if c10.Iron != 238 || c10.Silver != 269 || c10.Gold != 0 {
		t.Errorf("Lvl 10 cost mismatch: %+v", c10)
	}

	// Tier 3 (Level 25): offset = 1 -> Iron = 1500 + 60 + 5 = 1565, Silver = 1900 + 90 + 7 = 1997
	c25 := CalculateUpgradeCost(25)
	if c25.Iron != 1565 || c25.Silver != 1997 || c25.Gold != 0 {
		t.Errorf("Lvl 25 cost mismatch: %+v", c25)
	}

	// Tier 4 (Level 50): offset = 1 -> Iron = 6500 + 140 = 6640, Silver = 8800 + 180 + 6 = 8986, Gold = 9500 + 220 + 8 = 9728
	c50 := CalculateUpgradeCost(50)
	if c50.Iron != 6640 || c50.Silver != 8986 || c50.Gold != 9728 {
		t.Errorf("Lvl 50 cost mismatch: %+v", c50)
	}

	// Tier 4 (Level 75): offset = 26 -> Iron = 10140, Silver = 17536, Gold = 20628, Ticket = 0
	c75 := CalculateUpgradeCost(75)
	if c75.Iron != 10140 || c75.Silver != 17536 || c75.Gold != 20628 || c75.Ticket != 0 {
		t.Errorf("Lvl 75 cost mismatch: %+v", c75)
	}

	// Tier 4 end (Level 78): offset = 29 -> Iron = 10560, Silver = 19066, Gold = 22608, Ticket = 0
	c78 := CalculateUpgradeCost(78)
	if c78.Iron != 10560 || c78.Silver != 19066 || c78.Gold != 22608 || c78.Ticket != 0 {
		t.Errorf("Lvl 78 cost mismatch: %+v", c78)
	}

	// Tier 5 start (Level 79, final 20%): exponential scaling, no Tickets
	c79 := CalculateUpgradeCost(79)
	if c79.Iron != 11616 || c79.Silver != 21354 || c79.Gold != 25773 || c79.Ticket != 0 {
		t.Errorf("Lvl 79 cost mismatch: %+v", c79)
	}

	// Tier 5 peak (Level 98 -> 99): exponential scaling, no Tickets
	c98 := CalculateUpgradeCost(98)
	if c98.Iron != 71042 || c98.Silver != 183916 || c98.Gold != 310713 || c98.Ticket != 0 {
		t.Errorf("Lvl 98 cost mismatch: %+v", c98)
	}

	// Verify strict monotonicity, Iron < Silver < Gold (lvl 50+), and Ticket == 0 across all levels 0..98
	var prev UpgradeCost
	for lvl := 0; lvl < MaxUpgradeLevel; lvl++ {
		c := CalculateUpgradeCost(lvl)
		if c.Ticket != 0 {
			t.Fatalf("Expected 0 tickets at lvl %d, got %d", lvl, c.Ticket)
		}
		if c.Iron <= prev.Iron {
			t.Fatalf("Iron cost did not increase at lvl %d: %d -> %d", lvl, prev.Iron, c.Iron)
		}
		if lvl >= 10 && c.Silver <= prev.Silver {
			t.Fatalf("Silver cost did not increase at lvl %d: %d -> %d", lvl, prev.Silver, c.Silver)
		}
		if lvl >= 50 {
			if c.Gold <= prev.Gold {
				t.Fatalf("Gold cost did not increase at lvl %d: %d -> %d", lvl, prev.Gold, c.Gold)
			}
			if !(c.Iron < c.Silver && c.Silver < c.Gold) {
				t.Fatalf("Expected Iron < Silver < Gold at lvl %d, got %+v", lvl, c)
			}
		}
		prev = c
	}

	// Cap (Level 99): Should return empty/zero cost
	c99 := CalculateUpgradeCost(99)
	if c99 != (UpgradeCost{}) {
		t.Errorf("Lvl 99 cost should be empty, got %+v", c99)
	}
}

func TestBuyUpgrade(t *testing.T) {
	p := NewPlayer("Upgrader")

	// 1. Cannot afford Level 1 MaxHP without iron
	ok, msg := p.BuyUpgrade(UpgradeMaxHP)
	if ok || msg != "Insufficient resources!" {
		t.Errorf("Expected failure with insufficient resources, got ok=%v, msg=%s", ok, msg)
	}

	// 2. Buy MaxHP Level 1 (costs 5 Iron)
	p.AddIron(5)
	ok, msg = p.BuyUpgrade(UpgradeMaxHP)
	if !ok {
		t.Fatalf("Expected BuyUpgrade(MaxHP) to succeed: %s", msg)
	}
	snap := p.Snapshot()
	if snap.Upgrades.MaxHP != 1 {
		t.Errorf("Expected Upgrades.MaxHP == 1, got %d", snap.Upgrades.MaxHP)
	}
	if snap.MaxHP != 175 { // Base was 100 + 75 = 175
		t.Errorf("Expected MaxHP to be 175, got %d", snap.MaxHP)
	}
	if snap.Iron != 0 {
		t.Errorf("Expected 0 iron left, got %d", snap.Iron)
	}

	// 3. Buy Hit (costs 5 Iron for level 0 -> 1)
	p.AddIron(5)
	ok, _ = p.BuyUpgrade(UpgradeHit)
	if !ok || p.Snapshot().Hit != 17 { // Base 15 + 2 = 17
		t.Errorf("BuyUpgrade(Hit) failed: ok=%v, hit=%d", ok, p.Snapshot().Hit)
	}

	// 4. Buy HitChance (costs 5 Iron for level 0 -> 1)
	p.AddIron(5)
	ok, _ = p.BuyUpgrade(UpgradeHitChance)
	if !ok || math.Abs(p.Snapshot().Chance-0.7525) > 1e-4 { // Base 0.75 + 0.0025 = 0.7525
		t.Errorf("BuyUpgrade(HitChance) failed: ok=%v, chance=%f", ok, p.Snapshot().Chance)
	}

	// 5. Buy Speed (costs 5 Iron for level 0 -> 1)
	p.AddIron(5)
	ok, _ = p.BuyUpgrade(UpgradeSpeed)
	if !ok || p.Snapshot().Interval != 5*time.Second-36*time.Millisecond {
		t.Errorf("BuyUpgrade(Speed) failed: ok=%v, interval=%v", ok, p.Snapshot().Interval)
	}

	// 6. Buy CritChance (costs 5 Iron for level 0 -> 1)
	p.AddIron(5)
	ok, _ = p.BuyUpgrade(UpgradeCritChance)
	// Base 0.0 + 0.005 (upgrade) + 0.004 (Master Artisan Lvl 2 from 5 total upgrades) = 0.009
	if !ok || math.Abs(p.Snapshot().CritChance-0.009) > 1e-4 {
		t.Errorf("BuyUpgrade(CritChance) failed: ok=%v, crit_chance=%f", ok, p.Snapshot().CritChance)
	}

	// 7. Buy CritDamage (costs 5 Iron for level 0 -> 1)
	p.AddIron(5)
	ok, _ = p.BuyUpgrade(UpgradeCritDamage)
	if !ok || math.Abs(p.Snapshot().CritDamage-0.21) > 1e-4 { // Base 0.20 + 0.01 = 0.21 (21%)
		t.Errorf("BuyUpgrade(CritDamage) failed: ok=%v, crit_damage=%f", ok, p.Snapshot().CritDamage)
	}

	// 8. Buy AutoHealer (costs 5 Iron for level 0 -> 1)
	p.AddIron(5)
	ok, _ = p.BuyUpgrade(UpgradeAutoHealer)
	if !ok || p.Snapshot().ReviveDelay != 60*time.Second-500*time.Millisecond {
		t.Errorf("BuyUpgrade(AutoHealer) failed: ok=%v, revive_delay=%v", ok, p.Snapshot().ReviveDelay)
	}
	if math.Abs(p.Snapshot().RegenRate-0.011) > 1e-4 {
		t.Errorf("BuyUpgrade(AutoHealer) failed: regen_rate=%f", p.Snapshot().RegenRate)
	}

	// 9. Buy Lifesteal (costs 5 Iron for level 0 -> 1)
	p.AddIron(5)
	ok, _ = p.BuyUpgrade(UpgradeLifesteal)
	if !ok || math.Abs(p.Snapshot().Lifesteal-0.002) > 1e-4 { // Base 0.0 + 0.002 = 0.002 (0.2%)
		t.Errorf("BuyUpgrade(Lifesteal) failed: ok=%v, lifesteal=%f", ok, p.Snapshot().Lifesteal)
	}

	// 10. Buy DoubleHit (costs 5 Iron for level 0 -> 1)
	p.AddIron(5)
	ok, _ = p.BuyUpgrade(UpgradeDoubleHit)
	if !ok || math.Abs(p.Snapshot().DoubleHit-0.0015) > 1e-4 {
		t.Errorf("BuyUpgrade(DoubleHit) failed: ok=%v, double_hit=%f", ok, p.Snapshot().DoubleHit)
	}
	if p.upgrades.Get(UpgradeDoubleHit) != 1 {
		t.Errorf("Expected UpgradeLevels.Get(UpgradeDoubleHit) == 1, got %d", p.upgrades.Get(UpgradeDoubleHit))
	}

	// 11. Level 99 DoubleHit cap test (must cap at exactly 15%) - requires no Tickets
	saveDataDouble := p.SaveData()
	saveDataDouble.Upgrades.DoubleHit = 98
	almostMaxPlayer := NewPlayerFromSave(saveDataDouble)
	almostMaxPlayer.AddIron(500000)
	almostMaxPlayer.AddSilver(500000)
	almostMaxPlayer.AddGold(500000)

	ok, msg = almostMaxPlayer.BuyUpgrade(UpgradeDoubleHit)
	if !ok {
		t.Fatalf("Expected level 99 purchase to succeed without tickets: %s", msg)
	}
	snap99 := almostMaxPlayer.Snapshot()
	if snap99.Upgrades.DoubleHit != 99 {
		t.Errorf("Expected level 99, got %d", snap99.Upgrades.DoubleHit)
	}
	if snap99.DoubleHit != 0.15 {
		t.Errorf("Expected DoubleHit cap to be exactly 0.15 (15%%), got %f", snap99.DoubleHit)
	}

	// Trying to buy past 99 fails
	ok, msg = almostMaxPlayer.BuyUpgrade(UpgradeDoubleHit)
	if ok || msg != "Upgrade is already at maximum level (99)!" {
		t.Errorf("Expected max level rejection for DoubleHit, got ok=%v, msg=%s", ok, msg)
	}

	// 12. Max level cap test for CritChance
	saveData := p.SaveData()
	saveData.Upgrades.CritChance = 99
	maxedPlayer := NewPlayerFromSave(saveData)
	maxedPlayer.AddIron(100000)
	maxedPlayer.AddSilver(100000)
	maxedPlayer.AddGold(1000)
	maxedPlayer.AddTicket(100)

	ok, msg = maxedPlayer.BuyUpgrade(UpgradeCritChance)
	if ok || msg != "Upgrade is already at maximum level (99)!" {
		t.Errorf("Expected max level rejection, got ok=%v, msg=%s", ok, msg)
	}
}

func TestPlayerZones(t *testing.T) {
	p := NewPlayer("Traveler")

	// 1. Initial zone defaults to Prospering Grounds
	if p.CurrentZone() != zone.ProsperingGrounds {
		t.Errorf("Expected initial zone to be ProsperingGrounds, got %v", p.CurrentZone())
	}

	// 2. Cannot travel to Arena without defeating Crypt Overlord
	ok, _ := p.SetZone(zone.Arena)
	if ok {
		t.Errorf("Expected SetZone(Arena) to fail without defeating Crypt Overlord")
	}

	// 3. Cannot travel to current zone (already in Prospering Grounds)
	ok, msg := p.SetZone(zone.ProsperingGrounds)
	if ok || msg != "You are already in Prospering Grounds" {
		t.Errorf("Expected already in zone failure, got ok=%v, msg=%s", ok, msg)
	}

	// 4. Cannot travel to Grasslands without defeating Meadow Behemoth (even if high level)
	p.stats.Level = 50
	ok, msg = p.SetZone(zone.Grasslands)
	if ok {
		t.Errorf("Expected SetZone(Grasslands) to fail before defeating Meadow Behemoth")
	}

	// 5. Defeat Meadow Behemoth -> unlocks Grasslands regardless of player level
	p.stats.Level = 1
	p.RecordEnemyDefeat("boss_meadow_colossus")
	ok, msg = p.SetZone(zone.Grasslands)
	if !ok || p.CurrentZone() != zone.Grasslands {
		t.Errorf("Expected SetZone(Grasslands) to succeed after defeating Meadow Behemoth, got ok=%v, msg=%s", ok, msg)
	}

	// 6. Cannot travel to Dark Forest without defeating Gale Chieftain
	ok, msg = p.SetZone(zone.Forest)
	if ok {
		t.Errorf("Expected SetZone(Forest) to fail before defeating Gale Chieftain")
	}

	// 7. Defeat Gale Chieftain -> unlocks Dark Forest
	p.RecordEnemyDefeat("boss_grasslands_zephyr_chieftain")
	ok, msg = p.SetZone(zone.Forest)
	if !ok || p.CurrentZone() != zone.Forest {
		t.Errorf("Expected SetZone(Forest) to succeed, got ok=%v, msg=%s, zone=%v", ok, msg, p.CurrentZone())
	}

	// 8. Cannot travel to Cosmos Canyon without defeating Grand Champion Ignis
	ok, _ = p.SetZone(zone.CosmosCanyon)
	if ok {
		t.Errorf("Expected SetZone(CosmosCanyon) to fail without defeating Grand Champion Ignis")
	}
}

func TestMetaStats(t *testing.T) {
	p := NewPlayer("MetaHero")

	// 1. Defeat tracking
	p.RecordEnemyDefeat("goblin_scout")
	p.RecordEnemyDefeat("goblin_scout")
	p.RecordEnemyDefeat("cave_bat")
	p.RecordPlayerDefeat()

	snap := p.Snapshot()
	if snap.Meta.TotalEnemiesDefeated != 3 {
		t.Errorf("Expected 3 defeated enemies, got %d", snap.Meta.TotalEnemiesDefeated)
	}
	if snap.Meta.TotalTimesFallen != 1 {
		t.Errorf("Expected 1 death, got %d", snap.Meta.TotalTimesFallen)
	}
	if snap.Meta.EnemyDefeats["goblin_scout"] != 2 {
		t.Errorf("Expected 2 goblin scout defeats, got %d", snap.Meta.EnemyDefeats["goblin_scout"])
	}
	if snap.Meta.EnemyDefeats["cave_bat"] != 1 {
		t.Errorf("Expected 1 cave bat defeat, got %d", snap.Meta.EnemyDefeats["cave_bat"])
	}

	// 2. Resource flow tracking
	p.AddIron(50)
	p.AddSilver(100)
	p.AddGold(10)
	p.AddTicket(3)
	p.AddXP(200)

	snap2 := p.Snapshot()
	if snap2.Meta.IronGained != 50 || snap2.Meta.SilverGained != 100 || snap2.Meta.GoldGained != 10 {
		t.Errorf("Resource gained tracking mismatch: %+v", snap2.Meta)
	}
	if snap2.Meta.TotalXPGained != 200 {
		t.Errorf("XP gained tracking mismatch: got %f, want 200", snap2.Meta.TotalXPGained)
	}

	// 3. Upgrade spending tracking
	// Tier 1 upgrade cost for Lvl 0 is 5 Iron
	ok, _ := p.BuyUpgrade(UpgradeMaxHP)
	if !ok {
		t.Fatalf("BuyUpgrade failed")
	}

	snap3 := p.Snapshot()
	if snap3.Meta.TotalUpgradesPurchased != 1 {
		t.Errorf("Expected 1 upgrade purchased, got %d", snap3.Meta.TotalUpgradesPurchased)
	}
	if snap3.Meta.IronSpent != 5 {
		t.Errorf("Expected 5 iron spent, got %d", snap3.Meta.IronSpent)
	}

	// 4. Concurrency & Deep Copy Safety: Mutating player doesn't alter past snapshot map
	p.RecordEnemyDefeat("dire_wolf")
	if snap3.Meta.EnemyDefeats["dire_wolf"] != 0 {
		t.Errorf("Snapshot map was mutated by subsequent player recording!")
	}
}

func TestSessionStats(t *testing.T) {
	p := NewPlayer("SessionHero")
	sess0 := p.SessionStats()
	if sess0.StartTime.IsZero() {
		t.Errorf("Expected non-zero session start time")
	}
	if sess0.EnemyDefeats != 0 || sess0.PlayerDefeats != 0 || sess0.XPGained != 0 {
		t.Errorf("Expected zero initial session stats, got %+v", sess0)
	}

	p.RecordEnemyDefeat("goblin_scout")
	p.RecordEnemyDefeat("cave_bat")
	p.RecordPlayerDefeat()
	p.AddIron(25)
	p.AddSilver(50)
	p.AddGold(2)
	p.AddTicket(1)
	p.AddXP(75.5)

	sess1 := p.SessionStats()
	if sess1.EnemyDefeats != 2 {
		t.Errorf("Expected 2 session enemy defeats, got %d", sess1.EnemyDefeats)
	}
	if sess1.PlayerDefeats != 1 {
		t.Errorf("Expected 1 session player defeat, got %d", sess1.PlayerDefeats)
	}
	if sess1.IronGained != 25 || sess1.SilverGained != 50 || sess1.GoldGained != 2 || sess1.TicketsGained != 1 {
		t.Errorf("Unexpected session currencies: %+v", sess1)
	}
	if sess1.XPGained != 75.5 {
		t.Errorf("Expected 75.5 session XP, got %f", sess1.XPGained)
	}

	// Verify Snapshot carries SessionStats
	snap := p.Snapshot()
	if snap.Session.EnemyDefeats != 2 || snap.Session.IronGained != 25 {
		t.Errorf("Snapshot did not reflect session stats: %+v", snap.Session)
	}

	// Test ResetSessionStats
	time.Sleep(5 * time.Millisecond)
	p.ResetSessionStats()
	sess2 := p.SessionStats()
	if sess2.EnemyDefeats != 0 || sess2.PlayerDefeats != 0 || sess2.IronGained != 0 || sess2.XPGained != 0 {
		t.Errorf("Expected zero stats after reset, got %+v", sess2)
	}
	if !sess2.StartTime.After(sess0.StartTime) {
		t.Errorf("Expected new StartTime after reset")
	}
}

func TestPlayerTheme(t *testing.T) {
	p := NewPlayer("Themer")

	// Default theme is empty string
	if p.GetTheme() != "" {
		t.Errorf("Expected initial theme to be empty, got %q", p.GetTheme())
	}

	// Set theme
	p.SetTheme("tokyonight")
	if p.GetTheme() != "tokyonight" {
		t.Errorf("Expected theme to be tokyonight, got %q", p.GetTheme())
	}

	// Verify Snapshot carries Theme
	snap := p.Snapshot()
	if snap.Theme != "tokyonight" {
		t.Errorf("Snapshot did not reflect theme: %q", snap.Theme)
	}

	// Verify SaveData carries Theme and restores properly
	saveData := p.SaveData()
	if saveData.Base.Theme != "tokyonight" {
		t.Errorf("SaveData did not reflect theme: %q", saveData.Base.Theme)
	}

	p2 := NewPlayerFromSave(saveData)
	if p2.GetTheme() != "tokyonight" {
		t.Errorf("Restored player did not have theme: %q", p2.GetTheme())
	}
}

func TestPlayerEmojiWidth(t *testing.T) {
	p := NewPlayer("EmojiHero")
	if p.GetEmojiWidth() != 0 {
		t.Errorf("Expected initial EmojiWidth to be 0 (auto), got %d", p.GetEmojiWidth())
	}

	// Test cycling
	if w := p.CycleEmojiWidth(); w != 1 {
		t.Errorf("Cycle 1 want 1, got %d", w)
	}
	if w := p.CycleEmojiWidth(); w != 2 {
		t.Errorf("Cycle 2 want 2, got %d", w)
	}
	if w := p.CycleEmojiWidth(); w != 0 {
		t.Errorf("Cycle 3 want 0, got %d", w)
	}

	p.SetEmojiWidth(2)
	snap := p.Snapshot()
	if snap.EmojiWidth != 2 {
		t.Errorf("Snapshot EmojiWidth = %d, want 2", snap.EmojiWidth)
	}

	saveData := p.SaveData()
	if saveData.Base.EmojiWidth != 2 {
		t.Errorf("SaveData Base.EmojiWidth = %d, want 2", saveData.Base.EmojiWidth)
	}

	p2 := NewPlayerFromSave(saveData)
	if p2.GetEmojiWidth() != 2 {
		t.Errorf("Restored player EmojiWidth = %d, want 2", p2.GetEmojiWidth())
	}
}

func TestZoneMasteryCurves(t *testing.T) {
	// 1. RequiredZoneXP tests
	req1 := RequiredZoneXP(1)
	if req1 != 67.0 {
		t.Errorf("Expected Level 1 -> 2 required XP to be 67.0, got %f", req1)
	}

	prevReq := req1
	for lvl := int64(2); lvl < MaxZoneLevel; lvl++ {
		req := RequiredZoneXP(lvl)
		if req <= prevReq {
			t.Errorf("RequiredZoneXP not strictly monotonically increasing at level %d: %f <= %f", lvl, req, prevReq)
		}
		prevReq = req
	}

	// 2. ZoneBonusPercent tests
	if bonus0 := ZoneBonusPercent(0); bonus0 != 0.0 {
		t.Errorf("Expected Level 0 bonus to be 0.0, got %f", bonus0)
	}
	if bonus1 := ZoneBonusPercent(1); bonus1 != 0.0 {
		t.Errorf("Expected Level 1 bonus to be 0.0, got %f", bonus1)
	}
	if bonus50 := ZoneBonusPercent(50); math.Abs(bonus50-0.10) > 1e-9 {
		t.Errorf("Expected Level 50 bonus to be 0.10 (10%%), got %f", bonus50)
	}
	if bonus99 := ZoneBonusPercent(99); math.Abs(bonus99-0.20) > 1e-9 {
		t.Errorf("Expected Level 99 bonus to be 0.20 (20%%), got %f", bonus99)
	}
	if bonusOver := ZoneBonusPercent(150); bonusOver != 0.20 {
		t.Errorf("Expected Level > 99 bonus to be capped at 0.20, got %f", bonusOver)
	}

	// 3. ZoneRatMultiplier tests (1.0x at lvl 1 up to 3.0x at lvl 99)
	if mult0 := ZoneRatMultiplier(0); mult0 != 1.0 {
		t.Errorf("Expected Level 0 rat multiplier to be 1.0, got %f", mult0)
	}
	if mult1 := ZoneRatMultiplier(1); mult1 != 1.0 {
		t.Errorf("Expected Level 1 rat multiplier to be 1.0, got %f", mult1)
	}
	if mult50 := ZoneRatMultiplier(50); math.Abs(mult50-2.0) > 1e-9 {
		t.Errorf("Expected Level 50 rat multiplier to be 2.0 (2x), got %f", mult50)
	}
	if mult99 := ZoneRatMultiplier(99); math.Abs(mult99-3.0) > 1e-9 {
		t.Errorf("Expected Level 99 rat multiplier to be 3.0 (3x), got %f", mult99)
	}
	if multOver := ZoneRatMultiplier(150); multOver != 3.0 {
		t.Errorf("Expected Level > 99 rat multiplier to be capped at 3.0, got %f", multOver)
	}
}

func TestAddZoneXP(t *testing.T) {
	p := NewPlayer("ZoneFarmer")

	// Default unvisited zone
	initProg := p.GetZoneProgress(zone.ProsperingGrounds)
	if initProg.Level != 1 || initProg.XP != 0 {
		t.Errorf("Expected initial zone progress Level 1, 0 XP, got %+v", initProg)
	}
	if bonus := p.ZoneBonus(zone.ProsperingGrounds); bonus != 0.0 {
		t.Errorf("Expected initial zone bonus 0.0, got %f", bonus)
	}

	// Snapshot reflects default
	snap := p.Snapshot()
	snapProg := snap.GetZoneProgress(zone.ProsperingGrounds)
	if snapProg.Level != 1 || snapProg.XP != 0 {
		t.Errorf("Expected snapshot zone progress Level 1, 0 XP, got %+v", snapProg)
	}
	if bonus := snap.ZoneBonus(zone.ProsperingGrounds); bonus != 0.0 {
		t.Errorf("Expected snapshot zone bonus 0.0, got %f", bonus)
	}

	// Add partial XP (no level up)
	leveled, oldL, newL := p.AddZoneXP(zone.ProsperingGrounds, 50.0)
	if leveled || oldL != 1 || newL != 1 {
		t.Errorf("Expected no level up on 50 XP, got leveled=%v, old=%d, new=%d", leveled, oldL, newL)
	}
	prog := p.GetZoneProgress(zone.ProsperingGrounds)
	if prog.Level != 1 || prog.XP != 50.0 {
		t.Errorf("Expected Level 1, 50 XP, got %+v", prog)
	}

	// Add enough to reach Level 2 (50 + 20 = 70 XP >= 67 XP)
	leveled, oldL, newL = p.AddZoneXP(zone.ProsperingGrounds, 20.0)
	if !leveled || oldL != 1 || newL != 2 {
		t.Errorf("Expected level up to 2, got leveled=%v, old=%d, new=%d", leveled, oldL, newL)
	}
	prog = p.GetZoneProgress(zone.ProsperingGrounds)
	if prog.Level != 2 || prog.XP != 3.0 {
		t.Errorf("Expected Level 2, 3 XP remaining, got %+v", prog)
	}
	if p.ZoneBonus(zone.ProsperingGrounds) <= 0 {
		t.Errorf("Expected positive zone bonus at Level 2, got %f", p.ZoneBonus(zone.ProsperingGrounds))
	}

	// Zero or negative XP should do nothing
	leveled, _, _ = p.AddZoneXP(zone.ProsperingGrounds, -10.0)
	if leveled {
		t.Errorf("Did not expect level up on negative XP")
	}

	// Multi-level jump to MaxZoneLevel (99)
	p.AddZoneXP(zone.ProsperingGrounds, 100_000_000.0)
	prog99 := p.GetZoneProgress(zone.ProsperingGrounds)
	if prog99.Level != MaxZoneLevel {
		t.Errorf("Expected Level %d, got %d", MaxZoneLevel, prog99.Level)
	}
	if prog99.XP != 0 {
		t.Errorf("Expected 0 XP at MaxZoneLevel, got %f", prog99.XP)
	}
	if bonus := p.ZoneBonus(zone.ProsperingGrounds); math.Abs(bonus-0.20) > 1e-9 {
		t.Errorf("Expected 20%% bonus at max level, got %f", bonus)
	}

	// Adding further XP at max level does not level up
	leveled, oldL, newL = p.AddZoneXP(zone.ProsperingGrounds, 5000.0)
	if leveled || oldL != 99 || newL != 99 {
		t.Errorf("Expected no level up past max level, got leveled=%v, old=%d, new=%d", leveled, oldL, newL)
	}
}

func TestZoneProgressPersistence(t *testing.T) {
	p := NewPlayer("PersistHero")
	p.AddZoneXP(zone.ProsperingGrounds, 500.0)
	p.AddZoneXP(zone.Forest, 2000.0)

	origPG := p.GetZoneProgress(zone.ProsperingGrounds)
	origForest := p.GetZoneProgress(zone.Forest)

	// Save
	saveData := p.SaveData()
	if len(saveData.ZoneProgress) != 2 {
		t.Fatalf("Expected 2 zone entries in SaveData, got %d", len(saveData.ZoneProgress))
	}

	// Restore
	p2 := NewPlayerFromSave(saveData)
	p2PG := p2.GetZoneProgress(zone.ProsperingGrounds)
	p2Forest := p2.GetZoneProgress(zone.Forest)

	if p2PG.Level != origPG.Level || p2PG.XP != origPG.XP {
		t.Errorf("ProsperingGrounds mismatch after restore: expected %+v, got %+v", origPG, p2PG)
	}
	if p2Forest.Level != origForest.Level || p2Forest.XP != origForest.XP {
		t.Errorf("Forest mismatch after restore: expected %+v, got %+v", origForest, p2Forest)
	}

	// Verify BossPityCount increments on non-bosses, persists in SaveData, and resets to 0 on boss encounter
	for i := int64(1); i <= 5; i++ {
		if got := p.RecordZoneEncounter(zone.ProsperingGrounds, false); got != i {
			t.Fatalf("Expected BossPityCount %d, got %d", i, got)
		}
	}
	pSaved := NewPlayerFromSave(p.SaveData())
	if pSaved.BossPityCount(zone.ProsperingGrounds) != 5 {
		t.Errorf("Expected persisted BossPityCount 5, got %d", pSaved.BossPityCount(zone.ProsperingGrounds))
	}
	if got := pSaved.RecordZoneEncounter(zone.ProsperingGrounds, true); got != 0 {
		t.Errorf("Expected BossPityCount to reset to 0 on boss encounter, got %d", got)
	}
}

func TestTicketRedemption(t *testing.T) {
	p := NewPlayer("TicketHero")

	// 1. Insufficient tickets
	res, err := p.RedeemTicket()
	if err == nil || res.Success {
		t.Fatalf("Expected error when redeeming with 0 tickets, got res=%+v", res)
	}

	// 2. Single ticket redemption
	p.AddTicket(1)
	res, err = p.RedeemTicket()
	if err != nil || !res.Success {
		t.Fatalf("Expected successful redemption, got err=%v, res=%+v", err, res)
	}
	if res.NumUpgrades < 0 || res.NumUpgrades > 5 {
		t.Errorf("Expected 0-5 upgrades, got %d", res.NumUpgrades)
	}
	if res.IsMilestone {
		t.Errorf("1st ticket should not be a milestone bonus")
	}
	if len(res.UpgradesGained) != res.NumUpgrades {
		t.Errorf("UpgradesGained length %d != NumUpgrades %d", len(res.UpgradesGained), res.NumUpgrades)
	}

	snap := p.Snapshot()
	if snap.Ticket != 0 {
		t.Errorf("Expected 0 tickets remaining, got %d", snap.Ticket)
	}
	if snap.Meta.TicketsRedeemed != 1 {
		t.Errorf("Expected TicketsRedeemed == 1, got %d", snap.Meta.TicketsRedeemed)
	}
	if snap.Meta.TicketSpent != 1 {
		t.Errorf("Expected TicketSpent == 1, got %d", snap.Meta.TicketSpent)
	}
	if snap.TicketsUntilBonus() != 4 {
		t.Errorf("Expected 4 tickets until bonus, got %d", snap.TicketsUntilBonus())
	}

	// 3. Cadence to milestone bonus (every 5 tickets)
	// Currently at 1 redeemed. Add 4 tickets to reach 5 total redeemed.
	p.AddTicket(4)
	for i := 2; i <= 4; i++ {
		r, err := p.RedeemTicket()
		if err != nil || !r.Success {
			t.Fatalf("Redemption #%d failed: %v", i, err)
		}
		if r.IsMilestone {
			t.Errorf("Ticket #%d should not be milestone", i)
		}
	}

	// 5th ticket spent MUST be a milestone bonus granting at least 3 upgrades
	r5, err := p.RedeemTicket()
	if err != nil || !r5.Success {
		t.Fatalf("5th ticket redemption failed: %v", err)
	}
	if !r5.IsMilestone {
		t.Errorf("Expected 5th ticket to trigger milestone bonus")
	}
	if r5.NumUpgrades < 3 || r5.NumUpgrades > 5 {
		t.Errorf("Expected milestone to grant at least 3 upgrades (3-5), got %d", r5.NumUpgrades)
	}
	if p.TicketsUntilBonus() != 5 {
		t.Errorf("Expected TicketsUntilBonus to reset to 5, got %d", p.TicketsUntilBonus())
	}

	// 4. Batch redemption with RedeemTickets(5)
	p.AddTicket(5)
	batch, err := p.RedeemTickets(5)
	if err != nil {
		t.Fatalf("RedeemTickets(5) failed: %v", err)
	}
	if len(batch) != 5 {
		t.Fatalf("Expected 5 results from batch, got %d", len(batch))
	}
	// Tickets 6, 7, 8, 9 should be normal, ticket 10 should be milestone
	for i := range 4 {
		if batch[i].IsMilestone {
			t.Errorf("Batch item %d should not be milestone", i)
		}
	}
	if !batch[4].IsMilestone {
		t.Errorf("Batch item 4 (10th ticket) should be milestone")
	}
	if batch[4].NumUpgrades < 3 {
		t.Errorf("10th ticket should grant at least 3 upgrades, got %d", batch[4].NumUpgrades)
	}

	// 5. All upgrades capped at 99
	for _, u := range AllUpgradeTypes {
		for p.upgrades.Get(u) < MaxUpgradeLevel {
			p.applyUpgradeLocked(u)
		}
	}
	p.AddTicket(1)
	capRes, capErr := p.RedeemTicket()
	if capErr == nil || capRes.Success {
		t.Fatalf("Expected error when all upgrades capped, got res=%+v", capRes)
	}
	if p.Snapshot().Ticket != 1 {
		t.Errorf("Expected ticket not consumed when capped, got %d", p.Snapshot().Ticket)
	}
}

func TestRollTicketUpgradeCountDistribution(t *testing.T) {
	// Test standard roll distribution over 20,000 rolls
	counts := make(map[int]int)
	const trials = 20000
	for range trials {
		c := RollTicketUpgradeCount(false)
		if c < 0 || c > 5 {
			t.Fatalf("RollTicketUpgradeCount(false) returned out of bounds count %d", c)
		}
		counts[c]++
	}

	// 0 should be the most common outcome, but just barely higher than 1
	pct0 := float64(counts[0]) / float64(trials)
	pct1 := float64(counts[1]) / float64(trials)
	if pct0 < 0.35 || pct0 > 0.42 {
		t.Errorf("Expected 0 upgrades around 38%%, got %.4f", pct0)
	}
	if pct1 < 0.33 || pct1 > 0.39 {
		t.Errorf("Expected 1 upgrade around 36%%, got %.4f", pct1)
	}
	if counts[0] <= counts[2] || counts[0] <= counts[3] {
		t.Errorf("Expected 0 to be far more common than 2 or 3: %+v", counts)
	}

	// 5 should be extremely rare (< 2%)
	pct5 := float64(counts[5]) / float64(trials)
	if pct5 > 0.02 {
		t.Errorf("5 upgrades should be extremely rare, got frequency %.4f", pct5)
	}

	// Test milestone roll over 1,000 rolls
	for range 1000 {
		c := RollTicketUpgradeCount(true)
		if c < 3 || c > 5 {
			t.Fatalf("RollTicketUpgradeCount(true) MUST be >= 3, got %d", c)
		}
	}
}

func TestPlayerRevivalStateAndPersistence(t *testing.T) {
	p := NewPlayer("ReviveHero")
	if p.IsReviving() {
		t.Fatalf("New player should not be reviving")
	}
	if p.ReviveRemaining() != 0 {
		t.Fatalf("New player should have 0 revive remaining")
	}

	// 1. Record player defeat
	p.RecordPlayerDefeat()
	if !p.IsReviving() {
		t.Errorf("Expected IsReviving=true after RecordPlayerDefeat")
	}
	if p.Snapshot().HP != 0 {
		t.Errorf("Expected HP=0 after RecordPlayerDefeat, got %d", p.Snapshot().HP)
	}
	if p.Snapshot().Meta.TotalTimesFallen != 1 {
		t.Errorf("Expected TotalTimesFallen=1, got %d", p.Snapshot().Meta.TotalTimesFallen)
	}
	if p.ReviveRemaining() <= 0 || p.ReviveRemaining() > 60*time.Second {
		t.Errorf("Expected ReviveRemaining ~60s, got %v", p.ReviveRemaining())
	}

	// 2. Set custom remaining time
	p.SetReviveRemaining(25 * time.Second)
	rem := p.ReviveRemaining()
	if rem <= 24*time.Second || rem > 25*time.Second {
		t.Errorf("Expected ReviveRemaining ~25s, got %v", rem)
	}
	snap := p.Snapshot()
	if !snap.IsReviving {
		t.Errorf("Expected snapshot IsReviving=true")
	}
	if snap.ReviveRemaining <= 0 {
		t.Errorf("Expected snapshot ReviveRemaining > 0")
	}

	// 3. SaveData persistence
	sd := p.SaveData()
	if !sd.Stats.IsReviving {
		t.Errorf("Expected SaveData Stats.IsReviving=true")
	}
	if sd.Stats.ReviveRemaining <= 0 {
		t.Errorf("Expected SaveData Stats.ReviveRemaining > 0")
	}

	// 4. Reload from SaveData
	p2 := NewPlayerFromSave(sd)
	if !p2.IsReviving() {
		t.Errorf("Expected reloaded player to be reviving")
	}
	if p2.ReviveRemaining() <= 0 {
		t.Errorf("Expected reloaded player ReviveRemaining > 0, got %v", p2.ReviveRemaining())
	}

	// 5. Complete revival
	p2.SetReviving(false, 0)
	p2.ModifyHP(100)
	if p2.IsReviving() {
		t.Errorf("Expected IsReviving=false after reviving completed")
	}
	if p2.ReviveRemaining() != 0 {
		t.Errorf("Expected ReviveRemaining=0 after reviving completed")
	}

	// 6. Legacy save file backwards-compatibility (HP=0, IsReviving=false)
	legacySD := p.SaveData()
	legacySD.Stats.HP = 0
	legacySD.Stats.IsReviving = false
	legacySD.Stats.ReviveRemaining = 0
	legacyPlayer := NewPlayerFromSave(legacySD)
	if !legacyPlayer.IsReviving() {
		t.Errorf("Legacy save with HP=0 should automatically set IsReviving=true")
	}
	if legacyPlayer.ReviveRemaining() <= 0 {
		t.Errorf("Legacy save should have default ReviveRemaining set, got %v", legacyPlayer.ReviveRemaining())
	}
}

func TestPlayerLogFilterConfig(t *testing.T) {
	p := NewPlayer("FilterHero")

	// 1. Initial defaults
	filters := p.LogFilters()
	if filters.ShowAutosave {
		t.Errorf("Expected ShowAutosave=false by default")
	}
	if !filters.ShowEncounters || !filters.ShowEnemy || !filters.ShowPet || !filters.ShowPlayer || !filters.ShowRewards || !filters.ShowResources || !filters.ShowSystem {
		t.Errorf("Expected all other filter flags to be true by default")
	}

	// 2. Toggle categories
	updated := p.ToggleLogFilter("autosave")
	if !updated.ShowAutosave {
		t.Errorf("Expected ShowAutosave=true after toggle")
	}

	updated = p.ToggleLogFilter("encounters")
	if updated.ShowEncounters {
		t.Errorf("Expected ShowEncounters=false after toggle")
	}

	updated = p.ToggleLogFilter("enemy")
	if updated.ShowEnemy {
		t.Errorf("Expected ShowEnemy=false after toggle")
	}

	updated = p.ToggleLogFilter("pet")
	if updated.ShowPet {
		t.Errorf("Expected ShowPet=false after toggle")
	}

	updated = p.ToggleLogFilter("player")
	if updated.ShowPlayer {
		t.Errorf("Expected ShowPlayer=false after toggle")
	}

	updated = p.ToggleLogFilter("rewards")
	if updated.ShowRewards {
		t.Errorf("Expected ShowRewards=false after toggle")
	}

	updated = p.ToggleLogFilter("resources")
	if updated.ShowResources {
		t.Errorf("Expected ShowResources=false after toggle")
	}

	updated = p.ToggleLogFilter("system")
	if updated.ShowSystem {
		t.Errorf("Expected ShowSystem=false after toggle")
	}

	// 3. Snapshot verification
	snap := p.Snapshot()
	if snap.LogFilters() != updated {
		t.Errorf("Snapshot.LogFilters() mismatch: got %+v, want %+v", snap.LogFilters(), updated)
	}

	// 4. Persistence across SaveData and NewPlayerFromSave
	sd := p.SaveData()
	if sd.Base.LogFilters == nil || *sd.Base.LogFilters != updated {
		t.Errorf("SaveData.Base.LogFilters mismatch: %+v", sd.Base.LogFilters)
	}

	reloaded := NewPlayerFromSave(sd)
	if reloaded.LogFilters() != updated {
		t.Errorf("Reloaded Player.LogFilters mismatch: got %+v, want %+v", reloaded.LogFilters(), updated)
	}

	// 5. Reset via SetLogFilters
	def := DefaultLogFilterConfig()
	reloaded.SetLogFilters(def)
	if reloaded.LogFilters() != def {
		t.Errorf("SetLogFilters failed: got %+v, want %+v", reloaded.LogFilters(), def)
	}

	// 6. Legacy save without LogFilters gets defaults
	legacySD := p.SaveData()
	legacySD.Base.LogFilters = nil
	legacyPlayer := NewPlayerFromSave(legacySD)
	if legacyPlayer.LogFilters() != def {
		t.Errorf("Legacy save without LogFilters should return defaults, got %+v", legacyPlayer.LogFilters())
	}
}

func TestPlayerLogViewerConfig(t *testing.T) {
	p := NewPlayer("LayoutHero")

	// 1. Initial defaults
	cfg := p.LogViewerConfig()
	if len(cfg.Order) != len(AllLogViewerBlocks) {
		t.Fatalf("Expected %d ordered blocks, got %d", len(AllLogViewerBlocks), len(cfg.Order))
	}
	expectedOrder := []string{
		BlockBars,
		BlockLocation,
		BlockLogs,
		BlockCombatStats,
		BlockSorcery,
		BlockSession,
		BlockResources,
		BlockAchievements,
		BlockUpgrades,
		BlockPet,
		BlockAbyssal,
		BlockVisualizer,
	}
	for i, b := range expectedOrder {
		if cfg.Order[i] != b {
			t.Errorf("Block at index %d = %s, want %s", i, cfg.Order[i], b)
		}
	}
	if cfg.LayoutMode != "auto" {
		t.Errorf("Expected default layout mode auto, got %s", cfg.LayoutMode)
	}
	for _, b := range AllLogViewerBlocks {
		if !cfg.Enabled[b] {
			t.Errorf("Expected block %s to be enabled by default", b)
		}
	}

	// 2. Toggle block
	updated := p.ToggleLogViewerBlock(BlockAchievements)
	if updated.Enabled[BlockAchievements] {
		t.Errorf("Expected BlockAchievements to be disabled after toggle")
	}

	// 3. Move block up
	// Default order is [bars, location, logs, achievements, session]
	// Move location up -> [location, bars, logs, achievements, session]
	moved := p.MoveLogViewerBlock(BlockLocation, true)
	if moved.Order[0] != BlockLocation || moved.Order[1] != BlockBars {
		t.Errorf("Expected location at index 0 after move up, got order: %v", moved.Order)
	}

	// Move location up when already at top -> no change
	movedAgain := p.MoveLogViewerBlock(BlockLocation, true)
	if movedAgain.Order[0] != BlockLocation {
		t.Errorf("Moving top block up should be a no-op")
	}

	// Move location down -> back to index 1
	movedDown := p.MoveLogViewerBlock(BlockLocation, false)
	if movedDown.Order[1] != BlockLocation {
		t.Errorf("Expected location at index 1 after move down, got order: %v", movedDown.Order)
	}

	// 4. Cycle layout mode
	mode := p.CycleLogViewerLayoutMode()
	if mode.LayoutMode != "stacked" {
		t.Errorf("Expected layout mode stacked, got %s", mode.LayoutMode)
	}

	// 5. VisibleOrder filtering by prestige unlock
	visLocked := cfg.VisibleOrder(false)
	if len(visLocked) != 11 {
		t.Errorf("Expected 11 visible blocks when prestige is locked, got %d", len(visLocked))
	}
	for _, b := range visLocked {
		if b == BlockAbyssal {
			t.Errorf("Expected BlockAbyssal to be hidden when prestige is locked")
		}
	}
	visUnlocked := cfg.VisibleOrder(true)
	if len(visUnlocked) != 12 {
		t.Errorf("Expected 12 visible blocks when prestige is unlocked, got %d", len(visUnlocked))
	}

	mode2 := p.CycleLogViewerLayoutMode()
	if mode2.LayoutMode != "auto" {
		t.Errorf("Expected layout mode auto after second cycle, got %s", mode2.LayoutMode)
	}

	// 6. FullWidth defaults and toggle
	if !cfg.IsFullWidth(BlockLogs) {
		t.Errorf("Expected BlockLogs to be full width by default")
	}
	if !cfg.IsFullWidth(BlockVisualizer) {
		t.Errorf("Expected BlockVisualizer to be full width by default")
	}
	if cfg.IsFullWidth(BlockBars) {
		t.Errorf("Expected BlockBars to be split (not full width) by default")
	}
	toggledWidth := p.ToggleLogViewerBlockWidth(BlockBars)
	if !toggledWidth.IsFullWidth(BlockBars) {
		t.Errorf("Expected BlockBars to be full width after toggle")
	}
	toggledBack := p.ToggleLogViewerBlockWidth(BlockBars)
	if toggledBack.IsFullWidth(BlockBars) {
		t.Errorf("Expected BlockBars to be split after toggling back")
	}
	// Verify Logs and Visualizer cannot be toggled to split
	toggledVis := p.ToggleLogViewerBlockWidth(BlockVisualizer)
	if !toggledVis.IsFullWidth(BlockVisualizer) {
		t.Errorf("Expected BlockVisualizer to remain permanently full width")
	}
	toggledLogs := p.ToggleLogViewerBlockWidth(BlockLogs)
	if !toggledLogs.IsFullWidth(BlockLogs) {
		t.Errorf("Expected BlockLogs to remain permanently full width")
	}

	// 5. Normalization on missing blocks
	corruptCfg := LogViewerConfig{
		Order:   []string{"bars"},
		Enabled: map[string]bool{"bars": true},
	}
	corruptCfg.Normalize()
	if len(corruptCfg.Order) != len(AllLogViewerBlocks) {
		t.Errorf("Normalize should restore missing blocks, got %d, want %d", len(corruptCfg.Order), len(AllLogViewerBlocks))
	}

	// 6. Persistence across Save and Load
	sd := p.SaveData()
	if sd.Base.LogViewer == nil {
		t.Fatalf("SaveData missing Base.LogViewer")
	}
	reloaded := NewPlayerFromSave(sd)
	reloadedCfg := reloaded.LogViewerConfig()
	if reloadedCfg.Enabled[BlockAchievements] != false {
		t.Errorf("Reloaded config did not preserve disabled BlockAchievements")
	}

	// 7. Prevent disabling all blocks
	for _, b := range AllLogViewerBlocks {
		if p.LogViewerConfig().Enabled[b] {
			p.ToggleLogViewerBlock(b)
		}
	}
	safeCfg := p.LogViewerConfig()
	if !safeCfg.Enabled[BlockLogs] {
		t.Errorf("Expected BlockLogs to remain enabled when all blocks toggled off")
	}
}

func TestPlayerLastSavedMetadata(t *testing.T) {
	p := NewPlayer("SaveTimestampHero")

	// Initially zero
	if !p.LastSaved().IsZero() {
		t.Errorf("Expected initial LastSaved to be zero, got %v", p.LastSaved())
	}
	if !p.Snapshot().Metadata.LastSaved.IsZero() {
		t.Errorf("Expected initial snapshot LastSaved to be zero")
	}

	// Set timestamp
	saveTime := time.Date(2026, 10, 19, 21, 0, 0, 0, time.UTC)
	p.SetLastSaved(saveTime)

	if !p.LastSaved().Equal(saveTime) {
		t.Errorf("LastSaved mismatch: got %v, want %v", p.LastSaved(), saveTime)
	}
	if !p.Snapshot().Metadata.LastSaved.Equal(saveTime) {
		t.Errorf("Snapshot LastSaved mismatch: got %v, want %v", p.Snapshot().Metadata.LastSaved, saveTime)
	}

	// Persists through SaveData and NewPlayerFromSave
	sd := p.SaveData()
	if !sd.Metadata.LastSaved.Equal(saveTime) {
		t.Errorf("SaveData.Metadata.LastSaved mismatch: got %v, want %v", sd.Metadata.LastSaved, saveTime)
	}

	reloaded := NewPlayerFromSave(sd)
	if !reloaded.LastSaved().Equal(saveTime) {
		t.Errorf("Reloaded player LastSaved mismatch: got %v, want %v", reloaded.LastSaved(), saveTime)
	}
}

func TestUpgradeLevelsTotalPurchasedAndCompletion(t *testing.T) {
	// Baseline: 0 upgrades
	u := UpgradeLevels{}
	if u.TotalPurchased() != 0 {
		t.Errorf("Expected 0 total upgrades, got %d", u.TotalPurchased())
	}
	if u.MaxPurchasable() != 1188 {
		t.Errorf("Expected 1188 max purchasable upgrades, got %d", u.MaxPurchasable())
	}
	if u.CompletionPct() != 0.0 {
		t.Errorf("Expected 0.0%% completion, got %f", u.CompletionPct())
	}

	// 1st upgrade bought (MaxHP = 1): should contribute exactly 1 / 1188
	u.MaxHP = 1
	if u.TotalPurchased() != 1 {
		t.Errorf("Expected 1 total upgrade, got %d", u.TotalPurchased())
	}
	expectedPct1 := 1.0 / 1188.0 * 100.0
	if math.Abs(u.CompletionPct()-expectedPct1) > 1e-6 {
		t.Errorf("Expected %f%%, got %f%%", expectedPct1, u.CompletionPct())
	}

	// 99th upgrade bought on MaxHP: MaxHP = 99
	// The 99th upgrade contributes the same 1 level as the 1st
	u.MaxHP = 99
	if u.TotalPurchased() != 99 {
		t.Errorf("Expected 99 total upgrades, got %d", u.TotalPurchased())
	}
	expectedPct99 := 99.0 / 1188.0 * 100.0
	if math.Abs(u.CompletionPct()-expectedPct99) > 1e-6 {
		t.Errorf("Expected %f%%, got %f%%", expectedPct99, u.CompletionPct())
	}

	// Increment other upgrades: each level is weighted equally (1 / 1188)
	u.Hit = 10
	u.Speed = 5
	if u.TotalPurchased() != 99+10+5 {
		t.Errorf("Expected %d total upgrades, got %d", 99+10+5, u.TotalPurchased())
	}

	// Max out all 12 stats to 99
	u = UpgradeLevels{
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
	if u.TotalPurchased() != 1188 {
		t.Errorf("Expected 1188 total upgrades, got %d", u.TotalPurchased())
	}
	if u.CompletionPct() != 100.0 {
		t.Errorf("Expected 100.0%% completion, got %f%%", u.CompletionPct())
	}
}

func TestSnapshotPetAndAchievementCompletionRates(t *testing.T) {
	p := NewPlayer("CompletionHero")
	snap := p.Snapshot()

	// 1. Initial Achievement Completion: 10 achievements at lvl 0 -> 0 / 990 (0.0%)
	totalRanks, maxRanks, achPct := snap.AchievementCompletion()
	if totalRanks != 0 {
		t.Errorf("Expected 0 total ranks initially, got %d", totalRanks)
	}
	expectedMaxRanks := len(AllAchievements) * MaxAchievementLevel
	if maxRanks != expectedMaxRanks {
		t.Errorf("Expected %d max ranks (%d * 99), got %d", expectedMaxRanks, len(AllAchievements), maxRanks)
	}
	if achPct != 0.0 {
		t.Errorf("Expected 0.0%% achievement completion, got %f", achPct)
	}

	// 2. Pet Completion with mock pet templates
	mockPets := []*pet.Pet{
		{ID: "trusty_mouse", Name: "Trusty Mouse", UnlockPercent: 0.0},
		{ID: "friendly_bat", Name: "Friendly Bat", UnlockPercent: 20.0},
		{ID: "rumble_rodent", Name: "Rumble Rodent", UnlockPercent: 40.0},
		{ID: "regal_hawk", Name: "Regal Hawk", UnlockPercent: 60.0},
		{ID: "black_snake", Name: "Black Snake", UnlockPercent: 80.0},
		{ID: "loyal_wolf", Name: "Loyal Wolf", UnlockPercent: 100.0},
	}

	// At 0% Bestiary: trusty_mouse is unlocked -> 1/6 (16.7%)
	unlocked, total, petPct := snap.PetCompletionCount(mockPets, 0.0)
	if unlocked != 1 || total != 6 {
		t.Errorf("Expected 1/6 unlocked pets at 0%% Bestiary, got %d/%d", unlocked, total)
	}
	expectedPetPct := 1.0 / 6.0 * 100.0
	if math.Abs(petPct-expectedPetPct) > 1e-4 {
		t.Errorf("Expected %.2f%% pet completion, got %.2f%%", expectedPetPct, petPct)
	}

	// At 50% Bestiary: trusty_mouse (0%), friendly_bat (20%), rumble_rodent (40%) unlocked -> 3/6 (50.0%)
	unlocked50, total50, petPct50 := snap.PetCompletionCount(mockPets, 50.0)
	if unlocked50 != 3 || total50 != 6 || petPct50 != 50.0 {
		t.Errorf("Expected 3/6 (50.0%%) at 50%% Bestiary, got %d/%d (%.2f%%)", unlocked50, total50, petPct50)
	}

	// At 100% Bestiary: all 6 pets unlocked -> 6/6 (100.0%)
	unlocked100, total100, petPct100 := snap.PetCompletionCount(mockPets, 100.0)
	if unlocked100 != 6 || total100 != 6 || petPct100 != 100.0 {
		t.Errorf("Expected 6/6 (100.0%%) at 100%% Bestiary, got %d/%d (%.2f%%)", unlocked100, total100, petPct100)
	}

	// 3. Total Game Completion equal weighting across 5 activities
	// 0% on all
	if tot := snap.TotalGameCompletionPct(0, 0, 0, 0, 0); tot != 0.0 {
		t.Errorf("Expected 0.0%% total game completion, got %f", tot)
	}
	// 100% on all
	if tot := snap.TotalGameCompletionPct(100, 100, 100, 100, 100); tot != 100.0 {
		t.Errorf("Expected 100.0%% total game completion, got %f", tot)
	}
	// 50% on all
	if tot := snap.TotalGameCompletionPct(50, 50, 50, 50, 50); tot != 50.0 {
		t.Errorf("Expected 50.0%% total game completion, got %f", tot)
	}
	// Mixed: 100% Bestiary, 50% Pets, 50% Sorcery, 0% Achievements, 50% Upgrades -> (100 + 50 + 50 + 0 + 50) / 5 = 50.0%
	if tot := snap.TotalGameCompletionPct(100, 50, 50, 0, 50); tot != 50.0 {
		t.Errorf("Expected 50.0%% total game completion, got %f", tot)
	}

	// 4. CalculateSaveDataCompletion directly from SaveData
	sd := p.SaveData()
	comp := CalculateSaveDataCompletion(sd, 34, mockPets, nil)
	if comp <= 0.0 || comp > 100.0 {
		t.Errorf("Expected valid completion rate from SaveData, got %f", comp)
	}
}

func TestSorceryProgressionAndCompletion(t *testing.T) {
	p := NewPlayer("MageSneed")
	sc := sorcery.NewCache(sorcery.DefaultSpells())
	p.SetSorceryCache(sc)

	// Initially no spells unlocked
	snap := p.Snapshot()
	allSpells := sc.All()
	totLvl, maxLvl, pct := snap.SorceryCompletion(allSpells)
	if totLvl != 0 || maxLvl != 12*99 || pct != 0.0 {
		t.Errorf("Expected 0/%d (0.0%%), got %d/%d (%.2f%%)", 12*99, totLvl, maxLvl, pct)
	}

	// Try to equip locked spell
	ok, _ := p.EquipSorcery("earth_verdant_growth")
	if ok {
		t.Errorf("Should not be able to equip locked spell")
	}

	// Add Earth gems
	p.AddGemsByElement(sorcery.Earth, 200)
	if p.Snapshot().Gems.Earth != 200 {
		t.Errorf("Expected 200 earth gems, got %d", p.Snapshot().Gems.Earth)
	}

	// Unlock Verdant Growth (cost is 25)
	ok, msg := p.UnlockSorcery("earth_verdant_growth")
	if !ok {
		t.Fatalf("Failed to unlock earth_verdant_growth: %s", msg)
	}
	if p.EquippedSorceryID() != "earth_verdant_growth" {
		t.Errorf("Expected auto-equip of earth_verdant_growth, got %s", p.EquippedSorceryID())
	}
	if p.Snapshot().Gems.Earth != 175 {
		t.Errorf("Expected 175 earth gems left, got %d", p.Snapshot().Gems.Earth)
	}

	// Upgrade Verdant Growth (cost at lv 1 is 5)
	ok, msg = p.UpgradeSorcery("earth_verdant_growth")
	if !ok {
		t.Fatalf("Failed to upgrade earth_verdant_growth: %s", msg)
	}
	prog := p.GetSorceryProgress("earth_verdant_growth")
	if prog.Level != 2 {
		t.Errorf("Expected level 2, got %d", prog.Level)
	}

	// Check completion
	snap = p.Snapshot()
	totLvl, maxLvl, pct = snap.SorceryCompletion(allSpells)
	if totLvl != 2 {
		t.Errorf("Expected 2 total spell levels, got %d", totLvl)
	}
	if maxLvl != 12*99 {
		t.Errorf("Expected maxLvl %d, got %d", 12*99, maxLvl)
	}
	expectedPct := float64(2) / float64(12*99) * 100.0
	if math.Abs(pct-expectedPct) > 0.001 {
		t.Errorf("Expected %.4f%% completion, got %.4f%%", expectedPct, pct)
	}

	// Unequip
	ok, _ = p.UnequipSorcery()
	if !ok || p.EquippedSorceryID() != "" {
		t.Errorf("Failed to unequip sorcery")
	}
}

func TestSmeltExchange(t *testing.T) {
	p := NewPlayer("Smelter")

	// 1. SmeltIronToSilver: Invalid amount
	ok, msg := p.SmeltIronToSilver(0)
	if ok || !strings.Contains(msg, "Invalid smelt amount") {
		t.Errorf("Expected failure for 0 amount, got %v: %s", ok, msg)
	}

	// 2. Insufficient Iron
	p.AddIron(50)
	ok, msg = p.SmeltIronToSilver(1)
	if ok || !strings.Contains(msg, "Insufficient Iron") {
		t.Errorf("Expected failure for insufficient iron, got %v: %s", ok, msg)
	}

	// 3. Successful Smelt 2 Silver for 200 Iron
	p.AddIron(200) // Now 250 Iron
	ok, msg = p.SmeltIronToSilver(2)
	if !ok {
		t.Fatalf("Expected successful smelt: %s", msg)
	}
	snap := p.Snapshot()
	if snap.Iron != 50 {
		t.Errorf("Expected 50 Iron remaining, got %d", snap.Iron)
	}
	if snap.Silver != 2 {
		t.Errorf("Expected 2 Silver, got %d", snap.Silver)
	}
	if snap.Meta.IronSpent != 200 {
		t.Errorf("Expected 200 IronSpent meta, got %d", snap.Meta.IronSpent)
	}
	if snap.Meta.SilverGained != 2 {
		t.Errorf("Expected 2 SilverGained meta, got %d", snap.Meta.SilverGained)
	}

	// 4. SmeltMaxIronToSilver when < 100 Iron
	ok, msg = p.SmeltMaxIronToSilver()
	if ok || !strings.Contains(msg, "need at least 100") {
		t.Errorf("Expected failure for max smelt with 50 iron, got %v: %s", ok, msg)
	}

	// 5. SmeltMaxIronToSilver with 550 Iron
	p.AddIron(500) // Now 550 Iron
	ok, msg = p.SmeltMaxIronToSilver()
	if !ok {
		t.Fatalf("Expected successful max smelt: %s", msg)
	}
	snap = p.Snapshot()
	if snap.Iron != 50 {
		t.Errorf("Expected 50 Iron remaining after max smelt, got %d", snap.Iron)
	}
	if snap.Silver != 7 { // 2 + 5
		t.Errorf("Expected 7 Silver total, got %d", snap.Silver)
	}
	if snap.Meta.IronSpent != 700 {
		t.Errorf("Expected 700 IronSpent meta, got %d", snap.Meta.IronSpent)
	}

	// 6. SmeltSilverToGold: Invalid & Insufficient
	ok, msg = p.SmeltSilverToGold(-1)
	if ok || !strings.Contains(msg, "Invalid smelt amount") {
		t.Errorf("Expected failure for negative amount, got %v: %s", ok, msg)
	}
	ok, msg = p.SmeltSilverToGold(1)
	if ok || !strings.Contains(msg, "Insufficient Silver") {
		t.Errorf("Expected failure for insufficient silver (has 7, needs 100), got %v: %s", ok, msg)
	}

	// 7. Successful SmeltSilverToGold
	p.AddSilver(193) // Now 200 Silver
	ok, msg = p.SmeltSilverToGold(1)
	if !ok {
		t.Fatalf("Expected successful silver to gold smelt: %s", msg)
	}
	snap = p.Snapshot()
	if snap.Silver != 100 {
		t.Errorf("Expected 100 Silver remaining, got %d", snap.Silver)
	}
	if snap.Gold != 1 {
		t.Errorf("Expected 1 Gold, got %d", snap.Gold)
	}
	if snap.Meta.SilverSpent != 100 {
		t.Errorf("Expected 100 SilverSpent meta, got %d", snap.Meta.SilverSpent)
	}
	if snap.Meta.GoldGained != 1 {
		t.Errorf("Expected 1 GoldGained meta, got %d", snap.Meta.GoldGained)
	}

	// 8. SmeltMaxSilverToGold
	p.AddSilver(150) // Now 250 Silver
	ok, msg = p.SmeltMaxSilverToGold()
	if !ok {
		t.Fatalf("Expected successful max silver to gold smelt: %s", msg)
	}
	snap = p.Snapshot()
	if snap.Silver != 50 {
		t.Errorf("Expected 50 Silver remaining after max smelt, got %d", snap.Silver)
	}
	if snap.Gold != 3 { // 1 + 2
		t.Errorf("Expected 3 Gold total, got %d", snap.Gold)
	}
}

func TestRecordSpellStats(t *testing.T) {
	p := NewPlayer("Sorcerer")

	// 1. Initial zero values
	snap0 := p.Snapshot()
	if snap0.Meta.TotalSpellsCast != 0 || snap0.Meta.TotalSpellDamageDealt != 0 || snap0.Meta.TotalSpellHealingDone != 0 {
		t.Errorf("Expected initial zero spell meta stats, got: %+v", snap0.Meta)
	}

	// 2. Record spell casts
	p.RecordSpellCast("earth_verdant_growth")
	p.RecordSpellCast("earth_verdant_growth")
	p.RecordSpellCast("fire_flame_dart")

	// 3. Record healing and damage
	p.RecordSpellHealing("earth_verdant_growth", 50)
	p.RecordSpellHealing("earth_verdant_growth", 30)
	p.RecordSpellDamage("fire_flame_dart", 120)
	p.RecordSpellDamage("fire_flame_dart", 80)

	snap1 := p.Snapshot()
	if snap1.Meta.TotalSpellsCast != 3 {
		t.Errorf("Expected 3 TotalSpellsCast, got %d", snap1.Meta.TotalSpellsCast)
	}
	if snap1.Meta.TotalSpellDamageDealt != 200 {
		t.Errorf("Expected 200 TotalSpellDamageDealt, got %d", snap1.Meta.TotalSpellDamageDealt)
	}
	if snap1.Meta.TotalSpellHealingDone != 80 {
		t.Errorf("Expected 80 TotalSpellHealingDone, got %d", snap1.Meta.TotalSpellHealingDone)
	}

	vgStats := snap1.Meta.SpellStats["earth_verdant_growth"]
	if vgStats.Casts != 2 || vgStats.HealingDone != 80 || vgStats.DamageDealt != 0 {
		t.Errorf("Unexpected Verdant Growth stats: %+v", vgStats)
	}

	fdStats := snap1.Meta.SpellStats["fire_flame_dart"]
	if fdStats.Casts != 1 || fdStats.DamageDealt != 200 || fdStats.HealingDone != 0 {
		t.Errorf("Unexpected Flame Dart stats: %+v", fdStats)
	}

	// 4. Persistence across SaveData and NewPlayerFromSave
	sd := p.SaveData()
	p2 := NewPlayerFromSave(sd)
	snap2 := p2.Snapshot()

	if snap2.Meta.TotalSpellsCast != 3 || snap2.Meta.TotalSpellDamageDealt != 200 || snap2.Meta.TotalSpellHealingDone != 80 {
		t.Errorf("Restored player mismatch on meta totals: %+v", snap2.Meta)
	}
	if snap2.Meta.SpellStats["earth_verdant_growth"].HealingDone != 80 {
		t.Errorf("Restored player missing Verdant Growth healing: %+v", snap2.Meta.SpellStats["earth_verdant_growth"])
	}
}

func TestPrestigeUnlockAndUpgrades(t *testing.T) {
	p := NewPlayer("Hero")

	// Initially prestige should be locked
	if p.HasPrestigeUnlocked() {
		t.Fatalf("Prestige should not be unlocked for a new player")
	}

	// Max only the first 9 base upgrades to 99: prestige should still be locked until XPBonus and SpellDamage also reach 99
	p.upgrades = UpgradeLevels{
		MaxHP:      99,
		Hit:        99,
		HitChance:  99,
		Speed:      99,
		CritChance: 99,
		CritDamage: 99,
		AutoHealer: 99,
		Lifesteal:  99,
		DoubleHit:  99,
	}
	if p.HasPrestigeUnlocked() {
		t.Fatalf("Prestige should remain locked when XPBonus, SpellPower and SpellVamp are not at 99")
	}

	// Max all 12 base upgrades to 99
	p.upgrades.XPBonus = 99
	p.upgrades.SpellPower = 99
	p.upgrades.SpellDamage = 99
	p.upgrades.SpellVamp = 99

	if !p.HasPrestigeUnlocked() {
		t.Fatalf("Prestige should be unlocked when all 12 base upgrades reach 99")
	}

	// Night crystals
	p.AddNightCrystals(100000)
	if p.NightCrystals() != 100000 {
		t.Errorf("Expected 100000 night crystals, got %d", p.NightCrystals())
	}
	if p.meta.NightCrystalsGained != 100000 {
		t.Errorf("Expected 100000 crystals gained in meta stats, got %d", p.meta.NightCrystalsGained)
	}

	// Buy prestige upgrade: Max HP
	cost := CalculatePrestigeUpgradeCost(0)
	ok, msg := p.BuyPrestigeUpgrade(PrestigeMaxHP)
	if !ok {
		t.Fatalf("Failed to buy PrestigeMaxHP: %s", msg)
	}
	if p.NightCrystals() != 100000-cost {
		t.Errorf("Expected %d crystals left, got %d", 100000-cost, p.NightCrystals())
	}
	if p.prestige.Get(PrestigeMaxHP) != 1 {
		t.Errorf("Expected PrestigeMaxHP level 1, got %d", p.prestige.Get(PrestigeMaxHP))
	}
	if p.meta.NightCrystalsSpent != cost {
		t.Errorf("Expected %d crystals spent in meta stats, got %d", cost, p.meta.NightCrystalsSpent)
	}

	// Buy prestige upgrade: AutoHealer (% heal only, interval intact)
	initialInterval := p.base.BaseInterval
	initialRegen := p.stats.RegenRate
	ok, msg = p.BuyPrestigeUpgrade(PrestigeAutoHealer)
	if !ok {
		t.Fatalf("Failed to buy PrestigeAutoHealer: %s", msg)
	}
	if p.base.BaseInterval != initialInterval {
		t.Errorf("Prestige AutoHealer should not alter base interval, expected %v, got %v", initialInterval, p.base.BaseInterval)
	}
	if p.stats.RegenRate <= initialRegen {
		t.Errorf("Prestige AutoHealer should increase regen rate, expected > %.4f, got %.4f", initialRegen, p.stats.RegenRate)
	}

	// Verify persistence
	sd := p.SaveData()
	restored := NewPlayerFromSave(sd)
	if !restored.HasPrestigeUnlocked() {
		t.Errorf("Restored player should have prestige unlocked")
	}
	if restored.prestige.Get(PrestigeMaxHP) != 1 || restored.prestige.Get(PrestigeAutoHealer) != 1 {
		t.Errorf("Restored player prestige stats mismatch: %+v", restored.prestige)
	}
}

func TestPrestigeSmelterExchange(t *testing.T) {
	p := NewPlayer("SmelterHero")

	// Try before prestige unlock
	p.resources.Iron = 100_000
	crystals, msg := p.SmeltAllToNightCrystals()
	if crystals != 0 || p.resources.Iron != 100_000 {
		t.Fatalf("Should not smelt before prestige unlock: %s", msg)
	}

	// Max all 11 base upgrades
	p.upgrades = UpgradeLevels{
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
	if !p.HasPrestigeUnlocked() {
		t.Fatalf("Prestige should be unlocked")
	}

	// 50,000 Iron = 1 crystal, 10,000 Silver = 1 crystal, 50 Gold = 1 crystal
	p.resources.Iron = 100_000  // 2 crystals
	p.resources.Silver = 30_000 // 3 crystals
	p.resources.Gold = 100      // 2 crystals
	// Total = 7 crystals

	crystals, msg = p.SmeltAllToNightCrystals()
	if crystals != 7 {
		t.Errorf("Expected 7 crystals, got %d (msg: %s)", crystals, msg)
	}
	if p.NightCrystals() != 7 {
		t.Errorf("Expected 7 night crystals on player, got %d", p.NightCrystals())
	}
	if p.resources.Iron != 0 || p.resources.Silver != 0 || p.resources.Gold != 0 {
		t.Errorf("Smelter should drain all converted ores, got Iron: %d, Silver: %d, Gold: %d",
			p.resources.Iron, p.resources.Silver, p.resources.Gold)
	}
}

func TestSmeltHalfResources(t *testing.T) {
	p := NewPlayer("HalfSmelter")

	// 1. Normal Smelter: 50% Iron -> Silver (100:1)
	p.resources.Iron = 150
	if ok, _ := p.SmeltHalfIronToSilver(); ok {
		t.Errorf("Expected SmeltHalfIronToSilver to fail with < 200 Iron")
	}
	p.resources.Iron = 500 // 50% = 250 Iron -> 2 Silver, 250 Iron left
	ok, msg := p.SmeltHalfIronToSilver()
	if !ok || p.resources.Iron != 250 || p.resources.Silver != 2 {
		t.Errorf("SmeltHalfIronToSilver failed: ok=%v, Iron=%d, Silver=%d, msg=%s", ok, p.resources.Iron, p.resources.Silver, msg)
	}

	// 2. Normal Smelter: 50% Silver -> Gold (100:1)
	if ok, _ := p.SmeltHalfSilverToGold(); ok {
		t.Errorf("Expected SmeltHalfSilverToGold to fail with < 200 Silver")
	}
	p.resources.Silver = 600 // 50% = 300 Silver -> 3 Gold, 300 Silver left
	ok, msg = p.SmeltHalfSilverToGold()
	if !ok || p.resources.Silver != 300 || p.resources.Gold != 3 {
		t.Errorf("SmeltHalfSilverToGold failed: ok=%v, Silver=%d, Gold=%d, msg=%s", ok, p.resources.Silver, p.resources.Gold, msg)
	}

	// 3. Abyssal Smelter: 50% Iron / Silver / Gold -> Night Crystals
	p.upgrades = UpgradeLevels{
		MaxHP: 99, Hit: 99, HitChance: 99, Speed: 99, CritChance: 99, CritDamage: 99,
		AutoHealer: 99, Lifesteal: 99, DoubleHit: 99, XPBonus: 99, SpellPower: 99, SpellDamage: 99, SpellVamp: 99,
	}
	p.resources.Iron = 300_000  // 50% = 150,000 -> 3 Night Crystals (50k:1), 150,000 Iron left
	p.resources.Silver = 40_000 // 50% = 20,000 -> 2 Night Crystals (10k:1), 20,000 Silver left
	p.resources.Gold = 250      // 50% = 125 -> 2 Night Crystals (50:1), 125 Gold left

	if c, m := p.SmeltHalfIronToNightCrystals(); c != 3 || p.resources.Iron != 150_000 {
		t.Errorf("SmeltHalfIronToNightCrystals failed: c=%d, Iron=%d, msg=%s", c, p.resources.Iron, m)
	}
	if c, m := p.SmeltHalfSilverToNightCrystals(); c != 2 || p.resources.Silver != 20_000 {
		t.Errorf("SmeltHalfSilverToNightCrystals failed: c=%d, Silver=%d, msg=%s", c, p.resources.Silver, m)
	}
	if c, m := p.SmeltHalfGoldToNightCrystals(); c != 2 || p.resources.Gold != 125 {
		t.Errorf("SmeltHalfGoldToNightCrystals failed: c=%d, Gold=%d, msg=%s", c, p.resources.Gold, m)
	}
	if p.NightCrystals() != 7 {
		t.Errorf("Expected 7 total Night Crystals from 3 half-smelts, got %d", p.NightCrystals())
	}

	// 4. Pet Abyssal Smelter: 50% Companion Crystals -> Night Crystals (5,000:1)
	p.equippedPet = "trusty_mouse"
	p.pets = map[string]pet.Progress{
		"trusty_mouse": {
			Level: 99,
			Upgrades: pet.Upgrades{
				Attack: 99, HitChance: 99, CritChance: 99, CritDamage: 99, Speed: 99, DoubleHit: 99, HeroBuff: 99,
			},
		},
	}
	p.resources.CompanionCrystal = 20_000 // 50% = 10,000 -> 2 Night Crystals, 10,000 CompanionCrystal left
	if c, m := p.SmeltHalfCompanionCrystalsToNightCrystals(); c != 2 || p.resources.CompanionCrystal != 10_000 {
		t.Errorf("SmeltHalfCompanionCrystalsToNightCrystals failed: c=%d, CompanionCrystal=%d, msg=%s", c, p.resources.CompanionCrystal, m)
	}
}

func TestPrestigeSorceryTranscendence(t *testing.T) {
	p := NewPlayer("Mage")
	sc := sorcery.NewCache(sorcery.DefaultSpells())
	p.SetSorceryCache(sc)
	p.upgrades = UpgradeLevels{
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

	// Unlock fire flame dart and set level to 99
	spellID := "fire_flame_dart"
	p.spells[spellID] = sorcery.Progress{
		Unlocked: true,
		Level:    99,
	}
	p.resources.Gems.Fire = 1000

	ok, msg := p.UpgradePrestigeSorcery(spellID)
	if !ok {
		t.Fatalf("Expected successful transcendence: %s", msg)
	}
	if p.spells[spellID].Level != 100 {
		t.Errorf("Expected level 100, got %d", p.spells[spellID].Level)
	}

	// Wind spells can also be transcended in prestige
	windSpellID := "wind_zephyr_flurry"
	p.spells[windSpellID] = sorcery.Progress{
		Unlocked: true,
		Level:    99,
	}
	p.resources.Gems.Wind = 1000
	okWind, msgWind := p.UpgradePrestigeSorcery(windSpellID)
	if !okWind {
		t.Fatalf("Expected wind spell transcendence: %s", msgWind)
	}
	if p.spells[windSpellID].Level != 100 {
		t.Errorf("Expected level 100 for wind spell, got %d", p.spells[windSpellID].Level)
	}
	if p.resources.Gems.Wind != 500 {
		t.Errorf("Expected 500 Wind gems remaining, got %d", p.resources.Gems.Wind)
	}
}

func TestPrestigeTicketRoll(t *testing.T) {
	p := NewPlayer("LuckyHero")
	p.upgrades = UpgradeLevels{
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

	// 0 tickets
	p.resources.Ticket = 0
	res := p.RollPrestigeTicket()
	if res.Success || res.Message != "No lucky tickets available to roll!" {
		t.Errorf("Expected rejection with 0 tickets: %+v", res)
	}

	// Add 50 tickets and test rolling
	p.resources.Ticket = 50
	successCount := 0
	for i := 0; i < 50; i++ {
		r := p.RollPrestigeTicket()
		if r.Success {
			successCount++
		}
	}
	if p.resources.Ticket != 0 {
		t.Errorf("Expected 0 tickets left, got %d", p.resources.Ticket)
	}
	if p.meta.PrestigeTicketsRolled != 50 {
		t.Errorf("Expected 50 prestige tickets rolled, got %d", p.meta.PrestigeTicketsRolled)
	}
	// With 50 rolls at 10%, successCount should generally be between 0 and 20
	t.Logf("Prestige tickets: 50 rolls yielded %d successes (expected ~5)", successCount)

	// Test RollAllPrestigeTickets
	p.resources.Ticket = 30
	summary := p.RollAllPrestigeTickets()
	if summary.NumUpgrades < 0 {
		t.Errorf("Expected non-negative upgrades, got %d", summary.NumUpgrades)
	}
	if p.resources.Ticket != 0 {
		t.Errorf("Expected 0 tickets left after roll-all, got %d", p.resources.Ticket)
	}
	if p.meta.PrestigeTicketsRolled != 80 {
		t.Errorf("Expected 80 total prestige tickets rolled, got %d", p.meta.PrestigeTicketsRolled)
	}
}

func TestCreateMaxedTestHero(t *testing.T) {
	hero := CreateMaxedTestHero("MasterSneed")
	snap := hero.Snapshot()

	if !snap.HasPrestigeUnlocked() {
		t.Errorf("Test Hero must have prestige unlocked")
	}
	if snap.Upgrades.TotalPurchased() != 12*99 {
		t.Errorf("Expected 1188 base upgrades, got %d", snap.Upgrades.TotalPurchased())
	}
	if snap.NightCrystal != 500 {
		t.Errorf("Expected 500 night crystals, got %d", snap.NightCrystal)
	}
	if snap.Level != 99 {
		t.Errorf("Expected level 99, got %d", snap.Level)
	}
	if snap.MaxHP < 18000 {
		t.Errorf("Expected robust HP on test hero: eff=%d", snap.MaxHP)
	}
	if snap.AchievementBonuses.AttackPct < 0.90 || snap.AchievementBonuses.HPPct < 0.90 {
		t.Errorf("Expected maxed achievement buffs on test hero, got AttackPct=%.2f, HPPct=%.2f",
			snap.AchievementBonuses.AttackPct, snap.AchievementBonuses.HPPct)
	}
	// Verify base 100% completion remains exactly 100% and Chuck does not distort it
	comp := snap.Upgrades.CompletionPct()
	if comp < 99.9 {
		t.Errorf("Expected ~100 completion percentage, got %.2f%%", comp)
	}

	// Verify test hero has equipped maxed pet for testing abyssal features
	if snap.EquippedPet != "trusty_mouse" {
		t.Errorf("Expected trusty_mouse equipped on test hero, got %s", snap.EquippedPet)
	}
	if !snap.IsEquippedPetMaxed() {
		t.Errorf("Expected equipped pet to be maxed for testing abyssal pet features")
	}
	if snap.CompanionCrystal < 50000 {
		t.Errorf("Expected >= 50000 companion crystals on test hero, got %d", snap.CompanionCrystal)
	}
}

func TestAbysmStreakAndDefeatReset(t *testing.T) {
	p := NewPlayer("AbysmCrawler")

	p.RecordAbysmWin()
	p.RecordAbysmWin()
	p.RecordAbysmWin()

	if p.AbysmStreak() != 3 {
		t.Errorf("Expected streak 3, got %d", p.AbysmStreak())
	}
	if p.meta.AbysmBestStreak != 3 {
		t.Errorf("Expected best streak 3, got %d", p.meta.AbysmBestStreak)
	}
	if p.meta.AbysmTotalDefeats != 3 {
		t.Errorf("Expected total defeats 3, got %d", p.meta.AbysmTotalDefeats)
	}

	// Player defeat should reset streak to 0
	p.RecordPlayerDefeat()
	if p.AbysmStreak() != 0 {
		t.Errorf("Expected streak to reset to 0 upon player defeat, got %d", p.AbysmStreak())
	}
	if p.meta.AbysmBestStreak != 3 {
		t.Errorf("Best streak should remain 3, got %d", p.meta.AbysmBestStreak)
	}
	if p.meta.AbysmTotalDefeats != 3 {
		t.Errorf("Total defeats should remain 3, got %d", p.meta.AbysmTotalDefeats)
	}
}

func TestXPAndSpellDamageUpgradesAndPrestigeScaling(t *testing.T) {
	p := NewPlayer("ArcaneScholar")
	sc := sorcery.NewCache(sorcery.DefaultSpells())
	p.SetSorceryCache(sc)

	// Give resources to max all upgrades
	p.AddIron(100_000_000)
	p.AddSilver(100_000_000)
	p.AddGold(100_000_000)
	p.AddTicket(100_000)
	p.AddGemsByElement(sorcery.Fire, 1000)
	p.UnlockSorcery("fire_flame_dart")

	baseSpellSnap := p.Snapshot().Sorcery
	if baseSpellSnap == nil || baseSpellSnap.Damage <= 0 || baseSpellSnap.DoT <= 0 {
		t.Fatalf("Expected equipped fire_flame_dart with positive Damage and DoT, got %+v", baseSpellSnap)
	}
	baseDmg := baseSpellSnap.Damage
	baseDoT := baseSpellSnap.DoT

	// Max the first 9 upgrades to 99; Prestige must remain locked
	firstNine := []UpgradeType{
		UpgradeMaxHP, UpgradeHit, UpgradeHitChance, UpgradeSpeed,
		UpgradeCritChance, UpgradeCritDamage, UpgradeAutoHealer, UpgradeLifesteal, UpgradeDoubleHit,
	}
	for _, u := range firstNine {
		for p.Snapshot().Upgrades.Get(u) < MaxUpgradeLevel {
			if ok, msg := p.BuyUpgrade(u); !ok {
				t.Fatalf("Failed to buy %s: %s", u.Name(), msg)
			}
		}
	}
	if p.HasPrestigeUnlocked() {
		t.Fatalf("Prestige must not unlock before XPBonus and SpellDamage reach 99")
	}

	// Buy UpgradeXPBonus to 99 -> should reach 100% (1.0)
	for i := 1; i <= MaxUpgradeLevel; i++ {
		if ok, msg := p.BuyUpgrade(UpgradeXPBonus); !ok {
			t.Fatalf("Failed to buy UpgradeXPBonus at lvl %d: %s", i, msg)
		}
	}
	if p.Snapshot().XPBonus != 1.0 {
		t.Errorf("Expected XPBonus to be 1.0 (100%%) at Level 99, got %.4f", p.Snapshot().XPBonus)
	}
	if p.HasPrestigeUnlocked() {
		t.Fatalf("Prestige must not unlock when SpellDamage is still < 99")
	}

	// Buy UpgradeSpellDamage to 99 -> should reach 100% (1.0) and unlock Prestige
	for i := 1; i <= MaxUpgradeLevel; i++ {
		if ok, msg := p.BuyUpgrade(UpgradeSpellDamage); !ok {
			t.Fatalf("Failed to buy UpgradeSpellDamage at lvl %d: %s", i, msg)
		}
	}
	snapMax := p.Snapshot()
	if snapMax.SpellDamage != 1.0 {
		t.Errorf("Expected SpellDamage to be 1.0 (100%%) at Level 99, got %.4f", snapMax.SpellDamage)
	}
	if p.HasPrestigeUnlocked() {
		t.Fatalf("Prestige must not unlock when SpellVamp is still < 99")
	}

	// Buy UpgradeSpellVamp to 99 -> should reach 20% (0.20) and unlock Prestige
	for i := 1; i <= MaxUpgradeLevel; i++ {
		if ok, msg := p.BuyUpgrade(UpgradeSpellVamp); !ok {
			t.Fatalf("Failed to buy UpgradeSpellVamp at lvl %d: %s", i, msg)
		}
	}
	snapMax = p.Snapshot()
	if math.Abs(snapMax.SpellVamp-0.20) > 1e-4 {
		t.Errorf("Expected SpellVamp to be 0.20 (20%%) at Level 99, got %.4f", snapMax.SpellVamp)
	}
	if !snapMax.HasPrestigeUnlocked() {
		t.Fatalf("Expected Prestige to unlock once all 12 upgrades (including XP Scaling, Spell Power & Spell Vamp) reach 99")
	}

	// Verify spell damage doubled at +100% SpellDamage
	if snapMax.Sorcery.Damage != baseDmg*2 {
		t.Errorf("Expected Spell Damage at +100%% to double strike damage from %d to %d, got %d", baseDmg, baseDmg*2, snapMax.Sorcery.Damage)
	}
	if snapMax.Sorcery.DoT != baseDoT*2 {
		t.Errorf("Expected Spell Damage at +100%% to double DoT damage from %d to %d, got %d", baseDoT, baseDoT*2, snapMax.Sorcery.DoT)
	}

	// Buy Abyssal Prestige "forever" upgrades for XP Scaling, Spell Power and Spell Vamp
	p.AddNightCrystals(1_500_000)
	for range 5 {
		if ok, msg := p.BuyPrestigeUpgrade(PrestigeXPBonus); !ok {
			t.Fatalf("Failed to buy PrestigeXPBonus: %s", msg)
		}
		if ok, msg := p.BuyPrestigeUpgrade(PrestigeSpellDamage); !ok {
			t.Fatalf("Failed to buy PrestigeSpellDamage: %s", msg)
		}
		if ok, msg := p.BuyPrestigeUpgrade(PrestigeSpellVamp); !ok {
			t.Fatalf("Failed to buy PrestigeSpellVamp: %s", msg)
		}
	}

	snapPrestige := p.Snapshot()
	if snapPrestige.Prestige.Get(PrestigeXPBonus) != 5 {
		t.Errorf("Expected PrestigeXPBonus level 5, got %d", snapPrestige.Prestige.Get(PrestigeXPBonus))
	}
	if snapPrestige.Prestige.Get(PrestigeSpellDamage) != 5 {
		t.Errorf("Expected PrestigeSpellDamage level 5, got %d", snapPrestige.Prestige.Get(PrestigeSpellDamage))
	}
	if snapPrestige.Prestige.Get(PrestigeSpellVamp) != 5 {
		t.Errorf("Expected PrestigeSpellVamp level 5, got %d", snapPrestige.Prestige.Get(PrestigeSpellVamp))
	}
	if math.Abs(snapPrestige.XPBonus-1.05) > 1e-6 {
		t.Errorf("Expected XPBonus 1.05 (+105%%) after 5 prestige levels, got %.4f", snapPrestige.XPBonus)
	}
	if math.Abs(snapPrestige.SpellDamage-1.05) > 1e-6 {
		t.Errorf("Expected SpellDamage 1.05 (+105%%) after 5 prestige levels, got %.4f", snapPrestige.SpellDamage)
	}

	eff := CalculateEffectiveStats(snapPrestige)
	if math.Abs(eff.UpgradeXPPct-1.05) > 1e-6 || math.Abs(eff.TotalXPMultiplier-(1.0+1.05+eff.ZoneBonusPct+eff.XPAchievementPct)) > 1e-6 {
		t.Errorf("EffectiveStats XP multiplier mismatch: UpgradeXPPct=%.4f, TotalXPMultiplier=%.4f", eff.UpgradeXPPct, eff.TotalXPMultiplier)
	}
	if math.Abs(eff.SpellDamage-1.05) > 1e-6 {
		t.Errorf("EffectiveStats SpellDamage mismatch: got %.4f", eff.SpellDamage)
	}
}

func TestSpellPowerHealingAndArchmageAchievement(t *testing.T) {
	p := NewPlayer("ArchmageHero")
	sc := sorcery.NewCache(sorcery.DefaultSpells())
	p.SetSorceryCache(sc)

	// Equip burst healing spell: Ocean Embrace (base heal 16)
	p.AddGemsByElement(sorcery.Water, 500)
	p.UnlockSorcery("water_ocean_embrace")
	p.EquipSorcery("water_ocean_embrace")

	snap0 := p.Snapshot()
	if snap0.Sorcery == nil {
		t.Fatalf("Expected Sorcery to be non-nil after equipping Ocean Embrace")
	}
	baseHeal := snap0.Sorcery.Heal
	if baseHeal != 16 {
		t.Fatalf("Expected base heal 16, got %d", baseHeal)
	}

	// Upgrade Spell Power to 50 (+50% Spell Power)
	p.upgrades.SpellPower = 50
	p.stats.SpellPower = 0.50
	snap50 := p.Snapshot()
	if snap50.SpellPower != 0.50 {
		t.Errorf("Expected SpellPower to be 0.50 (+50%%), got %.2f", snap50.SpellPower)
	}

	// Spell Power should scale burst healing: 16 * 1.5 = 24
	expectedHeal50 := int64(math.Round(float64(baseHeal) * 1.5))
	if snap50.Sorcery.Heal != expectedHeal50 {
		t.Errorf("Expected burst heal to scale with Spell Power to %d, got %d", expectedHeal50, snap50.Sorcery.Heal)
	}

	// Equip HoT healing spell: Verdant Growth (base heal 2 per tick)
	p.AddGemsByElement(sorcery.Earth, 500)
	p.UnlockSorcery("earth_verdant_growth")
	p.EquipSorcery("earth_verdant_growth")
	snapHoT := p.Snapshot()
	if snapHoT.Sorcery == nil {
		t.Fatalf("Expected Sorcery to be non-nil after equipping Verdant Growth")
	}
	// Base heal 2 * 1.5 = 3
	if snapHoT.Sorcery.Heal != 3 {
		t.Errorf("Expected HoT heal to scale with Spell Power to 3, got %d", snapHoT.Sorcery.Heal)
	}

	// Test Archmage Achievement: Grand Archmage tracks TotalSpellDamageDealt + TotalSpellHealingDone
	p.RecordSpellDamage("test", 10_000)
	p.RecordSpellHealing("test", 15_000)
	snapAch := p.Snapshot()
	if snapAch.Meta.TotalSpellDamageDealt != 10_000 {
		t.Errorf("Expected 10,000 spell damage dealt, got %d", snapAch.Meta.TotalSpellDamageDealt)
	}
	if snapAch.Meta.TotalSpellHealingDone != 15_000 {
		t.Errorf("Expected 15,000 spell healing done, got %d", snapAch.Meta.TotalSpellHealingDone)
	}

	// Grand Archmage should be leveled up and provide SpellPowerPct
	statuses, bonuses := EvaluateAchievements(snapAch.Meta, snapAch)
	var archmageStatus *AchievementStatus
	for i := range statuses {
		if statuses[i].ID == AchievementArchmage {
			archmageStatus = &statuses[i]
			break
		}
	}
	if archmageStatus == nil {
		t.Fatalf("Expected AchievementArchmage in achievement statuses")
	}
	if archmageStatus.CurrentLevel <= 0 {
		t.Errorf("Expected Archmage achievement to have leveled up with 25,000 combined damage+heal, got level %d", archmageStatus.CurrentLevel)
	}
	if bonuses.SpellPowerPct <= 0 {
		t.Errorf("Expected Archmage achievement to grant SpellPowerPct > 0, got %f", bonuses.SpellPowerPct)
	}
}

func TestSpellVampScalingAndPrestige(t *testing.T) {
	p := NewPlayer("VampHero")

	// Baseline Spell Vamp = 0
	if p.Snapshot().SpellVamp != 0.0 {
		t.Errorf("Expected initial SpellVamp to be 0.0, got %f", p.Snapshot().SpellVamp)
	}

	// Upgrade Spell Vamp by 10 levels (+2%)
	p.resources.Iron = 10_000_000
	p.resources.Silver = 10_000_000
	p.resources.Gold = 10_000_000
	p.resources.Ticket = 1_000
	for i := 1; i <= 10; i++ {
		ok, msg := p.BuyUpgrade(UpgradeSpellVamp)
		if !ok {
			t.Fatalf("Failed to buy UpgradeSpellVamp at lvl %d: %s", i, msg)
		}
	}
	snap10 := p.Snapshot()
	if math.Abs(snap10.SpellVamp-0.0202) > 1e-4 {
		t.Errorf("Expected SpellVamp to be ~0.02 (2%%) at level 10, got %f", snap10.SpellVamp)
	}

	// Upgrade to 99: capped at 20% (0.20)
	for i := 11; i <= MaxUpgradeLevel; i++ {
		ok, msg := p.BuyUpgrade(UpgradeSpellVamp)
		if !ok {
			t.Fatalf("Failed to buy UpgradeSpellVamp at lvl %d: %s", i, msg)
		}
	}
	snap99 := p.Snapshot()
	if math.Abs(snap99.SpellVamp-0.20) > 1e-4 {
		t.Errorf("Expected SpellVamp to be 0.20 (20%%) at level 99, got %f", snap99.SpellVamp)
	}

	// Max out all other 11 base upgrades to 99 to unlock prestige
	p.upgrades.MaxHP = 99
	p.upgrades.Hit = 99
	p.upgrades.HitChance = 99
	p.upgrades.Speed = 99
	p.upgrades.CritChance = 99
	p.upgrades.CritDamage = 99
	p.upgrades.AutoHealer = 99
	p.upgrades.Lifesteal = 99
	p.upgrades.DoubleHit = 99
	p.upgrades.XPBonus = 99
	p.upgrades.SpellPower = 99

	if !p.HasPrestigeUnlocked() {
		t.Fatalf("Expected Prestige to be unlocked with all 12 upgrades at 99")
	}

	// Buy Prestige Spell Vamp: 10 levels (+1% -> total 21%)
	p.AddNightCrystals(1_000_000)
	for i := 1; i <= 10; i++ {
		ok, msg := p.BuyPrestigeUpgrade(PrestigeSpellVamp)
		if !ok {
			t.Fatalf("Failed to buy PrestigeSpellVamp at lvl %d: %s", i, msg)
		}
	}
	snapPres := p.Snapshot()
	if snapPres.Prestige.Get(PrestigeSpellVamp) != 10 {
		t.Errorf("Expected PrestigeSpellVamp level 10, got %d", snapPres.Prestige.Get(PrestigeSpellVamp))
	}
	expectedVamp := 0.20 + 10*0.001 // 0.21
	if math.Abs(snapPres.SpellVamp-expectedVamp) > 1e-4 {
		t.Errorf("Expected SpellVamp to be %.4f with prestige, got %.4f", expectedVamp, snapPres.SpellVamp)
	}
}

func TestCompanionCrystalEconomy(t *testing.T) {
	p := NewPlayer("CrystalHero")
	if p.CompanionCrystals() != 0 {
		t.Fatalf("Expected 0 companion crystals initially, got %d", p.CompanionCrystals())
	}

	p.AddCompanionCrystals(500)
	if p.CompanionCrystals() != 500 {
		t.Errorf("Expected 500 companion crystals, got %d", p.CompanionCrystals())
	}
	if p.meta.CompanionCrystalsGained != 500 {
		t.Errorf("Expected 500 companion crystals gained in meta stats, got %d", p.meta.CompanionCrystalsGained)
	}
	if p.session.CompanionCrystalsGained != 500 {
		t.Errorf("Expected 500 companion crystals gained in session stats, got %d", p.session.CompanionCrystalsGained)
	}

	ok := p.SpendCompanionCrystals(200)
	if !ok || p.CompanionCrystals() != 300 {
		t.Errorf("Expected 300 companion crystals remaining after spending 200, got %d", p.CompanionCrystals())
	}
	if p.meta.CompanionCrystalsSpent != 200 {
		t.Errorf("Expected 200 companion crystals spent in meta stats, got %d", p.meta.CompanionCrystalsSpent)
	}

	fail := p.SpendCompanionCrystals(1000)
	if fail {
		t.Errorf("Expected SpendCompanionCrystals to fail when balance insufficient")
	}
}

func TestPetUpgradesProgressionAndBuffScaling(t *testing.T) {
	testPet := &pet.Pet{
		ID:             "test_pup",
		Name:           "Test Pup",
		BaseHit:        10,
		HitPerLevel:    2,
		Chance:         0.70,
		CritChance:     0.05,
		CritDamage:     0.20,
		DoubleHit:      0.05,
		Interval:       5 * time.Second,
		BuffHit:        5,
		BuffChance:     0.05,
		BuffCritChance: 0.05,
	}
	petCache := pet.NewCache([]*pet.Pet{testPet})

	p := NewPlayer("PetTrainer")
	p.SetPetCache(petCache)
	p.EquipPet("test_pup", 0.0)

	// Buy Attack upgrade
	p.AddCompanionCrystals(1000)
	ok, msg := p.BuyPetUpgrade(pet.UpgradeAttack)
	if !ok {
		t.Fatalf("Failed to buy pet attack upgrade: %s", msg)
	}

	snap := p.Snapshot()
	if snap.Pet.Hit != 12 { // BaseHit 10 + 2 from 1 level of Attack
		t.Errorf("Expected pet hit to be 12, got %d", snap.Pet.Hit)
	}

	// Buy Hero Buff upgrade up to Level 99
	for i := 0; i < 99; i++ {
		p.AddCompanionCrystals(5000)
		ok, msg := p.BuyPetUpgrade(pet.UpgradeHeroBuff)
		if !ok {
			t.Fatalf("Failed to buy pet HeroBuff at lvl %d: %s", i, msg)
		}
	}

	snap99 := p.Snapshot()
	if snap99.Pet.Upgrades.HeroBuff != 99 {
		t.Errorf("Expected HeroBuff level 99, got %d", snap99.Pet.Upgrades.HeroBuff)
	}
	// At Lv 99 HeroBuff, buff is amplified by +100% (2x)
	if snap99.Pet.BuffHit != 10 { // 5 * 2 = 10
		t.Errorf("Expected pet BuffHit to be 10 at 100%% buff amplification, got %d", snap99.Pet.BuffHit)
	}
	if math.Abs(snap99.Pet.BuffChance-0.10) > 1e-4 { // 0.05 * 2 = 0.10
		t.Errorf("Expected pet BuffChance to be 0.10, got %f", snap99.Pet.BuffChance)
	}
}

func TestTrustyMouseHPBuffAndScaling(t *testing.T) {
	mouse := &pet.Pet{
		ID:            "trusty_mouse",
		Name:          "Trusty Mouse",
		UnlockPercent: 0.0,
		BaseHit:       3,
		HitPerLevel:   1,
		Interval:      12 * time.Second,
		BuffHPPct:     0.03, // 3% HP base buff
	}
	petCache := pet.NewCache([]*pet.Pet{mouse})

	p := NewPlayer("MouseMaster")
	p.SetPetCache(petCache)
	p.EquipPet("trusty_mouse", 0.0)

	snap := p.Snapshot()
	// Base HP 100 + 3% = 103 MaxHP
	if snap.MaxHP != 103 {
		t.Errorf("Expected MaxHP to be 103 with Trusty Mouse 3%% buff, got %d", snap.MaxHP)
	}

	// Upgrade HeroBuff to 99 (+100% amplification -> 6% HP buff)
	for i := 0; i < 99; i++ {
		p.AddCompanionCrystals(10000)
		ok, msg := p.BuyPetUpgrade(pet.UpgradeHeroBuff)
		if !ok {
			t.Fatalf("Failed to buy HeroBuff at lvl %d: %s", i, msg)
		}
	}

	snapMax := p.Snapshot()
	if math.Abs(snapMax.Pet.BuffHPPct-0.06) > 1e-4 {
		t.Errorf("Expected Trusty Mouse BuffHPPct to be 0.06 at 100%% amplification, got %f", snapMax.Pet.BuffHPPct)
	}
	if snapMax.MaxHP != 106 {
		t.Errorf("Expected MaxHP to be 106 with Trusty Mouse 6%% buff, got %d", snapMax.MaxHP)
	}
}

func TestPetAbyssalMasteriesAndSmelting(t *testing.T) {
	testPet := &pet.Pet{
		ID:            "abyssal_hound",
		Name:          "Abyssal Hound",
		UnlockPercent: 0.0,
		BaseHit:       50,
		Interval:      4 * time.Second,
	}
	petCache := pet.NewCache([]*pet.Pet{testPet})

	p := NewPlayer("AbyssalPetMaster")
	p.SetPetCache(petCache)
	p.EquipPet("abyssal_hound", 0.0)

	// Try buying abyssal upgrade before pet is maxed -> must fail
	ok, _ := p.BuyPetPrestigeUpgrade(pet.PrestigeAttack)
	if ok {
		t.Fatalf("Expected BuyPetPrestigeUpgrade to fail on unmaxed pet")
	}

	// Max out all 7 upgrades
	p.AddCompanionCrystals(1000000)
	for _, u := range pet.AllPetUpgradeTypes {
		for lvl := 0; lvl < 99; lvl++ {
			ok, msg := p.BuyPetUpgrade(u)
			if !ok {
				t.Fatalf("Failed to buy %s at lvl %d: %s", u.Name(), lvl, msg)
			}
		}
	}

	if !p.IsEquippedPetMaxed() {
		t.Fatalf("Expected IsEquippedPetMaxed to be true after maxing all 7 stats")
	}

	// Buy Abyssal Pet Attack upgrade using Night Crystals
	p.AddNightCrystals(100000)
	ok, msg := p.BuyPetPrestigeUpgrade(pet.PrestigeAttack)
	if !ok {
		t.Fatalf("Failed to buy PrestigeAttack: %s", msg)
	}
	snap := p.Snapshot()
	if snap.Pet.Prestige.Get(pet.PrestigeAttack) != 1 {
		t.Errorf("Expected PrestigeAttack level 1, got %d", snap.Pet.Prestige.Get(pet.PrestigeAttack))
	}

	// Smelt Companion Crystals into Night Crystals (5000:1)
	p.SpendCompanionCrystals(p.CompanionCrystals()) // drain remaining crystals
	p.AddCompanionCrystals(12000)
	crystals, smeltMsg := p.SmeltAllCompanionCrystalsToNightCrystals()
	if crystals != 2 {
		t.Errorf("Expected 2 Night Crystals from 12000 Companion Crystals (5000:1), got %d (%s)", crystals, smeltMsg)
	}
	if p.CompanionCrystals() != 0 {
		t.Errorf("Expected Companion Crystals to be drained to 0, got %d", p.CompanionCrystals())
	}
}

func TestPetCasinoTicketRolls(t *testing.T) {
	testPet := &pet.Pet{
		ID:            "casino_pup",
		Name:          "Casino Pup",
		UnlockPercent: 0.0,
		BaseHit:       10,
		Interval:      5 * time.Second,
	}
	petCache := pet.NewCache([]*pet.Pet{testPet})

	p := NewPlayer("HighRoller")
	p.SetPetCache(petCache)
	p.EquipPet("casino_pup", 0.0)

	p.AddTicket(10)
	// Roll 1 ticket
	res, err := p.RedeemPetTicket()
	if err != nil {
		t.Fatalf("Failed to roll pet ticket: %v", err)
	}
	if !res.Success {
		t.Errorf("Expected roll success, got message: %s", res.Message)
	}
	if p.resources.Ticket != 9 {
		t.Errorf("Expected 9 tickets remaining, got %d", p.resources.Ticket)
	}

	// Roll 5 tickets
	results, err := p.RedeemPetTickets(5)
	if err != nil {
		t.Fatalf("Failed to roll 5 pet tickets: %v", err)
	}
	if len(results) != 5 {
		t.Errorf("Expected 5 roll results, got %d", len(results))
	}
	if p.resources.Ticket != 4 {
		t.Errorf("Expected 4 tickets remaining, got %d", p.resources.Ticket)
	}
}

func TestBeastmasterAchievement(t *testing.T) {
	testPet := &pet.Pet{
		ID:            "beast_companion",
		Name:          "Beast Companion",
		UnlockPercent: 0.0,
		BaseHit:       50,
		Interval:      5 * time.Second,
	}
	petCache := pet.NewCache([]*pet.Pet{testPet})

	p := NewPlayer("BeastHero")
	p.SetPetCache(petCache)
	p.EquipPet("beast_companion", 0.0)

	// Spend Companion Crystals
	p.AddCompanionCrystals(100000)
	for i := 0; i < 50; i++ {
		p.BuyPetUpgrade(pet.UpgradeAttack)
	}

	snap := p.Snapshot()
	statuses, bonuses := EvaluateAchievements(snap.Meta, snap)
	var beastStatus *AchievementStatus
	for i := range statuses {
		if statuses[i].ID == AchievementBeastmaster {
			beastStatus = &statuses[i]
			break
		}
	}

	if beastStatus == nil {
		t.Fatalf("Beastmaster achievement not found in evaluated statuses")
	}
	if beastStatus.CurrentLevel <= 0 {
		t.Errorf("Expected Beastmaster level > 0 after spending crystals, got %d", beastStatus.CurrentLevel)
	}
	if bonuses.PetDamagePct <= 0 {
		t.Errorf("Expected PetDamagePct bonus > 0, got %f", bonuses.PetDamagePct)
	}
	// Verify pet hit damage scaled with PetDamagePct
	if snap.Pet.Hit <= 50 {
		t.Errorf("Expected pet hit to be boosted above base 50, got %d", snap.Pet.Hit)
	}
}

func TestPlayerColorWaveToggle(t *testing.T) {
	p := NewPlayer("WaveHero")
	if !p.IsColorWaveEnabled() || !p.Snapshot().IsColorWaveEnabled() {
		t.Errorf("Expected ColorWave to be enabled by default")
	}

	if enabled := p.ToggleColorWave(); enabled {
		t.Errorf("Expected first ToggleColorWave to return false, got true")
	}
	if p.IsColorWaveEnabled() || p.Snapshot().IsColorWaveEnabled() {
		t.Errorf("Expected ColorWave to be disabled after toggle")
	}

	// Verify persistence through SaveData -> NewPlayerFromSave
	saveData := p.SaveData()
	if !saveData.Base.DisableColorWave {
		t.Errorf("Expected SaveData.Base.DisableColorWave to be true")
	}
	p2 := NewPlayerFromSave(saveData)
	if p2.IsColorWaveEnabled() {
		t.Errorf("Expected restored player to preserve disabled ColorWave setting")
	}

	if enabled := p2.ToggleColorWave(); !enabled {
		t.Errorf("Expected second ToggleColorWave to return true, got false")
	}
}


