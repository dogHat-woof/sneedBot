// style.go provides ASCII art banners, rainbow color gradients,
// text centering, and padding alignment primitives for the TUI.

package ui

import (
	"regexp"
	"strings"
	"sync"

	"sneeder/pkg/renderer"

	"github.com/fatih/color"
	"github.com/mattn/go-runewidth"
)

type layoutCacheKey struct {
	theme string
	kind  string
	width int
}

var (
	layoutCacheMu sync.RWMutex
	layoutCache   = make(map[layoutCacheKey]string)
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
	if input == "" {
		return ""
	}
	pastels := [9]*color.Color{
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
	sb.Grow(len(input) * 15)
	idx := 0
	for _, r := range input {
		c := pastels[idx%9]
		idx++
		sb.WriteString(c.Sprint(string(r)))
	}
	return sb.String()
}

// formatASCIIBlockCenter centers a multi-line ASCII art title as a single rigid unit
func (t *Theme) formatASCIIBlockCenter(art string, menuWidth int) string {
	key := layoutCacheKey{theme: t.Name, kind: art, width: menuWidth}
	layoutCacheMu.RLock()
	if val, ok := layoutCache[key]; ok {
		layoutCacheMu.RUnlock()
		return val
	}
	layoutCacheMu.RUnlock()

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
		maxArtWidth = max(maxArtWidth, runewidth.StringWidth(line))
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

	res := sb.String()
	layoutCacheMu.Lock()
	layoutCache[key] = res
	layoutCacheMu.Unlock()

	return res
}

// formatDelim returns a rainbow divider w/ "─" with a 2-space margin on both sides, keeping total width to length
func (t *Theme) formatDelim(length int) string {
	fixedWidth := 4

	// Safety check for tiny screens or tightly snapped layouts
	if length < fixedWidth {
		return strings.Repeat(" ", length)
	}

	key := layoutCacheKey{theme: t.Name, kind: "delim", width: length}
	layoutCacheMu.RLock()
	if val, ok := layoutCache[key]; ok {
		layoutCacheMu.RUnlock()
		return val
	}
	layoutCacheMu.RUnlock()

	dashCount := length - fixedWidth

	var sb strings.Builder
	sb.Grow(length * 15)
	sb.WriteString("  ")
	sb.WriteString(strings.Repeat("─", dashCount))
	sb.WriteString("  ")

	res := t.FormatRainbow(sb.String())

	layoutCacheMu.Lock()
	layoutCache[key] = res
	layoutCacheMu.Unlock()

	return res
}

// formatRainbowHeader returns a rainbow menu title with 2-space margins, keeping total width to length
func (t *Theme) formatRainbowHeader(header string, length int) string {
	fixedWidth := 5

	if length < fixedWidth+1 {
		length = fixedWidth + 1
	}

	maxHeaderLen := length - fixedWidth
	headerLen := renderer.VisibleLen(header)

	if headerLen > maxHeaderLen {
		header = renderer.TruncateVisible(header, maxHeaderLen)
		headerLen = renderer.VisibleLen(header)
	}

	paddingLen := max(0, maxHeaderLen-headerLen)

	var sb strings.Builder
	sb.WriteString("  ─")
	sb.WriteString(header)
	sb.WriteString(strings.Repeat("─", paddingLen))

	return t.FormatRainbow(sb.String())
}

var ansiPattern = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)

type ansiSegment struct {
	text   string
	isAnsi bool
}

func splitAnsi(s string) []ansiSegment {
	locs := ansiPattern.FindAllStringIndex(s, -1)
	if len(locs) == 0 {
		return []ansiSegment{{text: s, isAnsi: false}}
	}

	var segs []ansiSegment
	last := 0
	for _, loc := range locs {
		if loc[0] > last {
			segs = append(segs, ansiSegment{text: s[last:loc[0]], isAnsi: false})
		}
		segs = append(segs, ansiSegment{text: s[loc[0]:loc[1]], isAnsi: true})
		last = loc[1]
	}
	if last < len(s) {
		segs = append(segs, ansiSegment{text: s[last:], isAnsi: false})
	}
	return segs
}

