// Package ui provides ANSI color theming, styled layout building, responsive badge packing,
// modular stacked log viewer blocks, and menu formatters for the sneedBot terminal user interface.
package ui

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/fatih/color"

	"sneeder/pkg/enemy"
	"sneeder/pkg/player"
	"sneeder/pkg/renderer"
	"sneeder/pkg/zone"
)

// renderProgressBar renders a styled visual gauge like [████████░░░░] of target length.
func (t *Theme) renderProgressBar(pct float64, barWidth int, filledColor *color.Color, emptyColor *color.Color) string {
	if barWidth <= 0 {
		return ""
	}
	pct = max(0.0, min(1.0, pct))
	filledCount := int(math.Round(pct * float64(barWidth)))
	emptyCount := barWidth - filledCount
	if filledCount < 0 {
		filledCount = 0
	}
	if emptyCount < 0 {
		emptyCount = 0
	}
	filled := strings.Repeat("█", filledCount)
	empty := strings.Repeat("░", emptyCount)
	return filledColor.Sprint(filled) + emptyColor.Sprint(empty)
}

// FrameBlock frames a titled card with neat borders, centering the title and padding each inner line to targetWidth.
func (t *Theme) FrameBlock(title string, lines []string, targetWidth int, height int) []string {
	if targetWidth < 12 {
		targetWidth = 12
	}
	innerWidth := targetWidth - 4
	if innerWidth < 1 {
		innerWidth = 1
	}

	var res []string

	// Header: ┌── Title ──┐ (centered)
	titleVisible := renderer.VisibleLen(title)
	if titleVisible > targetWidth-6 {
		title = renderer.TruncateVisible(title, max(1, targetWidth-6))
		titleVisible = renderer.VisibleLen(title)
	}
	totalDashes := max(0, targetWidth-titleVisible-4)
	leftDashes := totalDashes / 2
	rightDashes := totalDashes - leftDashes
	topBorder := t.Text.Sprint("┌") + t.Text.Sprint(strings.Repeat("─", leftDashes)) + " " + title + " " + t.Text.Sprint(strings.Repeat("─", rightDashes)) + t.Text.Sprint("┐")
	res = append(res, topBorder)

	// Inner content
	contentHeight := max(1, height-2)
	for i := 0; i < contentHeight; i++ {
		var content string
		if i < len(lines) {
			content = lines[i]
		}
		visLen := renderer.VisibleLen(content)
		if visLen > innerWidth {
			content = renderer.TruncateVisible(content, innerWidth)
			visLen = renderer.VisibleLen(content)
		}
		padding := strings.Repeat(" ", max(0, innerWidth-visLen))
		res = append(res, t.Text.Sprint("│ ") + content + padding + t.Text.Sprint(" │"))
	}

	// Bottom: └──────────────────────┘
	bottomBorder := t.Text.Sprint("└") + t.Text.Sprint(strings.Repeat("─", targetWidth-2)) + t.Text.Sprint("┘")
	res = append(res, bottomBorder)

	return res
}

// RenderBarsBlock generates the content lines for the Vitality & Combat Bars block.
func (t *Theme) RenderBarsBlock(innerWidth int, pSnap player.Snapshot, activeEnemy *enemy.Snapshot) []string {
	barWidth := max(6, min(14, (innerWidth-22)/2))

	// 1. Player HP
	maxHP := max(int64(1), pSnap.MaxHP)
	hpPct := float64(pSnap.HP) / float64(maxHP)
	var hpColor *color.Color
	if hpPct > 0.5 {
		hpColor = t.GreenBold
	} else if hpPct > 0.25 {
		hpColor = t.YellowBold
	} else {
		hpColor = t.RedBold
	}
	hpGauge := t.renderProgressBar(hpPct, barWidth, hpColor, t.Grey)
	hpText := fmt.Sprintf("HP:  [%s] %d/%d (%d%%)", hpGauge, pSnap.HP, maxHP, int(hpPct*100))

	// 2. Player XP
	reqXP := int64(player.RequiredXP(pSnap.Level))
	xpPct := float64(pSnap.XP) / float64(max(int64(1), reqXP))
	xpGauge := t.renderProgressBar(xpPct, barWidth, t.LightPurpleBold, t.Grey)
	xpText := fmt.Sprintf("XP:  [%s] %d/%d (%d%%)", xpGauge, int64(pSnap.XP), reqXP, int(xpPct*100))

	// 3. Enemy HP / Status
	var foeText string
	if activeEnemy != nil && activeEnemy.CurrentHP > 0 {
		eMaxHP := max(int64(1), activeEnemy.MaxHP)
		ePct := float64(activeEnemy.CurrentHP) / float64(eMaxHP)
		eGauge := t.renderProgressBar(ePct, barWidth, t.MonsterBold, t.Grey)
		foeText = fmt.Sprintf("Foe: %s [%s] %d/%d", t.MonsterBold.Sprint(activeEnemy.Name), eGauge, activeEnemy.CurrentHP, eMaxHP)
	} else {
		if innerWidth < 34 {
			foeText = t.Hint.Sprint("Foe: ⚔️ Awaiting next encounter")
		} else {
			foeText = t.Hint.Sprint("Foe: ⚔️ Awaiting next encounter...")
		}
	}

	return []string{hpText, xpText, foeText}
}

