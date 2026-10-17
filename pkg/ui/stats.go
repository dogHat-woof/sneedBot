// stats.go formats lifetime meta statistics menus including the Monster Bestiary
// and player progression records with dynamic terminal-height-aware pagination.

package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/fatih/color"

	"sneeder/pkg/enemy"
	"sneeder/pkg/player"
	"sneeder/pkg/renderer"
	"sneeder/pkg/zone"
)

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
	totalUnique = len(allEnemies)

	discoveredMap := make(map[string]bool)
	for id, count := range pSnap.Meta.EnemyDefeats {
		if count > 0 {
			discoveredMap[id] = true
		}
	}
	discoveredUnique = len(discoveredMap)

	unlockedZones := zone.GetAvailableZones(pSnap.Level)
	for _, z := range unlockedZones {
		zoneEnemies := enemyCache.GetByZone(z.ID)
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

// FormatBestiaryMenu renders the Bestiary tab with dynamic height awareness and pagination.
func (t *Theme) FormatBestiaryMenu(version string, termWidth, termHeight, page int, statusMsg string, pSnap player.Snapshot, enemyCache *enemy.Cache) (string, int) {
	entries, totalUnique, discoveredUnique := BuildBestiaryEntries(pSnap, enemyCache)

	completionPct := 0.0
	if totalUnique > 0 {
		completionPct = float64(discoveredUnique) / float64(totalUnique) * 100.0
	}

	// Overhead: Header (logo/banner/title/tabs ~8 lines), Footer (controls/prompts ~4 lines), Margin ~2
	const overheadLines = 14
	linesPerItem := 2
	if termWidth < 60 {
		linesPerItem = 3
	}
	itemsPerPage := max(2, (termHeight-overheadLines)/linesPerItem)

	totalPages := 1
	if len(entries) > 0 {
		totalPages = (len(entries) + itemsPerPage - 1) / itemsPerPage
	}

	if page < 0 {
		page = 0
	} else if page >= totalPages {
		page = totalPages - 1
	}

	startIndex := page * itemsPerPage
	endIndex := min(len(entries), startIndex+itemsPerPage)

	var sb LineBuilder

	// 1. Header Banner & Title
	sb.WriteLine(t.formatASCIIBlockCenter(sneedBotLogo(), termWidth))
	sb.WriteByte('\n')
	sb.WriteLine(t.formatTextCenter(t.FormatRainbow(version), termWidth))
	sb.WriteByte('\n')
	sb.WriteLine(t.formatRainbowHeader("🏆 Lifetime Statistics", termWidth))

	// 2. Submenu Tab Bar
	tabBar := t.Highlight.Sprint("[1] Bestiary (Active)") + "    " + t.Hint.Sprint("[2] Player Records")
	sb.WriteLine(t.formatTextCenter(tabBar, termWidth))
	sb.WriteByte('\n')

	// 3. Completion Progress Bar
	progLabel := fmt.Sprintf("Bestiary Completion: %d / %d Foes Discovered (%.1f%%)  •  Page %d of %d",
		discoveredUnique, totalUnique, completionPct, page+1, totalPages)
	sb.WriteLine(t.formatTextCenter(t.TextBold.Sprint(progLabel), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	// 4. Page Items
	if len(entries) == 0 {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("No zones unlocked yet."), termWidth))
	} else {
		maxWidth := termWidth - 4
		if maxWidth < 20 {
			maxWidth = termWidth
		}

		for i := startIndex; i < endIndex; i++ {
			entry := entries[i]
			zoneTag := t.AltTextBold.Sprintf("[%s]", entry.ZoneName)

			var nameTag string
			if entry.Discovered {
				nameTag = t.TextBold.Sprintf("%s (Lvl %d)", entry.EnemyName, entry.Level)
				if entry.Rarity == enemy.RarityMythic {
					nameTag = t.CritHit.Sprintf("★ %s (Lvl %d)", entry.EnemyName, entry.Level)
				}
			} else {
				nameTag = t.GreyBold.Sprint("??? (Undiscovered)")
			}

			headerLine := fmt.Sprintf("  %s %s", zoneTag, nameTag)
			if renderer.VisibleLen(headerLine) > maxWidth {
				sb.WriteLine(fmt.Sprintf("  %s", zoneTag))
				sb.WriteLine(fmt.Sprintf("    %s", nameTag))
			} else {
				sb.WriteLine(headerLine)
			}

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

			for _, dl := range formatBulletItems("    ", items, maxWidth) {
				sb.WriteLine(dl)
			}
		}
	}

	// 5. Controls Footer
	sb.WriteLine(t.formatDelim(termWidth))
	keys := []string{"1/2"}
	labels := []string{"Tabs"}
	if totalPages > 1 {
		keys = append(keys, "N/P")
		labels = append(labels, "Page")
	}
	keys = append(keys, "L", "U", "Z", "C", "H")
	labels = append(labels, "Logs", "Upgrades", "Zones", "Themes", "Help")
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(keys, labels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else {
		sb.WriteByte('\n')
	}
	sb.WriteString(t.inputFormatter(">>"))

	return sb.String(), totalPages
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

// BuildPlayerStats compiles all lifetime meta statistics into an ordered list.
func BuildPlayerStats(pSnap player.Snapshot, enemyCache *enemy.Cache) []PlayerStatRow {
	var rows []PlayerStatRow

	// Calculate Bestiary completion
	totalUnique := 0
	discoveredUnique := 0
	if enemyCache != nil {
		all := enemyCache.All()
		totalUnique = len(all)
		for id, count := range pSnap.Meta.EnemyDefeats {
			if count > 0 {
				discoveredUnique++
			}
			_ = id
		}
	}
	bestiaryPct := 0.0
	if totalUnique > 0 {
		bestiaryPct = float64(discoveredUnique) / float64(totalUnique) * 100.0
	}

	reqXP := player.RequiredXP(pSnap.Level)
	xpNeeded := reqXP - pSnap.XP
	if xpNeeded < 0 {
		xpNeeded = 0
	}

	// 1. Character Overview
	rows = append(rows,
		PlayerStatRow{"Character", "Hero Name", pSnap.Name},
		PlayerStatRow{"Character", "Current Level", fmt.Sprintf("Level %d", pSnap.Level)},
		PlayerStatRow{"Character", "Active Zone", pSnap.CurrentZone.String()},
		PlayerStatRow{"Character", "Lifetime Time Played", pSnap.Metadata.TimePlayed.Round(time.Second).String()},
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

	rows = append(rows,
		PlayerStatRow{"Combat", "Total Enemies Defeated", fmt.Sprintf("%d foes", pSnap.Meta.TotalEnemiesDefeated)},
		PlayerStatRow{"Combat", "Total Times Fallen (Deaths)", fmt.Sprintf("%d deaths", pSnap.Meta.TotalTimesFallen)},
		PlayerStatRow{"Combat", "Encounter K/D Ratio", kd},
		PlayerStatRow{"Progression", "Current Level XP", fmt.Sprintf("%.0f / %.0f XP (%.1f%%)", pSnap.XP, reqXP, (pSnap.XP/reqXP)*100)},
		PlayerStatRow{"Progression", "XP Required to Next Level", fmt.Sprintf("%.0f XP needed", xpNeeded)},
		PlayerStatRow{"Progression", "Active Zone Mastery", fmt.Sprintf("Level %d/99 (+%.1f%% XP & Drops)", activeZoneProg.Level, activeZoneBonus)},
		PlayerStatRow{"Progression", "Lifetime Total XP Gained", fmt.Sprintf("%.0f XP", pSnap.Meta.TotalXPGained)},
	)

	// 3. Bestiary & Upgrades
	rows = append(rows,
		PlayerStatRow{"Records", "Bestiary Discovery Rate", fmt.Sprintf("%d / %d Unique Foes (%.1f%%)", discoveredUnique, totalUnique, bestiaryPct)},
		PlayerStatRow{"Records", "Permanent Upgrades Bought", fmt.Sprintf("%d upgrades purchased", pSnap.Meta.TotalUpgradesPurchased)},
	)

	// 4. Resource Economy (Gained / Spent)
	rows = append(rows,
		PlayerStatRow{"Economy", "Total Iron Gained", fmt.Sprintf("%d ⛏️", pSnap.Meta.IronGained)},
		PlayerStatRow{"Economy", "Total Iron Spent", fmt.Sprintf("%d ⛏️", pSnap.Meta.IronSpent)},
		PlayerStatRow{"Economy", "Total Silver Gained", fmt.Sprintf("%d 🪙", pSnap.Meta.SilverGained)},
		PlayerStatRow{"Economy", "Total Silver Spent", fmt.Sprintf("%d 🪙", pSnap.Meta.SilverSpent)},
		PlayerStatRow{"Economy", "Total Gold Gained", fmt.Sprintf("%d 👑", pSnap.Meta.GoldGained)},
		PlayerStatRow{"Economy", "Total Gold Spent", fmt.Sprintf("%d 👑", pSnap.Meta.GoldSpent)},
		PlayerStatRow{"Economy", "Total Tickets Gained", fmt.Sprintf("%d 🎟️", pSnap.Meta.TicketGained)},
		PlayerStatRow{"Economy", "Total Tickets Spent", fmt.Sprintf("%d 🎟️", pSnap.Meta.TicketSpent)},
		PlayerStatRow{"Economy", "Total Tickets Redeemed", fmt.Sprintf("%d 🎟️", pSnap.Meta.TicketsRedeemed)},
	)

	return rows
}

// FormatPlayerStatsMenu renders the Player Lifetime Records tab with dynamic height awareness and pagination.
func (t *Theme) FormatPlayerStatsMenu(version string, termWidth, termHeight, page int, statusMsg string, pSnap player.Snapshot, enemyCache *enemy.Cache) (string, int) {
	rows := BuildPlayerStats(pSnap, enemyCache)

	linesPerItem := 1
	if termWidth < 74 {
		linesPerItem = 2
	}

	// Overhead: Header (~8 lines), Footer (~4 lines), Margin ~2
	const overheadLines = 14
	itemsPerPage := max(3, (termHeight-overheadLines)/linesPerItem)

	totalPages := 1
	if len(rows) > 0 {
		totalPages = (len(rows) + itemsPerPage - 1) / itemsPerPage
	}

	if page < 0 {
		page = 0
	} else if page >= totalPages {
		page = totalPages - 1
	}

	startIndex := page * itemsPerPage
	endIndex := min(len(rows), startIndex+itemsPerPage)

	var sb LineBuilder

	// 1. Header Banner & Title
	sb.WriteLine(t.formatASCIIBlockCenter(sneedBotLogo(), termWidth))
	sb.WriteByte('\n')
	sb.WriteLine(t.formatTextCenter(t.FormatRainbow(version), termWidth))
	sb.WriteByte('\n')
	sb.WriteLine(t.formatRainbowHeader("🏆 Lifetime Statistics", termWidth))

	// 2. Submenu Tab Bar
	tabBar := t.Hint.Sprint("[1] Bestiary") + "    " + t.Highlight.Sprint("[2] Player Records (Active)")
	sb.WriteLine(t.formatTextCenter(tabBar, termWidth))
	sb.WriteByte('\n')

	// 3. Section Overview & Page Tracker
	subHeader := fmt.Sprintf("Hero Lifetime Dossier  •  Page %d of %d (Stats %d-%d of %d)",
		page+1, totalPages, startIndex+1, endIndex, len(rows))
	sb.WriteLine(t.formatTextCenter(t.TextBold.Sprint(subHeader), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	// 4. Render Stat Rows
	useTwoLines := termWidth < 74

	maxLabelLen := 0
	for i := startIndex; i < endIndex; i++ {
		if l := renderer.VisibleLen(rows[i].Label); l > maxLabelLen {
			maxLabelLen = l
		}
	}
	targetLabelWidth := max(30, maxLabelLen+3)

	type renderedStatRow struct {
		isTwoLines bool
		line1      string
		line2      string
	}

	rendered := make([]renderedStatRow, 0, endIndex-startIndex)
	maxBlockWidth := 0

	for i := startIndex; i < endIndex; i++ {
		row := rows[i]
		catBadge := t.AltTextBold.Sprintf("[%s]", padRight(row.Category, 11))
		valStr := t.TextBold.Sprint(row.Value)

		singleLineWidth := 13 + 1 + targetLabelWidth + renderer.VisibleLen(row.Value)
		rowTwoLines := useTwoLines || singleLineWidth > termWidth-4

		if !rowTwoLines {
			dotsPart := formatLeaderDots(row.Label, targetLabelWidth, t.Grey)
			line := fmt.Sprintf("%s %s%s", catBadge, dotsPart, valStr)
			w := renderer.VisibleLen(line)
			if w > maxBlockWidth {
				maxBlockWidth = w
			}
			rendered = append(rendered, renderedStatRow{
				isTwoLines: false,
				line1:      line,
			})
		} else {
			line1 := fmt.Sprintf("%s %s:", catBadge, t.TextBold.Sprint(row.Label))
			line2 := "      " + valStr
			w1 := renderer.VisibleLen(line1)
			w2 := renderer.VisibleLen(line2)
			w := max(w1, w2)
			if w > maxBlockWidth {
				maxBlockWidth = w
			}
			rendered = append(rendered, renderedStatRow{
				isTwoLines: true,
				line1:      line1,
				line2:      line2,
			})
		}
	}

	leftPaddingLen := max(2, (termWidth-maxBlockWidth)/2)
	leftIndent := strings.Repeat(" ", leftPaddingLen)

	for _, r := range rendered {
		if !r.isTwoLines {
			sb.WriteLine(leftIndent + r.line1)
		} else {
			sb.WriteLine(leftIndent + r.line1)
			if renderer.VisibleLen(r.line2) > termWidth-leftPaddingLen-2 && termWidth > 20 {
				wrapped := t.WrapStatusMessage(strings.TrimSpace(r.line2), termWidth-leftPaddingLen-2)
				lines := strings.Split(wrapped, "\n")
				for _, wl := range lines {
					sb.WriteLine(leftIndent + "      " + wl)
				}
			} else {
				sb.WriteLine(leftIndent + r.line2)
			}
		}
	}

	// 5. Controls Footer
	sb.WriteLine(t.formatDelim(termWidth))
	keys := []string{"1/2"}
	labels := []string{"Tabs"}
	if totalPages > 1 {
		keys = append(keys, "N/P")
		labels = append(labels, "Page")
	}
	keys = append(keys, "L", "U", "Z", "C", "H")
	labels = append(labels, "Logs", "Upgrades", "Zones", "Themes", "Help")
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(keys, labels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else {
		sb.WriteByte('\n')
	}
	sb.WriteString(t.inputFormatter(">>"))

	return sb.String(), totalPages
}
