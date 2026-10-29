// Package renderer provides double-buffered, differential terminal screen rendering,
// raw mode lifecycle management, ANSI escape sequence optimizations, and cross-platform resize handling.
package renderer

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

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

// isExtendedAEmoji returns true if a rune belongs to the Supplemental Symbols and Pictographs
// Extended-A / Chess Symbols block (U+1FA00..U+1FAFF, introduced in Unicode 11.0-15.0, e.g. 🪙, 🪨, 🩸, 🩹).
// Terminal emulators based on older Unicode width tables (such as Tabby / xterm.js) advance the cursor
// by 1 cell for this block even when rendering standard Unicode 6-11 emojis in 2 cells.
func isExtendedAEmoji(r rune) bool {
	return r >= 0x1FA00 && r <= 0x1FAFF
}

var (
	emojiWidthMu      sync.RWMutex
	currentEmojiWidth int
	currentVS16Width  int
	currentExtAWidth  int

	hasProbedWidths bool
	probedStandard  int
	probedVS16      int
	probedExtA      int
	cprPartial      string
	cprWindowEnd    time.Time
)

func init() {
	std, vs16, extA := DetectDefaultEmojiProfile()
	currentEmojiWidth = std
	currentVS16Width = vs16
	currentExtAWidth = extA
}

// DetectDefaultEmojiProfile detects the 3-tuple of visual cell widths (standardEmoji, vs16Emoji, extAEmoji)
// for the active terminal environment:
//   - IDE / Web terminals (Antigravity, VS Code, Cursor, Warp): (1, 1, 1)
//   - Tabby (local or SSH xterm.js): (2, 1, 1)
//   - Windows PowerShell / Windows Terminal: (2, 2, 2)
//   - Standard POSIX desktop terminals (macOS Terminal.app, suckless ST, iTerm2): (2, 1, 2)
func DetectDefaultEmojiProfile() (standard, vs16, extA int) {
	return detectEmojiProfileForOS(runtime.GOOS)
}

func detectEmojiProfileForOS(goos string) (standard, vs16, extA int) {
	// 1. Explicit user environment override
	if val := strings.ToLower(strings.TrimSpace(os.Getenv("SNEED_EMOJI_WIDTH"))); val != "" {
		switch val {
		case "1":
			return 1, 1, 1
		case "2":
			return 2, 1, 2
		case "tabby", "2,1,1":
			return 2, 1, 1
		case "windows", "powershell", "2,2,2":
			return 2, 2, 2
		}
	}

	// 2. Live ANSI CPR-probed terminal widths (captures SSH clients such as Tabby -> Void Linux)
	emojiWidthMu.RLock()
	probed := hasProbedWidths
	pStd, pVS16, pExtA := probedStandard, probedVS16, probedExtA
	emojiWidthMu.RUnlock()
	if probed {
		return pStd, pVS16, pExtA
	}

	// 3. Explicit native desktop terminal checks (macOS Terminal.app, suckless ST, Tabby, Windows Terminal)
	tp := strings.ToLower(os.Getenv("TERM_PROGRAM"))
	if tp == "apple_terminal" {
		return 2, 1, 2
	}
	if strings.Contains(tp, "tabby") {
		return 2, 1, 1
	}
	termEnv := os.Getenv("TERM")
	if termEnv == "st" || strings.HasPrefix(termEnv, "st-") {
		return 2, 1, 2
	}
	if os.Getenv("WT_SESSION") != "" || os.Getenv("WT_PROFILE_ID") != "" {
		return 2, 2, 2
	}

	// 4. macOS Application Bundle Identifier (__CFBundleIdentifier is injected by macOS launchd
	// into the environment of any terminal/subprocess spawned by Antigravity, VS Code, or Tabby)
	bundleID := strings.ToLower(os.Getenv("__CFBundleIdentifier"))
	if strings.Contains(bundleID, "antigravity") || strings.Contains(bundleID, "vscode") || strings.Contains(bundleID, "cursor") {
		return 1, 1, 1
	}
	if strings.Contains(bundleID, "tabby") {
		return 2, 1, 1
	}

	// 5. Known IDE / Web terminal programs
	if tp == "vscode" || tp == "antigravity" || tp == "warpterminal" {
		return 1, 1, 1
	}

	// 6. Environment variables set by Antigravity, Electron IDEs, or Tabby
	hasTabbyEnv := false
	for _, env := range os.Environ() {
		parts := strings.SplitN(env, "=", 2)
		if len(parts) != 2 || parts[1] == "" {
			continue
		}
		key := strings.ToUpper(parts[0])
		val := strings.ToLower(parts[1])

		if strings.HasPrefix(key, "ANTIGRAVITY_") ||
			strings.HasPrefix(key, "AGY_") ||
			strings.HasPrefix(key, "VSCODE_") {
			return 1, 1, 1
		}

		if strings.Contains(val, "antigravity.app") || strings.Contains(val, "/.gemini/antigravity") {
			return 1, 1, 1
		}

		if strings.HasPrefix(key, "TABBY_") {
			hasTabbyEnv = true
		}
	}
	if hasTabbyEnv {
		return 2, 1, 1
	}

	// 7. Windows PowerShell / Windows Terminal / Windows Console
	// Windows DirectWrite & OpenConsole render VS-16 emoji sequences (⛏️, ⚔️, 🗡️, 🎟️, ❤️) across 2 cells.
	if goos == "windows" ||
		os.Getenv("WT_SESSION") != "" ||
		os.Getenv("WT_PROFILE_ID") != "" ||
		(os.Getenv("PSModulePath") != "" && (os.Getenv("WSL_DISTRO_NAME") != "" || os.Getenv("WSL_INTEROP") != "")) {
		return 2, 2, 2
	}

	// 8. Standard native terminal default (macOS Terminal, suckless ST, Linux console, iTerm, etc.)
	return 2, 1, 2
}

