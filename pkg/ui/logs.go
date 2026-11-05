// logs.go formats themed combat events, victory/defeat summary cards,
// and the scrollable live Log Viewer menu.

package ui

import (
	"fmt"
	"strings"

	"github.com/fatih/color"

	"sneeder/pkg/combat"
	"sneeder/pkg/game"
	"sneeder/pkg/renderer"
	"sneeder/pkg/sorcery"
)

// padIcon returns the icon followed by a space, adding extra padding for 1-cell VS-16 symbols
// and narrow symbols in terminals that advance only 1 column for them so that text/brackets never touch the glyph.
func padIcon(icon string) string {
	icon = strings.TrimRight(icon, " ")
	if renderer.EmojiWidth() > 1 && renderer.VisibleLen(icon) == 1 {
		return icon + "  "
	}
	return icon + " "
}

// FormatCombatEvent formats a combat event into a themed visual string
func (t *Theme) FormatCombatEvent(ce *combat.CombatEvent) string {
	if ce == nil {
		return ""
	}

	switch ce.Type {
	case combat.EventHit:
		if ce.HitData == nil {
			return t.Combat.Sprint("Hit")
		}
		hd := ce.HitData
		targetHP := max(0, hd.TargetHP)

		var sb strings.Builder
		if hd.IsPet {
			sb.WriteString(padIcon("🐾"))
			sb.WriteString(t.OpenBracket)
			sb.WriteString(t.PetBold.Sprint(hd.AttackerName))
			sb.WriteString(t.Text.Sprint(" → "))
			sb.WriteString(t.MonsterBold.Sprint(hd.TargetName))
			sb.WriteString(t.CloseBracket)
		} else if hd.IsEnemy {
			sb.WriteString(padIcon("👾"))
			sb.WriteString(t.OpenBracket)
			sb.WriteString(t.MonsterBold.Sprint(hd.AttackerName))
			sb.WriteString(t.Text.Sprint(" → "))
			sb.WriteString(t.SneedBold.Sprint(hd.TargetName))
			sb.WriteString(t.CloseBracket)
		} else {
			sb.WriteString(padIcon("🗡️"))
			sb.WriteString(t.OpenBracket)
			sb.WriteString(t.SneedBold.Sprint(hd.AttackerName))
			sb.WriteString(t.Text.Sprint(" → "))
			sb.WriteString(t.MonsterBold.Sprint(hd.TargetName))
			sb.WriteString(t.CloseBracket)
		}
		sb.WriteString(" ")
		if hd.IsDoubleHit && hd.IsCrit {
			sb.WriteString(t.DoubleHitBold.Sprintf("%sDOUBLE!", padIcon("⚔️")))
			sb.WriteString(" ")
			sb.WriteString(t.CritHit.Sprint("⚡ CRIT!"))
		} else if hd.IsDoubleHit {
			sb.WriteString(t.DoubleHitBold.Sprintf("%sDOUBLE HIT!", padIcon("⚔️")))
		} else if hd.IsCrit {
			sb.WriteString(t.CritHit.Sprint("⚡ CRIT!"))
		} else {
			sb.WriteString(t.Hit.Sprint("Hit"))
		}
		sb.WriteString(" ")
		sb.WriteString(t.MinHitBold.Sprintf("%d dmg", hd.DamageDealt))

		if hd.Lifesteal > 0 {
			sb.WriteString(" ")
			sb.WriteString(t.Heal.Sprintf("(+%d HP)", hd.Lifesteal))
		}

		sb.WriteString(" ")
		sb.WriteString(t.Text.Sprint("("))
		sb.WriteString(t.MaxHP.Sprintf("%d HP left", targetHP))
		sb.WriteString(t.Text.Sprint(")"))

		return sb.String()

	case combat.EventMiss:
		if ce.HitData != nil {
			hd := ce.HitData
			var sb strings.Builder
			if hd.IsPet {
				sb.WriteString(padIcon("🐾"))
				sb.WriteString(t.OpenBracket)
				sb.WriteString(t.PetBold.Sprint(hd.AttackerName))
				sb.WriteString(t.CloseBracket)
			} else if hd.IsEnemy {
				sb.WriteString(padIcon("👾"))
				sb.WriteString(t.OpenBracket)
				sb.WriteString(t.MonsterBold.Sprint(hd.AttackerName))
				sb.WriteString(t.CloseBracket)
			} else {
				sb.WriteString(padIcon("🗡️"))
				sb.WriteString(t.OpenBracket)
				sb.WriteString(t.SneedBold.Sprint(hd.AttackerName))
				sb.WriteString(t.CloseBracket)
			}
			sb.WriteString(" ")
			if hd.IsDoubleHit {
				sb.WriteString(t.DoubleHitBold.Sprint("[DOUBLE] "))
			}
			sb.WriteString(t.MissedHit.Sprint("💨 missed!"))
			return sb.String()
		}
		return t.MissedHit.Sprintf("💨 %s", ce.Message)

	case combat.EventVictory:
		msg := ce.Message
		for _, pfx := range []string{"★ VICTORY: ", "🏆 VICTORY: ", "VICTORY: "} {
			if strings.HasPrefix(msg, pfx) {
				msg = strings.TrimPrefix(msg, pfx)
				break
			}
		}
		if strings.HasSuffix(msg, " Defeated!") {
			enemyName := strings.TrimSuffix(msg, " Defeated!")
			return fmt.Sprintf("%s%s %s %s",
				padIcon("🏆"),
				t.VictoryBold.Sprint("VICTORY:"),
				t.MonsterBold.Sprint(enemyName),
				t.VictoryBold.Sprint("Defeated!"),
			)
		}
		return fmt.Sprintf("%s%s %s", padIcon("🏆"), t.VictoryBold.Sprint("VICTORY:"), msg)

	case combat.EventResource:
		if ce.ResourceData != nil {
			var parts []string
			if ce.ResourceData.XP > 0 {
				parts = append(parts, t.XPBold.Sprintf("+%.0f XP", ce.ResourceData.XP))
			}
			if ce.ResourceData.Iron > 0 {
				parts = append(parts, t.IronBold.Sprintf("%s%d Iron", padIcon("⛏️"), ce.ResourceData.Iron))
			}
			if ce.ResourceData.Silver > 0 {
				parts = append(parts, t.SilverBold.Sprintf("%s%d Silver", padIcon("🪙"), ce.ResourceData.Silver))
			}
			if ce.ResourceData.Gold > 0 {
				parts = append(parts, t.GoldBold.Sprintf("%s%d Gold", padIcon("👑"), ce.ResourceData.Gold))
			}
			if ce.ResourceData.Ticket > 0 {
				parts = append(parts, t.TicketBold.Sprintf("%s%d Ticket", padIcon("🎟️"), ce.ResourceData.Ticket))
			}
			if ce.ResourceData.NightCrystal > 0 {
				parts = append(parts, t.PurpleBold.Sprintf("%s%d Night Crystal", padIcon("🔮"), ce.ResourceData.NightCrystal))
			}
			if ce.ResourceData.CompanionCrystal > 0 {
				parts = append(parts, t.PetBold.Sprintf("%s%d Companion Crystal", padIcon("💎"), ce.ResourceData.CompanionCrystal))
			}
			if ce.ResourceData.Gems.Earth > 0 {
				parts = append(parts, t.GreenBold.Sprintf("%s%d Earth Gem", padIcon("🪨"), ce.ResourceData.Gems.Earth))
			}
			if ce.ResourceData.Gems.Fire > 0 {
				parts = append(parts, t.RedBold.Sprintf("%s%d Fire Gem", padIcon("🔥"), ce.ResourceData.Gems.Fire))
			}
			if ce.ResourceData.Gems.Water > 0 {
				parts = append(parts, t.LightBlueBold.Sprintf("%s%d Water Gem", padIcon("💧"), ce.ResourceData.Gems.Water))
			}
			if ce.ResourceData.Gems.Wind > 0 {
				parts = append(parts, t.YellowBold.Sprintf("%s%d Wind Gem", padIcon("🌪️"), ce.ResourceData.Gems.Wind))
			}
			if len(parts) > 0 {
				return fmt.Sprintf("%s %s", t.GoldBold.Sprint("💰 Loot:"), strings.Join(parts, "  "))
			}
		}
		return t.GoldBold.Sprintf("💰 %s", ce.Message)

	case combat.EventSorcery:
		if ce.SorceryData != nil {
			sd := ce.SorceryData
			var spellColor *color.Color
			switch sd.School {
			case sorcery.Earth:
				spellColor = t.GreenBold
			case sorcery.Fire:
				spellColor = t.RedBold
			case sorcery.Water:
				spellColor = t.LightBlueBold
			case sorcery.Wind:
				spellColor = t.YellowBold
			default:
				spellColor = t.LavenderBold
			}

			casterStr := t.SneedBold.Sprint(sd.CasterName)
			if sd.IsEnemy {
				casterStr = t.MonsterBold.Sprint(sd.CasterName)
			}
			spellStr := spellColor.Sprint(sd.SpellName)
			iconStr := padIcon(sd.Icon)

			if sd.Damage > 0 {
				targetStr := t.MonsterBold.Sprint(sd.TargetName)
				if sd.IsEnemy {
					targetStr = t.SneedBold.Sprint(sd.TargetName)
				}
				hpLeft := max(0, sd.TargetHP)
				var strikeType string
				switch sd.School {
				case sorcery.Earth:
					strikeType = "earth strike"
				case sorcery.Fire:
					strikeType = "fire strike"
				case sorcery.Water:
					strikeType = "water strike"
				case sorcery.Wind:
					strikeType = "wind strike"
				default:
					strikeType = "arcane strike"
				}
				critNotification := ""
				if sd.IsCrit {
					critNotification = t.CritHit.Sprint("⚡ CRIT!") + " "
				}
				return fmt.Sprintf("%s%s%s %s %s%s %s%s %s %s",
					iconStr, t.OpenBracket, casterStr, t.Text.Sprint("→"), targetStr, t.CloseBracket,
					critNotification, spellStr, spellColor.Sprintf("%d %s", sd.Damage, strikeType),
					t.Text.Sprintf("(%s)", t.MaxHP.Sprintf("%d HP left", hpLeft)))
			} else if sd.Heal > 0 {
				critNotification := ""
				if sd.IsCrit {
					critNotification = t.CritHit.Sprint("⚡ CRIT!") + " "
				}
				return fmt.Sprintf("%s%s%s%s %scast %s! Restored %s %s",
					iconStr, t.OpenBracket, casterStr, t.CloseBracket,
					critNotification, spellStr, t.HealBold.Sprintf("+%d HP", sd.Heal),
					t.Text.Sprintf("(%s)", t.MaxHP.Sprintf("%d HP", max(0, sd.TargetHP))))
			} else if sd.IsHoT {
				return fmt.Sprintf("%s%s%s%s cast %s! %s",
					iconStr, t.OpenBracket, casterStr, t.CloseBracket,
					spellStr, spellColor.Sprint("Regenerating health over time!"))
			} else if sd.IsDoT {
				targetStr := t.MonsterBold.Sprint(sd.TargetName)
				if sd.IsEnemy {
					targetStr = t.SneedBold.Sprint(sd.TargetName)
				}
				return fmt.Sprintf("%s%s%s %s %s%s cast %s! %s",
					iconStr, t.OpenBracket, casterStr, t.Text.Sprint("→"), targetStr, t.CloseBracket,
					spellStr, spellColor.Sprint("Inflicted damage over time!"))
			} else if sd.BuffDesc != "" {
				return fmt.Sprintf("%s%s%s%s cast %s! %s",
					iconStr, t.OpenBracket, casterStr, t.CloseBracket,
					spellStr, spellColor.Sprint(sd.BuffDesc))
			}
		}
		return ce.Message

	case combat.EventStatusTick:
		if ce.SorceryData != nil {
			sd := ce.SorceryData
			var spellColor *color.Color
			switch sd.School {
			case sorcery.Earth:
				spellColor = t.GreenBold
			case sorcery.Fire:
				spellColor = t.RedBold
			case sorcery.Water:
				spellColor = t.LightBlueBold
			case sorcery.Wind:
				spellColor = t.YellowBold
			default:
				spellColor = t.LavenderBold
			}
			iconStr := padIcon(sd.Icon)
			if sd.IsHoT && sd.Heal > 0 {
				critNotification := ""
				if sd.IsCrit {
					critNotification = t.CritHit.Sprint("⚡ CRIT!") + " "
				}
				return fmt.Sprintf("%s%s%s%s %s%s %s",
					iconStr, t.OpenBracket, t.SneedBold.Sprint(sd.CasterName), t.CloseBracket,
					critNotification, t.HealBold.Sprintf("+%d HP", sd.Heal), t.Hint.Sprintf("(%s)", sd.SpellName))
			}
			if sd.IsDoT && sd.Damage > 0 {
				targetStr := t.MonsterBold.Sprint(sd.TargetName)
				if sd.IsEnemy {
					targetStr = t.SneedBold.Sprint(sd.TargetName)
				}
				hpLeft := max(0, sd.TargetHP)
				var dotType string
				switch sd.School {
				case sorcery.Earth:
					dotType = "poison dmg"
				case sorcery.Fire:
					dotType = "burn dmg"
				default:
					dotType = fmt.Sprintf("%s dmg", strings.ToLower(sd.School.String()))
				}
				critNotification := ""
				if sd.IsCrit {
					critNotification = t.CritHit.Sprint("⚡ CRIT!") + " "
				}
				return fmt.Sprintf("%s%s%s%s %s%s %s %s",
					iconStr, t.OpenBracket, targetStr, t.CloseBracket,
					critNotification, spellColor.Sprintf("%d %s", sd.Damage, dotType),
					t.Hint.Sprintf("(%s)", sd.SpellName),
					t.Text.Sprintf("(%s)", t.MaxHP.Sprintf("%d HP left", hpLeft)))
			}
		}
		return ce.Message

	case combat.EventDefeat:
		return t.Error.Sprintf("💀 DEFEAT: %s", ce.Message)

	case combat.EventZoneLevelUp:
		return t.Success.Sprintf("🌟 %s", ce.Message)

	case combat.EventPetLevelUp:
		return t.PetBold.Sprintf("🐾 %s", ce.Message)

	case combat.EventEncounter:
		enemyName := ""
		if ce.HitData != nil && ce.HitData.TargetName != "" {
			enemyName = ce.HitData.TargetName
		} else if strings.HasSuffix(ce.Message, " encountered!") {
			enemyName = strings.TrimSuffix(ce.Message, " encountered!")
			enemyName = strings.TrimPrefix(enemyName, "⚔️ ")
			enemyName = strings.TrimPrefix(enemyName, "👾 ")
		}
		if enemyName != "" {
			return fmt.Sprintf("%s%s %s",
				padIcon("⚔️"),
				t.MonsterBold.Sprint(enemyName),
				t.Combat.Sprint("encountered!"),
			)
		}
		return fmt.Sprintf("%s%s", padIcon("⚔️"), t.Combat.Sprint(ce.Message))

	default:
		return ce.Message
	}
}

