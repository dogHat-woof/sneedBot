package ui

import (
	"fmt"
	"strings"

	"sneeder/pkg/renderer"
	"sneeder/pkg/sand"
)

// RenderSandBlock generates a live, compact competing-waves event visualizer card for the modular Log Viewer.
func (t *Theme) RenderSandBlock(innerWidth int, sim *sand.Simulation) []string {
	if innerWidth < 16 {
		innerWidth = 16
	}

	if sim == nil {
		return []string{
			t.formatTextCenter(t.Hint.Sprint("💥 Clash visualizer standby..."), innerWidth),
		}
	}

	t.ApplySandTheme(sim)

	const canvasHeight = 3 // 3 rows of dynamic competing waves

	// 1. Emitter & Clash Header Row
	headerLine := t.formatWaveHeader(innerWidth, sim)

	// 2. Competing Wave Canvas Lines
	waveLines := sim.RenderWaveLines(innerWidth, canvasHeight)

	// 3. Status / Event Counter Footer Row
	tot, pG, petG, eG := sim.Stats()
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
func (t *Theme) formatWaveHeader(width int, sim *sand.Simulation) string {
	clashing := sim != nil && sim.IsClashing()

	tagP := t.LightBlueBold.Sprint("Hero ──►")
	var tagMid string
	if clashing {
		tagMid = t.YellowBold.Sprint("💥 CLASH 💥")
	} else {
		tagMid = t.Hint.Sprint("⚔️ Clash Zone")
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

// formatEmitterHeader builds the top indicator row showing where Player, Pet, and Enemy sand pours in Sand Mode.
func (t *Theme) formatEmitterHeader(width int, sim *sand.Simulation) string {
	pX := sim.GetEmitterX(sand.OwnerPlayer)
	petX := sim.GetEmitterX(sand.OwnerPet)
	eX := sim.GetEmitterX(sand.OwnerEnemy)

	tagP := t.LightBlueBold.Sprint("▼ Hero")
	tagPet := t.OrangeBold.Sprint("▼ Pet")
	tagE := t.RedBold.Sprint("▼ Enemy")

	lenP := renderer.VisibleLen(tagP)
	lenPet := renderer.VisibleLen(tagPet)
	lenE := renderer.VisibleLen(tagE)

	if width < 32 {
		return t.formatTextCenter(tagP+"   "+tagPet+"   "+tagE, width)
	}

	// Position tags around emitter columns
	posP := max(0, pX-(lenP/2))
	posPet := max(posP+lenP+1, petX-(lenPet/2))
	posE := max(posPet+lenPet+1, eX-(lenE/2))
	if posE+lenE > width {
		posE = max(posPet+lenPet+1, width-lenE)
	}

	var sb strings.Builder
	sb.WriteString(strings.Repeat(" ", posP))
	sb.WriteString(tagP)

	gap1 := max(1, posPet-(posP+lenP))
	sb.WriteString(strings.Repeat(" ", gap1))
	sb.WriteString(tagPet)

	gap2 := max(1, posE-(posPet+lenPet))
	sb.WriteString(strings.Repeat(" ", gap2))
	sb.WriteString(tagE)

	rem := max(0, width-renderer.VisibleLen(sb.String()))
	sb.WriteString(strings.Repeat(" ", rem))

	return sb.String()
}

// SandColorTheme returns foreground and solid ANSI escape maps derived from the active theme's palette.
func (t *Theme) SandColorTheme() (map[sand.GrainColor]string, map[sand.GrainColor]string) {
	p := t.Palette

	colorMap := map[sand.GrainColor]RGB{
		sand.ColorPlayerHit:    p.LightBlue,
		sand.ColorPetHit:       p.Orange,
		sand.ColorEnemyHit:     p.Red,
		sand.ColorCrit:         p.Yellow,
		sand.ColorDoubleHit:    p.Purple,
		sand.ColorHeal:         p.Green,
		sand.ColorMiss:         p.Grey,
		sand.ColorSorceryEarth: p.Olive,
		sand.ColorSorceryFire:  p.LightRed,
		sand.ColorSorceryWater: p.Blue,
		sand.ColorSorceryWind:  p.Lavender,
		sand.ColorLoot:         p.Gold,
		sand.ColorLevelUp:      p.Pink,
		sand.ColorDefeat:       p.LightPurple,
	}

	escapes := make(map[sand.GrainColor]string, len(colorMap)+1)
	solidEscapes := make(map[sand.GrainColor]string, len(colorMap)+1)

	escapes[sand.ColorNone] = ""
	solidEscapes[sand.ColorNone] = ""

	for gc, rgb := range colorMap {
		escapes[gc] = fmt.Sprintf("\033[38;2;%d;%d;%dm", rgb.R(), rgb.G(), rgb.B())
		solidEscapes[gc] = fmt.Sprintf("\033[38;2;%d;%d;%d;48;2;%d;%d;%dm", rgb.R(), rgb.G(), rgb.B(), rgb.R(), rgb.G(), rgb.B())
	}

	return escapes, solidEscapes
}

// ApplySandTheme syncs the simulation's grain and wave color palette with the theme's active palette.
func (t *Theme) ApplySandTheme(sim *sand.Simulation) {
	if sim == nil {
		return
	}
	escapes, solidEscapes := t.SandColorTheme()
	sim.SetColorTheme(escapes, solidEscapes)
}
