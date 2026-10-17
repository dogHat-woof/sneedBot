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

// FormatPetMenu renders the Pet Companions screen displaying all companions,
// progression levels, attack intervals, accuracy, crits, passive buffs, and controls.
func (t *Theme) FormatPetMenu(
	version string,
	termWidth int,
	statusMsg string,
	pSnap player.Snapshot,
	allPets []*pet.Pet,
	bestiaryPct float64,
) string {
	keys := []string{"1-6", "0", "L", "U", "Z", "S", "C", "H", "Esc"}
	labels := []string{"Equip", "Unequip", "Logs", "Upgrades", "Zones", "Stats", "Themes", "Help", "Back"}

	var sb LineBuilder

	// 1. Logo & Header
	sb.WriteLine(t.formatASCIIBlockCenter(sneedBotLogo(), termWidth))
	sb.WriteByte('\n')
	sb.WriteLine(t.formatTextCenter(t.FormatRainbow(version), termWidth))
	sb.WriteByte('\n')

	// 2. Player Status Bar
	if pSnap.Name != "" {
		sb.WriteString(t.FormatPlayerSummaryBlock(pSnap, termWidth))
		sb.WriteByte('\n')
	}

	// 3. Section Header
	sb.WriteLine(t.formatRainbowHeader("🐾 Pet Companions", termWidth))

	activePetName := "None"
	if pSnap.Pet != nil && pSnap.Pet.Name != "" {
		activePetName = t.PetBold.Sprint(pSnap.Pet.Name) + t.Hint.Sprintf(" (Lvl %d)", pSnap.Pet.Level)
	}
	bestiaryBadge := t.LootBold.Sprintf("Bestiary: %.1f%%", bestiaryPct)
	companionBadge := t.AltTextBold.Sprint("Companion: ") + activePetName
	subHeader := fmt.Sprintf("%s  •  %s", bestiaryBadge, companionBadge)
	sb.WriteLine(t.formatTextCenter(subHeader, termWidth))
	sb.WriteByte('\n')

	type petCard struct {
		titleLine string
		statsLine string
		buffLine  string
		descLine  string
	}
	var cards []petCard
	maxWidth := 0

	for i, p := range allPets {
		keyBadge := t.OpenBracket + t.ID.Sprintf("%d", i+1) + t.CloseBracket
		prog := pSnap.GetPetProgress(p.ID)
		unlocked := pSnap.HasUnlockedPet(p.ID, bestiaryPct, p)
		isEquipped := (pSnap.EquippedPet == p.ID)

		var titleLine, statsLine, buffLine, descLine string

		if unlocked {
			nameBadge := t.PetBold.Sprint(p.Name)
			var statusBadge string
			if isEquipped {
				statusBadge = "  " + t.Success.Sprint("★ EQUIPPED")
			}

			lvlBadge := t.Hint.Sprintf("Lvl %d/%d", prog.Level, pet.MaxPetLevel)
			var xpBadge string
			if prog.Level >= pet.MaxPetLevel {
				xpBadge = t.Gold.Sprint("(★ MAX)")
			} else {
				reqXP := pet.RequiredPetXP(prog.Level)
				xpBadge = t.XP.Sprintf("(%.0f/%.0f XP)", prog.XP, reqXP)
			}

			titleLine = fmt.Sprintf("%s %s  %s %s%s", keyBadge, nameBadge, lvlBadge, xpBadge, statusBadge)

			effHit := p.EffectiveHit(prog.Level)
			intervalSec := p.Interval.Seconds()

			var statParts []string
			statParts = append(statParts, fmt.Sprintf("%s %d Atk (%.1fs)", t.Combat.Sprint("⚔️"), effHit, intervalSec))
			statParts = append(statParts, fmt.Sprintf("%s %.0f%%", t.Hint.Sprint("Acc:"), p.Chance*100))
			statParts = append(statParts, fmt.Sprintf("%s %.0f%% (x%.1f)", t.CritHit.Sprint("Crit:"), p.CritChance*100, 1.0+p.CritDamage))
			if p.DoubleHit > 0 {
				statParts = append(statParts, fmt.Sprintf("%s %.0f%%", t.DoubleHitBold.Sprint("Double:"), p.DoubleHit*100))
			}
			statsLine = "    " + strings.Join(statParts, "  •  ")

			buffLine = fmt.Sprintf("    %s %s", t.LootBold.Sprint("Hero Buff:"), p.BuffSummary())
			descLine = "    " + t.TextItalic.Sprint(p.Description)
		} else {
			nameBadge := t.GreyBold.Sprint("??? (Locked Companion)")
			lockBadge := t.Error.Sprintf("[Requires %.0f%% Bestiary]", p.UnlockPercent)
			titleLine = fmt.Sprintf("%s %s  %s", keyBadge, nameBadge, lockBadge)

			statsLine = fmt.Sprintf("    %s %.1f%% / %.0f%%  •  %s ???",
				t.Hint.Sprint("Bestiary Progress:"),
				bestiaryPct,
				p.UnlockPercent,
				t.Hint.Sprint("Combat Stats:"),
			)
			buffLine = fmt.Sprintf("    %s ???", t.Hint.Sprint("Hero Buff:"))
			descLine = fmt.Sprintf("    %s", t.TextItalic.Sprint("Defeat and discover more monsters in the Bestiary to unlock this companion."))
		}

		maxWidth = max(maxWidth,
			renderer.VisibleLen(titleLine),
			renderer.VisibleLen(statsLine),
			renderer.VisibleLen(buffLine),
			renderer.VisibleLen(descLine),
		)

		cards = append(cards, petCard{
			titleLine: titleLine,
			statsLine: statsLine,
			buffLine:  buffLine,
			descLine:  descLine,
		})
	}

	leftPaddingLen := max(0, (termWidth-maxWidth)/2)
	leftIndent := strings.Repeat(" ", leftPaddingLen)

	for _, c := range cards {
		sb.WriteLine(leftIndent + c.titleLine)
		sb.WriteLine(leftIndent + c.statsLine)
		sb.WriteLine(leftIndent + c.buffLine)
		sb.WriteLine(leftIndent + c.descLine)
		sb.WriteByte('\n')
	}

	// 4. Controls Footer
	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(keys, labels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Enter 1-6 to equip/toggle companion, [0] to unequip"), termWidth))
	}
	sb.WriteString(t.inputFormatter(">>"))

	return strings.TrimRight(sb.String(), "\r\n")
}
