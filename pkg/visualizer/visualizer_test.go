package visualizer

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

func TestVisualizerLifecycle(t *testing.T) {
	v := NewVisualizer(40, 6)

	// 1. Initial idle state renders ambient wave without panicking
	lines := v.RenderLines(40, 3)
	if len(lines) != 3 {
		t.Fatalf("Expected 3 lines from visualizer, got %d", len(lines))
	}

	// 2. Add events from Hero, Pet, and Enemy
	v.AddPulse(OwnerPlayer, ColorPlayerHit, 2)
	v.AddPulse(OwnerPet, ColorPetHit, 1)
	v.AddPulse(OwnerEnemy, ColorEnemyHit, 2)

	tot, pEvt, petEvt, eEvt := v.Stats()
	if tot != 5 || pEvt != 2 || petEvt != 1 || eEvt != 2 {
		t.Fatalf("Stats mismatch: tot=%d p=%d pet=%d e=%d", tot, pEvt, petEvt, eEvt)
	}

	if len(v.packets) != 3 {
		t.Errorf("Expected 3 active wave packets, got %d", len(v.packets))
	}

	// 3. Tick propagates waves
	initialHeroX := v.packets[0].X
	v.Tick()
	if v.packets[0].X <= initialHeroX {
		t.Errorf("Expected Hero wave packet to advance rightward, initial %f, current %f", initialHeroX, v.packets[0].X)
	}

	// 4. Render lines contains wave characters
	rendered := v.RenderLines(40, 3)
	joined := strings.Join(rendered, "\n")
	hasWaveRune := false
	for _, ch := range waveChars {
		if ch != ' ' && strings.ContainsRune(joined, ch) {
			hasWaveRune = true
			break
		}
	}
	if !hasWaveRune {
		t.Errorf("Rendered wave lines missing wave runes: %s", joined)
	}

	// 5. Test clash trigger when waves cross near center
	vClash := NewVisualizer(40, 6)
	vClash.packets = []WavePacket{
		{X: 19.0, Velocity: 1.0, Color: ColorPlayerHit, Intensity: 1.0, Decay: 0.01},
		{X: 21.0, Velocity: -1.0, Color: ColorEnemyHit, Intensity: 1.0, Decay: 0.01},
	}
	vClash.Tick()
	if !vClash.IsClashing() {
		t.Errorf("Expected clash to trigger when hero and enemy waves cross mid-point")
	}
}

