// Package combat implements the real-time asynchronous combat simulation,
// action pipelines, attack roll mechanics, critical strikes, and encounter lifecycle loops.
package combat

import (
	"context"
	"fmt"
	"math"
	"math/rand/v2"
	"strings"
	"time"

	"sneeder/pkg/enemy"
	"sneeder/pkg/player"
	"sneeder/pkg/zone"
)

// EventType identifies the classification of an outcome generated during combat ticks.
type EventType int

const (
	EventHit EventType = iota
	EventMiss
	EventDefeat
	EventVictory
	EventZoneLevelUp
	EventPetLevelUp
	EventResource
)

// ResourceContext holds the breakdown of XP and currencies awarded from a victory.
type ResourceContext struct {
	XP     float64
	Iron   int64
	Silver int64
	Gold   int64
	Ticket int64
}

// CombatEvent encapsulates the outcome and context of an action round or combat conclusion.
type CombatEvent struct {
	Type         EventType
	Message      string
	HitData      *HitContext
	ResourceData *ResourceContext
}

// Session coordinates a 1-on-1 battle between a Player and an Enemy instance.
type Session struct {
	Player *player.Player
	Enemy  *enemy.Instance

	PlayerPipeline []ActionHandler
	EnemyPipeline  []ActionHandler

	// Event channel for decoupling UI/Console logging from combat ticks
	Events chan CombatEvent
}

// NewSession constructs an initialized combat session with action handling pipelines.
func NewSession(p *player.Player, e *enemy.Instance, events chan CombatEvent) *Session {
	return &Session{
		Player: p,
		Enemy:  e,
		Events: events,
		PlayerPipeline: []ActionHandler{
			BasicAttackHandler(0.2),
			LifestealHandler(),
		},
		EnemyPipeline: []ActionHandler{
			BasicAttackHandler(0.2),
			LifestealHandler(),
		},
	}
}

// RunBackground starts combat processing on a background goroutine
func (s *Session) RunBackground(ctx context.Context) {
	go func() {
		defer close(s.Events)

		// 1. Initial snapshots to initialize tickers safely
		pSnap := s.Player.Snapshot()
		eSnap := s.Enemy.Snapshot()

		playerTicker := time.NewTicker(pSnap.Interval)
		enemyTicker := time.NewTicker(eSnap.Interval)
		defer playerTicker.Stop()
		defer enemyTicker.Stop()

		var petTicker *time.Ticker
		var petTickerChan <-chan time.Time
		var curPetInterval time.Duration
		if pSnap.Pet != nil && pSnap.Pet.Interval > 0 {
			curPetInterval = pSnap.Pet.Interval
			petTicker = time.NewTicker(curPetInterval)
			petTickerChan = petTicker.C
			defer petTicker.Stop()
		}

		for {
			// Check if pet was equipped/changed dynamically
			pSnap = s.Player.Snapshot()
			if pSnap.Pet != nil && pSnap.Pet.Interval > 0 {
				if petTicker == nil {
					curPetInterval = pSnap.Pet.Interval
					petTicker = time.NewTicker(curPetInterval)
					petTickerChan = petTicker.C
					defer petTicker.Stop()
				} else if pSnap.Pet.Interval != curPetInterval {
					curPetInterval = pSnap.Pet.Interval
					petTicker.Reset(curPetInterval)
				}
			} else if petTicker != nil {
				petTicker.Stop()
				petTicker = nil
				petTickerChan = nil
				curPetInterval = 0
			}

			select {
			case <-ctx.Done():
				// Combat canceled externally (e.g. player fled, app shutdown)
				return

			case <-playerTicker.C:
				pSnap = s.Player.Snapshot()
				eSnap = s.Enemy.Snapshot()
				if s.executePlayerAttack(ctx, pSnap, eSnap, false) {
					return
				}

			case <-enemyTicker.C:
				pSnap = s.Player.Snapshot()
				eSnap = s.Enemy.Snapshot()
				if s.executeEnemyAttack(ctx, pSnap, eSnap, false) {
					return
				}

			case <-petTickerChan:
				pSnap = s.Player.Snapshot()
				eSnap = s.Enemy.Snapshot()
				// Pets do not attack during periods where the player is down
				if pSnap.HP <= 0 || pSnap.Pet == nil {
					continue
				}
				if s.executePetAttack(ctx, pSnap, eSnap, false) {
					return
				}
			}
		}
	}()
}

