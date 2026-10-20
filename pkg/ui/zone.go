// zone.go formats the world zones travel menu, presenting level requirements,
// unlocked locations, and current zone status indicators.

package ui

import (
	"fmt"
	"strings"

	"sneeder/pkg/player"
	"sneeder/pkg/renderer"
	"sneeder/pkg/zone"
)

// FormatZoneMenu returns a formatted string block of the world zones menu
func (t *Theme) FormatZoneMenu(version string, termWidth int, statusMsg string, pSnap player.Snapshot, availableZones []zone.ZoneInfo) string {
	numZones := len(availableZones)
	var travelKey string
	if numZones == 1 {
		travelKey = "1"
	} else if numZones > 1 {
		travelKey = fmt.Sprintf("1-%d", numZones)
	}

	var keys []string
	var labels []string
	if travelKey != "" {
		keys = []string{travelKey, "B", "L", "U", "S", "P", "C", "H", "Esc"}
		labels = []string{"Travel", "Bestiary", "Logs", "Upgrades", "Stats", "Pets", "Themes", "Help", "Back"}
	} else {
		keys = []string{"B", "L", "U", "S", "P", "C", "H", "Esc"}
		labels = []string{"Bestiary", "Logs", "Upgrades", "Stats", "Pets", "Themes", "Help", "Back"}
	}

	var sb LineBuilder

	// Header
	sb.WriteLine(t.formatASCIIBlockCenter(sneedBotLogo(), termWidth))
	sb.WriteByte('\n')
	sb.WriteLine(t.formatTextCenter(t.FormatRainbow(version), termWidth))
	sb.WriteByte('\n')

	// Player Status Bar
	if pSnap.Name != "" {
		sb.WriteString(t.FormatPlayerSummaryBlock(pSnap, termWidth))
		sb.WriteByte('\n')
	}

	// Zones Section Header & Cross-Nav Tab
	sb.WriteLine(t.formatRainbowHeader("🗺️ World Zones & Bestiary", termWidth))
	tabBar := t.Highlight.Sprint("[Z] World Zones (Active)") + "    " + t.Hint.Sprint("[B] Monster Bestiary")
	sb.WriteLine(t.formatTextCenter(tabBar, termWidth))
	sb.WriteByte('\n')

	type zoneRow struct {
		titleLine string
		descLine  string
		progLine  string
	}
	var rows []zoneRow
	maxWidth := 0

	for i, z := range availableZones {
		keyBadge := t.OpenBracket + t.ID.Sprintf("%d", i+1) + t.CloseBracket
		nameBadge := t.TextBold.Sprint(z.Name)
		lvlBadge := t.Hint.Sprintf("(Lvl %d+)", z.MinLevel)

		var activeBadge string
		if z.ID == pSnap.CurrentZone {
			activeBadge = "  " + t.Success.Sprint("★ ACTIVE")
		}

		titleLine := fmt.Sprintf("%s %s %s%s", keyBadge, nameBadge, lvlBadge, activeBadge)
		descLine := "    " + t.TextItalic.Sprint(z.Description)

		prog := pSnap.GetZoneProgress(z.ID)
		bonusPct := player.ZoneBonusPercent(prog.Level) * 100.0

		var progLine string
		if prog.Level >= player.MaxZoneLevel {
			progLine = fmt.Sprintf("    %s  %s",
				t.Gold.Sprint("★ Mastered (Lvl 99)"),
				t.Success.Sprintf("+%.1f%% XP & Drops", bonusPct),
			)
		} else if termWidth < 65 {
			reqXP := player.RequiredZoneXP(prog.Level)
			pct := (prog.XP / reqXP) * 100.0
			progLine = fmt.Sprintf("    %s %s  %s  %s",
				t.Hint.Sprint("Mastery:"),
				t.TextBold.Sprintf("Lvl %d", prog.Level),
				t.XP.Sprintf("%.0f/%.0f (%.0f%%)", prog.XP, reqXP, pct),
				t.Success.Sprintf("+%.1f%% Buff", bonusPct),
			)
		} else {
			reqXP := player.RequiredZoneXP(prog.Level)
			pct := (prog.XP / reqXP) * 100.0
			progLine = fmt.Sprintf("    %s %s  %s %s  %s %s",
				t.Hint.Sprint("Mastery:"),
				t.TextBold.Sprintf("Lvl %d/%d", prog.Level, player.MaxZoneLevel),
				t.Hint.Sprint("XP:"),
				t.XP.Sprintf("%.0f/%.0f (%.1f%%)", prog.XP, reqXP, pct),
				t.Hint.Sprint("Buff:"),
				t.Success.Sprintf("+%.1f%% XP & Drops", bonusPct),
			)
		}

		visTitle := renderer.VisibleLen(titleLine)
		visDesc := renderer.VisibleLen(descLine)
		visProg := renderer.VisibleLen(progLine)
		maxWidth = max(maxWidth, visTitle, visDesc, visProg)

		rows = append(rows, zoneRow{titleLine: titleLine, descLine: descLine, progLine: progLine})
	}

	// Calculate left indent for center alignment
	leftPaddingLen := max(0, (termWidth-maxWidth)/2)
	leftIndent := strings.Repeat(" ", leftPaddingLen)

	if len(rows) == 0 {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("No zones currently available."), termWidth))
	} else {
		for _, r := range rows {
			sb.WriteLine(leftIndent + r.titleLine)
			sb.WriteLine(leftIndent + r.descLine)
			sb.WriteLine(leftIndent + r.progLine)
			sb.WriteByte('\n')
		}
	}

	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(keys, labels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Enter a zone number to travel"), termWidth))
	}
	sb.WriteString(t.inputFormatter(">>"))

	return strings.TrimRight(sb.String(), "\r\n")
}
