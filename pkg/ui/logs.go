// logs.go formats themed combat events, victory/defeat summary cards,
// and the scrollable live Log Viewer menu.

package ui

import (
	"fmt"
	"strings"

	"github.com/fatih/color"

	"sneeder/pkg/combat"
	"sneeder/pkg/game"
	"sneeder/pkg/player"
	"sneeder/pkg/sorcery"
)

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
			sb.WriteString("🐾 ")
			sb.WriteString(t.OpenBracket)
			sb.WriteString(t.PetBold.Sprint(hd.AttackerName))
			sb.WriteString(t.Text.Sprint(" → "))
			sb.WriteString(t.MonsterBold.Sprint(hd.TargetName))
			sb.WriteString(t.CloseBracket)
		} else if hd.IsEnemy {
			sb.WriteString("👾 ")
			sb.WriteString(t.OpenBracket)
			sb.WriteString(t.MonsterBold.Sprint(hd.AttackerName))
			sb.WriteString(t.Text.Sprint(" → "))
			sb.WriteString(t.SneedBold.Sprint(hd.TargetName))
			sb.WriteString(t.CloseBracket)
		} else {
			sb.WriteString("🗡️ ")
			sb.WriteString(t.OpenBracket)
			sb.WriteString(t.SneedBold.Sprint(hd.AttackerName))
			sb.WriteString(t.Text.Sprint(" → "))
			sb.WriteString(t.MonsterBold.Sprint(hd.TargetName))
			sb.WriteString(t.CloseBracket)
		}
		sb.WriteString(" ")
		if hd.IsDoubleHit && hd.IsCrit {
			sb.WriteString(t.DoubleHitBold.Sprint("⚔️ DOUBLE!"))
			sb.WriteString(" ")
			sb.WriteString(t.CritHit.Sprint("⚡ CRIT!"))
		} else if hd.IsDoubleHit {
			sb.WriteString(t.DoubleHitBold.Sprint("⚔️ DOUBLE HIT!"))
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
				sb.WriteString("🐾 💨 ")
				if hd.IsDoubleHit {
					sb.WriteString(t.DoubleHitBold.Sprint("[DOUBLE] "))
				}
				sb.WriteString(t.PetBold.Sprint(hd.AttackerName))
			} else if hd.IsEnemy {
				sb.WriteString("👾 💨 ")
				if hd.IsDoubleHit {
					sb.WriteString(t.DoubleHitBold.Sprint("[DOUBLE] "))
				}
				sb.WriteString(t.MonsterBold.Sprint(hd.AttackerName))
			} else {
				sb.WriteString("🗡️ 💨 ")
				if hd.IsDoubleHit {
					sb.WriteString(t.DoubleHitBold.Sprint("[DOUBLE] "))
				}
				sb.WriteString(t.SneedBold.Sprint(hd.AttackerName))
			}
			sb.WriteString(" ")
			sb.WriteString(t.MissedHit.Sprint("missed!"))
			return sb.String()
		}
		return t.MissedHit.Sprintf("💨 %s", ce.Message)

	case combat.EventVictory:
		msg := ce.Message
		if strings.HasPrefix(msg, "★ VICTORY: ") {
			msg = strings.TrimPrefix(msg, "★ VICTORY: ")
		} else if strings.HasPrefix(msg, "VICTORY: ") {
			msg = strings.TrimPrefix(msg, "VICTORY: ")
		}
		if strings.HasSuffix(msg, " Defeated!") {
			enemyName := strings.TrimSuffix(msg, " Defeated!")
			return fmt.Sprintf("%s %s %s",
				t.VictoryBold.Sprint("★ VICTORY:"),
				t.MonsterBold.Sprint(enemyName),
				t.VictoryBold.Sprint("Defeated!"),
			)
		}
		return t.VictoryBold.Sprintf("★ VICTORY: %s", msg)

	case combat.EventResource:
		if ce.ResourceData != nil {
			var parts []string
			if ce.ResourceData.XP > 0 {
				parts = append(parts, t.XPBold.Sprintf("+%.0f XP", ce.ResourceData.XP))
			}
			if ce.ResourceData.Iron > 0 {
				parts = append(parts, t.IronBold.Sprintf("⛏️ %d Iron", ce.ResourceData.Iron))
			}
			if ce.ResourceData.Silver > 0 {
				parts = append(parts, t.SilverBold.Sprintf("🪙 %d Silver", ce.ResourceData.Silver))
			}
			if ce.ResourceData.Gold > 0 {
				parts = append(parts, t.GoldBold.Sprintf("👑 %d Gold", ce.ResourceData.Gold))
			}
			if ce.ResourceData.Ticket > 0 {
				parts = append(parts, t.TicketBold.Sprintf("🎟️ %d Ticket", ce.ResourceData.Ticket))
			}
			if ce.ResourceData.Gems.Earth > 0 {
				parts = append(parts, t.GreenBold.Sprintf("🪨 %d Earth Gem", ce.ResourceData.Gems.Earth))
			}
			if ce.ResourceData.Gems.Fire > 0 {
				parts = append(parts, t.RedBold.Sprintf("🔥 %d Fire Gem", ce.ResourceData.Gems.Fire))
			}
			if ce.ResourceData.Gems.Water > 0 {
				parts = append(parts, t.LightBlueBold.Sprintf("💧 %d Water Gem", ce.ResourceData.Gems.Water))
			}
			if ce.ResourceData.Gems.Wind > 0 {
				parts = append(parts, t.YellowBold.Sprintf("🌪️ %d Wind Gem", ce.ResourceData.Gems.Wind))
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

			if sd.Damage > 0 {
				targetStr := t.MonsterBold.Sprint(sd.TargetName)
				if sd.IsEnemy {
					targetStr = t.SneedBold.Sprint(sd.TargetName)
				}
				hpLeft := max(0, sd.TargetHP)
				return fmt.Sprintf("%s %s%s %s %s%s %s %s %s",
					sd.Icon, t.OpenBracket, casterStr, t.Text.Sprint("→"), targetStr, t.CloseBracket,
					spellStr, t.MinHitBold.Sprintf("%d magic dmg", sd.Damage),
					t.Text.Sprintf("(%s)", t.MaxHP.Sprintf("%d HP left", hpLeft)))
			} else if sd.Heal > 0 {
				return fmt.Sprintf("%s %s%s%s cast %s! Restored %s %s",
					sd.Icon, t.OpenBracket, casterStr, t.CloseBracket,
					spellStr, t.HealBold.Sprintf("+%d HP", sd.Heal),
					t.Text.Sprintf("(%s)", t.MaxHP.Sprintf("%d HP", max(0, sd.TargetHP))))
			} else if sd.IsHoT {
				return fmt.Sprintf("%s %s%s%s cast %s! %s",
					sd.Icon, t.OpenBracket, casterStr, t.CloseBracket,
					spellStr, spellColor.Sprint("Regenerating health over time!"))
			} else if sd.IsDoT {
				targetStr := t.MonsterBold.Sprint(sd.TargetName)
				if sd.IsEnemy {
					targetStr = t.SneedBold.Sprint(sd.TargetName)
				}
				return fmt.Sprintf("%s %s%s %s %s%s cast %s! %s",
					sd.Icon, t.OpenBracket, casterStr, t.Text.Sprint("→"), targetStr, t.CloseBracket,
					spellStr, spellColor.Sprint("Inflicted damage over time!"))
			} else if sd.BuffDesc != "" {
				return fmt.Sprintf("%s %s%s%s cast %s! %s",
					sd.Icon, t.OpenBracket, casterStr, t.CloseBracket,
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
			if sd.IsHoT && sd.Heal > 0 {
				return fmt.Sprintf("%s %s%s%s %s %s",
					sd.Icon, t.OpenBracket, t.SneedBold.Sprint(sd.CasterName), t.CloseBracket,
					t.HealBold.Sprintf("+%d HP", sd.Heal), t.Hint.Sprintf("(%s)", sd.SpellName))
			}
			if sd.IsDoT && sd.Damage > 0 {
				targetStr := t.MonsterBold.Sprint(sd.TargetName)
				if sd.IsEnemy {
					targetStr = t.SneedBold.Sprint(sd.TargetName)
				}
				hpLeft := max(0, sd.TargetHP)
				return fmt.Sprintf("%s %s%s%s %s %s %s",
					sd.Icon, t.OpenBracket, targetStr, t.CloseBracket,
					spellColor.Sprintf("%d %s dmg", sd.Damage, sd.School),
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

	default:
		return ce.Message
	}
}

// FormatLogEvent formats any game log event (combat or system) using consistent theme colors
func (t *Theme) FormatLogEvent(evt game.LogEvent) string {
	if evt.Type == game.LogSystem {
		lower := strings.ToLower(evt.SystemMsg)
		if strings.Contains(lower, "zone level up") {
			return t.Success.Sprintf("🌟 %s", evt.SystemMsg)
		}
		if strings.Contains(lower, "pet level up") {
			return t.PetBold.Sprintf("🐾 %s", evt.SystemMsg)
		}
		if strings.Contains(lower, "loot:") || strings.Contains(lower, "gained:") || strings.Contains(lower, "resource") {
			return t.GoldBold.Sprintf("💰 %s", evt.SystemMsg)
		}
		if strings.Contains(lower, "healed") || strings.Contains(lower, "restored") {
			return t.Heal.Sprintf("💚 %s", evt.SystemMsg)
		}
		if strings.Contains(lower, "remaining before revive") || strings.Contains(lower, "awaiting auto-healer") {
			return t.Hint.Sprintf("⏳ %s", evt.SystemMsg)
		}
		if strings.Contains(lower, "saved") {
			return t.Hint.Sprintf("💾 %s", evt.SystemMsg)
		}
		if strings.Contains(lower, "ticket") || strings.Contains(lower, "bonus roll") {
			return t.TicketBold.Sprintf("🎟️ %s", evt.SystemMsg)
		}
		if strings.Contains(lower, "error") {
			return t.Error.Sprintf("⚠️ %s", evt.SystemMsg)
		}
		return t.Notify.Sprint(evt.SystemMsg)
	}

	return t.FormatCombatEvent(evt.CombatEvent)
}

// FormatOutcomeBlock formats the most recent battle outcome into a reusable themed framed block
func (t *Theme) FormatOutcomeBlock(outcome *combat.CombatEvent, termWidth int) string {
	boxWidth := min(termWidth-4, 84)
	if boxWidth < 24 {
		boxWidth = termWidth
	}

	var content string
	if outcome == nil {
		content = t.Hint.Sprint("⚔️  Auto-combat active... awaiting first encounter")
	} else {
		content = t.FormatCombatEvent(outcome)
	}

	card := t.FrameBlock("Recent Encounter", []string{t.formatTextCenter(content, boxWidth-4)}, boxWidth, 3, t.AltTextBold)
	var sb LineBuilder
	for _, l := range card {
		sb.WriteLine(t.formatTextCenter(l, termWidth))
	}
	return sb.String()
}

// FormatRecentOutcomesBlock formats a list of recent victory/defeat events into a reusable themed framed block
func (t *Theme) FormatRecentOutcomesBlock(outcomes []combat.CombatEvent, termWidth int) string {
	boxWidth := min(termWidth-4, 84)
	if boxWidth < 24 {
		boxWidth = termWidth
	}

	var lines []string
	if len(outcomes) == 0 {
		lines = []string{t.formatTextCenter(t.Hint.Sprint("⚔️  Auto-combat active... awaiting encounter results"), boxWidth-4)}
	} else {
		for _, o := range outcomes {
			lines = append(lines, t.formatTextCenter(t.FormatCombatEvent(&o), boxWidth-4))
		}
	}

	card := t.FrameBlock("Recent Encounters", lines, boxWidth, len(lines)+2, t.AltTextBold)
	var sb LineBuilder
	for _, l := range card {
		sb.WriteLine(t.formatTextCenter(l, termWidth))
	}
	return sb.String()
}

// FormatLogViewerMenu returns a formatted block padded to fit the terminal height exactly.
func (t *Theme) FormatLogViewerMenu(version string, termWidth int, logs []string, maxLogs int, pSnap player.Snapshot) string {
	keys := []string{"U", "Z", "S", "P", "C", "H", "qa"}
	labels := []string{"Upgrades", "Zones", "Stats", "Pets", "Config", "Help", "Quit"}

	var sb LineBuilder

	// Header
	sb.WriteLine(t.formatASCIIBlockCenter(sneedBotLogo(), termWidth))
	sb.WriteByte('\n')
	sb.WriteLine(t.formatTextCenter(t.FormatRainbow(version), termWidth))
	sb.WriteByte('\n')

	// Logs Section
	displayCount := len(logs)
	if displayCount == 0 {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Logs pending... Waiting for combat events"), termWidth))
		// Pad remaining space
		for i := 1; i < maxLogs; i++ {
			sb.WriteByte('\n')
		}
	} else {
		for _, log := range logs {
			sb.WriteLine(t.formatTextCenter(log, termWidth))
		}
		// Pad empty lines if logs haven't filled maxLogs yet
		for i := displayCount; i < maxLogs; i++ {
			sb.WriteByte('\n')
		}
	}

	// Footer
	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(keys, labels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	sb.WriteString(t.inputFormatter(">>"))

	return strings.TrimRight(sb.String(), "\r\n")
}
