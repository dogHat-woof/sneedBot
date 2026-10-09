// style.go provides ASCII art banners, rainbow color gradients,
// text centering, and padding alignment primitives for the TUI.

package ui

import (
	"strings"

	"sneeder/pkg/renderer"

	"github.com/fatih/color"
	"github.com/mattn/go-runewidth"
)

// sneedBotTitle returns the main header used to display the logo
func sneedBotLogo() string {
	title := `
                         _______       _   
                        | | ___ \     | |  
 ___ _ __   ___  ___  __| | |_/ / ___ | |_ 
/ __| '_ \ / _ \/ _ \/ _  | ___ \/ _ \| __|
\__ \ | | |  __/  __/ (_| | |_/ / (_) | |_ 
|___/_| |_|\___|\___|\__,_\____/ \___/ \__|
                                           
	`
	return title
}

// FormatRainbow formats a string character-by-character using the theme's bold colors
func (t *Theme) FormatRainbow(input string) string {
	pastels := []*color.Color{
		t.LightBlueBold,
		t.BlueBold,
		t.GreenBold,
		t.LightGreenBold,
		t.PurpleBold,
		t.LightPurpleBold,
		t.PinkBold,
		t.OrangeBold,
		t.LightYellowBold,
	}

	var sb strings.Builder
	runes := []rune(input)
	for i, r := range runes {
		c := pastels[i%len(pastels)]
		sb.WriteString(c.Sprint(string(r)))
	}
	return sb.String()
}

// formatASCIIBlockCenter centers a multi-line ASCII art title as a single rigid unit
func (t *Theme) formatASCIIBlockCenter(art string, menuWidth int) string {
	lines := strings.Split(art, "\n")

	var cleanLines []string
	for _, line := range lines {
		if len(cleanLines) == 0 && strings.TrimSpace(line) == "" {
			continue
		}
		cleanLines = append(cleanLines, line)
	}
	for len(cleanLines) > 0 && strings.TrimSpace(cleanLines[len(cleanLines)-1]) == "" {
		cleanLines = cleanLines[:len(cleanLines)-1]
	}

	maxArtWidth := 0
	for _, line := range cleanLines {
		currentLen := runewidth.StringWidth(line)
		if currentLen > maxArtWidth {
			maxArtWidth = currentLen
		}
	}

	leftPaddingLen := (menuWidth - maxArtWidth) / 2
	leftPaddingLen = max(0, leftPaddingLen)
	leftIndent := strings.Repeat(" ", leftPaddingLen)

	var sb strings.Builder
	for i, line := range cleanLines {
		sb.WriteString(leftIndent)
		sb.WriteString(t.FormatRainbow(line))
		if i < len(cleanLines)-1 {
			sb.WriteByte('\n')
		}
	}

	return sb.String()
}

// formatDelim returns a rainbow divider w/ "─" with a 2-space margin on both sides, keeping total width to length
func (t *Theme) formatDelim(length int) string {
	fixedWidth := 4

	// Safety check for tiny screens or tightly snapped layouts
	if length < fixedWidth {
		return strings.Repeat(" ", length)
	}

	dashCount := length - fixedWidth

	var sb strings.Builder
	sb.WriteString("  ")
	sb.WriteString(strings.Repeat("─", dashCount))
	sb.WriteString("  ")

	return t.FormatRainbow(sb.String())
}

// formatRainbowHeader returns a rainbow menu title with 2-space margins, keeping total width to length
func (t *Theme) formatRainbowHeader(header string, length int) string {
	fixedWidth := 5

	if length < fixedWidth+1 {
		length = fixedWidth + 1
	}

	maxHeaderLen := length - fixedWidth
	headerLen := runewidth.StringWidth(header)

	if headerLen > maxHeaderLen {
		runes := []rune(header)
		header = string(runes[:maxHeaderLen])
		headerLen = maxHeaderLen
	}

	paddingLen := maxHeaderLen - headerLen

	var sb strings.Builder
	sb.WriteString("  ─")
	sb.WriteString(header)
	sb.WriteString(strings.Repeat("─", paddingLen))

	return t.FormatRainbow(sb.String())
}

// formatTextCenter calculates the real length of a themed string and centers it based on an input of width
func (t *Theme) formatTextCenter(text string, width int) string {
	visLen := renderer.VisibleLen(text)
	leftPadding := (width - visLen) / 2
	leftPadding = max(0, leftPadding)
	rightPadding := width - visLen - leftPadding
	rightPadding = max(0, rightPadding)
	return strings.Repeat(" ", leftPadding) + text + strings.Repeat(" ", rightPadding)
}

// inputFormatter formats the input prompt string with themed brackets
func (t *Theme) inputFormatter(msg string) string {
	message := t.InputMessage.Sprint(msg)
	return " " + t.OpenBracket + message + t.CloseBracket + t.Colon + " "
}

// MenuRowFormatter sits on top of the menuFormatter for a slice of keys and labels
func (t *Theme) menuRowFormatter(keys, labels []string) string {
	var parts []string

	for i := range keys {
		formattedOption := t.menuFormatter(keys[i], labels[i])
		parts = append(parts, formattedOption)
	}
	sep := t.YellowBold.Sprint(" | ")
	return strings.Join(parts, sep)
}

// MenuFormatter formats menu options for a universal theme
func (t *Theme) menuFormatter(key, label string) string {
	formatLabel := t.TextBold.Sprint(label)
	k := t.PinkBold.Sprint(key)
	return formatLabel + " " + t.OpenBracket + k + t.CloseBracket
}

// padRight pads a string with spaces until its visual terminal width reaches targetWidth.
func padRight(s string, targetWidth int) string {
	visLen := runewidth.StringWidth(s)
	if visLen >= targetWidth {
		return s
	}
	return s + strings.Repeat(" ", targetWidth-visLen)
}
