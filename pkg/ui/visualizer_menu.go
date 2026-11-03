package ui

import (
	"fmt"
	"strings"

	"sneeder/pkg/enemy"
	"sneeder/pkg/player"
	"sneeder/pkg/renderer"
	"sneeder/pkg/visualizer"
)

var (
	visualizerMenuKeys   = []string{"M", "G", "S", "R", "Esc", "qa"}
	visualizerMenuLabels = []string{"Visual Mode", "Glyph Style", "Wave Speed", "Reset", "Back", "Quit"}
)

// FormatVisualizerMenu renders the dedicated full-screen Clash Visualizer menu,
// complete with customizable waveform modes, glyph styles, wave speed presets, and an event color legend.
func (t *Theme) FormatVisualizerMenu(
	version string,
	termWidth, termHeight int,
	statusMsg string,
	vis *visualizer.Visualizer,
	pSnap player.Snapshot,
	activeEnemy *enemy.Snapshot,
) string {
	if termWidth < 24 {
		termWidth = 24
	}

	boxWidth := min(termWidth-2, 160+max(0, termWidth-160)/2)
	if termWidth < 90 {
		boxWidth = min(termWidth-4, 86)
	}
	if boxWidth < 24 {
		boxWidth = termWidth
	}
	innerWidth := boxWidth - 4

	var sb LineBuilder
	sb.Grow(4096)

	// 1. Header Banner
	useCompact := termHeight > 0 && termHeight < 34
	if useCompact {
		sb.WriteLine(t.formatTextCenter(t.FormatRainbow("sneedBot "+version), termWidth))
		sb.WriteLine(t.formatRainbowHeader("🎛️ Clash Visualizer - Live Combat Audio Spectrum", termWidth))
	} else {
		sb.WriteLine(t.FormatSubmenuTopBar(version, termWidth, pSnap, termHeight))
		sb.WriteByte('\n')
		sb.WriteLine(t.formatRainbowHeader("🎛️ Clash Visualizer - Live Combat Audio Spectrum", termWidth))
	}

	// 2. Determine heights dynamically based on terminal height
	overheadLines := 15 // Header + Delims + Footer controls
	if useCompact {
		overheadLines = 8
	}

	available := max(8, termHeight-overheadLines)

	showLegend := termHeight >= 28 || termHeight <= 0
	var visHeight int
	if showLegend {
		visHeight = max(8, min(42, available-8))
	} else {
		visHeight = max(6, min(46, available-2))
	}

	// 3. Render Visualizer Spectrum Arena Box
	var arenaLines []string
	if vis != nil {
		t.ApplyVisualizerTheme(vis)

		heroLabel := "Hero"
		if pSnap.Name != "" {
			heroLabel = pSnap.Name
		}
		enemyLabel := "Enemy"
		if activeEnemy != nil && activeEnemy.Name != "" {
			enemyLabel = activeEnemy.Name
		}
		petLabel := "Pet"
		if pSnap.Pet != nil && pSnap.Pet.Name != "" {
			petLabel = pSnap.Pet.Name
		}

		arenaLines = append(arenaLines, t.formatArenaWaveHeader(innerWidth, vis, heroLabel, petLabel, enemyLabel))
		arenaLines = append(arenaLines, vis.RenderLines(innerWidth, visHeight)...)

		tot, pG, petG, eG := vis.Stats()

		footerStat := fmt.Sprintf("Events: %s  •  %s (%s)  •  %s (%s)  •  %s (%s)",
			t.YellowBold.Sprintf("💥 %d", tot),
			t.LightBlueBold.Sprint(heroLabel),
			t.LightBlue.Sprintf("%d", pG),
			t.OrangeBold.Sprint(petLabel),
			t.Orange.Sprintf("%d", petG),
			t.RedBold.Sprint(enemyLabel),
			t.Red.Sprintf("%d", eG),
		)
		if innerWidth < 56 {
			footerStat = fmt.Sprintf("Events: %s (H:%d P:%d E:%d)",
				t.YellowBold.Sprintf("💥%d", tot), pG, petG, eG)
		}
		arenaLines = append(arenaLines, t.formatTextCenter(footerStat, innerWidth))
	} else {
		arenaLines = []string{t.formatTextCenter(t.Hint.Sprint("Visualizer inactive"), innerWidth)}
	}

	arenaTitle := padIcon("🎛️") + "Clash Visualizer Arena"
	if vis != nil {
		if boxWidth >= 96 {
			arenaTitle = fmt.Sprintf("%sClash Visualizer • Mode: [M] %s • Glyph: [G] %s • Speed: [S] %s",
				padIcon("🎛️"), vis.ModeName(), vis.GlyphStyleName(), vis.SpeedPresetName())
		} else if boxWidth >= 72 {
			arenaTitle = fmt.Sprintf("%sVisualizer • [M] %s • [G] %s • [S] %s",
				padIcon("🎛️"), vis.ModeName(), vis.GlyphStyleName(), vis.SpeedPresetName())
		} else {
			arenaTitle = fmt.Sprintf("%sVisualizer • [M] %s • [G] %s",
				padIcon("🎛️"), vis.ModeName(), vis.GlyphStyleName())
		}
	}
	arenaCard := t.FrameBlock(arenaTitle, arenaLines, boxWidth, len(arenaLines)+2, t.YellowBold)
	for _, l := range arenaCard {
		sb.WriteLine(t.formatTextCenter(l, termWidth))
	}

	// 4. Event Color Legend Card (for larger terminals)
	if showLegend {
		legendLines := t.formatVisualizerLegend(innerWidth, vis)
		legendCard := t.FrameBlock("🎨 Event Color Key & Magic Schools", legendLines, boxWidth, len(legendLines)+2, t.LavenderBold)
		for _, l := range legendCard {
			sb.WriteLine(t.formatTextCenter(l, termWidth))
		}
	}

	// 5. Footer Controls
	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(visualizerMenuKeys, visualizerMenuLabels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Press [M] Visual Mode, [G] Glyph Style, [S] Wave Speed, [R] Reset, or [Esc] Back to Logs"), termWidth))
	}
	sb.WriteByte('\n')

	return strings.TrimRight(sb.String(), "\r\n")
}

