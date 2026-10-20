// Package ui formats interactive game menus, status bars, and log streams.
package ui

import (
	"fmt"
	"strings"

	"sneeder/pkg/player"
	"sneeder/pkg/renderer"
)

// formatConfigTabBar formats the 2-tab navigation bar for the Configuration menu.
func (t *Theme) formatConfigTabBar(activeTab int, termWidth int) string {
	var tab1, tab2 string
	if activeTab == 1 {
		tab1 = t.Highlight.Sprint("[C] Color Themes (Active)")
		tab2 = t.Hint.Sprint("[F] Log Filters")
	} else {
		tab1 = t.Hint.Sprint("[C] Color Themes")
		tab2 = t.Highlight.Sprint("[F] Log Filters (Active)")
	}
	return t.formatTextCenter(tab1+"    "+tab2, termWidth)
}

func formatToggleBadge(enabled bool, t *Theme) string {
	if enabled {
		return t.Success.Sprint("[ ON  ]")
	}
	return t.Hint.Sprint("[ OFF ]")
}

// FormatLogFiltersMenu renders the log stream filter configuration screen (Tab 2 of Config).
func (t *Theme) FormatLogFiltersMenu(version string, termWidth int, statusMsg string, filters player.LogFilterConfig, pSnap player.Snapshot) string {
	keys := []string{"1-6", "7", "C", "Esc", "qa"}
	labels := []string{"Toggle", "Reset", "Themes", "Back", "Quit"}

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
	}

	// Configuration Header & Tabs
	sb.WriteLine(t.formatRainbowHeader("⚙️ Game Configuration", termWidth))
	sb.WriteLine(t.formatConfigTabBar(2, termWidth))
	sb.WriteByte('\n')

	subHeader := "Configure which event streams appear in the live combat log viewer"
	sb.WriteLine(t.formatTextCenter(t.TextBold.Sprint(subHeader), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	type filterOption struct {
		key     string
		icon    string
		name    string
		enabled bool
		desc    string
	}

	options := []filterOption{
		{"1", "💾", "Autosave Logs", filters.ShowAutosave, "Periodic save notifications (status always shows in top display)"},
		{"2", "👾", "Enemy Attack Logs", filters.ShowEnemy, "Monster attack damage dealt to player and enemy misses"},
		{"3", "🐾", "Companion Pet Logs", filters.ShowPet, "Pet companion attacks, crits, and pet level-up notices"},
		{"4", "🗡️", "Player Attack Logs", filters.ShowPlayer, "Player strikes, crits, double hits, and missed swings"},
		{"5", "🏆", "Rewards & Drops", filters.ShowRewards, "Encounter victories, ticket rewards, and zone level-ups"},
		{"6", "💚", "System & Recovery", filters.ShowSystem, "Auto-Healer passive HP regeneration and revival countdowns"},
	}

	contentWidth := max(20, termWidth-4)
	leftPad := "  "
	if termWidth >= 70 {
		leftPad = "    "
	}

	for _, opt := range options {
		keyBadge := t.OpenBracket + t.ID.Sprint(opt.key) + t.CloseBracket
		nameStr := fmt.Sprintf("%s %-20s", opt.icon, opt.name+":")
		badge := formatToggleBadge(opt.enabled, t)

		line1 := fmt.Sprintf("%s%s %s %s", leftPad, keyBadge, t.TextBold.Sprint(nameStr), badge)
		sb.WriteLine(line1)

		descLine := fmt.Sprintf("%s      %s", leftPad, t.Hint.Sprint("└─ "+opt.desc))
		if renderer.VisibleLen(descLine) > contentWidth && termWidth > 25 {
			wrapped := t.WrapStatusMessage(descLine, contentWidth)
			for wl := range strings.SplitSeq(wrapped, "\n") {
				sb.WriteLine(wl)
			}
		} else {
			sb.WriteLine(descLine)
		}
		sb.WriteByte('\n')
	}

	resetLine := fmt.Sprintf("%s%s %s", leftPad, t.OpenBracket+t.ID.Sprint("7")+t.CloseBracket, t.AltTextBold.Sprint("🔄 Reset All Filters to Default (Autosave OFF, Combat ON)"))
	sb.WriteLine(resetLine)

	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(keys, labels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Press [1-6] to toggle, [7] to reset, [C] for Themes, or [Esc] Back to Logs"), termWidth))
	}
	sb.WriteString(t.inputFormatter(">>"))

	return strings.TrimRight(sb.String(), "\r\n")
}

// FormatConfigThemeTab renders Tab 1 of the configuration menu (Themes with Config header and tabs).
func (t *Theme) FormatConfigThemeTab(version string, termWidth int, statusMsg string, activeTheme string, pSnap player.Snapshot, termHeight ...int) string {
	keys := []string{"1-8", "C", "F", "Esc", "qa"}
	labels := []string{"Select", "Cycle", "Filters", "Back", "Quit"}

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
	}

	// Configuration Header & Tabs
	sb.WriteLine(t.formatRainbowHeader("⚙️ Game Configuration", termWidth))
	sb.WriteLine(t.formatConfigTabBar(1, termWidth))
	sb.WriteByte('\n')

	activeNorm := NormalizeThemeName(activeTheme)
	themes := AvailableThemes()

	type themeRow struct {
		titleLine string
		descLine  string
	}
	var rows []themeRow
	maxWidth := 0

	for i, name := range themes {
		keyBadge := t.OpenBracket + t.ID.Sprintf("%d", i+1) + t.CloseBracket
		dispName := padRight(ThemeDisplayName(name), 12)
		swatch := t.OpenBracket + ThemeSwatch(name) + t.CloseBracket

		activeIndicator := ""
		if name == activeNorm {
			activeIndicator = "  " + t.Success.Sprint("● ACTIVE")
		}

		titleLine := fmt.Sprintf("%s %s %s%s", keyBadge, t.TextBold.Sprint(dispName), swatch, activeIndicator)
		descLine := "    " + t.Hint.Sprint(ThemeDescription(name))

		w1 := renderer.VisibleLen(titleLine)
		w2 := renderer.VisibleLen(descLine)
		if w1 > maxWidth {
			maxWidth = w1
		}
		if w2 > maxWidth {
			maxWidth = w2
		}

		rows = append(rows, themeRow{titleLine: titleLine, descLine: descLine})
	}

	leftPaddingLen := max(0, (termWidth-maxWidth)/2)
	leftIndent := strings.Repeat(" ", leftPaddingLen)

	compact := false
	if len(termHeight) > 0 && termHeight[0] > 0 && termHeight[0] < 34 {
		compact = true
	}

	for _, r := range rows {
		sb.WriteLine(leftIndent + r.titleLine)
		if !compact {
			sb.WriteLine(leftIndent + r.descLine)
		}
	}

	// Live theme preview
	sampleTitle := t.AltTextBold.Sprint("Sample Preview: ")
	sampleBadges := strings.Join([]string{
		t.OpenBracket + t.TextBold.Sprint("UI Text") + t.CloseBracket,
		t.OpenBracket + t.Combat.Sprint("142 Dmg") + t.CloseBracket,
		t.OpenBracket + t.SilverBold.Sprint("🪙 50 Silver") + t.CloseBracket,
		t.OpenBracket + t.Success.Sprint("Victory!") + t.CloseBracket,
		t.OpenBracket + t.Error.Sprint("Defeat") + t.CloseBracket,
	}, " ")
	sb.WriteLine(t.formatTextCenter(sampleTitle+sampleBadges, termWidth))

	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(keys, labels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Enter 1-8 to choose theme, [C] to cycle, [F] for Filters, or [Esc] Back to Logs"), termWidth))
	}
	sb.WriteString(t.inputFormatter(">>"))

	return strings.TrimRight(sb.String(), "\r\n")
}

// FormatConfigMenu renders either Tab 1 (Themes) or Tab 2 (Log Filters) of the Configuration dashboard.
func (t *Theme) FormatConfigMenu(version string, termWidth int, activeTab int, statusMsg string, activeTheme string, filters player.LogFilterConfig, pSnap player.Snapshot, termHeight ...int) string {
	if activeTab == 2 {
		return t.FormatLogFiltersMenu(version, termWidth, statusMsg, filters, pSnap)
	}
	return t.FormatConfigThemeTab(version, termWidth, statusMsg, activeTheme, pSnap, termHeight...)
}
