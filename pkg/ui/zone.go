// zone.go formats the world zones travel menu, presenting level requirements,
// unlocked locations, and current zone status indicators.

package ui

import (
	"fmt"
	"strings"

	"sneeder/pkg/player"
	"sneeder/pkg/renderer"
	"sneeder/pkg/sorcery"
	"sneeder/pkg/zone"
)

// formatZoneGemBadge formats the prevalent spell gem emoji(s) for a zone's title line.
func formatZoneGemBadge(schools []sorcery.Element, hasTrailing bool) string {
	if len(schools) == 0 {
		return ""
	}
	var sb strings.Builder
	sb.WriteByte(' ')
	for idx, el := range schools {
		icon := el.Icon()
		if idx < len(schools)-1 {
			sb.WriteString(padIcon(icon))
		} else if hasTrailing && renderer.EmojiWidth() > 1 && renderer.VisibleLen(icon) == 1 {
			sb.WriteString(icon + " ")
		} else {
			sb.WriteString(icon)
		}
	}
	return sb.String()
}

// renderZoneEntry formats a single zone's title, description, and mastery progress for card display.
func (t *Theme) renderZoneEntry(z zone.ZoneInfo, i, selectedIdx int, pSnap player.Snapshot, contentWidth int) []string {
	var lines []string
	cursor := "  "
	actionTag := ""
	if i == selectedIdx {
		cursor = t.LightBlueBold.Sprint("► ")
		if z.ID == pSnap.CurrentZone {
			actionTag = " " + t.Success.Sprint("[ Active ]")
		} else {
			actionTag = " " + t.LightBlueBold.Sprint("[ Enter: Travel ]")
		}
	}

	nameBadge := t.TextBold.Sprint(z.Name)
	var lvlBadge string
	if z.ID == zone.EnigmaticAbysm {
		lvlBadge = " " + t.Hint.Sprintf("(Lvl %d+)", z.MinLevel)
	}

	var activeBadge string
	if z.ID == pSnap.CurrentZone {
		if contentWidth >= 56 || actionTag == "" {
			activeBadge = "  " + t.Success.Sprint("★ ACTIVE")
		}
	}

	hasTrailing := lvlBadge != "" || activeBadge != "" || actionTag != ""
	gemBadge := formatZoneGemBadge(z.ID.GemSchools(), hasTrailing)

	titleLine := fmt.Sprintf("%s%s%s%s%s%s", cursor, nameBadge, gemBadge, lvlBadge, activeBadge, actionTag)
	if renderer.VisibleLen(titleLine) > contentWidth && i == selectedIdx {
		if z.ID != pSnap.CurrentZone {
			actionTag = " " + t.LightBlueBold.Sprint("[ Travel ]")
		} else if activeBadge != "" {
			activeBadge = ""
			hasTrailing = lvlBadge != "" || actionTag != ""
			gemBadge = formatZoneGemBadge(z.ID.GemSchools(), hasTrailing)
		}
		titleLine = fmt.Sprintf("%s%s%s%s%s%s", cursor, nameBadge, gemBadge, lvlBadge, activeBadge, actionTag)
	}
	lines = append(lines, titleLine)

	// Description lines: auto-wrap to prevent clipping on smaller widths
	availDescWidth := max(20, contentWidth-4)
	if renderer.VisibleLen("    "+z.Description) <= contentWidth {
		lines = append(lines, "    "+t.TextItalic.Sprint(z.Description))
	} else {
		for _, wl := range wrapWords(z.Description, availDescWidth) {
			lines = append(lines, "    "+t.TextItalic.Sprint(wl))
		}
	}

	prog := pSnap.GetZoneProgress(z.ID)
	bonusPct := player.ZoneBonusPercent(prog.Level) * 100.0
	ratMult := player.ZoneRatMultiplier(prog.Level)

	if prog.Level >= player.MaxZoneLevel {
		masterBadge := t.Gold.Sprint("★ Mastered (Lvl 99)")
		buffText := t.Success.Sprintf("+%.1f%% XP & Drops (%.2fx Rare/Rats)", bonusPct, ratMult)
		singleLine := fmt.Sprintf("    %s  %s", masterBadge, buffText)
		if renderer.VisibleLen(singleLine) <= contentWidth {
			lines = append(lines, singleLine)
		} else {
			lines = append(lines, "    "+masterBadge)
			lines = append(lines, "      "+t.Hint.Sprint("Buffs: ")+buffText)
		}
	} else {
		reqXP := player.RequiredZoneXP(prog.Level)
		pct := (prog.XP / reqXP) * 100.0

		singleLine := fmt.Sprintf("    %s %s  %s %s  %s %s",
			t.Hint.Sprint("Mastery:"),
			t.TextBold.Sprintf("Lvl %d/%d", prog.Level, player.MaxZoneLevel),
			t.Hint.Sprint("XP:"),
			t.XP.Sprintf("%.0f/%.0f (%.1f%%)", prog.XP, reqXP, pct),
			t.Hint.Sprint("Buff:"),
			t.Success.Sprintf("+%.1f%% XP & Drops (%.2fx Rare/Rats)", bonusPct, ratMult),
		)

		if renderer.VisibleLen(singleLine) <= contentWidth {
			lines = append(lines, singleLine)
		} else {
			var line1 string
			if contentWidth >= 48 {
				line1 = fmt.Sprintf("    %s %s    %s %s",
					t.Hint.Sprint("Mastery:"),
					t.TextBold.Sprintf("Lvl %d/%d", prog.Level, player.MaxZoneLevel),
					t.Hint.Sprint("XP:"),
					t.XP.Sprintf("%.0f/%.0f (%.1f%%)", prog.XP, reqXP, pct),
				)
			} else {
				line1 = fmt.Sprintf("    %s %s  %s",
					t.Hint.Sprint("Mastery:"),
					t.TextBold.Sprintf("Lvl %d", prog.Level),
					t.XP.Sprintf("%.0f/%.0f (%.0f%%)", prog.XP, reqXP, pct),
				)
			}

			line2 := fmt.Sprintf("      %s %s",
				t.Hint.Sprint("Buffs:"),
				t.Success.Sprintf("+%.1f%% XP & Drops (%.2fx Rare/Rats)", bonusPct, ratMult),
			)
			lines = append(lines, line1, line2)
		}
	}
	return lines
}

