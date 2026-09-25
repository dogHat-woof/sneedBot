package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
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

// runMenuLoop encapsulates rendering, resize-triggered redrawing, and input handling for static menus.
func (nf *Sneed) runMenuLoop(handler MenuHandler) {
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

	for {
		// 1. Get real-time terminal dimensions
		w, h := nf.Renderer.UpdateSize()

		// 2. Render pass with empty input (handles initial boot + resize-triggered redraws)
		if exit := handler(w, h, ""); exit {
			return
		}

		// 3. Block until either a user keypress OR a screen resize occurs
		select {
		case <-resizeChan:
			// Terminal resized! Loop restarts, handler re-evaluates itemsPerPage/layout with new dimensions.
			continue

		case rawInput := <-nf.InputChan:
			// User pressed a key! Process action through handler.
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
			nf.renderGameHome()
			return false
		}
		return false
	})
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
	})
}

// =====================================================================
// GAME LOG VIEWER
// =====================================================================

func (nf *Sneed) renderLogViewer() {
	nf.Renderer.ClearScreen()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	mgr := game.NewManager(nf.Player, nf.Cache)

	mgr.StartAutoCombat(ctx, "goblin_scout")
	mgr.StartPassiveRegen(ctx, 10*time.Second, 0.02) // Regens 2% HP every second

	fmt.Println("Game Running... Press Ctrl+C to stop.")
	// start log viewer
	mgr.StartLogViewer(ctx)

	<-ctx.Done()
	fmt.Println("\nShutdown signal received. Waiting for background routines to exit...")

	mgr.Wait()
}
