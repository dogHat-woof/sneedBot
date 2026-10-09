package ui

import (
	"strings"

	"sneeder/pkg/combat"
	"sneeder/pkg/player"
)

// FormatPlayerSummaryBar formats a compact status bar with level, HP, silver, tickets
func (t *Theme) FormatPlayerSummaryBar(pSnap player.Snapshot) string {
	lvl := t.TextBold.Sprintf("Lvl %d", pSnap.Level)
	hp := t.MaxHPBold.Sprintf("HP %d/%d", pSnap.HP, pSnap.MaxHP)
	silver := t.SilverBold.Sprintf("🪙 %d Silver", pSnap.Silver)
	tickets := t.LootBold.Sprintf("🎟️ %d Tickets", pSnap.Ticket)

	parts := []string{
		t.OpenBracket + lvl + t.CloseBracket,
		t.OpenBracket + hp + t.CloseBracket,
		t.OpenBracket + silver + t.CloseBracket,
		t.OpenBracket + tickets + t.CloseBracket,
	}
	return strings.Join(parts, "  ")
}

// FormatGameHomeMenu returns a formatted string block of the game home menu including recent battle outcome
func (t *Theme) FormatGameHomeMenu(version string, termWidth int, statusMsg string, outcome *combat.CombatEvent, pSnap player.Snapshot) string {
	labels := []string{"Start / Logs", "Quit"}
	keys := []string{"S", "Q"}

	var sb LineBuilder

	// Header
	sb.WriteLine(t.formatASCIIBlockCenter(sneedBotLogo(), termWidth))
	sb.WriteByte('\n')
	sb.WriteLine(t.formatTextCenter(t.FormatRainbow(version), termWidth))
	sb.WriteByte('\n')

	// Player Status Bar (if player initialized)
	if pSnap.Name != "" {
		sb.WriteLine(t.formatTextCenter(t.FormatPlayerSummaryBar(pSnap), termWidth))
		sb.WriteByte('\n')
	}

	// Recent Encounter Block (themed reusable event block)
	sb.WriteString(t.FormatOutcomeBlock(outcome, termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	// Menu controls
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(keys, labels), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.formatTextCenter(statusMsg, termWidth))
	} else {
		sb.WriteByte('\n')
	}
	sb.WriteString(t.inputFormatter(">>"))

	return strings.TrimRight(sb.String(), "\r\n")
}