// FormatZoneMenu returns a formatted string block of the world zones menu
// inside the modern framed box styling with interactive arrow navigation and unique thematic borders.
func (t *Theme) FormatZoneMenu(version string, termWidth int, statusMsg string, pSnap player.Snapshot, availableZones []zone.ZoneInfo, optArgs ...int) string {
	numZones := len(availableZones)

	selectedIdx := -1
	if len(optArgs) > 0 {
		selectedIdx = optArgs[0]
	}
	termHeight := 0
	if len(optArgs) > 1 {
		termHeight = optArgs[1]
	}

	var keys []string
	var labels []string
	if numZones > 0 {
		keys = []string{"↑/↓", "Enter", "Esc", "qa"}
		labels = []string{"Select", "Travel", "Back", "Quit"}
	} else {
		keys = []string{"Esc", "qa"}
		labels = []string{"Back", "Quit"}
	}

	var sb LineBuilder
	sb.Grow(4096)

	// Header
	sb.WriteLine(t.FormatSubmenuTopBar(version, termWidth, pSnap, termHeight))
	sb.WriteByte('\n')

	useSideBySide := termWidth >= 108 && len(availableZones) >= 2
	boxWidth := min(termWidth-4, 84)
	if useSideBySide {
		boxWidth = min(termWidth-4, 140+max(0, termWidth-140)/2)
	} else if boxWidth < 24 {
		boxWidth = termWidth
	}

	if useSideBySide {
		colWidthA := (boxWidth - 2) / 2
		colWidthB := boxWidth - 2 - colWidthA

		half := (len(availableZones) + 1) / 2
		var linesA, linesB []string
		for i := 0; i < half; i++ {
			linesA = append(linesA, t.renderZoneEntry(availableZones[i], i, selectedIdx, pSnap, colWidthA-4)...)
			if i < half-1 {
				linesA = append(linesA, "")
			}
		}
		for i := half; i < len(availableZones); i++ {
			linesB = append(linesB, t.renderZoneEntry(availableZones[i], i, selectedIdx, pSnap, colWidthB-4)...)
			if i < len(availableZones)-1 {
				linesB = append(linesB, "")
			}
		}

		cardHeight := max(len(linesA), len(linesB)) + 2
		cardA := t.FrameBlock("🗺️ World Zones", linesA, colWidthA, cardHeight, t.LightBlueBold)
		cardB := t.FrameBlock("🗺️ World Zones", linesB, colWidthB, cardHeight, t.LightBlueBold)

		for _, l := range t.renderSideBySideCards(cardA, cardB, colWidthA, colWidthB, termWidth) {
			sb.WriteLine(l)
		}
	} else {
		var zoneLines []string
		for i, z := range availableZones {
			zoneLines = append(zoneLines, t.renderZoneEntry(z, i, selectedIdx, pSnap, boxWidth-4)...)
			if i < len(availableZones)-1 {
				zoneLines = append(zoneLines, "")
			}
		}

		if len(zoneLines) == 0 {
			zoneLines = []string{t.Hint.Sprint("No zones currently available.")}
		}

		card := t.FrameBlock("🗺️ World Zones", zoneLines, boxWidth, len(zoneLines)+2, t.LightBlueBold)
		for _, l := range card {
			sb.WriteLine(t.formatTextCenter(l, termWidth))
		}
	}

	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(keys, labels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else if numZones > 0 {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Use [↑/↓] to select zone, [Enter] to travel, or [Esc] Back to Logs"), termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Press [Esc] Back to Logs"), termWidth))
	}
	sb.WriteByte('\n')

	return strings.TrimRight(sb.String(), "\r\n")
}
