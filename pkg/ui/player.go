// player.go formats the character selection and save slot management screens,
// displaying slot summaries, character levels, playtime, and corruption alerts.

package ui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"sneeder/pkg/renderer"
	"sneeder/pkg/save"
)

// FormatCharacterSelectionMenu returns a formatted string block of the character selection menu
func (t *Theme) FormatCharacterSelectionMenu(slots []save.SaveSlotPreview, version string, termWidth int, statusMsg string, isCreating ...bool) string {
	labels := []string{"Play", "Test Hero", "Delete", "Dir", "Theme", "Quit"}
	keys := []string{"#", "T", "D", "O", "C", "qa"}

	var sb LineBuilder

	sb.WriteLine(t.formatASCIIBlockCenter(sneedBotLogo(), termWidth))
	sb.WriteByte('\n')
	tagline := t.FormatRainbow(version) + "  " + t.Grey.Sprint("•") + "  " + t.Hint.Sprint("⚔️ Asynchronous Idle Dungeon Crawler")
	sb.WriteLine(t.formatTextCenter(tagline, termWidth))
	sb.WriteByte('\n')
	sb.WriteLine(t.formatRainbowHeader("Choose Slot", termWidth))

	if t.SaveDir != "" {
		displayPath := save.CollapseHomePath(t.SaveDir)
		saveDirHint := "📁 Saves: " + displayPath
		if renderer.VisibleLen(saveDirHint) > termWidth-4 && termWidth > 20 {
			saveDirHint = renderer.TruncateVisible(saveDirHint, termWidth-4)
		}
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint(saveDirHint), termWidth))
	}

	useSideBySide := termWidth >= 104
	var boxWidth int
	var cardAWidth, cardBWidth int
	if useSideBySide {
		totalSideWidth := min(termWidth-4, 144+max(0, termWidth-144)/3)
		if totalSideWidth < 100 {
			totalSideWidth = 100
		}
		// Allocate cardB (Realm Intel & Features): 52-56 columns gives generous margins without dead space
		cardBWidth = 52
		if totalSideWidth >= 132 {
			cardBWidth = 56
		} else if totalSideWidth >= 120 {
			cardBWidth = 54
		} else if totalSideWidth < 108 {
			cardBWidth = 50
		}
		cardAWidth = totalSideWidth - 2 - cardBWidth
		if cardAWidth > 88 {
			cardAWidth = 88
			totalSideWidth = cardAWidth + 2 + cardBWidth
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

	contentWidth := boxWidth - 6

	// Compute column widths across slots for clean tabular alignment
	namePad := 14
	timePad := 9
	for _, s := range slots {
		if s.Exists {
			if l := renderer.VisibleLen(s.Name); l > namePad {
				namePad = l
			}
			tStr := s.TimePlayed.Round(time.Second).String()
			if len(tStr) > timePad {
				timePad = len(tStr)
			}
		}
	}
	if contentWidth >= 68 && namePad < 18 {
		namePad = 18
	} else if contentWidth >= 58 && namePad < 16 {
		namePad = 16
	}
	if contentWidth >= 68 && timePad < 11 {
		timePad = 11
	} else if contentWidth >= 58 && timePad < 10 {
		timePad = 10
	}

	var slotLines []string
	for i, slot := range slots {
		var line string
		if slot.Exists {
			slotLabel := t.OpenBracket + t.ID.Sprint(slot.Slot) + t.CloseBracket
			if slot.IsLocked {
				paddedName := padRight(slot.Name, 14)
				slotNameLabel := t.TextBold.Sprintf("%s (Lvl %d)", paddedName, slot.Level)
				line = slotLabel + " " + slotNameLabel + " " + t.Error.Sprintf("🔒 [IN USE - PID %d]", slot.LockPID)
			} else if slot.IsCorrupt {
				line = slotLabel + " " + t.Error.Sprint("[ CORRUPT / TAMPERED SAVE ]")
			} else {
				paddedName := padRight(slot.Name, namePad)
				lvlStr := padRight(fmt.Sprintf("(Lvl %d)", slot.Level), 8)
				slotNameLabel := t.TextBold.Sprintf("%s %s", paddedName, lvlStr)

				// Time column padding for column alignment
				timeStr := slot.TimePlayed.Round(time.Second).String()
				timeLabel := t.Hint.Sprint(padRight(timeStr, timePad))

				var compLabel string
				pctRatio := slot.CompletionPct / 100.0
				if contentWidth >= 68 {
					miniBar := t.renderProgressBar(pctRatio, 10, t.YellowBold, t.Grey)
					compLabel = t.YellowBold.Sprintf("🏆 %5.1f%% [%s]", slot.CompletionPct, miniBar)
				} else if contentWidth >= 62 {
					miniBar := t.renderProgressBar(pctRatio, 8, t.YellowBold, t.Grey)
					compLabel = t.YellowBold.Sprintf("🏆 %5.1f%% [%s]", slot.CompletionPct, miniBar)
				} else if contentWidth >= 58 {
					miniBar := t.renderProgressBar(pctRatio, 6, t.YellowBold, t.Grey)
					compLabel = t.YellowBold.Sprintf("🏆 %5.1f%% [%s]", slot.CompletionPct, miniBar)
				} else if contentWidth >= 44 {
					compLabel = t.YellowBold.Sprintf("🏆 %5.1f%%", slot.CompletionPct)
				} else {
					compLabel = t.YellowBold.Sprintf("%.0f%%", slot.CompletionPct)
				}

				if contentWidth >= 44 {
					line = slotLabel + " " + slotNameLabel + "  " + timeLabel + "  " + compLabel
				} else {
					line = slotLabel + " " + slotNameLabel + " " + compLabel
				}
			}
		} else {
			if slot.IsLocked {
				line = t.FormatRainbow("["+strconv.Itoa(slot.Slot)+"] ") + t.Error.Sprintf("🔒 [IN USE - PID %d]", slot.LockPID)
			} else {
				emptyText := t.FormatRainbow("[" + strconv.Itoa(slot.Slot) + "] [ EMPTY SLOT ]")
				if contentWidth >= 40 {
					line = emptyText + " " + t.Grey.Sprint("✦ Ready for Adventure")
				} else {
					line = emptyText
				}
			}
		}
		slotLines = append(slotLines, "  "+line)
		if i < len(slots)-1 {
			slotLines = append(slotLines, "")
		}
	}

	if useSideBySide {
		intelLines := []string{
			t.TextBold.Sprint("⚔️  Combat") + "    " + t.Hint.Sprint("Non-blocking background battles"),
			"",
			t.TextBold.Sprint("🔮  Sorcery") + "   " + t.Hint.Sprint("4 Elements & 8 scaling spells"),
			"",
			t.TextBold.Sprint("🐾  Pets") + "      " + t.Hint.Sprint("6 companions via Bestiary unlocks"),
			"",
			t.TextBold.Sprint("⛏️  Forge") + "     " + t.Hint.Sprint("Smelt Iron ➔ Silver ➔ Gold"),
			"",
			t.TextBold.Sprint("📈  Mastery") + "   " + t.Hint.Sprint("8 world zones up to Level 99"),
			"",
			t.TextBold.Sprint("💡  Quick Tip") + " " + t.Hint.Sprint("Battles run while browsing menus"),
		}

		cardHeight := max(len(slotLines)+2, len(intelLines)+2)
		cardA := t.FrameBlock("🎮 Save Slots & Characters", slotLines, cardAWidth, cardHeight, t.YellowBold)
		cardB := t.FrameBlock("🌟 Realm Intel & Features", intelLines, cardBWidth, cardHeight, t.LightBlueBold)

		stitched := t.renderSideBySideCards(cardA, cardB, cardAWidth, cardBWidth, termWidth)
		for _, l := range stitched {
			sb.WriteLine(l)
		}
	} else {
		card := t.FrameBlock("🎮 Save Slots & Characters", slotLines, boxWidth, len(slotLines)+2, t.YellowBold)
		for _, l := range card {
			sb.WriteLine(t.formatTextCenter(l, termWidth))
		}
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("⚔️ Asynchronous Combat  •  🔮 Sorcery  •  🐾 Companions  •  🏆 Masteries"), termWidth))
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("💡 Tip: Background combat runs automatically even while browsing menus."), termWidth))
	}

	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(keys, labels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else {
		sb.WriteByte('\n')
	}

	if len(isCreating) > 0 && isCreating[0] {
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
