// player.go formats the character selection and save slot management screens,
// displaying arrow-focused slot summaries, detailed hovered slot analysis,
// character levels, playtime, and corruption alerts.

package ui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"sneeder/pkg/renderer"
	"sneeder/pkg/save"
)

// formatRelativeLastSaved formats a save timestamp into a concise human-readable label.
func formatRelativeLastSaved(t time.Time) string {
	if t.IsZero() {
		return "Unknown"
	}
	d := time.Since(t)
	if d < 0 {
		return "just now"
	}
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	case d < 7*24*time.Hour:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	default:
		return t.Format("Jan 02")
	}
}

// formatTwoColumnAnalysisRow packs a left and right metric cleanly into two aligned columns within innerWidth.
func formatTwoColumnAnalysisRow(left, right string, innerWidth int) string {
	if right == "" {
		return renderer.TruncateVisible(left, innerWidth)
	}
	colW := max(16, (innerWidth-2)/2)
	leftVis := renderer.VisibleLen(left)
	rightVis := renderer.VisibleLen(right)
	if leftVis+2+rightVis <= innerWidth {
		pad := max(2, colW-leftVis)
		if leftVis+pad+rightVis > innerWidth {
			pad = max(2, innerWidth-leftVis-rightVis)
		}
		return left + getSpaces(pad) + right
	}
	return renderer.TruncateVisible(left+"  "+right, innerWidth)
}

// trimAnalysisLines progressively trims Character Details lines so they fit within maxLines
// without leaving dangling blank spacers. When maxLines <= 0, all lines are returned unmodified.
func trimAnalysisLines(lines []string, hasEnterPrompt bool, maxLines int) []string {
	if maxLines <= 0 || len(lines) <= maxLines {
		return lines
	}

	out := append([]string(nil), lines...)

	// 1. First drop the trailing Enter action hint (already shown in the bottom footer bar)
	if hasEnterPrompt && len(out) > 0 {
		out = out[:len(out)-1]
		for len(out) > 0 && out[len(out)-1] == "" {
			out = out[:len(out)-1]
		}
	}
	if len(out) <= maxLines {
		return out
	}

	// 2. Compact internal blank spacer lines before dropping any data rows
	compacted := make([]string, 0, len(out))
	for _, l := range out {
		if l != "" {
			compacted = append(compacted, l)
		}
	}
	out = compacted
	if len(out) <= maxLines {
		return out
	}

	// 3. Cut off remaining overflow lines from the bottom
	out = out[:maxLines]
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return out
}

