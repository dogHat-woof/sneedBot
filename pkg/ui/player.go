package ui

import (
	"strconv"
	"strings"
	"time"

	"sneeder/pkg/save"
)

// FormatCharacterSelectionMenu returns a formatted string block of the character selection menu
func (t *Theme) FormatCharacterSelectionMenu(slots []save.SaveSlotPreview, version string, termWidth int, statusMsg string) string {
	labels := []string{"Play", "Delete", "Quit"}
	keys := []string{"#", "D", "Q"}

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
			slotNameLabel := t.TextBold.Sprintf("%-24s (Lvl %d)", slot.Name, slot.Level)
			timeLabel := t.Hint.Sprint(slot.TimePlayed.Round(time.Second).String())

			line = slotLabel + " " + slotNameLabel + " " + timeLabel
		} else {
			line = t.FormatRainbow("[" + strconv.Itoa(slot.Slot) + "] [ EMPTY SLOT ]")
		}
		sb.WriteLine(leftIndent + line)
	}

	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(keys, labels), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.formatTextCenter(statusMsg, termWidth))
	} else {
		sb.WriteByte('\n')
	}
	sb.WriteString(t.inputFormatter(">>"))

	return strings.TrimRight(sb.String(), "\r\n")
}
