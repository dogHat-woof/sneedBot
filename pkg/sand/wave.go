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
	mu                sync.Mutex
	packets           []WavePacket
	clashTimer        int // frames remaining for center clash effect
	tickCounter       int
	renderWidth       int // most recent rendered canvas width for accurate right-edge spawning
	colorEscapes      map[GrainColor]string
	colorSolidEscapes map[GrainColor]string
}

// SetColorTheme updates the active ANSI escape maps used when rendering wave pulses.
func (w *WaveVisualizer) SetColorTheme(escapes, solidEscapes map[GrainColor]string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.colorEscapes = escapes
	w.colorSolidEscapes = solidEscapes
}

func (w *WaveVisualizer) escapeFor(c GrainColor, solid bool) string {
	if solid {
		if w != nil && w.colorSolidEscapes != nil {
			if esc, ok := w.colorSolidEscapes[c]; ok {
				return esc
			}
		}
		return AnsiSolidEscape(c)
	}
	if w != nil && w.colorEscapes != nil {
		if esc, ok := w.colorEscapes[c]; ok {
			return esc
		}
	}
	return AnsiEscape(c)
}

// AnsiEscape returns the active foreground ANSI escape string for the specified grain color.
func (w *WaveVisualizer) AnsiEscape(c GrainColor) string {
	if w != nil {
		w.mu.Lock()
		defer w.mu.Unlock()
		return w.escapeFor(c, false)
	}
	return AnsiEscape(c)
}

// AnsiSolidEscape returns the active solid ANSI escape string for the specified grain color.
func (w *WaveVisualizer) AnsiSolidEscape(c GrainColor) string {
	if w != nil {
		w.mu.Lock()
		defer w.mu.Unlock()
		return w.escapeFor(c, true)
	}
	return AnsiSolidEscape(c)
}

// NewWaveVisualizer creates a new wave visualizer.
func NewWaveVisualizer() *WaveVisualizer {
	return &WaveVisualizer{
		packets: make([]WavePacket, 0, 32),
	}
}

// Reset clears active wave packets and clash state.
func (w *WaveVisualizer) Reset() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.packets = w.packets[:0]
	w.clashTimer = 0
}

// AddEvent injects wave pulses for classified event batches.
func (w *WaveVisualizer) AddEvent(batches []DropBatch, width int) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.renderWidth >= 10 {
		width = w.renderWidth
	} else {
		if width < 10 {
			width = 40
		}
		w.renderWidth = width
	}

	baseSpeed := max(1.3, float64(width)/36.0)

	for _, b := range batches {
		switch b.Owner {
		case OwnerPlayer:
			intensity := 1.0
			if b.Color == ColorCrit || b.Color == ColorDoubleHit || b.Count > 1 {
				intensity = 1.6
			}
			w.packets = append(w.packets, WavePacket{
				X:         0,
				Velocity:  baseSpeed,
				Color:     b.Color,
				Intensity: intensity,
				Decay:     0.04,
				IsCrit:    b.Color == ColorCrit,
			})
		case OwnerPet:
			w.packets = append(w.packets, WavePacket{
				X:         float64(width) * 0.22,
				Velocity:  baseSpeed * 0.85,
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
				Velocity:  -baseSpeed,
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

	if w.renderWidth >= 10 {
		width = w.renderWidth
	} else if width < 10 {
		width = 40
	}

	alive := w.packets[:0]
	hasHeroNearMid := false
	hasEnemyNearMid := false
	mid := float64(width) / 2.0
	clashRadius := max(4.0, float64(width)*0.08)

	for i := range w.packets {
		p := &w.packets[i]
		p.X += p.Velocity
		p.Intensity -= p.Decay

		if math.Abs(p.X-mid) < clashRadius {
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

	if w.renderWidth != width {
		if w.renderWidth > 1 && len(w.packets) > 0 {
			scale := float64(width-1) / float64(w.renderWidth-1)
			for i := range w.packets {
				w.packets[i].X *= scale
				w.packets[i].Velocity *= scale
			}
		}
		w.renderWidth = width
	}

	// 1. Calculate energy and dominant color at each column x
	type cellEnergy struct {
		val   float64
		color GrainColor
	}
	energies := make([]cellEnergy, width)

	hasPackets := len(w.packets) > 0
	spread := max(3.5, float64(width)/18.0)
	cutoff := max(4.5, math.Sqrt(spread)*2.5)

	for _, p := range w.packets {
		for x := 0; x < width; x++ {
			dx := float64(x) - p.X
			if math.Abs(dx) < cutoff {
				// Bell curve contribution
				contrib := p.Intensity * math.Exp(-(dx*dx)/spread)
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
						sb.WriteString(w.escapeFor(c, true))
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
						sb.WriteString(w.escapeFor(c, false))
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
