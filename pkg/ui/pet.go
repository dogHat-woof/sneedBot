// pet.go formats the Pet Companions menu, presenting unlocked companions,
// combat statistics, passive player buffs, equip statuses, companion empowerments,
// Abyssal pet masteries, and the companion casino.

package ui

import (
	"fmt"
	"strings"

	"github.com/fatih/color"

	"sneeder/pkg/pet"
	"sneeder/pkg/player"
	"sneeder/pkg/renderer"
)

// PetMenuTab represents the active view within the Pet system.
type PetMenuTab int

const (
	TabPetRoster PetMenuTab = iota
	TabPetUpgrades
	TabPetAbyssal
	TabPetCasino
)

var (
	petMenuKeys      = []string{"Tab", "↑/↓", "Enter", "Esc", "qa"}
	petMenuLabels    = []string{"Tabs", "Select", "Equip/Unequip", "Back to Logs", "Quit"}
	petUpgradeKeys   = []string{"Tab", "↑/↓", "→", "Esc", "qa"}
	petUpgradeLabels = []string{"Tabs", "Select", "Upgrade", "Back to Logs", "Quit"}
	petAbyssalKeys   = []string{"Tab", "↑/↓", "→", "Esc", "qa"}
	petAbyssalLabels = []string{"Tabs", "Select", "Upgrade/Smelt", "Back to Logs", "Quit"}
	petCasinoKeys    = []string{"Tab", "↑/↓", "→", "Esc", "qa"}
	petCasinoLabels  = []string{"Tabs", "Select", "Roll", "Back to Logs", "Quit"}
)

