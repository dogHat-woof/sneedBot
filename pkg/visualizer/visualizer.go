package visualizer

import (
	"math"
	"strings"
	"sync"

	"sneeder/pkg/game"
)

// VisualMode defines the primary waveform rendering mode of the visualizer.
type VisualMode int

const (
	ModeFullBars VisualMode = iota // Classic competing spectrum bars filling from bottom to crest
	ModeTopLine                    // Oscilloscope-style floating top crest line
	ModePeakHold                   // Hi-fi spectrum bars with floating peak-hold caps
	ModeMirrored                   // Symmetric waveform expanding up and down from center axis
)

const visualModeCount = 4

func (m VisualMode) String() string {
	switch m {
	case ModeFullBars:
		return "📊 Full Bars"
	case ModeTopLine:
		return "📈 Top Line"
	case ModePeakHold:
		return "🎚️ Peak-Hold EQ"
	case ModeMirrored:
		return "🔊 Mirrored Wave"
	default:
		return "📊 Full Bars"
	}
}

// GlyphStyle defines the character glyph palette used to draw waves and bars.
type GlyphStyle int

const (
	GlyphStyleBars     GlyphStyle = iota // '█' Smooth fractional spectrum blocks (default)
	GlyphStyleThinLine                   // '─' Sleek synth scanlines
	GlyphStyleDots                       // '•' Retro LED matrix dots
	GlyphStyleShaded                     // '░' Shaded neon gradient blocks
)

const glyphStyleCount = 4

func (s GlyphStyle) String() string {
	switch s {
	case GlyphStyleBars:
		return "█ Spectrum Bars"
	case GlyphStyleThinLine:
		return "─ Thin Synth"
	case GlyphStyleDots:
		return "• Matrix Dots"
	case GlyphStyleShaded:
		return "░ Neon Shaded"
	default:
		return "█ Spectrum Bars"
	}
}

func (s GlyphStyle) Rune() rune {
	switch s {
	case GlyphStyleBars:
		return '█'
	case GlyphStyleThinLine:
		return '─'
	case GlyphStyleDots:
		return '•'
	case GlyphStyleShaded:
		return '░'
	default:
		return '█'
	}
}

// SpeedPreset controls wave propagation velocity, amplitude sensitivity, and decay rate.
type SpeedPreset int

const (
	SpeedNormal SpeedPreset = iota // Balanced default response
	SpeedChill                     // Slower, smoother lo-fi waves
	SpeedHyper                     // Fast, bass-boosted high sensitivity waves
)

const speedPresetCount = 3

func (p SpeedPreset) String() string {
	switch p {
	case SpeedNormal:
		return "⚡ Normal"
	case SpeedChill:
		return "🌊 Chill"
	case SpeedHyper:
		return "🔥 Hyper"
	default:
		return "⚡ Normal"
	}
}

func (p SpeedPreset) multipliers() (speedMult, ampMult, decayMult float64) {
	switch p {
	case SpeedChill:
		return 0.65, 0.85, 0.65
	case SpeedHyper:
		return 1.45, 1.35, 1.15
	default:
		return 1.0, 1.0, 1.0
	}
}

// WavePacket represents an active traveling combat wave pulse.
type WavePacket struct {
	X         float64
	Velocity  float64
	Color     EventColor
	Intensity float64
	Decay     float64
	IsCrit    bool
}

// Visualizer manages real-time competing combat waves, peak-hold equalizers,
// visual modes, glyph styles, speed presets, and event telemetry counters.
type Visualizer struct {
	mu                sync.RWMutex
	width             int
	height            int
	renderWidth       int
	packets           []WavePacket
	peaks             []float64
	peakColors        []EventColor
	peakHold          []int
	clashTimer        int
	tickCounter       int
	totalEvents       int64
	playerEvents      int64
	petEvents         int64
	enemyEvents       int64
	colorCounts       map[EventColor]int64
	mode              VisualMode
	glyphStyle        GlyphStyle
	speedPreset       SpeedPreset
	colorEscapes      map[EventColor]string
	colorSolidEscapes map[EventColor]string
}

