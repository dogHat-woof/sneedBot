// help.go formats the interactive game help guide, navigation cheat sheet,
// and core incremental gameplay mechanics explanations with dynamic pagination.

package ui

import (
	"fmt"
	"strings"

	"sneeder/pkg/player"
	"sneeder/pkg/renderer"
)

// wrapHelpText wraps plain text cleanly into lines where each line's visual width <= maxWidth.
// It prioritizes breaking after punctuation ("; ", ": ", ", ") when available near maxWidth,
// falls back to the last space before maxWidth, and hard-breaks long unbreakable tokens.
func wrapHelpText(text string, maxWidth int) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	if renderer.VisibleLen(text) <= maxWidth || maxWidth <= 0 {
		return []string{text}
	}

	runes := []rune(text)

	// Helper to find the best delimiter split index (e.g. "; ", ": ", ", ")
	findBestDelim := func(sep string, minWidth int) int {
		sepRunes := []rune(sep)
		sepLen := len(sepRunes)
		bestIdx := -1
		curWidth := 0
		for i := 0; i <= len(runes)-sepLen; i++ {
			curWidth += renderer.RuneWidth(runes[i])
			match := true
			for j := 0; j < sepLen; j++ {
				if runes[i+j] != sepRunes[j] {
					match = false
					break
				}
			}
			if match {
				if curWidth <= maxWidth {
					if curWidth >= minWidth {
						bestIdx = i
					}
				} else {
					break
				}
			}
		}
		return bestIdx
	}

	minPunctWidth := max(15, maxWidth/3)

	// Strategy 1: Semicolon split ("; ")
	if semiIdx := findBestDelim("; ", minPunctWidth); semiIdx != -1 {
		line1 := strings.TrimSpace(string(runes[:semiIdx+1]))
		rest := strings.TrimSpace(string(runes[semiIdx+2:]))
		if rest != "" {
			return append([]string{line1}, wrapHelpText(rest, maxWidth)...)
		}
	}

	// Strategy 2: Colon split (": ")
	if colonIdx := findBestDelim(": ", minPunctWidth); colonIdx != -1 {
		line1 := strings.TrimSpace(string(runes[:colonIdx+1]))
		rest := strings.TrimSpace(string(runes[colonIdx+2:]))
		if rest != "" {
			return append([]string{line1}, wrapHelpText(rest, maxWidth)...)
		}
	}

	// Strategy 3: Comma split (", ")
	if commaIdx := findBestDelim(", ", minPunctWidth); commaIdx != -1 {
		line1 := strings.TrimSpace(string(runes[:commaIdx+1]))
		rest := strings.TrimSpace(string(runes[commaIdx+2:]))
		if rest != "" {
			return append([]string{line1}, wrapHelpText(rest, maxWidth)...)
		}
	}

	// Strategy 4: Word split at last space before maxWidth (with orphan word prevention)
	bestSpace := -1
	prevSpace := -1
	curWidth := 0
	for i, r := range runes {
		curWidth += renderer.RuneWidth(r)
		if r == ' ' {
			if curWidth <= maxWidth {
				prevSpace = bestSpace
				bestSpace = i
			} else {
				break
			}
		}
	}

	if bestSpace > 0 {
		restCandidate := strings.TrimSpace(string(runes[bestSpace+1:]))
		if prevSpace > 0 && !strings.Contains(restCandidate, " ") {
			if strings.TrimSpace(string(runes[:prevSpace])) != "" {
				bestSpace = prevSpace
			}
		}

		line1 := strings.TrimSpace(string(runes[:bestSpace]))
		rest := strings.TrimSpace(string(runes[bestSpace+1:]))
		if rest != "" {
			return append([]string{line1}, wrapHelpText(rest, maxWidth)...)
		}
	}

	// Strategy 5: Hard break at maxWidth
	curWidth = 0
	breakIdx := len(runes)
	for i, r := range runes {
		w := renderer.RuneWidth(r)
		if curWidth+w > maxWidth && i > 0 {
			breakIdx = i
			break
		}
		curWidth += w
	}
	if breakIdx > 0 && breakIdx < len(runes) {
		line1 := strings.TrimSpace(string(runes[:breakIdx]))
		rest := strings.TrimSpace(string(runes[breakIdx:]))
		if rest != "" {
			return append([]string{line1}, wrapHelpText(rest, maxWidth)...)
		}
	}
	return []string{text}
}

