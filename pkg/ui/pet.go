// pet.go formats the Pet Companions menu, presenting unlocked companions,
// combat statistics, passive player buffs, and equip statuses.

package ui

import (
	"fmt"
	"strings"

	"sneeder/pkg/pet"
	"sneeder/pkg/player"
)

var (
	petMenuKeys   = []string{"↑/↓", "→ / 1-6", "0", "Esc", "qa"}
	petMenuLabels = []string{"Select", "Equip/Toggle", "Unequip", "Back to Logs", "Quit"}
)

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
	if termHeight == 0 || termHeight >= 32 {
		sb.WriteLine(t.formatASCIIBlockCenter(sneedBotLogo(), termWidth))
		sb.WriteByte('\n')
	}
	sb.WriteLine(t.formatTextCenter(t.FormatRainbow(version), termWidth))
	sb.WriteByte('\n')

	boxWidth := min(termWidth, 76)
	if boxWidth < 40 {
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

	statusCard := t.FrameBlock("🐾 Companion Status", []string{subHeader}, boxWidth, 3, t.PetBold)
	for _, l := range statusCard {
		sb.WriteLine(t.formatTextCenter(l, termWidth))
	}
	sb.WriteByte('\n')

	// 3. Companion Roster Box (Framed in Pet color)
	var rosterLines []string
	for i, p := range allPets {
		cursor := "  "
		if i == selectedIdx {
			cursor = t.GoldBold.Sprint("► ")
		}

		keyBadge := t.OpenBracket + t.ID.Sprintf("%d", i+1) + t.CloseBracket
		prog := pSnap.GetPetProgress(p.ID)
		unlocked := pSnap.HasUnlockedPet(p.ID, bestiaryPct, p)
		isEquipped := (pSnap.EquippedPet == p.ID)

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

			rosterLines = append(rosterLines, titleLine, statsLine, buffLine, descLine)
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

			rosterLines = append(rosterLines, titleLine, statsLine, buffLine, descLine)
		}

		if i < len(allPets)-1 {
			sepLine := t.Hint.Sprint(strings.Repeat("┈", max(1, boxWidth-4)))
			rosterLines = append(rosterLines, sepLine)
		}
	}

	rosterCard := t.FrameBlock("🐾 Pet Companions", rosterLines, boxWidth, len(rosterLines)+2, t.PetBold)
	for _, l := range rosterCard {
		sb.WriteLine(t.formatTextCenter(l, termWidth))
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
	sb.WriteString(t.inputFormatter(">>"))

	return strings.TrimRight(sb.String(), "\r\n")
}
