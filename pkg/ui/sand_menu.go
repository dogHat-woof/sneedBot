package ui

import (
	"fmt"
	"strings"

	"sneeder/pkg/enemy"
	"sneeder/pkg/player"
	"sneeder/pkg/sand"
)

var (
	sandMenuKeys   = []string{"R", "Esc", "qa"}
	sandMenuLabels = []string{"Reset Sand", "Back", "Quit"}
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

	boxWidth := min(termWidth-4, 86)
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
		sb.WriteLine(t.formatASCIIBlockCenter(sneedBotLogo(), termWidth))
		sb.WriteByte('\n')
		sb.WriteLine(t.formatTextCenter(t.FormatRainbow(version), termWidth))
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
		sandHeight = max(8, min(16, available-8))
	} else {
		sandHeight = max(6, min(18, available-2))
	}

	// 3. Render Sand Arena Box
	var arenaLines []string
	if sim != nil {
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

	arenaCard := t.FrameBlock("🏖️ Falling Sand Arena", arenaLines, boxWidth, len(arenaLines)+2, t.YellowBold)
	for _, l := range arenaCard {
		sb.WriteLine(t.formatTextCenter(l, termWidth))
	}

	// 4. Event Color Legend Card (for larger terminals)
	if showLegend {
		legendLines := t.formatSandLegend(innerWidth)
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
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Press [R] to Reset sand piles, or [Esc] Back to Logs"), termWidth))
	}
	sb.WriteString(t.inputFormatter(">>"))

	return strings.TrimRight(sb.String(), "\r\n")
}

// formatSandLegend builds the color key explaining each event's designated grain color.
func (t *Theme) formatSandLegend(width int) []string {
	badge := func(info sand.EventColorInfo) string {
		dot := sand.AnsiEscape(info.Color) + "█" + "\033[0m"
		return fmt.Sprintf("%s %s %s %s", dot, info.Icon, t.TextBold.Sprint(info.Name), t.Hint.Sprint("("+info.ColorHex+")"))
	}

	items := sand.AllEventColors()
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