// wrapStyledLine wraps a styled string with ANSI escape codes so that its visible
// width does not exceed maxWidth, preserving ANSI colors across all resulting lines.
func wrapStyledLine(styledText string, maxWidth int) []string {
	if maxWidth <= 0 {
		return []string{styledText}
	}
	cleanText := ansiPattern.ReplaceAllString(styledText, "")
	if renderer.VisibleLen(cleanText) <= maxWidth {
		return []string{styledText}
	}
	cleanLines := wrapHelpText(cleanText, maxWidth)
	if len(cleanLines) <= 1 {
		return []string{styledText}
	}
	ansiLines := reconstructAnsiLines(styledText, cleanLines)
	if len(ansiLines) == len(cleanLines) {
		return ansiLines
	}
	return cleanLines
}

// helpBlock represents an atomic unit of help content
type helpBlock struct {
	isSectionTitle bool
	sectionIdx     int
	lines          []string
}

func (t *Theme) buildHelpHeader(version string, termWidth int, useCompactHeader bool, totalPages, page int, pSnap player.Snapshot) string {
	var sb LineBuilder
	sb.Grow(4096)
	if useCompactHeader {
		sb.WriteLine(t.formatTextCenter(t.FormatRainbow("sneedBot "+version), termWidth))
		sb.WriteLine(t.formatRainbowHeader("❓ Game Guide & Help", termWidth))
		if totalPages > 1 {
			tracker := fmt.Sprintf("Game Guide & Mechanics  •  Page %d of %d", page+1, totalPages)
			sb.WriteLine(t.formatTextCenter(t.TextBold.Sprint(tracker), termWidth))
			sb.WriteLine(t.formatDelim(termWidth))
		}
	} else {
		sb.WriteLine(t.FormatSubmenuTopBar(version, termWidth, pSnap))
		sb.WriteByte('\n')
		sb.WriteLine(t.formatRainbowHeader("❓ Game Guide & Help", termWidth))
		if totalPages > 1 {
			tracker := fmt.Sprintf("Game Guide & Mechanics  •  Page %d of %d", page+1, totalPages)
			sb.WriteLine(t.formatTextCenter(t.TextBold.Sprint(tracker), termWidth))
			sb.WriteLine(t.formatDelim(termWidth))
		}
	}
	return sb.String()
}

var (
	helpKeys1Page   = []string{"Esc", "qa"}
	helpLabels1Page = []string{"Back", "Quit"}

	helpKeysMultiPage   = []string{"N/P", "Esc", "qa"}
	helpLabelsMultiPage = []string{"Page", "Back", "Quit"}
)

func (t *Theme) buildHelpFooter(termWidth int, totalPages int, statusMsg string) string {
	var sb LineBuilder
	sb.Grow(4096)
	sb.WriteLine(t.formatDelim(termWidth))
	if totalPages > 1 {
		sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(helpKeysMultiPage, helpLabelsMultiPage, termWidth), termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(helpKeys1Page, helpLabels1Page, termWidth), termWidth))
	}
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else if totalPages > 1 {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Press [N/P] to turn pages, or [Esc] Back to Logs"), termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Press [Esc] Back to Logs"), termWidth))
	}
	sb.WriteByte('\n')
	return sb.String()
}

