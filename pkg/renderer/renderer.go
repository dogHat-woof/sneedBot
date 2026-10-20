// Package renderer provides double-buffered, differential terminal screen rendering,
// raw mode lifecycle management, ANSI escape sequence optimizations, and cross-platform resize handling.
package renderer

import (
	"bufio"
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

// isCJK returns true if a rune is an East Asian CJK ideograph, Hangul, Kana, or Fullwidth character
// that displays across two character cells in monospace terminal emulators.
func isCJK(r rune) bool {
	return (r >= 0x1100 && r <= 0x115F) || // Hangul Jamo
		(r >= 0x2E80 && r <= 0xA4CF) || // CJK Radicals, Kangxi, Ideographs, Symbols, Hiragana, Katakana, Bopomofo, Yi
		(r >= 0xAC00 && r <= 0xD7AF) || // Hangul Syllables
		(r >= 0xF900 && r <= 0xFAFF) || // CJK Compatibility Ideographs
		(r >= 0xFE30 && r <= 0xFE4F) || // CJK Compatibility Forms
		(r >= 0xFF01 && r <= 0xFF60) || // Fullwidth Forms (ASCII and punctuation)
		(r >= 0xFFE0 && r <= 0xFFE6) || // Fullwidth Symbols
		(r >= 0x20000 && r <= 0x2FA1F)  // CJK Unified Ideographs Extension B-F
}

var (
	emojiWidthMu      sync.RWMutex
	currentEmojiWidth = DetectDefaultEmojiWidth()
)

// DetectDefaultEmojiWidth detects the appropriate emoji column width for the current terminal.
// Web/IDE embedded terminals (like Antigravity, VS Code, xterm.js) typically render emojis in 1 cell.
// Standard desktop terminals (like macOS Terminal.app, suckless ST, iTerm2) render emojis in 2 cells.
func DetectDefaultEmojiWidth() int {
	// 1. Explicit user environment override
	if val := os.Getenv("SNEED_EMOJI_WIDTH"); val != "" {
		if val == "1" {
			return 1
		}
		if val == "2" {
			return 2
		}
	}

	// 2. Explicit native desktop terminal checks (macOS Terminal.app, suckless ST)
	if os.Getenv("TERM_PROGRAM") == "Apple_Terminal" {
		return 2
	}
	term := os.Getenv("TERM")
	if term == "st" || strings.HasPrefix(term, "st-") {
		return 2
	}

	// 3. macOS Application Bundle Identifier (__CFBundleIdentifier is injected by macOS launchd
	// into the environment of any terminal/subprocess spawned by Antigravity or VS Code)
	bundleID := strings.ToLower(os.Getenv("__CFBundleIdentifier"))
	if strings.Contains(bundleID, "antigravity") || strings.Contains(bundleID, "vscode") || strings.Contains(bundleID, "cursor") {
		return 1
	}

	// 4. Known IDE / Web terminal programs
	tp := strings.ToLower(os.Getenv("TERM_PROGRAM"))
	if tp == "vscode" || tp == "antigravity" || tp == "warpterminal" {
		return 1
	}

	// 5. Environment variables set by Antigravity or Electron IDEs (e.g. AGY_*, ANTIGRAVITY_*, VSCODE_*)
	for _, env := range os.Environ() {
		parts := strings.SplitN(env, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.ToUpper(parts[0])
		val := strings.ToLower(parts[1])

		if strings.HasPrefix(key, "ANTIGRAVITY_") ||
			strings.HasPrefix(key, "AGY_") ||
			strings.HasPrefix(key, "VSCODE_") {
			return 1
		}

		if strings.Contains(val, "antigravity.app") || strings.Contains(val, "/.gemini/antigravity") {
			return 1
		}
	}

	// 6. Standard native terminal default (macOS Terminal, suckless ST, Linux console, iTerm, etc.)
	return 2
}

// SetEmojiWidth sets the visual cell width allocated for emojis (1 or 2).
func SetEmojiWidth(w int) {
	if w < 1 {
		w = 1
	} else if w > 2 {
		w = 2
	}
	emojiWidthMu.Lock()
	currentEmojiWidth = w
	emojiWidthMu.Unlock()
}

// EmojiWidth returns the current emoji visual cell width.
func EmojiWidth() int {
	emojiWidthMu.RLock()
	defer emojiWidthMu.RUnlock()
	return currentEmojiWidth
}

// RuneWidth calculates the visual width of a single rune in terminal cells.
// CJK fullwidth/ideographic characters return 2, variation selectors return 0,
// and emojis/symbols return the active terminal emoji width (1 for Antigravity/IDE, 2 for macOS/ST).
func RuneWidth(r rune) int {
	if r == 0xFE0F || r == 0xFE0E {
		return 0
	}
	if isCJK(r) {
		return 2
	}
	rw := runewidth.RuneWidth(r)
	if rw > 1 {
		return EmojiWidth()
	}
	return rw
}

// VisibleLen calculates the true visual column width of a string in terminal cells,
// correctly handling ANSI escape codes, double-width CJK characters, and Unicode emoji sequences
// with zero heap allocations.
func VisibleLen(s string) int {
	if s == "" {
		return 0
	}
	w := 0
	inEscape := false

	for _, r := range s {
		if r == '\x1b' {
			inEscape = true
			continue
		}
		if inEscape {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				inEscape = false
			}
			continue
		}
		if r == 0xFE0F || r == 0xFE0E {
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
	sb.Grow(len(s) + 8)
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

// writeCursorPos writes "\033[row;colH" directly to bufio.Writer without fmt.Fprintf heap allocations.
func writeCursorPos(w *bufio.Writer, row, col int) {
	_ = w.WriteByte('\033')
	_ = w.WriteByte('[')
	_, _ = w.WriteString(strconv.Itoa(row))
	_ = w.WriteByte(';')
	_, _ = w.WriteString(strconv.Itoa(col))
	_ = w.WriteByte('H')
}

// writeWipeRow writes "\033[row;1H\033[2K" to wipe a row without allocations.
func writeWipeRow(w *bufio.Writer, row int) {
	writeCursorPos(w, row, 1)
	_, _ = w.WriteString("\033[2K")
}

// writeClearDown writes "\033[row;1H\033[J" to clear from row to screen bottom without allocations.
func writeClearDown(w *bufio.Writer, row int) {
	writeCursorPos(w, row, 1)
	_, _ = w.WriteString("\033[J")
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

	// SAFETY GUARD: Clamp line widths to terminal width to prevent auto-wrap displacement
	if w > 0 {
		for i := range currentLines {
			if VisibleLen(currentLines[i]) > w {
				currentLines[i] = TruncateVisible(currentLines[i], w)
			}
		}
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
			writeCursorPos(r.writer, lineNum, 1)

			if i < len(currentLines) {
				_, _ = r.writer.WriteString(currentLine)
				if VisibleLen(currentLine) < w {
					_, _ = r.writer.WriteString("\033[K") // Clear line remainder only if line doesn't fill row
				}
			} else {
				_, _ = r.writer.WriteString("\033[2K") // Clear whole row
			}
		}
	}

	// Wipe leftover lines below active frame height up to wipeLimit
	for row := len(currentLines) + 1; row <= wipeLimit; row++ {
		writeWipeRow(r.writer, row)
	}

	// Clear from row below active frame to bottom of screen to eliminate any ghost rows or wrapped overflow
	if r.height <= 0 || len(currentLines) < r.height {
		writeClearDown(r.writer, len(currentLines)+1)
	}

	// Position cursor at prompt line end
	if lastLineIdx > 0 {
		lastLineStr := currentLines[lastLineIdx-1]
		cursorCol := VisibleLen(lastLineStr) + 1
		writeCursorPos(r.writer, lastLineIdx, cursorCol)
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
