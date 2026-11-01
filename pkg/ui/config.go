// Package ui formats interactive game menus, status bars, and log streams.
package ui

import (
	"fmt"
	"strings"

	"sneeder/pkg/player"
	"sneeder/pkg/renderer"
)

// formatConfigTabBar formats the 3-tab navigation bar for the Configuration menu.
func (t *Theme) formatConfigTabBar(activeTab int, termWidth int) string {
	var tab1, tab2, tab3 string
	if termWidth < 72 {
		switch activeTab {
		case 1:
			tab1 = t.OrangeBold.Sprint("[ Themes ★ ]")
			tab2 = t.Orange.Sprint("[ Filters ]")
			tab3 = t.Orange.Sprint("[ Blocks ]")
		case 2:
			tab1 = t.Orange.Sprint("[ Themes ]")
			tab2 = t.OrangeBold.Sprint("[ Filters ★ ]")
			tab3 = t.Orange.Sprint("[ Blocks ]")
		default:
			tab1 = t.Orange.Sprint("[ Themes ]")
			tab2 = t.Orange.Sprint("[ Filters ]")
			tab3 = t.OrangeBold.Sprint("[ Blocks ★ ]")
		}
		return t.formatTextCenter(tab1+"  "+tab2+"  "+tab3, termWidth)
	}

	switch activeTab {
	case 1:
		tab1 = t.OrangeBold.Sprint("[ 🎨 Color Themes (Active) ]")
		tab2 = t.Orange.Sprint("[ 📜 Log Filters ]")
		tab3 = t.Orange.Sprint("[ 🧩 Layout Blocks ]")
	case 2:
		tab1 = t.Orange.Sprint("[ 🎨 Color Themes ]")
		tab2 = t.OrangeBold.Sprint("[ 📜 Log Filters (Active) ]")
		tab3 = t.Orange.Sprint("[ 🧩 Layout Blocks ]")
	default:
		tab1 = t.Orange.Sprint("[ 🎨 Color Themes ]")
		tab2 = t.Orange.Sprint("[ 📜 Log Filters ]")
		tab3 = t.OrangeBold.Sprint("[ 🧩 Layout Blocks (Active) ]")
	}
	return t.formatTextCenter(tab1+"    "+tab2+"    "+tab3, termWidth)
}

func formatToggleBadge(enabled bool, t *Theme) string {
	if enabled {
		return t.Success.Sprint("[ ON  ]")
	}
	return t.Hint.Sprint("[ OFF ]")
}

var (
	configFilterKeys   = []string{"Tab", "↑/↓", "Enter", "R", "Esc", "qa"}
	configFilterLabels = []string{"Tabs", "Select", "Toggle", "Reset", "Back", "Quit"}

	configThemeKeys   = []string{"Tab", "↑/↓", "Enter", "C", "Esc", "qa"}
	configThemeLabels = []string{"Tabs", "Select", "Apply", "Cycle", "Back", "Quit"}

	configBlocksKeys   = []string{"Tab", "↑/↓", "Enter", "W", "U/D", "M", "R", "Esc", "qa"}
	configBlocksLabels = []string{"Tabs", "Select", "Toggle", "Width", "Move", "Layout", "Reset", "Back", "Quit"}
)

