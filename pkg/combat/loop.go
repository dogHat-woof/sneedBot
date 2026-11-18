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
	"sneeder/pkg/sorcery"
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
	EventSorcery
	EventStatusTick
	EventEncounter
)

// ResourceContext holds the breakdown of XP and currencies awarded from a victory.
type ResourceContext struct {
	XP               float64
	Iron             int64
	Silver           int64
	Gold             int64
	Ticket           int64
	NightCrystal     int64
	CompanionCrystal int64
	Gems             player.Gems
}

// SorceryContext holds details regarding elemental spellcasting and status effect ticks.
type SorceryContext struct {
	CasterName string
	TargetName string
	SpellName  string
	School     sorcery.Element
	Icon       string
	Damage     int64
	Heal       int64
	TargetHP   int64
	IsEnemy    bool
	IsDoT      bool
	IsHoT      bool
	IsCrit     bool
	BuffDesc   string
}

// CombatEvent encapsulates the outcome and context of an action round or combat conclusion.
type CombatEvent struct {
	Type         EventType
	Message      string
	HitData      *HitContext
	ResourceData *ResourceContext
	SorceryData  *SorceryContext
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
		if s.Player != nil {
			s.Player.EnsureSpellCooldownInitialized()
		}

		if s.Enemy != nil {
			enemyName := s.Enemy.Name
			select {
			case <-ctx.Done():
				return
			case s.Events <- CombatEvent{
				Type:    EventEncounter,
				Message: fmt.Sprintf("%s encountered!", enemyName),
				HitData: &HitContext{
					TargetName: enemyName,
					IsEnemy:    true,
				},
			}:
			}
		}

		effectivePlayerInterval := func(snap player.Snapshot) time.Duration {
			if snap.ActiveSpellBuff != nil && snap.ActiveSpellBuff.BonusSpeed > 0 {
				target := time.Duration(float64(snap.Interval) * (1.0 - snap.ActiveSpellBuff.BonusSpeed))
				if target < 50*time.Millisecond {
					return 50 * time.Millisecond
				}
				return target
			}
			return snap.Interval
		}

		// 1. Initial snapshots to initialize tickers safely
		pSnap := s.Player.Snapshot()
		eSnap := s.Enemy.Snapshot()

		var enemySlowUntil time.Time
		var enemySlowPct float64

		effectiveEnemyInterval := func(baseInterval time.Duration) time.Duration {
			if !enemySlowUntil.IsZero() && time.Now().Before(enemySlowUntil) && enemySlowPct > 0 {
				return time.Duration(float64(baseInterval) * (1.0 + enemySlowPct))
			}
			return baseInterval
		}

		effectivePetInterval := func(baseInterval time.Duration, snap player.Snapshot) time.Duration {
			if snap.ActiveSpellBuff != nil && snap.ActiveSpellBuff.BonusPetSpeed > 0 {
				speedMult := 1.0 - min(0.90, snap.ActiveSpellBuff.BonusPetSpeed)
				return max(50*time.Millisecond, time.Duration(float64(baseInterval)*speedMult))
			}
			return baseInterval
		}

		curPlayerInterval := effectivePlayerInterval(pSnap)
		playerTicker := time.NewTicker(curPlayerInterval)
		curEnemyInterval := effectiveEnemyInterval(eSnap.Interval)
		enemyTicker := time.NewTicker(curEnemyInterval)
		defer playerTicker.Stop()
		defer enemyTicker.Stop()

		var petTicker *time.Ticker
		var petTickerChan <-chan time.Time
		var curPetInterval time.Duration
		if pSnap.Pet != nil && pSnap.Pet.Interval > 0 {
			curPetInterval = effectivePetInterval(pSnap.Pet.Interval, pSnap)
			petTicker = time.NewTicker(curPetInterval)
			petTickerChan = petTicker.C
			defer petTicker.Stop()
		}

		// Player spell system ticker checks persistent player spell cooldowns and active HoT/stat buffs
		playerSpellTicker := time.NewTicker(10 * time.Millisecond)
		defer playerSpellTicker.Stop()

		var enemySpellTicker *time.Ticker
		var enemySpellTickerChan <-chan time.Time
		if eSnap.HasSpell() && eSnap.SpellInterval > 0 {
			enemySpellTicker = time.NewTicker(eSnap.SpellInterval)
			enemySpellTickerChan = enemySpellTicker.C
			defer enemySpellTicker.Stop()
		}

		statusTicker := time.NewTicker(1 * time.Second)
		defer statusTicker.Stop()

		type activeDoT struct {
			spellID   string
			spellName string
			school    sorcery.Element
			icon      string
			dmg       int64
			ticksLeft int
		}

		var enemyDoT *activeDoT
		var playerDoT *activeDoT

		for {
			// Check if pet or player interval changed dynamically
			pSnap = s.Player.Snapshot()
			if targetPlayerInterval := effectivePlayerInterval(pSnap); targetPlayerInterval != curPlayerInterval {
				curPlayerInterval = targetPlayerInterval
				playerTicker.Reset(curPlayerInterval)
			}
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
				var buffCritBonus, buffCritDmgBonus float64
				if pSnap.ActiveSpellBuff != nil {
					buffCritBonus = pSnap.ActiveSpellBuff.BonusCrit
					buffCritDmgBonus = pSnap.ActiveSpellBuff.BonusCritDmg
				}
				if s.executePlayerAttack(ctx, pSnap, eSnap, false, buffCritBonus, buffCritDmgBonus) {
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
				if pSnap.HP <= 0 || pSnap.Pet == nil {
					continue
				}
				if s.executePetAttack(ctx, pSnap, eSnap, false) {
					return
				}

			case now := <-playerSpellTicker.C:
				if s.Player == nil {
					continue
				}

				// 1. Tick persistent player spell state (HoT ticks & buff expirations)
				hoTTick, buffExpired := s.Player.TickSpellState(now)
				if buffExpired {
					pSnap = s.Player.Snapshot()
					if targetPlayerInterval := effectivePlayerInterval(pSnap); targetPlayerInterval != curPlayerInterval {
						curPlayerInterval = targetPlayerInterval
						playerTicker.Reset(curPlayerInterval)
					}
					if petTicker != nil && pSnap.Pet != nil {
						targetPetInterval := effectivePetInterval(pSnap.Pet.Interval, pSnap)
						if targetPetInterval != curPetInterval {
							curPetInterval = targetPetInterval
							petTicker.Reset(curPetInterval)
						}
					}
				}
				if !enemySlowUntil.IsZero() && now.After(enemySlowUntil) {
					enemySlowUntil = time.Time{}
					enemySlowPct = 0
					if targetEnemyInterval := effectiveEnemyInterval(eSnap.Interval); targetEnemyInterval != curEnemyInterval {
						curEnemyInterval = targetEnemyInterval
						enemyTicker.Reset(curEnemyInterval)
					}
				}
				if hoTTick != nil {
					pSnap = s.Player.Snapshot()
					if pSnap.HP > 0 {
						msg := fmt.Sprintf("%s [%s] healed +%d HP from %s (%d HP)",
							hoTTick.Icon, pSnap.Name, hoTTick.HealPerTick, hoTTick.SpellName, pSnap.HP)
						if hoTTick.IsCrit {
							msg = fmt.Sprintf("%s ⚡ CRIT! [%s] healed +%d HP from %s (%d HP)",
								hoTTick.Icon, pSnap.Name, hoTTick.HealPerTick, hoTTick.SpellName, pSnap.HP)
						}
						select {
						case <-ctx.Done():
							return
						case s.Events <- CombatEvent{
							Type: EventStatusTick,
							Message: msg,
							SorceryData: &SorceryContext{
								CasterName: pSnap.Name,
								TargetName: pSnap.Name,
								SpellName:  hoTTick.SpellName,
								Icon:       hoTTick.Icon,
								Heal:       hoTTick.HealPerTick,
								TargetHP:   pSnap.HP,
								IsHoT:      true,
								IsCrit:     hoTTick.IsCrit,
							},
						}:
						}
					}
				}

				// 2. Check if player's equipped spell is ready to cast
				if s.Enemy.HP() <= 0 {
					continue
				}
				sorc, triggered := s.Player.TryTriggerSpell(now)
				if !triggered || sorc == nil {
					continue
				}
				pSnap = s.Player.Snapshot()
				eSnap = s.Enemy.Snapshot()
				if pSnap.HP <= 0 || s.Enemy.HP() <= 0 {
					continue
				}

				// 1. Direct Burst Heal (Water, non-HoT)
				if sorc.Heal > 0 && !sorc.IsHoT {
					critChance, critDamage := playerEffectiveCrit(pSnap)
					heal, isCrit := rollSpellCrit(sorc.Heal, critChance, critDamage)
					s.Player.ModifyHP(heal)
					if s.Player != nil {
						s.Player.RecordSpellHealing(sorc.ID, heal)
					}
					curHP := s.Player.Snapshot().HP
					msg := fmt.Sprintf("%s [%s] cast %s! Restored +%d HP! (%d HP)",
						sorc.Icon, pSnap.Name, sorc.Name, heal, curHP)
					if isCrit {
						msg = fmt.Sprintf("%s ⚡ CRIT! [%s] cast %s! Restored +%d HP! (%d HP)",
							sorc.Icon, pSnap.Name, sorc.Name, heal, curHP)
					}
					select {
					case <-ctx.Done():
						return
					case s.Events <- CombatEvent{
						Type: EventSorcery,
						Message: msg,
						SorceryData: &SorceryContext{
							CasterName: pSnap.Name,
							TargetName: pSnap.Name,
							SpellName:  sorc.Name,
							School:     sorc.School,
							Icon:       sorc.Icon,
							Heal:       heal,
							TargetHP:   curHP,
							IsCrit:     isCrit,
						},
					}:
					}
				}

				// 2. Direct Damage
				if sorc.Damage > 0 {
					critChance, critDamage := playerEffectiveCrit(pSnap)
					dmg, isCrit := rollSpellCrit(sorc.Damage, critChance, critDamage)
					newEnemyHP := s.Enemy.ModifyHP(-dmg)
					if s.Player != nil {
						s.Player.RecordDamageDealt(dmg)
						s.Player.RecordSpellDamage(sorc.ID, dmg)
						if pSnap.SpellVamp > 0 && dmg > 0 {
							vampHeal := int64(math.Round(float64(dmg) * pSnap.SpellVamp))
							if vampHeal > 0 {
								s.Player.ModifyHP(vampHeal)
							}
						}
					}
					msg := fmt.Sprintf("%s [%s] cast %s! %d dmg (%d HP left)",
						sorc.Icon, pSnap.Name, sorc.Name, dmg, max(0, newEnemyHP))
					if isCrit {
						msg = fmt.Sprintf("%s ⚡ CRIT! [%s] cast %s! %d dmg (%d HP left)",
							sorc.Icon, pSnap.Name, sorc.Name, dmg, max(0, newEnemyHP))
					}
					select {
					case <-ctx.Done():
						return
					case s.Events <- CombatEvent{
						Type: EventSorcery,
						Message: msg,
						SorceryData: &SorceryContext{
							CasterName: pSnap.Name,
							TargetName: eSnap.Name,
							SpellName:  sorc.Name,
							School:     sorc.School,
							Icon:       sorc.Icon,
							Damage:     dmg,
							TargetHP:   newEnemyHP,
							IsCrit:     isCrit,
						},
					}:
					}
					if newEnemyHP <= 0 {
						if s.handleEnemyDefeat(ctx, pSnap, eSnap) {
							return
						}
					}
				}

				// 3. Apply DoT on Enemy (Fire / Earth poison)
				if sorc.DoT > 0 && sorc.DoTTicks > 0 {
					enemyDoT = &activeDoT{
						spellID:   sorc.ID,
						spellName: sorc.Name,
						school:    sorc.School,
						icon:      sorc.Icon,
						dmg:       sorc.DoT,
						ticksLeft: sorc.DoTTicks,
					}
					// If the spell didn't already deal direct strike damage, notify the spell cast
					if sorc.Damage == 0 {
						select {
						case <-ctx.Done():
							return
						case s.Events <- CombatEvent{
							Type: EventSorcery,
							Message: fmt.Sprintf("%s [%s] cast %s!",
								sorc.Icon, pSnap.Name, sorc.Name),
							SorceryData: &SorceryContext{
								CasterName: pSnap.Name,
								TargetName: eSnap.Name,
								SpellName:  sorc.Name,
								School:     sorc.School,
								Icon:       sorc.Icon,
								IsDoT:      true,
							},
						}:
						}
					}
				}

				// 4. Apply HoT on Player (Earth Verdant Growth)
				if sorc.Heal > 0 && sorc.IsHoT && sorc.HealTicks > 0 {
					select {
					case <-ctx.Done():
						return
					case s.Events <- CombatEvent{
						Type: EventSorcery,
						Message: fmt.Sprintf("%s [%s] cast %s! Regenerating +%d HP/s for %ds!",
							sorc.Icon, pSnap.Name, sorc.Name, sorc.Heal, sorc.HealTicks),
						SorceryData: &SorceryContext{
							CasterName: pSnap.Name,
							TargetName: pSnap.Name,
							SpellName:  sorc.Name,
							School:     sorc.School,
							Icon:       sorc.Icon,
							BuffDesc:   fmt.Sprintf("+%d HP/s", sorc.Heal),
							IsHoT:      true,
						},
					}:
					}
				}

				// 5. Temporary Speed Buff (Wind Zephyr Flurry)
				if sorc.BuffDuration > 0 && sorc.BuffSpeed > 0 {
					if targetInterval := effectivePlayerInterval(pSnap); targetInterval != curPlayerInterval {
						curPlayerInterval = targetInterval
						playerTicker.Reset(curPlayerInterval)
					}

					select {
					case <-ctx.Done():
						return
					case s.Events <- CombatEvent{
						Type: EventSorcery,
						Message: fmt.Sprintf("%s [%s] cast %s! +%.0f%% Speed for %v!",
							sorc.Icon, pSnap.Name, sorc.Name, sorc.BuffSpeed*100, sorc.BuffDuration),
						SorceryData: &SorceryContext{
							CasterName: pSnap.Name,
							TargetName: pSnap.Name,
							SpellName:  sorc.Name,
							School:     sorc.School,
							Icon:       sorc.Icon,
							BuffDesc:   fmt.Sprintf("+%.0f%% Speed", sorc.BuffSpeed*100),
						},
					}:
					}
				}

				// 6. Temporary Crit Buff (Wind Tailwind Surge)
				if sorc.BuffDuration > 0 && (sorc.BuffCritChance > 0 || sorc.BuffCritDamage > 0) {
					var buffParts []string
					if sorc.BuffCritChance > 0 {
						buffParts = append(buffParts, fmt.Sprintf("+%.0f%% Crit", sorc.BuffCritChance*100))
					}
					if sorc.BuffCritDamage > 0 {
						buffParts = append(buffParts, fmt.Sprintf("+%.0f%% Crit Dmg", sorc.BuffCritDamage*100))
					}
					buffDesc := strings.Join(buffParts, " / ")

					select {
					case <-ctx.Done():
						return
					case s.Events <- CombatEvent{
						Type: EventSorcery,
						Message: fmt.Sprintf("%s [%s] cast %s! %s for %v!",
							sorc.Icon, pSnap.Name, sorc.Name, buffDesc, sorc.BuffDuration),
						SorceryData: &SorceryContext{
							CasterName: pSnap.Name,
							TargetName: pSnap.Name,
							SpellName:  sorc.Name,
							School:     sorc.School,
							Icon:       sorc.Icon,
							BuffDesc:   buffDesc,
						},
					}:
					}
				}

				// 7. Slow Enemy Attack Speed (Water Glacial Grasp)
				if sorc.SlowEnemy > 0 && sorc.SlowDuration > 0 {
					enemySlowPct = sorc.SlowEnemy
					enemySlowUntil = time.Now().Add(sorc.SlowDuration)
					if targetEnemyInterval := effectiveEnemyInterval(eSnap.Interval); targetEnemyInterval != curEnemyInterval {
						curEnemyInterval = targetEnemyInterval
						enemyTicker.Reset(curEnemyInterval)
					}
					select {
					case <-ctx.Done():
						return
					case s.Events <- CombatEvent{
						Type: EventSorcery,
						Message: fmt.Sprintf("%s [%s] cast %s! Slowed %s attack speed by %.0f%% for %v!",
							sorc.Icon, pSnap.Name, sorc.Name, eSnap.Name, sorc.SlowEnemy*100, sorc.SlowDuration),
						SorceryData: &SorceryContext{
							CasterName: pSnap.Name,
							TargetName: eSnap.Name,
							SpellName:  sorc.Name,
							School:     sorc.School,
							Icon:       sorc.Icon,
							BuffDesc:   fmt.Sprintf("-%.0f%% Enemy Speed", sorc.SlowEnemy*100),
						},
					}:
					}
				}

				// 8. Buff Companion Pet Speed (Wind Feral Tempest)
				if sorc.BuffDuration > 0 && sorc.BuffPetSpeed > 0 {
					if petTicker != nil && pSnap.Pet != nil {
						targetInterval := effectivePetInterval(pSnap.Pet.Interval, pSnap)
						if targetInterval != curPetInterval {
							curPetInterval = targetInterval
							petTicker.Reset(curPetInterval)
						}
					}
					select {
					case <-ctx.Done():
						return
					case s.Events <- CombatEvent{
						Type: EventSorcery,
						Message: fmt.Sprintf("%s [%s] cast %s! +%.0f%% Pet Speed for %v!",
							sorc.Icon, pSnap.Name, sorc.Name, sorc.BuffPetSpeed*100, sorc.BuffDuration),
						SorceryData: &SorceryContext{
							CasterName: pSnap.Name,
							TargetName: pSnap.Name,
							SpellName:  sorc.Name,
							School:     sorc.School,
							Icon:       sorc.Icon,
							BuffDesc:   fmt.Sprintf("+%.0f%% Pet Speed", sorc.BuffPetSpeed*100),
						},
					}:
					}
				}

			case <-enemySpellTickerChan:
				pSnap = s.Player.Snapshot()
				eSnap = s.Enemy.Snapshot()
				if s.Enemy.HP() <= 0 || pSnap.HP <= 0 || !eSnap.HasSpell() {
					continue
				}

				schoolEl := sorcery.Element(eSnap.SpellSchool)
				icon := schoolEl.Icon()
				if icon == "✨" {
					icon = "👾"
				}

				if eSnap.SpellHit > 0 {
					newPlayerHP := s.Player.ModifyHP(-eSnap.SpellHit)
					select {
					case <-ctx.Done():
						return
					case s.Events <- CombatEvent{
						Type: EventSorcery,
						Message: fmt.Sprintf("%s [%s] unleashed %s! %d dmg (%d HP left)",
							icon, eSnap.Name, eSnap.SpellName, eSnap.SpellHit, max(0, newPlayerHP)),
						SorceryData: &SorceryContext{
							CasterName: eSnap.Name,
							TargetName: pSnap.Name,
							SpellName:  eSnap.SpellName,
							School:     schoolEl,
							Icon:       icon,
							Damage:     eSnap.SpellHit,
							TargetHP:   newPlayerHP,
							IsEnemy:    true,
						},
					}:
					}
					if newPlayerHP <= 0 {
						s.Player.RecordPlayerDefeat()
						select {
						case <-ctx.Done():
						case s.Events <- CombatEvent{Type: EventDefeat, Message: pSnap.Name + " was defeated by " + eSnap.Name + "!"}:
						}
						return
					}
				}

				if eSnap.SpellDoT > 0 && eSnap.SpellTicks > 0 {
					playerDoT = &activeDoT{
						spellName: eSnap.SpellName,
						school:    schoolEl,
						icon:      icon,
						dmg:       eSnap.SpellDoT,
						ticksLeft: eSnap.SpellTicks,
					}
				}

			case <-statusTicker.C:
				pSnap = s.Player.Snapshot()
				eSnap = s.Enemy.Snapshot()

				// Tick DoT on enemy
				if enemyDoT != nil && enemyDoT.ticksLeft > 0 && s.Enemy.HP() > 0 {
					critChance, critDamage := playerEffectiveCrit(pSnap)
					dmg, isCrit := rollSpellCrit(enemyDoT.dmg, critChance, critDamage)
					newEnemyHP := s.Enemy.ModifyHP(-dmg)
					if s.Player != nil {
						s.Player.RecordDamageDealt(dmg)
						s.Player.RecordSpellDamage(enemyDoT.spellID, dmg)
						if pSnap.SpellVamp > 0 && dmg > 0 {
							vampHeal := int64(math.Round(float64(dmg) * pSnap.SpellVamp))
							if vampHeal > 0 {
								s.Player.ModifyHP(vampHeal)
							}
						}
					}
					msg := fmt.Sprintf("%s [%s] took %d %s dmg from %s (%d HP left)",
						enemyDoT.icon, eSnap.Name, dmg, enemyDoT.school, enemyDoT.spellName, max(0, newEnemyHP))
					if isCrit {
						msg = fmt.Sprintf("%s ⚡ CRIT! [%s] took %d %s dmg from %s (%d HP left)",
							enemyDoT.icon, eSnap.Name, dmg, enemyDoT.school, enemyDoT.spellName, max(0, newEnemyHP))
					}
					select {
					case <-ctx.Done():
						return
					case s.Events <- CombatEvent{
						Type: EventStatusTick,
						Message: msg,
						SorceryData: &SorceryContext{
							CasterName: pSnap.Name,
							TargetName: eSnap.Name,
							SpellName:  enemyDoT.spellName,
							School:     enemyDoT.school,
							Icon:       enemyDoT.icon,
							Damage:     dmg,
							TargetHP:   newEnemyHP,
							IsDoT:      true,
							IsCrit:     isCrit,
						},
					}:
					}
					enemyDoT.ticksLeft--
					if enemyDoT.ticksLeft <= 0 {
						enemyDoT = nil
					}
					if newEnemyHP <= 0 {
						if s.handleEnemyDefeat(ctx, pSnap, eSnap) {
							return
						}
					}
				}

				// Tick DoT on player (from enemy spell)
				if playerDoT != nil && playerDoT.ticksLeft > 0 && pSnap.HP > 0 {
					newPlayerHP := s.Player.ModifyHP(-playerDoT.dmg)
					select {
					case <-ctx.Done():
						return
					case s.Events <- CombatEvent{
						Type: EventStatusTick,
						Message: fmt.Sprintf("%s [%s] took %d %s dmg from %s (%d HP left)",
							playerDoT.icon, pSnap.Name, playerDoT.dmg, playerDoT.school, playerDoT.spellName, max(0, newPlayerHP)),
						SorceryData: &SorceryContext{
							CasterName: eSnap.Name,
							TargetName: pSnap.Name,
							SpellName:  playerDoT.spellName,
							School:     playerDoT.school,
							Icon:       playerDoT.icon,
							Damage:     playerDoT.dmg,
							TargetHP:   newPlayerHP,
							IsEnemy:    true,
							IsDoT:      true,
						},
					}:
					}
					playerDoT.ticksLeft--
					if playerDoT.ticksLeft <= 0 {
						playerDoT = nil
					}
					if newPlayerHP <= 0 {
						s.Player.RecordPlayerDefeat()
						select {
						case <-ctx.Done():
						case s.Events <- CombatEvent{Type: EventDefeat, Message: pSnap.Name + " was defeated!"}:
						}
						return
					}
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
	xpMultiplier := 1.0 + pSnap.XPBonus + zoneBonus + pSnap.AchievementBonuses.XPBonusPct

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

	var crystalsGained int64
	var companionCrystalsGained int64
	var ironGained, silverGained, goldGained, ticketGained int64
	if eSnap.Ticket > 0 && rand.Float64() < 0.50 {
		ticketGained = 1
	}

	companionCrystalsGained = eSnap.RollCompanionCrystals()
	if companionCrystalsGained > 0 {
		s.Player.AddCompanionCrystals(companionCrystalsGained)
	}
	if curZone == zone.EnigmaticAbysm {
		s.Player.RecordAbysmWin()
		baseCrystals := eSnap.NightCrystal
		if baseCrystals <= 0 {
			baseCrystals = 5000 + int64(rand.IntN(2501))
		} else {
			variance := max(int64(1), baseCrystals/5)
			baseCrystals += rand.Int64N(variance)
		}
		streakBonus := 1.0 + 0.05*float64(max(int64(0), s.Player.AbysmStreak()-1))
		crystalsGained = max(baseCrystals, int64(math.Round(float64(baseCrystals)*(1.0+zoneBonus)*streakBonus)))
		s.Player.AddNightCrystals(crystalsGained)
		if ticketGained > 0 {
			s.Player.AddTicket(ticketGained)
		}
	} else {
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
		if ticketGained > 0 {
			s.Player.AddTicket(ticketGained)
		}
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
	if crystalsGained > 0 {
		dropParts = append(dropParts, fmt.Sprintf("🔮 %d Night Crystals", crystalsGained))
	}
	if companionCrystalsGained > 0 {
		dropParts = append(dropParts, fmt.Sprintf("💎 %d Companion Crystals", companionCrystalsGained))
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
	if ticketGained > 0 {
		dropParts = append(dropParts, fmt.Sprintf("🎟️ %d Ticket", ticketGained))
	}

	// 5. Elemental Gems Drop Calculation
	var gemsAwarded player.Gems
	favoredSchools := curZone.GemSchools()

	if curZone == zone.EnigmaticAbysm {
		gemCount := int64(2 + rand.IntN(4))
		awardGem(&gemsAwarded, rollZoneGemSchool(curZone, eSnap.SpellSchool), gemCount)
	} else if eSnap.IsTreasureRat() {
		// Treasure rats drop many gems: 15 to 30 gems total, heavily weighted toward the zone's prevalent schools.
		totalRatGems := 15 + rand.IntN(16)
		favoredCount := (totalRatGems * 7) / 10
		remaining := totalRatGems - favoredCount
		for i := 0; i < favoredCount; i++ {
			school := favoredSchools[rand.IntN(len(favoredSchools))]
			awardGem(&gemsAwarded, school, 1)
		}
		for i := 0; i < remaining; i++ {
			awardGem(&gemsAwarded, rollZoneGemSchool(curZone, eSnap.SpellSchool), 1)
		}
	} else if eSnap.IsBossEnemy() {
		// Bosses drop 6 to 12 gems of their zone's prevalent school (or their own elemental school if favored).
		bossGems := int64(6 + rand.IntN(7))
		bossSchool := favoredSchools[rand.IntN(len(favoredSchools))]
		if enemyEl, ok := parseSpellSchool(eSnap.SpellSchool); ok && containsElement(favoredSchools, enemyEl) {
			bossSchool = enemyEl
		}
		awardGem(&gemsAwarded, bossSchool, bossGems)
	} else if rand.Float64() < 0.40 {
		// Standard enemies: 40% drop rate, 1-3 gems strongly favoring the zone's 1-2 prevalent schools.
		count := int64(1 + rand.IntN(3))
		awardGem(&gemsAwarded, rollZoneGemSchool(curZone, eSnap.SpellSchool), count)
	}

	if gemsAwarded.Total() > 0 {
		s.Player.AddGems(gemsAwarded)
		var gemStrings []string
		if gemsAwarded.Earth > 0 {
			gemStrings = append(gemStrings, fmt.Sprintf("🪨 %d Earth", gemsAwarded.Earth))
		}
		if gemsAwarded.Fire > 0 {
			gemStrings = append(gemStrings, fmt.Sprintf("🔥 %d Fire", gemsAwarded.Fire))
		}
		if gemsAwarded.Water > 0 {
			gemStrings = append(gemStrings, fmt.Sprintf("💧 %d Water", gemsAwarded.Water))
		}
		if gemsAwarded.Wind > 0 {
			gemStrings = append(gemStrings, fmt.Sprintf("🌪️ %d Wind", gemsAwarded.Wind))
		}
		if len(gemStrings) > 0 {
			dropParts = append(dropParts, strings.Join(gemStrings, " "))
		}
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
				XP:           playerXP,
				Iron:         ironGained,
				Silver:       silverGained,
				Gold:         goldGained,
				Ticket:       ticketGained,
				NightCrystal: crystalsGained,
				CompanionCrystal: companionCrystalsGained,
				Gems:         gemsAwarded,
			},
		}:
		}
	}

	if ticketGained > 0 {
		ticketMsg := fmt.Sprintf("🎟️ %s dropped %d Ticket!", eSnap.Name, ticketGained)
		select {
		case <-ctx.Done():
		case s.Events <- CombatEvent{Type: EventVictory, Message: ticketMsg}:
		}
	}

	if pSnap.Meta.EnemyDefeats[eSnap.ID] == 1 {
		for _, z := range zone.AllZones {
			if z.UnlockBossID == eSnap.ID {
				unlockMsg := fmt.Sprintf("🗺️ NEW ZONE UNLOCKED: %s is now available in [Z] Zones!", z.Name)
				select {
				case <-ctx.Done():
				case s.Events <- CombatEvent{Type: EventVictory, Message: unlockMsg}:
				}
				break
			}
		}
	}
	return true
}

func awardGem(g *player.Gems, el sorcery.Element, count int64) {
	switch el {
	case sorcery.Earth:
		g.Earth += count
	case sorcery.Fire:
		g.Fire += count
	case sorcery.Water:
		g.Water += count
	case sorcery.Wind:
		g.Wind += count
	}
}

func playerEffectiveCrit(pSnap player.Snapshot) (float64, float64) {
	chance := pSnap.CritChance
	dmg := pSnap.CritDamage
	if pSnap.ActiveSpellBuff != nil {
		if pSnap.ActiveSpellBuff.BonusCrit > 0 {
			chance = min(1.0, chance+pSnap.ActiveSpellBuff.BonusCrit)
		}
		if pSnap.ActiveSpellBuff.BonusCritDmg > 0 {
			dmg += pSnap.ActiveSpellBuff.BonusCritDmg
		}
	}
	return chance, dmg
}

func rollSpellCrit(baseVal int64, critChance, critDamage float64) (int64, bool) {
	if baseVal <= 0 {
		return 0, false
	}
	if critChance > 0 && rand.Float64() < critChance {
		bonus := int64(math.Round(float64(baseVal) * critDamage))
		if bonus < 1 && critDamage > 0 {
			bonus = 1
		}
		return baseVal + bonus, true
	}
	return baseVal, false
}

func (s *Session) executePlayerAttack(ctx context.Context, pSnap player.Snapshot, eSnap enemy.Snapshot, isDouble bool, extraCrit ...float64) bool {
	critChance := pSnap.CritChance
	critDamage := pSnap.CritDamage
	if len(extraCrit) > 0 {
		critChance = min(1.0, critChance+extraCrit[0])
	}
	if len(extraCrit) > 1 {
		critDamage += extraCrit[1]
	}
	hitCtx := &HitContext{
		AttackerName: pSnap.Name,
		TargetName:   eSnap.Name,
		BaseHit:      pSnap.Hit,
		Chance:       pSnap.Chance,
		CritChance:   critChance,
		CritDamage:   critDamage,
		LifestealPct: pSnap.Lifesteal,
		DoubleHit:    pSnap.DoubleHit,
		IsDoubleHit:  isDouble,
	}

	for _, handler := range s.PlayerPipeline {
		handler(hitCtx)
	}

	if !hitCtx.IsMiss {
		hitCtx.TargetHP = s.Enemy.ModifyHP(-hitCtx.DamageDealt)
		if s.Player != nil {
			s.Player.RecordDamageDealt(hitCtx.DamageDealt)
		}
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
		return s.executePlayerAttack(ctx, pSnap, eSnap, true, extraCrit...)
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
		if hitCtx.DamageDealt < 1 {
			hitCtx.DamageDealt = 1
		}
		hitCtx.TargetHP = s.Enemy.ModifyHP(-hitCtx.DamageDealt)
		if s.Player != nil {
			s.Player.RecordDamageDealt(hitCtx.DamageDealt)
			s.Player.RecordPetHit(hitCtx.DamageDealt)
		}
	}

	if !s.sendEvent(ctx, hitCtx) {
		return true
	}

	if s.Enemy.HP() <= 0 {
		if s.Player != nil {
			s.Player.RecordPetDefeat()
		}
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

func parseSpellSchool(raw string) (sorcery.Element, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "earth":
		return sorcery.Earth, true
	case "fire":
		return sorcery.Fire, true
	case "water":
		return sorcery.Water, true
	case "wind":
		return sorcery.Wind, true
	default:
		return "", false
	}
}

func containsElement(list []sorcery.Element, target sorcery.Element) bool {
	for _, el := range list {
		if el == target {
			return true
		}
	}
	return false
}

// rollZoneGemSchool selects an elemental gem school for a drop in curZone.
// Zones with 1 or 2 prevalent schools yield those ~82% of the time, making off-element
// gems much rarer (~6% each in 1-gem zones, ~9% each in 2-gem zones).
// In Enigmatic Abysm, bosses strongly favor their own elemental school (80%).
func rollZoneGemSchool(curZone zone.ID, enemySpellSchool string) sorcery.Element {
	if curZone == zone.EnigmaticAbysm {
		if el, ok := parseSpellSchool(enemySpellSchool); ok {
			if rand.Float64() < 0.80 {
				return el
			}
			var others []sorcery.Element
			for _, candidate := range sorcery.AllElements {
				if candidate != el {
					others = append(others, candidate)
				}
			}
			return others[rand.IntN(len(others))]
		}
		return sorcery.AllElements[rand.IntN(len(sorcery.AllElements))]
	}

	favored := curZone.GemSchools()
	if len(favored) == 0 {
		return sorcery.AllElements[rand.IntN(len(sorcery.AllElements))]
	}

	if rand.Float64() < 0.82 {
		return favored[rand.IntN(len(favored))]
	}

	var rare []sorcery.Element
	for _, el := range sorcery.AllElements {
		if !containsElement(favored, el) {
			rare = append(rare, el)
		}
	}
	if len(rare) == 0 {
		return sorcery.AllElements[rand.IntN(len(sorcery.AllElements))]
	}
	return rare[rand.IntN(len(rare))]
}
