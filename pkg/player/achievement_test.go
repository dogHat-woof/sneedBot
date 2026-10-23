package player_test

import (
	"math"
	"testing"

	"sneeder/pkg/player"
	"sneeder/pkg/zone"
)

func TestAllAchievementsRegistered(t *testing.T) {
	if len(player.AllAchievements) != 9 {
		t.Fatalf("Expected 9 achievements, got %d", len(player.AllAchievements))
	}

	for _, ach := range player.AllAchievements {
		if ach.MaxLevel != player.MaxAchievementLevel {
			t.Errorf("Achievement %s has MaxLevel %d, expected %d", ach.Name, ach.MaxLevel, player.MaxAchievementLevel)
		}
		if ach.Name == "" || ach.Description == "" || ach.BuffDesc == "" {
			t.Errorf("Achievement %s has missing metadata", ach.ID)
		}

		// Verify monotonic increase of requirements
		prevReq := 0.0
		prevGap := 0.0
		for lvl := 1; lvl <= player.MaxAchievementLevel; lvl++ {
			req := ach.ReqFunc(lvl)
			if req <= prevReq && lvl > 1 {
				t.Errorf("Achievement %s requirement at lvl %d (%.1f) <= lvl %d (%.1f)", ach.Name, lvl, req, lvl-1, prevReq)
			}
			gap := req - prevReq
			if lvl > 2 && gap < prevGap {
				// Requirements should take increasing amounts per interval
				t.Errorf("Achievement %s requirement gap at lvl %d (%.1f) < gap at lvl %d (%.1f)", ach.Name, lvl, gap, lvl-1, prevGap)
			}
			prevGap = gap
			prevReq = req
		}
	}
}

