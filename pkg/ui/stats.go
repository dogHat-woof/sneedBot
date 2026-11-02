// stats.go formats lifetime meta statistics menus including the Monster Bestiary
// and player progression records with dynamic terminal-height-aware pagination.

package ui

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/fatih/color"

	"sneeder/pkg/enemy"
	"sneeder/pkg/pet"
	"sneeder/pkg/player"
	"sneeder/pkg/renderer"
	"sneeder/pkg/sorcery"
	"sneeder/pkg/zone"
	"sneeder/resources"
)

var (
	statsTabKeys1Page   = []string{"Tab", "Esc", "qa"}
	statsTabLabels1Page = []string{"Tabs", "Back", "Quit"}

	statsTabKeysMultiPage   = []string{"Tab", "N/P", "Esc", "qa"}
	statsTabLabelsMultiPage = []string{"Tabs", "Page", "Back", "Quit"}
)

func bestiaryRarityRank(r enemy.Rarity) int {
	switch r {
	case enemy.RarityCommon:
		return 0
	case enemy.RarityUncommon:
		return 1
	case enemy.RarityRare:
		return 2
	case enemy.RarityEpic:
		return 3
	case enemy.RarityMythic:
		return 4
	default:
		return 5
	}
}

// BestiaryEntry represents a single enemy listing under an unlocked zone.
type BestiaryEntry struct {
	ZoneID     zone.ID
	ZoneName   string
	EnemyID    string
	EnemyName  string
	Level      int64
	Defeats    int64
	Discovered bool
	Weight     int
	Rarity     enemy.Rarity
	MaxHP      int64
	Hit        int64
	Lifesteal  float64
	DoubleHit  float64
}

// BuildBestiaryEntries gathers all enemies across currently unlocked zones,
// tracking discovery status and kill counts.
func BuildBestiaryEntries(pSnap player.Snapshot, enemyCache *enemy.Cache) (entries []BestiaryEntry, totalUnique int, discoveredUnique int) {
	if enemyCache == nil {
		return nil, 0, 0
	}

	allEnemies := enemyCache.All()
	totalUnique = 0
	discoveredUnique = 0
	for _, e := range allEnemies {
		if e.IsPrestige {
			continue
		}
		totalUnique++
		if pSnap.Meta.EnemyDefeats[e.ID] > 0 {
			discoveredUnique++
		}
	}

	unlockedZones := zone.GetAvailableZones(pSnap.Meta.EnemyDefeats, pSnap.HasPrestigeUnlocked())
	for _, z := range unlockedZones {
		rawZoneEnemies := enemyCache.GetByZone(z.ID)
		zoneEnemies := append(rawZoneEnemies[:0:0], rawZoneEnemies...)
		sort.SliceStable(zoneEnemies, func(i, j int) bool {
			rA := bestiaryRarityRank(zoneEnemies[i].Rarity())
			rB := bestiaryRarityRank(zoneEnemies[j].Rarity())
			if rA != rB {
				return rA < rB
			}
			wA := zoneEnemies[i].Weight
			if wA <= 0 {
				wA = 100
			}
			wB := zoneEnemies[j].Weight
			if wB <= 0 {
				wB = 100
			}
			if wA != wB {
				return wA > wB
			}
			return zoneEnemies[i].Level < zoneEnemies[j].Level
		})
		for _, e := range zoneEnemies {
			defeats := int64(0)
			if pSnap.Meta.EnemyDefeats != nil {
				defeats = pSnap.Meta.EnemyDefeats[e.ID]
			}
			discovered := defeats > 0

			w := e.Weight
			if w <= 0 {
				w = 100
			}

			entries = append(entries, BestiaryEntry{
				ZoneID:     z.ID,
				ZoneName:   z.Name,
				EnemyID:    e.ID,
				EnemyName:  e.Name,
				Level:      e.Level,
				Defeats:    defeats,
				Discovered: discovered,
				Weight:     w,
				Rarity:     e.Rarity(),
				MaxHP:      e.MaxHP,
				Hit:        e.Hit,
				Lifesteal:  e.Lifesteal,
				DoubleHit:  e.DoubleHit,
			})
		}
	}

	return entries, totalUnique, discoveredUnique
}

// formatLifetimeStatsTabBar renders the navigation bar for Lifetime Statistics.
func (t *Theme) formatLifetimeStatsTabBar(activeTab int, termWidth int, hasPrestige ...bool) string {
	tabs := []struct {
		num  int
		name string
	}{
		{1, "Attributes"},
		{2, "Player Records"},
		{3, "Achievements"},
		{4, "Bestiary"},
	}
	if len(hasPrestige) > 0 && hasPrestige[0] {
		tabs = append(tabs, struct {
			num  int
			name string
		}{5, "Abyssal Records"})
	}

	var parts []string
	for _, tab := range tabs {
		if tab.num == activeTab {
			parts = append(parts, t.LavenderBold.Sprintf("[ %s (Active) ]", tab.name))
		} else {
			parts = append(parts, t.Lavender.Sprintf("[ %s ]", tab.name))
		}
	}

	if termWidth >= 108 {
		line := strings.Join(parts, "    ")
		if renderer.VisibleLen(line) <= termWidth {
			return t.formatTextCenter(line, termWidth)
		}
	}
	if termWidth >= 76 {
		line := strings.Join(parts, "  ")
		if renderer.VisibleLen(line) <= termWidth {
			return t.formatTextCenter(line, termWidth)
		}
	}
	// For compact terminals: multi-line
	half := (len(tabs) + 1) / 2
	line1 := strings.Join(parts[:half], "  ")
	line2 := strings.Join(parts[half:], "  ")
	return t.formatTextCenter(line1, termWidth) + "\n" + t.formatTextCenter(line2, termWidth)
}

// renderBestiaryEntry formats a single foe entry (discovered or undiscovered) with stats and bullets.
func (t *Theme) renderBestiaryEntry(entry BestiaryEntry, contentWidth int) []string {
	zoneTag := t.AltTextBold.Sprintf("[%s]", entry.ZoneName)

	var nameTag string
	if entry.Discovered {
		nameTag = t.TextBold.Sprintf("%s (Lvl %d)", entry.EnemyName, entry.Level)
		switch entry.Rarity {
		case enemy.RarityMythic:
			nameTag = t.CritHit.Sprintf("★ %s (Lvl %d)", entry.EnemyName, entry.Level)
		case enemy.RarityEpic:
			nameTag = t.RarityEpic.Sprintf("◆ %s (Lvl %d)", entry.EnemyName, entry.Level)
		}
	} else {
		nameTag = t.GreyBold.Sprint("??? (Undiscovered)")
	}

	headerLine := fmt.Sprintf("  %s %s", zoneTag, nameTag)

	var items []string
	if entry.Discovered {
		items = []string{
			fmt.Sprintf("%s %s", t.Hint.Sprint("Defeated:"), t.LootBold.Sprint(entry.Defeats)),
			fmt.Sprintf("%s %s", t.Hint.Sprint("Rarity:"), t.FormatRarity(entry.Rarity)),
			t.Hint.Sprintf("HP: %d", entry.MaxHP),
			t.Hint.Sprintf("Atk: %d", entry.Hit),
		}
		if entry.Lifesteal > 0 {
			items = append(items, t.Hint.Sprintf("Lifesteal: %.0f%%", entry.Lifesteal*100))
		}
		if entry.DoubleHit > 0 {
			items = append(items, t.Hint.Sprintf("Double Hit: %.0f%%", entry.DoubleHit*100))
		}
	} else {
		items = []string{
			t.Hint.Sprint("Defeated: 0"),
			t.Hint.Sprint("Rarity: Unknown"),
			t.Hint.Sprintf("Defeat in %s to reveal!", entry.ZoneName),
		}
	}

	bulletLines := formatBulletItems("    ", items, contentWidth)
	res := make([]string, 0, 1+len(bulletLines))
	res = append(res, headerLine)
	res = append(res, bulletLines...)
	return res
}

