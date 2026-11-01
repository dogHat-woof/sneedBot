// pet.go formats the Pet Companions menu, presenting unlocked companions,
// combat statistics, passive player buffs, and equip statuses.

package ui

import (
	"fmt"
	"strings"

	"sneeder/pkg/pet"
	"sneeder/pkg/player"
	"sneeder/pkg/renderer"
)

var (
	petMenuKeys   = []string{"↑/↓", "Enter", "Esc", "qa"}
	petMenuLabels = []string{"Select", "Equip/Unequip", "Back", "Quit"}
)

// renderPetEntry formats an individual companion entry (unlocked or locked) for display in a card.
func (t *Theme) renderPetEntry(p *pet.Pet, i, selectedIdx int, pSnap player.Snapshot, bestiaryPct float64, contentWidth int) []string {
	cursor := "  "
	if i == selectedIdx {
		cursor = t.GoldBold.Sprint("► ")
	}

	prog := pSnap.GetPetProgress(p.ID)
	unlocked := pSnap.HasUnlockedPet(p.ID, bestiaryPct, p)
	isEquipped := (pSnap.EquippedPet == p.ID)

	var lines []string
	if unlocked {
		nameBadge := t.PetBold.Sprint(p.Name)

		var statusFull, statusShort string
		if isEquipped {
			if i == selectedIdx {
				statusFull = "  " + t.Success.Sprint("★ EQUIPPED") + " " + t.AltTextBold.Sprint("[ Enter: Unequip ]")
			} else {
				statusFull = "  " + t.Success.Sprint("★ EQUIPPED")
			}
			statusShort = " " + t.Success.Sprint("★ EQUIPPED")
		} else if i == selectedIdx {
			statusFull = "  " + t.Highlight.Sprint("[ Enter: Equip ]")
			statusShort = " " + t.Highlight.Sprint("[ Equip ]")
		}

		var lvlBadge string
		if p.ID == "chuck" && prog.Level > pet.MaxPetLevel {
			lvlBadge = t.Hint.Sprintf("Lvl %d", prog.Level)
		} else {
			lvlBadge = t.Hint.Sprintf("Lvl %d/%d", prog.Level, pet.MaxPetLevel)
		}

		var xpBadge, xpCompactBadge string
		if prog.Level >= pet.MaxPetLevel && p.ID != "chuck" {
			xpBadge = t.Gold.Sprint("(★ MAX)")
			xpCompactBadge = xpBadge
		} else {
			reqXP := pet.RequiredPetXP(prog.Level)
			xpBadge = t.XP.Sprintf("(%.0f/%.0f XP)", prog.XP, reqXP)
			xpCompactBadge = t.XP.Sprintf("(%s/%s XP)", renderer.FormatCompactNumber(int64(prog.XP)), renderer.FormatCompactNumber(int64(reqXP)))
		}

		titleCandidates := []string{
			fmt.Sprintf("%s%s  %s %s%s", cursor, nameBadge, lvlBadge, xpBadge, statusFull),
			fmt.Sprintf("%s%s %s %s%s", cursor, nameBadge, lvlBadge, xpBadge, statusShort),
			fmt.Sprintf("%s%s %s %s%s", cursor, nameBadge, lvlBadge, xpCompactBadge, statusShort),
			fmt.Sprintf("%s%s  %s%s", cursor, nameBadge, lvlBadge, statusShort),
		}
		titleLine := titleCandidates[len(titleCandidates)-1]
		for _, cand := range titleCandidates {
			if renderer.VisibleLen(cand) <= contentWidth {
				titleLine = cand
				break
			}
		}
		lines = append(lines, titleLine)

		effHit := p.EffectiveHit(prog.Level)
		intervalSec := p.Interval.Seconds()

		var statParts []string
		statParts = append(statParts, fmt.Sprintf("%s %d Atk (%.1fs)", t.Combat.Sprint("⚔️"), effHit, intervalSec))
		statParts = append(statParts, fmt.Sprintf("%s %.0f%%", t.Hint.Sprint("Acc:"), p.Chance*100))
		statParts = append(statParts, fmt.Sprintf("%s %.0f%% (x%.1f)", t.CritHit.Sprint("Crit:"), p.CritChance*100, 1.0+p.CritDamage))
		if p.DoubleHit > 0 {
			statParts = append(statParts, fmt.Sprintf("%s %.0f%%", t.DoubleHitBold.Sprint("Double:"), p.DoubleHit*100))
		}

		statsFull := "    " + strings.Join(statParts, "  •  ")
		statsCompact := "    " + strings.Join(statParts, " • ")
		if renderer.VisibleLen(statsFull) <= contentWidth {
			lines = append(lines, statsFull)
		} else if renderer.VisibleLen(statsCompact) <= contentWidth {
			lines = append(lines, statsCompact)
		} else {
			lines = append(lines, "    "+strings.Join(statParts[:2], "  •  "))
			lines = append(lines, "      "+strings.Join(statParts[2:], "  •  "))
		}

		buffSummary := p.BuffSummary()
		buffSingle := fmt.Sprintf("    %s %s", t.LootBold.Sprint("Hero Buff:"), buffSummary)
		if renderer.VisibleLen(buffSingle) <= contentWidth {
			lines = append(lines, buffSingle)
		} else {
			availBuffWidth := max(16, contentWidth-15)
			wrappedBuffs := wrapWords(buffSummary, availBuffWidth)
			for idx, wb := range wrappedBuffs {
				if idx == 0 {
					lines = append(lines, fmt.Sprintf("    %s %s", t.LootBold.Sprint("Hero Buff:"), wb))
				} else {
					lines = append(lines, "               "+wb)
				}
			}
		}

		availDescWidth := max(20, contentWidth-4)
		for _, wl := range wrapWords(p.Description, availDescWidth) {
			lines = append(lines, "    "+t.TextItalic.Sprint(wl))
		}
	} else {
		var lockBadge string
		if p.ID == "chuck" || p.UnlockPercent > 100 {
			lockBadge = t.Error.Sprint("[Requires ???]")
		} else {
			lockBadge = t.Error.Sprintf("[Requires %.0f%% Bestiary]", p.UnlockPercent)
		}

		titleFull := fmt.Sprintf("%s%s  %s", cursor, t.GreyBold.Sprint("??? (Locked Companion)"), lockBadge)
		titleCompact := fmt.Sprintf("%s%s  %s", cursor, t.GreyBold.Sprint("??? (Locked)"), lockBadge)
		if renderer.VisibleLen(titleFull) <= contentWidth {
			lines = append(lines, titleFull)
		} else {
			lines = append(lines, titleCompact)
		}

		statsLine := fmt.Sprintf("    %s ???", t.Hint.Sprint("Combat Stats:"))
		buffLine := fmt.Sprintf("    %s ???", t.Hint.Sprint("Hero Buff:"))
		lines = append(lines, statsLine, buffLine)

		lockedDesc := "Defeat and discover more monsters in the Bestiary to unlock this companion."
		if p.ID == "chuck" || p.UnlockPercent > 100 {
			lockedDesc = "An enigmatic companion shrouded in mystery."
		}
		availDescWidth := max(20, contentWidth-4)
		for _, wl := range wrapWords(lockedDesc, availDescWidth) {
			lines = append(lines, "    "+t.TextItalic.Sprint(wl))
		}
	}
	return lines
}

