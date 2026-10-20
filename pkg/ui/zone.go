// zone.go formats the world zones travel menu, presenting level requirements,
// unlocked locations, and current zone status indicators.

package ui

import (
	"fmt"
	"strings"

	"sneeder/pkg/player"
	"sneeder/pkg/zone"
)

// FormatZoneMenu returns a formatted string block of the world zones menu
// inside the modern framed box styling with interactive arrow navigation and unique thematic borders.
func (t *Theme) FormatZoneMenu(version string, termWidth int, statusMsg string, pSnap player.Snapshot, availableZones []zone.ZoneInfo, optArgs ...int) string {
	numZones := len(availableZones)
	var travelKey string
	if numZones == 1 {
		travelKey = "1"
	} else if numZones > 1 {
		travelKey = fmt.Sprintf("1-%d", numZones)
	}

	selectedIdx := -1
	if len(optArgs) > 0 {
		selectedIdx = optArgs[0]
	}

	var keys []string
	var labels []string
	if travelKey != "" {
		keys = []string{travelKey, "Esc", "qa"}
		labels = []string{"Travel", "Back", "Quit"}
	} else {
		keys = []string{"Esc", "qa"}
		labels = []string{"Back", "Quit"}
	}

	var sb LineBuilder
	sb.Grow(4096)

	// Header
	sb.WriteLine(t.formatASCIIBlockCenter(sneedBotLogo(), termWidth))
	sb.WriteByte('\n')
	sb.WriteLine(t.formatTextCenter(t.FormatRainbow(version), termWidth))
	sb.WriteByte('\n')

	boxWidth := min(termWidth-4, 84)
	if boxWidth < 24 {
		boxWidth = termWidth
	}

	var zoneLines []string
	for i, z := range availableZones {
		cursor := "  "
		actionTag := ""
		if i == selectedIdx {
			cursor = t.LightBlueBold.Sprint("► ")
			if z.ID == pSnap.CurrentZone {
				actionTag = " " + t.Success.Sprint("[ Active ]")
			} else {
				actionTag = " " + t.LightBlueBold.Sprint("[ Travel → ]")
			}
		}

		keyBadge := t.OpenBracket + t.ID.Sprintf("%d", i+1) + t.CloseBracket
		nameBadge := t.TextBold.Sprint(z.Name)
		lvlBadge := t.Hint.Sprintf("(Lvl %d+)", z.MinLevel)

		var activeBadge string
		if z.ID == pSnap.CurrentZone {
			activeBadge = "  " + t.Success.Sprint("★ ACTIVE")
		}

		titleLine := fmt.Sprintf("%s%s %s %s%s%s", cursor, keyBadge, nameBadge, lvlBadge, activeBadge, actionTag)
		descLine := "    " + t.TextItalic.Sprint(z.Description)

		prog := pSnap.GetZoneProgress(z.ID)
		bonusPct := player.ZoneBonusPercent(prog.Level) * 100.0
		ratMult := player.ZoneRatMultiplier(prog.Level)

		var progLine string
		if prog.Level >= player.MaxZoneLevel {
			progLine = fmt.Sprintf("    %s  %s",
				t.Gold.Sprint("★ Mastered (Lvl 99)"),
				t.Success.Sprintf("+%.1f%% XP & Drops (%.1fx Rats)", bonusPct, ratMult),
			)
		} else if termWidth < 65 {
			reqXP := player.RequiredZoneXP(prog.Level)
			pct := (prog.XP / reqXP) * 100.0
			progLine = fmt.Sprintf("    %s %s  %s  %s",
				t.Hint.Sprint("Mastery:"),
				t.TextBold.Sprintf("Lvl %d", prog.Level),
				t.XP.Sprintf("%.0f/%.0f (%.0f%%)", prog.XP, reqXP, pct),
				t.Success.Sprintf("+%.1f%% Buff (%.1fx Rats)", bonusPct, ratMult),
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
				t.Success.Sprintf("+%.1f%% XP & Drops (%.2fx Rats)", bonusPct, ratMult),
			)
		}

		zoneLines = append(zoneLines, titleLine, descLine, progLine)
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

	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(keys, labels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else if travelKey != "" {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprintf("Enter %s to travel, or [Esc] Back to Logs", travelKey), termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Press [Esc] Back to Logs"), termWidth))
	}
	sb.WriteString(t.inputFormatter(">>"))

	return strings.TrimRight(sb.String(), "\r\n")
}
