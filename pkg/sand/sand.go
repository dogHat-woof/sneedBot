package sand

import (
	"math/rand/v2"
	"strings"
	"sync"

	"sneeder/pkg/game"
)

// GrainStyle defines the rendering character glyph and style used for sand particles.
type GrainStyle int

const (
	GrainStyleFineSquare GrainStyle = iota // '▪' Fine Square (default)
	GrainStyleDot                          // '•' Micro Dot
	GrainStyleShaded                       // '░' Shaded Grain
	GrainStyleBlock                        // '█' Solid Block
)

func (s GrainStyle) String() string {
	switch s {
	case GrainStyleFineSquare:
		return "▪ Fine Square"
	case GrainStyleDot:
		return "• Micro Dot"
	case GrainStyleShaded:
		return "░ Shaded"
	case GrainStyleBlock:
		return "█ Solid Block"
	default:
		return "▪ Fine Square"
	}
}

func (s GrainStyle) Rune() rune {
	switch s {
	case GrainStyleFineSquare:
		return '▪' // U+25AA Fine Black Square
	case GrainStyleDot:
		return '•' // U+2022 Bullet
	case GrainStyleShaded:
		return '░' // U+2591 Light Shade
	case GrainStyleBlock:
		return '█' // U+2588 Full Block
	default:
		return '▪'
	}
}

// Grain represents an individual particle of sand resting or falling in the grid.
type Grain struct {
	Color GrainColor
	Char  rune
}

// Simulation manages the falling-sand cellular automata physics, pile emitters,
// particle counters, and live grid rendering.
type Simulation struct {
	mu           sync.RWMutex
	width        int
	height       int
	grid         [][]Grain
	totalGrains  int64
	playerGrains int64
	petGrains    int64
	enemyGrains  int64
	colorCounts  map[GrainColor]int64
	grainStyle        GrainStyle
	particleChar      rune
	wave              *WaveVisualizer
	colorEscapes      map[GrainColor]string
	colorSolidEscapes map[GrainColor]string
}

// NewSimulation initializes a falling-sand simulation grid with default dimensions.
func NewSimulation(width, height int) *Simulation {
	if width < 10 {
		width = 10
	}
	if height < 4 {
		height = 4
	}

	grid := make([][]Grain, height)
	for y := range grid {
		grid[y] = make([]Grain, width)
	}

	return &Simulation{
		width:        width,
		height:       height,
		grid:         grid,
		colorCounts:  make(map[GrainColor]int64),
		grainStyle:   GrainStyleFineSquare,
		particleChar: '▪',
		wave:         NewWaveVisualizer(),
	}
}

// GrainStyle returns the current particle grain style.
func (s *Simulation) GrainStyle() GrainStyle {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.grainStyle
}

// GrainStyleName returns the display name of the current grain style.
func (s *Simulation) GrainStyleName() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.grainStyle.String()
}

// GrainRune returns the rune character corresponding to the current grain style.
func (s *Simulation) GrainRune() rune {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.grainStyle.Rune()
}

// SetGrainStyle updates the particle rendering style.
func (s *Simulation) SetGrainStyle(style GrainStyle) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.grainStyle = style
	s.particleChar = style.Rune()
}

// CycleGrainStyle cycles through available grain styles and returns the new style name.
func (s *Simulation) CycleGrainStyle() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.grainStyle = (s.grainStyle + 1) % 4
	s.particleChar = s.grainStyle.Rune()
	return s.grainStyle.String()
}

// GetEmitterX returns the horizontal column index where sand drops for a given owner.
func (s *Simulation) GetEmitterX(owner Owner) int {
	w := s.width
	if w <= 1 {
		return 0
	}

	switch owner {
	case OwnerPlayer:
		// Hero pile (~30% across)
		x := (w * 30) / 100
		return max(1, min(w-3, x))
	case OwnerPet:
		// Companion pile (~46% across, nestled between Hero and Enemy)
		x := (w * 46) / 100
		return max(2, min(w-2, x))
	case OwnerEnemy:
		// Enemy pile (~64% across)
		x := (w * 64) / 100
		return max(3, min(w-2, x))
	default:
		return w / 2
	}
}