func TestEvaluateAchievementsMilestones(t *testing.T) {
	p := player.NewPlayer("AchieveHero")

	// Baseline: 0 meta stats -> all achievements level 0
	snap0 := p.Snapshot()
	statuses, bonuses := player.EvaluateAchievements(snap0.Meta, snap0)
	for _, s := range statuses {
		if s.CurrentLevel != 0 {
			t.Errorf("Expected achievement %s to be lvl 0 initially, got %d", s.Name, s.CurrentLevel)
		}
	}
	if bonuses.AttackPct != 0 || bonuses.HPPct != 0 || bonuses.CritChance != 0 || bonuses.DropBonusPct != 0 || bonuses.DoubleHit != 0 || bonuses.XPBonusPct != 0 {
		t.Errorf("Expected 0 bonuses at baseline, got %+v", bonuses)
	}

	// 1. Defeat 50 foes -> Foe Slayer level progression
	for range 50 {
		p.RecordEnemyDefeat("goblin_scout")
	}
	snap1 := p.Snapshot()
	statuses1, bonuses1 := player.EvaluateAchievements(snap1.Meta, snap1)

	var slayerStatus player.AchievementStatus
	for _, s := range statuses1 {
		if s.ID == player.AchievementSlayer {
			slayerStatus = s
			break
		}
	}
	if slayerStatus.CurrentLevel < 2 {
		t.Errorf("Expected Foe Slayer level >= 2 with 50 kills, got %d", slayerStatus.CurrentLevel)
	}
	if bonuses1.AttackPct != float64(slayerStatus.CurrentLevel)*0.01 {
		t.Errorf("Expected +1.0%% attack per slayer level, got %f vs %d levels", bonuses1.AttackPct, slayerStatus.CurrentLevel)
	}

	// Snapshot.Hit should reflect AttackPct bonus
	basePlusPet := int64(15) // default base hit
	expectedHit := int64(math.Round(float64(basePlusPet) * (1.0 + bonuses1.AttackPct)))
	if snap1.Hit != expectedHit {
		t.Errorf("Expected snapshot Hit to be %d, got %d", expectedHit, snap1.Hit)
	}

	// 2. Add XP -> Titan's Vigor level progression
	p.AddXP(500)
	snap2 := p.Snapshot()
	_, bonuses2 := player.EvaluateAchievements(snap2.Meta, snap2)
	if bonuses2.HPPct <= 0 {
		t.Errorf("Expected Titan's Vigor HPPct > 0 after 500 XP")
	}
	if snap2.MaxHP <= 100 {
		t.Errorf("Expected MaxHP to be boosted by Titan's Vigor, got %d", snap2.MaxHP)
	}

	// 2b. Iron Gained -> Iron Prospector
	p.AddIron(500)
	snap2b := p.Snapshot()
	_, bonuses2b := player.EvaluateAchievements(snap2b.Meta, snap2b)
	if bonuses2b.IronBonusPct <= 0 {
		t.Errorf("Expected Iron Prospector IronBonusPct > 0 after 500 Iron")
	}

	// 2c. Silver Gained -> Silver Merchant
	p.AddSilver(200)
	snap2c := p.Snapshot()
	_, bonuses2c := player.EvaluateAchievements(snap2c.Meta, snap2c)
	if bonuses2c.SilverBonusPct <= 0 {
		t.Errorf("Expected Silver Merchant SilverBonusPct > 0 after 200 Silver")
	}

	// 3. Gold Gained -> Midas Touch
	p.AddGold(100)
	snap3 := p.Snapshot()
	_, bonuses3 := player.EvaluateAchievements(snap3.Meta, snap3)
	if bonuses3.GoldBonusPct <= 0 || bonuses3.DropBonusPct <= 0 {
		t.Errorf("Expected Midas Touch GoldBonusPct > 0 after 100 Gold")
	}

	// 4. Tickets Redeemed -> High Roller
	p.AddTicket(10)
	if _, err := p.RedeemTickets(5); err != nil {
		t.Fatalf("unexpected error redeeming tickets: %v", err)
	}
	snap4 := p.Snapshot()
	_, bonuses4 := player.EvaluateAchievements(snap4.Meta, snap4)
	if bonuses4.DoubleHit <= 0 {
		t.Errorf("Expected High Roller DoubleHit > 0 after redeeming 5 tickets")
	}

	// 5. Unique Bestiary species -> Bestiary Scholar
	p.RecordEnemyDefeat("piglet")
	p.RecordEnemyDefeat("goblin_chief")
	snap5 := p.Snapshot()
	_, bonuses5 := player.EvaluateAchievements(snap5.Meta, snap5)
	if bonuses5.XPBonusPct != 0.015 { // 3 unique species * 0.5% = 1.5%
		t.Errorf("Expected 3 species = 1.5%% XP bonus, got %f", bonuses5.XPBonusPct)
	}

	// 6. Total Damage Dealt -> Grand Devastator (Crit Damage)
	p.RecordDamageDealt(5000)
	snap6 := p.Snapshot()
	_, bonuses6 := player.EvaluateAchievements(snap6.Meta, snap6)
	if bonuses6.CritDamage <= 0 {
		t.Errorf("Expected Grand Devastator CritDamage > 0 after dealing 5000 damage")
	}
	if snap6.CritDamage <= 0.20 {
		t.Errorf("Expected CritDamage to be boosted above base 0.20, got %f", snap6.CritDamage)
	}
}

func TestAchievementProgressPctCumulative(t *testing.T) {
	p := player.NewPlayer("ScholarTester")
	// Defeat 5 unique species
	p.RecordEnemyDefeat("piglet")
	p.RecordEnemyDefeat("bird")
	p.RecordEnemyDefeat("snake")
	p.RecordEnemyDefeat("hedgehog")
	p.RecordEnemyDefeat("fox")

	snap := p.Snapshot()
	statuses, _ := player.EvaluateAchievements(snap.Meta, snap)

	var scholarStatus player.AchievementStatus
	for _, st := range statuses {
		if st.ID == player.AchievementScholar {
			scholarStatus = st
			break
		}
	}

	if scholarStatus.CurrentLevel != 5 {
		t.Errorf("Expected Bestiary Scholar level 5, got %d", scholarStatus.CurrentLevel)
	}
	if scholarStatus.NextLevelReq != 6 {
		t.Errorf("Expected Bestiary Scholar nextReq 6, got %f", scholarStatus.NextLevelReq)
	}
	expectedPct := 5.0 / 6.0
	if math.Abs(scholarStatus.ProgressPct-expectedPct) > 0.001 {
		t.Errorf("Expected ProgressPct ~%.3f (5/6), got %.3f", expectedPct, scholarStatus.ProgressPct)
	}
}