func TestVisualizerModesGlyphsAndSpeeds(t *testing.T) {
	v := NewVisualizer(50, 12)
	v.AddPulse(OwnerPlayer, ColorCrit, 2)
	v.AddPulse(OwnerEnemy, ColorEnemyHit, 2)
	v.Tick()

	// Verify Mode cycling
	if v.Mode() != ModeFullBars {
		t.Fatalf("Expected default ModeFullBars, got %v", v.Mode())
	}
	m1 := v.CycleMode()
	if v.Mode() != ModeTopLine || !strings.Contains(m1, "Top Line") {
		t.Errorf("Expected ModeTopLine, got %v (%s)", v.Mode(), m1)
	}
	m2 := v.CycleMode()
	if v.Mode() != ModePeakHold || !strings.Contains(m2, "Peak-Hold") {
		t.Errorf("Expected ModePeakHold, got %v (%s)", v.Mode(), m2)
	}
	m3 := v.CycleMode()
	if v.Mode() != ModeMirrored || !strings.Contains(m3, "Mirrored") {
		t.Errorf("Expected ModeMirrored, got %v (%s)", v.Mode(), m3)
	}
	m4 := v.CycleMode()
	if v.Mode() != ModeFullBars || !strings.Contains(m4, "Full Bars") {
		t.Errorf("Expected wrap to ModeFullBars, got %v (%s)", v.Mode(), m4)
	}

	// Verify GlyphStyle cycling
	if v.GlyphStyle() != GlyphStyleBars || v.GlyphRune() != '█' {
		t.Fatalf("Expected default GlyphStyleBars ('█'), got %v (%c)", v.GlyphStyle(), v.GlyphRune())
	}
	g1 := v.CycleGlyphStyle()
	if v.GlyphStyle() != GlyphStyleThinLine || v.GlyphRune() != '─' || !strings.Contains(g1, "Thin Synth") {
		t.Errorf("Expected GlyphStyleThinLine, got %v (%s)", v.GlyphStyle(), g1)
	}
	g2 := v.CycleGlyphStyle()
	if v.GlyphStyle() != GlyphStyleDots || v.GlyphRune() != '•' || !strings.Contains(g2, "Matrix Dots") {
		t.Errorf("Expected GlyphStyleDots, got %v (%s)", v.GlyphStyle(), g2)
	}
	g3 := v.CycleGlyphStyle()
	if v.GlyphStyle() != GlyphStyleShaded || v.GlyphRune() != '░' || !strings.Contains(g3, "Neon Shaded") {
		t.Errorf("Expected GlyphStyleShaded, got %v (%s)", v.GlyphStyle(), g3)
	}
	g4 := v.CycleGlyphStyle()
	if v.GlyphStyle() != GlyphStyleBars || v.GlyphRune() != '█' || !strings.Contains(g4, "Spectrum Bars") {
		t.Errorf("Expected wrap to GlyphStyleBars, got %v (%s)", v.GlyphStyle(), g4)
	}

	// Verify SpeedPreset cycling
	if v.SpeedPreset() != SpeedNormal {
		t.Fatalf("Expected default SpeedNormal, got %v", v.SpeedPreset())
	}
	sp1 := v.CycleSpeedPreset()
	if v.SpeedPreset() != SpeedChill || !strings.Contains(sp1, "Chill") {
		t.Errorf("Expected SpeedChill, got %v (%s)", v.SpeedPreset(), sp1)
	}
	sp2 := v.CycleSpeedPreset()
	if v.SpeedPreset() != SpeedHyper || !strings.Contains(sp2, "Hyper") {
		t.Errorf("Expected SpeedHyper, got %v (%s)", v.SpeedPreset(), sp2)
	}
	sp3 := v.CycleSpeedPreset()
	if v.SpeedPreset() != SpeedNormal || !strings.Contains(sp3, "Normal") {
		t.Errorf("Expected wrap to SpeedNormal, got %v (%s)", v.SpeedPreset(), sp3)
	}

	// Verify rendering across all mode & glyph combinations
	modes := []VisualMode{ModeFullBars, ModeTopLine, ModePeakHold, ModeMirrored}
	glyphs := []GlyphStyle{GlyphStyleBars, GlyphStyleThinLine, GlyphStyleDots, GlyphStyleShaded}

	for _, mode := range modes {
		v.SetMode(mode)
		for _, gs := range glyphs {
			v.SetGlyphStyle(gs)
			lines := v.RenderLines(50, 12)
			if len(lines) != 12 {
				t.Errorf("Mode %v Glyph %v: expected 12 lines, got %d", mode, gs, len(lines))
			}
			joined := strings.Join(lines, "\n")
			if !strings.Contains(joined, "\033[") {
				t.Errorf("Mode %v Glyph %v: expected ANSI colors in rendered output", mode, gs)
			}
		}
	}
}

func TestVisualizerWideTerminalEnemyRightEdge(t *testing.T) {
	v := NewVisualizer(72, 16)

	// Case 1: Event arrives before first render at 140 columns, then renders at 140 columns
	v.AddEvent([]PulseBatch{{Owner: OwnerEnemy, Color: ColorEnemyHit, Count: 1}}, v.width)
	_ = v.RenderWaveLines(140, 3)

	if len(v.packets) != 1 {
		t.Fatalf("Expected 1 enemy packet, got %d", len(v.packets))
	}
	if v.packets[0].X < 138.0 {
		t.Errorf("Expected enemy wave rescaled to right edge (~139), got X=%f", v.packets[0].X)
	}

	// Case 2: Subsequent enemy event spawns directly at right edge (139) of the 140-col visualizer
	v.Reset()
	v.AddEvent([]PulseBatch{{Owner: OwnerEnemy, Color: ColorEnemyHit, Count: 1}}, v.width)
	if len(v.packets) != 1 {
		t.Fatalf("Expected 1 enemy packet after reset, got %d", len(v.packets))
	}
	if v.packets[0].X != 139.0 {
		t.Errorf("Expected enemy wave to spawn at right edge 139.0, got X=%f", v.packets[0].X)
	}
}

func TestVisualizerResetAndResize(t *testing.T) {
	v := NewVisualizer(40, 12)
	v.AddPulse(OwnerPlayer, ColorCrit, 10)
	v.Tick()

	lines := v.RenderLines(40, 12)
	if len(lines) != 12 {
		t.Fatalf("Expected 12 lines, got %d", len(lines))
	}

	// Resize to wider and taller
	v.Resize(60, 16)
	if v.width != 60 || v.height != 16 {
		t.Errorf("Resize failed: %dx%d", v.width, v.height)
	}

	// Reset
	v.Reset()
	tot, pG, petG, eG := v.Stats()
	if tot != 0 || pG != 0 || petG != 0 || eG != 0 {
		t.Errorf("Expected 0 stats after Reset, got tot=%d", tot)
	}
}

func TestAllEventColors(t *testing.T) {
	colors := AllEventColors()
	if len(colors) < 10 {
		t.Errorf("Expected at least 10 event colors, got %d", len(colors))
	}
}
