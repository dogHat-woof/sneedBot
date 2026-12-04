// ui.go implements the interactive terminal user interface state machine,
// raw mode input worker, menu routing loops, and modal views.

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"sneeder/pkg/enemy"
	"sneeder/pkg/game"
	"sneeder/pkg/pet"
	"sneeder/pkg/player"
	"sneeder/pkg/renderer"
	"sneeder/pkg/save"
	"sneeder/pkg/sorcery"
	"sneeder/pkg/ui"
	"sneeder/pkg/zone"
)

// =====================================================================
// INPUT WORKER
// =====================================================================

// startInputWorker pumps stdin characters/lines into InputChan for the duration of sessionCtx
func (nf *Sneed) startInputWorker(ctx context.Context) {
	nf.InputChan = make(chan string, 10)

	go func() {
		buf := make([]byte, 64)
		for {
			select {
			case <-ctx.Done():
				return
			default:
				n, err := os.Stdin.Read(buf)
				if err != nil {
					return
				}

				if n > 0 {
					// Handle Ctrl+C (0x03) in raw mode
					if buf[0] == 3 {
						nf.stopGame()
						os.Exit(0)
					}
					// Filter any ANSI CPR emoji-width probe replies from the terminal
					text, widthUpdated := renderer.ConsumeCPRResponses(string(buf[:n]))
					if widthUpdated && nf.Renderer != nil {
						nf.Renderer.ClearScreen()
						if text == "" {
							select {
							case nf.InputChan <- "":
							case <-ctx.Done():
								return
							}
							continue
						}
					}
					if text == "" {
						continue
					}
					// Push user input to InputChan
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
// STATUS BANNER
// =====================================================================

const defaultStatusDuration = 3 * time.Second

// statusBanner manages status notifications with an automatic expiration time.
type statusBanner struct {
	text      string
	expiresAt time.Time
}

// Set sets the status message with the default display duration (3 seconds).
func (s *statusBanner) Set(msg string) {
	s.SetWithDuration(msg, defaultStatusDuration)
}

// SetWithDuration sets the status message with a custom display duration.
// If duration <= 0, the message persists until explicitly Cleared or replaced.
func (s *statusBanner) SetWithDuration(msg string, d time.Duration) {
	s.text = msg
	if d > 0 {
		s.expiresAt = time.Now().Add(d)
	} else {
		s.expiresAt = time.Time{}
	}
}

// Clear removes the current status message and resets expiration.
func (s *statusBanner) Clear() {
	s.text = ""
	s.expiresAt = time.Time{}
}

// Get returns the current status message if it has not expired, or empty string if expired.
func (s *statusBanner) Get() string {
	if s.text == "" {
		return ""
	}
	if !s.expiresAt.IsZero() && time.Now().After(s.expiresAt) {
		s.text = ""
		s.expiresAt = time.Time{}
		return ""
	}
	return s.text
}

// =====================================================================
// MENU HANDLER
// =====================================================================

// MenuHandler defines the contract for frame rendering and input handling.
// Return true to exit/close the menu, or false to keep running the menu loop.
type MenuHandler func(termWidth, termHeight int, input string) (shouldExit bool)

func (nf *Sneed) syncLiveCombatStatus() {
	if nf.Theme == nil {
		return
	}
	if nf.Manager != nil {
		if ae := nf.Manager.ActiveEnemy(); ae != nil {
			s := ae.Snapshot()
			nf.Theme.ActiveEnemy = &s
		} else {
			nf.Theme.ActiveEnemy = nil
		}

		var filters player.LogFilterConfig
		if nf.Player != nil {
			filters = nf.Player.LogFilters()
		}

		var latestLog string
		logs := nf.Manager.RecentLogs(50)
		for i := len(logs) - 1; i >= 0; i-- {
			if game.AllowsLog(logs[i], filters) {
				msg := nf.Theme.FormatLogEvent(logs[i])
				if msg != "" {
					latestLog = msg
					break
				}
			}
		}
		nf.Theme.RecentLog = latestLog
	}
}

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

		// Keep live combat stats in sync for submenu headers
		nf.syncLiveCombatStatus()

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
			if nf.pendingQuit && time.Since(nf.pendingQuitTime) > 6*time.Second {
				nf.pendingQuit = false
				nf.clearInputBuffer()
			}
			continue

		case rawInput := <-nf.InputChan:
			w, h = nf.Renderer.Bounds()
			nf.syncLiveCombatStatus()
			if exit := handler(w, h, rawInput); exit {
				return
			}
		}
	}
}

// =====================================================================
// MENU HELPERS
// =====================================================================

// processInputString cleans raw input and checks for quit commands.
// Quitting requires a two-stroke command "qa", typing "quit", or sequential 'q' then 'a'.
func (nf *Sneed) processInputString(raw string) (cleaned string, isQuit bool) {
	cleaned = strings.TrimSpace(raw)
	lower := strings.ToLower(cleaned)

	// Direct two-stroke or word quit
	if lower == "qa" || lower == ":qa" || lower == "quit" {
		nf.pendingQuit = false
		nf.clearInputBuffer()
		return "", true
	}

	// Backspace or Escape cancels pending quit and clears buffer
	if raw == "\x7f" || raw == "\b" || raw == "\x1b" {
		if nf.pendingQuit {
			nf.pendingQuit = false
			nf.clearInputBuffer()
			return "", false
		}
	}

	// Check if this fulfills a pending 'q' -> 'a' sequence within 6 seconds
	if nf.pendingQuit && time.Since(nf.pendingQuitTime) <= 6*time.Second {
		if lower == "a" {
			nf.pendingQuit = false
			nf.clearInputBuffer()
			return "", true
		}
	}

	// First stroke 'q' primes the two-stroke quit
	if lower == "q" {
		nf.pendingQuit = true
		nf.pendingQuitTime = time.Now()
		nf.setInputBuffer("q")
		return "q", false
	}

	// Any other key clears pending quit and buffer
	nf.pendingQuit = false
	nf.clearInputBuffer()
	return cleaned, false
}

// =====================================================================
// CHARACTER SELECT
// =====================================================================

type menuState int

const (
	stateSelect menuState = iota
	stateCreate
	stateDeletePromptSlot
	stateDeleteConfirm
	stateSetSaveDir
	stateTestHeroPromptSlot
)

// renderCharacterSelectionMenu displays save slots and handles routing of selection, creation, deleting, and directory configuration
func (nf *Sneed) renderCharacterSelectionMenu() (quitWholeGame bool) {
	if nf.Theme != nil {
		nf.Theme.ColorWaveDisabled = false
	}
	var (
		status          statusBanner
		currentState    = stateSelect
		selectedSlotIdx = 0
		pendingSlot     int
		nameInputBuffer string
	)

	nf.runMenuLoop(func(termWidth, termHeight int, rawInput string) bool {
		slots := nf.Save.ScanSaveSlots()
		if len(slots) == 0 {
			selectedSlotIdx = 0
		} else {
			selectedSlotIdx = max(0, min(len(slots)-1, selectedSlotIdx))
		}

		statusMsg := status.Get()
		isCreating := currentState == stateCreate
		isSettingDir := currentState == stateSetSaveDir
		if isCreating || isSettingDir {
			nf.Renderer.ShowCursor()
		} else {
			nf.Renderer.HideCursor()
		}
		if nf.Save != nil {
			nf.Theme.SaveDir = nf.Save.SaveDir
		}
		frame := nf.Theme.FormatCharacterSelectionMenu(slots, Version, termWidth, statusMsg, selectedSlotIdx, termHeight, isCreating || isSettingDir, isSettingDir)
		nf.Renderer.RenderFrame(frame)

		if rawInput == "" {
			return false
		}

		choice, quit := nf.processInputString(rawInput)
		if quit && currentState != stateCreate && currentState != stateSetSaveDir {
			quitWholeGame = true
			return true
		}

		activateSlot := func(idInput int) bool {
			if idInput < 1 || idInput > len(slots) {
				status.Set(nf.Theme.Error.Sprintf("Invalid selection. Use [↑/↓] select, [Enter] or 1-%d to play, [T]est Hero, [D]elete, [O] Directory, [C]ycle theme, or [qa] Quit.", len(slots)))
				return false
			}
			selectedSlotIdx = idInput - 1
			targetSlot := slots[idInput-1]
			if targetSlot.IsLocked {
				status.Set(nf.Theme.Error.Sprintf("Slot %d is currently active in another instance (PID %d)! Cannot load.", idInput, targetSlot.LockPID))
				return false
			}

			if targetSlot.Exists {
				if targetSlot.IsCorrupt {
					status.Set(nf.Theme.Error.Sprintf("Slot %d is corrupt or tampered with! Use [D] to delete and reset it.", idInput))
					return false
				}

				// 1. Acquire exclusive lock on this slot
				lock, err := nf.Save.LockSlot(idInput)
				if err != nil {
					if lockErr, ok := errors.AsType[*save.LockError](err); ok {
						status.Set(nf.Theme.Error.Sprintf("Slot %d is currently active in another instance (PID %d)! Cannot load.", idInput, lockErr.PID))
					} else {
						status.Set(nf.Theme.Error.Sprintf("Failed to lock slot %d: %v", idInput, err))
					}
					return false
				}
				nf.activeSlotLock = lock

				// LOAD EXISTING CHARACTER
				loadedPlayer, err := nf.Save.LoadFromFile(idInput)
				if err != nil {
					_ = lock.Close()
					nf.activeSlotLock = nil
					status.Set(nf.Theme.Error.Sprintf("Failed to load character: %v", err))
					return false
				}

				if nf.Cache != nil {
					if nf.Cache.Pets != nil {
						loadedPlayer.SetPetCache(nf.Cache.Pets)
					}
					if nf.Cache.Sorceries != nil {
						loadedPlayer.SetSorceryCache(nf.Cache.Sorceries)
					}
				}
				if loadedPlayer.GetTheme() != "" {
					nf.setTheme(loadedPlayer.GetTheme())
					nf.Theme.ColorWaveDisabled = !loadedPlayer.IsColorWaveEnabled()
				}
				if loadedPlayer.GetEmojiWidth() > 0 {
					renderer.SetEmojiWidth(loadedPlayer.GetEmojiWidth())
				} else if emojiWidthFlag != nil && *emojiWidthFlag > 0 {
					renderer.SetEmojiWidth(*emojiWidthFlag)
				} else {
					renderer.SetEmojiWidth(renderer.DetectDefaultEmojiWidth())
				}
				nf.Player = loadedPlayer
				nf.gameManagerStart(idInput)
				nf.runGameSession()
				status.Clear()
				return false // Keep menu loop available after exiting game session
			}

			// START CHARACTER CREATION FOR THIS SLOT
			locked, pid := nf.Save.IsSlotLocked(idInput)
			if locked {
				status.Set(nf.Theme.Error.Sprintf("Slot %d is currently in use by another instance (PID %d)!", idInput, pid))
				return false
			}

			pendingSlot = idInput
			currentState = stateCreate
			nameInputBuffer = ""
			status.SetWithDuration(nf.Theme.Hint.Sprintf("Creating character in Slot %d. Enter name (or 'c' to cancel):", idInput), 0)
			return false
		}

		switch currentState {

		// MODE 0: Main Slot Selection
		case stateSelect:
			if choice == "q" {
				status.SetWithDuration(nf.Theme.Hint.Sprint("Press 'a' to confirm quit (qa), or any other key to cancel."), 6*time.Second)
				return false
			}

			// Arrow focus navigation (matching Upgrades / Zones menus)
			if rawInput == "\x1b[A" || rawInput == "\x1bOA" || strings.EqualFold(rawInput, "k") {
				selectedSlotIdx = max(0, selectedSlotIdx-1)
				status.Clear()
				return false
			}
			if rawInput == "\x1b[B" || rawInput == "\x1bOB" || strings.EqualFold(rawInput, "j") {
				if len(slots) > 0 {
					selectedSlotIdx = min(len(slots)-1, selectedSlotIdx+1)
				}
				status.Clear()
				return false
			}
			if rawInput == "\r" || rawInput == "\n" || rawInput == "\r\n" {
				if len(slots) > 0 {
					return activateSlot(selectedSlotIdx + 1)
				}
				return false
			}

			if strings.EqualFold(choice, "t") {
				currentState = stateTestHeroPromptSlot
				status.SetWithDuration(nf.Theme.Hint.Sprintf("Generate Maxed Test Hero in which slot? (1-%d, Enter for Slot %d, or 'c' to cancel):", len(slots), selectedSlotIdx+1), 0)
				return false
			}

			if strings.EqualFold(choice, "d") {
				currentState = stateDeletePromptSlot
				status.SetWithDuration(nf.Theme.Hint.Sprintf("Which save slot do you want to delete? (1-%d, Enter for Slot %d, or 'c' to cancel):", len(slots), selectedSlotIdx+1), 0)
				return false
			}

			if strings.EqualFold(choice, "o") {
				currentState = stateSetSaveDir
				nameInputBuffer = ""
				nf.clearInputBuffer()
				status.SetWithDuration(nf.Theme.Hint.Sprintf("Current save directory: %s | Enter new path (or 'c' to cancel):", nf.Save.SaveDir), 0)
				return false
			}

			if strings.EqualFold(choice, "c") || choice == "\t" {
				next := ui.NextTheme(nf.Theme.Name)
				nf.setTheme(next)
				nf.Theme.InputBuffer = nf.inputBuffer
				status.Set(nf.Theme.Success.Sprintf("Theme switched to %s!", ui.ThemeDisplayName(next)))
				return false
			}

			idInput, err := strconv.Atoi(choice)
			if choice == "0" && len(slots) >= 10 {
				idInput = 10
				err = nil
			}
			if err != nil || idInput < 1 || idInput > len(slots) {
				status.Set(nf.Theme.Error.Sprintf("Invalid selection. Use [↑/↓] select, [Enter] or 1-%d to play, [T]est Hero, [D]elete, [O] Directory, [C]ycle theme, or [qa] Quit.", len(slots)))
				return false
			}

			return activateSlot(idInput)

		// MODE 1: Character Creation (Name Prompt)
		case stateCreate:
			// Cancel conditions: Escape key or 'c' when buffer is empty
			if rawInput == "\x1b" || (len(nameInputBuffer) == 0 && strings.EqualFold(strings.TrimSpace(rawInput), "c")) {
				currentState = stateSelect
				pendingSlot = 0
				nameInputBuffer = ""
				nf.clearInputBuffer()
				status.Set(nf.Theme.Hint.Sprint("Character creation cancelled."))
				return false
			}

			// Backspace support (\x7f or \b)
			if strings.Contains(rawInput, "\x7f") || strings.Contains(rawInput, "\b") {
				if len(nameInputBuffer) > 0 {
					runes := []rune(nameInputBuffer)
					nameInputBuffer = string(runes[:len(runes)-1])
				}
				nf.setInputBuffer(nameInputBuffer)
				status.SetWithDuration(nf.Theme.Hint.Sprintf("Creating character in Slot %d. Enter name: %s", pendingSlot, nameInputBuffer), 0)
				return false
			}

			isEnter := strings.Contains(rawInput, "\r") || strings.Contains(rawInput, "\n")
			if !isEnter {
				// Append printable characters to the typing buffer
				nameInputBuffer += strings.Map(func(r rune) rune {
					if r >= 32 && r != 127 {
						return r
					}
					return -1
				}, rawInput)
				nf.setInputBuffer(nameInputBuffer)
				status.SetWithDuration(nf.Theme.Hint.Sprintf("Creating character in Slot %d. Enter name: %s", pendingSlot, nameInputBuffer), 0)
				return false
			}

			// Enter pressed: append any trailing printable text before newline
			trimmed := strings.TrimRight(rawInput, "\r\n")
			nameInputBuffer += strings.Map(func(r rune) rune {
				if r >= 32 && r != 127 {
					return r
				}
				return -1
			}, trimmed)

			name := strings.TrimSpace(nameInputBuffer)
			if strings.EqualFold(name, "c") {
				currentState = stateSelect
				pendingSlot = 0
				nameInputBuffer = ""
				nf.clearInputBuffer()
				status.Set(nf.Theme.Hint.Sprint("Character creation cancelled."))
				return false
			}

			if name == "" {
				status.SetWithDuration(nf.Theme.Error.Sprint("Name cannot be blank! Enter name (or 'c' to cancel):"), 0)
				return false
			}

			// 1. Acquire lock on pendingSlot
			lock, err := nf.Save.LockSlot(pendingSlot)
			if err != nil {
				if lockErr, ok := errors.AsType[*save.LockError](err); ok {
					status.Set(nf.Theme.Error.Sprintf("Slot %d was claimed by another instance (PID %d)!", pendingSlot, lockErr.PID))
				} else {
					status.Set(nf.Theme.Error.Sprintf("Failed to lock slot %d: %v", pendingSlot, err))
				}
				currentState = stateSelect
				pendingSlot = 0
				nameInputBuffer = ""
				nf.clearInputBuffer()
				return false
			}
			nf.activeSlotLock = lock

			// 2. Create player in-memory
			nf.createPlayer(name)
			nf.Player.SetTheme(nf.Theme.Name)

			// 3. Perform initial save to the chosen pendingSlot
			if err := nf.Save.SaveAtomic(pendingSlot, nf.Player); err != nil {
				_ = lock.Close()
				nf.activeSlotLock = nil
				status.Set(nf.Theme.Error.Sprintf("Failed to create save file: %v", err))
				return false
			}

			// 4. Start game routines with target pendingSlot
			nf.gameManagerStart(pendingSlot)

			// Reset state
			currentState = stateSelect
			pendingSlot = 0
			nameInputBuffer = ""
			nf.clearInputBuffer()

			// 5. Launch Game Session directly into Log Viewer
			nf.runGameSession()
			status.Clear()
			return false

		// MODE 2: Delete - Select Target Slot
		case stateDeletePromptSlot:
			if strings.EqualFold(choice, "c") || choice == "\x1b" {
				currentState = stateSelect
				status.Set(nf.Theme.Hint.Sprint("Deletion cancelled."))
				return false
			}

			var idInput int
			var err error
			if rawInput == "\r" || rawInput == "\n" || rawInput == "\r\n" {
				idInput = selectedSlotIdx + 1
			} else {
				idInput, err = strconv.Atoi(choice)
				if choice == "0" && len(slots) >= 10 {
					idInput = 10
					err = nil
				}
			}
			if err != nil || idInput < 1 || idInput > len(slots) {
				status.SetWithDuration(nf.Theme.Error.Sprintf("Invalid slot. Select 1-%d, Enter for Slot %d (or 'c' to cancel):", len(slots), selectedSlotIdx+1), 0)
				return false
			}

			targetSlot := slots[idInput-1]
			if targetSlot.IsLocked {
				status.SetWithDuration(nf.Theme.Error.Sprintf("Cannot delete Slot %d: actively in use by process PID %d!", idInput, targetSlot.LockPID), 0)
				return false
			}
			if !targetSlot.Exists {
				status.SetWithDuration(nf.Theme.Error.Sprintf("That slot is already empty! Select 1-%d (or 'c' to cancel):", len(slots)), 0)
				return false
			}

			pendingSlot = idInput
			currentState = stateDeleteConfirm
			status.SetWithDuration(nf.Theme.Error.Sprintf("⚠️️ WARNING: Permanently delete %s (Slot %d)? [y/N]:", targetSlot.Name, idInput), 0)

		// MODE 3: Delete - Confirm Action
		case stateDeleteConfirm:
			if strings.EqualFold(choice, "y") {
				lock, err := nf.Save.LockSlot(pendingSlot)
				if err != nil {
					status.Set(nf.Theme.Error.Sprintf("Cannot delete Slot %d: actively in use by another instance!", pendingSlot))
				} else {
					if err := nf.Save.DeleteSave(pendingSlot); err != nil {
						status.Set(nf.Theme.Error.Sprintf("Failed to delete save: %v", err))
					} else {
						status.Set(nf.Theme.Notify.Sprintf("Slot %d was wiped successfully.", pendingSlot))
					}
					_ = lock.Close()
				}
			} else {
				status.Set(nf.Theme.Hint.Sprint("Deletion cancelled."))
			}
			currentState = stateSelect
			pendingSlot = 0

		// MODE 4: Set Save Directory
		case stateSetSaveDir:
			// Cancel conditions: Escape key or 'c' when buffer is empty
			if rawInput == "\x1b" || (len(nameInputBuffer) == 0 && strings.EqualFold(strings.TrimSpace(rawInput), "c")) {
				currentState = stateSelect
				nameInputBuffer = ""
				nf.clearInputBuffer()
				status.Set(nf.Theme.Hint.Sprint("Save directory change cancelled."))
				return false
			}

			// Tab autocomplete support
			if rawInput == "\t" {
				completed, matches := save.AutocompleteDirPath(nameInputBuffer)
				nameInputBuffer = completed
				nf.setInputBuffer(nameInputBuffer)
				if len(matches) > 1 {
					shown := matches
					suffix := ""
					if len(shown) > 6 {
						shown = shown[:6]
						suffix = ", ..."
					}
					status.SetWithDuration(nf.Theme.Hint.Sprintf("Enter new save directory: %s  [%s%s]", nameInputBuffer, strings.Join(shown, " "), suffix), 0)
				} else {
					status.SetWithDuration(nf.Theme.Hint.Sprintf("Enter new save directory: %s", nameInputBuffer), 0)
				}
				return false
			}

			// Backspace support (\x7f or \b)
			if strings.Contains(rawInput, "\x7f") || strings.Contains(rawInput, "\b") {
				if len(nameInputBuffer) > 0 {
					runes := []rune(nameInputBuffer)
					nameInputBuffer = string(runes[:len(runes)-1])
				}
				nf.setInputBuffer(nameInputBuffer)
				status.SetWithDuration(nf.Theme.Hint.Sprintf("Enter new save directory: %s", nameInputBuffer), 0)
				return false
			}

			isEnter := strings.Contains(rawInput, "\r") || strings.Contains(rawInput, "\n")
			if !isEnter {
				nameInputBuffer += strings.Map(func(r rune) rune {
					if r >= 32 && r != 127 {
						return r
					}
					return -1
				}, rawInput)
				nf.setInputBuffer(nameInputBuffer)
				status.SetWithDuration(nf.Theme.Hint.Sprintf("Enter new save directory: %s", nameInputBuffer), 0)
				return false
			}

			trimmed := strings.TrimRight(rawInput, "\r\n")
			nameInputBuffer += strings.Map(func(r rune) rune {
				if r >= 32 && r != 127 {
					return r
				}
				return -1
			}, trimmed)

			targetDir := strings.TrimSpace(nameInputBuffer)
			if strings.EqualFold(targetDir, "c") {
				currentState = stateSelect
				nameInputBuffer = ""
				nf.clearInputBuffer()
				status.Set(nf.Theme.Hint.Sprint("Save directory change cancelled."))
				return false
			}

			if targetDir == "" {
				targetDir = save.DefaultSaveDir()
			}

			expanded := save.ExpandPath(targetDir)
			if err := save.ValidateAndPrepareSaveDir(expanded); err != nil {
				status.SetWithDuration(nf.Theme.Error.Sprintf("Invalid directory: %v", err), 0)
				nameInputBuffer = ""
				nf.clearInputBuffer()
				return false
			}

			// Switch instance lock to new directory if held
			if nf.instanceLock != nil {
				_ = nf.instanceLock.Close()
				nf.instanceLock = nil
			}

			// Re-initialize Save Manager and persist to config
			_ = save.SaveAppConfig(&save.AppConfig{SaveDir: expanded})
			nf.Save = save.NewManager(expanded)
			nf.Theme.SaveDir = expanded

			// Try re-acquiring instance lock in new directory
			if !*multiInstanceFlag {
				instLock, _ := nf.Save.LockInstance()
				nf.instanceLock = instLock
			}

			currentState = stateSelect
			selectedSlotIdx = 0
			nameInputBuffer = ""
			nf.clearInputBuffer()
			status.Set(nf.Theme.Success.Sprintf("Save directory updated to: %s", expanded))
			return false

		// MODE 5: Generate Maxed Test Hero Slot Prompt
		case stateTestHeroPromptSlot:
			if strings.EqualFold(choice, "c") || choice == "\x1b" {
				currentState = stateSelect
				status.Set(nf.Theme.Hint.Sprint("Test Hero generation cancelled."))
				return false
			}

			var idInput int
			var err error
			if rawInput == "\r" || rawInput == "\n" || rawInput == "\r\n" {
				idInput = selectedSlotIdx + 1
			} else {
				idInput, err = strconv.Atoi(choice)
				if choice == "0" && len(slots) >= 10 {
					idInput = 10
					err = nil
				}
			}
			if err != nil || idInput < 1 || idInput > len(slots) {
				status.SetWithDuration(nf.Theme.Error.Sprintf("Invalid slot. Select 1-%d, Enter for Slot %d (or 'c' to cancel):", len(slots), selectedSlotIdx+1), 0)
				return false
			}

			targetSlot := slots[idInput-1]
			if targetSlot.IsLocked {
				status.SetWithDuration(nf.Theme.Error.Sprintf("Cannot write to Slot %d: actively in use by process PID %d!", idInput, targetSlot.LockPID), 0)
				return false
			}

			testHero := player.CreateMaxedTestHero("Transcended Sneed")
			if nf.Cache != nil {
				if nf.Cache.Pets != nil {
					testHero.SetPetCache(nf.Cache.Pets)
				}
				if nf.Cache.Sorceries != nil {
					testHero.SetSorceryCache(nf.Cache.Sorceries)
				}
			}
			testHero.SetTheme(nf.Theme.Name)

			if err := nf.Save.SaveAtomic(idInput, testHero); err != nil {
				status.Set(nf.Theme.Error.Sprintf("Failed to generate test hero: %v", err))
			} else {
				selectedSlotIdx = idInput - 1
				status.SetWithDuration(nf.Theme.Success.Sprintf("✨ Maxed Test Hero 'Transcended Sneed' created in Slot %d! Press [Enter] to play.", idInput), 6*time.Second)
			}
			currentState = stateSelect
			return false
		}

		return false
	}, 150*time.Millisecond)

	return quitWholeGame
}

// =====================================================================
// GAME SESSION & UNIVERSAL FLAT NAVIGATION
// =====================================================================

type gameView int

const (
	viewLogs gameView = iota
	viewUpgrades
	viewZones
	viewStats
	viewThemes
	viewHelp
	viewCovertTop
	viewPets
	viewVisualizer
)

// runGameSession manages the active game session with flat universal navigation,
// immediately dropping the player into the log viewer upon entry.
func (nf *Sneed) runGameSession() {
	currentView := viewLogs
	nf.clearInputBuffer()
	nf.pendingQuit = false
	if nf.Renderer != nil {
		nf.Renderer.HideCursor()
	}

	for {
		nf.clearInputBuffer()
		nf.pendingQuit = false
		switch currentView {
		case viewLogs:
			next, quit := nf.renderLogViewer()
			if quit {
				nf.stopGame()
				return
			}
			currentView = next

		case viewUpgrades:
			next, quit := nf.renderUpgradesMenu()
			if quit {
				nf.stopGame()
				return
			}
			currentView = next

		case viewZones:
			next, quit := nf.renderZoneMenu()
			if quit {
				nf.stopGame()
				return
			}
			currentView = next

		case viewStats:
			next, quit := nf.renderStatsMenu()
			if quit {
				nf.stopGame()
				return
			}
			currentView = next

		case viewThemes:
			next, quit := nf.renderThemeMenu()
			if quit {
				nf.stopGame()
				return
			}
			currentView = next

		case viewHelp:
			next, quit := nf.renderHelpMenu()
			if quit {
				nf.stopGame()
				return
			}
			currentView = next

		case viewCovertTop:
			next, quit := nf.renderCovertTopMenu()
			if quit {
				nf.stopGame()
				return
			}
			currentView = next

		case viewPets:
			next, quit := nf.renderPetMenu()
			if quit {
				nf.stopGame()
				return
			}
			currentView = next

		case viewVisualizer:
			next, quit := nf.renderVisualizerMenu()
			if quit {
				nf.stopGame()
				return
			}
			currentView = next
		}
	}
}


// =====================================================================
// GAME START
// =====================================================================

func (nf *Sneed) gameManagerStart(slot int) {
	// Stop existing background processes if any were running
	nf.stopGame()

	if nf.Player != nil && nf.Cache != nil {
		if nf.Cache.Pets != nil {
			nf.Player.SetPetCache(nf.Cache.Pets)
		}
		if nf.Cache.Sorceries != nil {
			nf.Player.SetSorceryCache(nf.Cache.Sorceries)
		}
	}

	// Create persistent context for game session routines
	nf.gameCtx, nf.gameCancel = context.WithCancel(context.Background())

	nf.Manager = game.NewManager(nf.Player, nf.Cache, nf.Save, slot)

	// Start background routines bound to gameCtx
	nf.Manager.StartAutoCombat(nf.gameCtx)
	nf.Manager.StartPassiveRegen(nf.gameCtx, 60*time.Second)
	nf.Manager.StartAutoSave(nf.gameCtx, 5*time.Second)

	// Reset active session baseline
	if nf.Player != nil {
		nf.Player.ResetSessionStats()
	}
}

// =====================================================================
// GAME LOG VIEWER
// =====================================================================

func (nf *Sneed) renderLogViewer() (nextView gameView, quitGame bool) {
	var logs []string
	var lastSeenLogID uint64

	filters := nf.Player.LogFilters()

	// Pre-populate with recent logs from history respecting current filters so viewer is never empty upon opening!
	if nf.Manager != nil {
		initialLogs := nf.Manager.RecentLogs(50)
		for _, evt := range initialLogs {
			if evt.ID > lastSeenLogID {
				lastSeenLogID = evt.ID
			}
			if game.AllowsLog(evt, filters) {
				msg := nf.Theme.FormatLogEvent(evt)
				if msg != "" {
					logs = append(logs, msg)
				}
			}
		}
	}

	nf.runMenuLoop(func(termWidth, termHeight int, rawInput string) bool {
		snap := nf.Player.Snapshot()
		filters = snap.LogFilters()

		// 1. Calculate safe buffer for rolling logs
		logBufferCap := max(50, termHeight*2)

		// 2. Non-blockingly drain pending combat logs
		if nf.Manager != nil {
			for {
				select {
				case evt := <-nf.Manager.LogChan:
					if nf.Visualizer != nil {
						nf.Visualizer.ProcessEvent(evt)
					}
					// Deduplicate events already loaded from RecentLogs history
					if evt.ID != 0 && evt.ID <= lastSeenLogID {
						continue
					}
					if evt.ID > lastSeenLogID {
						lastSeenLogID = evt.ID
					}
					if game.AllowsLog(evt, filters) {
						msg := nf.Theme.FormatLogEvent(evt)
						if msg != "" {
							logs = append(logs, msg)
						}
					}
				default:
					goto Drained
				}
			}
		Drained:
		}

		if nf.Visualizer != nil {
			nf.Visualizer.Tick()
		}

		// Trim old logs so the slice never grows unbounded
		if len(logs) > logBufferCap {
			logs = logs[len(logs)-logBufferCap:]
		}

		// 3. Render frame with modular stacked data blocks
		displayLogs := logs
		if nf.pendingQuit {
			displayLogs = append([]string(nil), logs...)
			displayLogs = append(displayLogs, nf.Theme.Hint.Sprint("⚠️  Press 'a' to confirm quit (qa), or any other key to cancel."))
		}

		// Active Enemy snapshot if any
		var activeEnemySnap *enemy.Snapshot
		if ae := nf.Manager.ActiveEnemy(); ae != nil {
			eSnap := ae.Snapshot()
			activeEnemySnap = &eSnap
		}

		frame := nf.Theme.FormatModularLogViewer(Version, termWidth, termHeight, displayLogs, snap, activeEnemySnap, snap.Session, nf.Visualizer)
		nf.Renderer.RenderFrame(frame)

		if rawInput == "" {
			return false
		}

		choice, quit := nf.processInputString(rawInput)
		if quit {
			quitGame = true
			return true
		}
		if choice == "q" {
			return false
		}
		if rawInput == "\x1b" || strings.EqualFold(choice, "b") {
			logs = append(logs, nf.Theme.Hint.Sprint("ℹ️  Already in Combat Logs. Type [qa] to save & quit."))
			return false
		}
		if strings.EqualFold(choice, "u") {
			nextView = viewUpgrades
			return true
		}
		if strings.EqualFold(choice, "z") {
			nextView = viewZones
			return true
		}
		if strings.EqualFold(choice, "s") {
			nextView = viewStats
			return true
		}
		if strings.EqualFold(choice, "p") {
			nextView = viewPets
			return true
		}
		if strings.EqualFold(choice, "c") {
			nextView = viewThemes
			return true
		}
		if strings.EqualFold(choice, "h") || choice == "?" {
			nextView = viewHelp
			return true
		}
		if strings.EqualFold(choice, "t") {
			nextView = viewCovertTop
			return true
		}
		if strings.EqualFold(choice, "v") {
			nextView = viewVisualizer
			return true
		}

		return false
	}, 100*time.Millisecond)

	return nextView, quitGame
}

// =====================================================================
// UPGRADES MENU
// =====================================================================

type upgradesTab int

const (
	tabUpgrades upgradesTab = iota
	tabPrestige
	tabSorcery
)

func nextUpgradesTab(cur upgradesTab, hasPrestige bool) upgradesTab {
	var order []upgradesTab
	if hasPrestige {
		order = []upgradesTab{tabUpgrades, tabPrestige, tabSorcery}
	} else {
		order = []upgradesTab{tabUpgrades, tabSorcery}
	}
	for i, t := range order {
		if t == cur {
			return order[(i+1)%len(order)]
		}
	}
	return tabUpgrades
}

func (nf *Sneed) renderUpgradesMenu() (nextView gameView, quitGame bool) {
	var (
		status              statusBanner
		selectedUpgradeIdx  = 0
		selectedPrestigeIdx = 0
		selectedSorceryIdx  = 0
		activeTab           = tabUpgrades
	)

	upgradeTypes := player.AllUpgradeTypes

	prestigeTypes := player.AllPrestigeUpgradeTypes

	var allSpells []*sorcery.Spell
	if nf.Cache != nil && nf.Cache.Sorceries != nil {
		allSpells = nf.Cache.Sorceries.All()
	} else if sc := nf.Player.SorceryCache(); sc != nil {
		allSpells = sc.All()
	} else {
		allSpells = sorcery.DefaultSpells()
	}

	transSpells := allSpells

	nf.runMenuLoop(func(termWidth, termHeight int, rawInput string) bool {
		snap := nf.Player.Snapshot()
		hasPrestige := snap.HasPrestigeUnlocked()
		if activeTab == tabPrestige && !hasPrestige {
			activeTab = tabUpgrades
		}

		statusMsg := status.Get()
		var frame string
		switch activeTab {
		case tabUpgrades:
			frame = nf.Theme.FormatUpgradesMenu(Version, termWidth, statusMsg, snap, selectedUpgradeIdx, termHeight)
		case tabPrestige:
			frame = nf.Theme.FormatPrestigeMenu(Version, termWidth, statusMsg, snap, allSpells, selectedPrestigeIdx, termHeight)
		case tabSorcery:
			frame = nf.Theme.FormatSorceryMenu(Version, termWidth, statusMsg, snap, allSpells, selectedSorceryIdx, termHeight)
		}
		nf.Renderer.RenderFrame(frame)

		if rawInput == "" {
			return false
		}

		// Tab switching via Tab key (\t)
		if rawInput == "\t" || strings.EqualFold(rawInput, "tab") {
			activeTab = nextUpgradesTab(activeTab, hasPrestige)
			status.Clear()
			return false
		}

		choice, quit := nf.processInputString(rawInput)
		if quit {
			quitGame = true
			return true
		}
		if choice == "q" {
			status.SetWithDuration(nf.Theme.Hint.Sprint("Press 'a' to confirm quit (qa), or any other key to cancel."), 6*time.Second)
			return false
		}
		if rawInput == "\x1b" || strings.EqualFold(choice, "l") || strings.EqualFold(choice, "esc") || strings.EqualFold(choice, "b") {
			nextView = viewLogs
			return true
		}

		// Handle mouse clicks
		if _, row, isClick := renderer.ParseMouseClick(rawInput); isClick {
			tabRow := 9
			if termHeight < 32 && termHeight > 0 {
				tabRow = 3
			}
			if row >= tabRow-1 && row <= tabRow+1 {
				activeTab = nextUpgradesTab(activeTab, hasPrestige)
				status.Clear()
				return false
			}

			if activeTab == tabUpgrades {
				topOverhead := 13
				if termHeight < 32 && termHeight > 0 {
					topOverhead = 7
				}
				firstUpgradeRow := topOverhead + 1
				if row >= firstUpgradeRow && row < firstUpgradeRow+len(upgradeTypes) {
					idx := row - firstUpgradeRow
					selectedUpgradeIdx = idx
					ok, msg := nf.Player.BuyUpgrade(upgradeTypes[idx])
					if ok {
						status.Set(nf.Theme.Success.Sprint("✔ " + msg))
					} else {
						status.Set(nf.Theme.Error.Sprint("✖ " + msg))
					}
					return false
				}
			}
		}

		switch activeTab {
		case tabUpgrades:
			// Permanent Upgrades + Smelter + Casino: navigate with ↑/↓, page with N/P, act with →
			maxUpgradeIdx := len(upgradeTypes) + 4 - 1
			if rawInput == "\x1b[A" || rawInput == "\x1bOA" || strings.EqualFold(rawInput, "k") {
				selectedUpgradeIdx = max(0, selectedUpgradeIdx-1)
				return false
			}
			if rawInput == "\x1b[B" || rawInput == "\x1bOB" || strings.EqualFold(rawInput, "j") {
				selectedUpgradeIdx = min(maxUpgradeIdx, selectedUpgradeIdx+1)
				return false
			}
			if strings.EqualFold(rawInput, "n") || rawInput == ">" || rawInput == "." {
				selectedUpgradeIdx = nf.Theme.StepPage(selectedUpgradeIdx, 1, maxUpgradeIdx)
				return false
			}
			if strings.EqualFold(rawInput, "p") || rawInput == "<" || rawInput == "," {
				selectedUpgradeIdx = nf.Theme.StepPage(selectedUpgradeIdx, -1, maxUpgradeIdx)
				return false
			}
			if rawInput == "\x1b[C" || rawInput == "\x1bOC" {
				baseSmeltIdx := len(upgradeTypes)
				switch {
				case selectedUpgradeIdx < baseSmeltIdx:
					ok, msg := nf.Player.BuyUpgrade(upgradeTypes[selectedUpgradeIdx])
					if ok {
						status.Set(nf.Theme.Success.Sprint("✔ " + msg))
					} else {
						status.Set(nf.Theme.Error.Sprint("✖ " + msg))
					}
				case selectedUpgradeIdx == baseSmeltIdx:
					ok, msg := nf.Player.SmeltHalfIronToSilver()
					if ok {
						status.Set(nf.Theme.Success.Sprint("✔ " + msg))
					} else {
						status.Set(nf.Theme.Error.Sprint("✖ " + msg))
					}
				case selectedUpgradeIdx == baseSmeltIdx+1:
					ok, msg := nf.Player.SmeltHalfSilverToGold()
					if ok {
						status.Set(nf.Theme.Success.Sprint("✔ " + msg))
					} else {
						status.Set(nf.Theme.Error.Sprint("✖ " + msg))
					}
				case selectedUpgradeIdx == baseSmeltIdx+2:
					res, err := nf.Player.RedeemTicket()
					if err != nil {
						status.Set(nf.Theme.Error.Sprint("✖ " + res.Message))
						return false
					}

					counts := make(map[string]int)
					levels := make(map[string]int)
					var order []string
					for _, ug := range res.UpgradesGained {
						if _, seen := counts[ug.Name]; !seen {
							order = append(order, ug.Name)
						}
						counts[ug.Name]++
						levels[ug.Name] = ug.NewLevel
					}
					var parts []string
					for _, name := range order {
						cnt := counts[name]
						lvl := levels[name]
						if cnt > 1 {
							parts = append(parts, fmt.Sprintf("%s +%d (Lvl %d)", name, cnt, lvl))
						} else {
							parts = append(parts, fmt.Sprintf("%s +1 (Lvl %d)", name, lvl))
						}
					}
					gainsStr := strings.Join(parts, ", ")

					var bannerText string
					if res.IsMilestone {
						bannerText = fmt.Sprintf("★ BONUS ROLL (5th Ticket)! Granted %d Upgrades: %s", res.NumUpgrades, gainsStr)
					} else if res.NumUpgrades == 0 {
						bannerText = "🎟️ Ticket Roll! No upgrades granted — better luck next roll!"
					} else {
						bannerText = fmt.Sprintf("🎟️ Ticket Roll! Granted %d Upgrade(s): %s", res.NumUpgrades, gainsStr)
					}

					statusColor := nf.Theme.Success
					if res.NumUpgrades == 0 {
						statusColor = nf.Theme.Hint
					}
					status.SetWithDuration(statusColor.Sprint(bannerText), 6*time.Second)
					if nf.Manager != nil {
						nf.Manager.PushLog(game.LogEvent{
							Type:      game.LogSystem,
							SystemMsg: bannerText,
						})
					}
				case selectedUpgradeIdx == baseSmeltIdx+3:
					results, err := nf.Player.RedeemTickets(5)
					if err != nil {
						status.Set(nf.Theme.Error.Sprint("✖ " + err.Error()))
						return false
					}

					totalUpgrades := 0
					counts := make(map[string]int)
					levels := make(map[string]int)
					var order []string
					hadBonus := false
					for _, res := range results {
						if res.IsMilestone {
							hadBonus = true
						}
						totalUpgrades += res.NumUpgrades
						for _, ug := range res.UpgradesGained {
							if _, seen := counts[ug.Name]; !seen {
								order = append(order, ug.Name)
							}
							counts[ug.Name]++
							levels[ug.Name] = ug.NewLevel
						}
					}
					var parts []string
					for _, name := range order {
						cnt := counts[name]
						lvl := levels[name]
						parts = append(parts, fmt.Sprintf("%s +%d (Lvl %d)", name, cnt, lvl))
					}
					gainsStr := strings.Join(parts, ", ")
					prefix := fmt.Sprintf("🎟️ 5 Tickets Redeemed! Granted %d Upgrades", totalUpgrades)
					if hadBonus {
						prefix += " (★ Milestone Bonus Triggered!)"
					}
					bannerText := fmt.Sprintf("%s: %s", prefix, gainsStr)

					status.SetWithDuration(nf.Theme.Success.Sprint(bannerText), 6*time.Second)
					if nf.Manager != nil {
						nf.Manager.PushLog(game.LogEvent{
							Type:      game.LogSystem,
							SystemMsg: bannerText,
						})
					}
				}
				return false
			}

			status.Set(nf.Theme.Error.Sprint("Invalid selection. Use [↑/↓] select, [→] upgrade/smelt/roll, [Tab] switch tabs, or [Esc] Back."))
			return false

		case tabPrestige:
			// Abyssal Prestige & Transcendence + Smelter + Casino: navigate with ↑/↓, page with N/P, act with →
			baseSmeltIdx := len(prestigeTypes) + len(transSpells)
			maxPrestigeIdx := baseSmeltIdx + 5 - 1
			if rawInput == "\x1b[A" || rawInput == "\x1bOA" || strings.EqualFold(rawInput, "k") {
				selectedPrestigeIdx = max(0, selectedPrestigeIdx-1)
				return false
			}
			if rawInput == "\x1b[B" || rawInput == "\x1bOB" || strings.EqualFold(rawInput, "j") {
				selectedPrestigeIdx = min(maxPrestigeIdx, selectedPrestigeIdx+1)
				return false
			}
			if strings.EqualFold(rawInput, "n") || rawInput == ">" || rawInput == "." {
				selectedPrestigeIdx = nf.Theme.StepPage(selectedPrestigeIdx, 1, maxPrestigeIdx)
				return false
			}
			if strings.EqualFold(rawInput, "p") || rawInput == "<" || rawInput == "," {
				selectedPrestigeIdx = nf.Theme.StepPage(selectedPrestigeIdx, -1, maxPrestigeIdx)
				return false
			}
			if rawInput == "\x1b[C" || rawInput == "\x1bOC" {
				switch {
				case selectedPrestigeIdx < len(prestigeTypes):
					ok, msg := nf.Player.BuyPrestigeUpgrade(prestigeTypes[selectedPrestigeIdx])
					if ok {
						status.Set(nf.Theme.Success.Sprint("✔ " + msg))
					} else {
						status.Set(nf.Theme.Error.Sprint("✖ " + msg))
					}
				case selectedPrestigeIdx < baseSmeltIdx:
					spellIdx := selectedPrestigeIdx - len(prestigeTypes)
					if spellIdx >= 0 && spellIdx < len(transSpells) {
						sp := transSpells[spellIdx]
						ok, msg := nf.Player.UpgradePrestigeSorcery(sp.ID)
						if ok {
							status.Set(nf.Theme.Success.Sprint("✔ " + msg))
						} else {
							status.Set(nf.Theme.Error.Sprint("✖ " + msg))
						}
					}
				case selectedPrestigeIdx == baseSmeltIdx:
					crystals, msg := nf.Player.SmeltHalfIronToNightCrystals()
					if crystals > 0 {
						status.Set(nf.Theme.Success.Sprint("✔ " + msg))
					} else {
						status.Set(nf.Theme.Error.Sprint("✖ " + msg))
					}
				case selectedPrestigeIdx == baseSmeltIdx+1:
					crystals, msg := nf.Player.SmeltHalfSilverToNightCrystals()
					if crystals > 0 {
						status.Set(nf.Theme.Success.Sprint("✔ " + msg))
					} else {
						status.Set(nf.Theme.Error.Sprint("✖ " + msg))
					}
				case selectedPrestigeIdx == baseSmeltIdx+2:
					crystals, msg := nf.Player.SmeltHalfGoldToNightCrystals()
					if crystals > 0 {
						status.Set(nf.Theme.Success.Sprint("✔ " + msg))
					} else {
						status.Set(nf.Theme.Error.Sprint("✖ " + msg))
					}
				case selectedPrestigeIdx == baseSmeltIdx+3:
					res := nf.Player.RollPrestigeTicket()
					if !res.Success && res.NumUpgrades == 0 && res.Message == "No lucky tickets available to roll!" {
						status.Set(nf.Theme.Error.Sprint("✖ " + res.Message))
					} else if res.Success {
						status.SetWithDuration(nf.Theme.Success.Sprint("★ "+res.Message), 6*time.Second)
						if nf.Manager != nil {
							nf.Manager.PushLog(game.LogEvent{
								Type:      game.LogSystem,
								SystemMsg: "🎟️ " + res.Message,
							})
						}
					} else {
						status.SetWithDuration(nf.Theme.Hint.Sprint("🎟️ "+res.Message), 4*time.Second)
					}
				case selectedPrestigeIdx == baseSmeltIdx+4:
					res := nf.Player.RollAllPrestigeTickets()
					if !res.Success && res.NumUpgrades == 0 && res.Message == "No lucky tickets available to roll!" {
						status.Set(nf.Theme.Error.Sprint("✖ " + res.Message))
					} else if res.Success {
						status.SetWithDuration(nf.Theme.Success.Sprint("★ "+res.Message), 8*time.Second)
						if nf.Manager != nil {
							nf.Manager.PushLog(game.LogEvent{
								Type:      game.LogSystem,
								SystemMsg: "🎟️ " + res.Message,
							})
						}
					} else {
						status.SetWithDuration(nf.Theme.Hint.Sprint("🎟️ "+res.Message), 5*time.Second)
					}
				}
				return false
			}

			status.Set(nf.Theme.Error.Sprint("Invalid selection. Use [↑/↓] select, [→] upgrade/smelt/roll, [Tab] switch tabs, or [Esc] Back."))
			return false

		case tabSorcery:
			// Sorcery Spellbook: navigate with ↑/↓, page with N/P, upgrade with →, unlock/equip/unequip with Enter
			maxSorceryIdx := len(allSpells) - 1
			if rawInput == "\x1b[A" || rawInput == "\x1bOA" || strings.EqualFold(rawInput, "k") {
				selectedSorceryIdx = max(0, selectedSorceryIdx-1)
				return false
			}
			if rawInput == "\x1b[B" || rawInput == "\x1bOB" || strings.EqualFold(rawInput, "j") {
				selectedSorceryIdx = min(maxSorceryIdx, selectedSorceryIdx+1)
				return false
			}
			if strings.EqualFold(rawInput, "n") || rawInput == ">" || rawInput == "." {
				selectedSorceryIdx = nf.Theme.StepPage(selectedSorceryIdx, 1, maxSorceryIdx)
				return false
			}
			if strings.EqualFold(rawInput, "p") || rawInput == "<" || rawInput == "," {
				selectedSorceryIdx = nf.Theme.StepPage(selectedSorceryIdx, -1, maxSorceryIdx)
				return false
			}

			// Right arrow: Upgrade selected spell
			if rawInput == "\x1b[C" || rawInput == "\x1bOC" {
				if selectedSorceryIdx >= 0 && selectedSorceryIdx < len(allSpells) {
					targetSpell := allSpells[selectedSorceryIdx]
					prog := snap.GetSorceryProgress(targetSpell.ID)
					if !prog.Unlocked {
						status.Set(nf.Theme.Error.Sprint("✖ Unlock the spell with [Enter] first before upgrading!"))
					} else {
						ok, msg := nf.Player.UpgradeSorcery(targetSpell.ID)
						if ok {
							status.Set(nf.Theme.Success.Sprint("✔ " + msg))
						} else {
							status.Set(nf.Theme.Error.Sprint("✖ " + msg))
						}
					}
				}
				return false
			}

			// Enter: Unlock / Equip / Unequip
			if rawInput == "\r" || rawInput == "\n" {
				if selectedSorceryIdx >= 0 && selectedSorceryIdx < len(allSpells) {
					targetSpell := allSpells[selectedSorceryIdx]
					prog := snap.GetSorceryProgress(targetSpell.ID)
					switch {
					case !prog.Unlocked:
						ok, msg := nf.Player.UnlockSorcery(targetSpell.ID)
						if ok {
							status.Set(nf.Theme.Success.Sprint("✔ " + msg))
						} else {
							status.Set(nf.Theme.Error.Sprint("✖ " + msg))
						}
					case snap.EquippedSorcery == targetSpell.ID:
						ok, msg := nf.Player.UnequipSorcery()
						if ok {
							status.Set(nf.Theme.Success.Sprint("✔ " + msg))
						} else {
							status.Set(nf.Theme.Error.Sprint("✖ " + msg))
						}
					default:
						ok, msg := nf.Player.EquipSorcery(targetSpell.ID)
						if ok {
							status.Set(nf.Theme.Success.Sprint("✔ " + msg))
						} else {
							status.Set(nf.Theme.Error.Sprint("✖ " + msg))
						}
					}
				}
				return false
			}

			status.Set(nf.Theme.Error.Sprint("Invalid selection. Use [↑/↓] select, [→] upgrade, [Enter] Unlock/Equip, [Tab] switch tabs, or [Esc] Back."))
			return false
		}
		return false
	}, 150*time.Millisecond) // Tick every 150ms for smooth bottom indicator & live resource gains

	return nextView, quitGame
}

// =====================================================================
// ZONE MENU
// =====================================================================

func (nf *Sneed) renderZoneMenu() (nextView gameView, quitGame bool) {
	var (
		status          statusBanner
		selectedZoneIdx int
	)

	nf.runMenuLoop(func(termWidth, termHeight int, rawInput string) bool {
		snap := nf.Player.Snapshot()
		availableZones := zone.GetAvailableZones(snap.Meta.EnemyDefeats, snap.HasPrestigeUnlocked())
		if selectedZoneIdx >= len(availableZones) {
			selectedZoneIdx = max(0, len(availableZones)-1)
		}

		statusMsg := status.Get()
		frame := nf.Theme.FormatZoneMenu(Version, termWidth, statusMsg, snap, availableZones, selectedZoneIdx, termHeight)
		nf.Renderer.RenderFrame(frame)

		if rawInput == "" {
			return false
		}

		// Handle mouse click if any
		if _, row, isClick := renderer.ParseMouseClick(rawInput); isClick {
			zoneStartRow := 8
			if row >= zoneStartRow && row < zoneStartRow+(len(availableZones)*4) {
				idx := (row - zoneStartRow) / 4
				if idx >= 0 && idx < len(availableZones) {
					selectedZoneIdx = idx
					targetZone := availableZones[idx]
					ok, msg := nf.Player.SetZone(targetZone.ID)
					if ok {
						status.Set(nf.Theme.Success.Sprint("✔ " + msg))
					} else {
						status.Set(nf.Theme.Error.Sprint("✖ " + msg))
					}
					return false
				}
			}
		}

		// Arrow navigation
		if rawInput == "\x1b[A" || rawInput == "\x1bOA" || strings.EqualFold(rawInput, "k") {
			selectedZoneIdx = max(0, selectedZoneIdx-1)
			return false
		}
		if rawInput == "\x1b[B" || rawInput == "\x1bOB" || strings.EqualFold(rawInput, "j") {
			selectedZoneIdx = min(max(0, len(availableZones)-1), selectedZoneIdx+1)
			return false
		}
		if rawInput == "\r" || rawInput == "\n" { // Enter -> travel to selected
			if selectedZoneIdx >= 0 && selectedZoneIdx < len(availableZones) {
				targetZone := availableZones[selectedZoneIdx]
				ok, msg := nf.Player.SetZone(targetZone.ID)
				if ok {
					status.Set(nf.Theme.Success.Sprint("✔ " + msg))
				} else {
					status.Set(nf.Theme.Error.Sprint("✖ " + msg))
				}
				return false
			}
		}

		choice, quit := nf.processInputString(rawInput)
		if quit {
			quitGame = true
			return true
		}
		if choice == "q" {
			status.SetWithDuration(nf.Theme.Hint.Sprint("Press 'a' to confirm quit (qa), or any other key to cancel."), 6*time.Second)
			return false
		}
		if rawInput == "\x1b" || strings.EqualFold(choice, "l") || strings.EqualFold(choice, "esc") || strings.EqualFold(choice, "b") {
			nextView = viewLogs
			return true
		}

		status.Set(nf.Theme.Error.Sprint("Invalid selection. Use [↑/↓] select, [Enter] travel, or [Esc] Back to Logs."))
		return false
	}, 150*time.Millisecond) // Tick every 150ms for smooth bottom indicator & live zone updates

	return nextView, quitGame
}

// =====================================================================
// STATISTICS & BESTIARY MENU
// =====================================================================

func (nf *Sneed) renderStatsMenu() (nextView gameView, quitGame bool) {
	var (
		status     statusBanner
		currentTab = 1 // 1: Attributes, 2: Player Records, 3: Achievements, 4: Bestiary
		page       = 0
		totalPages = 1
	)

	nf.runMenuLoop(func(termWidth, termHeight int, rawInput string) bool {
		snap := nf.Player.Snapshot()
		numTabs := 4
		if snap.HasPrestigeUnlocked() {
			numTabs = 5
		}

		statusMsg := status.Get()
		var frame string
		switch currentTab {
		case 1:
			frame, totalPages = nf.Theme.FormatPlayerAttributesMenu(Version, termWidth, termHeight, page, statusMsg, snap)
		case 2:
			frame, totalPages = nf.Theme.FormatPlayerStatsMenu(Version, termWidth, termHeight, page, statusMsg, snap, nf.Cache.Enemies, nf.Cache.Pets)
		case 3:
			frame, totalPages = nf.Theme.FormatAchievementsMenu(Version, termWidth, termHeight, page, statusMsg, snap)
		case 4:
			frame, totalPages = nf.Theme.FormatBestiaryMenu(Version, termWidth, termHeight, page, statusMsg, snap, nf.Cache.Enemies)
		case 5:
			frame, totalPages = nf.Theme.FormatPrestigeStatsMenu(Version, termWidth, termHeight, page, statusMsg, snap)
		}
		nf.Renderer.RenderFrame(frame)

		if rawInput == "" {
			return false
		}

		// Handle mouse click on Tab bar
		if col, row, isClick := renderer.ParseMouseClick(rawInput); isClick {
			tabRow := 8
			if row >= tabRow-1 && row <= tabRow+1 {
				tabFraction := max(1, termWidth/numTabs)
				newTab := min(numTabs, max(1, (col/tabFraction)+1))
				if newTab != currentTab {
					currentTab = newTab
					page = 0
					status.Clear()
					return false
				}
			}
		}

		choice, quit := nf.processInputString(rawInput)
		if quit {
			quitGame = true
			return true
		}
		if choice == "q" {
			status.SetWithDuration(nf.Theme.Hint.Sprint("Press 'a' to confirm quit (qa), or any other key to cancel."), 6*time.Second)
			return false
		}
		if rawInput == "\x1b" || strings.EqualFold(choice, "l") || strings.EqualFold(choice, "esc") {
			nextView = viewLogs
			return true
		}

		// Universal Tab navigation (Tab / Shift+Tab / Brackets)
		if rawInput == "\t" || choice == "]" {
			currentTab = (currentTab % numTabs) + 1
			page = 0
			status.Clear()
			return false
		}
		if rawInput == "\x1b[Z" || choice == "[" {
			currentTab = (currentTab - 2 + numTabs) % numTabs + 1
			page = 0
			status.Clear()
			return false
		}

		switch {
		case strings.EqualFold(choice, "n") || choice == ">" || rawInput == "\x1b[C" || rawInput == "\x1b[B":
			if totalPages <= 1 {
				status.Set(nf.Theme.Hint.Sprint("Only 1 page available."))
			} else if page < totalPages-1 {
				page++
				status.Clear()
			} else {
				status.Set(nf.Theme.Hint.Sprint("Already on the last page."))
			}
		case strings.EqualFold(choice, "p") || choice == "<" || rawInput == "\x1b[D" || rawInput == "\x1b[A":
			if totalPages <= 1 {
				status.Set(nf.Theme.Hint.Sprint("Only 1 page available."))
			} else if page > 0 {
				page--
				status.Clear()
			} else {
				status.Set(nf.Theme.Hint.Sprint("Already on the first page."))
			}
		default:
			if totalPages > 1 {
				status.Set(nf.Theme.Hint.Sprint("Use [Tab] to switch tabs, [↑/↓] or [N/P] to paginate, or [Esc] Back to Logs."))
			} else {
				status.Set(nf.Theme.Hint.Sprint("Use [Tab] to switch tabs, or [Esc] Back to Logs."))
			}
		}
		return false
	}, 150*time.Millisecond)

	return nextView, quitGame
}

// =====================================================================
// COVERT TOP MENU
// =====================================================================

func (nf *Sneed) renderCovertTopMenu() (nextView gameView, quitGame bool) {
	nf.runMenuLoop(func(termWidth, termHeight int, rawInput string) bool {
		pSnap := nf.Player.Snapshot()

		// Get active enemy if combat is actively occurring
		var activeEnemySnap *enemy.Snapshot
		if ae := nf.Manager.ActiveEnemy(); ae != nil {
			snap := ae.Snapshot()
			activeEnemySnap = &snap
		}

		// Calculate available rows for log events
		// Header takes 8 lines, Player + Enemy take 2 lines = 10 lines
		availableLogRows := max(2, termHeight-10)

		recentLogs := nf.Manager.RecentLogs(availableLogRows)

		frame := nf.Theme.FormatCovertTopMenu(termWidth, termHeight, pSnap, recentLogs, activeEnemySnap)
		nf.Renderer.RenderFrame(frame)

		if rawInput == "" {
			return false
		}

		choice, quit := nf.processInputString(rawInput)
		if quit {
			quitGame = true
			return true
		}
		if rawInput == "\x1b" || strings.EqualFold(choice, "l") || strings.EqualFold(choice, "esc") {
			nextView = viewLogs
			return true
		}
		if strings.EqualFold(choice, "b") {
			return false
		}
		if strings.EqualFold(choice, "u") {
			nextView = viewUpgrades
			return true
		}
		if strings.EqualFold(choice, "z") {
			nextView = viewZones
			return true
		}
		if strings.EqualFold(choice, "s") {
			nextView = viewStats
			return true
		}
		if strings.EqualFold(choice, "p") {
			nextView = viewPets
			return true
		}
		if strings.EqualFold(choice, "h") || choice == "?" {
			nextView = viewHelp
			return true
		}
		if strings.EqualFold(choice, "v") {
			nextView = viewVisualizer
			return true
		}
		if strings.EqualFold(choice, "c") {
			nf.Player.ResetSessionStats()
			return false
		}

		return false
	}, 150*time.Millisecond) // Refresh every 150ms for live combat ticks

	return nextView, quitGame
}

// =====================================================================
// CONFIGURATION MENU (THEMES & LOG FILTERS)
// =====================================================================

func (nf *Sneed) renderThemeMenu() (nextView gameView, quitGame bool) {
	themes := ui.AvailableThemes()
	initialThemeIdx := 0
	if nf.Theme != nil {
		norm := ui.NormalizeThemeName(nf.Theme.Name)
		for i, name := range themes {
			if name == norm {
				initialThemeIdx = i
				break
			}
		}
	}

	var (
		status            statusBanner
		currentTab        = 1 // 1: Color Themes, 2: Log Filters, 3: Layout Blocks
		selectedThemeIdx  = initialThemeIdx
		selectedFilterIdx = 0
		selectedBlockIdx  = 0
	)

	filterKeys := []struct {
		id    string
		label string
	}{
		{"encounters", "Enemy encounter"},
		{"enemy", "Enemy attack"},
		{"player", "Player attack"},
		{"pet", "Companion pet"},
		{"rewards", "Rewards & outcomes"},
		{"resources", "Resource gain"},
		{"system", "System recovery"},
		{"autosave", "Autosave"},
	}

	nf.runMenuLoop(func(termWidth, termHeight int, rawInput string) bool {
		var snap player.Snapshot
		filters := player.DefaultLogFilterConfig()
		if nf.Player != nil {
			snap = nf.Player.Snapshot()
			filters = snap.LogFilters()
		}
		statusMsg := status.Get()
		activeSelectedIdx := selectedThemeIdx
		switch currentTab {
		case 2:
			activeSelectedIdx = selectedFilterIdx
		case 3:
			activeSelectedIdx = selectedBlockIdx
		}
		frame := nf.Theme.FormatConfigMenu(Version, termWidth, currentTab, statusMsg, nf.Theme.Name, filters, snap, termHeight, activeSelectedIdx)
		nf.Renderer.RenderFrame(frame)

		if rawInput == "" {
			return false
		}

		// Handle mouse click if any
		if col, row, isClick := renderer.ParseMouseClick(rawInput); isClick {
			tabRow := 8
			if row >= tabRow-1 && row <= tabRow+1 {
				third := max(1, termWidth/3)
				if col < third {
					currentTab = 1
				} else if col < 2*third {
					currentTab = 2
				} else {
					currentTab = 3
				}
				status.Clear()
				return false
			}

			if currentTab == 3 && nf.Player != nil {
				cfg := nf.Player.LogViewerConfig()
				layoutModeRow := tabRow + 4
				emojiModeRow := tabRow + 5
				firstBlockRow := tabRow + 7

				// Click on layout mode
				if row == layoutModeRow || row == layoutModeRow-1 {
					updated := nf.Player.CycleLogViewerLayoutMode()
					status.Set(nf.Theme.Success.Sprintf("Layout mode set to %s.", updated.LayoutMode))
					return false
				}

				// Click on emoji spacing
				if row == emojiModeRow {
					newMode := nf.Player.CycleEmojiWidth()
					var effective int
					if newMode == 0 {
						effective = renderer.DetectDefaultEmojiWidth()
						renderer.SetEmojiWidth(effective)
						status.Set(nf.Theme.Success.Sprintf("Emoji spacing set to Auto-Detect (%d-Cell).", effective))
					} else {
						effective = newMode
						renderer.SetEmojiWidth(effective)
						status.Set(nf.Theme.Success.Sprintf("Emoji spacing set to Manual %d-Cell.", effective))
					}
					return false
				}

				// Click on block rows
				visibleBlocks := cfg.VisibleOrder(nf.Player.HasPrestigeUnlocked())
				if row >= firstBlockRow && row < firstBlockRow+len(visibleBlocks) {
					idx := row - firstBlockRow
					selectedBlockIdx = idx
					bID := visibleBlocks[idx]

					// Check column for up/down/width/toggle
					if col >= termWidth-12 {
						nf.Player.MoveLogViewerBlock(bID, false)
						selectedBlockIdx = min(len(visibleBlocks)-1, selectedBlockIdx+1)
						status.Set(nf.Theme.Success.Sprintf("Moved %s down.", bID))
					} else if col >= termWidth-24 {
						nf.Player.MoveLogViewerBlock(bID, true)
						selectedBlockIdx = max(0, selectedBlockIdx-1)
						status.Set(nf.Theme.Success.Sprintf("Moved %s up.", bID))
					} else if col >= termWidth-34 {
						if bID == player.BlockLogs {
							status.Set(nf.Theme.Hint.Sprint("Combat Logs block is permanently full-width."))
						} else if bID == player.BlockVisualizer {
							status.Set(nf.Theme.Hint.Sprint("Clash Visualizer block is permanently full-width."))
						} else {
							updated := nf.Player.ToggleLogViewerBlockWidth(bID)
							mode := "Side-by-Side (Split)"
							if updated.IsFullWidth(bID) {
								mode = "Full Width"
							}
							status.Set(nf.Theme.Success.Sprintf("%s width set to %s.", bID, mode))
						}
					} else {
						updated := nf.Player.ToggleLogViewerBlock(bID)
						state := "OFF"
						if updated.Enabled[bID] {
							state = "ON"
						}
						status.Set(nf.Theme.Success.Sprintf("%s set to %s.", bID, state))
					}
					return false
				}
			}
		}

		// Tab navigation via Tab / Shift+Tab
		if rawInput == "\t" || strings.EqualFold(rawInput, "tab") {
			currentTab = (currentTab % 3) + 1
			status.Clear()
			return false
		}
		if rawInput == "\x1b[Z" {
			currentTab = (currentTab - 2 + 3) % 3 + 1
			status.Clear()
			return false
		}

		// Arrow navigation before processInputString so escape sequences aren't swallowed
		switch currentTab {
		case 1:
			totalThemes := len(themes)
			half := (totalThemes + 1) / 2
			if rawInput == "\x1b[A" || rawInput == "\x1bOA" || strings.EqualFold(rawInput, "k") {
				selectedThemeIdx = max(0, selectedThemeIdx-1)
				return false
			}
			if rawInput == "\x1b[B" || rawInput == "\x1bOB" || strings.EqualFold(rawInput, "j") {
				selectedThemeIdx = min(totalThemes-1, selectedThemeIdx+1)
				return false
			}
			if rawInput == "\x1b[D" || rawInput == "\x1bOD" || strings.EqualFold(rawInput, "h") {
				if selectedThemeIdx >= half {
					selectedThemeIdx -= half
				}
				return false
			}
			if rawInput == "\x1b[C" || rawInput == "\x1bOC" || strings.EqualFold(rawInput, "l") {
				if selectedThemeIdx < half && selectedThemeIdx+half < totalThemes {
					selectedThemeIdx += half
				}
				return false
			}
			if rawInput == "\r" || rawInput == "\n" {
				if selectedThemeIdx >= 0 && selectedThemeIdx < totalThemes {
					targetTheme := themes[selectedThemeIdx]
					nf.setTheme(targetTheme)
					nf.Theme.InputBuffer = nf.inputBuffer
					if nf.Player != nil {
						nf.Player.SetTheme(targetTheme)
					}
					status.Set(nf.Theme.Success.Sprintf("✔ Theme switched to %s!", ui.ThemeDisplayName(targetTheme)))
				}
				return false
			}

		case 2:
			totalFilterItems := len(filterKeys) + 1 // 8 filters + 1 Reset option
			half := 4
			if rawInput == "\x1b[A" || rawInput == "\x1bOA" || strings.EqualFold(rawInput, "k") {
				selectedFilterIdx = max(0, selectedFilterIdx-1)
				return false
			}
			if rawInput == "\x1b[B" || rawInput == "\x1bOB" || strings.EqualFold(rawInput, "j") {
				selectedFilterIdx = min(totalFilterItems-1, selectedFilterIdx+1)
				return false
			}
			if rawInput == "\x1b[D" || rawInput == "\x1bOD" || strings.EqualFold(rawInput, "h") {
				if selectedFilterIdx >= half {
					selectedFilterIdx -= half
				}
				return false
			}
			if rawInput == "\x1b[C" || rawInput == "\x1bOC" || strings.EqualFold(rawInput, "l") {
				if selectedFilterIdx < half && selectedFilterIdx+half < totalFilterItems {
					selectedFilterIdx += half
				}
				return false
			}
			if rawInput == "\r" || rawInput == "\n" {
				if nf.Player == nil {
					status.Set(nf.Theme.Error.Sprint("No active player loaded."))
					return false
				}
				if selectedFilterIdx == len(filterKeys) {
					nf.Player.SetLogFilters(player.DefaultLogFilterConfig())
					status.Set(nf.Theme.Success.Sprint("✔ Log filters reset to default (Autosave OFF, Combat ON)."))
					return false
				}
				if selectedFilterIdx >= 0 && selectedFilterIdx < len(filterKeys) {
					fk := filterKeys[selectedFilterIdx]
					updated := nf.Player.ToggleLogFilter(fk.id)
					var enabled bool
					switch fk.id {
					case "encounters":
						enabled = updated.ShowEncounters
					case "enemy":
						enabled = updated.ShowEnemy
					case "player":
						enabled = updated.ShowPlayer
					case "pet":
						enabled = updated.ShowPet
					case "rewards":
						enabled = updated.ShowRewards
					case "resources":
						enabled = updated.ShowResources
					case "system":
						enabled = updated.ShowSystem
					case "autosave":
						enabled = updated.ShowAutosave
					}
					stateStr := "OFF"
					if enabled {
						stateStr = "ON"
					}
					status.Set(nf.Theme.Success.Sprintf("✔ %s log stream set to %s.", fk.label, stateStr))
				}
				return false
			}
		}

		choice, quit := nf.processInputString(rawInput)
		if quit {
			quitGame = true
			return true
		}
		if choice == "q" {
			status.SetWithDuration(nf.Theme.Hint.Sprint("Press 'a' to confirm quit (qa), or any other key to cancel."), 6*time.Second)
			return false
		}
		if rawInput == "\x1b" || strings.EqualFold(choice, "esc") {
			nextView = viewLogs
			return true
		}

		if currentTab == 1 {
			// Cycle equipped theme hotkey
			if strings.EqualFold(choice, "c") {
				next := ui.NextTheme(nf.Theme.Name)
				nf.setTheme(next)
				nf.Theme.InputBuffer = nf.inputBuffer
				if nf.Player != nil {
					nf.Player.SetTheme(next)
				}
				for i, name := range themes {
					if name == next {
						selectedThemeIdx = i
						break
					}
				}
				status.Set(nf.Theme.Success.Sprintf("✔ Theme cycled to %s!", ui.ThemeDisplayName(next)))
				return false
			}
			if strings.EqualFold(choice, "a") {
				if nf.Player == nil {
					status.Set(nf.Theme.Error.Sprint("No active player loaded."))
					return false
				}
				enabled := nf.Player.ToggleColorWave()
				nf.Theme.ColorWaveDisabled = !enabled
				if enabled {
					status.Set(nf.Theme.Success.Sprint("✔ Animated Color Wave enabled across all menus."))
				} else {
					status.Set(nf.Theme.Notify.Sprint("✔ Animated Color Wave disabled (static colors)."))
				}
				return false
			}

			status.Set(nf.Theme.Error.Sprint("Invalid selection. Use [Tab] switch tabs, [↑/↓] select, [Enter] apply, [C] cycle, [A] wave, or [Esc] Back."))
			return false
		}

		if currentTab == 2 {
			if nf.Player == nil {
				status.Set(nf.Theme.Error.Sprint("No active player loaded."))
				return false
			}

			if strings.EqualFold(choice, "r") {
				nf.Player.SetLogFilters(player.DefaultLogFilterConfig())
				status.Set(nf.Theme.Success.Sprint("✔ Log filters reset to default (Autosave OFF, Combat ON)."))
				return false
			}

			status.Set(nf.Theme.Error.Sprint("Invalid selection. Use [Tab] switch tabs, [↑/↓] select, [Enter] toggle, [R] reset, or [Esc] Back."))
			return false
		}

		// Tab 3: Layout Blocks
		if nf.Player == nil {
			status.Set(nf.Theme.Error.Sprint("No active player loaded."))
			return false
		}

		cfg := nf.Player.LogViewerConfig()
		visibleBlocks := cfg.VisibleOrder(nf.Player.HasPrestigeUnlocked())
		totalBlocks := len(visibleBlocks)
		if totalBlocks == 0 {
			return false
		}
		if selectedBlockIdx >= totalBlocks {
			selectedBlockIdx = totalBlocks - 1
		}
		if selectedBlockIdx < 0 {
			selectedBlockIdx = 0
		}

		// Arrow navigation
		half := (totalBlocks + 1) / 2
		if rawInput == "\x1b[A" || rawInput == "\x1bOA" || strings.EqualFold(choice, "k") {
			selectedBlockIdx = max(0, selectedBlockIdx-1)
			return false
		}
		if rawInput == "\x1b[B" || rawInput == "\x1bOB" || strings.EqualFold(choice, "j") {
			selectedBlockIdx = min(totalBlocks-1, selectedBlockIdx+1)
			return false
		}
		// Column switching: Left Arrow (h) and Right Arrow (l)
		if rawInput == "\x1b[D" || rawInput == "\x1bOD" || strings.EqualFold(choice, "h") {
			if selectedBlockIdx >= half {
				selectedBlockIdx -= half
			}
			return false
		}
		if rawInput == "\x1b[C" || rawInput == "\x1bOC" || strings.EqualFold(choice, "l") {
			if selectedBlockIdx < half && selectedBlockIdx+half < totalBlocks {
				selectedBlockIdx += half
			}
			return false
		}

		// Toggle currently selected block on Return / Enter / Space / 't'
		if rawInput == "\r" || rawInput == "\n" || rawInput == "\r\n" || rawInput == " " || strings.EqualFold(choice, "t") || strings.EqualFold(choice, "enter") {
			if selectedBlockIdx < totalBlocks {
				bID := visibleBlocks[selectedBlockIdx]
				updated := nf.Player.ToggleLogViewerBlock(bID)
				state := "OFF"
				if updated.Enabled[bID] {
					state = "ON"
				}
				status.Set(nf.Theme.Success.Sprintf("%s set to %s.", bID, state))
			}
			return false
		}

		switch strings.ToLower(choice) {
		case "m":
			updated := nf.Player.CycleLogViewerLayoutMode()
			status.Set(nf.Theme.Success.Sprintf("Layout mode set to %s.", updated.LayoutMode))
			return false
		case "e":
			newMode := nf.Player.CycleEmojiWidth()
			var effective int
			if newMode == 0 {
				effective = renderer.DetectDefaultEmojiWidth()
				renderer.SetEmojiWidth(effective)
				status.Set(nf.Theme.Success.Sprintf("Emoji spacing set to Auto-Detect (%d-Cell).", effective))
			} else {
				effective = newMode
				renderer.SetEmojiWidth(effective)
				status.Set(nf.Theme.Success.Sprintf("Emoji spacing set to Manual %d-Cell.", effective))
			}
			return false
		case "r":
			nf.Player.SetLogViewerConfig(player.DefaultLogViewerConfig())
			selectedBlockIdx = 0
			status.Set(nf.Theme.Success.Sprint("Log viewer blocks reset to default order."))
			return false
		case "w":
			if selectedBlockIdx < totalBlocks {
				bID := visibleBlocks[selectedBlockIdx]
				if bID == player.BlockLogs {
					status.Set(nf.Theme.Hint.Sprint("Combat Logs block is permanently full-width."))
				} else if bID == player.BlockVisualizer {
					status.Set(nf.Theme.Hint.Sprint("Clash Visualizer block is permanently full-width."))
				} else {
					updated := nf.Player.ToggleLogViewerBlockWidth(bID)
					mode := "Side-by-Side (Split)"
					if updated.IsFullWidth(bID) {
						mode = "Full Width"
					}
					status.Set(nf.Theme.Success.Sprintf("%s width set to %s.", bID, mode))
				}
			}
			return false
		case "u", "+", "[":
			if selectedBlockIdx < totalBlocks {
				bID := visibleBlocks[selectedBlockIdx]
				nf.Player.MoveLogViewerBlock(bID, true)
				selectedBlockIdx = max(0, selectedBlockIdx-1)
				status.Set(nf.Theme.Success.Sprintf("Moved %s up.", bID))
			}
			return false
		case "d", "-", "]":
			if selectedBlockIdx < totalBlocks {
				bID := visibleBlocks[selectedBlockIdx]
				nf.Player.MoveLogViewerBlock(bID, false)
				selectedBlockIdx = min(totalBlocks-1, selectedBlockIdx+1)
				status.Set(nf.Theme.Success.Sprintf("Moved %s down.", bID))
			}
			return false
		default:
			status.Set(nf.Theme.Error.Sprint("Invalid selection. Press [Enter] to toggle, [W] width, [U/D] to move, [M] for layout mode, or [Esc] Back to Logs."))
			return false
		}
	}, 150*time.Millisecond)

	return nextView, quitGame
}

// =====================================================================
// HELP MENU
// =====================================================================

func (nf *Sneed) renderHelpMenu() (nextView gameView, quitGame bool) {
	var (
		status     statusBanner
		page       = 0
		totalPages = 1
	)

	nf.runMenuLoop(func(termWidth, termHeight int, rawInput string) bool {
		var snap player.Snapshot
		if nf.Player != nil {
			snap = nf.Player.Snapshot()
		}
		statusMsg := status.Get()
		var frame string
		frame, totalPages = nf.Theme.FormatHelpMenu(Version, termWidth, termHeight, page, statusMsg, snap)
		nf.Renderer.RenderFrame(frame)

		if rawInput == "" {
			return false
		}

		choice, quit := nf.processInputString(rawInput)
		if quit {
			quitGame = true
			return true
		}
		if choice == "q" {
			status.SetWithDuration(nf.Theme.Hint.Sprint("Press 'a' to confirm quit (qa), or any other key to cancel."), 6*time.Second)
			return false
		}
		if rawInput == "\x1b" || strings.EqualFold(choice, "l") || strings.EqualFold(choice, "esc") || strings.EqualFold(choice, "b") {
			nextView = viewLogs
			return true
		}

		// Pagination controls (N/P, arrows, < / >)
		switch {
		case strings.EqualFold(choice, "n") || choice == ">" || rawInput == "\x1b[C" || rawInput == "\x1b[B":
			if totalPages <= 1 {
				status.Set(nf.Theme.Hint.Sprint("Only 1 page available."))
			} else if page < totalPages-1 {
				page++
				status.Clear()
			} else {
				status.Set(nf.Theme.Hint.Sprint("Already on the last page."))
			}
			return false
		case strings.EqualFold(choice, "p") || choice == "<" || rawInput == "\x1b[D" || rawInput == "\x1b[A":
			if totalPages <= 1 {
				status.Set(nf.Theme.Hint.Sprint("Only 1 page available."))
			} else if page > 0 {
				page--
				status.Clear()
			} else {
				status.Set(nf.Theme.Hint.Sprint("Already on the first page."))
			}
			return false
		}

		if totalPages > 1 {
			status.Set(nf.Theme.Hint.Sprint("Press [N/P] to turn pages, or [Esc] Back to Logs."))
		} else {
			status.Set(nf.Theme.Hint.Sprint("Press [Esc] Back to Logs."))
		}
		return false
	}, 150*time.Millisecond)

	return nextView, quitGame
}

// =====================================================================
// PET COMPANIONS MENU
// =====================================================================

func nextPetTab(cur ui.PetMenuTab, hasAbyssal bool) ui.PetMenuTab {
	var order []ui.PetMenuTab
	if hasAbyssal {
		order = []ui.PetMenuTab{ui.TabPetRoster, ui.TabPetUpgrades, ui.TabPetAbyssal}
	} else {
		order = []ui.PetMenuTab{ui.TabPetRoster, ui.TabPetUpgrades}
	}
	for i, t := range order {
		if t == cur {
			return order[(i+1)%len(order)]
		}
	}
	return ui.TabPetRoster
}

func (nf *Sneed) renderPetMenu() (nextView gameView, quitGame bool) {
	var (
		status             statusBanner
		activeTab          = ui.TabPetRoster
		selectedPetIdx     = 0
		selectedUpgradeIdx = 0
		selectedAbyssalIdx = 0
	)

	nf.runMenuLoop(func(termWidth, termHeight int, rawInput string) bool {
		snap := nf.Player.Snapshot()
		allPets := nf.Cache.Pets.All()
		totalEnemies := len(nf.Cache.Enemies.All())
		bestiaryPct := snap.BestiaryCompletionPct(totalEnemies)
		hasAbyssal := snap.IsEquippedPetMaxed()

		if activeTab == ui.TabPetAbyssal && !hasAbyssal {
			activeTab = ui.TabPetRoster
		}

		statusMsg := status.Get()
		var frame string
		switch activeTab {
		case ui.TabPetRoster:
			frame = nf.Theme.FormatPetMenu(Version, termWidth, statusMsg, snap, allPets, bestiaryPct, selectedPetIdx, termHeight)
		case ui.TabPetUpgrades:
			frame = nf.Theme.FormatPetUpgradesMenu(Version, termWidth, statusMsg, snap, selectedUpgradeIdx, termHeight)
		case ui.TabPetAbyssal:
			frame = nf.Theme.FormatPetAbyssalMenu(Version, termWidth, statusMsg, snap, selectedAbyssalIdx, termHeight)
		}
		nf.Renderer.RenderFrame(frame)

		if rawInput == "" {
			return false
		}

		// Tab switching via Tab key (\t)
		if rawInput == "\t" || strings.EqualFold(rawInput, "tab") {
			activeTab = nextPetTab(activeTab, hasAbyssal)
			status.Clear()
			return false
		}

		// Mouse click
		if _, row, isClick := renderer.ParseMouseClick(rawInput); isClick {
			tabRow := 9
			if termHeight < 32 && termHeight > 0 {
				tabRow = 3
			}
			if row >= tabRow-1 && row <= tabRow+1 {
				activeTab = nextPetTab(activeTab, hasAbyssal)
				status.Clear()
				return false
			}
		}

		switch activeTab {
		case ui.TabPetRoster:
			maxPetIdx := len(allPets) - 1
			if rawInput == "\x1b[A" || rawInput == "\x1bOA" || strings.EqualFold(rawInput, "k") {
				selectedPetIdx = max(0, selectedPetIdx-1)
				return false
			}
			if rawInput == "\x1b[B" || rawInput == "\x1bOB" || strings.EqualFold(rawInput, "j") {
				selectedPetIdx = min(maxPetIdx, selectedPetIdx+1)
				return false
			}
			if strings.EqualFold(rawInput, "n") || rawInput == ">" || rawInput == "." {
				selectedPetIdx = nf.Theme.StepPage(selectedPetIdx, 1, maxPetIdx)
				return false
			}
			if strings.EqualFold(rawInput, "p") || rawInput == "<" || rawInput == "," {
				selectedPetIdx = nf.Theme.StepPage(selectedPetIdx, -1, maxPetIdx)
				return false
			}
			if rawInput == "\r" || rawInput == "\n" {
				if selectedPetIdx >= 0 && selectedPetIdx < len(allPets) {
					targetPet := allPets[selectedPetIdx]
					if snap.EquippedPet == targetPet.ID {
						ok, msg := nf.Player.UnequipPet()
						if ok {
							status.Set(nf.Theme.Notify.Sprintf("✔ Unequipped %s.", targetPet.Name))
						} else {
							status.Set(nf.Theme.Error.Sprint("✖ " + msg))
						}
					} else {
						ok, msg := nf.Player.EquipPet(targetPet.ID, bestiaryPct)
						if ok {
							status.Set(nf.Theme.Success.Sprint("✔ " + msg))
						} else {
							status.Set(nf.Theme.Error.Sprint("✖ " + msg))
						}
					}
				}
				return false
			}

		case ui.TabPetUpgrades:
			maxPetUpgradeIdx := len(pet.AllPetUpgradeTypes) + 2 - 1
			if rawInput == "\x1b[A" || rawInput == "\x1bOA" || strings.EqualFold(rawInput, "k") {
				selectedUpgradeIdx = max(0, selectedUpgradeIdx-1)
				return false
			}
			if rawInput == "\x1b[B" || rawInput == "\x1bOB" || strings.EqualFold(rawInput, "j") {
				selectedUpgradeIdx = min(maxPetUpgradeIdx, selectedUpgradeIdx+1)
				return false
			}
			if strings.EqualFold(rawInput, "n") || rawInput == ">" || rawInput == "." {
				selectedUpgradeIdx = nf.Theme.StepPage(selectedUpgradeIdx, 1, maxPetUpgradeIdx)
				return false
			}
			if strings.EqualFold(rawInput, "p") || rawInput == "<" || rawInput == "," {
				selectedUpgradeIdx = nf.Theme.StepPage(selectedUpgradeIdx, -1, maxPetUpgradeIdx)
				return false
			}
			if rawInput == "\x1b[C" || rawInput == "\x1bOC" || rawInput == "\r" || rawInput == "\n" || strings.EqualFold(rawInput, "d") {
				baseCasinoIdx := len(pet.AllPetUpgradeTypes)
				switch {
				case selectedUpgradeIdx >= 0 && selectedUpgradeIdx < baseCasinoIdx:
					ok, msg := nf.Player.BuyPetUpgrade(pet.AllPetUpgradeTypes[selectedUpgradeIdx])
					if ok {
						status.Set(nf.Theme.Success.Sprint("✔ " + msg))
					} else {
						status.Set(nf.Theme.Error.Sprint("✖ " + msg))
					}
				case selectedUpgradeIdx == baseCasinoIdx:
					res, err := nf.Player.RedeemPetTicket()
					if err != nil {
						status.Set(nf.Theme.Error.Sprint("✖ " + res.Message))
					} else if res.NumUpgrades > 0 {
						status.SetWithDuration(nf.Theme.Success.Sprint("★ "+res.Message), 6*time.Second)
					} else {
						status.SetWithDuration(nf.Theme.Hint.Sprint("🎟️ "+res.Message), 4*time.Second)
					}
				case selectedUpgradeIdx == baseCasinoIdx+1:
					results, err := nf.Player.RedeemPetTickets(5)
					if err != nil {
						status.Set(nf.Theme.Error.Sprint("✖ " + err.Error()))
					} else {
						totalUpgrades := 0
						for _, r := range results {
							totalUpgrades += r.NumUpgrades
						}
						status.SetWithDuration(nf.Theme.Success.Sprintf("★ Rolled 5 tickets! Granted %d companion empowerments.", totalUpgrades), 6*time.Second)
					}
				}
				return false
			}

		case ui.TabPetAbyssal:
			maxPetAbyssalIdx := len(pet.AllPetPrestigeUpgradeTypes) + 3 - 1
			if rawInput == "\x1b[A" || rawInput == "\x1bOA" || strings.EqualFold(rawInput, "k") {
				selectedAbyssalIdx = max(0, selectedAbyssalIdx-1)
				return false
			}
			if rawInput == "\x1b[B" || rawInput == "\x1bOB" || strings.EqualFold(rawInput, "j") {
				selectedAbyssalIdx = min(maxPetAbyssalIdx, selectedAbyssalIdx+1)
				return false
			}
			if strings.EqualFold(rawInput, "n") || rawInput == ">" || rawInput == "." {
				selectedAbyssalIdx = nf.Theme.StepPage(selectedAbyssalIdx, 1, maxPetAbyssalIdx)
				return false
			}
			if strings.EqualFold(rawInput, "p") || rawInput == "<" || rawInput == "," {
				selectedAbyssalIdx = nf.Theme.StepPage(selectedAbyssalIdx, -1, maxPetAbyssalIdx)
				return false
			}
			if rawInput == "\x1b[C" || rawInput == "\x1bOC" || rawInput == "\r" || rawInput == "\n" || strings.EqualFold(rawInput, "d") {
				smeltIdx := len(pet.AllPetPrestigeUpgradeTypes)
				switch {
				case selectedAbyssalIdx < smeltIdx:
					ok, msg := nf.Player.BuyPetPrestigeUpgrade(pet.AllPetPrestigeUpgradeTypes[selectedAbyssalIdx])
					if ok {
						status.Set(nf.Theme.Success.Sprint("✔ " + msg))
					} else {
						status.Set(nf.Theme.Error.Sprint("✖ " + msg))
					}
				case selectedAbyssalIdx == smeltIdx:
					crystals, msg := nf.Player.SmeltHalfCompanionCrystalsToNightCrystals()
					if crystals > 0 {
						status.SetWithDuration(nf.Theme.Success.Sprint("★ "+msg), 6*time.Second)
					} else {
						status.Set(nf.Theme.Error.Sprint("✖ " + msg))
					}
				case selectedAbyssalIdx == smeltIdx+1:
					res, err := nf.Player.RedeemPetTicket()
					if err != nil {
						status.Set(nf.Theme.Error.Sprint("✖ " + res.Message))
					} else if res.Success {
						status.SetWithDuration(nf.Theme.Success.Sprint("★ "+res.Message), 6*time.Second)
					} else {
						status.SetWithDuration(nf.Theme.Hint.Sprint("🔮 "+res.Message), 4*time.Second)
					}
				case selectedAbyssalIdx == smeltIdx+2:
					res := nf.Player.RollAllPetPrestigeTickets()
					if res.Success {
						status.SetWithDuration(nf.Theme.Success.Sprint("★ "+res.Message), 8*time.Second)
					} else {
						status.SetWithDuration(nf.Theme.Hint.Sprint("🔮 "+res.Message), 5*time.Second)
					}
				}
				return false
			}
		}

		choice, quit := nf.processInputString(rawInput)
		if quit {
			quitGame = true
			return true
		}
		if choice == "q" {
			status.SetWithDuration(nf.Theme.Hint.Sprint("Press 'a' to confirm quit (qa), or any other key to cancel."), 6*time.Second)
			return false
		}
		if rawInput == "\x1b" || strings.EqualFold(choice, "l") || strings.EqualFold(choice, "esc") || strings.EqualFold(choice, "b") {
			nextView = viewLogs
			return true
		}

		status.Set(nf.Theme.Error.Sprint("Invalid selection. Use [↑/↓] select, [Enter] action, or [Esc] Back to Logs."))
		return false
	}, 150*time.Millisecond) // Tick every 150ms for smooth bottom indicator & live pet XP updates

	return nextView, quitGame
}

// =====================================================================
// VISUALIZER MENU
// =====================================================================

func (nf *Sneed) renderVisualizerMenu() (nextView gameView, quitGame bool) {
	var status statusBanner

	nf.runMenuLoop(func(termWidth, termHeight int, rawInput string) bool {
		// Non-blockingly drain pending combat logs to feed the visualizer
		for {
			select {
			case evt := <-nf.Manager.LogChan:
				if nf.Visualizer != nil {
					nf.Visualizer.ProcessEvent(evt)
				}
			default:
				goto Drained
			}
		}
	Drained:

		if nf.Visualizer != nil {
			nf.Visualizer.Tick()
		}

		pSnap := nf.Player.Snapshot()
		var activeEnemySnap *enemy.Snapshot
		if ae := nf.Manager.ActiveEnemy(); ae != nil {
			eSnap := ae.Snapshot()
			activeEnemySnap = &eSnap
		}

		statusMsg := status.Get()
		frame := nf.Theme.FormatVisualizerMenu(Version, termWidth, termHeight, statusMsg, nf.Visualizer, pSnap, activeEnemySnap)
		nf.Renderer.RenderFrame(frame)

		if rawInput == "" {
			return false
		}

		choice, quit := nf.processInputString(rawInput)
		if quit {
			quitGame = true
			return true
		}
		if choice == "q" {
			return false
		}

		// M or V: Cycle Visual Mode (Full Bars, Top Line, Peak-Hold EQ, Mirrored Wave)
		if strings.EqualFold(choice, "m") || strings.EqualFold(choice, "v") {
			if nf.Visualizer != nil {
				modeName := nf.Visualizer.CycleMode()
				status.Set(nf.Theme.Success.Sprintf("✔ Visual Mode set to: %s", modeName))
			}
			return false
		}

		// G: Cycle Glyph Style
		if strings.EqualFold(choice, "g") {
			if nf.Visualizer != nil {
				styleName := nf.Visualizer.CycleGlyphStyle()
				status.Set(nf.Theme.Success.Sprintf("✔ Glyph Style set to: %s", styleName))
			}
			return false
		}

		// S: Cycle Wave Speed / Sensitivity
		if strings.EqualFold(choice, "s") {
			if nf.Visualizer != nil {
				speedName := nf.Visualizer.CycleSpeedPreset()
				status.Set(nf.Theme.Success.Sprintf("✔ Wave Speed set to: %s", speedName))
			}
			return false
		}

		// R: Reset visualizer
		if strings.EqualFold(choice, "r") {
			if nf.Visualizer != nil {
				nf.Visualizer.Reset()
				status.Set(nf.Theme.Success.Sprint("✔ Clash Visualizer reset!"))
			}
			return false
		}

		// Esc, L, B: Return to Logs
		if rawInput == "\x1b" || strings.EqualFold(choice, "l") || strings.EqualFold(choice, "esc") || strings.EqualFold(choice, "b") {
			nextView = viewLogs
			return true
		}

		// Flat universal navigation
		if strings.EqualFold(choice, "u") {
			nextView = viewUpgrades
			return true
		}
		if strings.EqualFold(choice, "z") {
			nextView = viewZones
			return true
		}
		if strings.EqualFold(choice, "p") {
			nextView = viewPets
			return true
		}
		if strings.EqualFold(choice, "c") {
			nextView = viewThemes
			return true
		}
		if strings.EqualFold(choice, "h") || choice == "?" {
			nextView = viewHelp
			return true
		}
		if strings.EqualFold(choice, "t") {
			nextView = viewCovertTop
			return true
		}

		status.Set(nf.Theme.Error.Sprint("Invalid selection. Press [M] Visual Mode, [G] Glyph Style, [S] Wave Speed, [R] Reset, or [Esc] Back."))
		return false
	}, 100*time.Millisecond) // Tick at 100ms (10 FPS) for smooth wave animation

	return nextView, quitGame
}



