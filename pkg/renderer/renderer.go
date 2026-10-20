// Package renderer provides double-buffered, differential terminal screen rendering,
// raw mode lifecycle management, ANSI escape sequence optimizations, and cross-platform resize handling.
package renderer

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/mattn/go-runewidth"
	"golang.org/x/term"
)

// =====================================================================
// RENDERING
// =====================================================================

// TerminalRenderer manages differential frame updates, double buffering, and terminal bounds
type TerminalRenderer struct {
	mu               sync.Mutex
	previousLines    []string
	maxLinesRendered int
	cursorHidden     bool
	writer           *bufio.Writer
	width            int
	height           int
	lastWidth        int
	lastHeight       int
	sizeProvider     func() (int, int, error)
}

// NewTerminalRenderer initializes a default differential terminal renderer attached to os.Stdout.
func NewTerminalRenderer() *TerminalRenderer {
	return NewCustomRenderer(os.Stdout, func() (int, int) {
		w, h, err := term.GetSize(int(os.Stdout.Fd()))
		if err != nil || w <= 0 {
			w = 80
		}
		if err != nil || h <= 0 {
			h = 24
		}
		return w, h
	})
}

// NewCustomRenderer creates a renderer with a custom output writer and terminal dimension provider.
// This allows deterministic in-memory testing of ANSI escape codes, screen diffing, and sizing.
func NewCustomRenderer(w io.Writer, sizeFn func() (int, int)) *TerminalRenderer {
	r := &TerminalRenderer{
		previousLines: make([]string, 0),
		writer:        bufio.NewWriter(w),
		sizeProvider: func() (int, int, error) {
			if sizeFn != nil {
				width, height := sizeFn()
				return width, height, nil
			}
			return 80, 24, nil
		},
	}
	width, height := r.UpdateSize()
	r.lastWidth = width
	r.lastHeight = height
	return r
}

var ansiPattern = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)

// isEmojiOrWideSymbol returns true if a rune is an emoji or pictographic symbol that
// modern terminal emulators render across 2 character cells.
func isEmojiOrWideSymbol(r rune) bool {
	// Full emoji plane (1F300 - 1FAFF) including flags (1F1E6 - 1F1FF)
	if (r >= 0x1F300 && r <= 0x1FAFF) || (r >= 0x1F1E6 && r <= 0x1F1FF) {
		return true
	}
	// Common BMP emoji symbols in Miscellaneous Symbols, Dingbats, and Misc Technical
	switch r {
	case 0x23F0, 0x23F1, 0x23F2, 0x23F3, // ⏰ ⏱ ⏲ ⏳
		0x231A, 0x231B,                 // ⌚ ⌛
		0x2694,                         // ⚔
		0x26CF,                         // ⛏
		0x2699,                         // ⚙
		0x26A1,                         // ⚡
		0x2764,                         // ❤
		0x2728,                         // ✨
		0x2B50,                         // ⭐
		0x26A0,                         // ⚠
		0x2705,                         // ✅
		0x274C,                         // ❌
		0x2753, 0x2754, 0x2755,         // ❓ ❔ ❕
		0x2757,                         // ❗
		0x2615:                         // ☕
		return true
	}
	return false
}

// RuneWidth calculates the visual width of a single rune in terminal cells,
// properly classifying emojis and symbols as 2 cells.
func RuneWidth(r rune) int {
	if r == 0xFE0F || r == 0xFE0E {
		return 0
	}
	if isEmojiOrWideSymbol(r) {
		return 2
	}
	return runewidth.RuneWidth(r)
}

// VisibleLen calculates the true visual column width of a string in terminal cells,
// correctly handling ANSI escape codes, double-width CJK characters, and Unicode emoji sequences.
func VisibleLen(s string) int {
	clean := ansiPattern.ReplaceAllString(s, "")
	runes := []rune(clean)
	w := 0
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if r == 0xFE0F || r == 0xFE0E {
			continue
		}
		// If followed by VS-16 emoji presentation selector, it's always 2 cells
		if i+1 < len(runes) && runes[i+1] == 0xFE0F {
			w += 2
			i++
			continue
		}
		w += RuneWidth(r)
	}
	return w
}

