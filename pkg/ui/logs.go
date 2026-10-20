// logs.go formats themed combat events, victory/defeat summary cards,
// and the scrollable live Log Viewer menu.

package ui

import (
	"strings"
	"time"

	"sneeder/pkg/combat"
	"sneeder/pkg/game"
	"sneeder/pkg/player"
	"sneeder/pkg/renderer"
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
		return t.Success.Sprintf("★ VICTORY: %s", ce.Message)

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
			return t.LootBold.Sprintf("🎟️ %s", evt.SystemMsg)
		}
		if strings.Contains(lower, "error") {
			return t.Error.Sprintf("⚠️ %s", evt.SystemMsg)
		}
		return t.Notify.Sprint(evt.SystemMsg)
	}

	return t.FormatCombatEvent(evt.CombatEvent)
}

// FormatOutcomeBlock formats the most recent battle outcome into a reusable themed block
func (t *Theme) FormatOutcomeBlock(outcome *combat.CombatEvent, termWidth int) string {
	var sb LineBuilder

	header := t.formatRainbowHeader("Recent Encounter", termWidth)
	sb.WriteLine(header)

	if outcome == nil {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("⚔️  Auto-combat active... awaiting first encounter"), termWidth))
	} else {
		msg := t.FormatCombatEvent(outcome)
		sb.WriteLine(t.formatTextCenter(msg, termWidth))
	}

	return sb.String()
}

// FormatRecentOutcomesBlock formats a list of recent victory/defeat events into a reusable themed block
func (t *Theme) FormatRecentOutcomesBlock(outcomes []combat.CombatEvent, termWidth int) string {
	var sb LineBuilder

	header := t.formatRainbowHeader("Recent Encounters", termWidth)
	sb.WriteLine(header)

	if len(outcomes) == 0 {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("⚔️  Auto-combat active... awaiting encounter results"), termWidth))
	} else {
		for _, o := range outcomes {
			sb.WriteLine(t.formatTextCenter(t.FormatCombatEvent(&o), termWidth))
		}
	}

	return sb.String()
}

var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// FormatAutoSaveBadge returns a styled ASCII spinning badge or success stamp for the top display.
func (t *Theme) FormatAutoSaveBadge(status game.AutoSaveStatus, frame int) string {
	switch status.State {
	case game.AutoSaveSaving:
		spin := spinnerFrames[frame%len(spinnerFrames)]
		return t.Highlight.Sprintf("💾 %s Saving...", spin)
	case game.AutoSaveSuccess:
		if !status.LastSaved.IsZero() && time.Since(status.LastSaved) < 3*time.Second {
			return t.Success.Sprintf("💾 [Saved %s ✔]", status.LastSaved.Format("15:04:05"))
		}
		if !status.LastSaved.IsZero() {
			return t.Hint.Sprintf("💾 Saved %s", status.LastSaved.Format("15:04:05"))
		}
		return t.Hint.Sprint("💾 Autosave Ready")
	case game.AutoSaveError:
		return t.Error.Sprintf("💾 ✖ Save Error: %s", status.ErrMessage)
	default:
		if !status.LastSaved.IsZero() {
			return t.Hint.Sprintf("💾 Saved %s", status.LastSaved.Format("15:04:05"))
		}
		return t.Hint.Sprint("💾 Autosave Active")
	}
}

// FormatLogViewerMenu returns a formatted block padded to fit the terminal height exactly.
func (t *Theme) FormatLogViewerMenu(version string, termWidth int, logs []string, maxLogs int, pSnap player.Snapshot, autoSaveBadge ...string) string {
	keys := []string{"U", "Z", "S", "P", "C", "H", "qa"}
	labels := []string{"Upgrades", "Zones", "Stats", "Pets", "Config", "Help", "Quit"}

	var sb LineBuilder

	// Header
	sb.WriteLine(t.formatASCIIBlockCenter(sneedBotLogo(), termWidth))
	sb.WriteByte('\n')

	versionStr := t.FormatRainbow(version)
	badge := ""
	if len(autoSaveBadge) > 0 && autoSaveBadge[0] != "" {
		badge = autoSaveBadge[0]
	}

	if badge != "" {
		headerLine := versionStr + "   " + badge
		if renderer.VisibleLen(headerLine) <= max(20, termWidth-4) {
			sb.WriteLine(t.formatTextCenter(headerLine, termWidth))
		} else {
			sb.WriteLine(t.formatTextCenter(versionStr, termWidth))
			sb.WriteLine(t.formatTextCenter(badge, termWidth))
		}
	} else {
		sb.WriteLine(t.formatTextCenter(versionStr, termWidth))
	}
	sb.WriteByte('\n')

	// Player Status Bar (if player initialized)
	if pSnap.Name != "" {
		sb.WriteString(t.FormatPlayerSummaryBlock(pSnap, termWidth))
		sb.WriteByte('\n')
	}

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