func (s *Session) handleEnemyDefeat(ctx context.Context, pSnap player.Snapshot, eSnap enemy.Snapshot) bool {
	s.Player.RecordEnemyDefeat(eSnap.ID)
	pSnap = s.Player.Snapshot()

	curZone := s.Player.CurrentZone()
	zoneBonus := s.Player.ZoneBonus(curZone)
	xpMultiplier := 1.0 + zoneBonus + pSnap.AchievementBonuses.XPBonusPct

	ironMultiplier := 1.0 + zoneBonus + pSnap.AchievementBonuses.IronBonusPct
	silverMultiplier := 1.0 + zoneBonus + pSnap.AchievementBonuses.SilverBonusPct
	goldMultiplier := 1.0 + zoneBonus + pSnap.AchievementBonuses.GoldBonusPct

	// Base XP goes to current zone mastery
	zoneLeveledUp, _, newZoneLvl := s.Player.AddZoneXP(curZone, eSnap.XP)

	// Equipped pet companion gains XP alongside the player
	petLeveledUp, petName, newPetLvl := s.Player.AddEquippedPetXP(eSnap.XP)

	// Player receives buffed XP & resource drops
	playerXP := eSnap.XP * xpMultiplier
	s.Player.AddXP(playerXP)

	var ironGained, silverGained, goldGained int64
	if eSnap.Iron > 0 {
		iron := max(eSnap.Iron, int64(math.Round(float64(eSnap.Iron)*ironMultiplier)))
		s.Player.AddIron(iron)
		ironGained = iron
	}
	if eSnap.Silver > 0 {
		silver := max(eSnap.Silver, int64(math.Round(float64(eSnap.Silver)*silverMultiplier)))
		s.Player.AddSilver(silver)
		silverGained = silver
	}
	if eSnap.Gold > 0 {
		gold := max(eSnap.Gold, int64(math.Round(float64(eSnap.Gold)*goldMultiplier)))
		s.Player.AddGold(gold)
		goldGained = gold
	}
	if eSnap.Ticket > 0 {
		s.Player.AddTicket(eSnap.Ticket)
	}

	if petLeveledUp {
		petLvlMsg := fmt.Sprintf("PET LEVEL UP: %s reached Level %d!", petName, newPetLvl)
		select {
		case <-ctx.Done():
			return true
		case s.Events <- CombatEvent{Type: EventPetLevelUp, Message: petLvlMsg}:
		}
	}

	if zoneLeveledUp {
		zInfo, ok := zone.GetZoneInfo(curZone)
		zoneName := curZone.String()
		if ok {
			zoneName = zInfo.Name
		}
		newBonusPct := player.ZoneBonusPercent(newZoneLvl) * 100.0
		lvlMsg := fmt.Sprintf("ZONE LEVEL UP: %s reached Level %d (+%.1f%% XP & Resources)!", zoneName, newZoneLvl, newBonusPct)
		select {
		case <-ctx.Done():
			return true
		case s.Events <- CombatEvent{Type: EventZoneLevelUp, Message: lvlMsg}:
		}
	}

	select {
	case <-ctx.Done():
	case s.Events <- CombatEvent{Type: EventVictory, Message: eSnap.Name + " Defeated!"}:
	}

	var dropParts []string
	if playerXP > 0 {
		dropParts = append(dropParts, fmt.Sprintf("+%.0f XP", playerXP))
	}
	if ironGained > 0 {
		dropParts = append(dropParts, fmt.Sprintf("⛏️ %d Iron", ironGained))
	}
	if silverGained > 0 {
		dropParts = append(dropParts, fmt.Sprintf("🪙 %d Silver", silverGained))
	}
	if goldGained > 0 {
		dropParts = append(dropParts, fmt.Sprintf("👑 %d Gold", goldGained))
	}
	if eSnap.Ticket > 0 {
		dropParts = append(dropParts, fmt.Sprintf("🎟️ %d Ticket", eSnap.Ticket))
	}

	if len(dropParts) > 0 {
		lootMsg := "Loot: " + strings.Join(dropParts, "  ")
		select {
		case <-ctx.Done():
			return true
		case s.Events <- CombatEvent{
			Type:    EventResource,
			Message: lootMsg,
			ResourceData: &ResourceContext{
				XP:     playerXP,
				Iron:   ironGained,
				Silver: silverGained,
				Gold:   goldGained,
				Ticket: eSnap.Ticket,
			},
		}:
		}
	}

	if eSnap.Ticket > 0 {
		ticketMsg := fmt.Sprintf("🎟️ %s dropped %d Ticket!", eSnap.Name, eSnap.Ticket)
		select {
		case <-ctx.Done():
		case s.Events <- CombatEvent{Type: EventVictory, Message: ticketMsg}:
		}
	}
	return true
}