// FormatBestiaryMenu renders the Bestiary tab with dynamic height awareness and pagination.
func (t *Theme) FormatBestiaryMenu(version string, termWidth, termHeight, page int, statusMsg string, pSnap player.Snapshot, enemyCache *enemy.Cache) (string, int) {
	entries, totalUnique, discoveredUnique := BuildBestiaryEntries(pSnap, enemyCache)

	completionPct := 0.0
	if totalUnique > 0 {
		completionPct = float64(discoveredUnique) / float64(totalUnique) * 100.0
	}

	compactHeader := termHeight > 0 && termHeight < 32

	// Overhead: Header (title/tabs/progress/delim), Box borders (2 lines), Footer (4-5 lines)
	overheadLines := 20
	if compactHeader {
		overheadLines = 11
		if termWidth < 76 {
			overheadLines = 12
		}
	}
	useSideBySide := termWidth >= 104 && len(entries) > 0
	linesPerItem := 3
	if useSideBySide {
		linesPerItem = 4
	} else if termWidth < 70 {
		linesPerItem = 4
	}
	avail := termHeight - overheadLines

	itemsPerCol := 5
	if termHeight > 32 && avail >= linesPerItem*2 {
		itemsPerCol = max(3, avail/linesPerItem)
		if useSideBySide && termHeight <= 64 && itemsPerCol > 9 {
			itemsPerCol = 9
		}
	} else if termHeight > 0 && termHeight < 24 {
		itemsPerCol = max(2, avail/linesPerItem)
	}

	itemsPerPage := itemsPerCol
	if useSideBySide {
		itemsPerPage = itemsPerCol * 2
	}

	totalPages := 1
	if len(entries) > 0 {
		totalPages = (len(entries) + itemsPerPage - 1) / itemsPerPage
	}

	page = max(0, min(page, totalPages-1))

	startIndex := page * itemsPerPage
	endIndex := min(len(entries), startIndex+itemsPerPage)

	var sb LineBuilder
	sb.Grow(4096)

	// 1. Header Banner & Title
	if !compactHeader {
		sb.WriteLine(t.FormatSubmenuTopBar(version, termWidth, pSnap, termHeight))
		sb.WriteByte('\n')
	} else {
		sb.WriteLine(t.formatTextCenter(t.FormatRainbow(version), termWidth))
	}
	sb.WriteLine(t.formatRainbowHeader("🏆 Lifetime Statistics", termWidth))

	// 2. Submenu Tab Bar
	sb.WriteLine(t.formatLifetimeStatsTabBar(4, termWidth, pSnap.HasPrestigeUnlocked()))
	if !compactHeader || termHeight >= 28 {
		sb.WriteByte('\n')
	}

	// 3. Completion Progress Bar
	progLabel := fmt.Sprintf("Bestiary Completion: %d / %d Foes Discovered (%.1f%%)  •  Page %d of %d",
		discoveredUnique, totalUnique, completionPct, page+1, totalPages)
	sb.WriteLine(t.formatTextCenter(t.TextBold.Sprint(progLabel), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	boxWidth := min(termWidth-4, 84)
	if useSideBySide {
		boxWidth = min(termWidth-4, 150+max(0, termWidth-150)/2)
	} else if boxWidth < 24 {
		boxWidth = termWidth
	}

	if useSideBySide {
		count := endIndex - startIndex
		half := (count + 1) / 2
		col1End := startIndex + half
		col2Start := col1End
		col2End := endIndex

		colWidthA := (boxWidth - 2) / 2
		colWidthB := boxWidth - 2 - colWidthA

		var linesA, linesB []string
		for i := startIndex; i < col1End; i++ {
			linesA = append(linesA, t.renderBestiaryEntry(entries[i], colWidthA-4)...)
			if i < col1End-1 {
				linesA = append(linesA, "")
			}
		}
		for i := col2Start; i < col2End; i++ {
			linesB = append(linesB, t.renderBestiaryEntry(entries[i], colWidthB-4)...)
			if i < col2End-1 {
				linesB = append(linesB, "")
			}
		}

		cardHeight := max(len(linesA), len(linesB)) + 2
		cardA := t.FrameBlock("📖 Bestiary Compendium", linesA, colWidthA, cardHeight, t.LavenderBold)
		cardB := t.FrameBlock("📖 Bestiary Compendium", linesB, colWidthB, cardHeight, t.LavenderBold)
		for _, l := range t.renderSideBySideCards(cardA, cardB, colWidthA, colWidthB, termWidth) {
			sb.WriteLine(l)
		}
	} else {
		var bestiaryLines []string
		if len(entries) == 0 {
			bestiaryLines = []string{t.Hint.Sprint("No zones unlocked yet.")}
		} else {
			for i := startIndex; i < endIndex; i++ {
				bestiaryLines = append(bestiaryLines, t.renderBestiaryEntry(entries[i], boxWidth-4)...)
				if i < endIndex-1 {
					bestiaryLines = append(bestiaryLines, "")
				}
			}
		}

		card := t.FrameBlock("📖 Bestiary Compendium", bestiaryLines, boxWidth, len(bestiaryLines)+2, t.LavenderBold)
		for _, l := range card {
			sb.WriteLine(t.formatTextCenter(l, termWidth))
		}
	}

	// 5. Controls Footer
	sb.WriteLine(t.formatDelim(termWidth))
	if totalPages > 1 {
		sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(statsTabKeysMultiPage, statsTabLabelsMultiPage, termWidth), termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(statsTabKeys1Page, statsTabLabels1Page, termWidth), termWidth))
	}
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else if totalPages > 1 {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Use [Tab] to switch tabs, [↑/↓] or [N/P] to turn pages, or [Esc] Back to Logs"), termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Use [Tab] to switch tabs, or [Esc] Back to Logs"), termWidth))
	}
	if !compactHeader || termHeight >= 28 {
		sb.WriteByte('\n')
	}

	return strings.TrimRight(sb.String(), "\r\n"), totalPages
}

// PlayerStatRow holds a single statistic entry for the player records view.
type PlayerStatRow struct {
	Category string
	Label    string
	Value    string
}

// formatBulletItems packs a list of styled bullet items across lines with an indent,
// ensuring each item remains intact and lines wrap naturally at bullet boundaries (" • ").
func formatBulletItems(indent string, items []string, maxWidth int) []string {
	if len(items) == 0 {
		return nil
	}
	if maxWidth < 20 {
		maxWidth = 80
	}

	sep := " • "
	sepWidth := renderer.VisibleLen(sep)
	indentWidth := renderer.VisibleLen(indent)

	var lines []string
	var currentParts []string
	curLen := indentWidth

	for _, item := range items {
		itemLen := renderer.VisibleLen(item)
		if len(currentParts) == 0 {
			currentParts = append(currentParts, item)
			curLen += itemLen
		} else if curLen+sepWidth+itemLen <= maxWidth {
			currentParts = append(currentParts, item)
			curLen += sepWidth + itemLen
		} else {
			lines = append(lines, indent+strings.Join(currentParts, sep))
			currentParts = []string{item}
			curLen = indentWidth + itemLen
		}
	}
	if len(currentParts) > 0 {
		lines = append(lines, indent+strings.Join(currentParts, sep))
	}

	// Safety check: if any line still exceeds maxWidth (e.g. on extreme narrow terminals),
	// wrap that specific line at word boundaries while preserving indent.
	var finalLines []string
	for _, l := range lines {
		if renderer.VisibleLen(l) > maxWidth {
			cleanText := ansiPattern.ReplaceAllString(l, "")
			cleanWithoutIndent := strings.TrimPrefix(cleanText, indent)
			avail := maxWidth - indentWidth
			if avail < 10 {
				avail = maxWidth
			}
			wrapped := wrapCleanText(cleanWithoutIndent, avail)
			reconstructed := reconstructAnsiLines(strings.TrimPrefix(l, indent), wrapped)
			for _, rl := range reconstructed {
				finalLines = append(finalLines, indent+rl)
			}
		} else {
			finalLines = append(finalLines, l)
		}
	}

	return finalLines
}

// formatLeaderDots pads a label with trailing leader dots up to targetWidth.
func formatLeaderDots(label string, targetWidth int, dotColor *color.Color) string {
	visLen := renderer.VisibleLen(label)
	fill := targetWidth - visLen
	if fill <= 0 {
		return label + " "
	}
	if fill == 1 {
		return label + " "
	}
	dots := strings.Repeat(".", fill-2)
	if dotColor != nil {
		return label + " " + dotColor.Sprint(dots) + " "
	}
	return label + " " + dots + " "
}

// wrapWords breaks a plain text string into word-wrapped lines at spaces,
// guaranteeing no line's visible length exceeds maxWidth cells.
func wrapWords(text string, maxWidth int) []string {
	if maxWidth <= 0 {
		return []string{text}
	}
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}

	var lines []string
	var curLine strings.Builder

	for _, w := range words {
		if curLine.Len() == 0 {
			curLine.WriteString(w)
			continue
		}
		if renderer.VisibleLen(curLine.String())+1+renderer.VisibleLen(w) <= maxWidth {
			curLine.WriteByte(' ')
			curLine.WriteString(w)
		} else {
			lines = append(lines, curLine.String())
			curLine.Reset()
			curLine.WriteString(w)
		}
	}
	if curLine.Len() > 0 {
		lines = append(lines, curLine.String())
	}
	return lines
}