// buildSlotAnalysisCard builds the title and content lines for the hovered character details panel.
func (t *Theme) buildSlotAnalysisCard(slot *save.SaveSlotPreview, innerWidth, maxLines int) (string, []string) {
	const title = "🔍 Character Details"
	if slot == nil {
		return title, trimAnalysisLines([]string{
			t.Hint.Sprint("No save slots available."),
		}, false, maxLines)
	}

	wrapW := max(18, innerWidth-2)

	// Case 1: Empty slot locked by another process
	if !slot.Exists && slot.IsLocked {
		lines := []string{
			t.Error.Sprintf("%sSlot %d — Locked (PID %d)", padIcon("🔒"), slot.Slot, slot.LockPID),
			"",
		}
		for _, wl := range wrapWords("This slot is currently locked by another running sneedBot instance.", wrapW) {
			lines = append(lines, t.Hint.Sprint(wl))
		}
		lines = append(lines, "")
		for _, wl := range wrapWords("Close the other session to create a hero in this slot.", wrapW) {
			lines = append(lines, t.Hint.Sprint(wl))
		}
		return title, trimAnalysisLines(lines, false, maxLines)
	}

	// Case 2: Empty slot ready for new character creation
	if !slot.Exists {
		lines := []string{
			t.GoldBold.Sprintf("✦ Slot %d — Empty Slot", slot.Slot),
			t.Hint.Sprint("Ready to begin a new dungeon expedition."),
			"",
			t.TextBold.Sprint(padIcon("🗺️")+"Start:") + " " + t.LightBlueBold.Sprint("Prospering Grounds"),
			t.TextBold.Sprint(padIcon("⚔️")+"Base:") + "  " + t.GreenBold.Sprint("100 HP") + "  " + t.Grey.Sprint("•") + "  " + t.Combat.Sprint("15 Atk (5.0s)"),
			"",
			t.Success.Sprint("► Press [Enter] to create a new hero"),
			t.Hint.Sprint("  Or press [T] to spawn a Maxed Test Hero"),
		}
		return title, trimAnalysisLines(lines, false, maxLines)
	}

	// Case 3: Corrupt / tampered save file
	if slot.IsCorrupt {
		lines := []string{
			t.Error.Sprintf("%sSlot %d — Corrupt / Tampered", padIcon("⚠️"), slot.Slot),
			"",
		}
		for _, wl := range wrapWords("Checksum verification failed or the save file is unreadable.", wrapW) {
			lines = append(lines, t.Hint.Sprint(wl))
		}
		for _, wl := range wrapWords("No valid .bak backup was found for automatic recovery.", wrapW) {
			lines = append(lines, t.Hint.Sprint(wl))
		}
		lines = append(lines, "", t.YellowBold.Sprint("► Press [D] to delete and reset this slot"))
		return title, trimAnalysisLines(lines, false, maxLines)
	}

	// Case 4: Existing healthy hero save (possibly locked by another instance)
	var lines []string

	// 1. Identity header
	identity := fmt.Sprintf("%s%s  %s  %s",
		padIcon("👤"),
		t.GoldBold.Sprint(slot.Name),
		t.Grey.Sprint("•"),
		t.TextBold.Sprintf("Lvl %d", slot.Level),
	)
	if slot.PrestigeUnlocked {
		withPrestige := identity + "  " + t.PurpleBold.Sprint("✨ Abyssal")
		if renderer.VisibleLen(withPrestige) <= innerWidth {
			identity = withPrestige
		}
	}
	lines = append(lines, renderer.TruncateVisible(identity, innerWidth))

	if slot.IsLocked {
		lines = append(lines, renderer.TruncateVisible(
			t.Error.Sprintf("%sIn use by another instance (PID %d)", padIcon("🔒"), slot.LockPID),
			innerWidth,
		))
	}
	if slot.HasBackup {
		lines = append(lines, renderer.TruncateVisible(
			t.YellowBold.Sprint("♻️  Auto-recoverable from valid .bak backup"),
			innerWidth,
		))
	}

	// 2. Location & Playtime
	if slot.CurrentZoneName != "" {
		zoneLine := padIcon("🗺️") + t.Hint.Sprint("Zone: ") + t.LightBlueBold.Sprint(slot.CurrentZoneName)
		if slot.CurrentZoneLevel > 0 {
			withMastery := zoneLine + t.Hint.Sprintf(" (M.%d)", slot.CurrentZoneLevel)
			if renderer.VisibleLen(withMastery) <= innerWidth {
				zoneLine = withMastery
			}
		}
		if slot.ZonesTotal > 0 {
			withCount := zoneLine + t.Hint.Sprintf(" [%d/%d]", slot.ZonesUnlocked, slot.ZonesTotal)
			if renderer.VisibleLen(withCount) <= innerWidth {
				zoneLine = withCount
			}
		}
		lines = append(lines, renderer.TruncateVisible(zoneLine, innerWidth))
	}

	playedStr := slot.TimePlayed.Round(time.Second).String()
	timeLine := padIcon("⏱️") + t.Hint.Sprint("Played: ") + t.Text.Sprint(playedStr)
	if !slot.LastSaved.IsZero() {
		savedStr := formatRelativeLastSaved(slot.LastSaved)
		fullTime := timeLine + "  " + t.Grey.Sprint("•") + "  " + t.Hint.Sprint("Saved: ") + t.Text.Sprint(savedStr)
		compactTime := padIcon("⏱️") + t.Text.Sprint(playedStr) + " " + t.Grey.Sprint("•") + " " + t.Hint.Sprint("Saved ") + t.Text.Sprint(savedStr)
		if renderer.VisibleLen(fullTime) <= innerWidth {
			timeLine = fullTime
		} else if renderer.VisibleLen(compactTime) <= innerWidth {
			timeLine = compactTime
		}
	}
	lines = append(lines, renderer.TruncateVisible(timeLine, innerWidth))

	// 3. Combat profile & loadout (when extended stats are populated)
	hasExtended := slot.MaxHP > 0 || slot.Hit > 0 || slot.EquippedPetName != "" || slot.EquippedSorceryName != ""
	if hasExtended {
		lines = append(lines, "")

		if slot.MaxHP > 0 || slot.Hit > 0 {
			hitStr := t.Combat.Sprintf("%s Atk", renderer.FormatCompactNumber(slot.Hit))
			if slot.Interval > 0 {
				hitStr += t.Hint.Sprintf(" (%.2fs)", slot.Interval.Seconds())
			}
			hpStr := t.GreenBold.Sprintf("%s HP", renderer.FormatCompactNumber(slot.MaxHP))
			combatLine := fmt.Sprintf("%s%s  %s  %s%s",
				padIcon("⚔️"), hitStr, t.Grey.Sprint("•"), padIcon("❤️"), hpStr)
			if renderer.VisibleLen(combatLine) > innerWidth {
				combatLine = fmt.Sprintf("%s%s • %s%s",
					padIcon("⚔️"),
					t.Combat.Sprintf("%s Atk", renderer.FormatCompactNumber(slot.Hit)),
					padIcon("❤️"),
					hpStr,
				)
			}
			lines = append(lines, renderer.TruncateVisible(combatLine, innerWidth))

			critPart := t.CritHit.Sprintf("Crit %.0f%% (x%.1f)", slot.CritChance*100.0, 1.0+slot.CritDamage)
			dblPart := t.DoubleHitBold.Sprintf("Dbl %.0f%%", slot.DoubleHit*100.0)
			secParts := []string{critPart, dblPart}
			if slot.Lifesteal > 0 {
				secParts = append(secParts, t.GreenBold.Sprintf("LS %.0f%%", slot.Lifesteal*100.0))
			}
			secLine := padIcon("💥") + strings.Join(secParts, "  "+t.Grey.Sprint("•")+"  ")
			if renderer.VisibleLen(secLine) > innerWidth {
				secLine = padIcon("💥") + strings.Join(secParts, " • ")
			}
			lines = append(lines, renderer.TruncateVisible(secLine, innerWidth))
		}

		petVal := t.Hint.Sprint("None")
		if slot.EquippedPetName != "" {
			petVal = t.PetBold.Sprintf("%s (Lvl %d)", slot.EquippedPetName, slot.EquippedPetLevel)
		}
		lines = append(lines, renderer.TruncateVisible(
			padIcon("🐾")+t.Hint.Sprint("Pet:   ")+petVal,
			innerWidth,
		))

		spellVal := t.Hint.Sprint("None")
		if slot.EquippedSorceryName != "" {
			prefix := ""
			if slot.EquippedSorceryIcon != "" {
				prefix = padIcon(slot.EquippedSorceryIcon)
			}
			spellVal = t.PurpleBold.Sprintf("%s%s (Lvl %d)", prefix, slot.EquippedSorceryName, slot.EquippedSorceryLevel)
		}
		lines = append(lines, renderer.TruncateVisible(
			padIcon("🔮")+t.Hint.Sprint("Spell: ")+spellVal,
			innerWidth,
		))

		// Treasury line
		var resParts []string
		resParts = append(resParts, t.IronBold.Sprintf("%s%s", padIcon("⛏️"), renderer.FormatCompactNumber(slot.Iron)))
		resParts = append(resParts, t.SilverBold.Sprintf("%s%s", padIcon("🪙"), renderer.FormatCompactNumber(slot.Silver)))
		resParts = append(resParts, t.GoldBold.Sprintf("%s%s", padIcon("👑"), renderer.FormatCompactNumber(slot.Gold)))
		resParts = append(resParts, t.TicketBold.Sprintf("%s%s", padIcon("🎟️"), renderer.FormatCompactNumber(slot.Ticket)))
		if slot.PrestigeUnlocked || slot.NightCrystal > 0 {
			resParts = append(resParts, t.PurpleBold.Sprintf("%s%s", padIcon("🔮"), renderer.FormatCompactNumber(slot.NightCrystal)))
		}
		resLine := padIcon("💰") + strings.Join(resParts, "  ")
		if renderer.VisibleLen(resLine) > innerWidth {
			resLine = padIcon("💰") + strings.Join(resParts, " ")
		}
		lines = append(lines, renderer.TruncateVisible(resLine, innerWidth))
	}

	// 4. Completion Breakdown
	lines = append(lines, "")
	barW := 10
	if innerWidth >= 52 {
		barW = 14
	} else if innerWidth < 40 {
		barW = 6
	}
	compBar := t.renderProgressBar(slot.CompletionPct/100.0, barW, t.YellowBold, t.Grey)
	compLine := fmt.Sprintf("%s%s", padIcon("🏆"), t.YellowBold.Sprintf("Completion: %5.1f%% [%s]", slot.CompletionPct, compBar))
	if renderer.VisibleLen(compLine) > innerWidth {
		compLine = fmt.Sprintf("%s%s", padIcon("🏆"), t.YellowBold.Sprintf("Total: %5.1f%% [%s]", slot.CompletionPct, compBar))
	}
	lines = append(lines, renderer.TruncateVisible(compLine, innerWidth))

	hasBreakdown := slot.BestiaryTotal > 0 || slot.UpgradesMax > 0 || slot.AchievementsMaxRanks > 0 || slot.PetsTotal > 0 || slot.SpellsTotal > 0
	if hasBreakdown {
		bestStr := t.Hint.Sprint("Bestiary: ") + t.TextBold.Sprintf("%d/%d", slot.BestiaryDiscovered, slot.BestiaryTotal)
		if innerWidth >= 50 {
			bestStr += t.Hint.Sprintf(" (%.0f%%)", slot.BestiaryPct)
		}
		upgStr := t.Hint.Sprint("Upgrades: ") + t.TextBold.Sprintf("%.1f%%", slot.UpgradesPct)
		lines = append(lines, formatTwoColumnAnalysisRow(bestStr, upgStr, innerWidth))

		petsStr := t.Hint.Sprint("Pets:     ") + t.TextBold.Sprintf("%d/%d", slot.PetsUnlocked, slot.PetsTotal)
		if innerWidth >= 50 {
			petsStr += t.Hint.Sprintf(" (%.0f%%)", slot.PetsPct)
		}
		sorcStr := t.Hint.Sprint("Sorcery:  ") + t.TextBold.Sprintf("%.1f%%", slot.SorceryPct)
		lines = append(lines, formatTwoColumnAnalysisRow(petsStr, sorcStr, innerWidth))

		achStr := t.Hint.Sprint("Achiev:   ") + t.TextBold.Sprintf("%.1f%%", slot.AchievementsPct)
		slainStr := t.Hint.Sprint("Slain:    ") + t.TextBold.Sprint(renderer.FormatCompactNumber(slot.TotalEnemiesDefeated))
		lines = append(lines, formatTwoColumnAnalysisRow(achStr, slainStr, innerWidth))
	}

	if slot.PrestigeUnlocked || slot.PrestigeUpgrades > 0 || slot.AbysmBestStreak > 0 {
		abyssLine := fmt.Sprintf("%s%s %s  %s  %s",
			padIcon("🌀"),
			t.PurpleBold.Sprint("Abyssal:"),
			t.Text.Sprintf("%d Upg", slot.PrestigeUpgrades),
			t.Grey.Sprint("•"),
			t.Hint.Sprintf("Best Streak %d", slot.AbysmBestStreak),
		)
		lines = append(lines, renderer.TruncateVisible(abyssLine, innerWidth))
	}

	hasEnterPrompt := false
	if !slot.IsLocked {
		hasEnterPrompt = true
		lines = append(lines, "")
		enterPrompt := t.Success.Sprintf("► Press [Enter] to play %s", slot.Name)
		if renderer.VisibleLen(enterPrompt) > innerWidth {
			enterPrompt = t.Success.Sprint("► Press [Enter] to play")
		}
		lines = append(lines, renderer.TruncateVisible(enterPrompt, innerWidth))
	}

	return title, trimAnalysisLines(lines, hasEnterPrompt, maxLines)
}

