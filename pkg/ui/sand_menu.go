package ui

import (
	"fmt"
	"strings"

	"sneeder/pkg/enemy"
	"sneeder/pkg/player"
	"sneeder/pkg/sand"
)

var (
	sandMenuKeys   = []string{"R", "G", "Esc", "qa"}
	sandMenuLabels = []string{"Reset Sand", "Grain Style", "Back", "Quit"}
)

// FormatSandMenu renders the dedicated full-screen Sand Mode arena, complete with
// live cellular automata physics, pile emitters, and an event color legend.
func (t *Theme) FormatSandMenu(
	version string,
	termWidth, termHeight int,
	statusMsg string,
	sim *sand.Simulation,
	pSnap player.Snapshot,
	activeEnemy *enemy.Snapshot,
) string {
	if termWidth < 24 {
		termWidth = 24
	}

	boxWidth := min(termWidth-4, 140+max(0, termWidth-140)/2)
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
		sb.WriteLine(t.formatRainbowHeader("⏳ Sand Mode - Live Particle Visualizer", termWidth))
	} else {
		sb.WriteLine(t.FormatSubmenuTopBar(version, termWidth, pSnap, termHeight))
		sb.WriteByte('\n')
		sb.WriteLine(t.formatRainbowHeader("⏳ Sand Mode - Live Particle Visualizer", termWidth))
	}

	// 2. Determine heights dynamically based on terminal height
	overheadLines := 15 // Header + Delims + Footer controls
	if useCompact {
		overheadLines = 8
	}

	available := max(8, termHeight-overheadLines)

	showLegend := termHeight >= 28 || termHeight <= 0
	var sandHeight int
	if showLegend {
		sandHeight = max(8, min(32, available-8))
	} else {
		sandHeight = max(6, min(38, available-2))
	}

	// 3. Render Sand Arena Box
	var arenaLines []string
	if sim != nil {
		t.ApplySandTheme(sim)
		arenaLines = append(arenaLines, t.formatEmitterHeader(innerWidth, sim))
		arenaLines = append(arenaLines, sim.RenderLines(innerWidth, sandHeight)...)

		tot, pG, petG, eG := sim.Stats()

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

		footerStat := fmt.Sprintf("Piles: %s (%s)  •  %s (%s)  •  %s (%s)",
			t.LightBlueBold.Sprint(heroLabel),
			t.LightBlue.Sprintf("%d", pG),
			t.OrangeBold.Sprint(petLabel),
			t.Orange.Sprintf("%d", petG),
			t.RedBold.Sprint(enemyLabel),
			t.Red.Sprintf("%d", eG),
		)
		if innerWidth < 52 {
			footerStat = fmt.Sprintf("Grains: %s (H:%d P:%d E:%d)",
				t.YellowBold.Sprintf("⏳%d", tot), pG, petG, eG)
		}
		arenaLines = append(arenaLines, t.formatTextCenter(footerStat, innerWidth))
	} else {
		arenaLines = []string{t.formatTextCenter(t.Hint.Sprint("Sand simulation inactive"), innerWidth)}
	}

	arenaTitle := "🏖️ Falling Sand Arena"
	if sim != nil {
		arenaTitle = fmt.Sprintf("🏖️ Falling Sand Arena • Grain: [G] %s", sim.GrainStyleName())
	}
	arenaCard := t.FrameBlock(arenaTitle, arenaLines, boxWidth, len(arenaLines)+2, t.YellowBold)
	for _, l := range arenaCard {
		sb.WriteLine(t.formatTextCenter(l, termWidth))
	}

	// 4. Event Color Legend Card (for larger terminals)
	if showLegend {
		legendLines := t.formatSandLegend(innerWidth, sim)
		legendCard := t.FrameBlock("🎨 Event Color Key & Magic Schools", legendLines, boxWidth, len(legendLines)+2, t.LavenderBold)
		for _, l := range legendCard {
			sb.WriteLine(t.formatTextCenter(l, termWidth))
		}
	}

	// 5. Footer Controls
	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(sandMenuKeys, sandMenuLabels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Press [R] Reset Sand, [G] Grain Style, or [Esc] Back to Logs"), termWidth))
	}
	sb.WriteByte('\n')

	return strings.TrimRight(sb.String(), "\r\n")
}

// formatSandLegend builds the color key explaining each event's designated grain color.
func (t *Theme) formatSandLegend(width int, sim ...*sand.Simulation) []string {
	grainRune := '▪'
	var activeSim *sand.Simulation
	if len(sim) > 0 && sim[0] != nil {
		activeSim = sim[0]
		grainRune = activeSim.GrainRune()
	}
	badge := func(info sand.EventColorInfo) string {
		var esc string
		if activeSim != nil {
			esc = activeSim.AnsiEscape(info.Color)
		} else {
			esc = sand.AnsiEscape(info.Color)
		}
		dot := esc + string(grainRune) + "\033[0m"
		colorLabel := info.ColorHex
		if t.Name == "grayscale" {
			colorLabel = "Mono"
		}
		return fmt.Sprintf("%s %s%s %s", dot, padIcon(info.Icon), t.TextBold.Sprint(info.Name), t.Hint.Sprint("("+colorLabel+")"))
	}

	items := sand.AllEventColors()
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
