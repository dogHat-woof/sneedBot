// home.go formats the main Game Home dashboard, recent encounter outcomes,
// and responsive multi-row status/currency badges.

package ui

import (
	"slices"
	"strings"

	"sneeder/pkg/combat"
	"sneeder/pkg/player"
	"sneeder/pkg/renderer"
	"sneeder/pkg/zone"
)

// wrapBadgesToLines packs badges into lines where each line's visual width does not exceed maxLineWidth
func wrapBadgesToLines(badges []string, maxLineWidth int) []string {
	var lines []string
	var current []string
	currentLen := 0

	for _, b := range badges {
		w := renderer.VisibleLen(b)
		switch {
		case len(current) == 0:
			current = append(current, b)
			currentLen = w
		case currentLen+2+w <= maxLineWidth:
			current = append(current, b)
			currentLen += 2 + w
		default:
			lines = append(lines, strings.Join(current, "  "))
			current = []string{b}
			currentLen = w
		}
	}
	if len(current) > 0 {
		lines = append(lines, strings.Join(current, "  "))
	}
	return lines
}

// FormatPlayerSummaryBlock formats a multi-line, auto-wrapping, centered player status & resources block
func (t *Theme) FormatPlayerSummaryBlock(pSnap player.Snapshot, termWidth int) string {
	if pSnap.Name == "" {
		return ""
	}

	reqXP := int64(player.RequiredXP(pSnap.Level))
	statBadges := []string{
		t.OpenBracket + t.TextBold.Sprintf("Lvl %d", pSnap.Level) + t.CloseBracket,
		t.OpenBracket + t.MaxHPBold.Sprintf("HP %d/%d", pSnap.HP, pSnap.MaxHP) + t.CloseBracket,
		t.OpenBracket + t.XPBold.Sprintf("XP %d/%d", int64(pSnap.XP), reqXP) + t.CloseBracket,
	}

	resBadges := []string{
		t.OpenBracket + t.IronBold.Sprintf("⛏️ %d Iron", pSnap.Iron) + t.CloseBracket,
		t.OpenBracket + t.SilverBold.Sprintf("🪙 %d Silver", pSnap.Silver) + t.CloseBracket,
		t.OpenBracket + t.GoldBold.Sprintf("👑 %d Gold", pSnap.Gold) + t.CloseBracket,
		t.OpenBracket + t.TicketBold.Sprintf("🎟️ %d Tickets", pSnap.Ticket) + t.CloseBracket,
	}

	allBadges := slices.Concat(statBadges, resBadges)
	allSingleLine := strings.Join(allBadges, "  ")

	maxLineWidth := max(20, termWidth-4)

	var lines []string
	if renderer.VisibleLen(allSingleLine) <= maxLineWidth {
		lines = []string{allSingleLine}
	} else {
		lines = append(lines, wrapBadgesToLines(statBadges, maxLineWidth)...)
		lines = append(lines, wrapBadgesToLines(resBadges, maxLineWidth)...)
	}

	var sb LineBuilder
	for _, l := range lines {
		sb.WriteLine(t.formatTextCenter(l, termWidth))
	}
	return sb.String()
}

// FormatPlayerSummaryBar formats a compact status bar with level, HP, XP, iron, silver, gold, tickets
func (t *Theme) FormatPlayerSummaryBar(pSnap player.Snapshot) string {
	lvl := t.TextBold.Sprintf("Lvl %d", pSnap.Level)
	hp := t.MaxHPBold.Sprintf("HP %d/%d", pSnap.HP, pSnap.MaxHP)
	reqXP := int64(player.RequiredXP(pSnap.Level))
	xp := t.XPBold.Sprintf("XP %d/%d", int64(pSnap.XP), reqXP)
	iron := t.IronBold.Sprintf("⛏️ %d Iron", pSnap.Iron)
	silver := t.SilverBold.Sprintf("🪙 %d Silver", pSnap.Silver)
	gold := t.GoldBold.Sprintf("👑 %d Gold", pSnap.Gold)
	tickets := t.TicketBold.Sprintf("🎟️ %d Tickets", pSnap.Ticket)

	parts := []string{
		t.OpenBracket + lvl + t.CloseBracket,
		t.OpenBracket + hp + t.CloseBracket,
		t.OpenBracket + xp + t.CloseBracket,
		t.OpenBracket + iron + t.CloseBracket,
		t.OpenBracket + silver + t.CloseBracket,
		t.OpenBracket + gold + t.CloseBracket,
		t.OpenBracket + tickets + t.CloseBracket,
	}
	return strings.Join(parts, "  ")
}

// FormatGameHomeMenu returns a formatted string block of the game home menu including recent battle outcome
func (t *Theme) FormatGameHomeMenu(version string, termWidth int, statusMsg string, outcome *combat.CombatEvent, pSnap player.Snapshot) string {
	labels := []string{"Logs", "Upgrades", "Zones", "Stats", "Themes", "Quit"}
	keys := []string{"L", "U", "Z", "S", "C", "qa"}

	var sb LineBuilder

	// Header
	sb.WriteLine(t.formatASCIIBlockCenter(sneedBotLogo(), termWidth))
	sb.WriteByte('\n')
	sb.WriteLine(t.formatTextCenter(t.FormatRainbow(version), termWidth))
	sb.WriteByte('\n')

	// Player Status Bar (if player initialized)
	if pSnap.Name != "" {
		sb.WriteString(t.FormatPlayerSummaryBlock(pSnap, termWidth))
		sb.WriteByte('\n')

		zInfo, ok := zone.GetZoneInfo(pSnap.CurrentZone)
		zoneName := "Unknown Zone"
		if ok {
			zoneName = zInfo.Name
		}
		zoneLine := t.AltTextBold.Sprint("Zone: ") + t.TextBold.Sprint(zoneName)
		sb.WriteLine(t.formatTextCenter(t.OpenBracket+zoneLine+t.CloseBracket, termWidth))
		sb.WriteByte('\n')
	}

	// Recent Encounter Block (themed reusable event block)
	sb.WriteString(t.FormatOutcomeBlock(outcome, termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	// Menu controls
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(keys, labels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else {
		sb.WriteByte('\n')
	}
	sb.WriteString(t.inputFormatter(">>"))

	return strings.TrimRight(sb.String(), "\r\n")
}