// DetectDefaultEmojiWidth detects the appropriate primary emoji column width for the current terminal.
// Web/IDE embedded terminals (like Antigravity, VS Code) typically render emojis in 1 cell.
// Standard desktop terminals (like macOS Terminal.app, suckless ST, Tabby, Windows PowerShell) render emojis in 2 cells.
func DetectDefaultEmojiWidth() int {
	std, _, _ := DetectDefaultEmojiProfile()
	return std
}

func clampWidth(w int) int {
	if w < 1 {
		return 1
	}
	if w > 2 {
		return 2
	}
	return w
}

// SetEmojiProfile explicitly configures the visual cell widths for standard emojis,
// Variation Selector-16 sequences (e.g. ⛏️, ⚔️, 🗡️, 🎟️), and Unicode 13+ Extended-A emojis (e.g. 🪙, 🪨).
func SetEmojiProfile(standard, vs16, extA int) {
	emojiWidthMu.Lock()
	currentEmojiWidth = clampWidth(standard)
	currentVS16Width = clampWidth(vs16)
	currentExtAWidth = clampWidth(extA)
	emojiWidthMu.Unlock()
}

// SetEmojiWidth sets the visual cell width allocated for emojis (1 or 2).
// When set to 1, all emoji categories use 1 cell. When set to 2, VS-16 and Extended-A sub-widths
// follow the detected terminal profile (e.g. Tabby vs Windows PowerShell vs macOS/POSIX).
func SetEmojiWidth(w int) {
	w = clampWidth(w)
	if w == 1 {
		SetEmojiProfile(1, 1, 1)
		return
	}
	std, vs16, extA := DetectDefaultEmojiProfile()
	if std == 1 {
		// If environment defaulted to 1-cell (e.g. IDE) but caller explicitly requested 2-cell mode
		vs16 = 1
		extA = 2
	}
	SetEmojiProfile(2, vs16, extA)
}

// EmojiWidth returns the current primary emoji visual cell width.
func EmojiWidth() int {
	emojiWidthMu.RLock()
	defer emojiWidthMu.RUnlock()
	return currentEmojiWidth
}

// VS16EmojiWidth returns the visual cell width for text-default symbols followed by U+FE0F (VS-16).
func VS16EmojiWidth() int {
	emojiWidthMu.RLock()
	defer emojiWidthMu.RUnlock()
	return currentVS16Width
}

// ExtAEmojiWidth returns the visual cell width for Unicode 13+ Extended-A emojis (U+1FA00..U+1FAFF).
func ExtAEmojiWidth() int {
	emojiWidthMu.RLock()
	defer emojiWidthMu.RUnlock()
	return currentExtAWidth
}

func getEmojiProfile() (std, vs16, extA int) {
	emojiWidthMu.RLock()
	std, vs16, extA = currentEmojiWidth, currentVS16Width, currentExtAWidth
	emojiWidthMu.RUnlock()
	return
}

func runeWidthWithProfile(r rune, stdW, extAW int) int {
	if r == 0xFE0F || r == 0xFE0E {
		return 0
	}
	if isCJK(r) {
		return 2
	}
	if isExtendedAEmoji(r) {
		return extAW
	}
	rw := runewidth.RuneWidth(r)
	if rw > 1 {
		return stdW
	}
	return rw
}

// RuneWidth calculates the visual width of a single rune in terminal cells.
// CJK fullwidth/ideographic characters return 2, variation selectors return 0,
// and emojis/symbols return the active terminal emoji width.
func RuneWidth(r rune) int {
	stdW, _, extAW := getEmojiProfile()
	return runeWidthWithProfile(r, stdW, extAW)
}

