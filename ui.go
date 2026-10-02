package main

import (
	"context"
	"os"
	"strings"
	"time"

	"sneeder/pkg/game"
)

// =====================================================================
// INPUT WORKER
// =====================================================================

// startInputWorker pumps stdin characters/lines into InputChan for the duration of sessionCtx
func (nf *Sneed) startInputWorker(ctx context.Context) {
	nf.InputChan = make(chan string, 10)

	go func() {
		buf := make([]byte, 16)
		for {
			select {
			case <-ctx.Done():
				return
			default:
				n, err := os.Stdin.Read(buf)
				if err != nil {
					nf.Logger.Error("Reading input error", "error", err)
					return
				}

				if n > 0 {
					// Convert read bytes to string and push to InputChan
					text := string(buf[:n])
					select {
					case nf.InputChan <- text:
					case <-ctx.Done():
						return
					}
				}
			}
		}
	}()
}

// =====================================================================
// MENU HANDLER
// =====================================================================

// MenuHandler defines the contract for frame rendering and input handling.
// Return true to exit/close the menu, or false to keep running the menu loop.
type MenuHandler func(termWidth, termHeight int, input string) (shouldExit bool)

// runMenuLoop encapsulates rendering, resize-triggered redrawing, input handling, and optional ticker updates.
func (nf *Sneed) runMenuLoop(handler MenuHandler, tickInterval time.Duration) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	resizeChan := make(chan struct{}, 1)

	// Watch for screen geometry changes in the background for this menu's lifetime
	go nf.Renderer.WatchResize(ctx, func(w, h int) {
		select {
		case resizeChan <- struct{}{}:
		default: // Non-blocking: skip if a redraw trigger is already queued
		}
	})

	var tickChan <-chan time.Time
	if tickInterval > 0 {
		ticker := time.NewTicker(tickInterval)
		defer ticker.Stop()
		tickChan = ticker.C
	}

	for {
		// 1. Get real-time terminal dimensions
		w, h := nf.Renderer.UpdateSize()

		// 2. Render pass with empty input (handles initial boot + resize + tick redraws)
		if exit := handler(w, h, ""); exit {
			return
		}

		// 3. Block until user keypress, screen resize, OR tick timeout occurs
		select {
		case <-resizeChan:
			continue

		case <-tickChan:
			// Tick interval reached! Re-evaluate handler to drain new logs & redraw.
			continue

		case rawInput := <-nf.InputChan:
			w, h = nf.Renderer.Bounds()
			if exit := handler(w, h, rawInput); exit {
				return
			}
		}
	}
}

// =====================================================================
// MENU HELPERS
// =====================================================================

// processInputString cleans raw input and checks for quit commands
func (nf *Sneed) processInputString(raw string) (cleaned string, isQuit bool) {
	cleaned = strings.TrimSpace(raw)
	if strings.EqualFold(cleaned, "q") {
		return "", true
	}
	return cleaned, false
}

// =====================================================================
// CHARACTER SELECT
// =====================================================================

// renderCharacterSelectionMenu displays slots 1-3 and handles routing of selection, creation and deleting characters
func (nf *Sneed) renderCharacterSelectionMenu() (quitWholeGame bool) {
	var statusMsg string

	nf.runMenuLoop(func(termWidth, termHeight int, rawInput string) bool {
		// Scan slots using our save manager (or cached if preferred

		frame := nf.Theme.FormatCharacterSelectionMenu(Version, termWidth, statusMsg)
		nf.Renderer.RenderFrame(frame)
		statusMsg = ""

		if rawInput == "" {
			return false
		}

		choice, quit := nf.processInputString(rawInput)
		if quit {
			quitWholeGame = true
			return true
		}
		if choice == "p" {
			nf.gameManagerStart()
			nf.renderGameHome()
			return false
		}
		return false
	}, 0)
	return quitWholeGame
}

// =====================================================================
// GAME HOME
// =====================================================================

func (nf *Sneed) renderGameHome() {
	var statusMsg string
	nf.runMenuLoop(func(termWidth, termHeight int, rawInput string) bool {
		frame := nf.Theme.FormatGameHomeMenu(Version, termWidth, statusMsg)
		nf.Renderer.RenderFrame(frame)
		statusMsg = ""

		if rawInput == "" {
			return false
		}

		choice, quit := nf.processInputString(rawInput)
		if quit {
			return true
		}
		if strings.EqualFold(choice, "s") {
			nf.renderLogViewer()
			return false
		}
		return false
	}, 0)
}

// =====================================================================
// GAME START
// =====================================================================

func (nf *Sneed) gameManagerStart() {
	// Stop existing background processes if any were running
	nf.stopGame()

	// Create persistent context for game session routines
	nf.gameCtx, nf.gameCancel = context.WithCancel(context.Background())

	nf.Manager = game.NewManager(nf.Player, nf.Cache, nf.Save, 1)

	// Start background routines bound to gameCtx
	nf.Manager.StartAutoCombat(nf.gameCtx, "goblin_scout")
	nf.Manager.StartPassiveRegen(nf.gameCtx, 10*time.Second, 0.02)
	nf.Manager.StartAutoSave(nf.gameCtx, 5*time.Second)
}

// =====================================================================
// GAME LOG VIEWER
// =====================================================================

func (nf *Sneed) renderLogViewer() {
	var logs []string

	// Height taken up by static UI elements in FormatLogViewerMenu:
	// - Logo block (~5 lines depending on ascii art)
	// - Version header (2 lines)
	// - Top/Bottom Delimiters & Menu options (4 lines)
	// - Input prompt at the bottom (1 line)
	// - Safe margins/padding (~2 lines)
	const staticUIHeight = 14

	nf.runMenuLoop(func(termWidth, termHeight int, rawInput string) bool {
		// 1. Calculate how many log lines fit in the remaining terminal space
		maxLogs := termHeight - staticUIHeight
		maxLogs = max(3, maxLogs)

		// 2. Non-blockingly drain pending combat logs
		drained := false
		for {
			select {
			case evt := <-nf.Manager.LogChan:
				msg := game.FormatLogEvent(evt)
				if msg != "" {
					logs = append(logs, msg)
					drained = true
				}
			default:
				goto Drained
			}
		}
	Drained:

		// Trim old logs so the slice never exceeds the current screen capacity
		if drained && len(logs) > maxLogs {
			logs = logs[len(logs)-maxLogs:]
		}

		// 3. Render frame with maxLogs passed down for consistent padding
		frame := nf.Theme.FormatLogViewerMenu(Version, termWidth, logs, maxLogs)
		nf.Renderer.RenderFrame(frame)

		if rawInput == "" {
			return false
		}

		choice, quit := nf.processInputString(rawInput)
		if quit || choice == "b" {
			return true
		}

		return false
	}, 100*time.Millisecond)
}
