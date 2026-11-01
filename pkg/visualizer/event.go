package visualizer

import (
	"strings"

	"sneeder/pkg/combat"
	"sneeder/pkg/game"
	"sneeder/pkg/sorcery"
)

// Owner designates which emitter channel originates a wave pulse from an event.
type Owner int

const (
	OwnerPlayer Owner = iota
	OwnerPet
	OwnerEnemy
)

// PulseBatch groups wave pulses of a specific color destined for an owner's channel.
type PulseBatch struct {
	Owner Owner
	Color EventColor
	Count int
}

// ClassifyLogEvent inspects a game.LogEvent and resolves all resulting wave pulse batches.
func ClassifyLogEvent(evt game.LogEvent) []PulseBatch {
	if evt.CombatEvent != nil {
		return ClassifyCombatEvent(evt.CombatEvent)
	}

	// System logs (revives, autosaves, manual redemptions)
	var batches []PulseBatch
	lower := strings.ToLower(evt.SystemMsg)
	switch {
	case strings.Contains(lower, "healed") || strings.Contains(lower, "revive"):
		batches = append(batches, PulseBatch{Owner: OwnerPlayer, Color: ColorHeal, Count: 2})
	case strings.Contains(lower, "level"):
		batches = append(batches, PulseBatch{Owner: OwnerPlayer, Color: ColorLevelUp, Count: 3})
	case strings.Contains(lower, "ticket") || strings.Contains(lower, "gem") || strings.Contains(lower, "gold") || strings.Contains(lower, "loot"):
		batches = append(batches, PulseBatch{Owner: OwnerPlayer, Color: ColorLoot, Count: 2})
	}
	return batches
}

// ClassifyCombatEvent inspects a combat.CombatEvent and maps it to owner, color, and pulse count.
func ClassifyCombatEvent(ce *combat.CombatEvent) []PulseBatch {
	if ce == nil {
		return nil
	}

	var batches []PulseBatch

	switch ce.Type {
	case combat.EventHit:
		owner := OwnerPlayer
		if ce.HitData != nil {
			if ce.HitData.IsEnemy {
				owner = OwnerEnemy
			} else if ce.HitData.IsPet {
				owner = OwnerPet
			}
		}

		var color EventColor
		count := 1
		if ce.HitData != nil && ce.HitData.IsCrit {
			color = ColorCrit
			count = 2
		} else if ce.HitData != nil && ce.HitData.IsDoubleHit {
			color = ColorDoubleHit
			count = 2
		} else {
			switch owner {
			case OwnerEnemy:
				color = ColorEnemyHit
			case OwnerPet:
				color = ColorPetHit
			default:
				color = ColorPlayerHit
			}
		}

		batches = append(batches, PulseBatch{Owner: owner, Color: color, Count: count})

		// Add lifesteal heal pulse if health was absorbed
		if ce.HitData != nil && ce.HitData.Lifesteal > 0 {
			batches = append(batches, PulseBatch{Owner: owner, Color: ColorHeal, Count: 1})
		}

	case combat.EventMiss:
		owner := OwnerPlayer
		if ce.HitData != nil {
			if ce.HitData.IsEnemy {
				owner = OwnerEnemy
			} else if ce.HitData.IsPet {
				owner = OwnerPet
			}
		}
		batches = append(batches, PulseBatch{Owner: owner, Color: ColorMiss, Count: 1})

	case combat.EventSorcery:
		owner := OwnerPlayer
		if ce.SorceryData != nil && ce.SorceryData.IsEnemy {
			owner = OwnerEnemy
		}

		color := ColorSorceryEarth
		if ce.SorceryData != nil {
			switch ce.SorceryData.School {
			case sorcery.Earth:
				color = ColorSorceryEarth
			case sorcery.Fire:
				color = ColorSorceryFire
			case sorcery.Water:
				color = ColorSorceryWater
			case sorcery.Wind:
				color = ColorSorceryWind
			}
		}

		batches = append(batches, PulseBatch{Owner: owner, Color: color, Count: 2})

		// Water or Earth heals
		if ce.SorceryData != nil && ce.SorceryData.Heal > 0 {
			batches = append(batches, PulseBatch{Owner: owner, Color: ColorHeal, Count: 1})
		}

	case combat.EventStatusTick:
		owner := OwnerPlayer
		if ce.SorceryData != nil && ce.SorceryData.IsEnemy {
			owner = OwnerEnemy
		}

		color := ColorSorceryEarth
		if ce.SorceryData != nil {
			switch ce.SorceryData.School {
			case sorcery.Earth:
				color = ColorSorceryEarth
			case sorcery.Fire:
				color = ColorSorceryFire
			case sorcery.Water:
				color = ColorSorceryWater
			case sorcery.Wind:
				color = ColorSorceryWind
			}
		}
		batches = append(batches, PulseBatch{Owner: owner, Color: color, Count: 1})

	case combat.EventResource:
		// Victory currency and gems rewards
		batches = append(batches, PulseBatch{Owner: OwnerPlayer, Color: ColorLoot, Count: 3})

	case combat.EventVictory:
		// Enemy falls
		batches = append(batches, PulseBatch{Owner: OwnerEnemy, Color: ColorDefeat, Count: 2})

	case combat.EventDefeat:
		// Player down
		batches = append(batches, PulseBatch{Owner: OwnerPlayer, Color: ColorDefeat, Count: 2})

	case combat.EventPetLevelUp:
		batches = append(batches, PulseBatch{Owner: OwnerPet, Color: ColorLevelUp, Count: 3})

	case combat.EventZoneLevelUp:
		batches = append(batches, PulseBatch{Owner: OwnerPlayer, Color: ColorLevelUp, Count: 3})
	}

	return batches
}