// FormatLogFiltersMenu renders the log stream filter configuration screen (Tab 2 of Config).
func (t *Theme) FormatLogFiltersMenu(version string, termWidth int, statusMsg string, filters player.LogFilterConfig, pSnap player.Snapshot, optArgs ...int) string {
	selectedIdx := 0
	termHeight := 0
	if len(optArgs) > 0 {
		selectedIdx = optArgs[0]
	}
	if len(optArgs) > 1 {
		termHeight = optArgs[1]
	}

	var sb LineBuilder
	sb.Grow(4096)

	// Header
	sb.WriteLine(t.FormatSubmenuTopBar(version, termWidth, pSnap, termHeight))
	sb.WriteByte('\n')

	// Configuration Header & Tabs
	sb.WriteLine(t.formatRainbowHeader("⚙️ Game Configuration", termWidth))
	sb.WriteLine(t.formatConfigTabBar(2, termWidth))
	sb.WriteByte('\n')

	subHeader := "Configure which event streams appear in the live combat log viewer"
	sb.WriteLine(t.formatTextCenter(t.TextBold.Sprint(subHeader), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	type filterOption struct {
		icon    string
		name    string
		enabled bool
		desc    string
	}

	options := []filterOption{
		{"⚔️", "Enemy Encounter Logs", filters.ShowEncounters, "New monster encounter start announcements"},
		{"👾", "Enemy Attack Logs", filters.ShowEnemy, "Monster attack damage dealt to player and enemy misses"},
		{"🗡️", "Player Attack Logs", filters.ShowPlayer, "Player strikes, crits, double hits, and missed swings"},
		{"🐾", "Companion Pet Logs", filters.ShowPet, "Pet companion attacks, crits, and pet level-up notices"},
		{"🏆", "Rewards & Drops", filters.ShowRewards, "Encounter victories, ticket rewards, and zone level-ups"},
		{"💰", "Resource Gain Logs", filters.ShowResources, "Loot dropped from defeats: Iron, Silver, Gold, Tickets & XP"},
		{"💚", "System & Recovery", filters.ShowSystem, "Auto-Healer passive HP regeneration and revival countdowns"},
		{"💾", "Autosave Logs", filters.ShowAutosave, "Periodic save notifications (status always shows in top display)"},
	}

	boxWidth := min(termWidth-4, 84)
	if boxWidth < 24 {
		boxWidth = termWidth
	}
	contentWidth := max(20, boxWidth-4)
	leftPad := "  "

	formatDescLines := func(desc string, indent string, width int) []string {
		avail := max(16, width-renderer.VisibleLen(indent)-3)
		wrapped := wrapWords(desc, avail)
		var out []string
		for idx, wl := range wrapped {
			if idx == 0 {
				out = append(out, indent+t.Hint.Sprint("└─ "+wl))
			} else {
				out = append(out, indent+"   "+t.Hint.Sprint(wl))
			}
		}
		return out
	}

	if termWidth >= 104 {
		sideBoxWidth := min(termWidth-4, 140+max(0, termWidth-140)/2)
		colWidthA := (sideBoxWidth - 2) / 2
		colWidthB := sideBoxWidth - 2 - colWidthA
		innerA := max(20, colWidthA-4)
		innerB := max(20, colWidthB-4)

		formatOptLines := func(opts []filterOption, startIdx int, width int) []string {
			var res []string
			for idx, opt := range opts {
				globalIdx := startIdx + idx
				cursor := "  "
				if globalIdx == selectedIdx {
					cursor = t.GoldBold.Sprint("► ")
				}
				nameStr := fmt.Sprintf("%s%-20s", padIcon(opt.icon), opt.name+":")
				badge := formatToggleBadge(opt.enabled, t)

				line1 := fmt.Sprintf("  %s%s %s", cursor, t.TextBold.Sprint(nameStr), badge)
				res = append(res, line1)
				res = append(res, formatDescLines(opt.desc, "      ", width)...)
				if idx < len(opts)-1 {
					res = append(res, "")
				}
			}
			return res
		}

		filterLinesA := formatOptLines(options[:4], 0, innerA)
		filterLinesB := formatOptLines(options[4:], 4, innerB)

		resetCursor := "  "
		if selectedIdx == 8 {
			resetCursor = t.GoldBold.Sprint("► ")
		}
		filterLinesB = append(filterLinesB, "", fmt.Sprintf("  %s%s", resetCursor, t.AltTextBold.Sprint("🔄 Reset All Filters to Default")))
		filterLinesB = append(filterLinesB, formatDescLines("Autosave OFF, Combat ON", "      ", innerB)...)

		cardHeight := max(len(filterLinesA), len(filterLinesB)) + 2
		cardA := t.FrameBlock("📜 Combat & Entity Filters", filterLinesA, colWidthA, cardHeight, t.OrangeBold)
		cardB := t.FrameBlock("🏆 Rewards & System Filters", filterLinesB, colWidthB, cardHeight, t.OrangeBold)

		for _, l := range t.renderSideBySideCards(cardA, cardB, colWidthA, colWidthB, termWidth) {
			sb.WriteLine(l)
		}
	} else {
		var filterLines []string
		for idx, opt := range options {
			cursor := "  "
			if idx == selectedIdx {
				cursor = t.GoldBold.Sprint("► ")
			}
			nameStr := fmt.Sprintf("%s%-20s", padIcon(opt.icon), opt.name+":")
			badge := formatToggleBadge(opt.enabled, t)

			line1 := fmt.Sprintf("%s%s%s %s", leftPad, cursor, t.TextBold.Sprint(nameStr), badge)
			filterLines = append(filterLines, line1)
			filterLines = append(filterLines, formatDescLines(opt.desc, leftPad+"    ", contentWidth)...)
			filterLines = append(filterLines, "")
		}

		resetCursor := "  "
		if selectedIdx == 8 {
			resetCursor = t.GoldBold.Sprint("► ")
		}
		resetLine := fmt.Sprintf("%s%s%s", leftPad, resetCursor, t.AltTextBold.Sprint("🔄 Reset All Filters to Default (Autosave OFF, Combat ON)"))
		filterLines = append(filterLines, resetLine)

		card := t.FrameBlock("📜 Live Combat Log Filters", filterLines, boxWidth, len(filterLines)+2, t.OrangeBold)
		for _, l := range card {
			sb.WriteLine(t.formatTextCenter(l, termWidth))
		}
	}

	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(configFilterKeys, configFilterLabels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Use [Tab] to switch tabs, [↑/↓] to select, [Enter] to toggle/reset, [R] to reset all, or [Esc] Back"), termWidth))
	}
	sb.WriteByte('\n')

	return strings.TrimRight(sb.String(), "\r\n")
}

// FormatConfigThemeTab renders Tab 1 of the configuration menu (Themes with Config header and tabs).
func (t *Theme) FormatConfigThemeTab(version string, termWidth int, statusMsg string, activeTheme string, pSnap player.Snapshot, optArgs ...int) string {
	tHeight := 0
	if len(optArgs) > 0 {
		tHeight = optArgs[0]
	}

	activeNorm := NormalizeThemeName(activeTheme)
	themes := AvailableThemes()

	selectedIdx := 0
	for i, name := range themes {
		if name == activeNorm {
			selectedIdx = i
			break
		}
	}
	if len(optArgs) > 1 && optArgs[1] >= 0 && optArgs[1] < len(themes) {
		selectedIdx = optArgs[1]
	}

	var sb LineBuilder
	sb.Grow(4096)

	// Header
	sb.WriteLine(t.FormatSubmenuTopBar(version, termWidth, pSnap, tHeight))
	sb.WriteByte('\n')

	// Configuration Header & Tabs
	sb.WriteLine(t.formatRainbowHeader("⚙️ Game Configuration", termWidth))
	sb.WriteLine(t.formatConfigTabBar(1, termWidth))
	sb.WriteByte('\n')

	renderThemeLines := func(startIdx, endIdx, innerWidth int, compact bool) []string {
		var out []string
		for i := startIdx; i < endIdx && i < len(themes); i++ {
			name := themes[i]
			cursor := "  "
			if i == selectedIdx {
				cursor = t.GoldBold.Sprint("► ")
			}
			dispName := padRight(ThemeDisplayName(name), 12)
			swatch := t.OpenBracket + ThemeSwatch(name) + t.CloseBracket

			var statusBadge string
			if name == activeNorm {
				statusBadge = "  " + t.Success.Sprint("● ACTIVE")
			} else if i == selectedIdx {
				statusBadge = "  " + t.Highlight.Sprint("[ Enter: Apply ]")
			}

			titleLine := fmt.Sprintf("  %s%s %s%s", cursor, t.TextBold.Sprint(dispName), swatch, statusBadge)
			if renderer.VisibleLen(titleLine) > innerWidth && i == selectedIdx && name != activeNorm {
				statusBadge = " " + t.Highlight.Sprint("[ Apply ]")
				titleLine = fmt.Sprintf("  %s%s %s%s", cursor, t.TextBold.Sprint(dispName), swatch, statusBadge)
			}
			out = append(out, titleLine)

			if !compact {
				availDesc := max(20, innerWidth-6)
				for _, wl := range wrapWords(ThemeDescription(name), availDesc) {
					out = append(out, "      "+t.Hint.Sprint(wl))
				}
			}
		}
		return out
	}

	boxWidth := min(termWidth-4, 84)
	if boxWidth < 24 {
		boxWidth = termWidth
	}

	compact := tHeight > 0 && tHeight < 34

	if termWidth >= 104 {
		sideBoxWidth := min(termWidth-4, 140+max(0, termWidth-140)/2)
		colWidthA := (sideBoxWidth - 2) / 2
		colWidthB := sideBoxWidth - 2 - colWidthA

		themeLinesA := renderThemeLines(0, 4, colWidthA-4, compact)
		themeLinesB := renderThemeLines(4, len(themes), colWidthB-4, compact)

		cardHeight := max(len(themeLinesA), len(themeLinesB)) + 2
		cardA := t.FrameBlock("🎨 Color Themes", themeLinesA, colWidthA, cardHeight, t.OrangeBold)
		cardB := t.FrameBlock("🎨 Color Themes", themeLinesB, colWidthB, cardHeight, t.OrangeBold)

		for _, l := range t.renderSideBySideCards(cardA, cardB, colWidthA, colWidthB, termWidth) {
			sb.WriteLine(l)
		}
		sb.WriteByte('\n')

		// Update boxWidth to match the sideBoxWidth for the preview card
		boxWidth = sideBoxWidth
	} else {
		themeLines := renderThemeLines(0, len(themes), boxWidth-4, compact)

		themeCard := t.FrameBlock("🎨 Color Themes", themeLines, boxWidth, len(themeLines)+2, t.OrangeBold)
		for _, l := range themeCard {
			sb.WriteLine(t.formatTextCenter(l, termWidth))
		}
		sb.WriteByte('\n')
	}

	// Live theme preview in a matching framed card
	sampleTitle := t.AltTextBold.Sprint("Sample Preview: ")
	sampleBadges := strings.Join([]string{
		t.OpenBracket + t.TextBold.Sprint("UI Text") + t.CloseBracket,
		t.OpenBracket + t.Combat.Sprint("142 Dmg") + t.CloseBracket,
		t.OpenBracket + t.SilverBold.Sprint("🪙 50 Silver") + t.CloseBracket,
		t.OpenBracket + t.Success.Sprint("Victory!") + t.CloseBracket,
		t.OpenBracket + t.Error.Sprint("Defeat") + t.CloseBracket,
	}, " ")
	sampleContent := sampleTitle + sampleBadges
	previewTitle := "👁️ Theme Preview"
	previewTitleLen := renderer.VisibleLen(previewTitle)
	sampleContentLen := renderer.VisibleLen(sampleContent)

	previewBoxWidth := max(sampleContentLen+8, previewTitleLen+8)
	if previewBoxWidth > boxWidth {
		previewBoxWidth = boxWidth
	}
	if previewBoxWidth > termWidth {
		previewBoxWidth = termWidth
	}
	if previewBoxWidth < 40 && termWidth >= 40 {
		previewBoxWidth = 40
	}

	previewInnerWidth := max(10, previewBoxWidth-4)
	previewLine := t.formatTextCenter(sampleContent, previewInnerWidth)
	previewCard := t.FrameBlock(previewTitle, []string{previewLine}, previewBoxWidth, 3, t.OrangeBold)
	for _, l := range previewCard {
		sb.WriteLine(t.formatTextCenter(l, termWidth))
	}

	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(configThemeKeys, configThemeLabels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Use [Tab] to switch tabs, [↑/↓] to select theme, [Enter] to apply, [C] to cycle, or [Esc] Back"), termWidth))
	}
	sb.WriteByte('\n')

	return strings.TrimRight(sb.String(), "\r\n")
}

// FormatConfigBlocksTab renders Tab 3 of the configuration menu (Modular Log Viewer Blocks).
func (t *Theme) FormatConfigBlocksTab(version string, termWidth int, statusMsg string, pSnap player.Snapshot, selectedIdx int, termHeight ...int) string {
	var sb LineBuilder
	sb.Grow(4096)

	// Header
	sb.WriteLine(t.FormatSubmenuTopBar(version, termWidth, pSnap))
	sb.WriteByte('\n')

	// Configuration Header & Tabs
	sb.WriteLine(t.formatRainbowHeader("⚙️ Game Configuration", termWidth))
	sb.WriteLine(t.formatConfigTabBar(3, termWidth))
	sb.WriteByte('\n')

	subHeader := "Customize, toggle, and reorder modular data blocks for the Live Combat Log Viewer"
	sb.WriteLine(t.formatTextCenter(t.TextBold.Sprint(subHeader), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	cfg := pSnap.LogViewerConfig()
	cfg.Normalize()

	// Layout Mode line
	modeBadge := t.Success.Sprint("[ Auto: Side-by-Side if wide ]")
	if cfg.LayoutMode == "stacked" {
		modeBadge = t.Highlight.Sprint("[ Stacked: 1 on top of 1 ]")
	}
	layoutLine := fmt.Sprintf("Layout Mode: %s   %s", modeBadge, t.Hint.Sprint("(Press [M] to change)"))

	// Terminal Emoji Spacing line
	var emojiBadge string
	curEW := renderer.EmojiWidth()
	switch pSnap.EmojiWidth {
	case 0:
		if curEW == 1 {
			emojiBadge = t.Success.Sprint("[ Auto: 1-Cell (IDE / Web) ]")
		} else if renderer.VS16EmojiWidth() == 2 {
			emojiBadge = t.Success.Sprint("[ Auto: 2-Cell (Windows / PS) ]")
		} else if renderer.ExtAEmojiWidth() == 1 {
			emojiBadge = t.Success.Sprint("[ Auto: 2-Cell (Tabby / SSH) ]")
		} else {
			emojiBadge = t.Success.Sprint("[ Auto: 2-Cell (macOS / ST) ]")
		}
	case 1:
		emojiBadge = t.Highlight.Sprint("[ Manual: 1-Cell (IDE / Web) ]")
	default:
		emojiBadge = t.Highlight.Sprint("[ Manual: 2-Cell (macOS / ST) ]")
	}
	emojiLine := fmt.Sprintf("Emoji Spacing: %s   %s", emojiBadge, t.Hint.Sprint("(Press [E] to change)"))

	blockMeta := map[string]struct {
		name      string
		shortName string
		icon      string
	}{
		player.BlockBars:         {"Vitality & Combat Bars", "Vitality & Combat", "📊"},
		player.BlockLocation:     {"Location & Zone Mastery", "Location & Mastery", "🧭"},
		player.BlockCombatStats:  {"Live Combat Stats", "Live Combat Stats", "⚔️"},
		player.BlockSorcery:      {"Equipped Sorcery & Magic", "Equipped Sorcery", "📖"},
		player.BlockVisualizer:   {"Clash Visualizer", "Clash Visualizer", "💥"},
		player.BlockLogs:         {"Live Combat Logs", "Live Combat Logs", "📜"},
		player.BlockAchievements: {"Closest Achievements", "Closest Achievements", "🏆"},
		player.BlockSession:      {"Current Session Overview", "Session Overview", "🕒"},
		player.BlockResources:    {"Total Resources", "Total Resources", "💰"},
		player.BlockUpgrades:     {"Closest Upgrade", "Closest Upgrade", "⚡"},
		player.BlockPet:          {"Companion Pet Stats", "Companion Pet Stats", "🐾"},
		player.BlockAbyssal:      {"Abyssal Masteries", "Abyssal Masteries", "🔮"},
	}

	leftPad := "  "

	boxWidth := min(termWidth-4, 84)
	if boxWidth < 24 {
		boxWidth = termWidth
	}

	if termWidth >= 104 {
		sideBoxWidth := min(termWidth-4, 140+max(0, termWidth-140)/2)
		colWidthA := (sideBoxWidth - 2) / 2
		colWidthB := sideBoxWidth - 2 - colWidthA

		settingsTitle := "⚙️ Log Viewer Display Settings"
		titleLen := renderer.VisibleLen(settingsTitle)
		layoutLen := renderer.VisibleLen(layoutLine)
		emojiLen := renderer.VisibleLen(emojiLine)
		maxContentLen := max(layoutLen, emojiLen)

		settingsBoxWidth := max(maxContentLen+8, titleLen+8)
		if settingsBoxWidth > sideBoxWidth {
			settingsBoxWidth = sideBoxWidth
		}
		if settingsBoxWidth > termWidth {
			settingsBoxWidth = termWidth
		}
		if settingsBoxWidth < 40 && termWidth >= 40 {
			settingsBoxWidth = 40
		}

		settingsInner := max(10, settingsBoxWidth-4)
		centeredLayoutLine := t.formatTextCenter(layoutLine, settingsInner)
		centeredEmojiLine := t.formatTextCenter(emojiLine, settingsInner)

		settingsCard := t.FrameBlock(settingsTitle, []string{centeredLayoutLine, centeredEmojiLine}, settingsBoxWidth, 4, t.OrangeBold)
		for _, l := range settingsCard {
			sb.WriteLine(t.formatTextCenter(l, termWidth))
		}
		sb.WriteByte('\n')

		visibleOrder := cfg.VisibleOrder(pSnap.HasPrestigeUnlocked())

		formatBlockRow := func(i int, colWidth int) string {
			bID := visibleOrder[i]
			meta := blockMeta[bID]
			enabled := cfg.Enabled[bID]
			posBadge := t.Hint.Sprintf("#%-2d", i+1)
			statusBadge := formatToggleBadge(enabled, t)

			var widthBadge string
			if bID == player.BlockLogs || bID == player.BlockVisualizer {
				widthBadge = t.Hint.Sprint("[Full]")
			} else if cfg.IsFullWidth(bID) {
				widthBadge = t.Highlight.Sprint("[Full]")
			} else {
				widthBadge = t.Hint.Sprint("[Side]")
			}

			cursor := "  "
			if i == selectedIdx {
				cursor = t.GoldBold.Sprint("► ")
			}

			iconBadge := padIcon(meta.icon)
			innerColWidth := colWidth - 4

			if innerColWidth >= 70 {
				nameStr := padRight(meta.name, 25)
				upBtn := t.Hint.Sprint("[ ▲ Up ]")
				downBtn := t.Hint.Sprint("[ ▼ Down ]")
				if i == selectedIdx {
					upBtn = t.Highlight.Sprint("[ ▲ Up ]")
					downBtn = t.Highlight.Sprint("[ ▼ Down ]")
				}
				return fmt.Sprintf(" %s%s %s%s %s %s %s %s",
					cursor, posBadge, iconBadge, t.TextBold.Sprint(nameStr), statusBadge, widthBadge, upBtn, downBtn)
			}

			if innerColWidth >= 58 {
				nameStr := padRight(meta.name, 24)
				upBtn := t.Hint.Sprint("[▲]")
				downBtn := t.Hint.Sprint("[▼]")
				if i == selectedIdx {
					upBtn = t.Highlight.Sprint("[▲]")
					downBtn = t.Highlight.Sprint("[▼]")
				}
				return fmt.Sprintf(" %s%s %s%s %s %s %s %s",
					cursor, posBadge, iconBadge, t.TextBold.Sprint(nameStr), statusBadge, widthBadge, upBtn, downBtn)
			}

			nameStr := padRight(meta.shortName, 20)
			if innerColWidth >= 53 {
				upBtn := t.Hint.Sprint("[▲]")
				downBtn := t.Hint.Sprint("[▼]")
				if i == selectedIdx {
					upBtn = t.Highlight.Sprint("[▲]")
					downBtn = t.Highlight.Sprint("[▼]")
				}
				return fmt.Sprintf(" %s%s %s%s %s %s %s %s",
					cursor, posBadge, iconBadge, t.TextBold.Sprint(nameStr), statusBadge, widthBadge, upBtn, downBtn)
			}

			return fmt.Sprintf("%s%s %s%s %s %s",
				cursor, posBadge, iconBadge, t.TextBold.Sprint(nameStr), statusBadge, widthBadge)
		}

		half := (len(visibleOrder) + 1) / 2
		var rowsA, rowsB []string
		for i := 0; i < half && i < len(visibleOrder); i++ {
			rowsA = append(rowsA, formatBlockRow(i, colWidthA))
		}
		for i := half; i < len(visibleOrder); i++ {
			rowsB = append(rowsB, formatBlockRow(i, colWidthB))
		}

		cardHeight := max(len(rowsA), len(rowsB)) + 2
		cardA := t.FrameBlock("🧩 Modular Blocks", rowsA, colWidthA, cardHeight, t.OrangeBold)
		cardB := t.FrameBlock("🧩 Modular Blocks", rowsB, colWidthB, cardHeight, t.OrangeBold)

		for _, l := range t.renderSideBySideCards(cardA, cardB, colWidthA, colWidthB, termWidth) {
			sb.WriteLine(l)
		}
		sb.WriteByte('\n')
	} else {
		visibleOrder := cfg.VisibleOrder(pSnap.HasPrestigeUnlocked())
		var blockLines []string
		blockLines = append(blockLines, "  "+layoutLine, "  "+emojiLine, "")

		// Block entries in their current configured Order
		for i, bID := range visibleOrder {
			meta := blockMeta[bID]
			enabled := cfg.Enabled[bID]
			posBadge := t.Hint.Sprintf("#%-2d", i+1)
			statusBadge := formatToggleBadge(enabled, t)

			var widthBadge string
			if bID == player.BlockLogs || bID == player.BlockVisualizer {
				widthBadge = t.Hint.Sprint("[Full]")
			} else if cfg.IsFullWidth(bID) {
				widthBadge = t.Highlight.Sprint("[Full]")
			} else {
				widthBadge = t.Hint.Sprint("[Side]")
			}

			cursor := "  "
			if i == selectedIdx {
				cursor = t.GoldBold.Sprint("► ")
			}

			iconBadge := padIcon(meta.icon)
			innerWidth := boxWidth - 4

			if innerWidth >= 70 {
				nameStr := padRight(meta.name, 25)
				upBtn := t.Hint.Sprint("[ ▲ Up ]")
				downBtn := t.Hint.Sprint("[ ▼ Down ]")
				if i == selectedIdx {
					upBtn = t.Highlight.Sprint("[ ▲ Up ]")
					downBtn = t.Highlight.Sprint("[ ▼ Down ]")
				}
				rowLine := fmt.Sprintf("%s%s%s %s%s %s %s %s %s",
					leftPad, cursor, posBadge, iconBadge, t.TextBold.Sprint(nameStr), statusBadge, widthBadge, upBtn, downBtn)
				blockLines = append(blockLines, rowLine)
			} else if innerWidth >= 54 {
				nameStr := padRight(meta.shortName, 20)
				upBtn := t.Hint.Sprint("[▲]")
				downBtn := t.Hint.Sprint("[▼]")
				if i == selectedIdx {
					upBtn = t.Highlight.Sprint("[▲]")
					downBtn = t.Highlight.Sprint("[▼]")
				}
				rowLine := fmt.Sprintf("%s%s%s %s%s %s %s %s %s",
					leftPad, cursor, posBadge, iconBadge, t.TextBold.Sprint(nameStr), statusBadge, widthBadge, upBtn, downBtn)
				blockLines = append(blockLines, rowLine)
			} else {
				nameStr := padRight(meta.shortName, 20)
				rowLine := fmt.Sprintf("%s%s %s%s %s %s",
					cursor, posBadge, iconBadge, t.TextBold.Sprint(nameStr), statusBadge, widthBadge)
				blockLines = append(blockLines, rowLine)
			}
		}

		card := t.FrameBlock("🧩 Log Viewer Modular Blocks", blockLines, boxWidth, len(blockLines)+2, t.OrangeBold)
		for _, l := range card {
			sb.WriteLine(t.formatTextCenter(l, termWidth))
		}
		sb.WriteByte('\n')
	}

	// Sample Layout Preview
	sb.WriteLine(t.formatTextCenter(t.AltTextBold.Sprint("Sample Stack Preview:"), termWidth))

	blockPreviewName := map[string]string{
		player.BlockBars:         "📊 Vitality & Combat",
		player.BlockLocation:     "🧭 Location & Mastery",
		player.BlockCombatStats:  "⚔️ Live Combat Stats",
		player.BlockSorcery:      "📖 Equipped Sorcery",
		player.BlockVisualizer:   "💥 Clash Visualizer (Full Width)",
		player.BlockLogs:         "📜 Live Combat Logs (Full Width)",
		player.BlockAchievements: "🏆 Closest Achievements",
		player.BlockSession:      "🕒 Session Overview",
		player.BlockResources:    "💰 Total Resources",
		player.BlockUpgrades:     "⚡ Closest Upgrade",
		player.BlockPet:          "🐾 Companion Pet Stats",
		player.BlockAbyssal:      "🔮 Abyssal Masteries",
	}

	getPreviewName := func(b string) string {
		if name, ok := blockPreviewName[b]; ok && name != "" {
			return name
		}
		if meta, ok := blockMeta[b]; ok && meta.name != "" {
			return meta.icon + " " + meta.name
		}
		return b
	}

	rawActive := cfg.ActiveBlocks()
	var active []string
	for _, b := range rawActive {
		if b == player.BlockAbyssal && !pSnap.HasPrestigeUnlocked() {
			continue
		}
		active = append(active, b)
	}
	var previewRows []string

	if cfg.LayoutMode != "stacked" && termWidth >= 78 {
		for i := 0; i < len(active); {
			b := active[i]
			if b == player.BlockLogs || b == player.BlockVisualizer {
				name := getPreviewName(b)
				previewRows = append(previewRows, t.OpenBracket+t.TextBold.Sprint(name)+t.CloseBracket)
				i++
				continue
			}
			if cfg.IsFullWidth(b) {
				name := getPreviewName(b)
				if !strings.Contains(name, "(Full Width)") {
					name += " (Full Width)"
				}
				previewRows = append(previewRows, t.OpenBracket+t.TextBold.Sprint(name)+t.CloseBracket)
				i++
				continue
			}
			if i+1 < len(active) && active[i+1] != player.BlockLogs && !cfg.IsFullWidth(active[i+1]) && isCompactBlock(b) && isCompactBlock(active[i+1]) {
				nA := getPreviewName(b)
				nB := getPreviewName(active[i+1])
				paired := fmt.Sprintf("%s%s%s   %s%s%s",
					t.OpenBracket, t.TextBold.Sprint(nA), t.CloseBracket,
					t.OpenBracket, t.TextBold.Sprint(nB), t.CloseBracket,
				)
				previewRows = append(previewRows, paired)
				i += 2
				continue
			}
			nA := getPreviewName(b)
			previewRows = append(previewRows, t.OpenBracket+t.TextBold.Sprint(nA)+t.CloseBracket)
			i++
		}
	} else {
		for _, b := range active {
			name := getPreviewName(b)
			if b == player.BlockLogs {
				name = "📜 Live Combat Logs (Full Width)"
			}
			previewRows = append(previewRows, t.OpenBracket+t.TextBold.Sprint(name)+t.CloseBracket)
		}
	}

	compactHeight := len(termHeight) > 0 && termHeight[0] > 0 && termHeight[0] < 34

	if len(previewRows) == 0 {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("[ No Blocks Enabled ]"), termWidth))
	} else if compactHeight {
		// Single-line compact preview for short terminal displays
		oneLine := strings.Join(previewRows, " ↓ ")
		if renderer.VisibleLen(oneLine) > termWidth-4 && termWidth > 20 {
			oneLine = renderer.TruncateVisible(oneLine, termWidth-4)
		}
		sb.WriteLine(t.formatTextCenter(oneLine, termWidth))
	} else {
		// Centered tiered layout preview reflecting the actual stacked screen rows
		for rowIdx, rStr := range previewRows {
			if rowIdx > 0 {
				sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("↓"), termWidth))
			}
			sb.WriteLine(t.formatTextCenter(rStr, termWidth))
		}
	}

	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(configBlocksKeys, configBlocksLabels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Use [Tab] to switch tabs, [↑/↓/←/→] to select, [Enter] to toggle, [W] width, [U/D] move, [M] layout, or [Esc] Back"), termWidth))
	}
	sb.WriteByte('\n')

	return strings.TrimRight(sb.String(), "\r\n")
}

