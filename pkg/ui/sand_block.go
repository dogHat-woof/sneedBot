package ui

import (
	"fmt"
	"strings"

	"sneeder/pkg/renderer"
	"sneeder/pkg/sand"
)

// RenderSandBlock generates a live, compact falling-sand visualizer card for the modular Log Viewer.
func (t *Theme) RenderSandBlock(innerWidth int, sim *sand.Simulation) []string {
	if innerWidth < 16 {
		innerWidth = 16
	}

	if sim == nil {
		return []string{
			t.formatTextCenter(t.Hint.Sprint("⏳ Sand visualizer standby..."), innerWidth),
		}
	}

	const canvasHeight = 5 // 5 rows of falling sand

	// 1. Emitter Header Row
	emitterLine := t.formatEmitterHeader(innerWidth, sim)

	// 2. Sand Canvas Lines
	sandLines := sim.RenderLines(innerWidth, canvasHeight)

	// 3. Status / Grain Counter Footer Row
	tot, pG, petG, eG := sim.Stats()
	var statLine string
	if innerWidth >= 48 {
		statLine = fmt.Sprintf("Grains: %s  •  Hero: %s  •  Pet: %s  •  Enemy: %s",
			t.YellowBold.Sprintf("⏳ %d", tot),
			t.LightBlueBold.Sprintf("%d", pG),
			t.OrangeBold.Sprintf("%d", petG),
			t.RedBold.Sprintf("%d", eG),
		)
	} else if innerWidth >= 32 {
		statLine = fmt.Sprintf("%s  H:%s  P:%s  E:%s",
			t.YellowBold.Sprintf("⏳%d", tot),
			t.LightBlueBold.Sprintf("%d", pG),
			t.OrangeBold.Sprintf("%d", petG),
			t.RedBold.Sprintf("%d", eG),
		)
	} else {
		statLine = t.YellowBold.Sprintf("⏳ Grains: %d", tot)
	}

	var res []string
	res = append(res, emitterLine)
	res = append(res, sandLines...)
	res = append(res, t.formatTextCenter(statLine, innerWidth))

	return res
}

// formatEmitterHeader builds the top indicator row showing where Player, Pet, and Enemy sand pours.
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
