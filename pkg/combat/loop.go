// Package combat implements the real-time asynchronous combat simulation,
// action pipelines, attack roll mechanics, critical strikes, and encounter lifecycle loops.
package combat

import (
	"context"
	"fmt"
	"math"
	"math/rand/v2"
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
)

// CombatEvent encapsulates the outcome and context of an action round or combat conclusion.
type CombatEvent struct {
	Type    EventType
	Message string
	HitData *HitContext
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

		for {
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
			}
		}
	}()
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
		s.Player.RecordEnemyDefeat(eSnap.ID)

		curZone := s.Player.CurrentZone()
		zoneBonus := s.Player.ZoneBonus(curZone)

		// Base XP goes to current zone mastery
		leveledUp, _, newZoneLvl := s.Player.AddZoneXP(curZone, eSnap.XP)

		// Player receives buffed XP & resource drops
		playerXP := eSnap.XP * (1.0 + zoneBonus)
		s.Player.AddXP(playerXP)

		if eSnap.Iron > 0 {
			iron := int64(math.Round(float64(eSnap.Iron) * (1.0 + zoneBonus)))
			if iron < eSnap.Iron {
				iron = eSnap.Iron
			}
			s.Player.AddIron(iron)
		}
		if eSnap.Silver > 0 {
			silver := int64(math.Round(float64(eSnap.Silver) * (1.0 + zoneBonus)))
			if silver < eSnap.Silver {
				silver = eSnap.Silver
			}
			s.Player.AddSilver(silver)
		}
		if eSnap.Gold > 0 {
			gold := int64(math.Round(float64(eSnap.Gold) * (1.0 + zoneBonus)))
			if gold < eSnap.Gold {
				gold = eSnap.Gold
			}
			s.Player.AddGold(gold)
		}

		if leveledUp {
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
		return true
	}

	// Double hit triggers only on a successful landed hit (primary attack) while enemy is still alive
	if !isDouble && !hitCtx.IsMiss && pSnap.DoubleHit > 0 && rand.Float64() < pSnap.DoubleHit {
		return s.executePlayerAttack(ctx, pSnap, eSnap, true)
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