// formatArenaWaveHeader builds the top HUD indicator row inside the dedicated Visualizer Arena.
func (t *Theme) formatArenaWaveHeader(width int, vis *visualizer.Visualizer, heroLabel, petLabel, enemyLabel string) string {
	clashing := vis != nil && vis.IsClashing()

	var tagLeft string
	if width >= 72 {
		tagLeft = t.LightBlueBold.Sprintf("%s%s ──►", padIcon("🗡️"), heroLabel) + "  " + t.OrangeBold.Sprintf("%s%s ──►", padIcon("🐾"), petLabel)
	} else {
		tagLeft = t.LightBlueBold.Sprint("Hero ──►")
	}

	var tagMid string
	if clashing {
		tagMid = t.YellowBold.Sprint("💥 CLASH SURGE! 💥")
	} else {
		tagMid = t.Hint.Sprint(padIcon("⚔️") + "Clash Zone")
	}

	var tagRight string
	if width >= 72 {
		tagRight = t.RedBold.Sprintf("◄── %s%s", padIcon("👹"), enemyLabel)
	} else {
		tagRight = t.RedBold.Sprint("◄── Enemy")
	}

	lenL := renderer.VisibleLen(tagLeft)
	lenMid := renderer.VisibleLen(tagMid)
	lenR := renderer.VisibleLen(tagRight)

	if width < lenL+lenMid+lenR+4 {
		return t.formatWaveHeader(width, vis)
	}

	leftGap := (width - lenL - lenMid - lenR) / 2
	rightGap := width - lenL - lenMid - lenR - leftGap

	var sb strings.Builder
	sb.WriteString(tagLeft)
	sb.WriteString(strings.Repeat(" ", max(1, leftGap)))
	sb.WriteString(tagMid)
	sb.WriteString(strings.Repeat(" ", max(1, rightGap)))
	sb.WriteString(tagRight)

	return sb.String()
}

// formatVisualizerLegend builds the color key explaining each event's designated wave color.
func (t *Theme) formatVisualizerLegend(width int, vis ...*visualizer.Visualizer) []string {
	glyphRune := '█'
	var activeVis *visualizer.Visualizer
	if len(vis) > 0 && vis[0] != nil {
		activeVis = vis[0]
		glyphRune = activeVis.GlyphRune()
	}
	badge := func(info visualizer.EventColorInfo) string {
		var esc string
		if activeVis != nil {
			esc = activeVis.AnsiEscape(info.Color)
		} else {
			esc = visualizer.AnsiEscape(info.Color)
		}
		dot := esc + string(glyphRune) + "\033[0m"
		colorLabel := info.ColorHex
		if t.Name == "grayscale" {
			colorLabel = "Mono"
		}
		return fmt.Sprintf("%s %s%s %s", dot, padIcon(info.Icon), t.TextBold.Sprint(info.Name), t.Hint.Sprint("("+colorLabel+")"))
	}

	items := visualizer.AllEventColors()
	if width >= 120 {
		var lines []string
		for i := 0; i < len(items); i += 5 {
			end := min(len(items), i+5)
			var parts []string
			for j := i; j < end; j++ {
				parts = append(parts, badge(items[j]))
			}
			lines = append(lines, strings.Join(parts, "   "))
		}
		return lines
	}
	if width >= 96 {
		var lines []string
		for i := 0; i < len(items); i += 4 {
			end := min(len(items), i+4)
			var parts []string
			for j := i; j < end; j++ {
				parts = append(parts, badge(items[j]))
			}
			lines = append(lines, strings.Join(parts, "   "))
		}
		return lines
	}
	if width >= 72 {
		var lines []string
		for i := 0; i < len(items); i += 3 {
			end := min(len(items), i+3)
			var parts []string
			for j := i; j < end; j++ {
				parts = append(parts, badge(items[j]))
			}
			lines = append(lines, strings.Join(parts, "   "))
		}
		return lines
	}

	// Compact 2-column layout
	var lines []string
	for i := 0; i < len(items); i += 2 {
		end := min(len(items), i+2)
		var parts []string
		for j := i; j < end; j++ {
			parts = append(parts, badge(items[j]))
		}
		lines = append(lines, strings.Join(parts, "  •  "))
	}
	return lines
}