// BuildPlayerStats compiles all lifetime meta statistics into an ordered list.
func BuildPlayerStats(pSnap player.Snapshot, enemyCache *enemy.Cache, petCaches ...*pet.Cache) []PlayerStatRow {
	var rows []PlayerStatRow

	if enemyCache == nil {
		if ec, err := enemy.LoadFromFS(resources.Seeds, "seeds/enemy.json"); err == nil {
			enemyCache = ec
		}
	}

	var petCache *pet.Cache
	if len(petCaches) > 0 {
		petCache = petCaches[0]
	}
	if petCache == nil {
		if pc, err := pet.LoadFromFS(resources.Seeds, "seeds/pet.json"); err == nil {
			petCache = pc
		}
	}

	// 1. Calculate Bestiary completion
	totalUnique := 0
	discoveredUnique := 0
	if enemyCache != nil {
		for _, e := range enemyCache.All() {
			if e.IsPrestige {
				continue
			}
			totalUnique++
			if pSnap.Meta.EnemyDefeats[e.ID] > 0 {
				discoveredUnique++
			}
		}
	}
	bestiaryPct := 0.0
	if totalUnique > 0 {
		bestiaryPct = float64(discoveredUnique) / float64(totalUnique) * 100.0
	}

	// 2. Calculate Pet completion
	var allPets []*pet.Pet
	if petCache != nil {
		allPets = petCache.All()
	}
	unlockedPets, totalPets, petPct := pSnap.PetCompletionCount(allPets, bestiaryPct)

	// 3. Calculate Sorcery completion
	var sorceryCache *sorcery.Cache
	if sc, err := sorcery.LoadFromFS(resources.Seeds, "seeds/sorcery.json"); err == nil {
		sorceryCache = sc
	} else {
		sorceryCache = sorcery.NewCache(sorcery.DefaultSpells())
	}
	var allSpells []*sorcery.Spell
	if sorceryCache != nil {
		allSpells = sorceryCache.All()
	}
	sorceryLevels, maxSorceryLevels, sorceryPct := pSnap.SorceryCompletion(allSpells)

	// 4. Calculate Achievements completion
	totalRanks, maxTotalRanks, achPct := pSnap.AchievementCompletion()

	// 5. Calculate Upgrades completion (each level 1..99 weighted equally)
	totalUpgrades := pSnap.Upgrades.TotalPurchased()
	maxUpgrades := pSnap.Upgrades.MaxPurchasable()
	upgradePct := pSnap.Upgrades.CompletionPct()

	// 6. Total Game % Completion across all 5 game activities (equally weighted: Bestiary, Pets, Sorcery, Achievements, Upgrades)
	totalGamePct := pSnap.TotalGameCompletionPct(bestiaryPct, petPct, sorceryPct, achPct, upgradePct)

	reqXP := player.RequiredXP(pSnap.Level)
	xpNeeded := reqXP - pSnap.XP
	if xpNeeded < 0 {
		xpNeeded = 0
	}

	lastSavedStr := "Session in progress"
	if !pSnap.Metadata.LastSaved.IsZero() {
		lastSavedStr = pSnap.Metadata.LastSaved.Format("2006-01-02 15:04:05")
	}

	// 1. Character Overview
	rows = append(rows,
		PlayerStatRow{"Character", "Hero Name", pSnap.Name},
		PlayerStatRow{"Character", "Current Level", fmt.Sprintf("Level %d", pSnap.Level)},
		PlayerStatRow{"Character", "Active Zone", pSnap.CurrentZone.String()},
		PlayerStatRow{"Character", "Lifetime Time Played", pSnap.Metadata.TimePlayed.Round(time.Second).String()},
		PlayerStatRow{"Character", "Last Saved", lastSavedStr},
	)

	// 2. Combat & Progression
	kd := "N/A"
	if pSnap.Meta.TotalTimesFallen > 0 {
		kd = fmt.Sprintf("%.2f", float64(pSnap.Meta.TotalEnemiesDefeated)/float64(pSnap.Meta.TotalTimesFallen))
	} else if pSnap.Meta.TotalEnemiesDefeated > 0 {
		kd = fmt.Sprintf("%d.00 (Flawless)", pSnap.Meta.TotalEnemiesDefeated)
	}

	activeZoneProg := pSnap.GetZoneProgress(pSnap.CurrentZone)
	activeZoneBonus := player.ZoneBonusPercent(activeZoneProg.Level) * 100.0
	activeZoneRatMult := player.ZoneRatMultiplier(activeZoneProg.Level)

	rows = append(rows,
		PlayerStatRow{"Combat", "Total Damage Dealt", fmt.Sprintf("%d DMG", pSnap.Meta.TotalDamageDealt)},
		PlayerStatRow{"Combat", "Total Enemies Defeated", fmt.Sprintf("%d foes", pSnap.Meta.TotalEnemiesDefeated)},
		PlayerStatRow{"Combat", "Total Times Fallen (Deaths)", fmt.Sprintf("%d deaths", pSnap.Meta.TotalTimesFallen)},
		PlayerStatRow{"Combat", "Encounter K/D Ratio", kd},
	)

	// 3. Sorcery
	rows = append(rows,
		PlayerStatRow{"Sorcery", "Total Spells Cast", fmt.Sprintf("%d casts", pSnap.Meta.TotalSpellsCast)},
		PlayerStatRow{"Sorcery", "Total Spell Damage", fmt.Sprintf("%d DMG", pSnap.Meta.TotalSpellDamageDealt)},
		PlayerStatRow{"Sorcery", "Total Spell Healing", fmt.Sprintf("%d HP", pSnap.Meta.TotalSpellHealingDone)},
	)

	spellList := allSpells
	if len(spellList) == 0 {
		spellList = sorcery.DefaultSpells()
	}
	for _, sp := range spellList {
		st := pSnap.Meta.SpellStats[sp.ID]
		castsStr := fmt.Sprintf("%d casts", st.Casts)
		if st.Casts == 1 {
			castsStr = "1 cast"
		}

		var effectStr string
		switch {
		case (sp.HealBase > 0 || sp.IsHoT) && (sp.DamageBase > 0 || sp.DoTBase > 0):
			effectStr = fmt.Sprintf("%s • %d DMG • %d HP healed", castsStr, st.DamageDealt, st.HealingDone)
		case sp.HealBase > 0 || sp.IsHoT:
			effectStr = fmt.Sprintf("%s • %d HP healed", castsStr, st.HealingDone)
		case sp.DamageBase > 0 || sp.DoTBase > 0:
			effectStr = fmt.Sprintf("%s • %d DMG dealt", castsStr, st.DamageDealt)
		case sp.BuffSpeed > 0:
			effectStr = fmt.Sprintf("%s • +%.0f%% Speed Buff", castsStr, sp.BuffSpeed*100)
		case sp.BuffCritChance > 0 || sp.BuffCritDamage > 0:
			effectStr = fmt.Sprintf("%s • +Crit Tempest Buff", castsStr)
		default:
			effectStr = castsStr
		}

		label := fmt.Sprintf("%s%s", padIcon(sp.Icon), sp.Name)
		rows = append(rows, PlayerStatRow{"Sorcery", label, effectStr})
	}

	rows = append(rows,
		PlayerStatRow{"Progression", "Current Level XP", fmt.Sprintf("%.0f / %.0f XP (%.1f%%)", pSnap.XP, reqXP, (pSnap.XP/reqXP)*100)},
		PlayerStatRow{"Progression", "XP Required to Next Level", fmt.Sprintf("%.0f XP needed", xpNeeded)},
		PlayerStatRow{"Progression", "Active Zone Mastery", fmt.Sprintf("Level %d/99 (+%.1f%% XP & Drops, %.2fx Rats)", activeZoneProg.Level, activeZoneBonus, activeZoneRatMult)},
		PlayerStatRow{"Progression", "Lifetime Total XP Gained", fmt.Sprintf("%.0f XP", pSnap.Meta.TotalXPGained)},
	)

	// 3. Records & Completion Rates
	rows = append(rows,
		PlayerStatRow{"Records", "Total Game Completion", fmt.Sprintf("%.1f%%", totalGamePct)},
		PlayerStatRow{"Records", "Bestiary Discovery Rate", fmt.Sprintf("%d / %d Unique Foes (%.1f%%)", discoveredUnique, totalUnique, bestiaryPct)},
		PlayerStatRow{"Records", "Pet Discovery Rate", fmt.Sprintf("%d / %d Pets (%.1f%%)", unlockedPets, totalPets, petPct)},
		PlayerStatRow{"Records", "Sorcery Completion Rate", fmt.Sprintf("%d / %d Spell Levels (%.1f%%)", sorceryLevels, maxSorceryLevels, sorceryPct)},
		PlayerStatRow{"Records", "Achievement Completion Rate", fmt.Sprintf("%d / %d Total Ranks (%.1f%%)", totalRanks, maxTotalRanks, achPct)},
		PlayerStatRow{"Records", "Upgrade Completion Rate", fmt.Sprintf("%d / %d Upgrades (%.1f%%)", totalUpgrades, maxUpgrades, upgradePct)},
	)

	// 4. Resource Economy (Gained / Spent)
	windGemsGained := fmt.Sprintf("%d🌪️", pSnap.Meta.GemsGained.Wind)
	windGemsSpent := fmt.Sprintf("%d🌪️", pSnap.Meta.GemsSpent.Wind)
	if renderer.VS16EmojiWidth() == 1 {
		windGemsGained += " "
		windGemsSpent += " "
	}
	rows = append(rows,
		PlayerStatRow{"Economy", "Total Iron Gained", fmt.Sprintf("%d ⛏️", pSnap.Meta.IronGained)},
		PlayerStatRow{"Economy", "Total Iron Spent", fmt.Sprintf("%d ⛏️", pSnap.Meta.IronSpent)},
		PlayerStatRow{"Economy", "Total Silver Gained", fmt.Sprintf("%d 🪙", pSnap.Meta.SilverGained)},
		PlayerStatRow{"Economy", "Total Silver Spent", fmt.Sprintf("%d 🪙", pSnap.Meta.SilverSpent)},
		PlayerStatRow{"Economy", "Total Gold Gained", fmt.Sprintf("%d 👑", pSnap.Meta.GoldGained)},
		PlayerStatRow{"Economy", "Total Gold Spent", fmt.Sprintf("%d 👑", pSnap.Meta.GoldSpent)},
		PlayerStatRow{"Economy", "Total Tickets Gained", fmt.Sprintf("%d 🎟️", pSnap.Meta.TicketGained)},
		PlayerStatRow{"Economy", "Total Tickets Spent", fmt.Sprintf("%d 🎟️", pSnap.Meta.TicketSpent)},
		PlayerStatRow{"Economy", "Total Gems Gained", fmt.Sprintf("%d 💎 (%d🪨 %d🔥 %d💧 %s)", pSnap.Meta.GemsGained.Total(), pSnap.Meta.GemsGained.Earth, pSnap.Meta.GemsGained.Fire, pSnap.Meta.GemsGained.Water, windGemsGained)},
		PlayerStatRow{"Economy", "Total Gems Spent", fmt.Sprintf("%d 💎 (%d🪨 %d🔥 %d💧 %s)", pSnap.Meta.GemsSpent.Total(), pSnap.Meta.GemsSpent.Earth, pSnap.Meta.GemsSpent.Fire, pSnap.Meta.GemsSpent.Water, windGemsSpent)},
	)

	if pSnap.HasPrestigeUnlocked() || pSnap.Meta.AbysmTotalDefeats > 0 || pSnap.NightCrystal > 0 {
		rows = append(rows,
			PlayerStatRow{"Abysm", "Current Victory Streak", fmt.Sprintf("%d foes without revival", pSnap.Meta.AbysmStreak)},
			PlayerStatRow{"Abysm", "Best Streak Record", fmt.Sprintf("%d foes", pSnap.Meta.AbysmBestStreak)},
			PlayerStatRow{"Abysm", "Lifetime Abysm Foes Defeated", fmt.Sprintf("%d foes", pSnap.Meta.AbysmTotalDefeats)},
			PlayerStatRow{"Abysm", "Total Night Crystals Gained", fmt.Sprintf("%d 🔮", pSnap.Meta.NightCrystalsGained)},
			PlayerStatRow{"Abysm", "Total Night Crystals Spent", fmt.Sprintf("%d 🔮", pSnap.Meta.NightCrystalsSpent)},
			PlayerStatRow{"Abysm", "Prestige Masteries Purchased", fmt.Sprintf("%d upgrades", pSnap.Meta.PrestigeUpgradesPurchased)},
		)
	}

	return rows
}

