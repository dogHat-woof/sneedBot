package sand

import (
	"strings"
	"testing"

	"sneeder/pkg/combat"
	"sneeder/pkg/game"
	"sneeder/pkg/sorcery"
)

func TestClassifyEvents(t *testing.T) {
	// 1. Player normal hit
	pHit := game.LogEvent{
		CombatEvent: &combat.CombatEvent{
			Type: combat.EventHit,
			HitData: &combat.HitContext{
				DamageDealt: 25,
			},
		},
	}
	batches := ClassifyLogEvent(pHit)
	if len(batches) != 1 || batches[0].Owner != OwnerPlayer || batches[0].Color != ColorPlayerHit {
		t.Fatalf("Expected PlayerHit batch, got %+v", batches)
	}

	// 2. Pet crit hit
	petCrit := game.LogEvent{
		CombatEvent: &combat.CombatEvent{
			Type: combat.EventHit,
			HitData: &combat.HitContext{
				IsPet:       true,
				IsCrit:      true,
				DamageDealt: 50,
			},
		},
	}
	batches = ClassifyLogEvent(petCrit)
	if len(batches) != 1 || batches[0].Owner != OwnerPet || batches[0].Color != ColorCrit || batches[0].Count != 2 {
		t.Fatalf("Expected Pet Crit batch, got %+v", batches)
	}

	// 3. Enemy double hit with lifesteal
	enemyDouble := game.LogEvent{
		CombatEvent: &combat.CombatEvent{
			Type: combat.EventHit,
			HitData: &combat.HitContext{
				IsEnemy:     true,
				IsDoubleHit: true,
				DamageDealt: 40,
				Lifesteal:   10,
			},
		},
	}
	batches = ClassifyLogEvent(enemyDouble)
	if len(batches) != 2 {
		t.Fatalf("Expected 2 batches (double hit + lifesteal), got %d", len(batches))
	}
	if batches[0].Owner != OwnerEnemy || batches[0].Color != ColorDoubleHit {
		t.Errorf("Batch 0 mismatch: %+v", batches[0])
	}
	if batches[1].Owner != OwnerEnemy || batches[1].Color != ColorHeal {
		t.Errorf("Batch 1 mismatch: %+v", batches[1])
	}

	// 4. Sorcery Water Heal
	waterSpell := game.LogEvent{
		CombatEvent: &combat.CombatEvent{
			Type: combat.EventSorcery,
			SorceryData: &combat.SorceryContext{
				School: sorcery.Water,
				Heal:   50,
			},
		},
	}
	batches = ClassifyLogEvent(waterSpell)
	if len(batches) != 2 || batches[0].Color != ColorSorceryWater || batches[1].Color != ColorHeal {
		t.Fatalf("Expected Water spell batches, got %+v", batches)
	}

	// 5. Victory resource drop
	resEvt := game.LogEvent{
		CombatEvent: &combat.CombatEvent{
			Type: combat.EventResource,
			ResourceData: &combat.ResourceContext{
				Gold: 5,
			},
		},
	}
	batches = ClassifyLogEvent(resEvt)
	if len(batches) != 1 || batches[0].Owner != OwnerPlayer || batches[0].Color != ColorLoot {
		t.Fatalf("Expected Loot batch, got %+v", batches)
	}
}

func TestSimulationFallingPhysics(t *testing.T) {
	sim := NewSimulation(30, 10)

	// Drop grains into Player (left), Pet (mid), and Enemy (right)
	sim.Drop(OwnerPlayer, ColorPlayerHit, 5)
	sim.Drop(OwnerPet, ColorPetHit, 5)
	sim.Drop(OwnerEnemy, ColorEnemyHit, 5)

	tot, pGrains, petGrains, eGrains := sim.Stats()
	if tot != 15 || pGrains != 5 || petGrains != 5 || eGrains != 5 {
		t.Fatalf("Stats mismatch: tot=%d p=%d pet=%d e=%d", tot, pGrains, petGrains, eGrains)
	}

	// Tick physics repeatedly to let sand fall to the bottom floor
	for range 20 {
		sim.Tick()
	}

	// Bottom row (y = 9) should contain settled sand
	bottomRowGrains := 0
	for x := 0; x < sim.width; x++ {
		if sim.grid[9][x].Color != ColorNone {
			bottomRowGrains++
		}
	}
	if bottomRowGrains == 0 {
		t.Errorf("Expected sand to settle on bottom row, found %d", bottomRowGrains)
	}

	// Verify top row is now clear
	topRowGrains := 0
	for x := 0; x < sim.width; x++ {
		if sim.grid[0][x].Color != ColorNone {
			topRowGrains++
		}
	}
	if topRowGrains != 0 {
		t.Errorf("Expected top row to be clear after 20 ticks, found %d grains", topRowGrains)
	}
}