// NewVisualizer initializes a combat wave visualizer with default dimensions and settings.
func NewVisualizer(width, height int) *Visualizer {
	if width < 10 {
		width = 10
	}
	if height < 3 {
		height = 3
	}

	return &Visualizer{
		width:       width,
		height:      height,
		renderWidth: width,
		packets:     make([]WavePacket, 0, 32),
		peaks:       make([]float64, width),
		peakColors:  make([]EventColor, width),
		peakHold:    make([]int, width),
		colorCounts: make(map[EventColor]int64),
		mode:        ModeFullBars,
		glyphStyle:  GlyphStyleBars,
		speedPreset: SpeedNormal,
	}
}

// Mode returns the active visual mode.
func (v *Visualizer) Mode() VisualMode {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.mode
}

// ModeName returns the display name of the active visual mode.
func (v *Visualizer) ModeName() string {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.mode.String()
}

// SetMode sets the active visual mode.
func (v *Visualizer) SetMode(mode VisualMode) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if mode < 0 || int(mode) >= visualModeCount {
		mode = ModeFullBars
	}
	v.mode = mode
}

// CycleMode advances to the next visual mode and returns its display name.
func (v *Visualizer) CycleMode() string {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.mode = (v.mode + 1) % visualModeCount
	return v.mode.String()
}

// GlyphStyle returns the active glyph rendering style.
func (v *Visualizer) GlyphStyle() GlyphStyle {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.glyphStyle
}

// GlyphStyleName returns the display name of the active glyph style.
func (v *Visualizer) GlyphStyleName() string {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.glyphStyle.String()
}

// GlyphRune returns the representative rune for the active glyph style.
func (v *Visualizer) GlyphRune() rune {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.glyphStyle.Rune()
}

// SetGlyphStyle sets the glyph rendering style.
func (v *Visualizer) SetGlyphStyle(style GlyphStyle) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if style < 0 || int(style) >= glyphStyleCount {
		style = GlyphStyleBars
	}
	v.glyphStyle = style
}

// CycleGlyphStyle cycles through available glyph styles and returns the new style name.
func (v *Visualizer) CycleGlyphStyle() string {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.glyphStyle = (v.glyphStyle + 1) % glyphStyleCount
	return v.glyphStyle.String()
}

// SpeedPreset returns the active wave speed/sensitivity preset.
func (v *Visualizer) SpeedPreset() SpeedPreset {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.speedPreset
}

// SpeedPresetName returns the display name of the active speed preset.
func (v *Visualizer) SpeedPresetName() string {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.speedPreset.String()
}

// SetSpeedPreset updates the active speed preset.
func (v *Visualizer) SetSpeedPreset(preset SpeedPreset) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if preset < 0 || int(preset) >= speedPresetCount {
		preset = SpeedNormal
	}
	v.speedPreset = preset
}

// CycleSpeedPreset cycles through speed presets and returns the new preset name.
func (v *Visualizer) CycleSpeedPreset() string {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.speedPreset = (v.speedPreset + 1) % speedPresetCount
	return v.speedPreset.String()
}

// GetEmitterX returns the horizontal column coordinate associated with a given owner channel.
func (v *Visualizer) GetEmitterX(owner Owner) int {
	v.mu.RLock()
	defer v.mu.RUnlock()
	w := v.renderWidth
	if w <= 1 {
		w = v.width
	}
	if w <= 1 {
		return 0
	}

	switch owner {
	case OwnerPlayer:
		return 0
	case OwnerPet:
		return max(1, min(w-2, int(float64(w)*0.22)))
	case OwnerEnemy:
		return w - 1
	default:
		return w / 2
	}
}

// AddPulse injects wave pulses of the given color into the owner's channel.
func (v *Visualizer) AddPulse(owner Owner, color EventColor, count int) {
	if color == ColorNone || count <= 0 {
		return
	}
	v.AddEvent([]PulseBatch{{Owner: owner, Color: color, Count: count}}, v.width)
}

// ProcessEvent translates a game.LogEvent into competing wave pulses and updates telemetry stats.
func (v *Visualizer) ProcessEvent(evt game.LogEvent) {
	batches := ClassifyLogEvent(evt)
	if len(batches) == 0 {
		return
	}
	v.AddEvent(batches, v.width)
}