func getCategoryHeader(category string) (string, string) {
	switch category {
	case "Character":
		return "👤", "Character"
	case "Combat":
		return "⚔️", "Combat"
	case "Sorcery":
		return "✨", "Sorcery"
	case "Progression":
		return "📈", "Progression"
	case "Records":
		return "🏆", "Records"
	case "Economy":
		return "💰", "Economy"
	case "Abysm":
		return "🔮", "Abysm & Prestige"
	default:
		return "📜", category
	}
}

// FormatPlayerStatsMenu renders the Player Lifetime Records tab with dynamic height awareness and pagination.
// On wide displays (termWidth >= 104), it renders categories side-by-side across two framed cards.
func (t *Theme) FormatPlayerStatsMenu(version string, termWidth, termHeight, page int, statusMsg string, pSnap player.Snapshot, enemyCache *enemy.Cache, petCaches ...*pet.Cache) (string, int) {
	rows := BuildPlayerStats(pSnap, enemyCache, petCaches...)

	useSideBySide := termWidth >= 104 && (termHeight <= 0 || termHeight >= 28)
	if useSideBySide {
		var rowsA, rowsB []PlayerStatRow
		for _, r := range rows {
			if r.Category == "Character" || r.Category == "Combat" || r.Category == "Sorcery" {
				rowsA = append(rowsA, r)
			} else {
				rowsB = append(rowsB, r)
			}
		}

		totalPages := 1
		if termHeight > 0 && termHeight < 68 {
			totalPages = 2
		}
		page = max(0, min(page, totalPages-1))

		boxWidth := min(termWidth-2, 140+max(0, termWidth-140)/2)
		colWidthA := (boxWidth - 2) / 2
		colWidthB := boxWidth - 2 - colWidthA

		renderStatRows := func(statRows []PlayerStatRow, contentWidth int) []string {
			var res []string
			maxLabelLen := 0
			for _, r := range statRows {
				if l := renderer.VisibleLen(r.Label); l > maxLabelLen {
					maxLabelLen = l
				}
			}
			targetLabelWidth := max(22, maxLabelLen+1)

			var lastCat string
			for i, row := range statRows {
				if i == 0 || row.Category != lastCat {
					if i > 0 {
						res = append(res, "")
					}
					icon, catName := getCategoryHeader(row.Category)
					prefix := fmt.Sprintf("── %s %s ", icon, catName)
					prefixLen := renderer.VisibleLen(prefix)
					ruleLen := max(3, contentWidth-prefixLen)
					subLine := fmt.Sprintf("%s%s%s%s",
						t.Grey.Sprint("── "),
						icon+" ",
						t.AltTextBold.Sprint(catName),
						t.Grey.Sprint(" "+strings.Repeat("─", ruleLen)),
					)
					res = append(res, subLine)
					lastCat = row.Category
				}

				valStr := t.TextBold.Sprint(row.Value)
				singleLineWidth := 2 + targetLabelWidth + 1 + renderer.VisibleLen(row.Value)
				rowTwoLines := singleLineWidth > contentWidth

				if !rowTwoLines {
					dotsPart := formatLeaderDots(row.Label, targetLabelWidth, t.Grey)
					line := fmt.Sprintf("  %s %s", dotsPart, valStr)
					res = append(res, line)
				} else {
					line1 := fmt.Sprintf("  %s:", t.TextBold.Sprint(row.Label))
					line2 := "      " + valStr
					res = append(res, line1)
					if renderer.VisibleLen(line2) > contentWidth && contentWidth > 20 {
						wrapped := t.WrapStatusMessage(strings.TrimSpace(line2), contentWidth-6)
						for wl := range strings.SplitSeq(wrapped, "\n") {
							res = append(res, "      "+wl)
						}
					} else {
						res = append(res, line2)
					}
				}
			}
			return res
		}

		var pageRowsA, pageRowsB []PlayerStatRow
		var cardATitle, cardBTitle string

		if totalPages == 1 {
			pageRowsA = rowsA
			pageRowsB = rowsB
			cardATitle = "📜 Character, Combat & Sorcery"
			cardBTitle = "🏆 Progression, Records & Economy"
		} else {
			if page == 0 {
				for _, r := range rowsA {
					if r.Category == "Character" || r.Category == "Combat" {
						pageRowsA = append(pageRowsA, r)
					}
				}
				for _, r := range rowsB {
					if r.Category == "Progression" || r.Category == "Records" {
						pageRowsB = append(pageRowsB, r)
					}
				}
				cardATitle = "📜 Character & Combat"
				cardBTitle = "🏆 Progression & Records"
			} else {
				for _, r := range rowsA {
					if r.Category == "Sorcery" {
						pageRowsA = append(pageRowsA, r)
					}
				}
				hasAbysm := false
				for _, r := range rowsB {
					if r.Category == "Economy" || r.Category == "Abysm" {
						pageRowsB = append(pageRowsB, r)
						if r.Category == "Abysm" {
							hasAbysm = true
						}
					}
				}
				cardATitle = "✨ Sorcery Mastery"
				if hasAbysm {
					cardBTitle = "💰 Resource Economy & Abysm"
				} else {
					cardBTitle = "💰 Resource Economy"
				}
			}
		}

		linesA := renderStatRows(pageRowsA, colWidthA-4)
		linesB := renderStatRows(pageRowsB, colWidthB-4)

		cardHeight := max(len(linesA), len(linesB)) + 2
		cardA := t.FrameBlock(cardATitle, linesA, colWidthA, cardHeight, t.LavenderBold)
		cardB := t.FrameBlock(cardBTitle, linesB, colWidthB, cardHeight, t.LavenderBold)

		var sb LineBuilder
		sb.Grow(4096)

		compactHeader := termHeight > 0 && termHeight < 32

		// 1. Header Banner & Title
		if !compactHeader {
			sb.WriteLine(t.FormatSubmenuTopBar(version, termWidth, pSnap, termHeight))
			sb.WriteByte('\n')
		} else {
			sb.WriteLine(t.formatTextCenter(t.FormatRainbow(version), termWidth))
		}
		sb.WriteLine(t.formatRainbowHeader("🏆 Lifetime Statistics", termWidth))

		// 2. Submenu Tab Bar
		sb.WriteLine(t.formatLifetimeStatsTabBar(2, termWidth, pSnap.HasPrestigeUnlocked()))
		if !compactHeader || termHeight >= 28 {
			sb.WriteByte('\n')
		}

		// 3. Section Overview & Page Tracker
		var subHeader string
		if totalPages > 1 {
			subHeader = fmt.Sprintf("Hero Lifetime Dossier  •  Page %d of %d", page+1, totalPages)
		} else {
			subHeader = "Hero Lifetime Dossier"
		}
		sb.WriteLine(t.formatTextCenter(t.TextBold.Sprint(subHeader), termWidth))
		sb.WriteLine(t.formatDelim(termWidth))

		// 4. Render Side-by-Side Cards
		for _, l := range t.renderSideBySideCards(cardA, cardB, colWidthA, colWidthB, termWidth) {
			sb.WriteLine(l)
		}

		// 5. Controls Footer
		sb.WriteLine(t.formatDelim(termWidth))
		if totalPages > 1 {
			sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(statsTabKeysMultiPage, statsTabLabelsMultiPage, termWidth), termWidth))
		} else {
			sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(statsTabKeys1Page, statsTabLabels1Page, termWidth), termWidth))
		}
		sb.WriteLine(t.formatDelim(termWidth))

		if statusMsg != "" {
			sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
		} else if totalPages > 1 {
			sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Press [Tab / 1-4] switch tabs, [N/P] turn pages, or [Esc] Back to Logs"), termWidth))
		} else {
			sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Press [Tab / 1-4] switch tabs, or [Esc] Back to Logs"), termWidth))
		}
		if !compactHeader || termHeight >= 28 {
			sb.WriteByte('\n')
		}

		return strings.TrimRight(sb.String(), "\r\n"), totalPages
	}

	linesPerItem := 1
	if termWidth < 74 {
		linesPerItem = 2
	}

	compactHeader := termHeight > 0 && termHeight < 32
	overheadLines := 20
	if compactHeader {
		overheadLines = 11
		if termWidth < 76 {
			overheadLines = 12
		}
	}

	// Count categories and spacers needed if all rows were rendered on a single page
	numCategories := 0
	var lastCat string
	for _, r := range rows {
		if r.Category != lastCat {
			numCategories++
			lastCat = r.Category
		}
	}
	totalCatLines := numCategories
	if !compactHeader && numCategories > 1 {
		totalCatLines += (numCategories - 1)
	}
	minHeightForSinglePage := len(rows)*linesPerItem + totalCatLines + 2 + overheadLines

	var itemsPerPage int
	if termHeight <= 0 || (termHeight >= minHeightForSinglePage && len(rows) > 0) {
		itemsPerPage = len(rows)
	} else if termHeight >= 48 {
		// Medium-tall terminals (48-73 lines, such as standard 60-height):
		// Split neatly into 2 balanced pages (20 items each) so both pages fit with generous margin.
		if len(rows) > 12 {
			itemsPerPage = (len(rows) + 1) / 2
		} else {
			itemsPerPage = len(rows)
		}
	} else if termHeight >= 36 {
		availCardLines := termHeight - overheadLines
		if termWidth < 74 {
			itemsPerPage = max(4, (availCardLines-6)/2)
		} else {
			itemsPerPage = max(8, availCardLines-7)
		}
	} else if termHeight >= 28 {
		availCardLines := termHeight - overheadLines
		if termWidth < 74 {
			itemsPerPage = max(4, (availCardLines-5)/2)
		} else {
			itemsPerPage = max(6, availCardLines-5)
		}
	} else if termHeight >= 24 {
		if termWidth < 74 {
			itemsPerPage = max(4, (termHeight-overheadLines-4)/2)
		} else {
			itemsPerPage = 9
		}
	} else {
		availCardLines := max(3, termHeight-overheadLines)
		itemsPerPage = max(3, (availCardLines-3)/linesPerItem)
	}

	totalPages := 1
	if len(rows) > 0 {
		totalPages = (len(rows) + itemsPerPage - 1) / itemsPerPage
	}

	page = max(0, min(page, totalPages-1))

	startIndex := page * itemsPerPage
	endIndex := min(len(rows), startIndex+itemsPerPage)

	var sb LineBuilder
	sb.Grow(4096)

	// 1. Header Banner & Title
	if !compactHeader {
		sb.WriteLine(t.FormatSubmenuTopBar(version, termWidth, pSnap, termHeight))
		sb.WriteByte('\n')
	} else {
		sb.WriteLine(t.formatTextCenter(t.FormatRainbow(version), termWidth))
	}
	sb.WriteLine(t.formatRainbowHeader("🏆 Lifetime Statistics", termWidth))

	// 2. Submenu Tab Bar
	sb.WriteLine(t.formatLifetimeStatsTabBar(2, termWidth, pSnap.HasPrestigeUnlocked()))
	if !compactHeader || termHeight >= 28 {
		sb.WriteByte('\n')
	}

	// 3. Section Overview & Page Tracker
	subHeader := fmt.Sprintf("Hero Lifetime Dossier  •  Page %d of %d (Stats %d-%d of %d)",
		page+1, totalPages, startIndex+1, endIndex, len(rows))
	sb.WriteLine(t.formatTextCenter(t.TextBold.Sprint(subHeader), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	// 4. Render Stat Rows with Section Subheaders
	useTwoLines := termWidth < 74

	boxWidth := min(termWidth-2, 84)
	if boxWidth < 24 {
		boxWidth = termWidth
	}
	innerWidth := max(20, boxWidth-4)

	maxLabelLen := 0
	for i := startIndex; i < endIndex; i++ {
		if l := renderer.VisibleLen(rows[i].Label); l > maxLabelLen {
			maxLabelLen = l
		}
	}
	targetLabelWidth := max(28, maxLabelLen+1)

	var recordLines []string
	var lastCategory string

	for i := startIndex; i < endIndex; i++ {
		row := rows[i]

		// Section subheader whenever category begins or changes
		if i == startIndex || row.Category != lastCategory {
			if i > startIndex && !compactHeader {
				recordLines = append(recordLines, "")
			}
			icon, catName := getCategoryHeader(row.Category)
			prefix := fmt.Sprintf("── %s %s ", icon, catName)
			prefixLen := renderer.VisibleLen(prefix)
			ruleLen := max(3, innerWidth-prefixLen)
			subLine := fmt.Sprintf("%s%s%s%s",
				t.Grey.Sprint("── "),
				icon+" ",
				t.AltTextBold.Sprint(catName),
				t.Grey.Sprint(" "+strings.Repeat("─", ruleLen)),
			)
			recordLines = append(recordLines, subLine)
			lastCategory = row.Category
		}

		valStr := t.TextBold.Sprint(row.Value)
		singleLineWidth := 2 + targetLabelWidth + 1 + renderer.VisibleLen(row.Value)
		rowTwoLines := useTwoLines || singleLineWidth > innerWidth

		if !rowTwoLines {
			dotsPart := formatLeaderDots(row.Label, targetLabelWidth, t.Grey)
			line := fmt.Sprintf("  %s %s", dotsPart, valStr)
			recordLines = append(recordLines, line)
		} else {
			line1 := fmt.Sprintf("  %s:", t.TextBold.Sprint(row.Label))
			line2 := "      " + valStr
			recordLines = append(recordLines, line1)
			if renderer.VisibleLen(line2) > innerWidth && innerWidth > 20 {
				wrapped := t.WrapStatusMessage(strings.TrimSpace(line2), innerWidth-6)
				for wl := range strings.SplitSeq(wrapped, "\n") {
					recordLines = append(recordLines, "      "+wl)
				}
			} else {
				recordLines = append(recordLines, line2)
			}
		}
	}

	card := t.FrameBlock("📜 Hero Lifetime Records", recordLines, boxWidth, len(recordLines)+2, t.LavenderBold)
	for _, l := range card {
		sb.WriteLine(t.formatTextCenter(l, termWidth))
	}

	// 5. Controls Footer
	sb.WriteLine(t.formatDelim(termWidth))
	if totalPages > 1 {
		sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(statsTabKeysMultiPage, statsTabLabelsMultiPage, termWidth), termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(statsTabKeys1Page, statsTabLabels1Page, termWidth), termWidth))
	}
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else if totalPages > 1 {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Use [Tab] to switch tabs, [↑/↓] or [N/P] to turn pages, or [Esc] Back to Logs"), termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Use [Tab] to switch tabs, or [Esc] Back to Logs"), termWidth))
	}
	if !compactHeader || termHeight >= 28 {
		sb.WriteByte('\n')
	}

	return strings.TrimRight(sb.String(), "\r\n"), totalPages
}

