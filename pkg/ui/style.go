// style.go provides ASCII art banners, rainbow color gradients,
// text centering, and padding alignment primitives for the TUI.

package ui

import (
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"sneeder/pkg/enemy"
	"sneeder/pkg/game"
	"sneeder/pkg/player"
	"sneeder/pkg/renderer"

	"github.com/fatih/color"
)

type layoutCacheKey struct {
	theme string
	kind  string
	width int
	phase int
}

var (
	layoutCacheMu sync.RWMutex
	layoutCache   = make(map[layoutCacheKey]string)
)

var sneedBotLogoLines = []string{
	`                         _______       _   `,
	`                        | | ___ \     | |  `,
	` ___ _ __   ___  ___  __| | |_/ / ___ | |_ `,
	`/ __| '_ \ / _ \/ _ \/ _  | ___ \/ _ \| __|`,
	`\__ \ | | |  __/  __/ (_| | |_/ / (_) | |_ `,
	`|___/_| |_|\___|\___|\__,_\____/ \___/ \__|`,
}

// sneedBotLogo returns the main header used to display the logo
func sneedBotLogo() string {
	return strings.Join(sneedBotLogoLines, "\n")
}

// renderSubmenuBarsBlock renders the 4 content lines for the Vitality & Combat card in submenu headers:
// 1. Player Level & HP
// 2. Player XP
// 3. Active Foe HP & Status
// 4. Latest Combat Log Event
func (t *Theme) renderSubmenuBarsBlock(innerWidth int, pSnap player.Snapshot, activeEnemy *enemy.Snapshot, recentEvent string) []string {
	barWidth := max(4, min(14, (innerWidth-18)/2))

	// 1. Player Level & HP
	maxHP := max(int64(1), pSnap.MaxHP)
	hpPct := float64(pSnap.HP) / float64(maxHP)
	var hpColor *color.Color
	if hpPct > 0.5 {
		hpColor = t.GreenBold
	} else if hpPct > 0.25 {
		hpColor = t.YellowBold
	} else {
		hpColor = t.RedBold
	}
	hpGauge := t.renderProgressBar(hpPct, barWidth, hpColor, t.Grey)
	lvlBadge := t.TextBold.Sprintf("Lvl %d", pSnap.Level)
	hpFull := fmt.Sprintf("%s • HP: [%s] %d/%d (%d%%)", lvlBadge, hpGauge, pSnap.HP, maxHP, int(hpPct*100))
	hpCompactNum := fmt.Sprintf("%s • HP: [%s] %s/%s (%d%%)", lvlBadge, hpGauge, renderer.FormatCompactNumber(pSnap.HP), renderer.FormatCompactNumber(maxHP), int(hpPct*100))
	hpNoPct := fmt.Sprintf("%s • HP: [%s] %d/%d", lvlBadge, hpGauge, pSnap.HP, maxHP)
	hpCompactNoPct := fmt.Sprintf("%s • HP: [%s] %s/%s", lvlBadge, hpGauge, renderer.FormatCompactNumber(pSnap.HP), renderer.FormatCompactNumber(maxHP))
	hpTight := fmt.Sprintf("%s HP:[%s]%s/%s", lvlBadge, hpGauge, renderer.FormatCompactNumber(pSnap.HP), renderer.FormatCompactNumber(maxHP))

	var hpText string
	if renderer.VisibleLen(hpFull) <= innerWidth {
		hpText = hpFull
	} else if renderer.VisibleLen(hpCompactNum) <= innerWidth {
		hpText = hpCompactNum
	} else if renderer.VisibleLen(hpNoPct) <= innerWidth {
		hpText = hpNoPct
	} else if renderer.VisibleLen(hpCompactNoPct) <= innerWidth {
		hpText = hpCompactNoPct
	} else {
		hpText = hpTight
	}

	// 2. Player XP
	reqXP := int64(player.RequiredXP(pSnap.Level))
	xpPct := float64(pSnap.XP) / float64(max(int64(1), reqXP))
	xpGauge := t.renderProgressBar(xpPct, barWidth, t.LightPurpleBold, t.Grey)

	xpFull := fmt.Sprintf("XP: [%s] %d/%d (%d%%)", xpGauge, int64(pSnap.XP), reqXP, int(xpPct*100))
	xpCompactNum := fmt.Sprintf("XP: [%s] %s/%s (%d%%)", xpGauge, renderer.FormatCompactNumber(int64(pSnap.XP)), renderer.FormatCompactNumber(reqXP), int(xpPct*100))
	xpNoPct := fmt.Sprintf("XP: [%s] %d/%d", xpGauge, int64(pSnap.XP), reqXP)
	xpCompactNoPct := fmt.Sprintf("XP: [%s] %s/%s", xpGauge, renderer.FormatCompactNumber(int64(pSnap.XP)), renderer.FormatCompactNumber(reqXP))
	xpTight := fmt.Sprintf("XP:[%s]%s/%s", xpGauge, renderer.FormatCompactNumber(int64(pSnap.XP)), renderer.FormatCompactNumber(reqXP))

	var xpText string
	if renderer.VisibleLen(xpFull) <= innerWidth {
		xpText = xpFull
	} else if renderer.VisibleLen(xpCompactNum) <= innerWidth {
		xpText = xpCompactNum
	} else if renderer.VisibleLen(xpNoPct) <= innerWidth {
		xpText = xpNoPct
	} else if renderer.VisibleLen(xpCompactNoPct) <= innerWidth {
		xpText = xpCompactNoPct
	} else {
		xpText = xpTight
	}

	// 3. Foe HP / Status
	var foeText string
	if activeEnemy != nil && activeEnemy.CurrentHP > 0 {
		eMaxHP := max(int64(1), activeEnemy.MaxHP)
		ePct := float64(activeEnemy.CurrentHP) / float64(eMaxHP)
		ePctInt := int(ePct * 100)

		foePrefix := fmt.Sprintf("Foe: %s ", t.MonsterBold.Sprint(activeEnemy.Name))
		prefixLen := renderer.VisibleLen(foePrefix)

		suffixPct := fmt.Sprintf(" %d/%d (%d%%)", activeEnemy.CurrentHP, eMaxHP, ePctInt)
		suffixPctComp := fmt.Sprintf(" %s/%s (%d%%)", renderer.FormatCompactNumber(activeEnemy.CurrentHP), renderer.FormatCompactNumber(eMaxHP), ePctInt)
		suffixShort := fmt.Sprintf(" %d/%d", activeEnemy.CurrentHP, eMaxHP)
		suffixShortComp := fmt.Sprintf(" %s/%s", renderer.FormatCompactNumber(activeEnemy.CurrentHP), renderer.FormatCompactNumber(eMaxHP))

		neededPct := prefixLen + 2 + renderer.VisibleLen(suffixPct)
		neededPctComp := prefixLen + 2 + renderer.VisibleLen(suffixPctComp)
		neededShort := prefixLen + 2 + renderer.VisibleLen(suffixShort)
		neededShortComp := prefixLen + 2 + renderer.VisibleLen(suffixShortComp)

		if innerWidth >= 34 && neededPct+3 <= innerWidth {
			foeBarWidth := min(barWidth, innerWidth-neededPct)
			eGauge := t.renderProgressBar(ePct, foeBarWidth, t.MonsterBold, t.Grey)
			foeText = fmt.Sprintf("Foe: %s [%s]%s", t.MonsterBold.Sprint(activeEnemy.Name), eGauge, suffixPct)
		} else if innerWidth >= 34 && neededPctComp+3 <= innerWidth {
			foeBarWidth := min(barWidth, innerWidth-neededPctComp)
			eGauge := t.renderProgressBar(ePct, foeBarWidth, t.MonsterBold, t.Grey)
			foeText = fmt.Sprintf("Foe: %s [%s]%s", t.MonsterBold.Sprint(activeEnemy.Name), eGauge, suffixPctComp)
		} else if neededShort+3 <= innerWidth {
			foeBarWidth := min(barWidth, innerWidth-neededShort)
			eGauge := t.renderProgressBar(ePct, foeBarWidth, t.MonsterBold, t.Grey)
			foeText = fmt.Sprintf("Foe: %s [%s]%s", t.MonsterBold.Sprint(activeEnemy.Name), eGauge, suffixShort)
		} else if neededShortComp+3 <= innerWidth {
			foeBarWidth := min(barWidth, innerWidth-neededShortComp)
			eGauge := t.renderProgressBar(ePct, foeBarWidth, t.MonsterBold, t.Grey)
			foeText = fmt.Sprintf("Foe: %s [%s]%s", t.MonsterBold.Sprint(activeEnemy.Name), eGauge, suffixShortComp)
		} else {
			shortLen := renderer.VisibleLen(suffixShortComp)
			maxNameLen := max(4, innerWidth-5-2-3-shortLen)
			truncatedName := renderer.TruncateVisible(activeEnemy.Name, maxNameLen)
			prefixTrunc := fmt.Sprintf("Foe: %s ", t.MonsterBold.Sprint(truncatedName))
			foeBarWidth := max(3, innerWidth-renderer.VisibleLen(prefixTrunc)-2-shortLen)
			eGauge := t.renderProgressBar(ePct, foeBarWidth, t.MonsterBold, t.Grey)
			foeText = fmt.Sprintf("%s[%s]%s", prefixTrunc, eGauge, suffixShortComp)
		}
	} else {
		if innerWidth < 34 {
			foeText = t.Hint.Sprint("Foe: " + padIcon("⚔️") + "Awaiting battle")
		} else {
			foeText = t.Hint.Sprint("Foe: " + padIcon("⚔️") + "Awaiting next encounter...")
		}
	}

	// 4. Latest Combat Log Event
	var eventText string
	if strings.TrimSpace(recentEvent) != "" {
		eventText = recentEvent
	} else {
		eventText = t.Hint.Sprint(padIcon("⚔️") + "Auto-combat active...")
	}

	return []string{hpText, xpText, foeText, eventText}
}