// TruncateVisible truncates a string so that its visible column width does not exceed maxWidth.
// Preserves ANSI escape codes up to the truncation point and appends an ANSI reset sequence.
func TruncateVisible(s string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	if VisibleLen(s) <= maxWidth {
		return s
	}

	var sb strings.Builder
	curWidth := 0
	inEscape := false
	runes := []rune(s)

	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if r == '\x1b' {
			inEscape = true
			sb.WriteRune(r)
			continue
		}
		if inEscape {
			sb.WriteRune(r)
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				inEscape = false
			}
			continue
		}

		if r == 0xFE0F || r == 0xFE0E {
			sb.WriteRune(r)
			continue
		}

		rw := RuneWidth(r)
		hasVS16 := (i+1 < len(runes) && runes[i+1] == 0xFE0F)
		if hasVS16 {
			rw = 2
		}

		if curWidth+rw > maxWidth {
			break
		}
		sb.WriteRune(r)
		if hasVS16 {
			sb.WriteRune(runes[i+1])
			i++
		}
		curWidth += rw
	}

	sb.WriteString("\033[0m")
	return sb.String()
}

// Lock-free internal helper (MUST be called while tr.mu is already held)
func (r *TerminalRenderer) updateSizeLocked() (int, int) {
	var w, h int
	if r.sizeProvider != nil {
		var err error
		w, h, err = r.sizeProvider()
		if err != nil || w <= 0 {
			w = 80
		}
		if err != nil || h <= 0 {
			h = 24
		}
	} else {
		w, h = 80, 24
	}

	r.width = w
	r.height = h
	return w, h
}

// UpdateSize queries x/term and safely updates cached dimensions (Thread-Safe)
func (r *TerminalRenderer) UpdateSize() (int, int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.updateSizeLocked()
}

// Bounds returns thread-safe cached terminal width and height
func (r *TerminalRenderer) Bounds() (int, int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.width, r.height
}

// Width returns thread-safe cached terminal width
func (r *TerminalRenderer) Width() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.width
}

// Height returns thread-safe cached terminal height
func (r *TerminalRenderer) Height() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.height
}

// HideCursor disables the terminal cursor immediately (thread-safe)
func (r *TerminalRenderer) HideCursor() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.cursorHidden = true
	_, _ = r.writer.WriteString("\033[?25l")
	_ = r.writer.Flush()
}

// ShowCursor enables the terminal cursor immediately (thread-safe)
func (r *TerminalRenderer) ShowCursor() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.cursorHidden = false
	_, _ = r.writer.WriteString("\033[?25h")
	_ = r.writer.Flush()
}

// EnableAltScreen switches to the alternate terminal buffer (thread-safe)
func (r *TerminalRenderer) EnableAltScreen() {
	r.mu.Lock()
	defer r.mu.Unlock()

	_, _ = r.writer.WriteString("\033[?1049h")
	_ = r.writer.Flush()
}

// DisableAltScreen exits the alternate terminal buffer (thread-safe)
func (r *TerminalRenderer) DisableAltScreen() {
	r.mu.Lock()
	defer r.mu.Unlock()

	_, _ = r.writer.WriteString("\033[?1049l")
	_ = r.writer.Flush()
}

// SnapCursor saves the cursor position (thread-safe)
func (r *TerminalRenderer) SnapCursor() {
	r.mu.Lock()
	defer r.mu.Unlock()

	_, _ = r.writer.WriteString("\0337")
	_ = r.writer.Flush()
}

// EnterTUIMode enters the alternate screen, hides the cursor, enables mouse reporting,
// switches stdin to raw mode (if terminal), and provides a cleanup callback to safely restore
// the primary terminal screen and input mode.
func (r *TerminalRenderer) EnterTUIMode() func() {
	r.mu.Lock()
	// Save prompt location on primary screen before flipping buffers
	// \0337: save cursor
	// \033[?1049h: switch to alternate screen
	// \033[?25l: hide cursor
	// \033[?1000h\033[?1006h: enable SGR mouse click tracking
	_, _ = r.writer.WriteString("\0337\033[?1049h\033[?25l\033[?1000h\033[?1006h")
	_ = r.writer.Flush()
	r.cursorHidden = true
	r.mu.Unlock()

	var oldState *term.State
	stdinFd := int(os.Stdin.Fd())
	if term.IsTerminal(stdinFd) {
		if state, err := term.MakeRaw(stdinFd); err == nil {
			oldState = state
		}
	}

	return func() {
		if oldState != nil {
			_ = term.Restore(stdinFd, oldState)
		}

		r.mu.Lock()
		defer r.mu.Unlock()

		// 1. Disable mouse tracking
		_, _ = r.writer.WriteString("\033[?1006l\033[?1000l")
		// 2. Exit alternate screen buffer
		_, _ = r.writer.WriteString("\033[?1049l")
		// 3. Restore saved cursor position back to original shell prompt line
		_, _ = r.writer.WriteString("\0338")
		// 4. Ensure cursor is visible
		_, _ = r.writer.WriteString("\033[?25h")
		// 5. Reset graphics formatting
		_, _ = r.writer.WriteString("\033[0m")
		_ = r.writer.Flush()
		r.cursorHidden = false
	}
}

