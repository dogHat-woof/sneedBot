// help.go formats the interactive game help guide, navigation cheat sheet,
// and core incremental gameplay mechanics explanations with dynamic pagination.

package ui

import (
	"fmt"
	"strings"

	"github.com/mattn/go-runewidth"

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
			curWidth += runewidth.RuneWidth(runes[i])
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
		curWidth += runewidth.RuneWidth(r)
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
		w := runewidth.RuneWidth(r)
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

func (t *Theme) buildHelpHeader(version string, termWidth int, useCompactHeader bool, pSnap player.Snapshot, totalPages, page int) string {
	var sb LineBuilder
	if useCompactHeader {
		sb.WriteLine(t.formatTextCenter(t.FormatRainbow("sneedBot "+version), termWidth))
		if pSnap.Name != "" {
			sb.WriteString(t.FormatPlayerSummaryBlock(pSnap, termWidth))
		}
		sb.WriteLine(t.formatRainbowHeader("❓ Game Guide & Help", termWidth))
		if totalPages > 1 {
			tracker := fmt.Sprintf("Game Guide & Mechanics  •  Page %d of %d", page+1, totalPages)
			sb.WriteLine(t.formatTextCenter(t.TextBold.Sprint(tracker), termWidth))
			sb.WriteLine(t.formatDelim(termWidth))
		}
	} else {
		sb.WriteLine(t.formatASCIIBlockCenter(sneedBotLogo(), termWidth))
		sb.WriteByte('\n')
		sb.WriteLine(t.formatTextCenter(t.FormatRainbow(version), termWidth))
		sb.WriteByte('\n')
		if pSnap.Name != "" {
			sb.WriteString(t.FormatPlayerSummaryBlock(pSnap, termWidth))
			sb.WriteByte('\n')
		}
		sb.WriteLine(t.formatRainbowHeader("❓ Game Guide & Help", termWidth))
		if totalPages > 1 {
			tracker := fmt.Sprintf("Game Guide & Mechanics  •  Page %d of %d", page+1, totalPages)
			sb.WriteLine(t.formatTextCenter(t.TextBold.Sprint(tracker), termWidth))
			sb.WriteLine(t.formatDelim(termWidth))
		}
	}
	return sb.String()
}

func (t *Theme) buildHelpFooter(termWidth int, totalPages int, statusMsg string) string {
	var sb LineBuilder
	sb.WriteLine(t.formatDelim(termWidth))
	var keys, labels []string
	if totalPages > 1 {
		keys = []string{"N/P", "Esc", "qa"}
		labels = []string{"Page", "Back", "Quit"}
	} else {
		keys = []string{"Esc", "qa"}
		labels = []string{"Back", "Quit"}
	}
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(keys, labels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else if totalPages > 1 {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Press [N/P] to turn pages, or [Esc] Back to Logs"), termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Press [Esc] Back to Logs"), termWidth))
	}
	sb.WriteString(t.inputFormatter(">>"))
	return sb.String()
}

