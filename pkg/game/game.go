// Package game orchestrates background runtime routines including auto-combat orchestration,
// periodic autosave persistence, passive health regeneration, and log event streaming.
package game

import (
	"context"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"sync"
	"time"

	"sneeder/pkg/bootstrap"
	"sneeder/pkg/combat"
	"sneeder/pkg/enemy"
	"sneeder/pkg/player"
	"sneeder/pkg/save"
	"sneeder/pkg/zone"
)

// LogType distinguishes combat event stream records from general system notifications.
type LogType int

const (
	// LogCombat marks an event emitted from combat action rounds.
	LogCombat LogType = iota
	// LogSystem marks general system and world status notifications.
	LogSystem
)

// AutoSaveState indicates the real-time operational status of background autosaving.
type AutoSaveState int

const (
	AutoSaveIdle AutoSaveState = iota
	AutoSaveSaving
	AutoSaveSuccess
	AutoSaveError
)

// AutoSaveStatus provides point-in-time state of the background autosave routine.
type AutoSaveStatus struct {
	State      AutoSaveState
	LastSaved  time.Time
	ErrMessage string
}

// LogEvent represents an entry in the game event logging pipeline.
type LogEvent struct {
	ID          uint64
	Type        LogType
	CombatEvent *combat.CombatEvent
	SystemMsg   string
}

// Manager coordinates background game lifecycles including auto-combat, auto-save, and passive health regen.
type Manager struct {
	mu          sync.RWMutex
	wg          sync.WaitGroup
	Player      *player.Player
	Data        *bootstrap.GameData
	SaveManager *save.Manager
	ActiveSlot             int
	LogChan                chan LogEvent
	ReviveIntervalOverride time.Duration

	history        []LogEvent
	historyCap     int
	logSeq         uint64
	lastOutcome    *combat.CombatEvent
	activeEnemy    *enemy.Instance
	autoSaveStatus AutoSaveStatus
}

// NewManager instantiates a background game manager with log buffers and runtime references.
func NewManager(p *player.Player, data *bootstrap.GameData, saveMgr *save.Manager, slot int) *Manager {
	return &Manager{
		Player:      p,
		Data:        data,
		SaveManager: saveMgr,
		ActiveSlot:  slot,
		LogChan:     make(chan LogEvent, 250),
		history:     make([]LogEvent, 0, 200),
		historyCap:  200,
	}
}

// Keep formatting logic isolated as a helper
func formatLogEvent(evt LogEvent) string {
	if evt.Type == LogSystem {
		return evt.SystemMsg
	}

	if evt.CombatEvent == nil {
		return ""
	}

	ce := evt.CombatEvent
	switch ce.Type {
	case combat.EventHit:
		targetHP := max(0, ce.HitData.TargetHP)
		extra := ""
		if ce.HitData.IsDoubleHit {
			extra += " [DOUBLE]"
		}
		if ce.HitData.IsCrit {
			extra += " [CRIT]"
		}
		return fmt.Sprintf("[%s -> %s] Hit%s %d dmg, %d HP left",
			ce.HitData.AttackerName,
			ce.HitData.TargetName,
			extra,
			ce.HitData.DamageDealt,
			targetHP,
		)
	case combat.EventMiss:
		if ce.HitData != nil && ce.HitData.IsDoubleHit {
			return "[DOUBLE] " + ce.Message
		}
		return ce.Message
	case combat.EventVictory:
		return "VICTORY: " + ce.Message
	case combat.EventDefeat:
		return "DEFEAT: " + ce.Message
	case combat.EventZoneLevelUp:
		return ce.Message
	case combat.EventPetLevelUp:
		return ce.Message
	case combat.EventResource:
		return ce.Message
	case combat.EventSorcery, combat.EventStatusTick:
		return ce.Message
	case combat.EventEncounter:
		return ce.Message
	default:
		return ""
	}
}

// FormatLogEvent exposes event formatting to the UI
func FormatLogEvent(evt LogEvent) string {
	return formatLogEvent(evt)
}