// renderProgressBar renders a block-style visual progress bar.
func renderProgressBar(pct float64, barWidth int) string {
	if barWidth < 4 {
		barWidth = 8
	}
	filled := int(math.Round(pct * float64(barWidth)))
	if filled > barWidth {
		filled = barWidth
	}
	if filled < 0 {
		filled = 0
	}
	empty := barWidth - filled
	return strings.Repeat("█", filled) + strings.Repeat("░", empty)
}

// renderAchievementEntry formats a single achievement entry with icon, level, bonus, description, and progress bar.
func (t *Theme) renderAchievementEntry(st player.AchievementStatus, contentWidth int) []string {
	var lines []string
	var rankBadge string
	if st.IsMaxed {
		rankBadge = t.Gold.Sprintf("★ MASTERED [Lvl %d] ★", st.MaxLevel)
	} else {
		rankBadge = t.TextBold.Sprintf("[Lvl %d/%d]", st.CurrentLevel, st.MaxLevel)
	}

	bonusDesc := t.Success.Sprint(st.FormatBonus())
	titleLine := fmt.Sprintf("  %s%s %s   %s", padIcon(st.Icon), t.Highlight.Sprint(st.Name), rankBadge, bonusDesc)
	if renderer.VisibleLen(titleLine) > contentWidth {
		lines = append(lines, fmt.Sprintf("  %s%s %s", padIcon(st.Icon), t.Highlight.Sprint(st.Name), rankBadge))
		lines = append(lines, fmt.Sprintf("      %s", bonusDesc))
	} else {
		lines = append(lines, titleLine)
	}

	availDescWidth := max(16, contentWidth-4)
	if renderer.VisibleLen("    "+st.Description) <= contentWidth {
		lines = append(lines, "    "+t.TextItalic.Sprint(st.Description))
	} else {
		wrapped := t.WrapStatusMessage(st.Description, availDescWidth)
		for wl := range strings.SplitSeq(wrapped, "\n") {
			lines = append(lines, "    "+t.TextItalic.Sprint(wl))
		}
	}

	barWidth := min(20, max(4, contentWidth-45))
	barStr := renderProgressBar(st.ProgressPct, barWidth)
	var progText string
	if st.IsMaxed {
		progText = fmt.Sprintf("Progress: [%s] %.0f %s (Max Level Reached)", t.XP.Sprint(barStr), st.CurrentValue, st.Unit)
		if renderer.VisibleLen("    "+progText) > contentWidth {
			progText = fmt.Sprintf("Progress: [%s] %.0f %s (MAX)", t.XP.Sprint(barStr), st.CurrentValue, st.Unit)
		}
		if renderer.VisibleLen("    "+progText) > contentWidth {
			progText = fmt.Sprintf("Progress: %.0f %s (MAX)", st.CurrentValue, st.Unit)
		}
	} else {
		needed := math.Max(0, st.NextLevelReq-st.CurrentValue)
		progText = fmt.Sprintf("Progress: [%s] %.0f / %.0f %s (%.1f%%, %.0f needed for Lvl %d)",
			t.XP.Sprint(barStr), st.CurrentValue, st.NextLevelReq, st.Unit, st.ProgressPct*100.0, needed, st.CurrentLevel+1)
		if renderer.VisibleLen("    "+progText) > contentWidth {
			progText = fmt.Sprintf("Progress: [%s] %.0f/%.0f %s (%.1f%%, %.0f req for Lvl %d)",
				t.XP.Sprint(barStr), st.CurrentValue, st.NextLevelReq, st.Unit, st.ProgressPct*100.0, needed, st.CurrentLevel+1)
		}
		if renderer.VisibleLen("    "+progText) > contentWidth {
			progText = fmt.Sprintf("Progress: [%s] %.0f/%.0f %s (%.0f req)",
				t.XP.Sprint(barStr), st.CurrentValue, st.NextLevelReq, st.Unit, needed)
		}
		if renderer.VisibleLen("    "+progText) > contentWidth {
			overflow := renderer.VisibleLen("    "+progText) - contentWidth
			shrunkWidth := barWidth - overflow
			if shrunkWidth >= 2 {
				shrunkBar := renderProgressBar(st.ProgressPct, shrunkWidth)
				progText = fmt.Sprintf("Progress: [%s] %.0f/%.0f %s (%.0f req)",
					t.XP.Sprint(shrunkBar), st.CurrentValue, st.NextLevelReq, st.Unit, needed)
			}
		}
		if renderer.VisibleLen("    "+progText) > contentWidth {
			progText = fmt.Sprintf("Progress: %.0f/%.0f %s (%.0f req)",
				st.CurrentValue, st.NextLevelReq, st.Unit, needed)
		}
		if renderer.VisibleLen("    "+progText) > contentWidth {
			progText = fmt.Sprintf("Progress: %s/%s %s (%s req)",
				formatCompactNumber(int64(st.CurrentValue)),
				formatCompactNumber(int64(st.NextLevelReq)),
				st.Unit,
				formatCompactNumber(int64(needed)))
		}
	}
	lines = append(lines, "    "+progText)
	return lines
}