// buildSlotDisplayLines formats individual slot rows and compacts/windows them to fit within maxLines
// while guaranteeing the focused slot stays visible.
func buildSlotDisplayLines(rawRows []string, selectedIdx, maxLines int) []string {
	if len(rawRows) == 0 {
		return nil
	}

	// Prefer spaced rows when vertical space allows
	spacedLen := len(rawRows)*2 - 1
	if maxLines <= 0 || spacedLen <= maxLines {
		out := make([]string, 0, spacedLen)
		for i, r := range rawRows {
			out = append(out, r)
			if i < len(rawRows)-1 {
				out = append(out, "")
			}
		}
		return out
	}

	// Compact mode: drop blank lines between slots
	if len(rawRows) <= maxLines {
		return rawRows
	}

	// Very tight height: show a window around selectedIdx so focus is always visible
	start := 0
	if selectedIdx >= 0 {
		start = max(0, selectedIdx-maxLines/2)
		if start+maxLines > len(rawRows) {
			start = max(0, len(rawRows)-maxLines)
		}
	}
	end := min(len(rawRows), start+maxLines)
	return rawRows[start:end]
}

// FormatCharacterSelectionMenu returns a formatted string block of the character selection menu
// with interactive arrow focus and a height-aware hovered character details card.
// Optional args may include:
//   - int (1st): selectedIdx (0-based focused slot index, defaults to 0)
//   - int (2nd): termHeight (terminal row count for vertical fitting; 0 = unconstrained)
//   - bool (1st): isCreating (true when prompting for name or directory path)
//   - bool (2nd): isSettingDir (true when prompting for save directory path)
func (t *Theme) FormatCharacterSelectionMenu(slots []save.SaveSlotPreview, version string, termWidth int, statusMsg string, optArgs ...any) string {
	selectedIdx := 0
	termHeight := 0
	var intArgs []int
	var isCreating []bool
	for _, arg := range optArgs {
		switch v := arg.(type) {
		case int:
			intArgs = append(intArgs, v)
		case bool:
			isCreating = append(isCreating, v)
		}
	}
	if len(intArgs) > 0 {
		selectedIdx = intArgs[0]
	}
	if len(intArgs) > 1 {
		termHeight = intArgs[1]
	}
	if len(slots) == 0 {
		selectedIdx = -1
	} else {
		selectedIdx = max(0, min(len(slots)-1, selectedIdx))
	}

	keys := []string{"↑/↓", "Enter", "T", "D", "O", "C", "qa"}
	labels := []string{"Select", "Play", "Test Hero", "Delete", "Dir", "Theme", "Quit"}

	// Pre-render footer components so we know the exact vertical budget available for cards
	footerDelim := t.formatDelim(termWidth)
	footerMenu := t.formatTextCenter(t.menuRowFormatter(keys, labels, termWidth), termWidth)
	footerMenuLines := strings.Count(footerMenu, "\n") + 1

	var statusRendered string
	statusLines := 0
	if statusMsg != "" {
		statusRendered = t.FormatStatusMessage(statusMsg, termWidth)
		statusLines = strings.Count(statusRendered, "\n") + 1
	}

	promptActive := len(isCreating) > 0 && isCreating[0]
	promptLines := 0
	if promptActive {
		promptLines = 1
	}
	// Reserve 1 line for transient status messages so popping a banner never pushes borders offscreen
	reservedFooterLines := 2 + footerMenuLines + max(1, statusLines) + promptLines

	var sb LineBuilder

	// Omit the 6-line ASCII logo only on extremely short terminals (<20 rows)
	showLogo := termHeight <= 0 || termHeight >= 20
	headerLines := 0
	if showLogo {
		sb.WriteLine(t.formatASCIIBlockCenter(sneedBotLogo(), termWidth))
		headerLines += len(sneedBotLogoLines)
		sb.WriteByte('\n')
		headerLines++
	}
	tagline := t.FormatRainbow(version) + "  " + t.Grey.Sprint("•") + "  " + t.Hint.Sprint("⚔️ Asynchronous Idle Dungeon Crawler")
	sb.WriteLine(t.formatTextCenter(tagline, termWidth))
	headerLines++
	if termHeight <= 0 || termHeight >= 28 {
		sb.WriteByte('\n')
		headerLines++
	}
	sb.WriteLine(t.formatRainbowHeader("Choose Slot", termWidth))
	headerLines++

	if t.SaveDir != "" {
		displayPath := save.CollapseHomePath(t.SaveDir)
		saveDirHint := "📁 Saves: " + displayPath
		if renderer.VisibleLen(saveDirHint) > termWidth-4 && termWidth > 20 {
			saveDirHint = renderer.TruncateVisible(saveDirHint, termWidth-4)
		}
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint(saveDirHint), termWidth))
		headerLines++
	}

	useSideBySide := termWidth >= 104
	var boxWidth int
	var cardAWidth, cardBWidth int
	if useSideBySide {
		totalSideWidth := min(termWidth-4, 148+max(0, termWidth-148)/3)
		if totalSideWidth < 100 {
			totalSideWidth = 100
		}
		// Allocate cardB (Save Slot Analysis): 48-58 columns depending on available width
		cardBWidth = 48
		if totalSideWidth >= 136 {
			cardBWidth = 58
		} else if totalSideWidth >= 126 {
			cardBWidth = 56
		} else if totalSideWidth >= 118 {
			cardBWidth = 52
		} else if totalSideWidth >= 110 {
			cardBWidth = 50
		}
		cardAWidth = totalSideWidth - 2 - cardBWidth
		if cardAWidth > 88 {
			cardAWidth = 88
		}
		boxWidth = cardAWidth
	} else {
		boxWidth = min(termWidth-4, 88)
		if termWidth < 80 {
			boxWidth = min(termWidth-4, 76)
		}
		if boxWidth < 24 {
			boxWidth = termWidth
		}
	}

	innerWidthA := max(20, boxWidth-4)

	// Compute column widths across slots for clean tabular alignment without clipping
	maxSlotDigits := 1
	maxActualName := 0
	maxActualTime := 0
	for _, s := range slots {
		if d := len(strconv.Itoa(s.Slot)); d > maxSlotDigits {
			maxSlotDigits = d
		}
		if s.Exists && !s.IsCorrupt && !s.IsLocked {
			if l := renderer.VisibleLen(s.Name); l > maxActualName {
				maxActualName = l
			}
			tStr := s.TimePlayed.Round(time.Second).String()
			if len(tStr) > maxActualTime {
				maxActualTime = len(tStr)
			}
		}
	}
	prefixLen := 2 + (maxSlotDigits + 2) + 1 // cursor(2) + "[N]" + " "
	lvlPad := 8                              // "(Lvl 99)"

	namePad := max(maxActualName, 12)
	timePad := max(maxActualTime, 8)
	if innerWidthA >= 70 {
		namePad = max(namePad, 18)
		timePad = max(timePad, 11)
	} else if innerWidthA >= 62 {
		namePad = max(namePad, 16)
		timePad = max(timePad, 10)
	}

	// Select completion display mode and column spacing that strictly fits within innerWidthA
	// Bar visible width: "🏆 100.0% [" (11) + barW + "]" (1) -> 12 + barW (using emoji width 2 for 🏆)
	colSep := "  "
	compBarW := 0
	compFullPct := true
	baseRowLen := func(sepLen int) int {
		return prefixLen + namePad + 1 + lvlPad + sepLen + timePad + sepLen
	}
	switch {
	case baseRowLen(2)+22 <= innerWidthA:
		compBarW = 10
	case baseRowLen(2)+20 <= innerWidthA:
		compBarW = 8
	case baseRowLen(2)+18 <= innerWidthA:
		compBarW = 6
	case baseRowLen(1)+18 <= innerWidthA:
		colSep = " "
		compBarW = 6
	case baseRowLen(2)+10 <= innerWidthA:
		compBarW = 0
	case baseRowLen(1)+10 <= innerWidthA:
		colSep = " "
		compBarW = 0
	default:
		colSep = " "
		compBarW = 0
		// Shrink namePad toward actual max name if still tight
		availForName := innerWidthA - (prefixLen + 1 + lvlPad + 1 + timePad + 1 + 10)
		if availForName >= max(8, maxActualName) {
			namePad = availForName
		} else if availForName >= 8 {
			namePad = availForName
		} else {
			compFullPct = false
		}
	}

	var rawSlotRows []string
	for i, slot := range slots {
		isFocused := i == selectedIdx
		cursor := "  "
		if isFocused {
			cursor = t.GoldBold.Sprint("► ")
		}

		var line string
		if slot.Exists {
			slotLabel := t.OpenBracket + t.ID.Sprint(slot.Slot) + t.CloseBracket
			nameColor := t.TextBold
			if isFocused {
				nameColor = t.GoldBold
			}

			if slot.IsLocked {
				paddedName := padRight(slot.Name, min(14, max(8, innerWidthA-32)))
				slotNameLabel := nameColor.Sprintf("%s (Lvl %d)", paddedName, slot.Level)
				line = slotLabel + " " + slotNameLabel + " " + t.Error.Sprintf("🔒 [IN USE - PID %d]", slot.LockPID)
			} else if slot.IsCorrupt {
				line = slotLabel + " " + t.Error.Sprint("[ CORRUPT / TAMPERED SAVE ]")
			} else {
				dispName := slot.Name
				if renderer.VisibleLen(dispName) > namePad {
					dispName = renderer.TruncateVisible(dispName, namePad)
				}
				paddedName := padRight(dispName, namePad)
				lvlStr := padRight(fmt.Sprintf("(Lvl %d)", slot.Level), lvlPad)
				slotNameLabel := nameColor.Sprintf("%s %s", paddedName, lvlStr)

				// Time column padding for column alignment
				timeStr := slot.TimePlayed.Round(time.Second).String()
				timeLabel := t.Hint.Sprint(padRight(timeStr, timePad))

				var compLabel string
				pctRatio := slot.CompletionPct / 100.0
				switch {
				case compBarW > 0:
					miniBar := t.renderProgressBar(pctRatio, compBarW, t.YellowBold, t.Grey)
					compLabel = t.YellowBold.Sprintf("🏆 %5.1f%% [%s]", slot.CompletionPct, miniBar)
				case compFullPct:
					compLabel = t.YellowBold.Sprintf("🏆 %5.1f%%", slot.CompletionPct)
				default:
					compLabel = t.YellowBold.Sprintf("%.0f%%", slot.CompletionPct)
				}

				if compFullPct {
					line = slotLabel + " " + slotNameLabel + colSep + timeLabel + colSep + compLabel
				} else {
					line = slotLabel + " " + slotNameLabel + " " + compLabel
				}
			}
		} else {
			if slot.IsLocked {
				line = t.FormatRainbow("["+strconv.Itoa(slot.Slot)+"] ") + t.Error.Sprintf("🔒 [IN USE - PID %d]", slot.LockPID)
			} else {
				emptyText := t.FormatRainbow("[" + strconv.Itoa(slot.Slot) + "] [ EMPTY SLOT ]")
				if isFocused && innerWidthA >= 42 {
					line = emptyText + " " + t.GoldBold.Sprint("✦ Enter to Create")
				} else if innerWidthA >= 40 {
					line = emptyText + " " + t.Grey.Sprint("✦ Ready for Adventure")
				} else {
					line = emptyText
				}
			}
		}
		rawSlotRows = append(rawSlotRows, cursor+line)
	}

	var hoveredSlot *save.SaveSlotPreview
	if selectedIdx >= 0 && selectedIdx < len(slots) {
		hoveredSlot = &slots[selectedIdx]
	}

	availCardRows := 0 // 0 = unconstrained
	if termHeight > 0 {
		availCardRows = max(3, termHeight-headerLines-reservedFooterLines)
	}

	if useSideBySide {
		maxInnerRows := 0
		if availCardRows > 0 {
			maxInnerRows = max(1, availCardRows-2)
		}
		slotLines := buildSlotDisplayLines(rawSlotRows, selectedIdx, maxInnerRows)
		analysisTitle, analysisLines := t.buildSlotAnalysisCard(hoveredSlot, max(20, cardBWidth-4), maxInnerRows)

		cardHeight := max(len(slotLines)+2, len(analysisLines)+2)
		if availCardRows > 0 && cardHeight > availCardRows {
			cardHeight = availCardRows
		}
		cardA := t.FrameBlock("🎮 Save Slots", slotLines, cardAWidth, cardHeight, t.YellowBold)
		cardB := t.FrameBlock(analysisTitle, analysisLines, cardBWidth, cardHeight, t.LightBlueBold)

		stitched := t.renderSideBySideCards(cardA, cardB, cardAWidth, cardBWidth, termWidth)
		for _, l := range stitched {
			sb.WriteLine(l)
		}
	} else {
		maxSlotInner := 0
		if availCardRows > 0 {
			// Leave room for the details card below whenever possible
			if availCardRows >= 7 {
				maxSlotInner = max(1, min(len(rawSlotRows)*2-1, availCardRows-5))
			} else {
				maxSlotInner = max(1, availCardRows-2)
			}
		}
		slotLines := buildSlotDisplayLines(rawSlotRows, selectedIdx, maxSlotInner)
		cardAHeight := len(slotLines) + 2
		cardA := t.FrameBlock("🎮 Save Slots", slotLines, boxWidth, cardAHeight, t.YellowBold)
		for _, l := range cardA {
			sb.WriteLine(t.formatTextCenter(l, termWidth))
		}

		maxDetailInner := 0
		showDetailCard := true
		if availCardRows > 0 {
			remRows := availCardRows - cardAHeight
			if remRows >= 3 {
				maxDetailInner = remRows - 2
			} else {
				showDetailCard = false
			}
		}
		if showDetailCard {
			analysisTitle, analysisLines := t.buildSlotAnalysisCard(hoveredSlot, max(20, boxWidth-4), maxDetailInner)
			cardB := t.FrameBlock(analysisTitle, analysisLines, boxWidth, len(analysisLines)+2, t.LightBlueBold)
			for _, l := range cardB {
				sb.WriteLine(t.formatTextCenter(l, termWidth))
			}
		}
	}

	sb.WriteLine(footerDelim)
	sb.WriteLine(footerMenu)
	sb.WriteLine(footerDelim)

	if statusRendered != "" {
		sb.WriteLine(statusRendered)
	} else {
		sb.WriteByte('\n')
	}

	if promptActive {
		promptLabel := "Name"
		if len(isCreating) > 1 && isCreating[1] {
			promptLabel = "Path"
		}
		sb.WriteString(t.inputFormatter(promptLabel))
	} else {
		sb.WriteByte('\n')
	}

	return strings.TrimRight(sb.String(), "\r\n")
}
