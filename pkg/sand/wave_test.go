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