// AllowsLog reports whether an event passes the specified log filter configuration.
func AllowsLog(evt LogEvent, f player.LogFilterConfig) bool {
	if evt.Type == LogSystem {
		lower := strings.ToLower(evt.SystemMsg)
		if strings.Contains(lower, "autosav") || strings.Contains(lower, "saved") {
			return f.ShowAutosave
		}
		if strings.Contains(lower, "pet") {
			return f.ShowPet
		}
		if strings.Contains(lower, "loot:") || strings.Contains(lower, "gained:") || strings.Contains(lower, "resource") {
			return f.ShowResources
		}
		if strings.Contains(lower, "ticket") || strings.Contains(lower, "bonus roll") || strings.Contains(lower, "victory") {
			return f.ShowRewards
		}
		if strings.Contains(lower, "encounter") {
			return f.ShowEncounters
		}
		return f.ShowSystem
	}

	if evt.CombatEvent != nil {
		ce := evt.CombatEvent
		switch ce.Type {
		case combat.EventHit, combat.EventMiss:
			if ce.HitData != nil {
				if ce.HitData.IsEnemy {
					return f.ShowEnemy
				}
				if ce.HitData.IsPet {
					return f.ShowPet
				}
				return f.ShowPlayer
			}
			return f.ShowPlayer

		case combat.EventResource:
			return f.ShowResources

		case combat.EventVictory, combat.EventDefeat, combat.EventZoneLevelUp:
			return f.ShowRewards

		case combat.EventPetLevelUp:
			return f.ShowPet

		case combat.EventEncounter:
			return f.ShowEncounters

		default:
			return f.ShowSystem
		}
	}

	return true
}

// PushLog safely enqueues a log event without ever blocking the simulation.
// It records events in the in-memory history ring buffer and tracks significant outcomes.
// If the channel buffer is full, it drops the oldest event to guarantee the freshest window.
func (m *Manager) PushLog(evt LogEvent) {
	m.mu.Lock()
	m.logSeq++
	evt.ID = m.logSeq
	m.history = append(m.history, evt)
	if len(m.history) > m.historyCap {
		m.history = m.history[len(m.history)-m.historyCap:]
	}
	if evt.CombatEvent != nil && (evt.CombatEvent.Type == combat.EventVictory || evt.CombatEvent.Type == combat.EventDefeat) {
		m.lastOutcome = evt.CombatEvent
	}
	m.mu.Unlock()

	select {
	case m.LogChan <- evt:
	default:
		// Evict oldest log from channel to make room for newest
		select {
		case <-m.LogChan:
		default:
		}
		select {
		case m.LogChan <- evt:
		default:
		}
	}
}

// RecentLogs returns a copy of up to n recent log events from history (Thread-Safe)
func (m *Manager) RecentLogs(n int) []LogEvent {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if n <= 0 || len(m.history) == 0 {
		return nil
	}
	if n > len(m.history) {
		n = len(m.history)
	}

	start := len(m.history) - n
	res := make([]LogEvent, n)
	copy(res, m.history[start:])
	return res
}

// LastOutcome returns the most recent significant combat outcome (Victory or Defeat) (Thread-Safe)
func (m *Manager) LastOutcome() *combat.CombatEvent {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.lastOutcome
}

// RecentOutcomes returns up to n most recent victory/defeat events from history (Thread-Safe)
func (m *Manager) RecentOutcomes(n int) []combat.CombatEvent {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var outcomes []combat.CombatEvent
	for _, evt := range slices.Backward(m.history) {
		if evt.CombatEvent != nil && (evt.CombatEvent.Type == combat.EventVictory || evt.CombatEvent.Type == combat.EventDefeat) {
			outcomes = append(outcomes, *evt.CombatEvent)
			if len(outcomes) >= n {
				break
			}
		}
	}
	slices.Reverse(outcomes)
	return outcomes
}

// ActiveEnemy returns the currently engaged enemy instance or nil if between encounters (Thread-Safe).
func (m *Manager) ActiveEnemy() *enemy.Instance {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.activeEnemy
}

// SetActiveEnemy updates the active combat enemy instance (Thread-Safe).
func (m *Manager) SetActiveEnemy(e *enemy.Instance) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.activeEnemy = e
}