// Drop introduces particles of the given color into the owner's designated pile.
func (s *Simulation) Drop(owner Owner, color GrainColor, count int) {
	if color == ColorNone || count <= 0 {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	baseX := s.GetEmitterX(owner)

	for range count {
		// Natural jitter with occasional wider burst splash (+/-2) for dynamic chaos
		jitter := rand.IntN(3) - 1
		if rand.Float64() < 0.25 {
			jitter = rand.IntN(5) - 2
		}
		targetX := baseX + jitter
		if targetX < 0 {
			targetX = 0
		} else if targetX >= s.width {
			targetX = s.width - 1
		}

		// Spawn particle at top row, or adjacent if top row is occupied
		spawned := false
		for _, x := range []int{targetX, targetX - 1, targetX + 1} {
			if x >= 0 && x < s.width && s.grid[0][x].Color == ColorNone {
				s.grid[0][x] = Grain{
					Color: color,
					Char:  s.particleChar,
				}
				spawned = true
				break
			}
		}

		// If top is completely clogged, dissolve bottom rows slightly to keep visualizer dynamic
		if !spawned {
			s.compactBottomRowLocked()
			if s.grid[0][targetX].Color == ColorNone {
				s.grid[0][targetX] = Grain{
					Color: color,
					Char:  s.particleChar,
				}
			}
		}

		// Track stats
		s.totalGrains++
		switch owner {
		case OwnerPlayer:
			s.playerGrains++
		case OwnerPet:
			s.petGrains++
		case OwnerEnemy:
			s.enemyGrains++
		}
		s.colorCounts[color]++
	}
}

// compactBottomRowLocked gently dissolves bottom grains when a pile reaches ceiling.
func (s *Simulation) compactBottomRowLocked() {
	if s.height <= 2 {
		return
	}
	// Shift bottom-most row away randomly to allow fresh sand to flow
	bottomY := s.height - 1
	for x := 0; x < s.width; x++ {
		if s.grid[bottomY][x].Color != ColorNone && rand.Float64() < 0.35 {
			s.grid[bottomY][x] = Grain{}
		}
	}
}

// ProcessEvent translates a game.LogEvent into sand drops for the appropriate pile.
func (s *Simulation) ProcessEvent(evt game.LogEvent) {
	batches := ClassifyLogEvent(evt)
	for _, b := range batches {
		s.Drop(b.Owner, b.Color, b.Count)
	}
	if s.wave != nil {
		s.wave.AddEvent(batches, s.width)
	}
}

// Tick advances the falling sand physics simulation by one step.
func (s *Simulation) Tick() {
	s.mu.Lock()
	defer s.mu.Unlock()

	w, h := s.width, s.height
	if h < 2 || w < 2 {
		return
	}

	// Update from row h-2 down to row 0 so falling grains advance 1 cell per tick
	for y := h - 2; y >= 0; y-- {
		// Randomize horizontal traversal order to avoid directional drifting bias
		xOrder := rand.Perm(w)

		for _, x := range xOrder {
			g := s.grid[y][x]
			if g.Color == ColorNone {
				continue
			}

			// 1. Check straight down
			if s.grid[y+1][x].Color == ColorNone {
				s.grid[y+1][x] = g
				s.grid[y][x] = Grain{}
				continue
			}

			// 2. Check down-left and down-right diagonals
			leftOpen := x > 0 && s.grid[y+1][x-1].Color == ColorNone
			rightOpen := x < w-1 && s.grid[y+1][x+1].Color == ColorNone

			if leftOpen && rightOpen {
				// Random 50/50 tumble left or right
				if rand.IntN(2) == 0 {
					s.grid[y+1][x-1] = g
				} else {
					s.grid[y+1][x+1] = g
				}
				s.grid[y][x] = Grain{}
			} else if leftOpen {
				s.grid[y+1][x-1] = g
				s.grid[y][x] = Grain{}
			} else if rightOpen {
				s.grid[y+1][x+1] = g
				s.grid[y][x] = Grain{}
			} else {
				// 3. Dynamic avalanche tumble: if immediate diagonals are blocked,
				// check if a steep pile edge exists 2 steps away to trigger avalanches into neighboring valleys
				if rand.Float64() < 0.12 {
					canSlideLeft := x > 1 && s.grid[y][x-1].Color == ColorNone && s.grid[y+1][x-2].Color == ColorNone
					canSlideRight := x < w-2 && s.grid[y][x+1].Color == ColorNone && s.grid[y+1][x+2].Color == ColorNone
					if canSlideLeft && canSlideRight {
						if rand.IntN(2) == 0 {
							s.grid[y+1][x-2] = g
						} else {
							s.grid[y+1][x+2] = g
						}
						s.grid[y][x] = Grain{}
					} else if canSlideLeft {
						s.grid[y+1][x-2] = g
						s.grid[y][x] = Grain{}
					} else if canSlideRight {
						s.grid[y+1][x+2] = g
						s.grid[y][x] = Grain{}
					}
				}
			}
		}
	}

	if s.wave != nil {
		s.wave.Tick(s.width)
	}
}

// RenderWaveLines renders the competing combat waves into target height lines without resizing the sand arena.
func (s *Simulation) RenderWaveLines(width, height int) []string {
	if s.wave == nil {
		return make([]string, height)
	}
	return s.wave.RenderWaveLines(width, height)
}

// IsClashing returns true if Hero and Enemy waves are currently colliding in the center.
func (s *Simulation) IsClashing() bool {
	if s.wave == nil {
		return false
	}
	return s.wave.IsClashing()
}

// Resize adjusts the simulation grid dimensions while preserving existing settled sand piles.
func (s *Simulation) Resize(newWidth, newHeight int) {
	if newWidth < 10 {
		newWidth = 10
	}
	if newHeight < 4 {
		newHeight = 4
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.width == newWidth && s.height == newHeight {
		return
	}

	newGrid := make([][]Grain, newHeight)
	for y := range newGrid {
		newGrid[y] = make([]Grain, newWidth)
	}

	oldW, oldH := s.width, s.height

	// Map old grains preserving their vertical distance from the floor
	for oldY := range oldH {
		for oldX := range oldW {
			g := s.grid[oldY][oldX]
			if g.Color == ColorNone {
				continue
			}

			distFromFloor := (oldH - 1) - oldY
			newY := (newHeight - 1) - distFromFloor
			newX := (oldX * newWidth) / oldW

			if newY >= 0 && newY < newHeight && newX >= 0 && newX < newWidth {
				// Avoid overwriting if occupied
				if newGrid[newY][newX].Color == ColorNone {
					newGrid[newY][newX] = g
				} else if newY > 0 && newGrid[newY-1][newX].Color == ColorNone {
					newGrid[newY-1][newX] = g
				}
			}
		}
	}

	s.width = newWidth
	s.height = newHeight
	s.grid = newGrid
}

// Reset clears all particles and zeroes grain counters.
func (s *Simulation) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()

	for y := range s.grid {
		for x := range s.grid[y] {
			s.grid[y][x] = Grain{}
		}
	}

	s.totalGrains = 0
	s.playerGrains = 0
	s.petGrains = 0
	s.enemyGrains = 0
	clear(s.colorCounts)
	if s.wave != nil {
		s.wave.Reset()
	}
}

// Stats returns the grain counters for total, player, pet, and enemy piles.
func (s *Simulation) Stats() (total, player, pet, enemy int64) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.totalGrains, s.playerGrains, s.petGrains, s.enemyGrains
}