// FormatSubmenuTopBar renders the top bar for submenus outside the log viewer,
// positioning the Vitality & Combat block on the left and the sneedBot logo pushed to the right,
// with the rainbow version subtitle directly under the logo.
func (t *Theme) FormatSubmenuTopBar(version string, termWidth int, pSnap player.Snapshot, optArgs ...any) string {
	termHeight := 0
	activeEnemy := t.ActiveEnemy
	recentEvent := t.RecentLog

	for _, arg := range optArgs {
		switch v := arg.(type) {
		case int:
			termHeight = v
		case *enemy.Snapshot:
			activeEnemy = v
		case string:
			recentEvent = v
		case game.LogEvent:
			if game.AllowsLog(v, pSnap.LogFilters()) {
				recentEvent = t.FormatLogEvent(v)
			} else {
				recentEvent = ""
			}
		case *game.LogEvent:
			if v != nil {
				if game.AllowsLog(*v, pSnap.LogFilters()) {
					recentEvent = t.FormatLogEvent(*v)
				} else {
					recentEvent = ""
				}
			}
		}
	}

	// On small screen heights (<32), omit the 6-line header to preserve vertical space for menus
	if termHeight > 0 && termHeight < 32 {
		return t.formatTextCenter(t.FormatRainbow(version), termWidth)
	}

	// On narrow widths (<78 cols), side-by-side card + logo does not fit; fallback to centered logo
	if termWidth < 78 {
		var sb strings.Builder
		sb.WriteString(t.formatASCIIBlockCenter(sneedBotLogo(), termWidth))
		sb.WriteByte('\n')
		sb.WriteString(t.formatTextCenter(t.FormatRainbow(version), termWidth))
		return sb.String()
	}

	const logoWidth = 43
	const leftMargin = 1
	const rightMargin = 1
	const maxCardWidth = 84

	logoLeft := termWidth - logoWidth - rightMargin
	cardWidth := logoLeft - leftMargin - 2 // Leave at least 2 spaces gap
	if cardWidth > maxCardWidth {
		cardWidth = maxCardWidth
	}
	if cardWidth < 28 {
		cardWidth = 28
	}

	gap := logoLeft - (leftMargin + cardWidth)
	if gap < 1 {
		gap = 1
		cardWidth = logoLeft - leftMargin - 1
	}

	innerWidth := cardWidth - 4
	contentLines := t.renderSubmenuBarsBlock(innerWidth, pSnap, activeEnemy, recentEvent)
	cardLines := t.FrameBlock("📊 Vitality & Combat", contentLines, cardWidth, 6, t.Combat)

	var sb strings.Builder
	sb.Grow(2048)

	for i := 0; i < 6; i++ {
		sb.WriteString(getSpaces(leftMargin))
		if i < len(cardLines) {
			sb.WriteString(cardLines[i])
		} else {
			sb.WriteString(getSpaces(cardWidth))
		}
		sb.WriteString(getSpaces(gap))
		if i < len(sneedBotLogoLines) {
			sb.WriteString(t.FormatRainbow(sneedBotLogoLines[i]))
		}
		sb.WriteByte('\n')
	}

	// Version subtitle centered under the 43-column logo on the right
	vLen := renderer.VisibleLen(version)
	vIndent := logoLeft + max(0, (logoWidth-vLen)/2)
	sb.WriteString(getSpaces(vIndent))
	sb.WriteString(t.FormatRainbow(version))

	return sb.String()
}