func (s *Session) executePlayerAttack(ctx context.Context, pSnap player.Snapshot, eSnap enemy.Snapshot, isDouble bool) bool {
	hitCtx := &HitContext{
		AttackerName: pSnap.Name,
		TargetName:   eSnap.Name,
		BaseHit:      pSnap.Hit,
		Chance:       pSnap.Chance,
		CritChance:   pSnap.CritChance,
		CritDamage:   pSnap.CritDamage,
		LifestealPct: pSnap.Lifesteal,
		DoubleHit:    pSnap.DoubleHit,
		IsDoubleHit:  isDouble,
	}

	for _, handler := range s.PlayerPipeline {
		handler(hitCtx)
	}

	if !hitCtx.IsMiss {
		hitCtx.TargetHP = s.Enemy.ModifyHP(-hitCtx.DamageDealt)
		if hitCtx.Lifesteal > 0 {
			s.Player.ModifyHP(hitCtx.Lifesteal)
		}
	}

	if !s.sendEvent(ctx, hitCtx) {
		return true
	}

	if s.Enemy.HP() <= 0 {
		return s.handleEnemyDefeat(ctx, pSnap, eSnap)
	}

	// Double hit triggers only on a successful landed hit (primary attack) while enemy is still alive
	if !isDouble && !hitCtx.IsMiss && pSnap.DoubleHit > 0 && rand.Float64() < pSnap.DoubleHit {
		return s.executePlayerAttack(ctx, pSnap, eSnap, true)
	}

	return false
}

func (s *Session) executePetAttack(ctx context.Context, pSnap player.Snapshot, eSnap enemy.Snapshot, isDouble bool) bool {
	if pSnap.Pet == nil {
		return false
	}
	petSnap := pSnap.Pet

	hitCtx := &HitContext{
		AttackerName: petSnap.Name,
		TargetName:   eSnap.Name,
		BaseHit:      petSnap.Hit,
		Chance:       petSnap.Chance,
		CritChance:   petSnap.CritChance,
		CritDamage:   petSnap.CritDamage,
		DoubleHit:    petSnap.DoubleHit,
		IsDoubleHit:  isDouble,
		IsPet:        true,
	}

	for _, handler := range s.PlayerPipeline {
		handler(hitCtx)
	}

	if !hitCtx.IsMiss {
		hitCtx.TargetHP = s.Enemy.ModifyHP(-hitCtx.DamageDealt)
	}

	if !s.sendEvent(ctx, hitCtx) {
		return true
	}

	if s.Enemy.HP() <= 0 {
		return s.handleEnemyDefeat(ctx, pSnap, eSnap)
	}

	// Double hit for pet
	if !isDouble && !hitCtx.IsMiss && petSnap.DoubleHit > 0 && rand.Float64() < petSnap.DoubleHit {
		return s.executePetAttack(ctx, pSnap, eSnap, true)
	}

	return false
}

func (s *Session) executeEnemyAttack(ctx context.Context, pSnap player.Snapshot, eSnap enemy.Snapshot, isDouble bool) bool {
	hitCtx := &HitContext{
		AttackerName: eSnap.Name,
		TargetName:   pSnap.Name,
		BaseHit:      eSnap.Hit,
		Chance:       eSnap.Chance,
		CritChance:   eSnap.CritChance,
		CritDamage:   eSnap.CritDamage,
		LifestealPct: eSnap.Lifesteal,
		DoubleHit:    eSnap.DoubleHit,
		IsDoubleHit:  isDouble,
		IsEnemy:      true,
	}

	for _, handler := range s.EnemyPipeline {
		handler(hitCtx)
	}

	var defeated bool
	if !hitCtx.IsMiss {
		newPlayerHP := s.Player.ModifyHP(-hitCtx.DamageDealt)
		hitCtx.TargetHP = newPlayerHP
		if hitCtx.Lifesteal > 0 {
			s.Enemy.ModifyHP(hitCtx.Lifesteal)
		}
		if newPlayerHP <= 0 {
			defeated = true
		}
	}

	if !s.sendEvent(ctx, hitCtx) {
		return true
	}

	if defeated {
		s.Player.RecordPlayerDefeat()
		select {
		case <-ctx.Done():
		case s.Events <- CombatEvent{Type: EventDefeat, Message: pSnap.Name + " was defeated!"}:
		}
		return true
	}

	// Double hit triggers only on a successful landed hit (primary attack) while player is still alive
	if !isDouble && !hitCtx.IsMiss && eSnap.DoubleHit > 0 && rand.Float64() < eSnap.DoubleHit {
		return s.executeEnemyAttack(ctx, pSnap, eSnap, true)
	}

	return false
}

func (s *Session) sendEvent(ctx context.Context, hitCtx *HitContext) bool {
	var evt CombatEvent
	if hitCtx.IsMiss {
		evt = CombatEvent{Type: EventMiss, Message: hitCtx.AttackerName + " missed!", HitData: hitCtx}
	} else {
		evt = CombatEvent{Type: EventHit, HitData: hitCtx}
	}

	select {
	case <-ctx.Done():
		return false
	case s.Events <- evt:
		return true
	}
}