// StartAutoCombat launches the continuous background combat loop for the player.
func (m *Manager) StartAutoCombat(ctx context.Context) {
	m.wg.Go(func() {
		lastZone := zone.Unknown

		for {
			select {
			case <-ctx.Done():
				m.SetActiveEnemy(nil)
				m.PushLog(LogEvent{Type: LogSystem, SystemMsg: "Auto-combat stopped."})
				return
			default:
			}

			// 1. If player is fainted / currently reviving upon startup, resume revival!
			if m.Player.IsReviving() || m.Player.Snapshot().HP <= 0 {
				if !m.RunRevivalSequence(ctx, true) {
					return
				}
			}

			// 2. Check current player zone and handle zone transition announcements
			currentZone := m.Player.CurrentZone()
			if lastZone != zone.Unknown && currentZone != lastZone {
				info, _ := zone.GetZoneInfo(currentZone)
				m.PushLog(LogEvent{Type: LogSystem, SystemMsg: fmt.Sprintf("Entering %s...", info.Name)})
			}
			lastZone = currentZone

			// 3. Select enemy pool for current zone
			pool := m.Data.Enemies.GetByZone(currentZone)
			if len(pool) == 0 {
				// Fallback to all enemies if zone pool is empty
				all := m.Data.Enemies.All()
				for _, e := range all {
					pool = append(pool, e)
				}
			}

			if len(pool) == 0 {
				m.SetActiveEnemy(nil)
				m.PushLog(LogEvent{Type: LogSystem, SystemMsg: "Error: No enemies available for combat."})
				return
			}

			// Choose weighted random enemy from zone pool respecting spawn chances, zone mastery rare/boss multiplier, and 250-encounter boss pity guarantee
			ratMult := m.Player.ZoneRatMultiplier(currentZone)
			pityCount := m.Player.BossPityCount(currentZone)
			template := SelectEncounterEnemy(pool, ratMult, pityCount)
			if currentZone != zone.EnigmaticAbysm && template != nil {
				m.Player.RecordZoneEncounter(currentZone, template.IsBossEnemy())
			}
			enemyInst := template.NewInstance()
			if currentZone == zone.EnigmaticAbysm {
				enemyInst.ApplyAbysmScaling(m.Player.AbysmStreak())
			}
			m.SetActiveEnemy(enemyInst)

			events := make(chan combat.CombatEvent, 100)
			session := combat.NewSession(m.Player, enemyInst, events)
			session.RunBackground(ctx)

			// Forward combat events directly to central LogChan
			for event := range events {
				// Keep the raw event struct intact! Don't format here.
				m.PushLog(LogEvent{
					Type:        LogCombat,
					CombatEvent: &event,
				})
			}
			m.SetActiveEnemy(nil)

			// 4. Post-combat check: if player fell in battle, run revival sequence for fresh defeat!
			if m.Player.Snapshot().HP <= 0 || m.Player.IsReviving() {
				if !m.RunRevivalSequence(ctx, false) {
					return
				}
			}

			// Brief pause before next encounter that responds instantly to cancellation
			select {
			case <-ctx.Done():
				m.SetActiveEnemy(nil)
				m.PushLog(LogEvent{Type: LogSystem, SystemMsg: "Auto-combat stopped."})
				return
			case <-time.After(500 * time.Millisecond):
				// Respawn delay complete, proceed to next loop iteration
			}
		}
	})
}