func TestCalculateEffectiveStatsBreakdown(t *testing.T) {
	p := player.NewPlayer("Champion")
	p.SetZone(zone.ProsperingGrounds)
	p.AddXP(300)
	p.AddIron(500)
	p.BuyUpgrade(player.UpgradeMaxHP)
	p.BuyUpgrade(player.UpgradeHit)
	p.BuyUpgrade(player.UpgradeHitChance)
	p.BuyUpgrade(player.UpgradeSpeed)
	p.BuyUpgrade(player.UpgradeCritChance)
	p.BuyUpgrade(player.UpgradeCritDamage)
	p.BuyUpgrade(player.UpgradeDoubleHit)
	p.BuyUpgrade(player.UpgradeLifesteal)

	for range 20 {
		p.RecordEnemyDefeat("goblin_scout")
	}

	snap := p.Snapshot()
	eff := player.CalculateEffectiveStats(snap)

	if eff.Hit != snap.Hit {
		t.Errorf("Effective Hit %d != snap Hit %d", eff.Hit, snap.Hit)
	}
	if eff.MaxHP != snap.MaxHP {
		t.Errorf("Effective MaxHP %d != snap MaxHP %d", eff.MaxHP, snap.MaxHP)
	}
	if eff.CritChance != snap.CritChance {
		t.Errorf("Effective CritChance %f != snap CritChance %f", eff.CritChance, snap.CritChance)
	}
	if eff.UpgradeHit != 2 {
		t.Errorf("Expected UpgradeHit 2, got %d", eff.UpgradeHit)
	}
	if eff.UpgradeMaxHP != 15 {
		t.Errorf("Expected UpgradeMaxHP 15, got %d", eff.UpgradeMaxHP)
	}
	if eff.TotalDropMultiplier < 1.0 {
		t.Errorf("Expected TotalDropMultiplier >= 1.0, got %f", eff.TotalDropMultiplier)
	}
	if eff.TotalXPMultiplier < 1.0 {
		t.Errorf("Expected TotalXPMultiplier >= 1.0, got %f", eff.TotalXPMultiplier)
	}
}

func TestGrandDevastatorAchievementScaling(t *testing.T) {
	var devastator *player.Achievement
	for _, ach := range player.AllAchievements {
		if ach.ID == player.AchievementDevastator {
			devastator = &ach
			break
		}
	}
	if devastator == nil {
		t.Fatalf("AchievementDevastator not found in AllAchievements")
	}

	if devastator.MaxLevel != player.MaxAchievementLevel {
		t.Errorf("Expected MaxLevel %d, got %d", player.MaxAchievementLevel, devastator.MaxLevel)
	}

	// Verify Level 0 bonus is 0%
	if devastator.BonusFunc(0) != 0.0 {
		t.Errorf("Expected Level 0 bonus to be 0.0, got %f", devastator.BonusFunc(0))
	}

	// Verify Level 99 bonus is exactly 2.0 (200% crit damage)
	bonus99 := devastator.BonusFunc(player.MaxAchievementLevel)
	if math.Abs(bonus99-2.0) > 1e-6 {
		t.Errorf("Expected Level 99 bonus to be 2.0 (200%% crit damage), got %f", bonus99)
	}

	// Verify monotonic progression
	prevReq := 0.0
	for lvl := 1; lvl <= player.MaxAchievementLevel; lvl++ {
		req := devastator.ReqFunc(lvl)
		if req <= prevReq {
			t.Errorf("Level %d req (%f) <= Level %d req (%f)", lvl, req, lvl-1, prevReq)
		}
		prevReq = req

		bonus := devastator.BonusFunc(lvl)
		if bonus > 2.0 {
			t.Errorf("Level %d bonus %f exceeds max 200%% (2.0)", lvl, bonus)
		}
	}
}