// RenderLocationBlock generates the content lines for the Location & Zone Mastery block.
func (t *Theme) RenderLocationBlock(innerWidth int, pSnap player.Snapshot) []string {
	zInfo, _ := zone.GetZoneInfo(pSnap.CurrentZone)
	zName := zInfo.Name
	if zName == "" {
		zName = pSnap.CurrentZone.String()
	}
	var line1 string
	if innerWidth < 38 {
		line1 = fmt.Sprintf("Zone: %s (Lvl %d)", t.TextBold.Sprint(zName), zInfo.MinLevel)
	} else {
		line1 = fmt.Sprintf("Zone: %s (Req. Lvl %d)", t.TextBold.Sprint(zName), zInfo.MinLevel)
	}

	zm := pSnap.GetZoneProgress(pSnap.CurrentZone)
	buffPct := player.ZoneBonusPercent(zm.Level) * 100.0
	var line2 string
	if innerWidth < 38 {
		line2 = fmt.Sprintf("Mastery: %s (+%.1f%% Buff)", t.GoldBold.Sprintf("Lvl %d/99", zm.Level), buffPct)
	} else {
		line2 = fmt.Sprintf("Mastery: %s (+%.1f%% XP & Drops)", t.GoldBold.Sprintf("Level %d/99", zm.Level), buffPct)
	}

	barWidth := max(5, min(14, (innerWidth-22)/2))
	reqXP := int64(player.RequiredZoneXP(zm.Level))
	zmPct := 0.0
	if reqXP > 0 {
		zmPct = zm.XP / float64(reqXP)
	}
	zmGauge := t.renderProgressBar(zmPct, barWidth, t.GoldBold, t.Grey)
	line3 := fmt.Sprintf("Prog: [%s] %d/%d (%d%%)", zmGauge, int64(zm.XP), reqXP, int(zmPct*100))

	return []string{line1, line2, line3}
}

// RenderAchievementsBlock generates content lines for the Closest Achievements block.
func (t *Theme) RenderAchievementsBlock(innerWidth int, pSnap player.Snapshot) []string {
	statuses := pSnap.Achievements
	if len(statuses) == 0 {
		statuses, _ = player.EvaluateAchievements(pSnap.Meta, pSnap)
	}

	type achCandidate struct {
		name     string
		icon     string
		nextLvl  int
		pct      float64
		buffDesc string
	}

	var candidates []achCandidate
	for _, st := range statuses {
		if st.CurrentLevel >= st.Achievement.MaxLevel {
			continue
		}
		candidates = append(candidates, achCandidate{
			name:     st.Achievement.Name,
			icon:     st.Achievement.Icon,
			nextLvl:  st.CurrentLevel + 1,
			pct:      st.ProgressPct,
			buffDesc: st.Achievement.BuffDesc,
		})
	}

	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].pct > candidates[j].pct
	})

	barWidth := max(5, min(10, (innerWidth-24)/2))
	var lines []string

	for i := 0; i < 3 && i < len(candidates); i++ {
		c := candidates[i]
		gauge := t.renderProgressBar(c.pct, barWidth, t.YellowBold, t.Grey)
		nameWidth := 11
		if innerWidth < 36 {
			nameWidth = 10
		}
		nameStr := c.name
		if renderer.VisibleLen(nameStr) > nameWidth {
			nameStr = renderer.TruncateVisible(nameStr, nameWidth)
		}
		var line string
		if innerWidth < 38 {
			line = fmt.Sprintf("%s %s [%s] %d%% L%d",
				c.icon,
				t.TextBold.Sprint(padRight(nameStr, nameWidth)),
				gauge,
				int(c.pct*100),
				c.nextLvl,
			)
		} else {
			line = fmt.Sprintf("%s %s [%s] %d%% (Lvl %d)",
				c.icon,
				t.TextBold.Sprint(padRight(nameStr, nameWidth)),
				gauge,
				int(c.pct*100),
				c.nextLvl,
			)
		}
		lines = append(lines, line)
	}

	if len(lines) == 0 {
		lines = []string{
			t.GoldBold.Sprint("★ All Achievements Maxed!"),
			t.Hint.Sprint("Permanent statistical mastery achieved."),
			t.Hint.Sprint("Congratulations, Legend!"),
		}
	}

	for len(lines) < 3 {
		lines = append(lines, "")
	}

	return lines
}