// formatPetTabBar renders the navigation bar for Pet Companions > Pet Upgrades > [Pet Abyssal].
func (t *Theme) formatPetTabBar(activeTab PetMenuTab, termWidth int, hasAbyssal bool) string {
	type tabEntry struct {
		id        PetMenuTab
		fullTitle string
		shortName string
	}

	var tabs []tabEntry
	if hasAbyssal {
		tabs = []tabEntry{
			{TabPetRoster, "Pet Companions", "Companions"},
			{TabPetUpgrades, "Pet Upgrades", "Upgrades"},
			{TabPetAbyssal, "Pet Abyssal", "Abyssal"},
		}
	} else {
		tabs = []tabEntry{
			{TabPetRoster, "Pet Companions", "Companions"},
			{TabPetUpgrades, "Pet Upgrades", "Upgrades"},
		}
	}

	buildParts := func(useShort bool) []string {
		var p []string
		for _, tab := range tabs {
			isActive := tab.id == activeTab
			title := tab.fullTitle
			if useShort {
				title = tab.shortName
			}
			var label string
			if isActive {
				label = fmt.Sprintf("[ %s (Active) ]", title)
				p = append(p, t.GoldBold.Sprint(label))
			} else {
				label = fmt.Sprintf("[ %s ]", title)
				p = append(p, t.Hint.Sprint(label))
			}
		}
		return p
	}

	sep := "  "
	if termWidth >= 95 {
		sep = "    "
	}

	fullParts := buildParts(false)
	fullLine := strings.Join(fullParts, sep)
	if renderer.VisibleLen(fullLine) <= termWidth {
		return t.formatTextCenter(fullLine, termWidth)
	}

	shortParts := buildParts(true)
	shortLine := strings.Join(shortParts, "  ")
	if renderer.VisibleLen(shortLine) <= termWidth {
		return t.formatTextCenter(shortLine, termWidth)
	}

	mid := (len(shortParts) + 1) / 2
	line1 := strings.Join(shortParts[:mid], "  ")
	line2 := strings.Join(shortParts[mid:], "  ")
	return t.formatTextCenter(line1, termWidth) + "\n" + t.formatTextCenter(line2, termWidth)
}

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

		upgPct := prog.UpgradePct() * 100.0
		upgCount := prog.TotalUpgradesPurchased()
		maxUpg := prog.MaxUpgrades()
		upgGauge := t.renderProgressBar(prog.UpgradePct(), 8, t.PetBold, t.Grey)
		var upgLine string
		if prog.IsMaxed() {
			upgLine = fmt.Sprintf("    %s [%s] %s", t.PetBold.Sprint("Upgrades:"), upgGauge, t.GoldBold.Sprint("★ 100% MAX"))
		} else {
			upgFull := fmt.Sprintf("    %s [%s] %s", t.PetBold.Sprint("Upgrades:"), upgGauge, t.PetBold.Sprintf("%.1f%% (%d/%d)", upgPct, upgCount, maxUpg))
			upgShort := fmt.Sprintf("    %s [%s] %s", t.PetBold.Sprint("Upgrades:"), upgGauge, t.PetBold.Sprintf("%.1f%%", upgPct))
			if renderer.VisibleLen(upgFull) <= contentWidth {
				upgLine = upgFull
			} else {
				upgLine = upgShort
			}
		}
		lines = append(lines, upgLine)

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
		upgLine := fmt.Sprintf("    %s ???", t.Hint.Sprint("Upgrades:"))
		lines = append(lines, statsLine, buffLine, upgLine)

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

	hasAbyssal := pSnap.IsEquippedPetMaxed()
	sb.WriteLine(t.formatPetTabBar(TabPetRoster, termWidth, hasAbyssal))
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

	usedTopLines := strings.Count(sb.String(), "\n")
	availLines := 0
	if termHeight > 0 {
		availLines = max(8, termHeight-usedTopLines-6)
	}

	curPage := 0
	totalPages := 1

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
		if availLines > 0 && cardHeight > availLines && len(allPets) > 2 {
			petsPerCol := max(1, (availLines-2)/6)
			petsPerPage := petsPerCol * 2
			totalPages = (len(allPets) + petsPerPage - 1) / petsPerPage
			curPage = min(totalPages-1, max(0, selectedIdx/petsPerPage))
			var pageStarts []int
			for p := 0; p < totalPages; p++ {
				pageStarts = append(pageStarts, p*petsPerPage)
			}
			setPaginationState(curPage, totalPages, pageStarts)

			pStart := curPage * petsPerPage
			pEnd := min(len(allPets), pStart+petsPerPage)
			pSlice := allPets[pStart:pEnd]
			pHalf := (len(pSlice) + 1) / 2
			linesA = nil
			linesB = nil
			for i := 0; i < pHalf; i++ {
				linesA = append(linesA, t.renderPetEntry(pSlice[i], pStart+i, selectedIdx, pSnap, bestiaryPct, colWidthA-4)...)
				if i < pHalf-1 {
					linesA = append(linesA, t.Hint.Sprint(strings.Repeat("┈", max(1, colWidthA-4))))
				}
			}
			for i := pHalf; i < len(pSlice); i++ {
				linesB = append(linesB, t.renderPetEntry(pSlice[i], pStart+i, selectedIdx, pSnap, bestiaryPct, colWidthB-4)...)
				if i < len(pSlice)-1 {
					linesB = append(linesB, t.Hint.Sprint(strings.Repeat("┈", max(1, colWidthB-4))))
				}
			}
			cardHeight = max(len(linesA), len(linesB)) + 2
		} else {
			setPaginationState(0, 1, []int{0})
		}

		rosterTitle := "🐾 Pet Companions"
		if totalPages > 1 {
			rosterTitle = fmt.Sprintf("🐾 Pet Companions (Page %d/%d)", curPage+1, totalPages)
		}
		cardA := t.FrameBlock(rosterTitle, linesA, colWidthA, cardHeight, t.PetBold)
		cardB := t.FrameBlock(rosterTitle, linesB, colWidthB, cardHeight, t.PetBold)

		for _, l := range t.renderSideBySideCards(cardA, cardB, colWidthA, colWidthB, termWidth) {
			sb.WriteLine(l)
		}
	} else {
		petEntries := make([][]string, len(allPets))
		for i, p := range allPets {
			petEntries[i] = t.renderPetEntry(p, i, selectedIdx, pSnap, bestiaryPct, boxWidth-4)
		}

		type petPageRange struct {
			start int
			end   int
		}
		var pages []petPageRange
		var pageStarts []int
		if availLines <= 0 || len(petEntries) == 0 {
			pages = []petPageRange{{0, max(0, len(petEntries)-1)}}
			pageStarts = []int{0}
		} else {
			availInner := max(5, availLines-2)
			i := 0
			for i < len(petEntries) {
				start := i
				curH := len(petEntries[i])
				i++
				for i < len(petEntries) {
					nextH := 1 + len(petEntries[i])
					if curH+nextH <= availInner {
						curH += nextH
						i++
					} else {
						break
					}
				}
				pages = append(pages, petPageRange{start, i - 1})
				pageStarts = append(pageStarts, start)
			}
		}

		totalPages = len(pages)
		for pIdx, pr := range pages {
			if selectedIdx >= pr.start && selectedIdx <= pr.end {
				curPage = pIdx
				break
			}
			if selectedIdx > pr.end {
				curPage = pIdx
			}
		}
		setPaginationState(curPage, totalPages, pageStarts)

		var rosterLines []string
		if len(petEntries) > 0 {
			pr := pages[curPage]
			for i := pr.start; i <= pr.end; i++ {
				rosterLines = append(rosterLines, petEntries[i]...)
				if i < pr.end {
					sepLine := t.Hint.Sprint(strings.Repeat("┈", max(1, boxWidth-4)))
					rosterLines = append(rosterLines, sepLine)
				}
			}
		}

		rosterTitle := "🐾 Pet Companions"
		if totalPages > 1 {
			rosterTitle = fmt.Sprintf("🐾 Pet Companions (Page %d/%d)", curPage+1, totalPages)
		}
		rosterCard := t.FrameBlock(rosterTitle, rosterLines, boxWidth, len(rosterLines)+2, t.PetBold)
		for _, l := range rosterCard {
			sb.WriteLine(t.formatTextCenter(l, termWidth))
		}
	}

	// 4. Controls Footer
	keys, labels := injectPageKey(petMenuKeys, petMenuLabels, curPage, totalPages)
	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(keys, labels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else if totalPages > 1 {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprintf("Page %d/%d • Use [↑/↓] select, [N/P] next/prev page, [Enter] equip/unequip, or [Esc] Back", curPage+1, totalPages), termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Use [↑/↓] to select companion, [Enter] to equip/unequip, or [Esc] Back to Logs"), termWidth))
	}
	sb.WriteByte('\n')

	return strings.TrimRight(sb.String(), "\r\n")
}