// FormatAchievementsMenu renders the Lifetime Milestones & Achievements tab with dynamic height awareness and pagination.
func (t *Theme) FormatAchievementsMenu(version string, termWidth, termHeight, page int, statusMsg string, pSnap player.Snapshot) (string, int) {
	statuses, _ := player.EvaluateAchievements(pSnap.Meta, pSnap)

	totalRanks := 0
	maxTotalRanks := len(statuses) * player.MaxAchievementLevel
	for _, st := range statuses {
		totalRanks += st.CurrentLevel
	}

	compactHeader := termHeight > 0 && termHeight < 32

	// Overhead: Header (title/tabs/progress/delim), Box borders (2 lines), Footer (4-5 lines)
	overheadLines := 19
	if compactHeader {
		overheadLines = 11
		if termWidth < 76 {
			overheadLines = 12
		}
	}
	linesPerItem := 4
	if termWidth < 65 {
		linesPerItem = 5
	}

	useSideBySide := termWidth >= 104 && len(statuses) >= 2
	itemsPerCol := max(2, (termHeight-overheadLines)/linesPerItem)
	itemsPerPage := itemsPerCol
	if useSideBySide {
		itemsPerPage = itemsPerCol * 2
	}

	totalPages := 1
	if len(statuses) > 0 {
		totalPages = (len(statuses) + itemsPerPage - 1) / itemsPerPage
	}

	page = max(0, min(page, totalPages-1))
	startIndex := page * itemsPerPage
	endIndex := min(len(statuses), startIndex+itemsPerPage)

	var sb LineBuilder
	sb.Grow(4096)

	// 1. Header Banner & Title
	if !compactHeader {
		sb.WriteLine(t.FormatSubmenuTopBar(version, termWidth, pSnap, termHeight))
		sb.WriteByte('\n')
	} else {
		sb.WriteLine(t.formatTextCenter(t.FormatRainbow(version), termWidth))
	}
	sb.WriteLine(t.formatRainbowHeader("🏆 Lifetime Statistics", termWidth))

	// 2. Submenu Tab Bar
	sb.WriteLine(t.formatLifetimeStatsTabBar(3, termWidth, pSnap.HasPrestigeUnlocked()))
	if !compactHeader || termHeight >= 28 {
		sb.WriteByte('\n')
	}

	// 3. Section Overview & Overall Progress
	milestonePct := float64(totalRanks) / float64(maxTotalRanks) * 100.0
	subHeader := fmt.Sprintf("Hero Lifetime Milestones  •  %d / %d Total Ranks (%.1f%%)  •  Page %d of %d",
		totalRanks, maxTotalRanks, milestonePct, page+1, totalPages)
	sb.WriteLine(t.formatTextCenter(t.TextBold.Sprint(subHeader), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	// 4. Achievement Items
	boxWidth := min(termWidth-4, 84)
	if useSideBySide {
		boxWidth = min(termWidth-4, 150+max(0, termWidth-150)/2)
	} else if boxWidth < 24 {
		boxWidth = termWidth
	}

	if useSideBySide {
		colWidthA := (boxWidth - 2) / 2
		colWidthB := boxWidth - 2 - colWidthA

		count := endIndex - startIndex
		half := (count + 1) / 2
		col1End := startIndex + half
		col2Start := col1End
		col2End := endIndex

		var linesA, linesB []string
		for i := startIndex; i < col1End; i++ {
			linesA = append(linesA, t.renderAchievementEntry(statuses[i], colWidthA-4)...)
			if i < col1End-1 {
				linesA = append(linesA, "")
			}
		}
		for i := col2Start; i < col2End; i++ {
			linesB = append(linesB, t.renderAchievementEntry(statuses[i], colWidthB-4)...)
			if i < col2End-1 {
				linesB = append(linesB, "")
			}
		}

		cardHeight := max(len(linesA), len(linesB)) + 2
		cardA := t.FrameBlock("🎖️ Hero Lifetime Milestones", linesA, colWidthA, cardHeight, t.LavenderBold)
		cardB := t.FrameBlock("🎖️ Hero Lifetime Milestones", linesB, colWidthB, cardHeight, t.LavenderBold)

		for _, l := range t.renderSideBySideCards(cardA, cardB, colWidthA, colWidthB, termWidth) {
			sb.WriteLine(l)
		}
	} else {
		contentWidth := max(20, boxWidth-4)
		var achLines []string
		for i := startIndex; i < endIndex; i++ {
			achLines = append(achLines, t.renderAchievementEntry(statuses[i], contentWidth)...)
			if i < endIndex-1 {
				achLines = append(achLines, "")
			}
		}

		card := t.FrameBlock("🎖️ Hero Lifetime Milestones", achLines, boxWidth, len(achLines)+2, t.LavenderBold)
		for _, l := range card {
			sb.WriteLine(t.formatTextCenter(l, termWidth))
		}
	}

	// 5. Controls Footer
	sb.WriteLine(t.formatDelim(termWidth))
	if totalPages > 1 {
		sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(statsTabKeysMultiPage, statsTabLabelsMultiPage, termWidth), termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(statsTabKeys1Page, statsTabLabels1Page, termWidth), termWidth))
	}
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else if totalPages > 1 {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Use [Tab] to switch tabs, [↑/↓] or [N/P] to turn pages, or [Esc] Back to Logs"), termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Use [Tab] to switch tabs, or [Esc] Back to Logs"), termWidth))
	}
	if !compactHeader || termHeight >= 28 {
		sb.WriteByte('\n')
	}

	return strings.TrimRight(sb.String(), "\r\n"), totalPages
}