// RenderSessionBlock generates content lines for the Current Session Overview block.
func (t *Theme) RenderSessionBlock(innerWidth int, pSnap player.Snapshot, sess player.SessionStats) []string {
	duration := time.Duration(0)
	if !sess.StartTime.IsZero() {
		duration = time.Since(sess.StartTime)
	}
	mins := int(duration.Minutes())
	secs := int(duration.Seconds()) % 60
	hours := mins / 60
	mins = mins % 60

	timeStr := fmt.Sprintf("%02dm %02ds", mins, secs)
	if hours > 0 {
		timeStr = fmt.Sprintf("%dh %02dm", hours, mins)
	}

	var line1 string
	if innerWidth < 38 {
		line1 = fmt.Sprintf("%s  •  Slain: %s  •  Falls: %s",
			t.TextBold.Sprint(timeStr),
			t.Combat.Sprintf("%d", sess.EnemyDefeats),
			t.Error.Sprintf("%d", sess.PlayerDefeats),
		)
	} else {
		line1 = fmt.Sprintf("Time: %s  •  Slain: %s  •  Falls: %s",
			t.TextBold.Sprint(timeStr),
			t.Combat.Sprintf("%d", sess.EnemyDefeats),
			t.Error.Sprintf("%d", sess.PlayerDefeats),
		)
	}

	line2 := fmt.Sprintf("Loot: %s  %s  %s  %s",
		t.IronBold.Sprintf("⛏️%d", sess.IronGained),
		t.SilverBold.Sprintf("🪙%d", sess.SilverGained),
		t.GoldBold.Sprintf("👑%d", sess.GoldGained),
		t.TicketBold.Sprintf("🎟️%d", sess.TicketsGained),
	)

	var xpStr string
	if innerWidth < 38 {
		xpStr = fmt.Sprintf("XP: %s", t.XPBold.Sprintf("+%.0f", sess.XPGained))
	} else {
		xpStr = fmt.Sprintf("XP Gained: %s", t.XPBold.Sprintf("+%.0f", sess.XPGained))
	}
	petStatus := ""
	if pSnap.EquippedPet != "" {
		petStatus = fmt.Sprintf(" • Pet: %s", t.PetBold.Sprint(pSnap.EquippedPet))
	}
	line3 := xpStr + petStatus

	return []string{line1, line2, line3}
}

// RenderLogsBlock formats the live combat logs inside a framed container.
func (t *Theme) RenderLogsBlock(targetWidth int, targetHeight int, logs []string) []string {
	contentHeight := max(1, targetHeight-2)
	innerWidth := targetWidth - 4
	if innerWidth < 1 {
		innerWidth = 1
	}

	var contentLines []string
	startIdx := max(0, len(logs)-contentHeight)
	visibleLogs := logs[startIdx:]

	if len(visibleLogs) == 0 {
		contentLines = append(contentLines, t.Hint.Sprint("⚔️ Waiting for combat events..."))
	} else {
		for _, l := range visibleLogs {
			contentLines = append(contentLines, l)
		}
	}

	return t.FrameBlock("📜 Live Combat Logs", contentLines, targetWidth, targetHeight)
}

// isCompactBlock returns true if the block ID represents a fixed-height compact info card.
func isCompactBlock(id string) bool {
	return id == player.BlockBars ||
		id == player.BlockLocation ||
		id == player.BlockAchievements ||
		id == player.BlockSession
}

// blockTitle returns the user-facing title for a block ID.
func blockTitle(id string) string {
	switch id {
	case player.BlockBars:
		return "📊 Vitality & Combat"
	case player.BlockLocation:
		return "🗺️ Current Location"
	case player.BlockAchievements:
		return "🏆 Closest Achievements"
	case player.BlockSession:
		return "⏱️ Session Overview"
	case player.BlockLogs:
		return "📜 Live Combat Logs"
	default:
		return id
	}
}

