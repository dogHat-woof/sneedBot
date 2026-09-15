package game

import (
	"context"
	"fmt"
	"sync"
	"time"

	"sneeder/pkg/bootstrap"
	"sneeder/pkg/combat"
	"sneeder/pkg/logger"
	"sneeder/pkg/player"
)

type Manager struct {
	wg     sync.WaitGroup
	Player *player.Player
	Data   *bootstrap.GameData
	Ring   *logger.RingBuffer
}

func NewManager(p *player.Player, data *bootstrap.GameData, ring *logger.RingBuffer) *Manager {
	return &Manager{
		Player: p,
		Data:   data,
		Ring:   ring,
	}
}

func (m *Manager) StartLogViewer(ctx context.Context, refreshInterval time.Duration) {
	m.wg.Go(func() {
		ticker := time.NewTicker(refreshInterval)
		defer ticker.Stop()

		var lastPrintedIndex int

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				// Fetch thread-safe copy of entries
				entries := m.Ring.Entries()

				// Print only new logs added since the last tick
				if len(entries) > lastPrintedIndex {
					for _, entry := range entries[lastPrintedIndex:] {
						fmt.Println(entry)
					}
					lastPrintedIndex = len(entries)
				}
			}
		}
	})
}

// StartAutoCombat runs a continuous combat loop in the background
func (m *Manager) StartAutoCombat(ctx context.Context, enemyID string) {
	m.wg.Go(func() {
		for {
			select {
			case <-ctx.Done():
				m.Ring.Append("Auto-combat stopped: system shutdown or user change.")
				return
			default:
			}

			// 1. Fetch enemy template and create instance
			template := m.Data.Enemies.All()[enemyID]
			if template == nil {
				m.Ring.Append("Error: Unknown enemy ID " + enemyID)
				return
			}
			enemyInst := template.NewInstance()

			// 2. Setup event channel & session
			events := make(chan combat.CombatEvent, 100)
			session := combat.NewSession(m.Player, enemyInst, events)

			// 3. Start background combat session
			session.RunBackground(ctx)

			// 4. Process event stream for current battle
			for event := range events {
				switch event.Type {
				case combat.EventHit:
					m.Ring.Append(fmt.Sprintf("[%s -> %s] Hit %d dmg, %d HP left", event.HitData.AttackerName, event.HitData.TargetName, event.HitData.DamageDealt, event.HitData.TargetHP))
				case combat.EventMiss:
					m.Ring.Append(event.Message)
				case combat.EventVictory:
					m.Ring.Append(fmt.Sprintf("VICTORY: Defeated %s! Respawning...", enemyInst.Name))
				case combat.EventDefeat:
					m.Ring.Append(fmt.Sprintf("DEFEAT: You were slain by %s! Recovering...", enemyInst.Name))
				}
			}

			// 5. Post-combat recovery handling (Passive Healer / Respawn Delay)
			pSnap := m.Player.Snapshot()
			if pSnap.HP <= 0 {
				// Heal player back to full before next battle
				m.Player.ModifyHP(pSnap.MaxHP)
				m.Ring.Append("Passive Healer restored player to full HP.")
			}

			// Brief pause before auto-starting next encounter
			time.Sleep(500 * time.Millisecond)
		}
	})
}

func (m *Manager) StartPassiveRegen(ctx context.Context, regenInterval time.Duration, regenPct float64) {
	m.wg.Go(func() {
		defer m.wg.Done()
		ticker := time.NewTicker(regenInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				snap := m.Player.Snapshot()
				if snap.HP < snap.MaxHP && snap.HP > 0 {
					regenAmount := int64(float64(snap.MaxHP) * regenPct)
					m.Ring.Append(fmt.Sprintf("%s healed for %d", snap.Name, regenAmount))
					m.Player.ModifyHP(regenAmount)
				}
			}
		}
	})
}

func (m *Manager) Wait() {
	m.wg.Wait()
}