// FormatConfigMenu renders Tab 1 (Themes), Tab 2 (Log Filters), or Tab 3 (Layout Blocks) of the Configuration dashboard.
func (t *Theme) FormatConfigMenu(
	version string,
	termWidth int,
	activeTab int,
	statusMsg string,
	activeTheme string,
	filters player.LogFilterConfig,
	pSnap player.Snapshot,
	optArgs ...int,
) string {
	termHeight := 0
	selectedIdx := -1
	if len(optArgs) > 0 {
		termHeight = optArgs[0]
	}
	if len(optArgs) > 1 {
		selectedIdx = optArgs[1]
	}

	switch activeTab {
	case 2:
		filterIdx := max(0, selectedIdx)
		return t.FormatLogFiltersMenu(version, termWidth, statusMsg, filters, pSnap, filterIdx, termHeight)
	case 3:
		blockIdx := max(0, selectedIdx)
		return t.FormatConfigBlocksTab(version, termWidth, statusMsg, pSnap, blockIdx, termHeight)
	default:
		if selectedIdx >= 0 {
			return t.FormatConfigThemeTab(version, termWidth, statusMsg, activeTheme, pSnap, termHeight, selectedIdx)
		}
		return t.FormatConfigThemeTab(version, termWidth, statusMsg, activeTheme, pSnap, termHeight)
	}
}