// FormatPetUpgradesMenu renders the companion empowerments tab where players can spend
// Companion Crystals (💎) to advance 7 core companion stats up to Level 99.
func (t *Theme) FormatPetUpgradesMenu(
	version string,
	termWidth int,
	statusMsg string,
	pSnap player.Snapshot,
	selectedIdx int,
	termHeight ...int,
) string {
	th := 0
	if len(termHeight) > 0 {
		th = termHeight[0]
	}

	var sb LineBuilder
	sb.Grow(4096)

	// 1. Logo & Header
	sb.WriteLine(t.FormatSubmenuTopBar(version, termWidth, pSnap, th))
	sb.WriteByte('\n')

	hasAbyssal := pSnap.IsEquippedPetMaxed()
	sb.WriteLine(t.formatPetTabBar(TabPetUpgrades, termWidth, hasAbyssal))
	sb.WriteByte('\n')

	boxWidth := min(termWidth-4, 88)
	if boxWidth < 40 {
		boxWidth = termWidth
	}
	innerWidth := max(10, boxWidth-4)

	// 2. Centered Block showing Companion Crystals & Tickets
	crystalsStr := fmt.Sprintf("%s  •  %s",
		t.PetBold.Sprintf("%s%d Companion Crystals", padIcon("💎"), pSnap.CompanionCrystal),
		t.TicketBold.Sprintf("%s%d Tickets", padIcon("🎟️"), pSnap.Ticket),
	)
	treasuryCard := t.FrameBlock("💎 Companion Resources", []string{t.formatTextCenter(crystalsStr, innerWidth)}, boxWidth, 3, t.PetBold)
	for _, l := range treasuryCard {
		sb.WriteLine(t.formatTextCenter(l, termWidth))
	}
	sb.WriteByte('\n')

	usedTopLines := strings.Count(sb.String(), "\n")
	availLines := 0
	if th > 0 {
		availLines = max(8, th-usedTopLines-6)
	}

	curPage := 0
	totalPages := 1

	// 3. Upgrades Body
	if pSnap.EquippedPet == "" || pSnap.Pet == nil {
		noPetLines := []string{
			t.formatTextCenter(t.Hint.Sprint("No Companion Equipped!"), innerWidth),
			t.formatTextCenter(t.AltText.Sprint("Equip a pet in the [Companions] tab to empower its combat capabilities."), innerWidth),
		}
		card := t.FrameBlock("🐾 Companion Empowerments", noPetLines, boxWidth, 4, t.PetBold)
		for _, l := range card {
			sb.WriteLine(t.formatTextCenter(l, termWidth))
		}
		setPaginationState(0, 1, []int{0})
	} else {
		petSnap := pSnap.Pet
		prog := pSnap.GetPetProgress(pSnap.EquippedPet)

		hdr := fmt.Sprintf("%s  •  %s",
			t.PetBold.Sprintf("🐾 %s (Lvl %d)", petSnap.Name, petSnap.Level),
			t.GoldBold.Sprintf("Empowerments: %d/%d (%.1f%%)", prog.TotalUpgradesPurchased(), prog.MaxUpgrades(), prog.UpgradePct()*100),
		)
		hdrLines := []string{t.formatTextCenter(hdr, innerWidth), ""}

		type petUpgradeItem struct {
			cursor      string
			nameBadge   string
			lvlBadge    string
			statStr     string
			costBadge   string
			actionBadge string
			rawStatLen  int
			rawCostLen  int
		}

		var items []petUpgradeItem
		maxStatLen := 0
		maxCostLen := 0

		for idx, u := range pet.AllPetUpgradeTypes {
			curLvl := prog.Upgrades.Get(u)
			isMaxed := curLvl >= pet.MaxUpgradeLevel
			cost := pet.CalculatePetUpgradeCost(curLvl)
			canAfford := pSnap.CompanionCrystal >= cost

			cursor := "  "
			if idx == selectedIdx {
				cursor = t.GoldBold.Sprint("► ")
			}

			var lvlBadge string
			if isMaxed {
				lvlBadge = padRight(t.GoldBold.Sprint("★ MAX (99)"), 10)
			} else {
				lvlBadge = padRight(t.Hint.Sprintf("Lvl %2d/99", curLvl), 10)
			}

			var curValStr, nextValStr string
			switch u {
			case pet.UpgradeAttack:
				curValStr = fmt.Sprintf("+%d Atk", curLvl*2)
				nextValStr = fmt.Sprintf("+%d Atk", (curLvl+1)*2)
			case pet.UpgradeHitChance:
				curValStr = fmt.Sprintf("+%.1f%% Acc", float64(curLvl)*0.3)
				nextValStr = fmt.Sprintf("+%.1f%% Acc", float64(curLvl+1)*0.3)
			case pet.UpgradeCritChance:
				curValStr = fmt.Sprintf("+%.1f%% Crit", float64(curLvl)*0.3)
				nextValStr = fmt.Sprintf("+%.1f%% Crit", float64(curLvl+1)*0.3)
			case pet.UpgradeCritDamage:
				curValStr = fmt.Sprintf("+%.0f%% Crit Dmg", float64(curLvl)*1.0)
				nextValStr = fmt.Sprintf("+%.0f%% Crit Dmg", float64(curLvl+1)*1.0)
			case pet.UpgradeSpeed:
				curValStr = fmt.Sprintf("-%dms Spd", curLvl*30)
				nextValStr = fmt.Sprintf("-%dms Spd", (curLvl+1)*30)
			case pet.UpgradeDoubleHit:
				curValStr = fmt.Sprintf("+%.1f%% Double", float64(curLvl)*0.3)
				nextValStr = fmt.Sprintf("+%.1f%% Double", float64(curLvl+1)*0.3)
			case pet.UpgradeHeroBuff:
				curValStr = fmt.Sprintf("+%.1f%% Buff", float64(curLvl)/99.0*100)
				nextValStr = fmt.Sprintf("+%.1f%% Buff", float64(curLvl+1)/99.0*100)
			}

			var statStr string
			if isMaxed {
				statStr = t.GoldBold.Sprint(curValStr)
			} else {
				statStr = fmt.Sprintf("%s ➔ %s", curValStr, nextValStr)
			}

			var costBadge string
			if isMaxed {
				costBadge = t.GoldBold.Sprint("[ MAX ]")
			} else if canAfford {
				costBadge = t.PetBold.Sprintf("%s%d", padIcon("💎"), cost)
			} else {
				costBadge = t.Grey.Sprintf("%s%d", padIcon("💎"), cost)
			}

			var actionBadge string
			if idx == selectedIdx {
				if isMaxed {
					actionBadge = t.GoldBold.Sprint("[ MAXED ]")
				} else if canAfford {
					actionBadge = t.Highlight.Sprint("[ Enter: Buy ]")
				} else {
					actionBadge = t.Error.Sprintf("[ Need %d 💎 ]", cost-pSnap.CompanionCrystal)
				}
			}

			nameBadge := padRight(fmt.Sprintf("%s%s", padIcon(u.Icon()), u.Name()), 17)
			statVisLen := renderer.VisibleLen(statStr)
			if statVisLen > maxStatLen {
				maxStatLen = statVisLen
			}
			costVisLen := renderer.VisibleLen(costBadge)
			if costVisLen > maxCostLen {
				maxCostLen = costVisLen
			}

			items = append(items, petUpgradeItem{
				cursor:      cursor,
				nameBadge:   nameBadge,
				lvlBadge:    lvlBadge,
				statStr:     statStr,
				costBadge:   costBadge,
				actionBadge: actionBadge,
				rawStatLen:  statVisLen,
				rawCostLen:  costVisLen,
			})
		}

		targetCostWidth := max(6, maxCostLen)
		statColWidth := maxStatLen

		var itemRows []string
		for _, it := range items {
			statBadge := padRight(it.statStr, statColWidth)
			costCol := padRight(it.costBadge, targetCostWidth)

			row := fmt.Sprintf("%s%s  %s  %s  %s", it.cursor, it.nameBadge, it.lvlBadge, statBadge, costCol)
			if it.actionBadge != "" {
				availForAction := innerWidth - renderer.VisibleLen(row) - 1
				if availForAction >= renderer.VisibleLen(it.actionBadge) {
					row += " " + it.actionBadge
				} else if availForAction >= 7 && strings.Contains(it.actionBadge, "Buy") {
					row += " " + t.Highlight.Sprint("[ Buy ]")
				}
			}

			if renderer.VisibleLen(row) > innerWidth {
				row = renderer.TruncateVisible(row, innerWidth)
			}
			itemRows = append(itemRows, row)
		}

		var blocks []paginatedBlock
		fullUpgRows := append(append([]string(nil), hdrLines...), itemRows...)
		if availLines <= 0 || len(fullUpgRows)+2 <= availLines {
			card := t.FrameBlock("🐾 Companion Empowerments", fullUpgRows, boxWidth, len(fullUpgRows)+2, t.PetBold)
			blocks = append(blocks, t.centerCardBlock(card, termWidth, 0, len(itemRows)-1))
		} else {
			chunkSize := max(4, availLines-4)
			for start := 0; start < len(itemRows); start += chunkSize {
				end := min(len(itemRows), start+chunkSize)
				slice := append(append([]string(nil), hdrLines...), itemRows[start:end]...)
				card := t.FrameBlock("🐾 Companion Empowerments", slice, boxWidth, len(slice)+2, t.PetBold)
				blocks = append(blocks, t.centerCardBlock(card, termWidth, start, end-1))
			}
		}

		baseCasinoIdx := len(pet.AllPetUpgradeTypes)
		casinoRows := t.buildPetCasinoLines(pSnap, false, selectedIdx, baseCasinoIdx, innerWidth)
		casinoCard := t.FrameBlock(fmt.Sprintf("%sThe Lucky Pet Casino", padIcon("🎰")), casinoRows, boxWidth, len(casinoRows)+2, t.GoldBold)
		blocks = append(blocks, t.centerCardBlock(casinoCard, termWidth, baseCasinoIdx, baseCasinoIdx+1))

		var activeBlocks []paginatedBlock
		activeBlocks, curPage, totalPages = paginateBlocks(blocks, selectedIdx, availLines)
		for bIdx, b := range activeBlocks {
			if bIdx > 0 {
				sb.WriteByte('\n')
			}
			for _, l := range b.lines {
				sb.WriteLine(l)
			}
		}
	}

	// 4. Controls Footer
	keys, labels := injectPageKey(petUpgradeKeys, petUpgradeLabels, curPage, totalPages)
	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(keys, labels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else if totalPages > 1 {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprintf("Page %d/%d • Use [↑/↓] select, [N/P] next/prev page, [Enter/→] buy/roll, or [Tab] Switch Tabs", curPage+1, totalPages), termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Use [↑/↓] to select empowerment/casino, [Enter/→] to buy/roll, or [Tab] Switch Tabs"), termWidth))
	}
	sb.WriteByte('\n')

	return strings.TrimRight(sb.String(), "\r\n")
}

// buildPetCasinoLines builds the embedded Pet Casino box rows for Pet Upgrades (normal) or Pet Abyssal (abyssal).
func (t *Theme) buildPetCasinoLines(pSnap player.Snapshot, isAbyssal bool, selectedIdx, baseIdx, innerWidth int) []string {
	type casinoOption struct {
		name   string
		cost   string
		desc   string
		afford bool
	}

	petName := "Companion"
	if pSnap.Pet != nil && pSnap.Pet.Name != "" {
		petName = pSnap.Pet.Name
	}

	var (
		cursorColor *color.Color
		headerLine1 string
		headerLine2 string
		options     []casinoOption
	)

	if isAbyssal {
		cursorColor = t.PurpleBold
		headerLine1 = fmt.Sprintf("%s  •  %s %s",
			t.TicketBold.Sprintf("%s%d Tickets Available", padIcon("🎟️"), pSnap.Ticket),
			t.PurpleBold.Sprint("10% Success"),
			t.Hint.Sprint("/ 90% Fizzle"),
		)
		headerLine2 = fmt.Sprintf("10%% chance per ticket grants 1 random Abyssal Mastery for %s; 90%% chance yields nothing.", petName)
		allCostStr := t.TicketBold.Sprintf("%sAll (%d) Tickets", padIcon("🎟️"), pSnap.Ticket)
		if innerWidth < 64 {
			allCostStr = t.TicketBold.Sprintf("%sAll (%d)", padIcon("🎟️"), pSnap.Ticket)
		}
		options = []casinoOption{
			{
				name:   "Roll 1 Ticket",
				cost:   t.TicketBold.Sprintf("%s1 Ticket", padIcon("🎟️")),
				desc:   t.AltText.Sprint("10% Mastery / 90% Fizzle"),
				afford: pSnap.Ticket >= 1,
			},
			{
				name:   "Roll ALL Tickets",
				cost:   allCostStr,
				desc:   t.AltText.Sprint("Roll all tickets at 10% odds"),
				afford: pSnap.Ticket >= 1,
			},
		}
	} else {
		cursorColor = t.GoldBold
		redeemedCount := pSnap.Meta.TicketsRedeemed
		progressInCycle := int(redeemedCount % 5)
		var bonusDesc string
		if progressInCycle == 4 {
			bonusDesc = t.GoldBold.Sprint("★ 3+ BONUS NEXT! (4/5)")
		} else {
			bonusDesc = t.Hint.Sprintf("3+ Bonus: %d/5", progressInCycle)
		}

		headerLine1 = fmt.Sprintf("%s  •  %s",
			t.TicketBold.Sprintf("%s%d Tickets Available", padIcon("🎟️"), pSnap.Ticket),
			bonusDesc,
		)
		headerLine2 = fmt.Sprintf("0-5 %s Empowerments per ticket (5 is rare). Every 5th ticket guarantees 3+ upgrades!", petName)
		options = []casinoOption{
			{
				name:   "Roll 1 Ticket",
				cost:   t.TicketBold.Sprintf("%s1 Ticket", padIcon("🎟️")),
				desc:   t.AltText.Sprint("0-5 Upgrades (5 is rare)"),
				afford: pSnap.Ticket >= 1,
			},
			{
				name:   "Roll 5 Tickets",
				cost:   t.TicketBold.Sprintf("%s5 Tickets", padIcon("🎟️")),
				desc:   t.AltText.Sprint("5 Rolls (★ 3+ Bonus)"),
				afford: pSnap.Ticket >= 5,
			},
		}
	}

	var casinoRows []string
	casinoRows = append(casinoRows, t.formatTextCenter(headerLine1, innerWidth))
	descColor := t.AltText
	if isAbyssal {
		descColor = t.Hint
	}
	for _, wl := range wrapWords(headerLine2, innerWidth) {
		casinoRows = append(casinoRows, t.formatTextCenter(descColor.Sprint(wl), innerWidth))
	}
	casinoRows = append(casinoRows, "")

	maxCostLen := 0
	for _, opt := range options {
		if l := renderer.VisibleLen(opt.cost); l > maxCostLen {
			maxCostLen = l
		}
	}

	for i, opt := range options {
		idx := baseIdx + i
		cursor := "  "
		if idx == selectedIdx {
			cursor = cursorColor.Sprint("► ")
		}

		nameStr := padRight(opt.name, 16)
		costStr := padRight(opt.cost, maxCostLen)

		var actionBadge string
		if opt.afford {
			if idx == selectedIdx {
				actionBadge = t.Highlight.Sprint("[ Roll → ]")
			} else {
				actionBadge = t.GreenBold.Sprint("[ Roll → ]")
			}
		} else {
			actionBadge = t.Hint.Sprint("[ Roll → ]")
		}

		leftFull := fmt.Sprintf("%s%s %s %s %s %s", cursor, t.TextBold.Sprint(nameStr), t.Pipe, costStr, t.Pipe, opt.desc)
		leftCompact := fmt.Sprintf("%s%s %s %s", cursor, t.TextBold.Sprint(nameStr), t.Pipe, costStr)

		actLen := renderer.VisibleLen(actionBadge)
		var left string
		if renderer.VisibleLen(leftFull)+2+actLen <= innerWidth {
			left = leftFull
		} else {
			left = leftCompact
		}

		used := renderer.VisibleLen(left)
		if used+2+actLen <= innerWidth {
			spaces := getSpaces(innerWidth - used - actLen)
			casinoRows = append(casinoRows, left+spaces+actionBadge)
		} else if used <= innerWidth {
			casinoRows = append(casinoRows, left)
		} else {
			casinoRows = append(casinoRows, renderer.TruncateVisible(left, innerWidth))
		}
	}

	return casinoRows
}

// FormatPetAbyssalMenu renders the Abyssal companion upgrades tab where players can spend
// Night Crystals (🔮) to endlessly enhance a fully maxed companion, and smelt Companion Crystals into Night Crystals.
func (t *Theme) FormatPetAbyssalMenu(
	version string,
	termWidth int,
	statusMsg string,
	pSnap player.Snapshot,
	selectedIdx int,
	termHeight ...int,
) string {
	th := 0
	if len(termHeight) > 0 {
		th = termHeight[0]
	}

	var sb LineBuilder
	sb.Grow(4096)

	// 1. Logo & Header
	sb.WriteLine(t.FormatSubmenuTopBar(version, termWidth, pSnap, th))
	sb.WriteByte('\n')

	sb.WriteLine(t.formatPetTabBar(TabPetAbyssal, termWidth, true))
	sb.WriteByte('\n')

	boxWidth := min(termWidth-4, 88)
	if boxWidth < 40 {
		boxWidth = termWidth
	}
	innerWidth := max(10, boxWidth-4)

	// 2. Centered Block showing Night Crystals & Companion Crystals
	treasuryStr := fmt.Sprintf("%s  •  %s",
		t.PurpleBold.Sprintf("%s%d Night Crystals", padIcon("🔮"), pSnap.NightCrystal),
		t.PetBold.Sprintf("%s%d Companion Crystals", padIcon("💎"), pSnap.CompanionCrystal),
	)
	treasuryCard := t.FrameBlock("🔮 Abyssal Treasury", []string{t.formatTextCenter(treasuryStr, innerWidth)}, boxWidth, 3, t.PurpleBold)
	for _, l := range treasuryCard {
		sb.WriteLine(t.formatTextCenter(l, termWidth))
	}
	sb.WriteByte('\n')

	usedTopLines := strings.Count(sb.String(), "\n")
	availLines := 0
	if th > 0 {
		availLines = max(8, th-usedTopLines-6)
	}

	curPage := 0
	totalPages := 1

	// 3. Abyssal Masteries Body
	if pSnap.EquippedPet == "" || pSnap.Pet == nil || !pSnap.IsEquippedPetMaxed() {
		noPetLines := []string{
			t.formatTextCenter(t.Hint.Sprint("Abyssal Realm Locked"), innerWidth),
			t.formatTextCenter(t.AltText.Sprint("Equip a companion with all 7 empowerments at Level 99 to unlock Abyssal Masteries."), innerWidth),
		}
		card := t.FrameBlock("🔮 Pet Abyssal Masteries", noPetLines, boxWidth, 4, t.PurpleBold)
		for _, l := range card {
			sb.WriteLine(t.formatTextCenter(l, termWidth))
		}
		setPaginationState(0, 1, []int{0})
	} else {
		petSnap := pSnap.Pet
		prog := pSnap.GetPetProgress(pSnap.EquippedPet)

		hdr := fmt.Sprintf("%s  •  %s",
			t.PurpleBold.Sprintf("🔮 %s", petSnap.Name),
			t.GoldBold.Sprint("Endless Abyssal Mastery"),
		)
		hdrLines := []string{t.formatTextCenter(hdr, innerWidth), ""}

		type petPrestigeItem struct {
			cursor      string
			nameBadge   string
			lvlBadge    string
			statStr     string
			costBadge   string
			actionBadge string
		}

		var presItems []petPrestigeItem
		maxPresStatLen := 0
		maxPresCostLen := 0

		for idx, u := range pet.AllPetPrestigeUpgradeTypes {
			curLvl := prog.Prestige.Get(u)
			cost := pet.CalculatePetPrestigeUpgradeCost(curLvl)
			canAfford := pSnap.NightCrystal >= cost

			cursor := "  "
			if idx == selectedIdx {
				cursor = t.PurpleBold.Sprint("► ")
			}

			lvlBadge := padRight(t.Hint.Sprintf("Mastery %2d", curLvl), 11)
			var curValStr, nextValStr string
			switch u {
			case pet.PrestigeAttack:
				curValStr = fmt.Sprintf("+%d Atk", curLvl*3)
				nextValStr = fmt.Sprintf("+%d Atk", (curLvl+1)*3)
			case pet.PrestigeCritDamage:
				curValStr = fmt.Sprintf("+%.1f%% Crit", float64(curLvl)*2.0)
				nextValStr = fmt.Sprintf("+%.1f%% Crit", float64(curLvl+1)*2.0)
			case pet.PrestigeSpeed:
				curValStr = fmt.Sprintf("-%dms Spd", curLvl*10)
				nextValStr = fmt.Sprintf("-%dms Spd", (curLvl+1)*10)
			case pet.PrestigeDoubleHit:
				curValStr = fmt.Sprintf("+%.1f%% Double", float64(curLvl)*0.5)
				nextValStr = fmt.Sprintf("+%.1f%% Double", float64(curLvl+1)*0.5)
			case pet.PrestigeHeroBuff:
				curValStr = fmt.Sprintf("+%.1f%% Buff", float64(curLvl)*1.0)
				nextValStr = fmt.Sprintf("+%.1f%% Buff", float64(curLvl+1)*1.0)
			}

			costBadge := t.Grey.Sprintf("%s%d", padIcon("🔮"), cost)
			if canAfford {
				costBadge = t.PurpleBold.Sprintf("%s%d", padIcon("🔮"), cost)
			}

			var actionBadge string
			if idx == selectedIdx {
				if canAfford {
					actionBadge = t.Highlight.Sprint("[ Enter: Buy ]")
				} else {
					actionBadge = t.Error.Sprintf("[ Need %d 🔮 ]", cost-pSnap.NightCrystal)
				}
			}

			nameBadge := padRight(fmt.Sprintf("%s%s", padIcon(u.Icon()), u.Name()), 19)
			statStr := fmt.Sprintf("%s ➔ %s", curValStr, nextValStr)
			statVisLen := renderer.VisibleLen(statStr)
			if statVisLen > maxPresStatLen {
				maxPresStatLen = statVisLen
			}
			costVisLen := renderer.VisibleLen(costBadge)
			if costVisLen > maxPresCostLen {
				maxPresCostLen = costVisLen
			}

			presItems = append(presItems, petPrestigeItem{
				cursor:      cursor,
				nameBadge:   nameBadge,
				lvlBadge:    lvlBadge,
				statStr:     statStr,
				costBadge:   costBadge,
				actionBadge: actionBadge,
			})
		}

		targetPresCostWidth := max(6, maxPresCostLen)
		presStatColWidth := maxPresStatLen

		var itemRows []string
		for _, it := range presItems {
			statBadge := padRight(it.statStr, presStatColWidth)
			costCol := padRight(it.costBadge, targetPresCostWidth)

			row := fmt.Sprintf("%s%s  %s  %s  %s", it.cursor, it.nameBadge, it.lvlBadge, statBadge, costCol)
			if it.actionBadge != "" {
				availForAction := innerWidth - renderer.VisibleLen(row) - 1
				if availForAction >= renderer.VisibleLen(it.actionBadge) {
					row += " " + it.actionBadge
				} else if availForAction >= 7 && strings.Contains(it.actionBadge, "Buy") {
					row += " " + t.Highlight.Sprint("[ Buy ]")
				}
			}

			if renderer.VisibleLen(row) > innerWidth {
				row = renderer.TruncateVisible(row, innerWidth)
			}
			itemRows = append(itemRows, row)
		}

		var blocks []paginatedBlock
		fullRows := append(append([]string(nil), hdrLines...), itemRows...)
		if availLines <= 0 || len(fullRows)+2 <= availLines {
			card := t.FrameBlock("🔮 Pet Abyssal Masteries", fullRows, boxWidth, len(fullRows)+2, t.PurpleBold)
			blocks = append(blocks, t.centerCardBlock(card, termWidth, 0, len(itemRows)-1))
		} else {
			chunkSize := max(3, availLines-4)
			for start := 0; start < len(itemRows); start += chunkSize {
				end := min(len(itemRows), start+chunkSize)
				slice := append(append([]string(nil), hdrLines...), itemRows[start:end]...)
				card := t.FrameBlock("🔮 Pet Abyssal Masteries", slice, boxWidth, len(slice)+2, t.PurpleBold)
				blocks = append(blocks, t.centerCardBlock(card, termWidth, start, end-1))
			}
		}

		// Smelter Box: Dump 50% of Companion Crystals into Night Crystals (5000:1)
		smeltIdx := len(pet.AllPetPrestigeUpgradeTypes)
		cursor := "  "
		if selectedIdx == smeltIdx {
			cursor = t.PurpleBold.Sprint("► ")
		}
		crystalDump := pSnap.CompanionCrystal / 2
		crystalsToYield := crystalDump / 5000
		canSmelt := crystalsToYield > 0

		smeltLeft := fmt.Sprintf("%s%s Smelt 50%% Companion Crystals (%s 💎 ➔ 🔮)", cursor, padIcon("🔮"), formatCompactNumber(crystalDump))
		var smeltRight string
		if canSmelt {
			smeltRight = t.PurpleBold.Sprintf("Yields +%d 🔮", crystalsToYield)
			if selectedIdx == smeltIdx {
				smeltRight += " " + t.Highlight.Sprint("[ Enter/→: Smelt ]")
			}
		} else {
			smeltRight = t.Hint.Sprintf("Need 10,000 💎 (Have %d)", pSnap.CompanionCrystal)
			if selectedIdx == smeltIdx {
				smeltRight += " " + t.Error.Sprint("[ Insufficient 💎 ]")
			}
		}
		spaceCount := max(1, innerWidth-renderer.VisibleLen(smeltLeft)-renderer.VisibleLen(smeltRight))
		smeltRow := smeltLeft + strings.Repeat(" ", spaceCount) + smeltRight
		smelterRows := []string{
			t.formatTextCenter(t.Hint.Sprint("Dump 50% of current Companion Crystals at 5,000 💎 : 1 🔮"), innerWidth),
			"",
			renderer.TruncateVisible(smeltRow, innerWidth),
		}
		smeltCard := t.FrameBlock("🔮 Abyssal Pet Smelter", smelterRows, boxWidth, len(smelterRows)+2, t.PurpleBold)
		blocks = append(blocks, t.centerCardBlock(smeltCard, termWidth, smeltIdx, smeltIdx))

		// Abyssal Pet Casino Box
		casinoRows := t.buildPetCasinoLines(pSnap, true, selectedIdx, smeltIdx+1, innerWidth)
		casinoCard := t.FrameBlock(fmt.Sprintf("%sThe Abyssal Pet Casino", padIcon("🔮")), casinoRows, boxWidth, len(casinoRows)+2, t.PurpleBold)
		blocks = append(blocks, t.centerCardBlock(casinoCard, termWidth, smeltIdx+1, smeltIdx+2))

		var activeBlocks []paginatedBlock
		activeBlocks, curPage, totalPages = paginateBlocks(blocks, selectedIdx, availLines)
		for bIdx, b := range activeBlocks {
			if bIdx > 0 {
				sb.WriteByte('\n')
			}
			for _, l := range b.lines {
				sb.WriteLine(l)
			}
		}
	}

	// 4. Controls Footer
	keys, labels := injectPageKey(petAbyssalKeys, petAbyssalLabels, curPage, totalPages)
	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(keys, labels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else if totalPages > 1 {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprintf("Page %d/%d • Use [↑/↓] select, [N/P] next/prev page, [Enter/→] buy/smelt/roll, or [Tab] Switch Tabs", curPage+1, totalPages), termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Use [↑/↓] to select mastery or smelter, [Enter/→] to buy/convert, or [Tab] Switch Tabs"), termWidth))
	}
	sb.WriteByte('\n')

	return strings.TrimRight(sb.String(), "\r\n")
}

// FormatPetCasinoMenu renders the companion casino where players can spend tickets
// to roll for companion upgrades. It dynamically adapts its theme to The Lucky Pet Casino
// or The Abyssal Pet Casino depending on whether the equipped pet is fully maxed.
func (t *Theme) FormatPetCasinoMenu(
	version string,
	termWidth int,
	statusMsg string,
	pSnap player.Snapshot,
	selectedIdx int,
	termHeight ...int,
) string {
	th := 0
	if len(termHeight) > 0 {
		th = termHeight[0]
	}

	var sb LineBuilder
	sb.Grow(4096)

	// 1. Logo & Header
	sb.WriteLine(t.FormatSubmenuTopBar(version, termWidth, pSnap, th))
	sb.WriteByte('\n')

	isAbyssal := pSnap.IsEquippedPetMaxed()
	sb.WriteLine(t.formatPetTabBar(TabPetCasino, termWidth, isAbyssal))
	sb.WriteByte('\n')

	boxWidth := min(termWidth-4, 88)
	if boxWidth < 40 {
		boxWidth = termWidth
	}
	innerWidth := max(10, boxWidth-4)

	type casinoOption struct {
		name   string
		cost   string
		desc   string
		afford bool
	}

	var (
		cardTitle   string
		borderColor *color.Color
		cursorColor *color.Color
		headerLine1 string
		headerLine2 string
		sectionHdr  string
		options     []casinoOption
	)

	petName := "Companion"
	if pSnap.Pet != nil && pSnap.Pet.Name != "" {
		petName = pSnap.Pet.Name
	}

	if isAbyssal {
		cardTitle = fmt.Sprintf("%sThe Abyssal Pet Casino", padIcon("🔮"))
		borderColor = t.PurpleBold
		cursorColor = t.PurpleBold

		headerLine1 = fmt.Sprintf("%s  •  %s %s",
			t.TicketBold.Sprintf("%s%d Tickets Available", padIcon("🎟️"), pSnap.Ticket),
			t.PurpleBold.Sprint("10% Success"),
			t.Hint.Sprint("/ 90% Fizzle"),
		)
		headerLine2 = fmt.Sprintf("10%% chance per ticket grants 1 random Abyssal Mastery for %s; 90%% chance yields nothing.", petName)
		sectionHdr = t.PurpleBold.Sprint("── 🔮 Abyssal Companion Ticket Rolls ──")

		allCostStr := t.TicketBold.Sprintf("%sAll (%d) Tickets", padIcon("🎟️"), pSnap.Ticket)
		options = []casinoOption{
			{
				name:   "Roll 1 Ticket",
				cost:   t.TicketBold.Sprintf("%s1 Ticket", padIcon("🎟️")),
				desc:   t.AltText.Sprintf("10%% Abyssal Mastery for %s / 90%% Fizzle", petName),
				afford: pSnap.Ticket >= 1,
			},
			{
				name:   "Roll ALL Tickets",
				cost:   allCostStr,
				desc:   t.AltText.Sprintf("Roll all tickets at 10%% odds for %s Masteries", petName),
				afford: pSnap.Ticket >= 1,
			},
		}
	} else {
		cardTitle = fmt.Sprintf("%sThe Lucky Pet Casino", padIcon("🎰"))
		borderColor = t.GoldBold
		cursorColor = t.GoldBold

		redeemedCount := pSnap.Meta.TicketsRedeemed
		progressInCycle := int(redeemedCount % 5)
		var bonusDesc string
		if progressInCycle == 4 {
			bonusDesc = t.GoldBold.Sprint("★ 3+ BONUS NEXT! (4/5)")
		} else {
			bonusDesc = t.Hint.Sprintf("3+ Bonus: %d/5", progressInCycle)
		}

		headerLine1 = fmt.Sprintf("%s  •  %s",
			t.TicketBold.Sprintf("%s%d Tickets Available", padIcon("🎟️"), pSnap.Ticket),
			bonusDesc,
		)
		headerLine2 = fmt.Sprintf("0-5 %s Empowerments per ticket (5 is rare). Every 5th ticket guarantees 3+ upgrades!", petName)
		sectionHdr = t.GoldBold.Sprint("── 🎟️ Lucky Companion Ticket Rolls ──")

		options = []casinoOption{
			{
				name:   "Roll 1 Ticket",
				cost:   t.TicketBold.Sprintf("%s1 Ticket", padIcon("🎟️")),
				desc:   t.AltText.Sprintf("0-5 %s Upgrades (5 is rare)", petName),
				afford: pSnap.Ticket >= 1,
			},
			{
				name:   "Roll 5 Tickets",
				cost:   t.TicketBold.Sprintf("%s5 Tickets", padIcon("🎟️")),
				desc:   t.AltText.Sprintf("5 Consecutive ticket rolls with guaranteed 3+ bonus for %s", petName),
				afford: pSnap.Ticket >= 5,
			},
		}
	}

	var casinoRows []string
	casinoRows = append(casinoRows, t.formatTextCenter(headerLine1, innerWidth))
	descColor := t.AltText
	if isAbyssal {
		descColor = t.Hint
	}
	for _, wl := range wrapWords(headerLine2, innerWidth) {
		casinoRows = append(casinoRows, t.formatTextCenter(descColor.Sprint(wl), innerWidth))
	}
	casinoRows = append(casinoRows, "", sectionHdr)

	for idx, opt := range options {
		cursor := "  "
		if idx == selectedIdx {
			cursor = cursorColor.Sprint("► ")
		}

		var actionBadge string
		if idx == selectedIdx {
			if opt.afford {
				actionBadge = t.Highlight.Sprint("[ Enter/→: Roll ]")
			} else {
				actionBadge = t.Error.Sprint("[ Insufficient 🎟️ ]")
			}
		}

		left := fmt.Sprintf("%s%-18s  %s  %s", cursor, opt.name, opt.cost, opt.desc)
		spaceCount := max(1, innerWidth-renderer.VisibleLen(left)-renderer.VisibleLen(actionBadge))
		row := left + strings.Repeat(" ", spaceCount) + actionBadge
		if renderer.VisibleLen(row) > innerWidth {
			leftShort := fmt.Sprintf("%s%s (%s)", cursor, opt.name, opt.cost)
			spaceCount = max(1, innerWidth-renderer.VisibleLen(leftShort)-renderer.VisibleLen(actionBadge))
			row = leftShort + strings.Repeat(" ", spaceCount) + actionBadge
		}
		casinoRows = append(casinoRows, renderer.TruncateVisible(row, innerWidth))
	}

	card := t.FrameBlock(cardTitle, casinoRows, boxWidth, len(casinoRows)+2, borderColor)
	for _, l := range card {
		sb.WriteLine(t.formatTextCenter(l, termWidth))
	}

	// 4. Controls Footer
	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(petCasinoKeys, petCasinoLabels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Use [↑/↓] to select roll, [Enter/→] to roll tickets, or [Tab] Switch Tabs"), termWidth))
	}
	sb.WriteByte('\n')

	return strings.TrimRight(sb.String(), "\r\n")
}