// FormatHelpMenu renders a comprehensive guide explaining universal navigation
// and the core idle incremental combat loop (Fight, Upgrade, Travel, Repeat)
// with height-aware dynamic pagination and width-aware word wrapping.
// On wide displays (termWidth >= 104), it renders Section 1 and Section 2
// as side-by-side framed cards when vertical terminal height allows.
func (t *Theme) FormatHelpMenu(version string, termWidth, termHeight, page int, statusMsg string, pSnap player.Snapshot) (string, int) {
	if termWidth <= 0 {
		termWidth = 80
	}

	boxWidth := min(termWidth, 86)
	if termWidth < 45 {
		boxWidth = termWidth
	}
	contentWidth := boxWidth - 4
	if contentWidth < 16 {
		contentWidth = max(16, termWidth-4)
	}
	sectionContentWidth := max(16, contentWidth-2)

	navItems := []struct {
		tag  string
		desc string
	}{
		{tag: "[L] Logs", desc: "Live auto-combat battle feed and primary screen."},
		{tag: "[U] Upgrades", desc: "Permanent stat upgrades; [R] Roll Tickets; [Tab] Sorcery Spellbook."},
		{tag: "[Z] Zones", desc: "Travel between unlocked world regions (boss-gated)."},
		{tag: "[S] Stats", desc: "Attributes, Lifetime Records, Achievements, Bestiary; [Tab] cycles tabs."},
		{tag: "[P] Pets", desc: "Battle companions, equip active pet & unlock hero buffs."},
		{tag: "[C] Themes", desc: "Configuration: Themes, log filters, modular layout blocks; [Tab] cycles."},
		{tag: "[Tab] Tabs", desc: "Switch tabs within Upgrades/Sorcery, Stats, and Configuration."},
		{tag: "[H] Help", desc: "View this game guide anytime from the base Log Viewer."},
		{tag: "[T] Top", desc: "Covert Unix top-style disguise monitor with live combat ticker."},
		{tag: "[V] Visualizer", desc: "Dedicated combat wave visualizer; [M] Mode, [G] Glyph, [S] Speed, [R] Reset."},
		{tag: "[Esc] Back", desc: "Return to the base battle log viewer from any screen."},
		{tag: "[qa] Quit", desc: "Atomically save game and return to Character Select."},
	}

	loopSteps := []struct {
		num     string
		title   string
		summary string
		bullets []string
	}{
		{
			num:     "1. ",
			title:   "Auto-Combat",
			summary: t.Text.Sprint("Battles run continuously in the background."),
			bullets: []string{
				t.Hint.Sprint("Attacks roll accuracy, critical strikes (") + t.CritHit.Sprint("⚡ CRIT!") + t.Hint.Sprint("), lifesteal (") + t.Heal.Sprint("💚") + t.Hint.Sprint("), and double hits (") + t.DoubleHitBold.Sprint("⚔️ DOUBLE!") + t.Hint.Sprint("). Defeat grants XP, currencies, and elemental gems."),
				t.Hint.Sprint("If defeated, Auto-Healer reports countdown ticks every 5s before reviving you."),
			},
		},
		{
			num:     "2. ",
			title:   "Upgrades",
			summary: t.Text.Sprint("Enter ") + t.TextBold.Sprint("[U]") + t.Text.Sprint(" to boost HP, Attack, Speed, Crits & more (up to Lvl 99)."),
			bullets: []string{
				t.Hint.Sprint("Costs scale across 5 tiers: Iron → Silver → Gold → Tickets."),
				t.Hint.Sprint("Tickets can be redeemed [R] for lucky rolls: 1-5 upgrades per ticket (5th ticket: 3+ guaranteed!)."),
				t.Hint.Sprint("Press [Tab] to flip between Permanent Upgrades and the Sorcery Spellbook."),
			},
		},
		{
			num:     "3. ",
			title:   "Sorcery",
			summary: t.Text.Sprint("Cast elemental magic from ") + t.TextBold.Sprint("[U]") + t.Text.Sprint(" (press ") + t.TextBold.Sprint("[Tab]") + t.Text.Sprint(" for Spellbook)."),
			bullets: []string{
				func() string {
					windIcon := "🌪️"
					if renderer.VS16EmojiWidth() == 1 {
						windIcon = "🌪️ "
					}
					return t.Hint.Sprint("Enemies drop elemental gems: Earth (") + t.GreenBold.Sprint("🪨") + t.Hint.Sprint("), Fire (") + t.RedBold.Sprint("🔥") + t.Hint.Sprint("), Water (") + t.LightBlueBold.Sprint("💧") + t.Hint.Sprint("), Wind (") + t.YellowBold.Sprint(windIcon) + t.Hint.Sprint("). Zones feature elemental affinities.")
				}(),
				t.Hint.Sprint("Unlock spells using gems and equip 1 spell at a time for automatic combat casting:"),
				t.Hint.Sprint("  • Earth: Verdant Growth (healing over time), Toxic Spores (poison damage)."),
				t.Hint.Sprint("  • Fire: Flame Burst (burst damage), Molten Core (hybrid damage & burn)."),
				t.Hint.Sprint("  • Water: Cleansing Spring (large instant heal), Tidal Wave (surging damage)."),
				t.Hint.Sprint("  • Wind: Zephyr Flurry (haste/speed buff), Tailwind Surge (crit chance & damage buff)."),
				t.Hint.Sprint("Upgrade spells up to Lvl 99 with gems [U] to reduce cooldowns and amplify elemental effects."),
			},
		},
		{
			num:     "4. ",
			title:   "New Zones",
			summary: t.Text.Sprint("Defeat each region's boss to unlock the next zone in ") + t.TextBold.Sprint("[Z]") + t.Text.Sprint("."),
			bullets: []string{
				t.Hint.Sprint("From Prospering Grounds to Susurrous Cave (plus Enigmatic Abysm at Lvl 99)."),
				t.Hint.Sprint("Deeper zones spawn fiercer monsters and bosses with elemental affinities and richer gem rewards."),
				t.Hint.Sprint("Zone Mastery: battling earns zone XP (up to Lvl 99) for up to +20% XP & drop buffs!"),
			},
		},
		{
			num:     "5. ",
			title:   "Companions",
			summary: t.Text.Sprint("Unlock up to 6 battle pets via Bestiary in ") + t.TextBold.Sprint("[P]") + t.Text.Sprint("."),
			bullets: []string{
				t.Hint.Sprint("Pets attack alongside you, grant hero buffs (Hit/Crit/Double), and level up with XP."),
			},
		},
		{
			num:     "6. ",
			title:   "Repeat",
			summary: t.Text.Sprint("Strengthen stats, master sorcery schools, farm rare drops, and fill the Bestiary!"),
		},
	}

	renderNavLines := func(availWidth int) []string {
		var res []string
		for _, item := range navItems {
			padLen := (12 - renderer.VisibleLen(item.tag)) + 1
			pad := strings.Repeat(" ", max(1, padLen))
			prefix := t.TextBold.Sprint(item.tag) + t.Hint.Sprint(pad+"- ")
			prefixWidth := 15

			if availWidth >= 32 {
				descWidth := availWidth - prefixWidth
				if prefixWidth+renderer.VisibleLen(item.desc) <= availWidth {
					res = append(res, "  "+prefix+t.Hint.Sprint(item.desc))
				} else {
					wrapped := wrapHelpText(item.desc, descWidth)
					if len(wrapped) > 0 {
						res = append(res, "  "+prefix+t.Hint.Sprint(wrapped[0]))
						hangIndent := strings.Repeat(" ", prefixWidth)
						for k := 1; k < len(wrapped); k++ {
							res = append(res, "  "+hangIndent+t.Hint.Sprint(wrapped[k]))
						}
					}
				}
			} else {
				res = append(res, "  "+t.TextBold.Sprint(item.tag)+t.Hint.Sprint(":"))
				avail := max(10, availWidth-2)
				wrapped := wrapHelpText(item.desc, avail)
				for _, wl := range wrapped {
					res = append(res, "    "+t.Hint.Sprint(wl))
				}
			}
		}
		return res
	}

	renderLoopLines := func(availWidth int) []string {
		var res []string
		for idx, step := range loopSteps {
			if idx > 0 {
				res = append(res, "")
			}
			stepTag := step.num + step.title
			targetTagWidth := 14
			padLen := (targetTagWidth - len(stepTag)) + 1
			pad := strings.Repeat(" ", max(1, padLen))
			prefix := t.AltTextBold.Sprint(stepTag) + t.AltTextBold.Sprint(pad+": ")
			prefixWidth := 17

			if availWidth >= 36 {
				summaryWidth := availWidth - prefixWidth
				if prefixWidth+renderer.VisibleLen(step.summary) <= availWidth {
					res = append(res, "  "+prefix+step.summary)
				} else {
					wrapped := wrapStyledLine(step.summary, summaryWidth)
					if len(wrapped) > 0 {
						res = append(res, "  "+prefix+wrapped[0])
						hangIndent := strings.Repeat(" ", prefixWidth)
						for k := 1; k < len(wrapped); k++ {
							res = append(res, "  "+hangIndent+wrapped[k])
						}
					}
				}
			} else {
				res = append(res, "  "+t.AltTextBold.Sprint(stepTag+":"))
				avail := max(10, availWidth-3)
				wrapped := wrapStyledLine(step.summary, avail)
				for _, wl := range wrapped {
					res = append(res, "     "+wl)
				}
			}

			for _, bullet := range step.bullets {
				bulletWidth := max(10, availWidth-5)
				if 5+renderer.VisibleLen(bullet) <= availWidth {
					res = append(res, "     "+bullet)
				} else {
					wrapped := wrapStyledLine(bullet, bulletWidth)
					for _, wl := range wrapped {
						res = append(res, "     "+wl)
					}
				}
			}
		}
		return res
	}

	// Dynamic Widescreen Side-by-Side adaptation (Section 1 Left, Section 2 Right)
	if termWidth >= 104 {
		sideBoxWidth := min(termWidth-4, 150+max(0, termWidth-150)/2)
		colWidthA := (sideBoxWidth - 2) / 2
		colWidthB := sideBoxWidth - 2 - colWidthA

		linesA := renderNavLines(colWidthA - 4)
		linesB := renderLoopLines(colWidthB - 4)

		sideCardHeight := max(len(linesA), len(linesB)) + 2

		testHeader := t.buildHelpHeader(version, termWidth, false, 1, 0, pSnap)
		testFooter := t.buildHelpFooter(termWidth, 1, statusMsg)
		hCount := len(strings.Split(strings.TrimRight(testHeader, "\r\n"), "\n"))
		fCount := len(strings.Split(strings.TrimRight(testFooter, "\r\n"), "\n"))
		neededHeight := sideCardHeight + hCount + fCount

		if termHeight <= 0 || termHeight >= neededHeight-2 {
			cardA := t.FrameBlock("🗺️ Universal Navigation", linesA, colWidthA, sideCardHeight, t.LightGreenBold)
			cardB := t.FrameBlock("⚔️ The Gameplay Loop", linesB, colWidthB, sideCardHeight, t.LightGreenBold)

			var sb LineBuilder
			sb.Grow(4096)
			sb.WriteString(testHeader)
			for _, l := range t.renderSideBySideCards(cardA, cardB, colWidthA, colWidthB, termWidth) {
				sb.WriteLine(l)
			}
			sb.WriteString(testFooter)
			return strings.TrimRight(sb.String(), "\r\n"), 1
		}
	}

	var blocks []helpBlock

	// ---------------------------------------------------------
	// Section 1: Universal Navigation
	// ---------------------------------------------------------
	title1 := "🗺️ Universal Navigation (Flat Menus)"
	var title1Lines []string
	if renderer.VisibleLen(title1) <= sectionContentWidth {
		title1Lines = []string{t.TextBold.Sprint(title1)}
	} else {
		title1Lines = wrapStyledLine(t.TextBold.Sprint(title1), sectionContentWidth)
	}
	blocks = append(blocks, helpBlock{
		isSectionTitle: true,
		sectionIdx:     1,
		lines:          title1Lines,
	})

	for _, item := range navItems {
		var itemLines []string
		padLen := (12 - renderer.VisibleLen(item.tag)) + 1
		pad := strings.Repeat(" ", max(1, padLen))
		prefix := t.TextBold.Sprint(item.tag) + t.Hint.Sprint(pad+"- ")
		prefixWidth := 15

		if sectionContentWidth >= 32 {
			descWidth := sectionContentWidth - prefixWidth
			if prefixWidth+renderer.VisibleLen(item.desc) <= sectionContentWidth {
				itemLines = append(itemLines, "  "+prefix+t.Hint.Sprint(item.desc))
			} else {
				wrapped := wrapHelpText(item.desc, descWidth)
				if len(wrapped) > 0 {
					itemLines = append(itemLines, "  "+prefix+t.Hint.Sprint(wrapped[0]))
					hangIndent := strings.Repeat(" ", prefixWidth)
					for k := 1; k < len(wrapped); k++ {
						itemLines = append(itemLines, "  "+hangIndent+t.Hint.Sprint(wrapped[k]))
					}
				}
			}
		} else {
			itemLines = append(itemLines, "  "+t.TextBold.Sprint(item.tag)+t.Hint.Sprint(":"))
			avail := max(10, sectionContentWidth-2)
			wrapped := wrapHelpText(item.desc, avail)
			for _, wl := range wrapped {
				itemLines = append(itemLines, "    "+t.Hint.Sprint(wl))
			}
		}
		blocks = append(blocks, helpBlock{
			isSectionTitle: false,
			sectionIdx:     1,
			lines:          itemLines,
		})
	}

	// ---------------------------------------------------------
	// Section 2: The Gameplay Loop
	// ---------------------------------------------------------
	title2 := "⚔️ The Gameplay Loop (Fight, Upgrade, Cast, Travel, Repeat)"
	var title2Lines []string
	if renderer.VisibleLen(title2) <= sectionContentWidth {
		title2Lines = []string{t.TextBold.Sprint(title2)}
	} else {
		title2Lines = wrapStyledLine(t.TextBold.Sprint(title2), sectionContentWidth)
	}
	blocks = append(blocks, helpBlock{
		isSectionTitle: true,
		sectionIdx:     2,
		lines:          title2Lines,
	})

	for _, step := range loopSteps {
		var stepLines []string
		stepTag := step.num + step.title
		targetTagWidth := 14
		padLen := (targetTagWidth - len(stepTag)) + 1
		pad := strings.Repeat(" ", max(1, padLen))
		prefix := t.AltTextBold.Sprint(stepTag) + t.AltTextBold.Sprint(pad+": ")
		prefixWidth := 17

		if sectionContentWidth >= 36 {
			summaryWidth := sectionContentWidth - prefixWidth
			if prefixWidth+renderer.VisibleLen(step.summary) <= sectionContentWidth {
				stepLines = append(stepLines, "  "+prefix+step.summary)
			} else {
				wrapped := wrapStyledLine(step.summary, summaryWidth)
				if len(wrapped) > 0 {
					stepLines = append(stepLines, "  "+prefix+wrapped[0])
					hangIndent := strings.Repeat(" ", prefixWidth)
					for k := 1; k < len(wrapped); k++ {
						stepLines = append(stepLines, "  "+hangIndent+wrapped[k])
					}
				}
			}
		} else {
			stepLines = append(stepLines, "  "+t.AltTextBold.Sprint(stepTag+":"))
			avail := max(10, sectionContentWidth-3)
			wrapped := wrapStyledLine(step.summary, avail)
			for _, wl := range wrapped {
				stepLines = append(stepLines, "     "+wl)
			}
		}

		for _, bullet := range step.bullets {
			bulletWidth := max(10, sectionContentWidth-5)
			if 5+renderer.VisibleLen(bullet) <= sectionContentWidth {
				stepLines = append(stepLines, "     "+bullet)
			} else {
				wrapped := wrapStyledLine(bullet, bulletWidth)
				for _, wl := range wrapped {
					stepLines = append(stepLines, "     "+wl)
				}
			}
		}

		blocks = append(blocks, helpBlock{
			isSectionTitle: false,
			sectionIdx:     2,
			lines:          stepLines,
		})
	}

	// ---------------------------------------------------------
	// Dynamic Height-Aware Pagination Partitioning
	// ---------------------------------------------------------
	useCompactHeader := termHeight > 0 && termHeight < 32

	// Measure exact overhead dynamically
	testHeader := t.buildHelpHeader(version, termWidth, useCompactHeader, 2, 0, pSnap)
	testFooter := t.buildHelpFooter(termWidth, 2, statusMsg)

	headerLines := len(strings.Split(strings.TrimRight(testHeader, "\r\n"), "\n"))
	footerLines := len(strings.Split(strings.TrimRight(testFooter, "\r\n"), "\n"))
	overheadLines := headerLines + footerLines + 2 // +2 for framed box top & bottom borders

	availableLines := max(2, termHeight-overheadLines)

	totalContentLines := 0
	for i, b := range blocks {
		totalContentLines += len(b.lines)
		if i > 0 {
			if b.isSectionTitle || (b.sectionIdx == 2 && !b.isSectionTitle) {
				totalContentLines++
			}
		}
	}

	var pages [][]string
	if termHeight <= 0 || availableLines >= totalContentLines {
		var allLines []string
		for i, b := range blocks {
			if i > 0 {
				if b.isSectionTitle || (b.sectionIdx == 2 && !b.isSectionTitle) {
					allLines = append(allLines, "")
				}
			}
			allLines = append(allLines, b.lines...)
		}
		pages = [][]string{allLines}
	} else {
		var curPage []string
		for i := 0; i < len(blocks); i++ {
			b := blocks[i]

			// Section title starts a fresh page if curPage already has content
			if b.isSectionTitle && len(curPage) > 0 {
				pages = append(pages, curPage)
				curPage = nil
			}

			// Add continuation header if a gameplay loop step starts a new page without title
			var blockLines []string
			if len(curPage) == 0 && b.sectionIdx == 2 && !b.isSectionTitle {
				blockLines = append(blockLines, t.TextBold.Sprint("⚔️ The Gameplay Loop (Continued)"))
			}

			hasBlankSep := false
			if len(curPage) > 0 {
				if b.sectionIdx == 2 && !b.isSectionTitle {
					hasBlankSep = true
				}
			}

			needed := len(blockLines) + len(b.lines)
			if hasBlankSep {
				needed++
			}

			if len(curPage) > 0 && len(curPage)+needed > availableLines {
				pages = append(pages, curPage)
				curPage = nil
				hasBlankSep = false
				blockLines = nil
				if b.sectionIdx == 2 && !b.isSectionTitle {
					blockLines = append(blockLines, t.TextBold.Sprint("⚔️ The Gameplay Loop (Continued)"))
				}
			}

			if hasBlankSep {
				curPage = append(curPage, "")
			}
			if len(blockLines) > 0 {
				curPage = append(curPage, blockLines...)
			}

			// If current page plus block exceeds availableLines, split lines defensively
			if len(curPage)+len(b.lines) > availableLines && availableLines > 0 {
				for _, l := range b.lines {
					if len(curPage) >= availableLines {
						pages = append(pages, curPage)
						curPage = nil
					}
					curPage = append(curPage, l)
				}
			} else {
				curPage = append(curPage, b.lines...)
			}
		}

		if len(curPage) > 0 {
			pages = append(pages, curPage)
		}
	}

	totalPages := len(pages)
	if totalPages == 0 {
		totalPages = 1
		pages = [][]string{{""}}
	}

	page = max(0, min(page, totalPages-1))
	activePageLines := pages[page]

	// ---------------------------------------------------------
	// Render Screen Frame
	// ---------------------------------------------------------
	var sb LineBuilder
	sb.Grow(4096)

	// 1. Header Banner & Title
	headerStr := t.buildHelpHeader(version, termWidth, useCompactHeader, totalPages, page, pSnap)
	sb.WriteString(headerStr)

	// 2. Active Page Content in Framed Box with unique light green border
	card := t.FrameBlock("📖 Adventurer's Manual", activePageLines, boxWidth, len(activePageLines)+2, t.LightGreenBold)
	for _, l := range card {
		sb.WriteLine(t.formatTextCenter(l, termWidth))
	}

	// 3. Footer Navigation
	footerStr := t.buildHelpFooter(termWidth, totalPages, statusMsg)
	sb.WriteString(footerStr)

	return strings.TrimRight(sb.String(), "\r\n"), totalPages
}
