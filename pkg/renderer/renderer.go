// Package renderer provides double-buffered, differential terminal screen rendering,
// raw mode lifecycle management, ANSI escape sequence optimizations, and cross-platform resize handling.
package renderer

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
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
	mu            sync.Mutex
	previousLines []string
	cursorHidden  bool
	writer        *bufio.Writer
	width         int
	height        int
	lastWidth     int
	lastHeight    int
	sizeProvider  func() (int, int, error)
}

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

// VisibleLen calculates the true visual column width of a string in terminal cells,
// correctly handling both ANSI escape codes and double-width CJK characters.
func VisibleLen(s string) int {
	clean := ansiPattern.ReplaceAllString(s, "")
	return runewidth.StringWidth(clean)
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
func (tr *TerminalRenderer) HideCursor() {
	tr.mu.Lock()
	defer tr.mu.Unlock()

	tr.cursorHidden = true
	_, _ = tr.writer.WriteString("\033[?25l")
	_ = tr.writer.Flush()
}

// ShowCursor enables the terminal cursor immediately (thread-safe)
func (tr *TerminalRenderer) ShowCursor() {
	tr.mu.Lock()
	defer tr.mu.Unlock()

	tr.cursorHidden = false
	_, _ = tr.writer.WriteString("\033[?25h")
	_ = tr.writer.Flush()
}

// EnableAltScreen switches to the alternate terminal buffer (thread-safe)
func (tr *TerminalRenderer) EnableAltScreen() {
	tr.mu.Lock()
	defer tr.mu.Unlock()

	_, _ = tr.writer.WriteString("\033[?1049h")
	_ = tr.writer.Flush()
}

// DisableAltScreen exits the alternate terminal buffer (thread-safe)
func (tr *TerminalRenderer) DisableAltScreen() {
	tr.mu.Lock()
	defer tr.mu.Unlock()

	_, _ = tr.writer.WriteString("\033[?1049l")
	_ = tr.writer.Flush()
}

// SnapCursor saves the cursor position (thread-safe)
func (tr *TerminalRenderer) SnapCursor() {
	tr.mu.Lock()
	defer tr.mu.Unlock()

	_, _ = tr.writer.WriteString("\0337")
	_ = tr.writer.Flush()
}

// EnterTUIMode enters the alternate screen, hides the cursor, switches stdin to raw mode (if terminal),
// and provides a cleanup callback to safely restore the primary terminal screen and input mode.
func (tr *TerminalRenderer) EnterTUIMode() func() {
	tr.mu.Lock()
	// Save prompt location on primary screen before flipping buffers
	_, _ = tr.writer.WriteString("\0337\033[?1049h\033[?25l")
	_ = tr.writer.Flush()
	tr.cursorHidden = true
	tr.mu.Unlock()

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

		tr.mu.Lock()
		defer tr.mu.Unlock()

		// 1. Exit alternate screen buffer
		_, _ = tr.writer.WriteString("\033[?1049l")
		// 2. Restore saved cursor position back to original shell prompt line
		_, _ = tr.writer.WriteString("\0338")
		// 3. Ensure cursor is visible
		_, _ = tr.writer.WriteString("\033[?25h")
		// 4. Reset graphics formatting
		_, _ = tr.writer.WriteString("\033[0m")
		_ = tr.writer.Flush()
		tr.cursorHidden = false
	}
}

// ClearScreen performs a complete buffer reset and differential cache flush (thread-safe)
func (tr *TerminalRenderer) ClearScreen() {
	tr.mu.Lock()
	defer tr.mu.Unlock()

	_, _ = tr.writer.WriteString("\033[2J\033[H")
	_ = tr.writer.Flush()
	tr.previousLines = nil
}

// RenderFrame takes a formatted string input and displays it cleanly to the terminal
func (tr *TerminalRenderer) RenderFrame(frameContent string) {
	tr.mu.Lock()
	defer tr.mu.Unlock()

	// 1. Refresh dimensions dynamically using internal lock-free helper!
	w, h := tr.updateSizeLocked()

	// 2. RESIZE GUARD: If dimensions changed, issue a full screen wipe (\033[2J)
	if tr.lastHeight != h || tr.lastWidth != w {
		_, _ = tr.writer.WriteString("\033[2J\033[H")
		tr.previousLines = nil // Reset cache to force clean redraw
		tr.lastHeight = h
		tr.lastWidth = w
	}

	currentLines := strings.Split(frameContent, "\n")

	// SAFETY GUARD: Hard-truncate frame height to tr.height
	if tr.height > 0 && len(currentLines) > tr.height {
		currentLines = currentLines[:tr.height]
	}

	maxLines := max(len(currentLines), len(tr.previousLines))
	lastLineIdx := len(currentLines)

	for i := range maxLines {
		var currentLine, prevLine string
		if i < len(currentLines) {
			currentLine = currentLines[i]
		}
		if i < len(tr.previousLines) {
			prevLine = tr.previousLines[i]
		}

		lineNum := i + 1

		// Force redraw only if line content changed
		if currentLine != prevLine {
			_, _ = fmt.Fprintf(tr.writer, "\033[%d;1H", lineNum)

			if i < len(currentLines) {
				_, _ = tr.writer.WriteString(currentLine)
				_, _ = tr.writer.WriteString("\033[K") // Clear line remainder
			} else {
				_, _ = tr.writer.WriteString("\033[2K") // Clear whole row
			}
		}
	}

	// Wipe leftover lines below active frame height
	for row := len(currentLines) + 1; row <= len(tr.previousLines); row++ {
		_, _ = fmt.Fprintf(tr.writer, "\033[%d;1H\033[2K", row)
	}

	// Position cursor at prompt line end
	if lastLineIdx > 0 {
		lastLineStr := currentLines[lastLineIdx-1]
		cursorCol := VisibleLen(lastLineStr) + 1
		_, _ = fmt.Fprintf(tr.writer, "\033[%d;%dH", lastLineIdx, cursorCol)
	}

	// Cursor visibility toggle
	if tr.cursorHidden {
		_, _ = tr.writer.WriteString("\033[?25l")
	} else {
		_, _ = tr.writer.WriteString("\033[?25h")
	}

	_ = tr.writer.Flush()
	tr.previousLines = currentLines
}