// FormatPlayerAttributesMenu renders the Final Calculated Attributes & Stat Breakdown tab.
func (t *Theme) FormatPlayerAttributesMenu(version string, termWidth, termHeight, page int, statusMsg string, pSnap player.Snapshot) (string, int) {
	eff := player.CalculateEffectiveStats(pSnap)

	useSideBySide := termWidth >= 104 && (termHeight <= 0 || termHeight >= 28)

	var totalPages int
	switch {
	case useSideBySide || termHeight <= 0 || termHeight >= 56:
		totalPages = 1
	case termHeight < 24:
		totalPages = 4
	default:
		totalPages = 2
	}
	page = max(0, min(page, totalPages-1))

	var sb LineBuilder
	sb.Grow(4096)

	compactHeader := termHeight > 0 && termHeight < 32

	// 1. Header Banner & Title
	if !compactHeader {
		sb.WriteLine(t.FormatSubmenuTopBar(version, termWidth, pSnap, termHeight))
		sb.WriteByte('\n')
	} else {
		sb.WriteLine(t.formatTextCenter(t.FormatRainbow(version), termWidth))
	}
	sb.WriteLine(t.formatRainbowHeader("🏆 Lifetime Statistics", termWidth))

	// 2. Submenu Tab Bar
	sb.WriteLine(t.formatLifetimeStatsTabBar(1, termWidth, pSnap.HasPrestigeUnlocked()))
	if !compactHeader || termHeight >= 28 {
		sb.WriteByte('\n')
	}

	// 3. Section Overview
	pageTitle := "Comprehensive Combat & Progression Attributes"
	if !useSideBySide {
		switch totalPages {
		case 2:
			if page == 0 {
				pageTitle = "Combat Attributes (Offense & Defense)  •  Page 1 of 2"
			} else {
				pageTitle = "Companion & World Multipliers  •  Page 2 of 2"
			}
		case 4:
			switch page {
			case 0:
				pageTitle = "Offensive Combat Attributes  •  Page 1 of 4"
			case 1:
				pageTitle = "Defense & Sustain Attributes  •  Page 2 of 4"
			case 2:
				pageTitle = "Active Companion Details  •  Page 3 of 4"
			case 3:
				pageTitle = "World & Economy Multipliers  •  Page 4 of 4"
			}
		}
	}
	sb.WriteLine(t.formatTextCenter(t.TextBold.Sprint(pageTitle), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	boxWidth := min(termWidth-4, 84)
	if useSideBySide {
		boxWidth = min(termWidth-4, 150+max(0, termWidth-150)/2)
	} else if boxWidth < 24 {
		boxWidth = termWidth
	}
	leftPad := "  "

	renderRowTo := func(targetLines *[]string, icon, label, value, breakdown string, maxContentWidth int) {
		valStyled := t.TextBold.Sprint(value)
		header := fmt.Sprintf("%s%s %-18s %s", leftPad, icon, t.Highlight.Sprint(label+":"), valStyled)
		*targetLines = append(*targetLines, header)
		if breakdown == "" || (termHeight > 0 && termHeight < 24) {
			return
		}

		prefixStr := fmt.Sprintf("%s    %s ", leftPad, t.Hint.Sprint("Breakdown:"))
		prefixVis := renderer.VisibleLen(prefixStr)

		if prefixVis+renderer.VisibleLen(breakdown) <= maxContentWidth {
			*targetLines = append(*targetLines, prefixStr+t.TextItalic.Sprint(breakdown))
		} else if maxContentWidth > prefixVis+20 {
			availWidth := maxContentWidth - prefixVis
			words := wrapWords(breakdown, availWidth)
			hangIndent := strings.Repeat(" ", prefixVis)
			for i, wLine := range words {
				if i == 0 {
					*targetLines = append(*targetLines, prefixStr+t.TextItalic.Sprint(wLine))
				} else {
					*targetLines = append(*targetLines, hangIndent+t.TextItalic.Sprint(wLine))
				}
			}
		} else {
			*targetLines = append(*targetLines, fmt.Sprintf("%s    %s", leftPad, t.Hint.Sprint("Breakdown:")))
			subIndent := leftPad + "      "
			subAvail := max(15, maxContentWidth-renderer.VisibleLen(subIndent))
			words := wrapWords(breakdown, subAvail)
			for _, wLine := range words {
				*targetLines = append(*targetLines, subIndent+t.TextItalic.Sprint(wLine))
			}
		}
	}

	buildCombatLines := func(cWidth int) []string {
		var lines []string
		lines = append(lines, t.AltTextBold.Sprint("  ⚔️ OFFENSIVE COMBAT ATTRIBUTES"))

		hitVal := fmt.Sprintf("%d DMG", eff.Hit)
		var hitBd string
		if eff.AttackAchievementPct > 0 {
			hitBd = fmt.Sprintf("Base %d + Upgrades (+%d) + Pet (+%d) × Foe Slayer (+%.1f%%)",
				eff.BaseHit, eff.UpgradeHit, eff.PetBuffHit, eff.AttackAchievementPct*100.0)
		} else {
			hitBd = fmt.Sprintf("Base %d + Upgrades (+%d) + Pet (+%d)", eff.BaseHit, eff.UpgradeHit, eff.PetBuffHit)
		}
		renderRowTo(&lines, "⚔️", "Attack Damage", hitVal, hitBd, cWidth)

		chanceVal := fmt.Sprintf("%.1f%%", eff.Chance*100.0)
		chanceBd := fmt.Sprintf("Base 75.0%% + Upgrades (+%.1f%%) + Pet (+%.1f%%)",
			eff.UpgradeChance*100.0, eff.PetBuffChance*100.0)
		renderRowTo(&lines, "🎯", "Hit Accuracy", chanceVal, chanceBd, cWidth)

		speedVal := fmt.Sprintf("%.2fs per swing", eff.Interval.Seconds())
		speedBd := fmt.Sprintf("Base 5.00s - Speed Upgrades (-%v)", eff.UpgradeIntervalReduction)
		renderRowTo(&lines, "⚡", "Attack Speed", speedVal, speedBd, cWidth)

		critVal := fmt.Sprintf("%.2f%% (%.2fx dmg)", eff.CritChance*100.0, eff.CritDamage)
		critBd := fmt.Sprintf("Base 0.0%% + Upgrades (+%.1f%%) + Pet (+%.2f%%) + Artisan (+%.2f%%)",
			eff.UpgradeCritChance*100.0, eff.PetBuffCritChance*100.0, eff.AchCritChance*100.0)
		if eff.AchCritDamage > 0 {
			critBd += fmt.Sprintf(" | Dmg: +%.1f%% Devastator", eff.AchCritDamage*100.0)
		}
		renderRowTo(&lines, "💥", "Critical Strike", critVal, critBd, cWidth)

		doubleVal := fmt.Sprintf("%.2f%%", eff.DoubleHit*100.0)
		doubleBd := fmt.Sprintf("Upgrades (+%.2f%%) + Pet (+%.2f%%) + High Roller (+%.2f%%)",
			eff.UpgradeDoubleHit*100.0, eff.PetBuffDoubleHit*100.0, eff.AchDoubleHit*100.0)
		renderRowTo(&lines, "⚡", "Double Strike", doubleVal, doubleBd, cWidth)

		spellVal := fmt.Sprintf("+%.1f%%", eff.SpellPower*100.0)
		var spellParts []string
		spellParts = append(spellParts, fmt.Sprintf("Upgrades (+%.1f%%)", eff.UpgradeSpellPower*100.0))
		if eff.AchSpellPowerPct > 0 {
			spellParts = append(spellParts, fmt.Sprintf("Archmage (+%.1f%%)", eff.AchSpellPowerPct*100.0))
		}
		renderRowTo(&lines, "✨", "Spell Power", spellVal, strings.Join(spellParts, " + "), cWidth)

		lines = append(lines, "")
		lines = append(lines, t.AltTextBold.Sprint("  🛡️ DEFENSE & SUSTAIN ATTRIBUTES"))

		hpVal := fmt.Sprintf("%d / %d HP", eff.CurrentHP, eff.MaxHP)
		var hpBd string
		if eff.HPAchievementPct > 0 {
			hpBd = fmt.Sprintf("Base %d + Upgrades (+%d) × Titan's Vigor (+%.1f%%)",
				eff.BaseMaxHP, eff.UpgradeMaxHP, eff.HPAchievementPct*100.0)
		} else {
			hpBd = fmt.Sprintf("Base %d + Upgrades (+%d)", eff.BaseMaxHP, eff.UpgradeMaxHP)
		}
		renderRowTo(&lines, "❤️", "Maximum Health", hpVal, hpBd, cWidth)

		lsVal := fmt.Sprintf("%.1f%% on hit", eff.Lifesteal*100.0)
		lsBd := fmt.Sprintf("Upgrades (+%.1f%%)", eff.UpgradeLifesteal*100.0)
		renderRowTo(&lines, "🩸", "Life Steal", lsVal, lsBd, cWidth)

		svVal := fmt.Sprintf("%.1f%% on spell hit", eff.SpellVamp*100.0)
		svBd := fmt.Sprintf("Upgrades (+%.1f%%)", eff.UpgradeSpellVamp*100.0)
		renderRowTo(&lines, "🦇", "Spell Vamp", svVal, svBd, cWidth)

		healerVal := fmt.Sprintf("%.1f%% HP / %v (Revive: %v)", eff.RegenRate*100.0, eff.RegenInterval, eff.ReviveDelay)
		healerBd := "Scales with Auto-Healer level"
		renderRowTo(&lines, "🩹", "Auto-Healer", healerVal, healerBd, cWidth)

		return lines
	}

	buildWorldLines := func(cWidth int) []string {
		var lines []string
		lines = append(lines, t.AltTextBold.Sprint("  🐾 ACTIVE COMPANION DETAILS"))
		if eff.PetName != "" {
			petHeader := fmt.Sprintf("%s (Level %d)", eff.PetName, eff.PetLevel)
			petAtk := fmt.Sprintf("%d DMG every %v", eff.PetAttack, eff.PetInterval)
			petBuffs := fmt.Sprintf("+%d DMG, +%.1f%% Acc, +%.2f%% Crit, +%.2f%% Double",
				eff.PetBuffHit, eff.PetBuffChance*100.0, eff.PetBuffCritChance*100.0, eff.PetBuffDoubleHit*100.0)
			renderRowTo(&lines, "🐾", "Companion", petHeader, "Combat: "+petAtk+" | Passive: "+petBuffs, cWidth)
		} else {
			renderRowTo(&lines, "🐾", "Companion", "None Equipped", "Summon and equip pets in [P] Pets menu", cWidth)
		}

		lines = append(lines, "")
		lines = append(lines, t.AltTextBold.Sprint("  🗺️ WORLD & ECONOMY MULTIPLIERS"))

		zInfo, _ := zone.GetZoneInfo(pSnap.CurrentZone)
		zoneName := pSnap.CurrentZone.String()
		if zInfo.Name != "" {
			zoneName = zInfo.Name
		}
		zoneVal := fmt.Sprintf("%s (Mastery Lvl %d)", zoneName, eff.ZoneLevel)
		zoneBd := fmt.Sprintf("+%.1f%% XP & Resource Drops, %.2fx Treasure Rat Spawns from zone mastery",
			eff.ZoneBonusPct*100.0, eff.ZoneRatMultiplier)
		renderRowTo(&lines, "🗺️", "Zone Mastery", zoneVal, zoneBd, cWidth)

		dropVal := fmt.Sprintf("Iron %.2fx • Silver %.2fx • Gold %.2fx",
			eff.TotalIronMultiplier, eff.TotalSilverMultiplier, eff.TotalGoldMultiplier)
		dropBd := fmt.Sprintf("Zone Mastery (+%.1f%%) | Iron (+%.1f%%), Silver (+%.1f%%), Gold (+%.1f%%)",
			eff.ZoneBonusPct*100.0, eff.IronAchievementPct*100.0, eff.SilverAchievementPct*100.0, eff.GoldAchievementPct*100.0)
		renderRowTo(&lines, "💰", "Resource Drops", dropVal, dropBd, cWidth)

		xpVal := fmt.Sprintf("%.2fx multiplier (+%.1f%%)", eff.TotalXPMultiplier, (eff.TotalXPMultiplier-1.0)*100.0)
		xpBd := fmt.Sprintf("Upgrades (+%.1f%%) + Zone Mastery (+%.1f%%) + Bestiary Scholar (+%.2f%%)",
			eff.UpgradeXPPct*100.0, eff.ZoneBonusPct*100.0, eff.XPAchievementPct*100.0)
		renderRowTo(&lines, "✨", "Experience Gain", xpVal, xpBd, cWidth)

		return lines
	}

	if useSideBySide {
		colWidthA := (boxWidth - 2) / 2
		colWidthB := boxWidth - 2 - colWidthA

		linesA := buildCombatLines(colWidthA - 4)
		linesB := buildWorldLines(colWidthB - 4)

		cardHeight := max(len(linesA), len(linesB)) + 2
		cardA := t.FrameBlock("⚔️ Combat Attributes (Offense & Defense)", linesA, colWidthA, cardHeight, t.LavenderBold)
		cardB := t.FrameBlock("🐾 Companion & World Multipliers", linesB, colWidthB, cardHeight, t.LavenderBold)

		for _, l := range t.renderSideBySideCards(cardA, cardB, colWidthA, colWidthB, termWidth) {
			sb.WriteLine(l)
		}
	} else {
		contentWidth := max(20, boxWidth-4)
		var attrLines []string
		showOffense := totalPages == 1 || (totalPages == 2 && page == 0) || (totalPages == 4 && page == 0)
		showDefense := totalPages == 1 || (totalPages == 2 && page == 0) || (totalPages == 4 && page == 1)
		showCompanion := totalPages == 1 || (totalPages == 2 && page == 1) || (totalPages == 4 && page == 2)
		showWorld := totalPages == 1 || (totalPages == 2 && page == 1) || (totalPages == 4 && page == 3)

		if showOffense || showDefense {
			cLines := buildCombatLines(contentWidth)
			if !showDefense {
				// Only show first section
				for _, l := range cLines {
					if strings.Contains(l, "DEFENSE & SUSTAIN") {
						break
					}
					attrLines = append(attrLines, l)
				}
			} else if !showOffense {
				// Only show defense section
				foundDef := false
				for _, l := range cLines {
					if strings.Contains(l, "DEFENSE & SUSTAIN") {
						foundDef = true
					}
					if foundDef {
						attrLines = append(attrLines, l)
					}
				}
			} else {
				attrLines = append(attrLines, cLines...)
			}
		}

		if (showOffense || showDefense) && (showCompanion || showWorld) {
			attrLines = append(attrLines, "")
		}

		if showCompanion || showWorld {
			wLines := buildWorldLines(contentWidth)
			if !showWorld {
				for _, l := range wLines {
					if strings.Contains(l, "WORLD & ECONOMY") {
						break
					}
					attrLines = append(attrLines, l)
				}
			} else if !showCompanion {
				foundWorld := false
				for _, l := range wLines {
					if strings.Contains(l, "WORLD & ECONOMY") {
						foundWorld = true
					}
					if foundWorld {
						attrLines = append(attrLines, l)
					}
				}
			} else {
				attrLines = append(attrLines, wLines...)
			}
		}

		card := t.FrameBlock("⚔️ Comprehensive Combat Attributes", attrLines, boxWidth, len(attrLines)+2, t.LavenderBold)
		for _, l := range card {
			sb.WriteLine(t.formatTextCenter(l, termWidth))
		}
	}

	// 5. Controls Footer
	sb.WriteLine(t.formatDelim(termWidth))
	if totalPages > 1 {
		sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(statsTabKeysMultiPage, statsTabLabelsMultiPage, termWidth), termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(statsTabKeys1Page, statsTabLabels1Page, termWidth), termWidth))
	}
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else if totalPages > 1 {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Use [Tab] to switch tabs, [↑/↓] or [N/P] to turn pages, or [Esc] Back to Logs"), termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Use [Tab] to switch tabs, or [Esc] Back to Logs"), termWidth))
	}
	if !compactHeader || termHeight >= 28 {
		sb.WriteByte('\n')
	}

	return strings.TrimRight(sb.String(), "\r\n"), totalPages
}