// FormatHelpMenu renders a comprehensive guide explaining universal navigation
// and the core idle incremental combat loop (Fight, Upgrade, Travel, Repeat)
// with height-aware dynamic pagination and width-aware word wrapping.
func (t *Theme) FormatHelpMenu(version string, termWidth, termHeight, page int, statusMsg string, pSnap player.Snapshot) (string, int) {
	if termWidth <= 0 {
		termWidth = 80
	}

	margin := 2
	if termWidth < 45 {
		margin = 1
	}

	contentWidth := termWidth - (margin * 2)
	if contentWidth > 84 {
		contentWidth = 84
	}
	if contentWidth < 20 {
		contentWidth = termWidth
	}
	sectionContentWidth := max(16, contentWidth-2)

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

	navItems := []struct {
		tag  string
		desc string
	}{
		{tag: "[L] Logs", desc: "Live auto-combat battle feed and primary screen."},
		{tag: "[U] Upgrades", desc: "Spend Iron, Silver, Gold on 9 permanent stats; [R] Roll Tickets."},
		{tag: "[Z] Zones", desc: "Travel between unlocked world regions (level-gated)."},
		{tag: "[S] Stats", desc: "Bestiary, Lifetime Records, Achievements, Attributes."},
		{tag: "[P] Pets", desc: "Battle companions, equip active pet & unlock hero buffs."},
		{tag: "[C] Themes", desc: "Configuration: Color themes & combat log stream filters."},
		{tag: "[H] Help", desc: "View this game guide anytime from the base Log Viewer."},
		{tag: "[T] Top", desc: "Covert Unix top-style disguise monitor."},
		{tag: "[Esc] Back", desc: "Return to the base battle log viewer from any screen."},
		{tag: "[qa] Quit", desc: "Atomically save game and return to Character Select."},
	}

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
	title2 := "⚔️ The Gameplay Loop (Fight, Upgrade, Travel, Repeat)"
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
				t.Hint.Sprint("Attacks roll accuracy, critical strikes (") + t.CritHit.Sprint("⚡ CRIT!") + t.Hint.Sprint("), lifesteal (") + t.Heal.Sprint("💚") + t.Hint.Sprint("), and double hits (") + t.DoubleHitBold.Sprint("⚔️ DOUBLE!") + t.Hint.Sprint("). Defeat grants XP and currencies."),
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
			},
		},
		{
			num:     "3. ",
			title:   "New Zones",
			summary: t.Text.Sprint("Level up to unlock higher-tier regions in ") + t.TextBold.Sprint("[Z]") + t.Text.Sprint("."),
			bullets: []string{
				t.Hint.Sprint("From Prospering Grounds (Lvl 1) to Susurrous Cave (Lvl 30+)."),
				t.Hint.Sprint("Deeper zones spawn fiercer monsters with exponentially richer rewards."),
				t.Hint.Sprint("Zone Mastery: battling earns zone XP (up to Lvl 99) for up to +20% XP & drop buffs!"),
			},
		},
		{
			num:     "4. ",
			title:   "Companions",
			summary: t.Text.Sprint("Unlock up to 6 battle pets via Bestiary in ") + t.TextBold.Sprint("[P]") + t.Text.Sprint("."),
			bullets: []string{
				t.Hint.Sprint("Pets attack alongside you, grant hero buffs (Hit/Crit/Double), and level up with XP."),
			},
		},
		{
			num:     "5. ",
			title:   "Repeat",
			summary: t.Text.Sprint("Strengthen stats, farm rare drops, and fill the Bestiary!"),
		},
	}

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
			bulletWidth := sectionContentWidth - 3
			if 3+renderer.VisibleLen(bullet) <= sectionContentWidth {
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
	testHeader := t.buildHelpHeader(version, termWidth, useCompactHeader, pSnap, 2, 0)
	testFooter := t.buildHelpFooter(termWidth, 2, statusMsg)

	headerLines := len(strings.Split(strings.TrimRight(testHeader, "\r\n"), "\n"))
	footerLines := len(strings.Split(strings.TrimRight(testFooter, "\r\n"), "\n"))
	overheadLines := headerLines + footerLines + 1 // +1 for blank separator line before footer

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

			// If block by itself exceeds availableLines, split lines defensively
			if len(b.lines) > availableLines && availableLines > 0 {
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

	// 1. Header Banner & Title
	headerStr := t.buildHelpHeader(version, termWidth, useCompactHeader, pSnap, totalPages, page)
	sb.WriteString(headerStr)

	// 2. Active Page Content with Center Alignment
	actualBlockWidth := 0
	for _, l := range activePageLines {
		if l != "" {
			if w := renderer.VisibleLen(l); w > actualBlockWidth {
				actualBlockWidth = w
			}
		}
	}

	leftPaddingLen := max(0, (termWidth-actualBlockWidth)/2)
	leftIndent := strings.Repeat(" ", leftPaddingLen)

	for _, l := range activePageLines {
		if l == "" {
			sb.WriteByte('\n')
		} else {
			sb.WriteLine(leftIndent + l)
		}
	}
	sb.WriteByte('\n')

	// 3. Footer Navigation
	footerStr := t.buildHelpFooter(termWidth, totalPages, statusMsg)
	sb.WriteString(footerStr)

	return strings.TrimRight(sb.String(), "\r\n"), totalPages
}