// VisibleLen calculates the true visual column width of a string in terminal cells,
// correctly handling ANSI escape codes, double-width CJK characters, and Unicode emoji sequences
// (including Variation Selector-16 presentation sequences and Extended-A codepoints)
// with zero heap allocations.
func VisibleLen(s string) int {
	if s == "" {
		return 0
	}
	stdW, vs16W, extAW := getEmojiProfile()
	vs16Extra := vs16W - 1

	w := 0
	inEscape := false
	prevRuneWidth := 0
	prevRuneNonASCII := false

	for _, r := range s {
		if r == '\x1b' {
			inEscape = true
			prevRuneNonASCII = false
			continue
		}
		if inEscape {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				inEscape = false
			}
			continue
		}
		if r == 0xFE0F {
			if vs16Extra > 0 && prevRuneNonASCII && prevRuneWidth == 1 {
				w += vs16Extra
			}
			prevRuneNonASCII = false
			continue
		}
		if r == 0xFE0E {
			prevRuneNonASCII = false
			continue
		}
		rw := runeWidthWithProfile(r, stdW, extAW)
		w += rw
		prevRuneWidth = rw
		prevRuneNonASCII = r > 0x7F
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

	stdW, vs16W, extAW := getEmojiProfile()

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

		rw := runeWidthWithProfile(r, stdW, extAW)
		hasVS16 := (i+1 < len(runes) && runes[i+1] == 0xFE0F)
		if hasVS16 && r > 0x7F && rw == 1 && vs16W > 1 {
			rw = vs16W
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

// ShowCursor enables the terminal cursor immediately (thread-safe)
func (r *TerminalRenderer) ShowCursor() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.cursorHidden = false
	_, _ = r.writer.WriteString("\033[?25h")
	_ = r.writer.Flush()
}

// HideCursor disables the terminal cursor immediately (thread-safe)
func (r *TerminalRenderer) HideCursor() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.cursorHidden = true
	_, _ = r.writer.WriteString("\033[?25l")
	_ = r.writer.Flush()
}

