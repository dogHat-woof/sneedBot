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
	switch activeTab {
	case 1:
		tab1 = t.OrangeBold.Sprint("[C] Color Themes (Active)")
		tab2 = t.Orange.Sprint("[F] Log Filters")
		tab3 = t.Orange.Sprint("[B] Layout Blocks")
	case 2:
		tab1 = t.Orange.Sprint("[C] Color Themes")
		tab2 = t.OrangeBold.Sprint("[F] Log Filters (Active)")
		tab3 = t.Orange.Sprint("[B] Layout Blocks")
	default:
		tab1 = t.Orange.Sprint("[C] Color Themes")
		tab2 = t.Orange.Sprint("[F] Log Filters")
		tab3 = t.OrangeBold.Sprint("[B] Layout Blocks (Active)")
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
	configFilterKeys   = []string{"1-7", "8", "C", "B", "Esc", "qa"}
	configFilterLabels = []string{"Toggle", "Reset", "Themes", "Blocks", "Back", "Quit"}

	configThemeKeys   = []string{"1-8", "C", "F", "B", "Esc", "qa"}
	configThemeLabels = []string{"Select", "Cycle", "Filters", "Blocks", "Back", "Quit"}

	configBlocksKeys   = []string{"↑/↓", "Enter", "W", "U/D", "M", "R", "Esc", "qa"}
	configBlocksLabels = []string{"Select", "Toggle", "Width", "Move", "Layout", "Reset", "Back", "Quit"}
)

// FormatLogFiltersMenu renders the log stream filter configuration screen (Tab 2 of Config).
func (t *Theme) FormatLogFiltersMenu(version string, termWidth int, statusMsg string, filters player.LogFilterConfig, pSnap player.Snapshot) string {
	var sb LineBuilder
	sb.Grow(4096)

	// Header
	sb.WriteLine(t.FormatSubmenuTopBar(version, termWidth, pSnap))
	sb.WriteByte('\n')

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
		{"6", "💰", "Resource Gain Logs", filters.ShowResources, "Loot dropped from defeats: Iron, Silver, Gold, Tickets & XP"},
		{"7", "💚", "System & Recovery", filters.ShowSystem, "Auto-Healer passive HP regeneration and revival countdowns"},
	}

	boxWidth := min(termWidth-4, 84)
	if boxWidth < 24 {
		boxWidth = termWidth
	}
	contentWidth := max(20, boxWidth-4)
	leftPad := "  "

	if termWidth >= 104 {
		sideBoxWidth := min(termWidth-4, 140+max(0, termWidth-140)/2)
		colWidthA := (sideBoxWidth - 2) / 2
		colWidthB := sideBoxWidth - 2 - colWidthA
		innerA := max(20, colWidthA-4)
		innerB := max(20, colWidthB-4)

		formatOptLines := func(opts []filterOption, width int) []string {
			var res []string
			for idx, opt := range opts {
				keyBadge := t.OpenBracket + t.ID.Sprint(opt.key) + t.CloseBracket
				nameStr := fmt.Sprintf("%s %-20s", opt.icon, opt.name+":")
				badge := formatToggleBadge(opt.enabled, t)

				line1 := fmt.Sprintf("  %s %s %s", keyBadge, t.TextBold.Sprint(nameStr), badge)
				res = append(res, line1)

				descLine := fmt.Sprintf("        %s", t.Hint.Sprint("└─ "+opt.desc))
				if renderer.VisibleLen(descLine) > width {
					wrapped := t.WrapStatusMessage(descLine, width)
					for wl := range strings.SplitSeq(wrapped, "\n") {
						res = append(res, wl)
					}
				} else {
					res = append(res, descLine)
				}
				if idx < len(opts)-1 {
					res = append(res, "")
				}
			}
			return res
		}

		filterLinesA := formatOptLines(options[:4], innerA)
		filterLinesB := formatOptLines(options[4:], innerB)

		filterLinesB = append(filterLinesB, "", fmt.Sprintf("  %s %s", t.OpenBracket+t.ID.Sprint("8")+t.CloseBracket, t.AltTextBold.Sprint("🔄 Reset All Filters to Default")))
		filterLinesB = append(filterLinesB, fmt.Sprintf("        %s", t.Hint.Sprint("└─ Autosave OFF, Combat ON")))

		cardHeight := max(len(filterLinesA), len(filterLinesB)) + 2
		cardA := t.FrameBlock("📜 Combat & Entity Filters [1-4]", filterLinesA, colWidthA, cardHeight, t.OrangeBold)
		cardB := t.FrameBlock("🏆 Rewards & System Filters [5-8]", filterLinesB, colWidthB, cardHeight, t.OrangeBold)

		for _, l := range t.renderSideBySideCards(cardA, cardB, colWidthA, colWidthB, termWidth) {
			sb.WriteLine(l)
		}
	} else {
		var filterLines []string
		for _, opt := range options {
			keyBadge := t.OpenBracket + t.ID.Sprint(opt.key) + t.CloseBracket
			nameStr := fmt.Sprintf("%s %-20s", opt.icon, opt.name+":")
			badge := formatToggleBadge(opt.enabled, t)

			line1 := fmt.Sprintf("%s%s %s %s", leftPad, keyBadge, t.TextBold.Sprint(nameStr), badge)
			filterLines = append(filterLines, line1)

			descLine := fmt.Sprintf("%s      %s", leftPad, t.Hint.Sprint("└─ "+opt.desc))
			if renderer.VisibleLen(descLine) > contentWidth && boxWidth > 25 {
				wrapped := t.WrapStatusMessage(descLine, contentWidth)
				for wl := range strings.SplitSeq(wrapped, "\n") {
					filterLines = append(filterLines, wl)
				}
			} else {
				filterLines = append(filterLines, descLine)
			}
			filterLines = append(filterLines, "")
		}

		resetLine := fmt.Sprintf("%s%s %s", leftPad, t.OpenBracket+t.ID.Sprint("8")+t.CloseBracket, t.AltTextBold.Sprint("🔄 Reset All Filters to Default (Autosave OFF, Combat ON)"))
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
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Press [Tab] switch tabs, [1-7] toggle, [8] reset, or [Esc] Back to Logs"), termWidth))
	}
	sb.WriteByte('\n')

	return strings.TrimRight(sb.String(), "\r\n")
}

