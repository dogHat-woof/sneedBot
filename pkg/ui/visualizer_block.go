package ui

import (
	"fmt"
	"strings"

	"sneeder/pkg/renderer"
	"sneeder/pkg/visualizer"
)

// RenderVisualizerBlock generates a live, compact competing-waves event visualizer card for the modular Log Viewer.
func (t *Theme) RenderVisualizerBlock(innerWidth int, vis *visualizer.Visualizer) []string {
	if innerWidth < 16 {
		innerWidth = 16
	}

	if vis == nil {
		return []string{
			t.formatTextCenter(t.Hint.Sprint("💥 Clash visualizer standby..."), innerWidth),
		}
	}

	t.ApplyVisualizerTheme(vis)

	const canvasHeight = 3 // 3 rows of dynamic competing waves

	// 1. Emitter & Clash Header Row
	headerLine := t.formatWaveHeader(innerWidth, vis)

	// 2. Competing Wave Canvas Lines (honoring active VisualMode, GlyphStyle, and SpeedPreset)
	waveLines := vis.RenderLines(innerWidth, canvasHeight)

	// 3. Status / Event Counter Footer Row
	tot, pG, petG, eG := vis.Stats()
	var statLine string
	if innerWidth >= 48 {
		statLine = fmt.Sprintf("Events: %s  •  Hero: %s  •  Pet: %s  •  Enemy: %s",
			t.YellowBold.Sprintf("💥 %d", tot),
			t.LightBlueBold.Sprintf("%d", pG),
			t.OrangeBold.Sprintf("%d", petG),
			t.RedBold.Sprintf("%d", eG),
		)
	} else if innerWidth >= 32 {
		statLine = fmt.Sprintf("%s  H:%s  P:%s  E:%s",
			t.YellowBold.Sprintf("💥%d", tot),
			t.LightBlueBold.Sprintf("%d", pG),
			t.OrangeBold.Sprintf("%d", petG),
			t.RedBold.Sprintf("%d", eG),
		)
	} else {
		statLine = t.YellowBold.Sprintf("💥 Events: %d", tot)
	}

	var res []string
	res = append(res, headerLine)
	res = append(res, waveLines...)
	res = append(res, t.formatTextCenter(statLine, innerWidth))

	return res
}

// formatWaveHeader builds the top indicator row showing wave flow direction and the center clash zone.
func (t *Theme) formatWaveHeader(width int, vis *visualizer.Visualizer) string {
	clashing := vis != nil && vis.IsClashing()

	tagP := t.LightBlueBold.Sprint("Hero ──►")
	var tagMid string
	if clashing {
		tagMid = t.YellowBold.Sprint("💥 CLASH 💥")
	} else {
		tagMid = t.Hint.Sprint(padIcon("⚔️") + "Clash Zone")
	}
	tagE := t.RedBold.Sprint("◄── Enemy")

	lenP := renderer.VisibleLen(tagP)
	lenMid := renderer.VisibleLen(tagMid)
	lenE := renderer.VisibleLen(tagE)

	if width < lenP+lenMid+lenE+4 {
		return t.formatTextCenter(tagP+" "+tagMid+" "+tagE, width)
	}

	leftGap := (width - lenP - lenMid - lenE) / 2
	rightGap := width - lenP - lenMid - lenE - leftGap

	var sb strings.Builder
	sb.WriteString(tagP)
	sb.WriteString(strings.Repeat(" ", max(1, leftGap)))
	sb.WriteString(tagMid)
	sb.WriteString(strings.Repeat(" ", max(1, rightGap)))
	sb.WriteString(tagE)

	return sb.String()
}

// VisualizerColorTheme returns foreground and solid ANSI escape maps derived from the active theme's palette.
func (t *Theme) VisualizerColorTheme() (map[visualizer.EventColor]string, map[visualizer.EventColor]string) {
	p := t.Palette

	colorMap := map[visualizer.EventColor]RGB{
		visualizer.ColorPlayerHit:    p.LightBlue,
		visualizer.ColorPetHit:       p.Orange,
		visualizer.ColorEnemyHit:     p.Red,
		visualizer.ColorCrit:         p.Yellow,
		visualizer.ColorDoubleHit:    p.Purple,
		visualizer.ColorHeal:         p.Green,
		visualizer.ColorMiss:         p.Grey,
		visualizer.ColorSorceryEarth: p.Olive,
		visualizer.ColorSorceryFire:  p.LightRed,
		visualizer.ColorSorceryWater: p.Blue,
		visualizer.ColorSorceryWind:  p.Lavender,
		visualizer.ColorLoot:         p.Gold,
		visualizer.ColorLevelUp:      p.Pink,
		visualizer.ColorDefeat:       p.LightPurple,
	}

	escapes := make(map[visualizer.EventColor]string, len(colorMap)+1)
	solidEscapes := make(map[visualizer.EventColor]string, len(colorMap)+1)

	escapes[visualizer.ColorNone] = ""
	solidEscapes[visualizer.ColorNone] = ""

	for ec, rgb := range colorMap {
		escapes[ec] = fmt.Sprintf("\033[38;2;%d;%d;%dm", rgb.R(), rgb.G(), rgb.B())
		solidEscapes[ec] = fmt.Sprintf("\033[38;2;%d;%d;%d;48;2;%d;%d;%dm", rgb.R(), rgb.G(), rgb.B(), rgb.R(), rgb.G(), rgb.B())
	}

	return escapes, solidEscapes
}

// ApplyVisualizerTheme syncs the visualizer's wave and glyph color palette with the theme's active palette.
func (t *Theme) ApplyVisualizerTheme(vis *visualizer.Visualizer) {
	if vis == nil {
		return
	}
	escapes, solidEscapes := t.VisualizerColorTheme()
	vis.SetColorTheme(escapes, solidEscapes)
}