// RunRevivalSequence executes the Auto-Healer revival countdown, safely tracking and persisting
// remaining time, and restoring the player to full HP upon completion.
// Returns true if revival completed successfully, or false if interrupted by context cancellation.
func (m *Manager) RunRevivalSequence(ctx context.Context, isResuming bool) bool {
	m.SetActiveEnemy(nil)

	pSnap := m.Player.Snapshot()
	remaining := m.Player.ReviveRemaining()
	if remaining <= 0 {
		remaining = pSnap.ReviveDelay
		if remaining <= 0 {
			remaining = 60 * time.Second
		}
	}

	m.Player.SetReviving(true, remaining)

	if isResuming {
		remDisplay := remaining.Round(time.Second)
		if remDisplay <= 0 && m.ReviveIntervalOverride > 0 {
			remDisplay = remaining.Round(time.Millisecond)
		}
		m.PushLog(LogEvent{
			Type:      LogSystem,
			SystemMsg: fmt.Sprintf("Resuming revival for %s (%v remaining)...", pSnap.Name, remDisplay),
		})
	} else {
		m.PushLog(LogEvent{
			Type:      LogSystem,
			SystemMsg: fmt.Sprintf("%s was defeated! Awaiting Auto-Healer (%v)...", pSnap.Name, remaining.Round(100*time.Millisecond)),
		})
	}

	select {
	case <-ctx.Done():
		m.SetActiveEnemy(nil)
		m.PushLog(LogEvent{Type: LogSystem, SystemMsg: "Auto-combat stopped."})
		return false
	default:
	}

	reportInterval := 5 * time.Second
	if m.ReviveIntervalOverride > 0 {
		reportInterval = m.ReviveIntervalOverride
	}

	reviveTimer := time.NewTimer(remaining)
	defer reviveTimer.Stop()

	ticker := time.NewTicker(reportInterval)
	defer ticker.Stop()

	reviveEnd := time.Now().Add(remaining)

	for {
		select {
		case <-ctx.Done():
			left := max(0, time.Until(reviveEnd))
			m.Player.SetReviveRemaining(left)
			m.SetActiveEnemy(nil)
			m.PushLog(LogEvent{Type: LogSystem, SystemMsg: "Auto-combat stopped."})
			return false

		case <-ticker.C:
			left := max(0, time.Until(reviveEnd))
			m.Player.SetReviveRemaining(left)

			remainingDisplay := left.Round(time.Second)
			if remainingDisplay <= 0 && m.ReviveIntervalOverride > 0 {
				remainingDisplay = left.Round(time.Millisecond)
			}
			if remainingDisplay > 0 {
				m.PushLog(LogEvent{
					Type:      LogSystem,
					SystemMsg: fmt.Sprintf("Auto-Healer: %v remaining before revive...", remainingDisplay),
				})
			}

		case <-reviveTimer.C:
			m.Player.SetReviving(false, 0)
			curSnap := m.Player.Snapshot()
			m.Player.ModifyHP(curSnap.MaxHP)
			m.PushLog(LogEvent{Type: LogSystem, SystemMsg: fmt.Sprintf("Auto-Healer restored %s to full HP.", curSnap.Name)})
			return true
		}
	}
}

// StartPassiveRegen runs the auto-healer periodic recovery cycle in the background.
func (m *Manager) StartPassiveRegen(ctx context.Context, defaultInterval time.Duration, defaultRegenPct ...float64) {
	m.wg.Go(func() {
		for {
			snap := m.Player.Snapshot()
			interval := snap.RegenInterval
			if defaultInterval > 0 && (interval <= 0 || defaultInterval < interval) {
				interval = defaultInterval
			}
			if interval <= 0 {
				interval = 60 * time.Second
			}

			select {
			case <-ctx.Done():
				return
			case <-time.After(interval):
			}

			snap = m.Player.Snapshot()
			if snap.HP < snap.MaxHP && snap.HP > 0 && !snap.IsReviving {
				rate := snap.RegenRate
				if len(defaultRegenPct) > 0 && defaultRegenPct[0] > rate {
					rate = defaultRegenPct[0]
				}
				if rate <= 0 {
					rate = 0.01
				}
				regenAmount := max(1, int64(math.Round(float64(snap.MaxHP)*rate)))
				m.PushLog(LogEvent{Type: LogSystem, SystemMsg: fmt.Sprintf("%s healed for %d HP", snap.Name, regenAmount)})
				m.Player.ModifyHP(regenAmount)
			}
		}
	})
}

// AutoSaveStatus returns a thread-safe snapshot of the background autosave state.
func (m *Manager) AutoSaveStatus() AutoSaveStatus {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.autoSaveStatus
}

// setAutoSaveSaving marks that an autosave operation has started.
func (m *Manager) setAutoSaveSaving() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.autoSaveStatus.State = AutoSaveSaving
}

// setAutoSaveSuccess marks that an autosave operation completed successfully.
func (m *Manager) setAutoSaveSuccess(t time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.autoSaveStatus.State = AutoSaveSuccess
	m.autoSaveStatus.LastSaved = t
	m.autoSaveStatus.ErrMessage = ""
}

// setAutoSaveError marks that an autosave operation failed.
func (m *Manager) setAutoSaveError(errMsg string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.autoSaveStatus.State = AutoSaveError
	m.autoSaveStatus.ErrMessage = errMsg
}

