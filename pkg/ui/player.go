package ui

import (
	"strings"
)

// FormatCharacterSelectionMenu returns a formatted string block of the character selection menu
func (t *Theme) FormatCharacterSelectionMenu(version string, termWidth int, statusMsg string) string {
	labels := []string{"Play", "Quit"}
	keys := []string{"P", "Q"}

	var sb LineBuilder

	sb.WriteLine(t.formatASCIIBlockCenter(sneedBotLogo(), termWidth))
	sb.WriteByte('\n')
	sb.WriteLine(t.formatTextCenter(t.FormatRainbow(version), termWidth))
	sb.WriteByte('\n')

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