// FormatModularLogViewer renders the complete log viewer with stacked, modular, adaptive data blocks.
func (t *Theme) FormatModularLogViewer(
	version string,
	termWidth, termHeight int,
	logs []string,
	pSnap player.Snapshot,
	activeEnemy *enemy.Snapshot,
	sess player.SessionStats,
) string {
	keys := []string{"U", "Z", "S", "P", "C", "H", "qa"}
	labels := []string{"Upgrades", "Zones", "Stats", "Pets", "Config", "Help", "Quit"}

	var sb LineBuilder

	// Header
	sb.WriteLine(t.formatASCIIBlockCenter(sneedBotLogo(), termWidth))
	sb.WriteByte('\n')
	sb.WriteLine(t.formatTextCenter(t.FormatRainbow(version), termWidth))
	sb.WriteByte('\n')

	// Player Status Bar (if player initialized)
	summaryLineCount := 0
	if pSnap.Name != "" {
		summaryBlock := t.FormatPlayerSummaryBlock(pSnap, termWidth)
		sb.WriteString(summaryBlock)
		sb.WriteByte('\n')
		summaryLineCount = strings.Count(summaryBlock, "\n") + 1
	}

	// Calculate static overhead: logo (~5) + version (2) + summary (~2) + footer (4) + margin (1)
	staticHeight := 12 + summaryLineCount
	availHeight := max(6, termHeight-staticHeight)

	cfg := pSnap.LogViewerConfig()
	activeBlocks := cfg.ActiveBlocks()

	// Determine grouping of blocks into rows
	type blockRow struct {
		isSideBySide bool
		blockA       string
		blockB       string
		isLogs       bool
	}

	var rows []blockRow
	allowSideBySide := cfg.LayoutMode != "stacked" && termWidth >= 78

	for i := 0; i < len(activeBlocks); {
		curr := activeBlocks[i]
		if curr == player.BlockLogs {
			rows = append(rows, blockRow{isLogs: true, blockA: curr})
			i++
			continue
		}

		if allowSideBySide && isCompactBlock(curr) && i+1 < len(activeBlocks) && isCompactBlock(activeBlocks[i+1]) {
			rows = append(rows, blockRow{
				isSideBySide: true,
				blockA:       curr,
				blockB:       activeBlocks[i+1],
			})
			i += 2
			continue
		}

		rows = append(rows, blockRow{blockA: curr})
		i++
	}

	// Height allocation
	// Each compact card row requires 5 lines (header, 3 content, footer)
	const compactRowHeight = 5
	compactRowCount := 0
	hasLogs := false
	for _, r := range rows {
		if r.isLogs {
			hasLogs = true
		} else {
			compactRowCount++
		}
	}

	compactTotalHeight := compactRowCount * compactRowHeight
	logsHeight := 0
	if hasLogs {
		logsHeight = max(5, availHeight-compactTotalHeight)
	}

	// If total height exceeds available, scale down logs or compact cards
	if hasLogs && compactTotalHeight+logsHeight > availHeight && availHeight > 10 {
		logsHeight = max(5, availHeight-compactTotalHeight)
	}

	// Content generator helper for a compact block
	getContent := func(id string, innerW int) (string, []string) {
		switch id {
		case player.BlockBars:
			return blockTitle(id), t.RenderBarsBlock(innerW, pSnap, activeEnemy)
		case player.BlockLocation:
			return blockTitle(id), t.RenderLocationBlock(innerW, pSnap)
		case player.BlockAchievements:
			return blockTitle(id), t.RenderAchievementsBlock(innerW, pSnap)
		case player.BlockSession:
			return blockTitle(id), t.RenderSessionBlock(innerW, pSnap, sess)
		default:
			return id, []string{"", "", ""}
		}
	}

	// Render each row
	for _, r := range rows {
		if r.isLogs {
			framedLogs := t.RenderLogsBlock(termWidth, logsHeight, logs)
			for _, line := range framedLogs {
				sb.WriteLine(line)
			}
			continue
		}

		if r.isSideBySide {
			wA := (termWidth - 2) / 2
			wB := termWidth - 2 - wA

			titleA, linesA := getContent(r.blockA, wA-4)
			titleB, linesB := getContent(r.blockB, wB-4)

			cardA := t.FrameBlock(titleA, linesA, wA, compactRowHeight)
			cardB := t.FrameBlock(titleB, linesB, wB, compactRowHeight)

			for lineIdx := 0; lineIdx < compactRowHeight; lineIdx++ {
				lA := ""
				if lineIdx < len(cardA) {
					lA = cardA[lineIdx]
				}
				lB := ""
				if lineIdx < len(cardB) {
					lB = cardB[lineIdx]
				}
				sb.WriteLine(lA + "  " + lB)
			}
			continue
		}

		// Single full-width compact block
		title, lines := getContent(r.blockA, termWidth-4)
		card := t.FrameBlock(title, lines, termWidth, compactRowHeight)
		for _, line := range card {
			sb.WriteLine(line)
		}
	}

	// Footer
	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(keys, labels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	sb.WriteString(t.inputFormatter(">>"))

	return strings.TrimRight(sb.String(), "\r\n")
}