// cleanLeadingIcon strips a leading icon (and any trailing whitespace) from msg if present,
// avoiding duplicate icons when the message payload already includes the icon.
func cleanLeadingIcon(msg, icon string) string {
	msg = strings.TrimPrefix(msg, icon)
	return strings.TrimSpace(msg)
}

// FormatLogEvent formats any game log event (combat or system) using consistent theme colors
func (t *Theme) FormatLogEvent(evt game.LogEvent) string {
	if evt.Type == game.LogSystem {
		lower := strings.ToLower(evt.SystemMsg)
		if strings.Contains(lower, "zone level up") {
			return t.Success.Sprintf("%s%s", padIcon("🌟"), cleanLeadingIcon(evt.SystemMsg, "🌟"))
		}
		if strings.Contains(lower, "pet level up") {
			return t.PetBold.Sprintf("%s%s", padIcon("🐾"), cleanLeadingIcon(evt.SystemMsg, "🐾"))
		}
		if strings.Contains(lower, "encountered") {
			return fmt.Sprintf("%s%s", padIcon("⚔️"), t.Combat.Sprint(cleanLeadingIcon(evt.SystemMsg, "⚔️")))
		}
		if strings.Contains(lower, "loot:") || strings.Contains(lower, "gained:") || strings.Contains(lower, "resource") {
			return t.GoldBold.Sprintf("%s%s", padIcon("💰"), cleanLeadingIcon(evt.SystemMsg, "💰"))
		}
		if strings.Contains(lower, "healed") || strings.Contains(lower, "restored") {
			return t.Heal.Sprintf("%s%s", padIcon("💚"), cleanLeadingIcon(evt.SystemMsg, "💚"))
		}
		if strings.Contains(lower, "remaining before revive") || strings.Contains(lower, "awaiting auto-healer") {
			return t.Hint.Sprintf("%s%s", padIcon("⏳"), cleanLeadingIcon(evt.SystemMsg, "⏳"))
		}
		if strings.Contains(lower, "saved") {
			return t.Hint.Sprintf("%s%s", padIcon("💾"), cleanLeadingIcon(evt.SystemMsg, "💾"))
		}
		if strings.Contains(lower, "ticket") || strings.Contains(lower, "bonus roll") {
			return t.TicketBold.Sprintf("%s%s", padIcon("🎟️"), cleanLeadingIcon(evt.SystemMsg, "🎟️"))
		}
		if strings.Contains(lower, "error") {
			return t.Error.Sprintf("%s%s", padIcon("⚠️"), cleanLeadingIcon(evt.SystemMsg, "⚠️"))
		}
		return t.Notify.Sprint(evt.SystemMsg)
	}

	return t.FormatCombatEvent(evt.CombatEvent)
}