// SetColorTheme updates the active ANSI escape maps used when rendering grains and wave pulses.
func (s *Simulation) SetColorTheme(escapes, solidEscapes map[GrainColor]string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.colorEscapes = escapes
	s.colorSolidEscapes = solidEscapes
	if s.wave != nil {
		s.wave.SetColorTheme(escapes, solidEscapes)
	}
}

func (s *Simulation) escapeFor(c GrainColor, solid bool) string {
	if solid {
		if s != nil && s.colorSolidEscapes != nil {
			if esc, ok := s.colorSolidEscapes[c]; ok {
				return esc
			}
		}
		return AnsiSolidEscape(c)
	}
	if s != nil && s.colorEscapes != nil {
		if esc, ok := s.colorEscapes[c]; ok {
			return esc
		}
	}
	return AnsiEscape(c)
}

// AnsiEscape returns the active foreground ANSI escape string for the specified grain color.
func (s *Simulation) AnsiEscape(c GrainColor) string {
	if s != nil {
		s.mu.RLock()
		defer s.mu.RUnlock()
		return s.escapeFor(c, false)
	}
	return AnsiEscape(c)
}

// AnsiSolidEscape returns the active solid ANSI escape string for the specified grain color.
func (s *Simulation) AnsiSolidEscape(c GrainColor) string {
	if s != nil {
		s.mu.RLock()
		defer s.mu.RUnlock()
		return s.escapeFor(c, true)
	}
	return AnsiSolidEscape(c)
}

// RenderLines formats the simulation grid into colored ANSI string lines.
// If width and height differ from current simulation dimensions, the grid is automatically resized.
func (s *Simulation) RenderLines(targetWidth, targetHeight int) []string {
	if targetWidth > 0 && targetHeight > 0 {
		s.Resize(targetWidth, targetHeight)
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	w, h := s.width, s.height
	lines := make([]string, h)

	for y := 0; y < h; y++ {
		var sb strings.Builder
		sb.Grow(w * 12)

		curColor := ColorNone
		inColor := false

		for x := 0; x < w; x++ {
			g := s.grid[y][x]
			if g.Color == ColorNone {
				if inColor {
					sb.WriteString(ansiReset)
					inColor = false
					curColor = ColorNone
				}
				sb.WriteByte(' ')
			} else {
				if g.Color != curColor {
					if inColor {
						sb.WriteString(ansiReset)
					}
					if s.grainStyle == GrainStyleBlock {
						sb.WriteString(s.escapeFor(g.Color, true))
					} else {
						sb.WriteString(s.escapeFor(g.Color, false))
					}
					inColor = true
					curColor = g.Color
				}
				ch := s.grainStyle.Rune()
				sb.WriteRune(ch)
			}
		}

		if inColor {
			sb.WriteString(ansiReset)
		}

		lines[y] = sb.String()
	}

	return lines
}