// wrapCleanText wraps a plain text string so that each line has visible width <= maxWidth.
// It prioritizes breaking after notification header colons (": "), then after commas (", "),
// then at word boundaries (spaces), and finally hard-breaks as a fallback.
func wrapCleanText(text string, maxWidth int) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	if renderer.VisibleLen(text) <= maxWidth {
		return []string{text}
	}

	// Strategy 1: Header colon split (": ")
	if colonIdx := strings.Index(text, ": "); colonIdx != -1 {
		header := strings.TrimSpace(text[:colonIdx+1])
		body := strings.TrimSpace(text[colonIdx+2:])
		if renderer.VisibleLen(header) <= maxWidth && body != "" {
			bodyLines := wrapCleanText(body, maxWidth)
			return append([]string{header}, bodyLines...)
		}
	}

	// Strategy 2: Comma split (", ")
	if strings.Contains(text, ", ") {
		bestComma := -1
		runes := []rune(text)
		for i := range len(runes) - 1 {
			if runes[i] == ',' && runes[i+1] == ' ' {
				curWidth := renderer.VisibleLen(string(runes[:i+1]))
				if curWidth <= maxWidth {
					bestComma = i
				} else {
					break
				}
			}
		}
		if bestComma != -1 {
			line1 := strings.TrimSpace(string(runes[:bestComma+1]))
			rest := strings.TrimSpace(string(runes[bestComma+1:]))
			if rest != "" {
				restLines := wrapCleanText(rest, maxWidth)
				return append([]string{line1}, restLines...)
			}
		}
	}

	// Strategy 3: Word split at last space before maxWidth
	bestSpace := -1
	runes := []rune(text)
	for i := range runes {
		if runes[i] == ' ' {
			curWidth := renderer.VisibleLen(string(runes[:i]))
			if curWidth <= maxWidth {
				bestSpace = i
			} else {
				break
			}
		}
	}
	if bestSpace != -1 {
		line1 := strings.TrimSpace(string(runes[:bestSpace]))
		rest := strings.TrimSpace(string(runes[bestSpace+1:]))
		if rest != "" {
			restLines := wrapCleanText(rest, maxWidth)
			return append([]string{line1}, restLines...)
		}
	}

	// Strategy 4: Hard break at maxWidth
	breakIdx := len(runes)
	for i := range runes {
		curWidth := renderer.VisibleLen(string(runes[:i+1]))
		if curWidth > maxWidth && i > 0 {
			breakIdx = i
			break
		}
	}
	line1 := strings.TrimSpace(string(runes[:breakIdx]))
	rest := strings.TrimSpace(string(runes[breakIdx:]))
	if rest != "" {
		return append([]string{line1}, wrapCleanText(rest, maxWidth)...)
	}
	return []string{line1}
}

// reconstructAnsiLines maps wrapped clean text lines back onto the original string's ANSI styles,
// ensuring each wrapped line preserves its styling and ends with an ANSI reset code.
func reconstructAnsiLines(s string, cleanLines []string) []string {
	if len(cleanLines) <= 1 {
		return cleanLines
	}

	segs := splitAnsi(s)
	if len(segs) == 1 && !segs[0].isAnsi {
		return cleanLines
	}

	var ansiLines []string
	currentLineIdx := 0
	currentLineRunes := []rune(cleanLines[0])
	currentLineRuneIdx := 0
	activeAnsi := ""

	var sb strings.Builder

	for _, seg := range segs {
		if seg.isAnsi {
			if seg.text == "\x1b[0m" || seg.text == "\x1b[m" {
				activeAnsi = ""
			} else {
				activeAnsi = seg.text
			}
			if currentLineIdx < len(cleanLines) {
				sb.WriteString(seg.text)
			}
			continue
		}

		for _, r := range seg.text {
			if currentLineIdx >= len(cleanLines) {
				break
			}

			// Skip leading whitespace between wrapped lines
			if currentLineRuneIdx == 0 && (r == ' ' || r == '\t') {
				continue
			}

			if currentLineRuneIdx < len(currentLineRunes) {
				sb.WriteRune(r)
				currentLineRuneIdx++

				if currentLineRuneIdx == len(currentLineRunes) {
					if activeAnsi != "" {
						sb.WriteString("\x1b[0m")
					}
					ansiLines = append(ansiLines, sb.String())
					sb.Reset()

					currentLineIdx++
					if currentLineIdx < len(cleanLines) {
						currentLineRunes = []rune(cleanLines[currentLineIdx])
						currentLineRuneIdx = 0
						if activeAnsi != "" {
							sb.WriteString(activeAnsi)
						}
					}
				}
			}
		}
	}

	if sb.Len() > 0 && currentLineIdx < len(cleanLines) {
		if activeAnsi != "" {
			sb.WriteString("\x1b[0m")
		}
		ansiLines = append(ansiLines, sb.String())
	}

	if len(ansiLines) != len(cleanLines) {
		return cleanLines
	}

	return ansiLines
}

