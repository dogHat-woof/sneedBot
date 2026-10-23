package sand

import (
	"strings"
	"testing"
)

func TestWaveVisualizerLifecycle(t *testing.T) {
	wv := NewWaveVisualizer()

	// 1. Initial idle state renders ambient wave without panicking
	lines := wv.RenderWaveLines(40, 3)
	if len(lines) != 3 {
		t.Fatalf("Expected 3 lines from wave visualizer, got %d", len(lines))
	}

	// 2. Add events from Hero, Pet, and Enemy
	events := []DropBatch{
		{Owner: OwnerPlayer, Color: ColorPlayerHit, Count: 1},
		{Owner: OwnerPet, Color: ColorPetHit, Count: 1},
		{Owner: OwnerEnemy, Color: ColorEnemyHit, Count: 1},
	}
	wv.AddEvent(events, 40)

	if len(wv.packets) != 3 {
		t.Errorf("Expected 3 active wave packets, got %d", len(wv.packets))
	}

	// 3. Tick propagates waves
	initialHeroX := wv.packets[0].X
	wv.Tick(40)
	if wv.packets[0].X <= initialHeroX {
		t.Errorf("Expected Hero wave packet to advance rightward, initial %f, current %f", initialHeroX, wv.packets[0].X)
	}

	// 4. Render lines contains wave characters
	rendered := wv.RenderWaveLines(40, 3)
	joined := strings.Join(rendered, "\n")
	hasWaveRune := false
	for _, ch := range waveChars {
		if strings.ContainsRune(joined, ch) {
			hasWaveRune = true
			break
		}
	}
	if !hasWaveRune {
		t.Errorf("Rendered wave lines missing wave runes: %s", joined)
	}

	// 5. Test clash trigger when waves cross near center
	wvClash := NewWaveVisualizer()
	wvClash.packets = []WavePacket{
		{X: 19.0, Velocity: 1.0, Color: ColorPlayerHit, Intensity: 1.0, Decay: 0.01},
		{X: 21.0, Velocity: -1.0, Color: ColorEnemyHit, Intensity: 1.0, Decay: 0.01},
	}
	wvClash.Tick(40)
	if !wvClash.IsClashing() {
		t.Errorf("Expected clash to trigger when hero and enemy waves cross mid-point")
	}
}

func TestWaveVisualizerWideTerminalEnemyRightEdge(t *testing.T) {
	// Simulation defaults to width 72, while Clash Visualizer on a wide terminal renders at e.g. 140 columns.
	sim := NewSimulation(72, 16)

	// Case 1: Event arrives before first render at 140 columns, then renders at 140 columns
	sim.wave.AddEvent([]DropBatch{{Owner: OwnerEnemy, Color: ColorEnemyHit, Count: 1}}, sim.width)
	_ = sim.RenderWaveLines(140, 3)

	if len(sim.wave.packets) != 1 {
		t.Fatalf("Expected 1 enemy packet, got %d", len(sim.wave.packets))
	}
	if sim.wave.packets[0].X < 138.0 {
		t.Errorf("Expected enemy wave rescaled to right edge (~139), got X=%f", sim.wave.packets[0].X)
	}

	// Case 2: Subsequent enemy event spawns directly at right edge (139) of the 140-col visualizer
	sim.Reset()
	sim.wave.AddEvent([]DropBatch{{Owner: OwnerEnemy, Color: ColorEnemyHit, Count: 1}}, sim.width)
	if len(sim.wave.packets) != 1 {
		t.Fatalf("Expected 1 enemy packet after reset, got %d", len(sim.wave.packets))
	}
	if sim.wave.packets[0].X != 139.0 {
		t.Errorf("Expected enemy wave to spawn at right edge 139.0, got X=%f", sim.wave.packets[0].X)
	}
}
