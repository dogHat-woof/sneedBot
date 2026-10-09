// Package combat implements the real-time asynchronous combat simulation,
// action pipelines, attack roll mechanics, critical strikes, and encounter lifecycle loops.
package combat

import (
	"context"
	"time"

	"sneeder/pkg/enemy"
	"sneeder/pkg/player"
)

// EventType identifies the classification of an outcome generated during combat ticks.
type EventType int

const (
	EventHit EventType = iota
	EventMiss
	EventDefeat
	EventVictory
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
				// READ: Take fresh point-in-time snapshot of the player state
				pSnap = s.Player.Snapshot()
				eSnap = s.Enemy.Snapshot()

				hitCtx := &HitContext{
					AttackerName: pSnap.Name,
					TargetName:   eSnap.Name,
					BaseHit:      pSnap.Hit,
					Chance:       pSnap.Chance,
					CritChance:   pSnap.CritChance,
					CritDamage:   pSnap.CritDamage,
					LifestealPct: pSnap.Lifesteal,
				}

				// Execute player attack pipeline
				for _, handler := range s.PlayerPipeline {
					handler(hitCtx)
				}

				// WRITE: Mutate dynamic instances in session
				if !hitCtx.IsMiss {
					// Enemy instance is un-exported/ephemeral to this session: mutate directly
					s.Enemy.CurrentHP -= hitCtx.DamageDealt
					if s.Enemy.CurrentHP < 0 {
						s.Enemy.CurrentHP = 0
					}
					hitCtx.TargetHP = s.Enemy.CurrentHP
					// Player is shared across systems: mutate via thread-safe method
					if hitCtx.Lifesteal > 0 {
						s.Player.ModifyHP(hitCtx.Lifesteal)
					}
				}

				// Dispatch event
				if !s.sendEvent(ctx, hitCtx) {
					return
				}

				// Check Win Condition
				if s.Enemy.CurrentHP <= 0 {
					s.Player.RecordEnemyDefeat(eSnap.ID)
					s.Player.AddXP(eSnap.XP)
					if eSnap.Iron > 0 {
						s.Player.AddIron(eSnap.Iron)
					}
					if eSnap.Silver > 0 {
						s.Player.AddSilver(eSnap.Silver)
					}
					if eSnap.Gold > 0 {
						s.Player.AddGold(eSnap.Gold)
					}
					select {
					case <-ctx.Done():
					case s.Events <- CombatEvent{Type: EventVictory, Message: eSnap.Name + " Defeated!"}:
					}
					return
				}

			case <-enemyTicker.C:
				// READ: Take fresh point-in-time snapshots
				pSnap = s.Player.Snapshot()
				eSnap = s.Enemy.Snapshot()

				hitCtx := &HitContext{
					AttackerName: eSnap.Name,
					TargetName:   pSnap.Name,
					BaseHit:      eSnap.Hit,
					Chance:       eSnap.Chance,
					CritChance:   eSnap.CritChance,
					CritDamage:   eSnap.CritDamage,
					LifestealPct: eSnap.Lifesteal,
				}

				// Execute enemy attack pipeline
				for _, handler := range s.EnemyPipeline {
					handler(hitCtx)
				}

				// WRITE: Apply damage to Player, apply lifesteal to Enemy
				if !hitCtx.IsMiss {
					// Mutate player HP using thread-safe method (-damage)
					newPlayerHP := s.Player.ModifyHP(-hitCtx.DamageDealt)
					hitCtx.TargetHP = newPlayerHP
					if hitCtx.Lifesteal > 0 {
						s.Enemy.CurrentHP += hitCtx.Lifesteal
						if s.Enemy.CurrentHP > eSnap.MaxHP {
							s.Enemy.CurrentHP = eSnap.MaxHP
						}
					}

					// Check Loss Condition
					if newPlayerHP <= 0 {
						s.Player.RecordPlayerDefeat()
						select {
						case <-ctx.Done():
						case s.Events <- CombatEvent{Type: EventDefeat, Message: pSnap.Name + " was defeated!"}:
						}
						return
					}
				}

				// Dispatch event
				if !s.sendEvent(ctx, hitCtx) {
					return
				}
			}
		}
	}()
}

func (s *Session) sendEvent(ctx context.Context, hitCtx *HitContext) bool {
	var evt CombatEvent
	if hitCtx.IsMiss {
		evt = CombatEvent{Type: EventMiss, Message: hitCtx.AttackerName + " missed!"}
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