// FormatPrestigeStatsMenu renders the 5th tab of Lifetime Statistics: Abyssal Records & Prestige Metadata.
func (t *Theme) FormatPrestigeStatsMenu(version string, termWidth, termHeight, page int, statusMsg string, pSnap player.Snapshot) (string, int) {
	compactHeader := termHeight > 0 && termHeight < 32
	useSideBySide := termWidth >= 104 && (termHeight <= 0 || termHeight >= 28)

	var sb LineBuilder
	sb.Grow(4096)

	// 1. Header Banner & Title
	if !compactHeader {
		sb.WriteLine(t.FormatSubmenuTopBar(version, termWidth, pSnap, termHeight))
		sb.WriteByte('\n')
	} else {
		sb.WriteLine(t.formatTextCenter(t.FormatRainbow(version), termWidth))
	}
	sb.WriteLine(t.formatRainbowHeader("🏆 Lifetime Statistics", termWidth))

	// 2. Submenu Tab Bar (Tab 5: Abyssal Records)
	sb.WriteLine(t.formatLifetimeStatsTabBar(5, termWidth, true))
	if !compactHeader || termHeight >= 28 {
		sb.WriteByte('\n')
	}

	// 3. Section Overview
	subHeader := "Enigmatic Abysm & Prestige Progression Dossier"
	sb.WriteLine(t.formatTextCenter(t.TextBold.Sprint(subHeader), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	boxWidth := min(termWidth-4, 88)
	if useSideBySide {
		boxWidth = min(termWidth-4, 140+max(0, termWidth-140)/2)
	}

	// Card 1: Abysm Combat
	var combatLines []string
	combatLines = append(combatLines, fmt.Sprintf("  %s %s",
		t.Hint.Sprint("Current Victory Streak:  "),
		t.PurpleBold.Sprintf("%d foes (without reviving)", pSnap.Meta.AbysmStreak)))
	combatLines = append(combatLines, fmt.Sprintf("  %s %s",
		t.Hint.Sprint("Best Streak Record:      "),
		t.GoldBold.Sprintf("%d foes", pSnap.Meta.AbysmBestStreak)))
	combatLines = append(combatLines, fmt.Sprintf("  %s %s",
		t.Hint.Sprint("Lifetime Abysm Defeats:  "),
		t.TextBold.Sprintf("%d foes", pSnap.Meta.AbysmTotalDefeats)))
	combatLines = append(combatLines, fmt.Sprintf("  %s %s",
		t.Hint.Sprint("Dynamic Threat Scaling:  "),
		t.Error.Sprint("+10% HP, +8% Atk per streak victory")))
	combatLines = append(combatLines, fmt.Sprintf("  %s %s",
		t.Hint.Sprint("Defeat Penalty Policy:   "),
		t.Hint.Sprint("Enemy scaling resets to base upon fainting")))
	combatLines = append(combatLines, fmt.Sprintf("  %s %s",
		t.Hint.Sprint("Abysm Unique Drops:      "),
		t.Success.Sprint("Night Crystals (🔮), Spell Gems, Lucky Tickets")))

	// Card 2: Prestige Economy & Transcendence
	var vaultLines []string
	vaultLines = append(vaultLines, fmt.Sprintf("  %s %s",
		t.Hint.Sprint("Night Crystals in Vault: "),
		t.PurpleBold.Sprintf("%d 🔮", pSnap.NightCrystal)))
	vaultLines = append(vaultLines, fmt.Sprintf("  %s %s",
		t.Hint.Sprint("Lifetime Crystals Gained:"),
		t.TextBold.Sprintf("%d 🔮", pSnap.Meta.NightCrystalsGained)))
	vaultLines = append(vaultLines, fmt.Sprintf("  %s %s",
		t.Hint.Sprint("Lifetime Crystals Spent: "),
		t.TextBold.Sprintf("%d 🔮", pSnap.Meta.NightCrystalsSpent)))
	vaultLines = append(vaultLines, fmt.Sprintf("  %s %s",
		t.Hint.Sprint("Prestige Upgrades Bought:"),
		t.TextBold.Sprintf("%d upgrades", pSnap.Meta.PrestigeUpgradesPurchased)))
	vaultLines = append(vaultLines, fmt.Sprintf("  %s %s",
		t.Hint.Sprint("Abyssal Tickets Rolled:  "),
		t.TicketBold.Sprintf("%d (20/80 roll split)", pSnap.Meta.PrestigeTicketsRolled)))

	// Check transcended spells
	transCount := 0
	for _, prog := range pSnap.Spells {
		if prog.Level > sorcery.MaxSpellLevel {
			transCount++
		}
	}
	vaultLines = append(vaultLines, fmt.Sprintf("  %s %s",
		t.Hint.Sprint("Transcended Spells (99+):"),
		t.GoldBold.Sprintf("%d spells active", transCount)))
	vaultLines = append(vaultLines, fmt.Sprintf("  %s %s",
		t.Hint.Sprint("Final Companion (Chuck): "),
		t.Success.Sprint("Uncapped Infinite Leveling")))

	if useSideBySide {
		colWidthA := (boxWidth - 2) / 2
		colWidthB := boxWidth - 2 - colWidthA
		cardHeight := max(len(combatLines), len(vaultLines)) + 2

		cardA := t.FrameBlock("🔮 Enigmatic Abysm Combat Records", combatLines, colWidthA, cardHeight, t.PurpleBold)
		cardB := t.FrameBlock("💎 Abyssal Vault & Transcendence", vaultLines, colWidthB, cardHeight, t.PurpleBold)

		for _, l := range t.renderSideBySideCards(cardA, cardB, colWidthA, colWidthB, termWidth) {
			sb.WriteLine(l)
		}
	} else {
		var combined []string
		combined = append(combined, t.PurpleBold.Sprint("── 🔮 Enigmatic Abysm Combat Records ──"))
		combined = append(combined, combatLines...)
		combined = append(combined, "")
		combined = append(combined, t.PurpleBold.Sprint("── 💎 Abyssal Vault & Transcendence ──"))
		combined = append(combined, vaultLines...)

		card := t.FrameBlock("🔮 Abyssal Records & Prestige Metadata", combined, boxWidth, len(combined)+2, t.PurpleBold)
		for _, l := range card {
			sb.WriteLine(t.formatTextCenter(l, termWidth))
		}
	}

	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(statsTabKeys1Page, statsTabLabels1Page, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Use [Tab] to switch tabs, or [Esc] Back to Logs"), termWidth))
	}
	if !compactHeader || termHeight >= 28 {
		sb.WriteByte('\n')
	}

	return strings.TrimRight(sb.String(), "\r\n"), 1
}