func (t *Theme) rainbowPalette() [9]*color.Color {
	return [9]*color.Color{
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
}

func (t *Theme) colorWavePhase(now ...time.Time) int {
	if t.ColorWaveDisabled {
		return 0
	}
	ts := time.Now()
	if len(now) > 0 {
		ts = now[0]
	}
	phase := int(ts.UnixMilli()/150) % 9
	if phase < 0 {
		phase += 9
	}
	return phase
}

func (t *Theme) applyColorWave(input string, phase int, skipSpaces bool) string {
	if input == "" {
		return ""
	}
	pastels := t.rainbowPalette()
	var sb strings.Builder
	sb.Grow(len(input) * 15)
	idx := 0
	for _, r := range input {
		if skipSpaces && r == ' ' {
			sb.WriteByte(' ')
			continue
		}
		cIdx := ((idx - phase) % len(pastels) + len(pastels)) % len(pastels)
		sb.WriteString(pastels[cIdx].Sprint(string(r)))
		idx++
	}
	return sb.String()
}

// FormatRainbow formats a string character-by-character using the theme's bold colors.
// When ColorWaveDisabled is false, the colors animate smoothly over time.
func (t *Theme) FormatRainbow(input string) string {
	return t.applyColorWave(input, t.colorWavePhase(), false)
}

// formatASCIIBlockCenter centers a multi-line ASCII art title as a single rigid unit
func (t *Theme) formatASCIIBlockCenter(art string, menuWidth int) string {
	phase := t.colorWavePhase()
	key := layoutCacheKey{theme: t.Name, kind: art, width: menuWidth, phase: phase}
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
		maxArtWidth = max(maxArtWidth, renderer.VisibleLen(line))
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

	phase := t.colorWavePhase()
	key := layoutCacheKey{theme: t.Name, kind: "delim", width: length, phase: phase}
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

// FormatWaitingForInput renders a centered "Waiting for input..." indicator
// with a smooth time-based iterating color wave across its characters when enabled,
// or a static hint line when ColorWaveDisabled is true.
func (t *Theme) FormatWaitingForInput(termWidth int, now ...time.Time) string {
	const label = "Waiting for input..."
	if t.ColorWaveDisabled {
		return t.formatTextCenter(t.Hint.Sprint(label), termWidth)
	}
	return t.formatTextCenter(t.applyColorWave(label, t.colorWavePhase(now...), true), termWidth)
}

// FormatBottomStatus renders statusMsg centered if non-empty, or the
// color-cycling "Waiting for input..." indicator when idle.
func (t *Theme) FormatBottomStatus(statusMsg string, termWidth int) string {
	if statusMsg != "" {
		return t.FormatStatusMessage(statusMsg, termWidth)
	}
	return t.FormatWaitingForInput(termWidth)
}

// renderSideBySideCards takes two sets of framed card lines and stitches them side by side
// separated by 2 spaces, with height matching and centered within termWidth.
func (t *Theme) renderSideBySideCards(cardA, cardB []string, cardAWidth, cardBWidth, termWidth int) []string {
	height := max(len(cardA), len(cardB))
	if height == 0 {
		return nil
	}

	totalCardWidth := cardAWidth + 2 + cardBWidth
	leftPad := max(0, (termWidth-totalCardWidth)/2)
	padStr := getSpaces(leftPad)

	blankA := strings.Repeat(" ", cardAWidth)
	blankB := strings.Repeat(" ", cardBWidth)

	res := make([]string, height)
	for i := 0; i < height; i++ {
		lineA := blankA
		if i < len(cardA) {
			lineA = cardA[i]
		}
		lineB := blankB
		if i < len(cardB) {
			lineB = cardB[i]
		}
		res[i] = padStr + lineA + "  " + lineB
	}
	return res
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

func findBalancedPartition(items []menuItem, sepWidth, maxLineWidth, lineCount int, lineWidth func(int, int) int) ([]int, bool) {
	n := len(items)
	if lineCount == 1 {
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

	backtrack(0, lineCount, nil)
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