// ParseMouseClick inspects a raw terminal input string for an SGR mouse click sequence (\x1b[<btn;col;rowM).
// If it is a left mouse button press (btn 0), it returns (col, row, true) in 1-based screen coordinates.
func ParseMouseClick(raw string) (col, row int, ok bool) {
	if !strings.HasPrefix(raw, "\x1b[<") {
		return 0, 0, false
	}
	if !strings.HasSuffix(raw, "M") {
		return 0, 0, false
	}
	body := strings.TrimSuffix(raw[3:len(raw)-1], ";")
	parts := strings.Split(body, ";")
	if len(parts) != 3 {
		return 0, 0, false
	}
	btn, err0 := strconv.Atoi(parts[0])
	x, err1 := strconv.Atoi(parts[1])
	y, err2 := strconv.Atoi(parts[2])
	if err0 != nil || err1 != nil || err2 != nil {
		return 0, 0, false
	}
	if btn != 0 {
		return 0, 0, false
	}
	return x, y, true
}

// ClearScreen performs a complete buffer reset and differential cache flush (thread-safe)
func (r *TerminalRenderer) ClearScreen() {
	r.mu.Lock()
	defer r.mu.Unlock()

	_, _ = r.writer.WriteString("\033[2J\033[H")
	_ = r.writer.Flush()
	r.previousLines = nil
	r.maxLinesRendered = 0
}

// RenderFrame takes a formatted string input and displays it cleanly to the terminal
func (r *TerminalRenderer) RenderFrame(frameContent string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	// 1. Refresh dimensions dynamically using internal lock-free helper!
	w, h := r.updateSizeLocked()

	// 2. RESIZE GUARD: If dimensions changed, issue a full screen wipe (\033[2J)
	if r.lastHeight != h || r.lastWidth != w {
		_, _ = r.writer.WriteString("\033[2J\033[H")
		r.previousLines = nil // Reset cache to force clean redraw
		r.maxLinesRendered = 0
		r.lastHeight = h
		r.lastWidth = w
	}

	currentLines := strings.Split(frameContent, "\n")

	// SAFETY GUARD: Hard-truncate frame height to r.height
	if r.height > 0 && len(currentLines) > r.height {
		currentLines = currentLines[:r.height]
	}

	if len(currentLines) > r.maxLinesRendered {
		r.maxLinesRendered = len(currentLines)
	}

	wipeLimit := max(len(r.previousLines), r.maxLinesRendered)
	if r.height > 0 && wipeLimit > r.height {
		wipeLimit = r.height
	}

	maxLines := max(len(currentLines), len(r.previousLines))
	lastLineIdx := len(currentLines)

	for i := range maxLines {
		var currentLine, prevLine string
		if i < len(currentLines) {
			currentLine = currentLines[i]
		}
		if i < len(r.previousLines) {
			prevLine = r.previousLines[i]
		}

		lineNum := i + 1

		// Force redraw only if line content changed
		if currentLine != prevLine {
			_, _ = fmt.Fprintf(r.writer, "\033[%d;1H", lineNum)

			if i < len(currentLines) {
				_, _ = r.writer.WriteString(currentLine)
				_, _ = r.writer.WriteString("\033[K") // Clear line remainder
			} else {
				_, _ = r.writer.WriteString("\033[2K") // Clear whole row
			}
		}
	}

	// Wipe leftover lines below active frame height up to wipeLimit
	for row := len(currentLines) + 1; row <= wipeLimit; row++ {
		_, _ = fmt.Fprintf(r.writer, "\033[%d;1H\033[2K", row)
	}

	// Clear from row below active frame to bottom of screen to eliminate any ghost rows or wrapped overflow
	if r.height <= 0 || len(currentLines) < r.height {
		_, _ = fmt.Fprintf(r.writer, "\033[%d;1H\033[J", len(currentLines)+1)
	}

	// Position cursor at prompt line end
	if lastLineIdx > 0 {
		lastLineStr := currentLines[lastLineIdx-1]
		cursorCol := VisibleLen(lastLineStr) + 1
		_, _ = fmt.Fprintf(r.writer, "\033[%d;%dH", lastLineIdx, cursorCol)
	}

	// Cursor visibility toggle
	if r.cursorHidden {
		_, _ = r.writer.WriteString("\033[?25l")
	} else {
		_, _ = r.writer.WriteString("\033[?25h")
	}

	_ = r.writer.Flush()
	r.previousLines = currentLines
	r.maxLinesRendered = len(currentLines)
}
