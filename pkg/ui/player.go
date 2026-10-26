// player.go formats the character selection and save slot management screens,
// displaying slot summaries, character levels, playtime, and corruption alerts.

package ui

import (
	"strconv"
	"strings"
	"time"

	"sneeder/pkg/renderer"
	"sneeder/pkg/save"
)

// FormatCharacterSelectionMenu returns a formatted string block of the character selection menu
func (t *Theme) FormatCharacterSelectionMenu(slots []save.SaveSlotPreview, version string, termWidth int, statusMsg string, isCreating ...bool) string {
	labels := []string{"Play", "Delete", "Dir", "Theme", "Quit"}
	keys := []string{"#", "D", "O", "C", "qa"}

	var sb LineBuilder

	sb.WriteLine(t.formatASCIIBlockCenter(sneedBotLogo(), termWidth))
	sb.WriteByte('\n')
	sb.WriteLine(t.formatTextCenter(t.FormatRainbow(version), termWidth))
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

	boxWidth := min(termWidth-4, 104)
	if termWidth < 88 {
		boxWidth = min(termWidth-4, 84)
	}
	if boxWidth < 24 {
		boxWidth = termWidth
	}

	var slotLines []string
	for i, slot := range slots {
		var line string
		if slot.Exists {
			slotLabel := t.OpenBracket + t.ID.Sprint(slot.Slot) + t.CloseBracket
			if slot.IsLocked {
				paddedName := padRight(slot.Name, 16)
				slotNameLabel := t.TextBold.Sprintf("%s (Lvl %d)", paddedName, slot.Level)
				line = slotLabel + " " + slotNameLabel + " " + t.Error.Sprintf("🔒 [IN USE - PID %d]", slot.LockPID)
			} else if slot.IsCorrupt {
				line = slotLabel + " " + t.Error.Sprint("[ CORRUPT / TAMPERED SAVE ]")
			} else {
				// 1. Pad name visually to 16 columns (CJK characters count as 2 columns each)
				namePad := 16
				if boxWidth >= 96 {
					namePad = 20
				}
				paddedName := padRight(slot.Name, namePad)

				// 2. Format name label
				slotNameLabel := t.TextBold.Sprintf("%s (Lvl %d)", paddedName, slot.Level)
				timeLabel := t.Hint.Sprint(slot.TimePlayed.Round(time.Second).String())

				if boxWidth >= 96 && slot.Silver > 0 {
					silverLabel := t.SilverBold.Sprintf("🪙 %d Silver", slot.Silver)
					line = slotLabel + " " + slotNameLabel + "    " + timeLabel + "    " + silverLabel
				} else {
					line = slotLabel + " " + slotNameLabel + " " + timeLabel
				}
			}
		} else {
			if slot.IsLocked {
				line = t.FormatRainbow("["+strconv.Itoa(slot.Slot)+"] ") + t.Error.Sprintf("🔒 [IN USE - PID %d]", slot.LockPID)
			} else {
				line = t.FormatRainbow("[" + strconv.Itoa(slot.Slot) + "] [ EMPTY SLOT ]")
			}
		}
		slotLines = append(slotLines, "  "+line)
		if i < len(slots)-1 {
			slotLines = append(slotLines, "")
		}
	}

	card := t.FrameBlock("🎮 Save Slots & Characters", slotLines, boxWidth, len(slotLines)+2, t.YellowBold)
	for _, l := range card {
		sb.WriteLine(t.formatTextCenter(l, termWidth))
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