// AddEvent injects wave pulses for classified event batches and increments telemetry counters.
func (v *Visualizer) AddEvent(batches []PulseBatch, width int) {
	v.mu.Lock()
	defer v.mu.Unlock()

	if v.renderWidth >= 10 {
		width = v.renderWidth
	} else {
		if width < 10 {
			width = 40
		}
		v.renderWidth = width
	}

	baseSpeed := max(1.3, float64(width)/36.0)

	for _, b := range batches {
		if b.Color == ColorNone || b.Count <= 0 {
			continue
		}

		v.totalEvents += int64(b.Count)
		switch b.Owner {
		case OwnerPlayer:
			v.playerEvents += int64(b.Count)
		case OwnerPet:
			v.petEvents += int64(b.Count)
		case OwnerEnemy:
			v.enemyEvents += int64(b.Count)
		}
		v.colorCounts[b.Color] += int64(b.Count)

		switch b.Owner {
		case OwnerPlayer:
			intensity := 1.0
			if b.Color == ColorCrit || b.Color == ColorDoubleHit || b.Count > 1 {
				intensity = 1.6
			}
			v.packets = append(v.packets, WavePacket{
				X:         0,
				Velocity:  baseSpeed,
				Color:     b.Color,
				Intensity: intensity,
				Decay:     0.04,
				IsCrit:    b.Color == ColorCrit,
			})
		case OwnerPet:
			v.packets = append(v.packets, WavePacket{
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
			v.packets = append(v.packets, WavePacket{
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

// Tick advances wave positions, dampens intensities, and decays peak-hold caps.
func (v *Visualizer) Tick() {
	v.mu.Lock()
	defer v.mu.Unlock()

	v.tickCounter++
	if v.clashTimer > 0 {
		v.clashTimer--
	}

	width := v.renderWidth
	if width < 10 {
		width = max(10, v.width)
	}

	speedMult, _, decayMult := v.speedPreset.multipliers()

	alive := v.packets[:0]
	hasHeroNearMid := false
	hasEnemyNearMid := false
	mid := float64(width) / 2.0
	clashRadius := max(4.0, float64(width)*0.08)

	for i := range v.packets {
		p := &v.packets[i]
		p.X += p.Velocity * speedMult
		p.Intensity -= p.Decay * decayMult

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
	v.packets = alive

	if hasHeroNearMid && hasEnemyNearMid {
		v.clashTimer = 4
	}

	// Decay peak-hold caps
	for i := range v.peaks {
		if v.peakHold[i] > 0 {
			v.peakHold[i]--
		} else if v.peaks[i] > 0 {
			v.peaks[i] = max(0, v.peaks[i]-0.055*decayMult)
		}
	}
}

// IsClashing returns true if Hero and Enemy waves are colliding in the center.
func (v *Visualizer) IsClashing() bool {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.clashTimer > 0
}

// Resize updates the visualizer target canvas dimensions while rescaling active wave positions.
func (v *Visualizer) Resize(newWidth, newHeight int) {
	if newWidth < 10 {
		newWidth = 10
	}
	if newHeight < 1 {
		newHeight = 1
	}

	v.mu.Lock()
	defer v.mu.Unlock()

	v.resizeLocked(newWidth, newHeight)
}

func (v *Visualizer) resizeLocked(newWidth, newHeight int) {
	if v.renderWidth != newWidth {
		if v.renderWidth > 1 && len(v.packets) > 0 {
			scale := float64(newWidth-1) / float64(v.renderWidth-1)
			for i := range v.packets {
				v.packets[i].X *= scale
				v.packets[i].Velocity *= scale
			}
		}
		v.renderWidth = newWidth
	}
	if len(v.peaks) != newWidth {
		newPeaks := make([]float64, newWidth)
		newColors := make([]EventColor, newWidth)
		newHold := make([]int, newWidth)
		if len(v.peaks) > 0 {
			for x := 0; x < newWidth; x++ {
				oldX := (x * len(v.peaks)) / newWidth
				if oldX >= 0 && oldX < len(v.peaks) {
					newPeaks[x] = v.peaks[oldX]
					newColors[x] = v.peakColors[oldX]
					newHold[x] = v.peakHold[oldX]
				}
			}
		}
		v.peaks = newPeaks
		v.peakColors = newColors
		v.peakHold = newHold
	}
	v.width = newWidth
	v.height = newHeight
}

// Reset clears active wave packets, peak holds, and zeroes event counters.
func (v *Visualizer) Reset() {
	v.mu.Lock()
	defer v.mu.Unlock()

	v.packets = v.packets[:0]
	v.clashTimer = 0
	clear(v.peaks)
	clear(v.peakColors)
	clear(v.peakHold)
	v.totalEvents = 0
	v.playerEvents = 0
	v.petEvents = 0
	v.enemyEvents = 0
	clear(v.colorCounts)
}

// Stats returns the event counters for total, player, pet, and enemy channels.
func (v *Visualizer) Stats() (total, player, pet, enemy int64) {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.totalEvents, v.playerEvents, v.petEvents, v.enemyEvents
}

// SetColorTheme updates the active ANSI escape maps used when rendering wave pulses.
func (v *Visualizer) SetColorTheme(escapes, solidEscapes map[EventColor]string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.colorEscapes = escapes
	v.colorSolidEscapes = solidEscapes
}

func (v *Visualizer) escapeFor(c EventColor, solid bool) string {
	if solid {
		if v != nil && v.colorSolidEscapes != nil {
			if esc, ok := v.colorSolidEscapes[c]; ok {
				return esc
			}
		}
		return AnsiSolidEscape(c)
	}
	if v != nil && v.colorEscapes != nil {
		if esc, ok := v.colorEscapes[c]; ok {
			return esc
		}
	}
	return AnsiEscape(c)
}

// AnsiEscape returns the active foreground ANSI escape string for the specified event color.
func (v *Visualizer) AnsiEscape(c EventColor) string {
	if v != nil {
		v.mu.RLock()
		defer v.mu.RUnlock()
		return v.escapeFor(c, false)
	}
	return AnsiEscape(c)
}

// AnsiSolidEscape returns the active solid ANSI escape string for the specified event color.
func (v *Visualizer) AnsiSolidEscape(c EventColor) string {
	if v != nil {
		v.mu.RLock()
		defer v.mu.RUnlock()
		return v.escapeFor(c, true)
	}
	return AnsiSolidEscape(c)
}

var (
	waveChars    = []rune{' ', ' ', '▂', '▃', '▄', '▅', '▆', '▇', '█'}
	topLineChars = []rune{'⎽', '⎼', '─', '⎻', '⎺'}
)

// RenderWaveLines renders the competing wave animation into target height lines.
func (v *Visualizer) RenderWaveLines(width, height int) []string {
	return v.RenderLines(width, height)
}

// RenderLines renders the visualizer canvas into height ANSI-colored lines of target width,
// honoring the active VisualMode, GlyphStyle, and SpeedPreset.
func (v *Visualizer) RenderLines(width, height int) []string {
	if width < 10 {
		width = 10
	}
	if height < 1 {
		height = 1
	}

	v.mu.Lock()
	defer v.mu.Unlock()

	v.resizeLocked(width, height)

	speedMult, ampMult, _ := v.speedPreset.multipliers()

	// 1. Calculate raw energy and dominant color at each column x
	type cellEnergy struct {
		val   float64
		color EventColor
	}
	energies := make([]cellEnergy, width)

	hasPackets := len(v.packets) > 0
	spread := max(3.5, float64(width)/18.0)
	cutoff := max(4.5, math.Sqrt(spread)*2.5)

	for _, p := range v.packets {
		for x := 0; x < width; x++ {
			dx := float64(x) - p.X
			if math.Abs(dx) < cutoff {
				contrib := p.Intensity * ampMult * math.Exp(-(dx*dx)/spread)
				// Add subtle harmonic frequency texture on tall canvases
				if height >= 6 {
					harmonic := 1.0 + 0.14*math.Cos(dx*1.2-float64(v.tickCounter)*0.35)
					contrib *= harmonic
				}
				if contrib > energies[x].val {
					energies[x].color = p.Color
				}
				energies[x].val += contrib
			}
		}
	}

	// Add center clash surge when colliding
	if v.clashTimer > 0 {
		mid := float64(width) / 2.0
		clashSpread := max(2.5, float64(width)/28.0)
		for x := 0; x < width; x++ {
			dx := float64(x) - mid
			if math.Abs(dx) < clashSpread*2.2 {
				surge := 0.55 * ampMult * math.Exp(-(dx*dx)/clashSpread)
				energies[x].val += surge
				if energies[x].color == ColorNone {
					energies[x].color = ColorCrit
				}
			}
		}
	}

	// Gentle ambient carrier ripple
	for x := 0; x < width; x++ {
		ambient := (0.15 + 0.12*math.Sin(float64(x)*0.25+float64(v.tickCounter)*0.2*speedMult)) * ampMult
		if ambient < 0 {
			ambient = 0
		}
		if !hasPackets || energies[x].val < ambient {
			if energies[x].val == 0 || energies[x].color == ColorNone {
				if x < width/2 {
					energies[x].color = ColorPlayerHit
				} else {
					energies[x].color = ColorEnemyHit
				}
			}
			energies[x].val += ambient
		}
	}

	// 2. Scale column amplitudes to target canvas height and update peak-hold registers
	maxAmp := float64(height)
	scaleFactor := 1.0
	if height > 3 {
		scaleFactor = float64(height) / 3.0
	}

	colHeights := make([]float64, width)
	crestRows := make([]int, width)

	for x := 0; x < width; x++ {
		hVal := energies[x].val * scaleFactor
		if hVal > maxAmp {
			hVal = maxAmp
		}
		if hVal < 0 {
			hVal = 0
		}
		colHeights[x] = hVal

		cRow := int(math.Floor(max(0.05, min(maxAmp-0.001, hVal))))
		crestRows[x] = max(0, min(height-1, cRow))

		normE := hVal / maxAmp
		if normE >= v.peaks[x] {
			v.peaks[x] = normE
			v.peakColors[x] = energies[x].color
			v.peakHold[x] = 3
		} else if v.peakColors[x] == ColorNone {
			v.peakColors[x] = energies[x].color
		}
	}

	// 3. Render rows according to active VisualMode and GlyphStyle
	lines := make([]string, height)
	midY := float64(height) / 2.0

	for row := 0; row < height; row++ {
		rowFromBottom := (height - 1) - row
		rowMin := float64(rowFromBottom)
		rowMax := rowMin + 1.0

		var sb strings.Builder
		sb.Grow(width * 12)

		curColor := ColorNone
		inColor := false
		inSolid := false

		for x := 0; x < width; x++ {
			e := colHeights[x]
			c := energies[x].color
			var ch rune = ' '
			useSolid := false

			switch v.mode {
			case ModeTopLine:
				cRow := crestRows[x]
				if rowFromBottom == cRow {
					frac := e - math.Floor(e)
					ch = v.topLineGlyph(frac, e/maxAmp)
				} else if x > 0 {
					// Bridge steep vertical slopes between x-1 and x so the line stays connected
					prevRow := crestRows[x-1]
					lowR := min(cRow, prevRow)
					highR := max(cRow, prevRow)
					if rowFromBottom > lowR && rowFromBottom < highR {
						ch = v.bridgeGlyph()
					}
				}

			case ModeMirrored:
				rowCenter := float64(row) + 0.5
				dist := math.Abs(rowCenter - midY)
				halfSpan := max(0.22, e/2.0)
				if dist <= halfSpan {
					edgeDist := halfSpan - dist
					ch, useSolid = v.mirroredGlyph(rowCenter, midY, dist, edgeDist)
				}

			case ModePeakHold:
				barTopRow := int(math.Floor(e))
				peakRow := int(math.Floor(min(0.999, v.peaks[x]) * maxAmp))
				if e > rowMin {
					ch, useSolid = v.barCellGlyph(e, rowMin, rowMax, rowFromBottom, height)
				} else if rowFromBottom == peakRow && peakRow > barTopRow && v.peaks[x] > 0.08 {
					ch = v.peakCapGlyph()
					if v.peakColors[x] != ColorNone {
						c = v.peakColors[x]
					}
					useSolid = false
				}

			default: // ModeFullBars
				if e > rowMin {
					ch, useSolid = v.barCellGlyph(e, rowMin, rowMax, rowFromBottom, height)
				}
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
				if useSolid {
					if c != curColor || !inSolid {
						if inColor {
							sb.WriteString(ansiReset)
						}
						sb.WriteString(v.escapeFor(c, true))
						inColor = true
						inSolid = true
						curColor = c
					}
					sb.WriteRune(ch)
				} else {
					if c != curColor || inSolid {
						if inColor {
							sb.WriteString(ansiReset)
						}
						sb.WriteString(v.escapeFor(c, false))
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

func (v *Visualizer) barCellGlyph(e, rowMin, rowMax float64, rowFromBottom, height int) (rune, bool) {
	switch v.glyphStyle {
	case GlyphStyleThinLine:
		if e >= rowMax-0.15 {
			return '═', false
		}
		return '─', false
	case GlyphStyleDots:
		if e >= rowMax-0.25 {
			return '•', false
		}
		return '·', false
	case GlyphStyleShaded:
		rel := float64(rowFromBottom+1) / float64(max(1, height))
		switch {
		case rel > 0.75:
			return '█', false
		case rel > 0.45:
			return '▓', false
		case rel > 0.20:
			return '▒', false
		default:
			return '░', false
		}
	default: // GlyphStyleBars
		if e >= rowMax {
			return '█', true
		}
		fraction := (e - rowMin) / (rowMax - rowMin)
		idx := int(math.Round(fraction * float64(len(waveChars)-1)))
		idx = max(0, min(len(waveChars)-1, idx))
		ch := waveChars[idx]
		return ch, ch == '█'
	}
}

func (v *Visualizer) topLineGlyph(frac, normE float64) rune {
	switch v.glyphStyle {
	case GlyphStyleDots:
		if normE > 0.6 {
			return '●'
		}
		return '•'
	case GlyphStyleShaded:
		if normE > 0.6 {
			return '█'
		}
		return '▓'
	case GlyphStyleThinLine:
		idx := int(math.Round(frac * float64(len(topLineChars)-1)))
		idx = max(0, min(len(topLineChars)-1, idx))
		return topLineChars[idx]
	default: // GlyphStyleBars
		if normE > 0.72 {
			return '━'
		}
		idx := int(math.Round(frac * float64(len(topLineChars)-1)))
		idx = max(0, min(len(topLineChars)-1, idx))
		return topLineChars[idx]
	}
}

func (v *Visualizer) bridgeGlyph() rune {
	switch v.glyphStyle {
	case GlyphStyleDots:
		return '·'
	case GlyphStyleShaded:
		return '▒'
	default:
		return '│'
	}
}

func (v *Visualizer) peakCapGlyph() rune {
	switch v.glyphStyle {
	case GlyphStyleDots:
		return '•'
	case GlyphStyleShaded:
		return '▓'
	case GlyphStyleThinLine:
		return '─'
	default:
		return '━'
	}
}

func (v *Visualizer) mirroredGlyph(rowCenter, midY, dist, edgeDist float64) (rune, bool) {
	switch v.glyphStyle {
	case GlyphStyleThinLine:
		if dist < 0.6 {
			return '═', false
		}
		return '─', false
	case GlyphStyleDots:
		if edgeDist >= 0.45 {
			return '•', false
		}
		return '·', false
	case GlyphStyleShaded:
		if dist < 0.6 {
			return '█', false
		}
		if edgeDist >= 0.45 {
			return '▓', false
		}
		return '░', false
	default: // GlyphStyleBars
		if edgeDist >= 0.6 {
			return '█', true
		}
		if rowCenter < midY {
			return '▄', false
		}
		if rowCenter > midY {
			return '▀', false
		}
		return '━', false
	}
}