func TestSimulationPilesFormation(t *testing.T) {
	sim := NewSimulation(50, 15)

	// Drop enough grains to form piles
	for range 15 {
		sim.Drop(OwnerPlayer, ColorPlayerHit, 2)
		sim.Drop(OwnerPet, ColorPetHit, 2)
		sim.Drop(OwnerEnemy, ColorEnemyHit, 2)
		sim.Tick()
	}
	for range 20 {
		sim.Tick()
	}

	pX := sim.GetEmitterX(OwnerPlayer)
	petX := sim.GetEmitterX(OwnerPet)
	eX := sim.GetEmitterX(OwnerEnemy)

	// Verify distinct horizontal positions: pX < petX < eX
	if pX >= petX || petX >= eX {
		t.Errorf("Expected pX (%d) < petX (%d) < eX (%d)", pX, petX, eX)
	}

	// Bottom row under each emitter should be populated
	if sim.grid[14][pX].Color == ColorNone {
		t.Errorf("Expected Player pile at column %d", pX)
	}
	if sim.grid[14][petX].Color == ColorNone {
		t.Errorf("Expected Pet pile at column %d", petX)
	}
	if sim.grid[14][eX].Color == ColorNone {
		t.Errorf("Expected Enemy pile at column %d", eX)
	}
}

func TestSimulationResetAndResize(t *testing.T) {
	sim := NewSimulation(40, 12)
	sim.Drop(OwnerPlayer, ColorCrit, 10)
	for range 15 {
		sim.Tick()
	}

	lines := sim.RenderLines(40, 12)
	if len(lines) != 12 {
		t.Fatalf("Expected 12 lines, got %d", len(lines))
	}

	hasColoredParticle := false
	for _, l := range lines {
		if strings.Contains(l, AnsiSolidEscape(ColorCrit)) || strings.Contains(l, AnsiEscape(ColorCrit)) {
			hasColoredParticle = true
			break
		}
	}
	if !hasColoredParticle {
		t.Errorf("Expected rendered lines to contain ANSI sequence for ColorCrit")
	}

	// Resize to wider and taller
	sim.Resize(60, 16)
	if sim.width != 60 || sim.height != 16 {
		t.Errorf("Resize failed: %dx%d", sim.width, sim.height)
	}

	// Reset
	sim.Reset()
	tot, pG, petG, eG := sim.Stats()
	if tot != 0 || pG != 0 || petG != 0 || eG != 0 {
		t.Errorf("Expected 0 stats after Reset, got tot=%d", tot)
	}
	for y := range sim.grid {
		for x := range sim.grid[y] {
			if sim.grid[y][x].Color != ColorNone {
				t.Fatalf("Expected empty grid after Reset, found grain at (%d, %d)", x, y)
			}
		}
	}
}

func TestAllEventColors(t *testing.T) {
	colors := AllEventColors()
	if len(colors) < 10 {
		t.Errorf("Expected at least 10 event colors, got %d", len(colors))
	}
}

func TestSimulationGrainStyles(t *testing.T) {
	sim := NewSimulation(30, 8)
	if sim.GrainStyle() != GrainStyleFineSquare {
		t.Errorf("Expected default GrainStyleFineSquare, got %v", sim.GrainStyle())
	}
	if sim.GrainRune() != '▪' {
		t.Errorf("Expected default rune '▪', got %c", sim.GrainRune())
	}

	// Cycle through styles
	s1 := sim.CycleGrainStyle()
	if sim.GrainStyle() != GrainStyleDot || sim.GrainRune() != '•' || !strings.Contains(s1, "Micro Dot") {
		t.Errorf("Cycle 1 mismatch: %v, %c, %s", sim.GrainStyle(), sim.GrainRune(), s1)
	}

	s2 := sim.CycleGrainStyle()
	if sim.GrainStyle() != GrainStyleShaded || sim.GrainRune() != '░' || !strings.Contains(s2, "Shaded") {
		t.Errorf("Cycle 2 mismatch: %v, %c, %s", sim.GrainStyle(), sim.GrainRune(), s2)
	}

	s3 := sim.CycleGrainStyle()
	if sim.GrainStyle() != GrainStyleBlock || sim.GrainRune() != '█' || !strings.Contains(s3, "Solid Block") {
		t.Errorf("Cycle 3 mismatch: %v, %c, %s", sim.GrainStyle(), sim.GrainRune(), s3)
	}

	s4 := sim.CycleGrainStyle()
	if sim.GrainStyle() != GrainStyleFineSquare || sim.GrainRune() != '▪' {
		t.Errorf("Cycle 4 wrap around mismatch: %v, %c, %s", sim.GrainStyle(), sim.GrainRune(), s4)
	}

	// Set style directly
	sim.SetGrainStyle(GrainStyleShaded)
	if sim.GrainStyle() != GrainStyleShaded {
		t.Errorf("SetGrainStyle failed")
	}

	// Render with fine grain style (uses AnsiEscape without solid background)
	sim.SetGrainStyle(GrainStyleFineSquare)
	sim.Drop(OwnerPlayer, ColorPlayerHit, 5)
	for range 10 {
		sim.Tick()
	}
	lines := sim.RenderLines(30, 8)
	foundRune := false
	for _, l := range lines {
		if strings.ContainsRune(l, '▪') {
			foundRune = true
			break
		}
	}
	if !foundRune {
		t.Errorf("Expected rendered lines to contain fine square '▪'")
	}
}
