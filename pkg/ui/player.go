// player.go formats the character selection and save slot management screens,
// displaying slot summaries, character levels, playtime, and corruption alerts.

package ui

import (
	"strconv"
	"strings"
	"time"

	"sneeder/pkg/save"
)

// FormatCharacterSelectionMenu returns a formatted string block of the character selection menu
func (t *Theme) FormatCharacterSelectionMenu(slots []save.SaveSlotPreview, version string, termWidth int, statusMsg string) string {
	labels := []string{"Play", "Delete", "Theme", "Quit"}
	keys := []string{"#", "D", "C", "qa"}

	var sb LineBuilder

	sb.WriteLine(t.formatASCIIBlockCenter(sneedBotLogo(), termWidth))
	sb.WriteByte('\n')
	sb.WriteLine(t.formatTextCenter(t.FormatRainbow(version), termWidth))
	sb.WriteByte('\n')
	sb.WriteLine(t.formatRainbowHeader("Choose Slot", termWidth))

	maxBlockWidth := len("[0] SneedingSneedingSneedingSneeding (lvl 999)")

	leftPaddingLen := max(0, (termWidth-maxBlockWidth)/2)
	leftIndent := strings.Repeat(" ", leftPaddingLen)

	for _, slot := range slots {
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
				paddedName := padRight(slot.Name, 16)

				// 2. Format name label
				slotNameLabel := t.TextBold.Sprintf("%s (Lvl %d)", paddedName, slot.Level)
				timeLabel := t.Hint.Sprint(slot.TimePlayed.Round(time.Second).String())

				line = slotLabel + " " + slotNameLabel + " " + timeLabel
			}
		} else {
			if slot.IsLocked {
				line = t.FormatRainbow("["+strconv.Itoa(slot.Slot)+"] ") + t.Error.Sprintf("🔒 [IN USE - PID %d]", slot.LockPID)
			} else {
				line = t.FormatRainbow("[" + strconv.Itoa(slot.Slot) + "] [ EMPTY SLOT ]")
			}
		}
		sb.WriteLine(leftIndent + line)
	}

	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(keys, labels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else {
		sb.WriteByte('\n')
	}
	sb.WriteString(t.inputFormatter(">>"))

	return strings.TrimRight(sb.String(), "\r\n")
}
