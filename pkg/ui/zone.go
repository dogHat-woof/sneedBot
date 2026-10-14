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
		keys = []string{travelKey, "L", "U", "S", "C", "H", "Esc"}
		labels = []string{"Travel", "Logs", "Upgrades", "Stats", "Themes", "Help", "Back"}
	} else {
		keys = []string{"L", "U", "S", "C", "H", "Esc"}
		labels = []string{"Logs", "Upgrades", "Stats", "Themes", "Help", "Back"}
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

	// Zones Section Header
	sb.WriteLine(t.formatRainbowHeader("World Zones", termWidth))

	type zoneRow struct {
		titleLine string
		descLine  string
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

		visTitle := renderer.VisibleLen(titleLine)
		visDesc := renderer.VisibleLen(descLine)
		maxWidth = max(maxWidth, visTitle, visDesc)

		rows = append(rows, zoneRow{titleLine: titleLine, descLine: descLine})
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
			sb.WriteByte('\n')
		}
	}

	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(keys, labels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.formatTextCenter(statusMsg, termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Enter a zone number to travel"), termWidth))
	}
	sb.WriteString(t.inputFormatter(">>"))

	return strings.TrimRight(sb.String(), "\r\n")
}