// FormatPetMenu renders the Pet Companions screen displaying all companions,
// progression levels, attack intervals, accuracy, crits, passive buffs, and controls
// inside the modern framed box styling with interactive arrow navigation and unique thematic borders.
func (t *Theme) FormatPetMenu(
	version string,
	termWidth int,
	statusMsg string,
	pSnap player.Snapshot,
	allPets []*pet.Pet,
	bestiaryPct float64,
	optArgs ...int,
) string {
	selectedIdx := 0
	termHeight := 0
	if len(optArgs) > 0 {
		selectedIdx = optArgs[0]
	}
	if len(optArgs) > 1 {
		termHeight = optArgs[1]
	}

	var sb LineBuilder
	sb.Grow(4096)

	// 1. Logo & Header
	sb.WriteLine(t.FormatSubmenuTopBar(version, termWidth, pSnap, termHeight))
	sb.WriteByte('\n')

	useSideBySide := termWidth >= 104
	boxWidth := min(termWidth-4, 88)
	if useSideBySide {
		boxWidth = min(termWidth-4, 140+max(0, termWidth-140)/2)
	} else if boxWidth < 40 {
		boxWidth = termWidth
	}

	// 2. Active Companion & XP Bar Status Box (Framed in Pet color)
	var companionBadge, xpBadge, xpCompactBadge string
	if pSnap.Pet != nil && pSnap.Pet.Name != "" {
		companionBadge = t.AltTextBold.Sprint("Companion: ") + t.PetBold.Sprint(pSnap.Pet.Name) + t.Hint.Sprintf(" (Lvl %d)", pSnap.Pet.Level)
		if pSnap.Pet.Level >= pet.MaxPetLevel && pSnap.Pet.ID != "chuck" {
			xpGauge := t.renderProgressBar(1.0, 10, t.GoldBold, t.Grey)
			xpBadge = fmt.Sprintf("%s [%s] %s", t.AltTextBold.Sprint("XP:"), xpGauge, t.GoldBold.Sprint("★ MAX"))
			xpCompactBadge = xpBadge
		} else {
			reqXP := max(1.0, pSnap.Pet.ReqXP)
			xpPct := min(1.0, max(0.0, pSnap.Pet.XP/reqXP))
			xpGauge := t.renderProgressBar(xpPct, 10, t.XP, t.Grey)
			xpGaugeShort := t.renderProgressBar(xpPct, 6, t.XP, t.Grey)
			xpBadge = fmt.Sprintf("%s [%s] %s", t.AltTextBold.Sprint("XP:"), xpGauge, t.XP.Sprintf("%.0f/%.0f (%d%%)", pSnap.Pet.XP, reqXP, int(xpPct*100)))
			xpCompactBadge = fmt.Sprintf("%s [%s] %s", t.AltTextBold.Sprint("XP:"), xpGaugeShort, t.XP.Sprintf("%s/%s (%d%%)", renderer.FormatCompactNumber(int64(pSnap.Pet.XP)), renderer.FormatCompactNumber(int64(reqXP)), int(xpPct*100)))
		}
	} else {
		companionBadge = t.AltTextBold.Sprint("Companion: ") + t.Hint.Sprint("None")
		xpGauge := t.renderProgressBar(0.0, 10, t.XP, t.Grey)
		xpBadge = fmt.Sprintf("%s [%s] %s", t.AltTextBold.Sprint("XP:"), xpGauge, t.Hint.Sprint("--/--"))
		xpCompactBadge = xpBadge
	}

	subHeaderFull := fmt.Sprintf("%s    •    %s", companionBadge, xpBadge)
	subHeaderCompact := fmt.Sprintf("%s  •  %s", companionBadge, xpCompactBadge)

	titleLen := renderer.VisibleLen("🐾 Companion Status")
	var statusLines []string
	var statusBoxWidth int
	if renderer.VisibleLen(subHeaderFull)+8 <= boxWidth {
		statusBoxWidth = max(renderer.VisibleLen(subHeaderFull)+8, titleLen+8)
		statusInner := max(10, statusBoxWidth-4)
		statusLines = []string{t.formatTextCenter(subHeaderFull, statusInner)}
	} else if renderer.VisibleLen(subHeaderCompact)+6 <= boxWidth {
		statusBoxWidth = max(renderer.VisibleLen(subHeaderCompact)+6, titleLen+8)
		statusInner := max(10, statusBoxWidth-4)
		statusLines = []string{t.formatTextCenter(subHeaderCompact, statusInner)}
	} else {
		maxLine := max(renderer.VisibleLen(companionBadge), renderer.VisibleLen(xpCompactBadge))
		statusBoxWidth = min(boxWidth, max(maxLine+8, titleLen+8))
		statusInner := max(10, statusBoxWidth-4)
		statusLines = []string{
			t.formatTextCenter(companionBadge, statusInner),
			t.formatTextCenter(xpCompactBadge, statusInner),
		}
	}
	if statusBoxWidth > termWidth {
		statusBoxWidth = termWidth
	}

	statusCard := t.FrameBlock("🐾 Companion Status", statusLines, statusBoxWidth, len(statusLines)+2, t.PetBold)
	for _, l := range statusCard {
		sb.WriteLine(t.formatTextCenter(l, termWidth))
	}
	sb.WriteByte('\n')

	// 3. Companion Roster Box (Side-by-Side Dual Blocks on Wide Screens, or Stacked Single Card)
	if useSideBySide {
		colWidthA := (boxWidth - 2) / 2
		colWidthB := boxWidth - 2 - colWidthA

		half := (len(allPets) + 1) / 2
		var linesA, linesB []string

		for i := 0; i < half; i++ {
			linesA = append(linesA, t.renderPetEntry(allPets[i], i, selectedIdx, pSnap, bestiaryPct, colWidthA-4)...)
			if i < half-1 {
				linesA = append(linesA, t.Hint.Sprint(strings.Repeat("┈", max(1, colWidthA-4))))
			}
		}
		for i := half; i < len(allPets); i++ {
			linesB = append(linesB, t.renderPetEntry(allPets[i], i, selectedIdx, pSnap, bestiaryPct, colWidthB-4)...)
			if i < len(allPets)-1 {
				linesB = append(linesB, t.Hint.Sprint(strings.Repeat("┈", max(1, colWidthB-4))))
			}
		}

		cardHeight := max(len(linesA), len(linesB)) + 2
		cardA := t.FrameBlock("🐾 Pet Companions", linesA, colWidthA, cardHeight, t.PetBold)
		cardB := t.FrameBlock("🐾 Pet Companions", linesB, colWidthB, cardHeight, t.PetBold)

		for _, l := range t.renderSideBySideCards(cardA, cardB, colWidthA, colWidthB, termWidth) {
			sb.WriteLine(l)
		}
	} else {
		var rosterLines []string
		for i, p := range allPets {
			rosterLines = append(rosterLines, t.renderPetEntry(p, i, selectedIdx, pSnap, bestiaryPct, boxWidth-4)...)
			if i < len(allPets)-1 {
				sepLine := t.Hint.Sprint(strings.Repeat("┈", max(1, boxWidth-4)))
				rosterLines = append(rosterLines, sepLine)
			}
		}

		rosterCard := t.FrameBlock("🐾 Pet Companions", rosterLines, boxWidth, len(rosterLines)+2, t.PetBold)
		for _, l := range rosterCard {
			sb.WriteLine(t.formatTextCenter(l, termWidth))
		}
	}

	// 4. Controls Footer
	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(petMenuKeys, petMenuLabels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Use [↑/↓] to select companion, [Enter] to equip/unequip, or [Esc] Back to Logs"), termWidth))
	}
	sb.WriteByte('\n')

	return strings.TrimRight(sb.String(), "\r\n")
}
