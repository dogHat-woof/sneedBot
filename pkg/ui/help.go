// help.go formats the interactive game help guide, navigation cheat sheet,
// and core incremental gameplay mechanics explanations.

package ui

import (
	"strings"

	"sneeder/pkg/player"
	"sneeder/pkg/renderer"
)

// FormatHelpMenu renders a comprehensive guide explaining universal navigation
// and the core idle incremental combat loop (Fight, Upgrade, Travel, Repeat).
func (t *Theme) FormatHelpMenu(version string, termWidth int, statusMsg string, pSnap player.Snapshot) string {
	keys := []string{"L", "U", "Z", "S", "P", "C", "qa"}
	labels := []string{"Logs", "Upgrades", "Zones", "Stats", "Pets", "Themes", "Quit"}

	var sb LineBuilder

	// 1. Header & Player Summary
	sb.WriteLine(t.formatASCIIBlockCenter(sneedBotLogo(), termWidth))
	sb.WriteByte('\n')
	sb.WriteLine(t.formatTextCenter(t.FormatRainbow(version), termWidth))
	sb.WriteByte('\n')

	if pSnap.Name != "" {
		sb.WriteString(t.FormatPlayerSummaryBlock(pSnap, termWidth))
		sb.WriteByte('\n')
	}

	sb.WriteLine(t.formatRainbowHeader("❓ Game Guide & Help", termWidth))

	// Guide text lines prepared for centered display
	guideSections := []struct {
		title string
		lines []string
	}{
		{
			title: "🗺️ Universal Navigation (Flat Menus)",
			lines: []string{
				t.TextBold.Sprint("[L] Logs") + t.Hint.Sprint("     - Live auto-combat battle feed and primary screen."),
				t.TextBold.Sprint("[U] Upgrades") + t.Hint.Sprint(" - Spend Iron, Silver, Gold on 9 permanent stats; [R] Roll Tickets."),
				t.TextBold.Sprint("[Z] Zones") + t.Hint.Sprint("    - Travel between unlocked world regions (level-gated)."),
				t.TextBold.Sprint("[S] Stats") + t.Hint.Sprint("    - Monster Bestiary discovery & lifetime combat records."),
				t.TextBold.Sprint("[P] Pets") + t.Hint.Sprint("     - Battle companions, equip active pet & unlock hero buffs."),
				t.TextBold.Sprint("[C] Themes") + t.Hint.Sprint("   - Switch color schemes (Pastel, Neon, Catppuccin, Tokyo)."),
				t.TextBold.Sprint("[H] Help") + t.Hint.Sprint("     - View this guide anytime from any screen."),
				t.TextBold.Sprint("[T] Top") + t.Hint.Sprint("      - Covert Unix top-style disguise monitor."),
				t.TextBold.Sprint("[Esc] Back") + t.Hint.Sprint("    - Return to previous view / Live battle feed."),
				t.TextBold.Sprint("[qa] Quit") + t.Hint.Sprint("     - Atomically save game and return to Character Select."),
			},
		},
		{
			title: "⚔️ The Gameplay Loop (Fight, Upgrade, Travel, Repeat)",
			lines: []string{
				t.AltTextBold.Sprint("1. Auto-Combat : ") + t.Text.Sprint("Battles run continuously in the background."),
				t.Hint.Sprint("   Attacks roll accuracy, critical strikes (") + t.CritHit.Sprint("⚡ CRIT!") + t.Hint.Sprint("), lifesteal (") + t.Heal.Sprint("💚") + t.Hint.Sprint("),"),
				t.Hint.Sprint("   and double hits (") + t.DoubleHitBold.Sprint("⚔️ DOUBLE!") + t.Hint.Sprint("). Defeat grants XP and currencies."),
				t.Hint.Sprint("   If defeated, Auto-Healer reports countdown ticks every 5s before reviving you."),
				"",
				t.AltTextBold.Sprint("2. Upgrades    : ") + t.Text.Sprint("Enter ") + t.TextBold.Sprint("[U]") + t.Text.Sprint(" to boost HP, Attack, Speed, Crits & more (up to Lvl 99)."),
				t.Hint.Sprint("   Costs scale across 5 tiers: Iron → Silver → Gold → Tickets."),
				t.Hint.Sprint("   Tickets can be redeemed [R] for lucky rolls: 1-5 upgrades per ticket (5th ticket: 3+ guaranteed!)."),
				"",
				t.AltTextBold.Sprint("3. New Zones   : ") + t.Text.Sprint("Level up to unlock higher-tier regions in ") + t.TextBold.Sprint("[Z]") + t.Text.Sprint("."),
				t.Hint.Sprint("   From Prospering Grounds (Lvl 1) to Susurrous Cave (Lvl 30+)."),
				t.Hint.Sprint("   Deeper zones spawn fiercer monsters with exponentially richer rewards."),
				t.Hint.Sprint("   Zone Mastery: battling earns zone XP (up to Lvl 99) for up to +20% XP & drop buffs!"),
				"",
				t.AltTextBold.Sprint("4. Companions  : ") + t.Text.Sprint("Unlock up to 6 battle pets via Bestiary in ") + t.TextBold.Sprint("[P]") + t.Text.Sprint("."),
				t.Hint.Sprint("   Pets attack alongside you, grant hero buffs (Hit/Crit/Double), and level up with XP."),
				"",
				t.AltTextBold.Sprint("5. Repeat      : ") + t.Text.Sprint("Strengthen stats, farm rare drops, and fill the Bestiary!"),
			},
		},
	}

	maxWidth := 0
	for _, sec := range guideSections {
		if w := renderer.VisibleLen(sec.title); w > maxWidth {
			maxWidth = w
		}
		for _, l := range sec.lines {
			if w := renderer.VisibleLen(l); w > maxWidth {
				maxWidth = w
			}
		}
	}

	leftPaddingLen := max(0, (termWidth-maxWidth)/2)
	leftIndent := strings.Repeat(" ", leftPaddingLen)

	for _, sec := range guideSections {
		sb.WriteLine(leftIndent + t.TextBold.Sprint(sec.title))
		for _, l := range sec.lines {
			if l == "" {
				sb.WriteByte('\n')
			} else {
				sb.WriteLine(leftIndent + "  " + l)
			}
		}
		sb.WriteByte('\n')
	}

	// Footer Navigation
	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(keys, labels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Press any menu key to navigate"), termWidth))
	}
	sb.WriteString(t.inputFormatter(">>"))

	return strings.TrimRight(sb.String(), "\r\n")
}
