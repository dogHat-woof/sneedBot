package sand

import (
	"math"
	"strings"
	"sync"
)

// WavePacket represents an active traveling combat wave pulse.
type WavePacket struct {
	X         float64
	Velocity  float64
	Color     GrainColor
	Intensity float64
	Decay     float64
	IsCrit    bool
}

// WaveVisualizer tracks competing combat waves traveling between Hero, Pet, and Enemy.
type WaveVisualizer struct {
	mu          sync.Mutex
	packets     []WavePacket
	clashTimer  int // frames remaining for center clash effect
	tickCounter int
}

// NewWaveVisualizer creates a new wave visualizer.
func NewWaveVisualizer() *WaveVisualizer {
	return &WaveVisualizer{
		packets: make([]WavePacket, 0, 32),
	}
}

// AddEvent injects wave pulses for classified event batches.
func (w *WaveVisualizer) AddEvent(batches []DropBatch, width int) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if width < 10 {
		width = 40
	}

	for _, b := range batches {
		switch b.Owner {
		case OwnerPlayer:
			intensity := 1.0
			if b.Color == ColorCrit || b.Color == ColorDoubleHit || b.Count > 1 {
				intensity = 1.6
			}
			w.packets = append(w.packets, WavePacket{
				X:         0,
				Velocity:  1.3,
				Color:     b.Color,
				Intensity: intensity,
				Decay:     0.04,
				IsCrit:    b.Color == ColorCrit,
			})
		case OwnerPet:
			w.packets = append(w.packets, WavePacket{
				X:         float64(width) * 0.22,
				Velocity:  1.1,
				Color:     b.Color,
				Intensity: 0.9,
				Decay:     0.045,
			})
		case OwnerEnemy:
			intensity := 1.0
			if b.Color == ColorCrit || b.Color == ColorDoubleHit || b.Count > 1 {
				intensity = 1.6
			}
			w.packets = append(w.packets, WavePacket{
				X:         float64(width - 1),
				Velocity:  -1.3,
				Color:     b.Color,
				Intensity: intensity,
				Decay:     0.04,
				IsCrit:    b.Color == ColorCrit,
			})
		}
	}
}

// Tick advances wave positions and dampens intensities.
func (w *WaveVisualizer) Tick(width int) {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.tickCounter++
	if w.clashTimer > 0 {
		w.clashTimer--
	}

	if width < 10 {
		width = 40
	}

	alive := w.packets[:0]
	hasHeroNearMid := false
	hasEnemyNearMid := false
	mid := float64(width) / 2.0

	for i := range w.packets {
		p := &w.packets[i]
		p.X += p.Velocity
		p.Intensity -= p.Decay

		if math.Abs(p.X-mid) < 4.0 {
			if p.Velocity > 0 {
				hasHeroNearMid = true
			} else {
				hasEnemyNearMid = true
			}
		}

		if p.Intensity > 0.05 && p.X >= -2 && p.X <= float64(width+2) {
			alive = append(alive, *p)
		}
	}
	w.packets = alive

	if hasHeroNearMid && hasEnemyNearMid {
		w.clashTimer = 4
	}
}

// IsClashing returns true if Hero and Enemy waves are colliding in the center.
func (w *WaveVisualizer) IsClashing() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.clashTimer > 0
}

var waveChars = []rune{' ', ' ', '▂', '▃', '▄', '▅', '▆', '▇', '█'}

// RenderWaveLines renders the competing wave animation into height lines of target width.
func (w *WaveVisualizer) RenderWaveLines(width, height int) []string {
	if width < 10 {
		width = 10
	}
	if height < 1 {
		height = 1
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	// 1. Calculate energy and dominant color at each column x
	type cellEnergy struct {
		val   float64
		color GrainColor
	}
	energies := make([]cellEnergy, width)

	hasPackets := len(w.packets) > 0

	for _, p := range w.packets {
		for x := 0; x < width; x++ {
			dx := float64(x) - p.X
			if math.Abs(dx) < 4.5 {
				// Bell curve contribution
				contrib := p.Intensity * math.Exp(-(dx*dx)/3.5)
				if contrib > energies[x].val {
					energies[x].color = p.Color
				}
				energies[x].val += contrib
			}
		}
	}

	// If no packets or low energy, add gentle ambient ripple
	for x := 0; x < width; x++ {
		ambient := 0.15 + 0.12*math.Sin(float64(x)*0.25+float64(w.tickCounter)*0.2)
		if ambient < 0 {
			ambient = 0
		}
		if !hasPackets || energies[x].val < ambient {
			if energies[x].val == 0 {
				if x < width/2 {
					energies[x].color = ColorPlayerHit
				} else {
					energies[x].color = ColorEnemyHit
				}
			}
			energies[x].val += ambient
		}
	}

	// 2. Map energies across height rows (bottom row is low amplitude, top row is crest)
	// Each row covers an amplitude slice of maxAmp / float64(height)
	lines := make([]string, height)
	maxAmp := float64(height)

	for row := 0; row < height; row++ {
		// row 0 is top, row height-1 is bottom
		rowFromBottom := (height - 1) - row
		rowMin := float64(rowFromBottom)
		rowMax := rowMin + 1.0

		var sb strings.Builder
		sb.Grow(width * 12)

		curColor := ColorNone
		inColor := false
		inSolid := false

		for x := 0; x < width; x++ {
			e := energies[x].val
			if e > maxAmp {
				e = maxAmp
			}

			var ch rune
			if e <= rowMin {
				ch = ' '
			} else if e >= rowMax {
				ch = '█'
			} else {
				fraction := (e - rowMin) / (rowMax - rowMin)
				idx := int(math.Round(fraction * float64(len(waveChars)-1)))
				if idx < 0 {
					idx = 0
				}
				if idx >= len(waveChars) {
					idx = len(waveChars) - 1
				}
				ch = waveChars[idx]
			}

			if ch == ' ' {
				if inColor {
					sb.WriteString(ansiReset)
					inColor = false
					inSolid = false
					curColor = ColorNone
				}
				sb.WriteByte(' ')
			} else {
				c := energies[x].color
				if ch == '█' {
					if c != curColor || !inSolid {
						if inColor {
							sb.WriteString(ansiReset)
						}
						sb.WriteString(AnsiSolidEscape(c))
						inColor = true
						inSolid = true
						curColor = c
					}
					sb.WriteRune('█')
				} else {
					if c != curColor || inSolid {
						if inColor {
							sb.WriteString(ansiReset)
						}
						sb.WriteString(AnsiEscape(c))
						inColor = true
						inSolid = false
						curColor = c
					}
					sb.WriteRune(ch)
				}
			}
		}

		if inColor {
			sb.WriteString(ansiReset)
		}

		lines[row] = sb.String()
	}

	return lines
}
