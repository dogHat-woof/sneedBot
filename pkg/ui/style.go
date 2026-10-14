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

// formatTextCenter calculates the real length of a themed string and centers it based on an input of width.
// If the input string contains newlines, each line is centered independently.
func (t *Theme) formatTextCenter(text string, width int) string {
	if strings.Contains(text, "\n") {
		lines := strings.Split(text, "\n")
		for i, line := range lines {
			lines[i] = t.formatTextCenter(line, width)
		}
		return strings.Join(lines, "\n")
	}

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
	prompt := " " + t.OpenBracket + message + t.CloseBracket + t.Colon + " "
	if t.InputBuffer != "" {
		prompt += t.TextBold.Sprint(t.InputBuffer)
	}
	return prompt
}

type menuItem struct {
	text  string
	width int
}

// menuRowFormatter formats menu options for a universal theme, wrapping and stacking across
// multiple balanced lines if the rendered row exceeds the available menuWidth.
func (t *Theme) menuRowFormatter(keys, labels []string, menuWidth ...int) string {
	if len(keys) == 0 {
		return ""
	}

	targetWidth := 80
	if len(menuWidth) > 0 && menuWidth[0] > 0 {
		targetWidth = menuWidth[0]
	}

	maxLineWidth := targetWidth - 4
	if maxLineWidth < 20 {
		maxLineWidth = targetWidth
	}
	if maxLineWidth <= 0 {
		maxLineWidth = 80
	}

	sep := t.YellowBold.Sprint(" | ")
	sepWidth := renderer.VisibleLen(sep)

	items := make([]menuItem, len(keys))
	singleLineWidth := 0
	var singleLineParts []string

	for i := range keys {
		lbl := ""
		if i < len(labels) {
			lbl = labels[i]
		}
		formatted := t.menuFormatter(keys[i], lbl)
		w := renderer.VisibleLen(formatted)
		items[i] = menuItem{text: formatted, width: w}
		singleLineParts = append(singleLineParts, formatted)
		singleLineWidth += w
		if i > 0 {
			singleLineWidth += sepWidth
		}
	}

	// If all items fit comfortably on a single line, return directly
	if singleLineWidth <= maxLineWidth {
		return strings.Join(singleLineParts, sep)
	}

	// Otherwise, find the minimal number of lines L (>= 2) with balanced widths
	n := len(items)
	calcLineWidth := func(start, end int) int {
		if start >= end {
			return 0
		}
		w := 0
		for i := start; i < end; i++ {
			w += items[i].width
		}
		return w + (end-start-1)*sepWidth
	}

	for L := 2; L <= n; L++ {
		bestSplits, found := findBalancedPartition(items, sepWidth, maxLineWidth, L, calcLineWidth)
		if found {
			var lines []string
			start := 0
			for _, split := range bestSplits {
				var lineParts []string
				for i := start; i < split; i++ {
					lineParts = append(lineParts, items[i].text)
				}
				lines = append(lines, strings.Join(lineParts, sep))
				start = split
			}
			return strings.Join(lines, "\n")
		}
	}

	// Fallback greedy wrapping
	var lines []string
	var current []string
	curW := 0
	for _, it := range items {
		if len(current) == 0 {
			current = append(current, it.text)
			curW = it.width
		} else if curW+sepWidth+it.width <= maxLineWidth {
			current = append(current, it.text)
			curW += sepWidth + it.width
		} else {
			lines = append(lines, strings.Join(current, sep))
			current = []string{it.text}
			curW = it.width
		}
	}
	if len(current) > 0 {
		lines = append(lines, strings.Join(current, sep))
	}
	return strings.Join(lines, "\n")
}

func findBalancedPartition(items []menuItem, sepWidth, maxLineWidth, L int, lineWidth func(int, int) int) ([]int, bool) {
	n := len(items)
	if L == 1 {
		if lineWidth(0, n) <= maxLineWidth {
			return []int{n}, true
		}
		return nil, false
	}

	var bestSplits []int
	minMaxDiff := 1 << 30
	found := false

	var backtrack func(start, remainingLines int, splits []int)
	backtrack = func(start, remainingLines int, splits []int) {
		if remainingLines == 1 {
			if lineWidth(start, n) <= maxLineWidth {
				allSplits := append(append([]int(nil), splits...), n)
				maxW := 0
				minW := 1 << 30
				prev := 0
				for _, sp := range allSplits {
					w := lineWidth(prev, sp)
					if w > maxW {
						maxW = w
					}
					if w < minW {
						minW = w
					}
					prev = sp
				}
				diff := maxW - minW
				if diff < minMaxDiff {
					minMaxDiff = diff
					bestSplits = allSplits
					found = true
				}
			}
			return
		}

		for next := start + 1; next <= n-(remainingLines-1); next++ {
			if lineWidth(start, next) > maxLineWidth {
				break
			}
			backtrack(next, remainingLines-1, append(splits, next))
		}
	}

	backtrack(0, L, nil)
	return bestSplits, found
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
