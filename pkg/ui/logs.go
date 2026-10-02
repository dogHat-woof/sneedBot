package ui

import "strings"

// FormatLogViewerMenu returns a formatted block padded to fit the terminal height exactly.
func (t *Theme) FormatLogViewerMenu(version string, termWidth int, logs []string, maxLogs int) string {
	labels := []string{"Back / Quit"}
	keys := []string{"Q"}

	var sb LineBuilder

	// Header
	sb.WriteLine(t.formatASCIIBlockCenter(sneedBotLogo(), termWidth))
	sb.WriteByte('\n')
	sb.WriteLine(t.formatTextCenter(t.FormatRainbow(version), termWidth))
	sb.WriteByte('\n')

	// Logs Section
	displayCount := len(logs)
	if displayCount == 0 {
		sb.WriteLine(t.formatTextCenter("Logs pending...", termWidth))
		// Pad remaining space
		for i := 1; i < maxLogs; i++ {
			sb.WriteByte('\n')
		}
	} else {
		for _, log := range logs {
			sb.WriteLine(t.formatTextCenter(log, termWidth))
		}
		// Pad empty lines if logs haven't filled maxLogs yet
		for i := displayCount; i < maxLogs; i++ {
			sb.WriteByte('\n')
		}
	}

	// Footer
	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(keys, labels), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	sb.WriteString(t.inputFormatter(">>"))

	return strings.TrimRight(sb.String(), "\r\n")
}
