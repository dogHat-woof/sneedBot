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
	petMenuKeys   = []string{"↑/↓", "→ / 1-6", "0", "Esc", "qa"}
	petMenuLabels = []string{"Select", "Equip/Toggle", "Unequip", "Back to Logs", "Quit"}
)

// renderPetEntry formats an individual companion entry (unlocked or locked) for display in a card.
func (t *Theme) renderPetEntry(p *pet.Pet, i, selectedIdx int, pSnap player.Snapshot, bestiaryPct float64, contentWidth int) []string {
	cursor := "  "
	if i == selectedIdx {
		cursor = t.GoldBold.Sprint("► ")
	}

	keyBadge := t.OpenBracket + t.ID.Sprintf("%d", i+1) + t.CloseBracket
	prog := pSnap.GetPetProgress(p.ID)
	unlocked := pSnap.HasUnlockedPet(p.ID, bestiaryPct, p)
	isEquipped := (pSnap.EquippedPet == p.ID)

	var lines []string
	if unlocked {
		nameBadge := t.PetBold.Sprint(p.Name)
		var statusBadge string
		if isEquipped {
			statusBadge = "  " + t.Success.Sprint("★ EQUIPPED")
		} else if i == selectedIdx {
			statusBadge = "  " + t.Highlight.Sprint("[ Equip → ]")
		}

		lvlBadge := t.Hint.Sprintf("Lvl %d/%d", prog.Level, pet.MaxPetLevel)
		var xpBadge string
		if prog.Level >= pet.MaxPetLevel {
			xpBadge = t.Gold.Sprint("(★ MAX)")
		} else {
			reqXP := pet.RequiredPetXP(prog.Level)
			xpBadge = t.XP.Sprintf("(%.0f/%.0f XP)", prog.XP, reqXP)
		}

		titleLine := fmt.Sprintf("%s%s %s  %s %s%s", cursor, keyBadge, nameBadge, lvlBadge, xpBadge, statusBadge)

		effHit := p.EffectiveHit(prog.Level)
		intervalSec := p.Interval.Seconds()

		var statParts []string
		statParts = append(statParts, fmt.Sprintf("%s %d Atk (%.1fs)", t.Combat.Sprint("⚔️"), effHit, intervalSec))
		statParts = append(statParts, fmt.Sprintf("%s %.0f%%", t.Hint.Sprint("Acc:"), p.Chance*100))
		statParts = append(statParts, fmt.Sprintf("%s %.0f%% (x%.1f)", t.CritHit.Sprint("Crit:"), p.CritChance*100, 1.0+p.CritDamage))
		if p.DoubleHit > 0 {
			statParts = append(statParts, fmt.Sprintf("%s %.0f%%", t.DoubleHitBold.Sprint("Double:"), p.DoubleHit*100))
		}
		statsLine := "    " + strings.Join(statParts, "  •  ")

		buffLine := fmt.Sprintf("    %s %s", t.LootBold.Sprint("Hero Buff:"), p.BuffSummary())
		descLine := "    " + t.TextItalic.Sprint(p.Description)

		lines = append(lines, titleLine, statsLine, buffLine, descLine)
	} else {
		nameBadge := t.GreyBold.Sprint("??? (Locked Companion)")
		lockBadge := t.Error.Sprintf("[Requires %.0f%% Bestiary]", p.UnlockPercent)
		titleLine := fmt.Sprintf("%s%s %s  %s", cursor, keyBadge, nameBadge, lockBadge)

		statsLine := fmt.Sprintf("    %s %.1f%% / %.0f%%  •  %s ???",
			t.Hint.Sprint("Bestiary Progress:"),
			bestiaryPct,
			p.UnlockPercent,
			t.Hint.Sprint("Combat Stats:"),
		)
		buffLine := fmt.Sprintf("    %s ???", t.Hint.Sprint("Hero Buff:"))
		descLine := fmt.Sprintf("    %s", t.TextItalic.Sprint("Defeat and discover more monsters in the Bestiary to unlock this companion."))

		lines = append(lines, titleLine, statsLine, buffLine, descLine)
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
	boxWidth := min(termWidth, 76)
	if useSideBySide {
		boxWidth = min(termWidth-4, 140+max(0, termWidth-140)/2)
	} else if boxWidth < 40 {
		boxWidth = termWidth
	}

	// 2. Active Companion & Bestiary Status Box (Framed in Pet color)
	activePetName := "None"
	if pSnap.Pet != nil && pSnap.Pet.Name != "" {
		activePetName = t.PetBold.Sprint(pSnap.Pet.Name) + t.Hint.Sprintf(" (Lvl %d)", pSnap.Pet.Level)
	}
	bestiaryBadge := t.LootBold.Sprintf("Bestiary: %.1f%%", bestiaryPct)
	companionBadge := t.AltTextBold.Sprint("Companion: ") + activePetName
	subHeader := fmt.Sprintf("%s    •    %s", companionBadge, bestiaryBadge)

	subLen := renderer.VisibleLen(subHeader)
	titleLen := renderer.VisibleLen("🐾 Companion Status")
	statusBoxWidth := max(subLen+8, titleLen+8)
	if statusBoxWidth > boxWidth {
		statusBoxWidth = boxWidth
	}
	if statusBoxWidth > termWidth {
		statusBoxWidth = termWidth
	}
	statusInner := max(10, statusBoxWidth-4)
	centeredSubHeader := t.formatTextCenter(subHeader, statusInner)

	statusCard := t.FrameBlock("🐾 Companion Status", []string{centeredSubHeader}, statusBoxWidth, 3, t.PetBold)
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
		cardA := t.FrameBlock(fmt.Sprintf("🐾 Companions [1-%d]", half), linesA, colWidthA, cardHeight, t.PetBold)
		cardB := t.FrameBlock(fmt.Sprintf("🐾 Companions [%d-%d]", half+1, len(allPets)), linesB, colWidthB, cardHeight, t.PetBold)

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
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Use [↑/↓] to select, [→] or [1-6] to equip/toggle, [0] unequip, [Esc] Back to Logs"), termWidth))
	}
	sb.WriteByte('\n')

	return strings.TrimRight(sb.String(), "\r\n")
}