// EnterTUIMode enters the alternate screen, hides the cursor, enables mouse reporting,
// switches stdin to raw mode (if terminal), and provides a cleanup callback to safely restore
// the primary terminal screen and input mode.
func (r *TerminalRenderer) EnterTUIMode() func() {
	var oldState *term.State
	stdinFd := int(os.Stdin.Fd())
	isRawTTY := false
	if term.IsTerminal(stdinFd) {
		if state, err := term.MakeRaw(stdinFd); err == nil {
			oldState = state
			isRawTTY = true
		}
	}

	r.mu.Lock()
	// Save prompt location on primary screen before flipping buffers
	// \0337: save cursor
	// \033[?1049h: switch to alternate screen
	// \033[?25l: hide cursor
	// \033[?1000h\033[?1006h: enable SGR mouse click tracking
	_, _ = r.writer.WriteString("\0337\033[?1049h\033[?25l\033[?1000h\033[?1006h")
	if isRawTTY && shouldProbeTerminalEmojiWidths() {
		beginCPRProbeWindow()
		// Probe actual terminal cursor advance on rows 1, 2, 3 for:
		// Row 1: Standard wide emoji (📊 U+1F4CA)
		// Row 2: VS-16 emoji presentation sequence (⚔️ U+2694 U+FE0F)
		// Row 3: Unicode 13+ Extended-A emoji (🪙 U+1FA99)
		_, _ = r.writer.WriteString("\033[1;1H📊\033[6n\033[2;1H⚔️\033[6n\033[3;1H🪙\033[6n\033[2J\033[H")
	}
	_ = r.writer.Flush()
	r.cursorHidden = true
	r.mu.Unlock()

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

// beginCPRProbeWindow opens a brief window during which incoming ANSI CPR (\x1b[row;colR)
// responses from the terminal update the detected emoji width profile.
func beginCPRProbeWindow() {
	emojiWidthMu.Lock()
	cprPartial = ""
	cprWindowEnd = time.Now().Add(3 * time.Second)
	emojiWidthMu.Unlock()
}

// shouldProbeTerminalEmojiWidths returns true if the terminal should be queried via ANSI DSR 6 (\033[6n)
// to measure actual emoji glyph advance widths (crucial over SSH where TERM_PROGRAM is not forwarded).
func shouldProbeTerminalEmojiWidths() bool {
	if os.Getenv("SNEED_EMOJI_WIDTH") != "" {
		return false
	}
	if os.Getenv("TERM_PROGRAM") == "Apple_Terminal" {
		return false
	}
	termEnv := os.Getenv("TERM")
	if termEnv == "st" || strings.HasPrefix(termEnv, "st-") {
		return false
	}
	std, _, _ := detectEmojiProfileForOS(runtime.GOOS)
	return std != 1
}

// ConsumeCPRResponses filters out ANSI Cursor Position Report sequences (\x1b[<row>;<col>R)
// emitted in response to the TUI startup emoji-width probe, updating the active emoji profile
// when rows 1 (📊), 2 (⚔️), or 3 (🪙) report their column advance.
// Returns the remaining user input string and true if any emoji width changed.
func ConsumeCPRResponses(raw string) (string, bool) {
	emojiWidthMu.Lock()
	defer emojiWidthMu.Unlock()

	inWindow := !cprWindowEnd.IsZero() && time.Now().Before(cprWindowEnd)
	if cprPartial != "" {
		if inWindow {
			raw = cprPartial + raw
		}
		cprPartial = ""
	}

	if !strings.Contains(raw, "\x1b[") {
		return raw, false
	}

	var out strings.Builder
	updated := false
	i := 0
	for i < len(raw) {
		idx := strings.Index(raw[i:], "\x1b[")
		if idx < 0 {
			out.WriteString(raw[i:])
			break
		}
		idx += i
		if idx > i {
			out.WriteString(raw[i:idx])
		}

		j := idx + 2
		hasSemi := false
		for j < len(raw) && ((raw[j] >= '0' && raw[j] <= '9') || raw[j] == ';') {
			if raw[j] == ';' {
				hasSemi = true
			}
			j++
		}

		if j == len(raw) && inWindow && (j-(idx+2) <= 8) {
			cprPartial = raw[idx:]
			break
		}

		if j < len(raw) && raw[j] == 'R' && hasSemi {
			body := raw[idx+2 : j]
			parts := strings.Split(body, ";")
			if len(parts) == 2 {
				row, errR := strconv.Atoi(parts[0])
				col, errC := strconv.Atoi(parts[1])
				if errR == nil && errC == nil && row >= 1 && row <= 3 && col >= 2 && col <= 3 {
					w := col - 1
					if !hasProbedWidths {
						probedStandard = currentEmojiWidth
						probedVS16 = currentVS16Width
						probedExtA = currentExtAWidth
						hasProbedWidths = true
					}
					switch row {
					case 1:
						probedStandard = w
						if currentEmojiWidth != w {
							currentEmojiWidth = w
							updated = true
						}
					case 2:
						probedVS16 = w
						if currentVS16Width != w {
							currentVS16Width = w
							updated = true
						}
					case 3:
						probedExtA = w
						if currentExtAWidth != w {
							currentExtAWidth = w
							updated = true
						}
					}
					i = j + 1
					continue
				}
			}
		}

		out.WriteString("\x1b[")
		i = idx + 2
	}

	return out.String(), updated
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

	// Position cursor at prompt line end only when cursor is visible
	if !r.cursorHidden && lastLineIdx > 0 {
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

// FormatCompactNumber converts an integer into a clean, human-readable shortened representation
// (e.g. 100000 -> "100k", 2500000 -> "2.5M", 10049000 -> "10M") to conserve terminal space in limited widths.
func FormatCompactNumber(n int64) string {
	sign := ""
	if n < 0 {
		sign = "-"
	}
	absN := n
	if absN < 0 {
		absN = -absN
	}

	if absN < 1000 {
		return fmt.Sprintf("%s%d", sign, absN)
	}

	if absN >= 1_000_000_000 {
		v := float64(absN) / 1_000_000_000.0
		if v >= 100 || math.Abs(v-math.Round(v)) < 0.05 {
			return fmt.Sprintf("%s%dB", sign, int64(math.Round(v)))
		}
		return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%s%.1f", sign, v), "0"), ".") + "B"
	}

	if absN >= 1_000_000 {
		v := float64(absN) / 1_000_000.0
		if math.Round(v) >= 1000 {
			return fmt.Sprintf("%s1B", sign)
		}
		if v >= 100 || math.Abs(v-math.Round(v)) < 0.05 {
			return fmt.Sprintf("%s%dM", sign, int64(math.Round(v)))
		}
		return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%s%.1f", sign, v), "0"), ".") + "M"
	}

	// Thousands: 1,000 <= absN < 1,000,000
	v := float64(absN) / 1000.0
	if math.Round(v) >= 1000 {
		return fmt.Sprintf("%s1M", sign)
	}
	if v >= 100 || math.Abs(v-math.Round(v)) < 0.05 {
		return fmt.Sprintf("%s%dk", sign, int64(math.Round(v)))
	}
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%s%.1f", sign, v), "0"), ".") + "k"
}

// FormatCompactNumberFloat formats a floating point value (such as XP) using compact notation.
func FormatCompactNumberFloat(n float64) string {
	return FormatCompactNumber(int64(math.Round(n)))
}