// StartAutoSave periodically saves the player state to disk in the background and tracks time played.
func (m *Manager) StartAutoSave(ctx context.Context, interval time.Duration) {
	m.wg.Go(func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		lastCheck := time.Now()

		for {
			select {
			case <-ctx.Done():
				// 1. Calculate final play time delta on shutdown
				now := time.Now()
				m.Player.AddPlayTime(now.Sub(lastCheck))

				// 2. Perform final atomic save
				m.setAutoSaveSaving()
				if err := m.SaveManager.SaveAtomic(m.ActiveSlot, m.Player); err != nil {
					m.setAutoSaveError(err.Error())
					m.PushLog(LogEvent{Type: LogSystem, SystemMsg: fmt.Sprintf("Shutdown autosave error: %v", err)} )
				} else {
					m.setAutoSaveSuccess(now)
					m.PushLog(LogEvent{Type: LogSystem, SystemMsg: "Game saved on shutdown."})
				}
				return

			case now := <-ticker.C:
				// 1. Accumulate elapsed duration since last save tick
				m.Player.AddPlayTime(now.Sub(lastCheck))
				lastCheck = now

				// 2. Perform atomic save
				m.setAutoSaveSaving()
				if err := m.SaveManager.SaveAtomic(m.ActiveSlot, m.Player); err != nil {
					m.setAutoSaveError(err.Error())
					m.PushLog(LogEvent{Type: LogSystem, SystemMsg: fmt.Sprintf("Autosave error: %v", err)})
				} else {
					m.setAutoSaveSuccess(now)
					m.PushLog(LogEvent{Type: LogSystem, SystemMsg: "Autosaved successfully."})
				}
			}
		}
	})
}

// Wait blocks until all manager background worker routines terminate.
func (m *Manager) Wait() {
	m.wg.Wait()
}

// SelectEncounterEnemy picks an enemy from the pool, guaranteeing a zone boss if bossPityCount >= player.BossPityThreshold (250),
// and otherwise applying the zone mastery rare/boss/treasure rat spawn multiplier (up to 3.0x).
func SelectEncounterEnemy(pool []*enemy.Enemy, rareMultiplier float64, bossPityCount int64) *enemy.Enemy {
	if len(pool) == 0 {
		return nil
	}
	if bossPityCount >= player.BossPityThreshold {
		var bosses []*enemy.Enemy
		for _, e := range pool {
			if e != nil && e.IsBossEnemy() {
				bosses = append(bosses, e)
			}
		}
		if len(bosses) > 0 {
			return SelectWeightedEnemyWithMultiplier(bosses, rareMultiplier)
		}
	}
	return SelectWeightedEnemyWithMultiplier(pool, rareMultiplier)
}

// SelectWeightedEnemy picks an enemy from the pool respecting their base spawn weights.
func SelectWeightedEnemy(pool []*enemy.Enemy) *enemy.Enemy {
	return SelectWeightedEnemyWithMultiplier(pool, 1.0)
}

// SelectWeightedEnemyWithMultiplier picks an enemy from the pool, applying a multiplier (up to 3.0x)
// to Rare, Epic, Mythic, Treasure Rat, and Boss encounter weights.
func SelectWeightedEnemyWithMultiplier(pool []*enemy.Enemy, ratMultiplier float64) *enemy.Enemy {
	if len(pool) == 0 {
		return nil
	}
	if ratMultiplier <= 0 {
		ratMultiplier = 1.0
	} else if ratMultiplier > player.MaxZoneRatMultiplier {
		ratMultiplier = player.MaxZoneRatMultiplier
	}

	totalWeight := 0.0
	for _, e := range pool {
		w := float64(e.Weight)
		if w <= 0 {
			w = 100.0
		}
		if e.IsRareOrAbove() {
			w *= ratMultiplier
		}
		totalWeight += w
	}
	if totalWeight <= 0 {
		return pool[rand.N(len(pool))]
	}
	r := rand.Float64() * totalWeight
	running := 0.0
	for _, e := range pool {
		w := float64(e.Weight)
		if w <= 0 {
			w = 100.0
		}
		if e.IsRareOrAbove() {
			w *= ratMultiplier
		}
		running += w
		if r < running {
			return e
		}
	}
	return pool[len(pool)-1]
}