// FormatConfigThemeTab renders Tab 1 of the configuration menu (Themes with Config header and tabs).
func (t *Theme) FormatConfigThemeTab(version string, termWidth int, statusMsg string, activeTheme string, pSnap player.Snapshot, termHeight ...int) string {
	var sb LineBuilder
	sb.Grow(4096)

	// Header
	sb.WriteLine(t.FormatSubmenuTopBar(version, termWidth, pSnap))
	sb.WriteByte('\n')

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

	boxWidth := min(termWidth-4, 84)
	if boxWidth < 24 {
		boxWidth = termWidth
	}

	compact := len(termHeight) > 0 && termHeight[0] > 0 && termHeight[0] < 34

	if termWidth >= 104 {
		sideBoxWidth := min(termWidth-4, 140+max(0, termWidth-140)/2)
		colWidthA := (sideBoxWidth - 2) / 2
		colWidthB := sideBoxWidth - 2 - colWidthA

		var themeLinesA, themeLinesB []string
		for i, r := range rows {
			if i < 4 {
				themeLinesA = append(themeLinesA, "  "+r.titleLine)
				themeLinesA = append(themeLinesA, "  "+r.descLine)
			} else {
				themeLinesB = append(themeLinesB, "  "+r.titleLine)
				themeLinesB = append(themeLinesB, "  "+r.descLine)
			}
		}

		cardHeight := max(len(themeLinesA), len(themeLinesB)) + 2
		cardA := t.FrameBlock("🎨 Color Themes [1-4]", themeLinesA, colWidthA, cardHeight, t.OrangeBold)
		cardB := t.FrameBlock("🎨 Color Themes [5-8]", themeLinesB, colWidthB, cardHeight, t.OrangeBold)

		for _, l := range t.renderSideBySideCards(cardA, cardB, colWidthA, colWidthB, termWidth) {
			sb.WriteLine(l)
		}
		sb.WriteByte('\n')

		// Update boxWidth to match the sideBoxWidth for the preview card
		boxWidth = sideBoxWidth
	} else {
		var themeLines []string
		for _, r := range rows {
			themeLines = append(themeLines, "  "+r.titleLine)
			if !compact {
				themeLines = append(themeLines, "  "+r.descLine)
			}
		}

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
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Press [Tab] switch tabs, [1-8] choose theme, [C] to cycle, or [Esc] Back to Logs"), termWidth))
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
		name string
		icon string
	}{
		player.BlockBars:         {"Vitality & Combat Bars", "📊"},
		player.BlockLocation:     {"Location & Zone Mastery", "🧭"},
		player.BlockCombatStats:  {"Live Combat Stats", "⚔️"},
		player.BlockSorcery:      {"Equipped Sorcery & Magic", "📖"},
		player.BlockVisualizer:   {"Clash Visualizer", "💥"},
		player.BlockLogs:         {"Live Combat Logs", "📜"},
		player.BlockAchievements: {"Closest Achievements", "🏆"},
		player.BlockSession:      {"Current Session Overview", "🕒"},
		player.BlockResources:    {"Total Resources", "💰"},
		player.BlockUpgrades:     {"Closest Upgrade", "⚡"},
		player.BlockPet:          {"Companion Pet Stats", "🐾"},
		player.BlockAbyssal:      {"Abyssal Masteries", "🔮"},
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

			nameLen := 25
			if colWidth < 68 {
				nameLen = 18
			}
			iconBadge := padIcon(meta.icon)
			nameTrunc := renderer.TruncateVisible(meta.name, nameLen)
			nameStr := padRight(nameTrunc, nameLen)

			upBtn := t.Hint.Sprint("[ ▲ Up ]")
			downBtn := t.Hint.Sprint("[ ▼ Down ]")
			if i == selectedIdx {
				upBtn = t.Highlight.Sprint("[ ▲ Up ]")
				downBtn = t.Highlight.Sprint("[ ▼ Down ]")
			}
			if colWidth < 74 {
				upBtn = t.Hint.Sprint("[▲]")
				downBtn = t.Hint.Sprint("[▼]")
				if i == selectedIdx {
					upBtn = t.Highlight.Sprint("[▲]")
					downBtn = t.Highlight.Sprint("[▼]")
				}
			}

			return fmt.Sprintf(" %s%s %s%s %s %s %s %s",
				cursor,
				posBadge,
				iconBadge,
				t.TextBold.Sprint(nameStr),
				statusBadge,
				widthBadge,
				upBtn,
				downBtn,
			)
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
		cardA := t.FrameBlock(fmt.Sprintf("🧩 Modular Blocks [1-%d]", len(rowsA)), rowsA, colWidthA, cardHeight, t.OrangeBold)
		cardB := t.FrameBlock(fmt.Sprintf("🧩 Modular Blocks [%d-%d]", len(rowsA)+1, len(visibleOrder)), rowsB, colWidthB, cardHeight, t.OrangeBold)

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

			nameLen := 25
			if boxWidth < 70 {
				nameLen = 19
			}
			iconBadge := padIcon(meta.icon)
			nameTrunc := renderer.TruncateVisible(meta.name, nameLen)
			nameStr := padRight(nameTrunc, nameLen)

			upBtn := t.Hint.Sprint("[ ▲ Up ]")
			downBtn := t.Hint.Sprint("[ ▼ Down ]")
			if i == selectedIdx {
				upBtn = t.Highlight.Sprint("[ ▲ Up ]")
				downBtn = t.Highlight.Sprint("[ ▼ Down ]")
			}
			if boxWidth < 74 {
				upBtn = t.Hint.Sprint("[▲]")
				downBtn = t.Hint.Sprint("[▼]")
				if i == selectedIdx {
					upBtn = t.Highlight.Sprint("[▲]")
					downBtn = t.Highlight.Sprint("[▼]")
				}
			}

			rowLine := fmt.Sprintf("%s%s%s %s%s %s %s %s %s",
				leftPad,
				cursor,
				posBadge,
				iconBadge,
				t.TextBold.Sprint(nameStr),
				statusBadge,
				widthBadge,
				upBtn,
				downBtn,
			)
			blockLines = append(blockLines, rowLine)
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
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Press [↑/↓/←/→] select, [Enter] toggle, [W] width (split/full), [U/D] move, [M] layout, or [Esc] Back"), termWidth))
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
	selectedBlockIdx := 0
	if len(optArgs) > 0 {
		termHeight = optArgs[0]
	}
	if len(optArgs) > 1 {
		selectedBlockIdx = optArgs[1]
	}

	switch activeTab {
	case 2:
		return t.FormatLogFiltersMenu(version, termWidth, statusMsg, filters, pSnap)
	case 3:
		return t.FormatConfigBlocksTab(version, termWidth, statusMsg, pSnap, selectedBlockIdx, termHeight)
	default:
		return t.FormatConfigThemeTab(version, termWidth, statusMsg, activeTheme, pSnap, termHeight)
	}
}