// WrapStatusMessage wraps a status or reward notification across lines to fit within termWidth.
// If the message fits comfortably, it is returned untouched. If it exceeds available width,
// it drops down to the next line at natural boundaries (": ", ", ", or spaces) and preserves ANSI styling.
func (t *Theme) WrapStatusMessage(msg string, termWidth int) string {
	if msg == "" {
		return ""
	}
	if termWidth <= 0 {
		termWidth = 80
	}
	maxWidth := termWidth - 4
	if maxWidth < 20 {
		maxWidth = termWidth
	}
	maxWidth = max(10, maxWidth)

	if strings.Contains(msg, "\n") {
		lines := strings.Split(msg, "\n")
		var wrappedLines []string
		for _, line := range lines {
			wrappedLines = append(wrappedLines, t.WrapStatusMessage(line, termWidth))
		}
		return strings.Join(wrappedLines, "\n")
	}

	if renderer.VisibleLen(msg) <= maxWidth {
		return msg
	}

	cleanText := ansiPattern.ReplaceAllString(msg, "")
	cleanLines := wrapCleanText(cleanText, maxWidth)
	if len(cleanLines) <= 1 {
		return msg
	}

	ansiLines := reconstructAnsiLines(msg, cleanLines)
	return strings.Join(ansiLines, "\n")
}

// FormatStatusMessage wraps a status or reward notification to be width-aware
// and centers each line cleanly within termWidth.
func (t *Theme) FormatStatusMessage(msg string, termWidth int) string {
	if msg == "" {
		return ""
	}
	wrapped := t.WrapStatusMessage(msg, termWidth)
	return t.formatTextCenter(wrapped, termWidth)
}

// formatTextCenter calculates the real length of a themed string and centers it based on an input of width.
// If the input string contains newlines, each line is centered independently.
// If a string exceeds the available width, it wraps width-aware lines cleanly.
func (t *Theme) formatTextCenter(text string, width int) string {
	if strings.Contains(text, "\n") {
		lines := strings.Split(text, "\n")
		for i, line := range lines {
			lines[i] = t.formatTextCenter(line, width)
		}
		return strings.Join(lines, "\n")
	}

	visLen := renderer.VisibleLen(text)
	if visLen > width && width > 0 {
		wrapped := t.WrapStatusMessage(text, width)
		if wrapped != text && strings.Contains(wrapped, "\n") {
			return t.formatTextCenter(wrapped, width)
		}
	}

	leftPadding := (width - visLen) / 2
	leftPadding = max(0, leftPadding)
	rightPadding := width - visLen - leftPadding
	rightPadding = max(0, rightPadding)
	return getSpaces(leftPadding) + text + getSpaces(rightPadding)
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

const spaces128 = "                                                                                                                                "

var dashesCache [128]string
var filledBarCache [33]string
var emptyBarCache [33]string

func init() {
	for i := 0; i < 128; i++ {
		dashesCache[i] = strings.Repeat("─", i)
	}
	for i := 0; i <= 32; i++ {
		filledBarCache[i] = strings.Repeat("█", i)
		emptyBarCache[i] = strings.Repeat("░", i)
	}
}

// getSpaces returns a string of n spaces without heap allocations when n <= 128.
func getSpaces(n int) string {
	if n <= 0 {
		return ""
	}
	if n <= len(spaces128) {
		return spaces128[:n]
	}
	return strings.Repeat(" ", n)
}

// getDashes returns a string of n horizontal box dashes "─" without heap allocations when n < 128.
func getDashes(n int) string {
	if n <= 0 {
		return ""
	}
	if n < len(dashesCache) {
		return dashesCache[n]
	}
	return strings.Repeat("─", n)
}

// padRight pads a string with spaces until its visual terminal width reaches targetWidth.
func padRight(s string, targetWidth int) string {
	visLen := renderer.VisibleLen(s)
	if visLen >= targetWidth {
		return s
	}
	return s + getSpaces(targetWidth-visLen)
}
