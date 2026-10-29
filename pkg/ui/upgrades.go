// upgrades.go formats the permanent stat upgrades menu, displaying tiered costs,
// current levels, stat progression deltas, and purchase statuses.

package ui

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/fatih/color"

	"sneeder/pkg/player"
	"sneeder/pkg/renderer"
	"sneeder/pkg/sorcery"
)

func formatDurationSeconds(d time.Duration) string {
	sec := d.Seconds()
	if sec == math.Trunc(sec) {
		return fmt.Sprintf("%.0fs", sec)
	}
	return fmt.Sprintf("%.1fs", sec)
}

type UpgradeDisplayItem struct {
	Key         string
	Name        string
	Level       int
	MaxLevel    int
	CurrentStat string
	Cost        player.UpgradeCost
}

// FormatCost formats an UpgradeCost struct into a themed visual string
func (t *Theme) FormatCost(cost player.UpgradeCost, currentLvl int, maxLvl int) string {
	if currentLvl >= maxLvl {
		return t.Success.Sprint("★ MAX")
	}

	var parts []string
	if cost.Iron > 0 {
		parts = append(parts, t.IronBold.Sprintf("%s%d Iron", padIcon("⛏️"), cost.Iron))
	}
	if cost.Silver > 0 {
		parts = append(parts, t.SilverBold.Sprintf("%s%d Silver", padIcon("🪙"), cost.Silver))
	}
	if cost.Gold > 0 {
		parts = append(parts, t.GoldBold.Sprintf("%s%d Gold", padIcon("👑"), cost.Gold))
	}
	if cost.Ticket > 0 {
		parts = append(parts, t.TicketBold.Sprintf("%s%d Ticket", padIcon("🎟️"), cost.Ticket))
	}

	if len(parts) == 0 {
		return t.Hint.Sprint("Free")
	}
	return strings.Join(parts, "  ")
}

func formatCompactNumber(n int64) string {
	if n >= 1_000_000 {
		f := float64(n) / 1_000_000.0
		if f == math.Floor(f) {
			return fmt.Sprintf("%.0fM", f)
		}
		return fmt.Sprintf("%.1fM", f)
	}
	if n >= 10_000 {
		f := float64(n) / 1000.0
		if f == math.Floor(f) {
			return fmt.Sprintf("%.0fk", f)
		}
		return fmt.Sprintf("%.1fk", f)
	}
	return fmt.Sprintf("%d", n)
}

// FormatCostCompact formats an UpgradeCost into an icon-dense compact string without full currency names.
func (t *Theme) FormatCostCompact(cost player.UpgradeCost, currentLvl int, maxLvl int) string {
	if currentLvl >= maxLvl {
		return t.Success.Sprint("★ MAX")
	}

	var parts []string
	if cost.Iron > 0 {
		parts = append(parts, t.IronBold.Sprintf("%s%s", padIcon("⛏️"), formatCompactNumber(cost.Iron)))
	}
	if cost.Silver > 0 {
		parts = append(parts, t.SilverBold.Sprintf("%s%s", padIcon("🪙"), formatCompactNumber(cost.Silver)))
	}
	if cost.Gold > 0 {
		parts = append(parts, t.GoldBold.Sprintf("%s%s", padIcon("👑"), formatCompactNumber(cost.Gold)))
	}
	if cost.Ticket > 0 {
		parts = append(parts, t.TicketBold.Sprintf("%s%s", padIcon("🎟️"), formatCompactNumber(cost.Ticket)))
	}

	if len(parts) == 0 {
		return t.Hint.Sprint("Free")
	}
	return strings.Join(parts, "  ")
}

// UpgradeCostLayout stores column layout widths and display mode for aligned rendering.
type UpgradeCostLayout struct {
	UseCompact     bool
	UseCompactNums bool
	MaxIronLen     int
	MaxSilverLen   int
	MaxGoldLen     int
	MaxTicketLen   int
	HasIron        bool
	HasSilver      bool
	HasGold        bool
	HasTicket      bool
	MaxCostLen     int
}

func formatCostNum(n int64, compactNums bool) string {
	if compactNums {
		return renderer.FormatCompactNumber(n)
	}
	return fmt.Sprintf("%d", n)
}

// ComputeCostLayout calculates maximum currency column widths across a set of upgrade items
// and determines if compact (emoji + number only or compact numbers) display mode is needed based strictly on available width.
func (t *Theme) ComputeCostLayout(items []UpgradeDisplayItem, innerWidth int, optMaxStatLen ...int) UpgradeCostLayout {
	var layout UpgradeCostLayout
	var maxIron, maxSilver, maxGold, maxTicket int64

	for _, it := range items {
		if it.Level >= it.MaxLevel {
			continue
		}
		if it.Cost.Iron > 0 {
			layout.HasIron = true
			if it.Cost.Iron > maxIron {
				maxIron = it.Cost.Iron
			}
		}
		if it.Cost.Silver > 0 {
			layout.HasSilver = true
			if it.Cost.Silver > maxSilver {
				maxSilver = it.Cost.Silver
			}
		}
		if it.Cost.Gold > 0 {
			layout.HasGold = true
			if it.Cost.Gold > maxGold {
				maxGold = it.Cost.Gold
			}
		}
		if it.Cost.Ticket > 0 {
			layout.HasTicket = true
			if it.Cost.Ticket > maxTicket {
				maxTicket = it.Cost.Ticket
			}
		}
	}

	maxStatLen := 10
	if len(optMaxStatLen) > 0 {
		maxStatLen = optMaxStatLen[0]
	}

	// Row prefix lengths:
	// leftFullLen: cursor (2) + key (3) + space (1) + name (13) + space (1) + lvl (9) + space (1) + stat (maxStatLen) + space (1) + pipe (1) + space (1)
	leftFullLen := 33 + maxStatLen
	// leftCompactLen: without stat badge
	leftCompactLen := 32
	buyLen := 11 // [ Buy → ] (9) + 2 spaces padding

	calcMaxLen := func(useCompact, useCompactNums bool) (UpgradeCostLayout, int) {
		l := layout
		l.UseCompact = useCompact
		l.UseCompactNums = useCompactNums
		if maxIron > 0 {
			l.MaxIronLen = len(formatCostNum(maxIron, useCompactNums))
		} else {
			l.MaxIronLen = 1
		}
		if maxSilver > 0 {
			l.MaxSilverLen = len(formatCostNum(maxSilver, useCompactNums))
		} else {
			l.MaxSilverLen = 1
		}
		if maxGold > 0 {
			l.MaxGoldLen = len(formatCostNum(maxGold, useCompactNums))
		} else {
			l.MaxGoldLen = 1
		}
		if maxTicket > 0 {
			l.MaxTicketLen = len(formatCostNum(maxTicket, useCompactNums))
		} else {
			l.MaxTicketLen = 1
		}

		maxCost := 0
		for _, it := range items {
			if it.Level >= it.MaxLevel {
				continue
			}
			badge := t.FormatCostAligned(it.Cost, it.Level, it.MaxLevel, l)
			if visLen := renderer.VisibleLen(badge); visLen > maxCost {
				maxCost = visLen
			}
		}
		l.MaxCostLen = maxCost
		return l, maxCost
	}

	// Mode 1: Full words + full numbers
	l1, c1 := calcMaxLen(false, false)
	// Mode 2: Full words + compact numbers (e.g. 10k Iron)
	l2, c2 := calcMaxLen(false, true)
	// Mode 3: Compact words (emoji only) + full numbers
	l3, c3 := calcMaxLen(true, false)
	// Mode 4: Compact words + compact numbers
	l4, _ := calcMaxLen(true, true)

	if innerWidth >= leftFullLen+buyLen+c1 {
		return l1
	} else if innerWidth >= leftCompactLen+buyLen+c1 {
		return l1
	} else if innerWidth >= leftFullLen+buyLen+c2 {
		return l2
	} else if innerWidth >= leftCompactLen+buyLen+c2 {
		return l2
	} else if innerWidth >= leftCompactLen+buyLen+c3 {
		return l3
	} else {
		return l4
	}
}

// FormatCostAligned formats an UpgradeCost into an aligned visual string with right-aligned numbers
// and emoji+number only display when compact mode is active.
func (t *Theme) FormatCostAligned(cost player.UpgradeCost, currentLvl, maxLvl int, layout UpgradeCostLayout) string {
	if currentLvl >= maxLvl {
		return t.Success.Sprint("★ MAX")
	}

	var parts []string
	if cost.Iron > 0 {
		numStr := fmt.Sprintf("%*s", layout.MaxIronLen, formatCostNum(cost.Iron, layout.UseCompactNums))
		if layout.UseCompact {
			parts = append(parts, t.IronBold.Sprintf("%s%s", padIcon("⛏️"), numStr))
		} else {
			parts = append(parts, t.IronBold.Sprintf("%s%s Iron", padIcon("⛏️"), numStr))
		}
	} else if layout.HasIron && (cost.Silver > 0 || cost.Gold > 0 || cost.Ticket > 0) {
		blankLen := renderer.VisibleLen(padIcon("⛏️")) + layout.MaxIronLen
		if !layout.UseCompact {
			blankLen += len(" Iron")
		}
		parts = append(parts, getSpaces(blankLen))
	}

	if cost.Silver > 0 {
		numStr := fmt.Sprintf("%*s", layout.MaxSilverLen, formatCostNum(cost.Silver, layout.UseCompactNums))
		if layout.UseCompact {
			parts = append(parts, t.SilverBold.Sprintf("%s%s", padIcon("🪙"), numStr))
		} else {
			parts = append(parts, t.SilverBold.Sprintf("%s%s Silver", padIcon("🪙"), numStr))
		}
	} else if layout.HasSilver && (cost.Gold > 0 || cost.Ticket > 0) {
		blankLen := renderer.VisibleLen(padIcon("🪙")) + layout.MaxSilverLen
		if !layout.UseCompact {
			blankLen += len(" Silver")
		}
		parts = append(parts, getSpaces(blankLen))
	}

	if cost.Gold > 0 {
		numStr := fmt.Sprintf("%*s", layout.MaxGoldLen, formatCostNum(cost.Gold, layout.UseCompactNums))
		if layout.UseCompact {
			parts = append(parts, t.GoldBold.Sprintf("%s%s", padIcon("👑"), numStr))
		} else {
			parts = append(parts, t.GoldBold.Sprintf("%s%s Gold", padIcon("👑"), numStr))
		}
	} else if layout.HasGold && cost.Ticket > 0 {
		blankLen := renderer.VisibleLen(padIcon("👑")) + layout.MaxGoldLen
		if !layout.UseCompact {
			blankLen += len(" Gold")
		}
		parts = append(parts, getSpaces(blankLen))
	}

	if cost.Ticket > 0 {
		numStr := fmt.Sprintf("%*s", layout.MaxTicketLen, formatCostNum(cost.Ticket, layout.UseCompactNums))
		if layout.UseCompact {
			parts = append(parts, t.TicketBold.Sprintf("%s%s", padIcon("🎟️"), numStr))
		} else {
			parts = append(parts, t.TicketBold.Sprintf("%s%s Ticket", padIcon("🎟️"), numStr))
		}
	}

	if len(parts) == 0 {
		return t.Hint.Sprint("Free")
	}
	return strings.Join(parts, "  ")
}

// formatTreasuryCard renders the "💰 Available Currencies" box constrained snugly around
// the currency display, with centered text inside the frame.
func (t *Theme) formatTreasuryCard(pSnap player.Snapshot, maxBoxWidth, termWidth int) []string {
	if pSnap.Name == "" {
		return nil
	}

	ironCompact := renderer.FormatCompactNumber(pSnap.Iron)
	silverCompact := renderer.FormatCompactNumber(pSnap.Silver)
	goldCompact := renderer.FormatCompactNumber(pSnap.Gold)
	crystCompact := renderer.FormatCompactNumber(pSnap.NightCrystal)
	ticketCompact := renderer.FormatCompactNumber(pSnap.Ticket)

	var tier1Items, tier2Items, tier3Items, tier4Items []string

	tier1Items = append(tier1Items, t.IronBold.Sprintf("%s%d Iron", padIcon("⛏️"), pSnap.Iron))
	tier2Items = append(tier2Items, t.IronBold.Sprintf("%s%s Iron", padIcon("⛏️"), ironCompact))
	tier3Items = append(tier3Items, t.IronBold.Sprintf("%s%d", padIcon("⛏️"), pSnap.Iron))
	tier4Items = append(tier4Items, t.IronBold.Sprintf("%s%s", padIcon("⛏️"), ironCompact))

	tier1Items = append(tier1Items, t.SilverBold.Sprintf("%s%d Silver", padIcon("🪙"), pSnap.Silver))
	tier2Items = append(tier2Items, t.SilverBold.Sprintf("%s%s Silver", padIcon("🪙"), silverCompact))
	tier3Items = append(tier3Items, t.SilverBold.Sprintf("%s%d", padIcon("🪙"), pSnap.Silver))
	tier4Items = append(tier4Items, t.SilverBold.Sprintf("%s%s", padIcon("🪙"), silverCompact))

	tier1Items = append(tier1Items, t.GoldBold.Sprintf("%s%d Gold", padIcon("👑"), pSnap.Gold))
	tier2Items = append(tier2Items, t.GoldBold.Sprintf("%s%s Gold", padIcon("👑"), goldCompact))
	tier3Items = append(tier3Items, t.GoldBold.Sprintf("%s%d", padIcon("👑"), pSnap.Gold))
	tier4Items = append(tier4Items, t.GoldBold.Sprintf("%s%s", padIcon("👑"), goldCompact))

	if pSnap.HasPrestigeUnlocked() || pSnap.NightCrystal > 0 {
		tier1Items = append(tier1Items, t.PurpleBold.Sprintf("%s%d Crystals", padIcon("🔮"), pSnap.NightCrystal))
		tier2Items = append(tier2Items, t.PurpleBold.Sprintf("%s%s Crystals", padIcon("🔮"), crystCompact))
		tier3Items = append(tier3Items, t.PurpleBold.Sprintf("%s%d", padIcon("🔮"), pSnap.NightCrystal))
		tier4Items = append(tier4Items, t.PurpleBold.Sprintf("%s%s", padIcon("🔮"), crystCompact))
	}

	tier1Items = append(tier1Items, t.TicketBold.Sprintf("%s%d Tickets", padIcon("🎟️"), pSnap.Ticket))
	tier2Items = append(tier2Items, t.TicketBold.Sprintf("%s%s Tickets", padIcon("🎟️"), ticketCompact))
	tier3Items = append(tier3Items, t.TicketBold.Sprintf("%s%d", padIcon("🎟️"), pSnap.Ticket))
	tier4Items = append(tier4Items, t.TicketBold.Sprintf("%s%s", padIcon("🎟️"), ticketCompact))

	lineTier1 := strings.Join(tier1Items, "    •    ")
	lineTier2 := strings.Join(tier2Items, "    •    ")
	lineTier3 := strings.Join(tier3Items, "  ")
	lineTier4 := strings.Join(tier4Items, "  ")

	var currLine string
	if renderer.VisibleLen(lineTier1)+6 <= maxBoxWidth && renderer.VisibleLen(lineTier1)+6 <= termWidth {
		currLine = lineTier1
	} else if renderer.VisibleLen(lineTier2)+6 <= maxBoxWidth && renderer.VisibleLen(lineTier2)+6 <= termWidth {
		currLine = lineTier2
	} else if renderer.VisibleLen(lineTier3)+6 <= maxBoxWidth && renderer.VisibleLen(lineTier3)+6 <= termWidth {
		currLine = lineTier3
	} else {
		currLine = lineTier4
	}

	currLen := renderer.VisibleLen(currLine)
	title := "💰 Available Currencies"
	titleLen := renderer.VisibleLen(title)

	// Constrain box width snugly around the resources + title with breathing room
	treasuryBoxWidth := max(currLen+6, titleLen+8)
	if treasuryBoxWidth > maxBoxWidth {
		treasuryBoxWidth = maxBoxWidth
	}
	if treasuryBoxWidth > termWidth {
		treasuryBoxWidth = termWidth
	}
	if treasuryBoxWidth < 30 {
		treasuryBoxWidth = min(termWidth, 30)
	}

	treasuryInnerWidth := max(10, treasuryBoxWidth-4)
	centeredLine := t.formatTextCenter(currLine, treasuryInnerWidth)

	return t.FrameBlock(title, []string{centeredLine}, treasuryBoxWidth, 3, t.GoldBold)
}

// formatPrestigeTreasuryCard renders the "🔮 Available Catalysts & Reagents" box
// showing Night Crystals, Elemental Gems (Earth, Fire, Water, Wind), and Lucky Tickets.
func (t *Theme) formatPrestigeTreasuryCard(pSnap player.Snapshot, maxBoxWidth, termWidth int) []string {
	if pSnap.Name == "" {
		return nil
	}

	crystCompact := renderer.FormatCompactNumber(pSnap.NightCrystal)
	earthCompact := renderer.FormatCompactNumber(pSnap.Gems.Earth)
	fireCompact := renderer.FormatCompactNumber(pSnap.Gems.Fire)
	waterCompact := renderer.FormatCompactNumber(pSnap.Gems.Water)
	windCompact := renderer.FormatCompactNumber(pSnap.Gems.Wind)
	ticketCompact := renderer.FormatCompactNumber(pSnap.Ticket)

	var tier1Items, tier2Items, tier3Items, tier4Items []string

	tier1Items = append(tier1Items, t.PurpleBold.Sprintf("%s%d Crystals", padIcon("🔮"), pSnap.NightCrystal))
	tier2Items = append(tier2Items, t.PurpleBold.Sprintf("%s%s Crystals", padIcon("🔮"), crystCompact))
	tier3Items = append(tier3Items, t.PurpleBold.Sprintf("%s%d", padIcon("🔮"), pSnap.NightCrystal))
	tier4Items = append(tier4Items, t.PurpleBold.Sprintf("%s%s", padIcon("🔮"), crystCompact))

	tier1Items = append(tier1Items, t.GreenBold.Sprintf("%s%d Earth", padIcon("🌱"), pSnap.Gems.Earth))
	tier2Items = append(tier2Items, t.GreenBold.Sprintf("%s%s Earth", padIcon("🌱"), earthCompact))
	tier3Items = append(tier3Items, t.GreenBold.Sprintf("%s%d", padIcon("🌱"), pSnap.Gems.Earth))
	tier4Items = append(tier4Items, t.GreenBold.Sprintf("%s%s", padIcon("🌱"), earthCompact))

	tier1Items = append(tier1Items, t.RedBold.Sprintf("%s%d Fire", padIcon("🔥"), pSnap.Gems.Fire))
	tier2Items = append(tier2Items, t.RedBold.Sprintf("%s%s Fire", padIcon("🔥"), fireCompact))
	tier3Items = append(tier3Items, t.RedBold.Sprintf("%s%d", padIcon("🔥"), pSnap.Gems.Fire))
	tier4Items = append(tier4Items, t.RedBold.Sprintf("%s%s", padIcon("🔥"), fireCompact))

	tier1Items = append(tier1Items, t.LightBlueBold.Sprintf("%s%d Water", padIcon("💧"), pSnap.Gems.Water))
	tier2Items = append(tier2Items, t.LightBlueBold.Sprintf("%s%s Water", padIcon("💧"), waterCompact))
	tier3Items = append(tier3Items, t.LightBlueBold.Sprintf("%s%d", padIcon("💧"), pSnap.Gems.Water))
	tier4Items = append(tier4Items, t.LightBlueBold.Sprintf("%s%s", padIcon("💧"), waterCompact))

	tier1Items = append(tier1Items, t.YellowBold.Sprintf("%s%d Wind", padIcon("💨"), pSnap.Gems.Wind))
	tier2Items = append(tier2Items, t.YellowBold.Sprintf("%s%s Wind", padIcon("💨"), windCompact))
	tier3Items = append(tier3Items, t.YellowBold.Sprintf("%s%d", padIcon("💨"), pSnap.Gems.Wind))
	tier4Items = append(tier4Items, t.YellowBold.Sprintf("%s%s", padIcon("💨"), windCompact))

	tier1Items = append(tier1Items, t.TicketBold.Sprintf("%s%d Tickets", padIcon("🎟️"), pSnap.Ticket))
	tier2Items = append(tier2Items, t.TicketBold.Sprintf("%s%s Tickets", padIcon("🎟️"), ticketCompact))
	tier3Items = append(tier3Items, t.TicketBold.Sprintf("%s%d", padIcon("🎟️"), pSnap.Ticket))
	tier4Items = append(tier4Items, t.TicketBold.Sprintf("%s%s", padIcon("🎟️"), ticketCompact))

	lineTier1 := strings.Join(tier1Items, "    •    ")
	lineTier2 := strings.Join(tier2Items, "    •    ")
	lineTier3 := strings.Join(tier3Items, "  ")
	lineTier4 := strings.Join(tier4Items, "  ")

	var currLine string
	if renderer.VisibleLen(lineTier1)+8 <= maxBoxWidth && renderer.VisibleLen(lineTier1)+8 <= termWidth {
		currLine = lineTier1
	} else if renderer.VisibleLen(lineTier2)+8 <= maxBoxWidth && renderer.VisibleLen(lineTier2)+8 <= termWidth {
		currLine = lineTier2
	} else if renderer.VisibleLen(lineTier3)+8 <= maxBoxWidth && renderer.VisibleLen(lineTier3)+8 <= termWidth {
		currLine = lineTier3
	} else {
		currLine = lineTier4
	}

	title := "🔮 Available Catalysts & Reagents"
	titleLen := renderer.VisibleLen(title)

	treasuryBoxWidth := max(renderer.VisibleLen(currLine)+6, titleLen+8)
	if treasuryBoxWidth > maxBoxWidth {
		treasuryBoxWidth = maxBoxWidth
	}
	if treasuryBoxWidth > termWidth {
		treasuryBoxWidth = termWidth
	}
	if treasuryBoxWidth < 30 {
		treasuryBoxWidth = min(termWidth, 30)
	}

	treasuryInnerWidth := max(10, treasuryBoxWidth-4)
	centeredLine := t.formatTextCenter(currLine, treasuryInnerWidth)

	return t.FrameBlock(title, []string{centeredLine}, treasuryBoxWidth, 3, t.PurpleBold)
}

// formatUpgradesTabBar renders the navigation bar for Upgrades, Sorcery, Smelter, and optional Prestige.
func (t *Theme) formatUpgradesTabBar(activeTab int, termWidth int, hasPrestige ...bool) string {
	var parts []string
	type tabEntry struct {
		num       int
		fullTitle string
		shortName string
	}
	tabs := []tabEntry{
		{1, "Permanent Upgrades", "Upgrades"},
		{2, "Sorcery Spellbook", "Sorcery"},
		{3, "Smelter Exchange", "Smelter"},
	}
	withPrestige := len(hasPrestige) > 0 && hasPrestige[0]
	if withPrestige {
		tabs = append(tabs, tabEntry{4, "Abyssal Prestige", "Prestige"})
	}

	minFullWidth := 80
	if withPrestige {
		minFullWidth = 108
	}

	useShort := termWidth < minFullWidth
	sep := "  "
	if termWidth >= 96 {
		sep = "    "
	}

	for _, tab := range tabs {
		isActive := (tab.num - 1) == activeTab
		title := tab.fullTitle
		if useShort {
			title = tab.shortName
		}
		var label string
		if isActive {
			label = fmt.Sprintf("[%d] %s (Active)", tab.num, title)
			parts = append(parts, t.GoldBold.Sprint(label))
		} else {
			label = fmt.Sprintf("[%d] %s", tab.num, title)
			parts = append(parts, t.Hint.Sprint(label))
		}
	}

	if termWidth < 68 && len(tabs) >= 4 {
		line1 := strings.Join(parts[:2], "  ")
		line2 := strings.Join(parts[2:], "  ")
		return t.formatTextCenter(line1, termWidth) + "\n" + t.formatTextCenter(line2, termWidth)
	}

	return t.formatTextCenter(strings.Join(parts, sep), termWidth)
}

var (
	upgradeMenuKeys   = []string{"Tab", "↑/↓", "→ / 1-9", "R", "Esc", "qa"}
	upgradeMenuLabels = []string{"Tabs", "Select", "Buy Upgrade", "Roll Ticket", "Back to Logs", "Quit"}
	sorceryMenuKeys   = []string{"Tab", "↑/↓", "Enter / →", "U", "Esc", "qa"}
	sorceryMenuLabels = []string{"Tabs", "Select", "Equip / Unlock", "Upgrade Spell", "Back to Logs", "Quit"}
	smelterMenuKeys   = []string{"Tab", "↑/↓", "Enter / 1-8", "Esc", "qa"}
	smelterMenuLabels = []string{"Tabs", "Select", "Smelt Ore", "Back to Logs", "Quit"}
	prestigeMenuKeys   = []string{"Tab", "↑/↓", "1-7 / Enter", "U", "R / A", "Esc", "qa"}
	prestigeMenuLabels = []string{"Tabs", "Select", "Buy Prestige", "Transcend Spell", "Roll Tickets", "Back to Logs", "Quit"}
)

// renderUpgradeRow formats an individual permanent upgrade line with cursor, level, stat, cost, and buy button.
func (t *Theme) renderUpgradeRow(it UpgradeDisplayItem, i, selectedIdx int, pSnap player.Snapshot, innerWidth, maxStatLen int, optLayout ...UpgradeCostLayout) string {
	var layout UpgradeCostLayout
	if len(optLayout) > 0 {
		layout = optLayout[0]
	} else {
		layout = t.ComputeCostLayout([]UpgradeDisplayItem{it}, innerWidth)
	}

	cursor := "  "
	if i == selectedIdx {
		cursor = t.GoldBold.Sprint("► ")
	}

	keyBadge := t.OpenBracket + t.ID.Sprint(it.Key) + t.CloseBracket
	nameBadge := padRight(it.Name, 13)
	lvlBadge := t.Hint.Sprintf("Lvl %2d/%d", it.Level, it.MaxLevel)
	statBadge := t.TextBold.Sprint(padRight(it.CurrentStat, maxStatLen))

	canBuy := pSnap.Iron >= it.Cost.Iron &&
		pSnap.Silver >= it.Cost.Silver &&
		pSnap.Gold >= it.Cost.Gold &&
		pSnap.Ticket >= it.Cost.Ticket

	var buyBadge string
	if it.Level >= it.MaxLevel {
		buyBadge = t.Hint.Sprint("[ Maxed ]")
	} else if canBuy {
		if i == selectedIdx {
			buyBadge = t.Highlight.Sprint("[ Buy → ]")
		} else {
			buyBadge = t.GreenBold.Sprint("[ Buy → ]")
		}
	} else {
		buyBadge = t.Hint.Sprint("[ Buy → ]")
	}

	costBadge := t.FormatCostAligned(it.Cost, it.Level, it.MaxLevel, layout)

	leftFull := fmt.Sprintf("%s%s %s %s %s %s ", cursor, keyBadge, t.TextBold.Sprint(nameBadge), lvlBadge, statBadge, t.Pipe)
	leftCompact := fmt.Sprintf("%s%s %s %s %s ", cursor, keyBadge, t.TextBold.Sprint(nameBadge), lvlBadge, t.Pipe)

	buyLen := renderer.VisibleLen(buyBadge)
	effectiveCostLen := layout.MaxCostLen
	if l := renderer.VisibleLen(costBadge); l > effectiveCostLen {
		effectiveCostLen = l
	}

	var leftSide string

	// Select layout tier based on available space to guarantee buy button is never clipped.
	// Using effectiveCostLen ensures uniform left-side padding and alignment across all rows in the group.
	if innerWidth >= 54 && renderer.VisibleLen(leftFull)+2+buyLen+effectiveCostLen <= innerWidth {
		leftSide = leftFull
	} else if renderer.VisibleLen(leftCompact)+2+buyLen+effectiveCostLen <= innerWidth {
		leftSide = leftCompact
	} else if renderer.VisibleLen(leftCompact)+effectiveCostLen <= innerWidth {
		leftSide = leftCompact
		buyBadge = ""
	} else {
		leftSide = leftCompact
	}

	leftPlusCost := leftSide + costBadge
	used := renderer.VisibleLen(leftPlusCost)
	curBuyLen := renderer.VisibleLen(buyBadge)

	if buyBadge != "" && used+2+curBuyLen <= innerWidth {
		spaces := getSpaces(innerWidth - used - curBuyLen)
		return leftPlusCost + spaces + buyBadge
	} else if buyBadge != "" && used+1+curBuyLen <= innerWidth {
		spaces := getSpaces(innerWidth - used - curBuyLen)
		return leftPlusCost + spaces + buyBadge
	} else if buyBadge != "" && used+curBuyLen <= innerWidth {
		return leftPlusCost + buyBadge
	} else if used <= innerWidth {
		return leftPlusCost
	}
	return renderer.TruncateVisible(leftPlusCost, innerWidth)
}

// FormatUpgradesMenu returns a formatted string block of the upgrades menu using
// the modern framed box styling matching the log viewer and interactive arrow navigation.
func (t *Theme) FormatUpgradesMenu(version string, termWidth int, statusMsg string, pSnap player.Snapshot, optArgs ...int) string {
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

	// Header
	sb.WriteLine(t.FormatSubmenuTopBar(version, termWidth, pSnap, termHeight))
	sb.WriteByte('\n')

	// Tab Bar
	sb.WriteLine(t.formatUpgradesTabBar(0, termWidth, pSnap.HasPrestigeUnlocked()))
	sb.WriteByte('\n')

	useSideBySide := termWidth >= 108
	boxWidth := min(termWidth, 88)
	if useSideBySide {
		boxWidth = min(termWidth-4, 140+max(0, termWidth-140)/2)
	} else if termWidth >= 80 {
		boxWidth = min(termWidth-4, 88)
	}
	if boxWidth < 40 {
		boxWidth = termWidth
	}
	innerWidth := boxWidth - 4

	// Treasury Card
	if pSnap.Name != "" {
		treasuryCard := t.formatTreasuryCard(pSnap, boxWidth, termWidth)
		for _, l := range treasuryCard {
			sb.WriteLine(t.formatTextCenter(l, termWidth))
		}
		if len(treasuryCard) > 0 {
			sb.WriteByte('\n')
		}
	}

	items := []UpgradeDisplayItem{
		{
			Key:         "1",
			Name:        "Max Health",
			Level:       pSnap.Upgrades.MaxHP,
			MaxLevel:    player.MaxUpgradeLevel,
			CurrentStat: fmt.Sprintf("%d HP", pSnap.MaxHP),
			Cost:        player.CalculateUpgradeCost(pSnap.Upgrades.MaxHP),
		},
		{
			Key:         "2",
			Name:        "Hit Damage",
			Level:       pSnap.Upgrades.Hit,
			MaxLevel:    player.MaxUpgradeLevel,
			CurrentStat: fmt.Sprintf("%d Atk", pSnap.Hit),
			Cost:        player.CalculateUpgradeCost(pSnap.Upgrades.Hit),
		},
		{
			Key:         "3",
			Name:        "Hit Chance",
			Level:       pSnap.Upgrades.HitChance,
			MaxLevel:    player.MaxUpgradeLevel,
			CurrentStat: fmt.Sprintf("%.1f%%", pSnap.Chance*100),
			Cost:        player.CalculateUpgradeCost(pSnap.Upgrades.HitChance),
		},
		{
			Key:         "4",
			Name:        "Attack Speed",
			Level:       pSnap.Upgrades.Speed,
			MaxLevel:    player.MaxUpgradeLevel,
			CurrentStat: fmt.Sprintf("%v", pSnap.Interval),
			Cost:        player.CalculateUpgradeCost(pSnap.Upgrades.Speed),
		},
		{
			Key:         "5",
			Name:        "Crit Chance",
			Level:       pSnap.Upgrades.CritChance,
			MaxLevel:    player.MaxUpgradeLevel,
			CurrentStat: fmt.Sprintf("%.1f%%", pSnap.CritChance*100),
			Cost:        player.CalculateUpgradeCost(pSnap.Upgrades.CritChance),
		},
		{
			Key:         "6",
			Name:        "Crit Damage",
			Level:       pSnap.Upgrades.CritDamage,
			MaxLevel:    player.MaxUpgradeLevel,
			CurrentStat: fmt.Sprintf("+%.0f%%", pSnap.CritDamage*100),
			Cost:        player.CalculateUpgradeCost(pSnap.Upgrades.CritDamage),
		},
		{
			Key:         "7",
			Name:        "Auto-Healer",
			Level:       pSnap.Upgrades.AutoHealer,
			MaxLevel:    player.MaxUpgradeLevel,
			CurrentStat: fmt.Sprintf("%s / %.1f%%", formatDurationSeconds(pSnap.ReviveDelay), pSnap.RegenRate*100),
			Cost:        player.CalculateUpgradeCost(pSnap.Upgrades.AutoHealer),
		},
		{
			Key:         "8",
			Name:        "Lifesteal",
			Level:       pSnap.Upgrades.Lifesteal,
			MaxLevel:    player.MaxUpgradeLevel,
			CurrentStat: fmt.Sprintf("%.1f%%", pSnap.Lifesteal*100),
			Cost:        player.CalculateUpgradeCost(pSnap.Upgrades.Lifesteal),
		},
		{
			Key:         "9",
			Name:        "Double Hit",
			Level:       pSnap.Upgrades.DoubleHit,
			MaxLevel:    player.MaxUpgradeLevel,
			CurrentStat: fmt.Sprintf("%.1f%%", pSnap.DoubleHit*100),
			Cost:        player.CalculateUpgradeCost(pSnap.Upgrades.DoubleHit),
		},
	}

	// Dynamically compute the maximum stat column width
	maxStatLen := 10
	for _, it := range items {
		if l := renderer.VisibleLen(it.CurrentStat); l > maxStatLen {
			maxStatLen = l
		}
	}

	if useSideBySide {
		colWidthA := (boxWidth - 2) / 2
		colWidthB := boxWidth - 2 - colWidthA
		targetInner := min(colWidthA-4, colWidthB-4)
		layout := t.ComputeCostLayout(items, targetInner, maxStatLen)

		half := 5 // Items 1-5 on Left, 6-9 on Right
		var rowsA, rowsB []string
		for i := 0; i < half; i++ {
			rowsA = append(rowsA, t.renderUpgradeRow(items[i], i, selectedIdx, pSnap, colWidthA-4, maxStatLen, layout))
		}
		for i := half; i < len(items); i++ {
			rowsB = append(rowsB, t.renderUpgradeRow(items[i], i, selectedIdx, pSnap, colWidthB-4, maxStatLen, layout))
		}

		cardHeight := max(len(rowsA), len(rowsB)) + 2
		cardA := t.FrameBlock("🔨 Core Attributes [1-5]", rowsA, colWidthA, cardHeight, t.GoldBold)
		cardB := t.FrameBlock("⚡ Combat Masteries [6-9]", rowsB, colWidthB, cardHeight, t.GoldBold)

		for _, l := range t.renderSideBySideCards(cardA, cardB, colWidthA, colWidthB, termWidth) {
			sb.WriteLine(l)
		}
	} else {
		layout := t.ComputeCostLayout(items, innerWidth, maxStatLen)
		var upgradeRows []string
		for i, it := range items {
			upgradeRows = append(upgradeRows, t.renderUpgradeRow(it, i, selectedIdx, pSnap, innerWidth, maxStatLen, layout))
		}

		upgradeCard := t.FrameBlock("🔨 Permanent Upgrades", upgradeRows, boxWidth, len(upgradeRows)+2, t.GoldBold)
		for _, l := range upgradeCard {
			sb.WriteLine(t.formatTextCenter(l, termWidth))
		}
	}

	// Ticket Redemption Box
	redeemedCount := pSnap.Meta.TicketsRedeemed
	progressInCycle := int(redeemedCount % 5)

	var bonusDesc string
	if progressInCycle == 4 {
		bonusDesc = t.GoldBold.Sprint("★ 3+ BONUS NEXT! (4/5)")
	} else {
		bonusDesc = t.Hint.Sprintf("3+ Bonus: %d/5", progressInCycle)
	}

	ticketKeyBadge := t.OpenBracket + t.ID.Sprint("R") + t.CloseBracket
	ticketCostBadge := t.TicketBold.Sprintf("1 %s(%d)", padIcon("🎟️"), pSnap.Ticket)

	ticketLine1 := fmt.Sprintf("%s %s %s %s %s %s",
		ticketKeyBadge,
		t.TextBold.Sprint("Roll Ticket"),
		t.Pipe,
		ticketCostBadge,
		t.Pipe,
		bonusDesc,
	)
	ticketLine2 := t.AltText.Sprint("1-5 Upgrades (5 is rare)")

	ticketTitle := fmt.Sprintf("%sLucky Ticket Redemption", padIcon("🎟️"))
	titleLen := renderer.VisibleLen(ticketTitle)
	line1Len := renderer.VisibleLen(ticketLine1)
	line2Len := renderer.VisibleLen(ticketLine2)
	maxContentLen := max(line1Len, line2Len)

	// Constrain box width snugly around the ticket lines + title with breathing room
	ticketBoxWidth := max(maxContentLen+8, titleLen+8)
	if ticketBoxWidth > boxWidth {
		ticketBoxWidth = boxWidth
	}
	if ticketBoxWidth > termWidth {
		ticketBoxWidth = termWidth
	}
	if ticketBoxWidth < 40 && termWidth >= 40 {
		ticketBoxWidth = 40
	}

	ticketInnerWidth := max(10, ticketBoxWidth-4)
	centeredTicketLine1 := t.formatTextCenter(ticketLine1, ticketInnerWidth)
	centeredTicketLine2 := t.formatTextCenter(ticketLine2, ticketInnerWidth)

	ticketCard := t.FrameBlock(ticketTitle, []string{centeredTicketLine1, centeredTicketLine2}, ticketBoxWidth, 4, t.GoldBold)
	for _, l := range ticketCard {
		sb.WriteLine(t.formatTextCenter(l, termWidth))
	}

	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(upgradeMenuKeys, upgradeMenuLabels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Enter 1-9 to buy upgrade, [R] to roll ticket, [↑/↓] select, [→] buy, [Tab] switch tabs, or [Esc] Back to Logs"), termWidth))
	}
	sb.WriteByte('\n')

	return strings.TrimRight(sb.String(), "\r\n")
}

// FormatSorceryMenu returns a formatted string block of the Sorcery spellbook menu,
// displaying elemental gem pouch, active focus, spell progression, and upgrade costs.
func (t *Theme) FormatSorceryMenu(version string, termWidth int, statusMsg string, pSnap player.Snapshot, allSpells []*sorcery.Spell, selectedIdx int, termHeight int) string {
	var sb LineBuilder
	sb.Grow(4096)

	// Header
	sb.WriteLine(t.FormatSubmenuTopBar(version, termWidth, pSnap, termHeight))
	sb.WriteByte('\n')

	// Tab Bar
	sb.WriteLine(t.formatUpgradesTabBar(1, termWidth, pSnap.HasPrestigeUnlocked()))
	sb.WriteByte('\n')

	boxWidth := min(termWidth-4, 120+max(0, termWidth-120)/2)
	if termWidth < 88 {
		boxWidth = min(termWidth, 88)
	}
	if boxWidth < 40 {
		boxWidth = termWidth
	}
	innerWidth := boxWidth - 4

	// 1. Gem Pouch & Active Focus Card
	var gemLine, focusLine string
	gems := pSnap.Gems
	earthCompact := renderer.FormatCompactNumber(gems.Earth)
	fireCompact := renderer.FormatCompactNumber(gems.Fire)
	waterCompact := renderer.FormatCompactNumber(gems.Water)
	windCompact := renderer.FormatCompactNumber(gems.Wind)

	gemFull := fmt.Sprintf("%s    •    %s    •    %s    •    %s",
		t.GreenBold.Sprintf("🪨 %d Earth", gems.Earth),
		t.RedBold.Sprintf("🔥 %d Fire", gems.Fire),
		t.LightBlueBold.Sprintf("💧 %d Water", gems.Water),
		t.YellowBold.Sprintf("%s%d Wind", padIcon("🌪️"), gems.Wind),
	)
	gemFullCompactNums := fmt.Sprintf("%s    •    %s    •    %s    •    %s",
		t.GreenBold.Sprintf("🪨 %s Earth", earthCompact),
		t.RedBold.Sprintf("🔥 %s Fire", fireCompact),
		t.LightBlueBold.Sprintf("💧 %s Water", waterCompact),
		t.YellowBold.Sprintf("%s%s Wind", padIcon("🌪️"), windCompact),
	)
	gemCompact := fmt.Sprintf("%s  %s  %s  %s",
		t.GreenBold.Sprintf("🪨%d", gems.Earth),
		t.RedBold.Sprintf("🔥%d", gems.Fire),
		t.LightBlueBold.Sprintf("💧%d", gems.Water),
		t.YellowBold.Sprintf("%s%d", padIcon("🌪️"), gems.Wind),
	)
	gemCompactNumsOnly := fmt.Sprintf("%s  %s  %s  %s",
		t.GreenBold.Sprintf("🪨%s", earthCompact),
		t.RedBold.Sprintf("🔥%s", fireCompact),
		t.LightBlueBold.Sprintf("💧%s", waterCompact),
		t.YellowBold.Sprintf("%s%s", padIcon("🌪️"), windCompact),
	)

	if boxWidth >= renderer.VisibleLen(gemFull)+6 && termWidth >= renderer.VisibleLen(gemFull)+6 {
		gemLine = gemFull
	} else if boxWidth >= renderer.VisibleLen(gemFullCompactNums)+6 && termWidth >= renderer.VisibleLen(gemFullCompactNums)+6 {
		gemLine = gemFullCompactNums
	} else if boxWidth >= renderer.VisibleLen(gemCompact)+6 && termWidth >= renderer.VisibleLen(gemCompact)+6 {
		gemLine = gemCompact
	} else {
		gemLine = gemCompactNumsOnly
	}

	availFocusWidth := boxWidth - 4
	if pSnap.EquippedSorcery != "" && pSnap.Sorcery != nil {
		cdSec := pSnap.Sorcery.Interval.Seconds()
		focusLine = fmt.Sprintf("Active Focus: %s%s (%s)",
			padIcon(pSnap.Sorcery.Icon),
			t.GoldBold.Sprintf("%s (Lvl %d/99)", pSnap.Sorcery.Name, pSnap.Sorcery.Level),
			t.TextBold.Sprintf("Cooldown: %.1fs • %s", cdSec, pSnap.Sorcery.EffectDesc),
		)
		if renderer.VisibleLen(focusLine) > availFocusWidth {
			focusLine = fmt.Sprintf("Active Focus: %s%s (%s)",
				padIcon(pSnap.Sorcery.Icon),
				t.GoldBold.Sprintf("%s (Lvl %d/99)", pSnap.Sorcery.Name, pSnap.Sorcery.Level),
				t.TextBold.Sprintf("%.1fs CD", cdSec),
			)
		}
		if renderer.VisibleLen(focusLine) > availFocusWidth {
			focusLine = fmt.Sprintf("Active Focus: %s%s",
				padIcon(pSnap.Sorcery.Icon),
				t.GoldBold.Sprintf("%s (Lvl %d/99)", pSnap.Sorcery.Name, pSnap.Sorcery.Level),
			)
		}
	} else {
		focusFull := t.Hint.Sprint("Active Focus: None (Select an unlocked spell and press [Enter] to equip)")
		focusShort := t.Hint.Sprint("Active Focus: None ([Enter] to equip unlocked spell)")
		if renderer.VisibleLen(focusFull) <= availFocusWidth {
			focusLine = focusFull
		} else {
			focusLine = focusShort
		}
	}

	pouchTitle := "💎 Elemental Gem Pouch & Focus"
	titleLen := renderer.VisibleLen(pouchTitle)
	gemLen := renderer.VisibleLen(gemLine)
	focusLen := renderer.VisibleLen(focusLine)
	maxContentLen := max(gemLen, focusLen)

	// Constrain box width snugly around gem lines + title with breathing room
	pouchBoxWidth := max(maxContentLen+8, titleLen+8)
	if pouchBoxWidth > boxWidth {
		pouchBoxWidth = boxWidth
	}
	if pouchBoxWidth > termWidth {
		pouchBoxWidth = termWidth
	}
	if pouchBoxWidth < 40 && termWidth >= 40 {
		pouchBoxWidth = 40
	}

	pouchInnerWidth := max(10, pouchBoxWidth-4)
	centeredGemLine := t.formatTextCenter(gemLine, pouchInnerWidth)
	centeredFocusLine := t.formatTextCenter(focusLine, pouchInnerWidth)

	pouchCard := t.FrameBlock(pouchTitle, []string{centeredGemLine, centeredFocusLine}, pouchBoxWidth, 4, t.GoldBold)
	for _, l := range pouchCard {
		sb.WriteLine(t.formatTextCenter(l, termWidth))
	}
	sb.WriteByte('\n')

	// 2. Spell Rows
	var spellRows []string
	for i, sp := range allSpells {
		cursor := "  "
		if i == selectedIdx {
			cursor = t.GoldBold.Sprint("► ")
		}

		prog := pSnap.GetSorceryProgress(sp.ID)
		isEquipped := pSnap.EquippedSorcery == sp.ID

		keyBadge := t.OpenBracket + t.ID.Sprint(fmt.Sprintf("%d", i+1)) + t.CloseBracket
		var nameBadge string
		if innerWidth < 68 {
			nameBadge = fmt.Sprintf("%s%s", padIcon(sp.Icon), sp.Name)
		} else {
			nameBadge = padRight(fmt.Sprintf("%s%s", padIcon(sp.Icon), sp.Name), 18)
		}

		var schoolColor *color.Color
		switch sp.School {
		case sorcery.Earth:
			schoolColor = t.GreenBold
		case sorcery.Fire:
			schoolColor = t.RedBold
		case sorcery.Water:
			schoolColor = t.LightBlueBold
		case sorcery.Wind:
			schoolColor = t.YellowBold
		default:
			schoolColor = t.LavenderBold
		}
		var schoolBadge string
		if innerWidth < 68 {
			schoolBadge = schoolColor.Sprint(sp.School.String())
		} else {
			schoolBadge = schoolColor.Sprint(padRight(sp.School.String(), 6))
		}

		var statusBadge string
		var actionBadge string
		var costBadge string

		lvlBadge := t.Hint.Sprintf("Lvl %2d/99", prog.Level)
		if prog.Unlocked {
			lvlBadge = t.Success.Sprintf("Lvl %2d/99", prog.Level)
		}

		if !prog.Unlocked {
			statusBadge = t.Hint.Sprint("[ LOCKED ]")
			if innerWidth < 62 {
				costBadge = schoolColor.Sprintf("%d %s", sp.UnlockCost, sp.School.String())
			} else {
				costBadge = schoolColor.Sprintf("%d %s Gems", sp.UnlockCost, sp.School.String())
			}
			if gems.Get(sp.School) >= sp.UnlockCost {
				actionBadge = t.GreenBold.Sprint("[ Enter: Unlock ]")
			} else {
				actionBadge = t.Hint.Sprint("[ Enter: Unlock ]")
			}
		} else {
			if isEquipped {
				statusBadge = t.Highlight.Sprint("[ EQUIPPED ]")
			} else {
				statusBadge = t.Success.Sprint("[ READY ]")
			}

			if prog.Level >= sorcery.MaxSpellLevel {
				costBadge = t.Success.Sprint("★ MAX")
			} else {
				upCost := sp.UpgradeCost(prog.Level)
				if innerWidth < 62 {
					costBadge = schoolColor.Sprintf("Next: %d", upCost)
				} else {
					costBadge = schoolColor.Sprintf("Next: %d %s", upCost, sp.School.String())
				}
				if gems.Get(sp.School) >= upCost {
					actionBadge = t.GreenBold.Sprint("[ U: Upgrade ]")
				} else {
					actionBadge = t.Hint.Sprint("[ U: Upgrade ]")
				}
			}

			if isEquipped {
				actionBadge += " " + t.AltTextBold.Sprint("[ Enter: Unequip ]")
			} else {
				actionBadge += " " + t.GoldBold.Sprint("[ Enter: Equip ]")
			}
		}

		snapItem := sp.Snapshot(prog)
		effectDesc := snapItem.EffectDesc

		// Line 1: Cursor + Key + Name + School + Level + Status + Cost + Action
		line1Left := fmt.Sprintf("%s%s %s %s %s %s %s ", cursor, keyBadge, t.TextBold.Sprint(nameBadge), schoolBadge, lvlBadge, statusBadge, t.Pipe)
		line1 := line1Left + costBadge
		used1 := renderer.VisibleLen(line1)
		actLen := renderer.VisibleLen(actionBadge)
		if used1+2+actLen <= innerWidth {
			spaces := getSpaces(innerWidth - used1 - actLen)
			line1 = line1 + spaces + actionBadge
		} else if used1 > innerWidth && innerWidth < 65 {
			line1Left = fmt.Sprintf("%s%s %s %s %s %s ", cursor, keyBadge, t.TextBold.Sprint(nameBadge), lvlBadge, statusBadge, t.Pipe)
			line1 = line1Left + costBadge
		}

		// Line 2+: Indented cooldown and effect description with responsive comma/word wrapping
		effectLines := t.formatSpellEffectLines(snapItem.Interval, effectDesc, innerWidth)
		spellRows = append(spellRows, line1)
		spellRows = append(spellRows, effectLines...)
		if i < len(allSpells)-1 {
			spellRows = append(spellRows, "")
		}
	}

	spellCard := t.FrameBlock("📜 Elemental Spellbook", spellRows, boxWidth, len(spellRows)+2, t.LavenderBold)
	for _, l := range spellCard {
		sb.WriteLine(t.formatTextCenter(l, termWidth))
	}

	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(sorceryMenuKeys, sorceryMenuLabels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Press [1-8] or [↑/↓] to select spell, [Enter] Equip/Unlock, [U] Upgrade, [Tab] switch tabs, or [Esc] Back"), termWidth))
	}
	sb.WriteByte('\n')

	return strings.TrimRight(sb.String(), "\r\n")
}

// FormatSmelterMenu returns a formatted string block of the Smelter material exchange menu,
// allowing players to trade up bulk lower-tier ores into higher-tier metals.
func (t *Theme) FormatSmelterMenu(version string, termWidth int, statusMsg string, pSnap player.Snapshot, selectedIdx int, termHeight int) string {
	var sb LineBuilder
	sb.Grow(4096)

	// Header
	sb.WriteLine(t.FormatSubmenuTopBar(version, termWidth, pSnap, termHeight))
	sb.WriteByte('\n')

	// Tab Bar
	sb.WriteLine(t.formatUpgradesTabBar(2, termWidth, pSnap.HasPrestigeUnlocked()))
	sb.WriteByte('\n')

	boxWidth := min(termWidth-4, 120+max(0, termWidth-120)/2)
	if termWidth < 88 {
		boxWidth = min(termWidth, 88)
	}
	if boxWidth < 40 {
		boxWidth = termWidth
	}
	innerWidth := boxWidth - 4

	// Treasury Card
	if pSnap.Name != "" {
		treasuryCard := t.formatTreasuryCard(pSnap, boxWidth, termWidth)
		for _, l := range treasuryCard {
			sb.WriteLine(t.formatTextCenter(l, termWidth))
		}
		if len(treasuryCard) > 0 {
			sb.WriteByte('\n')
		}
	}

	type smeltOption struct {
		keyBadge string
		name     string
		cost     string
		yield    string
		afford   bool
	}

	maxSilverYield := pSnap.Iron / 100
	maxIronForSilver := maxSilverYield * 100
	maxGoldYield := pSnap.Silver / 100
	maxSilverForGold := maxGoldYield * 100

	options := []smeltOption{
		{
			keyBadge: "[1]",
			name:     "Smelt 1 Silver",
			cost:     t.IronBold.Sprint("⛏️ 100 Iron"),
			yield:    t.SilverBold.Sprint("🪙 1 Silver"),
			afford:   pSnap.Iron >= 100,
		},
		{
			keyBadge: "[2]",
			name:     "Smelt 10 Silver",
			cost:     t.IronBold.Sprint("⛏️ 1,000 Iron"),
			yield:    t.SilverBold.Sprint("🪙 10 Silver"),
			afford:   pSnap.Iron >= 1000,
		},
		{
			keyBadge: "[3]",
			name:     "Smelt 100 Silver",
			cost:     t.IronBold.Sprint("⛏️ 10,000 Iron"),
			yield:    t.SilverBold.Sprint("🪙 100 Silver"),
			afford:   pSnap.Iron >= 10000,
		},
		{
			keyBadge: "[4]",
			name:     "Smelt Max Silver",
			cost:     t.IronBold.Sprintf("⛏️ %s Iron", formatCompactNumber(maxIronForSilver)),
			yield:    t.SilverBold.Sprintf("🪙 +%s Silver", formatCompactNumber(maxSilverYield)),
			afford:   maxSilverYield > 0,
		},
		{
			keyBadge: "[5]",
			name:     "Smelt 1 Gold",
			cost:     t.SilverBold.Sprint("🪙 100 Silver"),
			yield:    t.GoldBold.Sprint("👑 1 Gold"),
			afford:   pSnap.Silver >= 100,
		},
		{
			keyBadge: "[6]",
			name:     "Smelt 10 Gold",
			cost:     t.SilverBold.Sprint("🪙 1,000 Silver"),
			yield:    t.GoldBold.Sprint("👑 10 Gold"),
			afford:   pSnap.Silver >= 1000,
		},
		{
			keyBadge: "[7]",
			name:     "Smelt Max Gold",
			cost:     t.SilverBold.Sprintf("🪙 %s Silver", formatCompactNumber(maxSilverForGold)),
			yield:    t.GoldBold.Sprintf("👑 +%s Gold", formatCompactNumber(maxGoldYield)),
			afford:   maxGoldYield > 0,
		},
	}

	totalAbysmCrystals := (pSnap.Iron / 50000) + (pSnap.Silver / 10000) + (pSnap.Gold / 50)
	if pSnap.HasPrestigeUnlocked() {
		options = append(options, smeltOption{
			keyBadge: "[8]",
			name:     "Smelt ALL to 🔮",
			cost:     t.Hint.Sprint("All Iron, Silver, Gold"),
			yield:    t.PurpleBold.Sprintf("🔮 +%d Crystals", totalAbysmCrystals),
			afford:   totalAbysmCrystals > 0,
		})
	}

	var smelterRows []string

	formatRecipeRow := func(idx int, opt smeltOption) string {
		cursor := "  "
		if idx == selectedIdx {
			cursor = t.GoldBold.Sprint("► ")
		}

		keyBadge := t.OpenBracket + t.ID.Sprint(opt.keyBadge[1:len(opt.keyBadge)-1]) + t.CloseBracket
		nameStr := opt.name
		if innerWidth >= 68 {
			nameStr = padRight(opt.name, 18)
		}

		var actionBadge string
		if opt.afford {
			if strings.Contains(opt.name, "Max") {
				actionBadge = t.GreenBold.Sprint("[ Enter: Smelt All ]")
			} else {
				actionBadge = t.GreenBold.Sprint("[ Enter: Smelt ]")
			}
		} else {
			actionBadge = t.Hint.Sprint("[ Insufficient ]")
		}

		left := fmt.Sprintf("%s%s %s  %s  %s  %s",
			cursor,
			keyBadge,
			t.TextBold.Sprint(nameStr),
			opt.cost,
			t.Hint.Sprint("➔"),
			opt.yield,
		)

		used := renderer.VisibleLen(left)
		actLen := renderer.VisibleLen(actionBadge)
		if used+2+actLen <= innerWidth {
			spaces := getSpaces(innerWidth - used - actLen)
			return left + spaces + actionBadge
		}
		return left
	}

	// Section 1: Silver Crucible
	smelterRows = append(smelterRows, t.SilverBold.Sprint("── 🪙 Silver Crucible (100 Iron ➔ 1 Silver) ──"))
	for i := 0; i < 4; i++ {
		smelterRows = append(smelterRows, formatRecipeRow(i, options[i]))
	}

	smelterRows = append(smelterRows, "")

	// Section 2: Gold Crucible
	smelterRows = append(smelterRows, t.GoldBold.Sprint("── 👑 Gold Crucible (100 Silver ➔ 1 Gold) ──"))
	for i := 4; i < 7; i++ {
		smelterRows = append(smelterRows, formatRecipeRow(i, options[i]))
	}

	if pSnap.HasPrestigeUnlocked() && len(options) > 7 {
		smelterRows = append(smelterRows, "")
		smelterRows = append(smelterRows, t.PurpleBold.Sprint("── 🔮 Abyssal Crucible (50k Iron / 10k Silver / 50 Gold ➔ 1 Night Crystal) ──"))
		smelterRows = append(smelterRows, formatRecipeRow(7, options[7]))
	}

	smelterCard := t.FrameBlock("🔥 The Smelter & Material Exchange", smelterRows, boxWidth, len(smelterRows)+2, t.RedBold)
	for _, l := range smelterCard {
		sb.WriteLine(t.formatTextCenter(l, termWidth))
	}

	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(smelterMenuKeys, smelterMenuLabels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Press [1-7] or [↑/↓] to select recipe, [Enter] to smelt, [Tab] switch tabs, or [Esc] Back"), termWidth))
	}
	sb.WriteByte('\n')

	return strings.TrimRight(sb.String(), "\r\n")
}

// formatSpellEffectLines breaks a spell's cooldown and effect description across lines
// ensuring no line exceeds innerWidth and lines wrap cleanly at commas or word boundaries.
func (t *Theme) formatSpellEffectLines(cooldown time.Duration, effectDesc string, innerWidth int) []string {
	cdSec := cooldown.Seconds()
	cdBadge := t.GoldBold.Sprintf("%.1fs", cdSec)

	var prefix string
	if innerWidth < 68 {
		prefix = fmt.Sprintf("     %s %s%s %s ", t.Hint.Sprint("CD:"), cdBadge, t.Hint.Sprint(" •"), t.Hint.Sprint("Effect:"))
	} else {
		prefix = fmt.Sprintf("     %s %s%s %s ", t.Hint.Sprint("Cooldown:"), cdBadge, t.Hint.Sprint("  • "), t.Hint.Sprint("Effect:"))
	}

	fullLine := prefix + t.AltText.Sprint(effectDesc)
	if innerWidth <= 0 || renderer.VisibleLen(fullLine) <= innerWidth {
		return []string{fullLine}
	}

	prefixLen := renderer.VisibleLen(prefix)
	hangIndent := "       " // 7 spaces hanging indent for wrapped lines
	availCont := max(5, innerWidth-7)
	availFirst := max(5, innerWidth-prefixLen)

	var lines []string
	remainder := strings.TrimSpace(effectDesc)

	// First line with Cooldown + Effect prefix
	chunk1, rest := splitNextChunk(remainder, availFirst)
	lines = append(lines, prefix+t.AltText.Sprint(chunk1))
	remainder = rest

	// Subsequent lines with hanging indent
	for remainder != "" {
		chunkCont, nextRest := splitNextChunk(remainder, availCont)
		lines = append(lines, hangIndent+t.AltText.Sprint(chunkCont))
		remainder = nextRest
	}

	return lines
}

// splitNextChunk splits text into a head chunk that fits within maxWidth (breaking at
// a trailing comma, then a word boundary, or finally hard-breaking) and returns the rest.
func splitNextChunk(text string, maxWidth int) (string, string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", ""
	}
	if renderer.VisibleLen(text) <= maxWidth {
		return text, ""
	}

	runes := []rune(text)

	// Strategy 1: Break after comma (", ")
	bestComma := -1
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
			return line1, rest
		}
	}

	// Strategy 2: Word split at last space before maxWidth
	bestSpace := -1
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
			return line1, rest
		}
	}

	// Strategy 3: Hard break at maxWidth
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
	return line1, rest
}

// PrestigeDisplayItem represents an individual endless prestige stat in the UI.
type PrestigeDisplayItem struct {
	Key         string
	Type        player.PrestigeUpgradeType
	Name        string
	Level       int
	CurrentStat string
	Cost        int64
}

// FormatPrestigeMenu renders the Tab 4 Abyssal Prestige interface, featuring endless stat masteries,
// spell transcendence past Level 99, and 20/80 Abyssal Ticket redemption.
func (t *Theme) FormatPrestigeMenu(version string, termWidth int, statusMsg string, pSnap player.Snapshot, allSpells []*sorcery.Spell, selectedIdx int, optArgs ...int) string {
	termHeight := 0
	if len(optArgs) > 0 {
		termHeight = optArgs[0]
	}

	var sb LineBuilder
	sb.Grow(4096)

	// Top Bar
	sb.WriteLine(t.FormatSubmenuTopBar(version, termWidth, pSnap, termHeight))
	sb.WriteByte('\n')

	// Tab Bar (Active tab 3 = 4th tab: Abyssal Prestige)
	sb.WriteLine(t.formatUpgradesTabBar(3, termWidth, true))
	sb.WriteByte('\n')

	useSideBySide := termWidth >= 104
	boxWidth := min(termWidth-4, 88)
	if useSideBySide {
		boxWidth = min(termWidth-4, 136+max(0, termWidth-136)/2)
	} else if boxWidth < 40 {
		boxWidth = termWidth
	}

	// Treasury Card
	if pSnap.Name != "" {
		treasuryCard := t.formatPrestigeTreasuryCard(pSnap, boxWidth, termWidth)
		for _, l := range treasuryCard {
			sb.WriteLine(t.formatTextCenter(l, termWidth))
		}
		if len(treasuryCard) > 0 {
			sb.WriteByte('\n')
		}
	}

	// Prestige Items
	items := []PrestigeDisplayItem{
		{
			Key:         "1",
			Type:        player.PrestigeMaxHP,
			Name:        "Max Health",
			Level:       pSnap.Prestige.MaxHP,
			CurrentStat: fmt.Sprintf("+%d HP", pSnap.Prestige.MaxHP*25),
			Cost:        player.CalculatePrestigeUpgradeCost(pSnap.Prestige.MaxHP),
		},
		{
			Key:         "2",
			Type:        player.PrestigeHit,
			Name:        "Hit Damage",
			Level:       pSnap.Prestige.Hit,
			CurrentStat: fmt.Sprintf("+%d Atk", pSnap.Prestige.Hit*3),
			Cost:        player.CalculatePrestigeUpgradeCost(pSnap.Prestige.Hit),
		},
		{
			Key:         "3",
			Type:        player.PrestigeSpeed,
			Name:        "Attack Speed",
			Level:       pSnap.Prestige.Speed,
			CurrentStat: fmt.Sprintf("-%dms CD", pSnap.Prestige.Speed*10),
			Cost:        player.CalculatePrestigeUpgradeCost(pSnap.Prestige.Speed),
		},
		{
			Key:         "4",
			Type:        player.PrestigeCritDamage,
			Name:        "Crit Damage",
			Level:       pSnap.Prestige.CritDamage,
			CurrentStat: fmt.Sprintf("+%.1f%%", float64(pSnap.Prestige.CritDamage)*2.0),
			Cost:        player.CalculatePrestigeUpgradeCost(pSnap.Prestige.CritDamage),
		},
		{
			Key:         "5",
			Type:        player.PrestigeAutoHealer,
			Name:        "Auto-Healer",
			Level:       pSnap.Prestige.AutoHealer,
			CurrentStat: fmt.Sprintf("+%.1f%% Heal", float64(pSnap.Prestige.AutoHealer)*0.2),
			Cost:        player.CalculatePrestigeUpgradeCost(pSnap.Prestige.AutoHealer),
		},
		{
			Key:         "6",
			Type:        player.PrestigeLifesteal,
			Name:        "Lifesteal",
			Level:       pSnap.Prestige.Lifesteal,
			CurrentStat: fmt.Sprintf("+%.2f%%", float64(pSnap.Prestige.Lifesteal)*0.1),
			Cost:        player.CalculatePrestigeUpgradeCost(pSnap.Prestige.Lifesteal),
		},
		{
			Key:         "7",
			Type:        player.PrestigeDoubleHit,
			Name:        "Double Hit",
			Level:       pSnap.Prestige.DoubleHit,
			CurrentStat: fmt.Sprintf("+%.1f%%", float64(pSnap.Prestige.DoubleHit)*0.5),
			Cost:        player.CalculatePrestigeUpgradeCost(pSnap.Prestige.DoubleHit),
		},
	}

	renderPrestigeRow := func(it PrestigeDisplayItem, idx int, innerWidth int) string {
		cursor := "  "
		if idx == selectedIdx {
			cursor = t.PurpleBold.Sprint("► ")
		}

		keyBadge := t.OpenBracket + t.ID.Sprint(it.Key) + t.CloseBracket
		nameBadge := padRight(it.Name, 13)
		lvlBadge := t.Hint.Sprintf("Lvl %d", it.Level)
		statBadge := t.TextBold.Sprint(padRight(it.CurrentStat, 11))

		canAfford := pSnap.NightCrystal >= it.Cost
		var buyBadge string
		if canAfford {
			if idx == selectedIdx {
				buyBadge = t.Highlight.Sprint("[ Buy → ]")
			} else {
				buyBadge = t.GreenBold.Sprint("[ Buy → ]")
			}
		} else {
			buyBadge = t.Hint.Sprint("[ Buy → ]")
		}

		costBadge := t.PurpleBold.Sprintf("🔮 %s", formatCompactNumber(it.Cost))
		left := fmt.Sprintf("%s%s %s %s %s %s %s", cursor, keyBadge, t.TextBold.Sprint(nameBadge), lvlBadge, statBadge, t.Pipe, costBadge)

		used := renderer.VisibleLen(left)
		buyLen := renderer.VisibleLen(buyBadge)
		if used+2+buyLen <= innerWidth {
			spaces := getSpaces(innerWidth - used - buyLen)
			return left + spaces + buyBadge
		}
		return left
	}

	// Filter spells for transcendence (non-wind spells)
	var transSpells []*sorcery.Spell
	for _, sp := range allSpells {
		if sp.School != sorcery.Wind {
			transSpells = append(transSpells, sp)
		}
	}

	renderSpellTransRow := func(sp *sorcery.Spell, idx int, innerWidth int) string {
		cursor := "  "
		if idx+len(items) == selectedIdx {
			cursor = t.PurpleBold.Sprint("► ")
		}
		prog := pSnap.GetSorceryProgress(sp.ID)
		lvlStr := fmt.Sprintf("Lvl %d", prog.Level)
		if prog.Level < sorcery.MaxSpellLevel {
			lvlStr = fmt.Sprintf("Lvl %d (Req 99)", prog.Level)
		}

		keyBadge := t.OpenBracket + t.ID.Sprintf("S%d", idx+1) + t.CloseBracket
		nameBadge := padRight(sp.Name, 16)
		schoolColor := t.GetSchoolColor(sp.School)
		iconSchool := schoolColor.Sprintf("%s %s", padIcon(sp.School.Icon()), nameBadge)

		cost := player.CalculatePrestigeSpellCost(prog.Level)
		playerGems := pSnap.Gems.Get(sp.School)
		canAfford := prog.Level >= sorcery.MaxSpellLevel && playerGems >= cost

		var actionBadge string
		if prog.Level < sorcery.MaxSpellLevel {
			actionBadge = t.Hint.Sprint("[ Base < 99 ]")
		} else if canAfford {
			actionBadge = t.GreenBold.Sprint("[ Transcend ]")
		} else {
			actionBadge = t.Hint.Sprint("[ Insufficient ]")
		}

		costStr := schoolColor.Sprintf("%s %d", sp.School.Icon(), cost)
		left := fmt.Sprintf("%s%s %s %s %s %s", cursor, keyBadge, iconSchool, t.Hint.Sprint(lvlStr), t.Pipe, costStr)

		used := renderer.VisibleLen(left)
		actLen := renderer.VisibleLen(actionBadge)
		if used+2+actLen <= innerWidth {
			spaces := getSpaces(innerWidth - used - actLen)
			return left + spaces + actionBadge
		}
		return left
	}

	if useSideBySide {
		colWidthA := (boxWidth - 2) / 2
		colWidthB := boxWidth - 2 - colWidthA

		var rowsA []string
		for i, it := range items {
			rowsA = append(rowsA, renderPrestigeRow(it, i, colWidthA-4))
		}

		var rowsB []string
		for i, sp := range transSpells {
			rowsB = append(rowsB, renderSpellTransRow(sp, i, colWidthB-4))
		}

		cardHeight := max(len(rowsA), len(rowsB)) + 2
		cardA := t.FrameBlock("🔮 Abyssal Masteries [1-7]", rowsA, colWidthA, cardHeight, t.PurpleBold)
		cardB := t.FrameBlock("⚡ Sorcery Transcendence (Past 99)", rowsB, colWidthB, cardHeight, t.PurpleBold)

		for _, l := range t.renderSideBySideCards(cardA, cardB, colWidthA, colWidthB, termWidth) {
			sb.WriteLine(l)
		}
	} else {
		var rows []string
		rows = append(rows, t.PurpleBold.Sprint("── 🔮 Abyssal Masteries [1-7] ──"))
		for i, it := range items {
			rows = append(rows, renderPrestigeRow(it, i, boxWidth-4))
		}
		rows = append(rows, "")
		rows = append(rows, t.PurpleBold.Sprint("── ⚡ Sorcery Transcendence (Past 99) ──"))
		for i, sp := range transSpells {
			rows = append(rows, renderSpellTransRow(sp, i, boxWidth-4))
		}

		card := t.FrameBlock("🔮 Abyssal Prestige & Transcendence", rows, boxWidth, len(rows)+2, t.PurpleBold)
		for _, l := range card {
			sb.WriteLine(t.formatTextCenter(l, termWidth))
		}
	}

	sb.WriteByte('\n')

	// Abyssal Lucky Ticket Redemption Box
	ticketTitle := t.TicketBold.Sprint("🎟️ Abyssal Lucky Ticket Roll")
	ticketLine1 := fmt.Sprintf("%s %s %s %s %s %s %s %s",
		t.GoldBold.Sprint("[R] Roll 1 Ticket"),
		t.Pipe,
		t.YellowBold.Sprint("[A] Roll ALL Tickets"),
		t.Pipe,
		t.TicketBold.Sprintf("%d 🎟️ Available", pSnap.Ticket),
		t.Pipe,
		t.PurpleBold.Sprint("10% Success"),
		t.Hint.Sprint("/ 90% Fizzle"),
	)
	ticketLine2 := t.Hint.Sprint("10% chance per ticket grants 1 random prestige mastery upgrade; 90% chance yields nothing.")

	ticketCardWidth := min(boxWidth, 80)
	ticketLines := []string{
		t.formatTextCenter(ticketLine1, ticketCardWidth-4),
		t.formatTextCenter(ticketLine2, ticketCardWidth-4),
	}
	ticketCard := t.FrameBlock(ticketTitle, ticketLines, ticketCardWidth, len(ticketLines)+2, t.TicketBold)
	for _, l := range ticketCard {
		sb.WriteLine(t.formatTextCenter(l, termWidth))
	}

	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(prestigeMenuKeys, prestigeMenuLabels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Enter [1-7] to upgrade prestige stat, [U] transcend spell, [R] roll 1 ticket, [A] roll all, [Tab] switch tabs, or [Esc] Back"), termWidth))
	}
	sb.WriteByte('\n')

	return strings.TrimRight(sb.String(), "\r\n")
}

// GetSchoolColor returns the associated theme color for an elemental school.
func (t *Theme) GetSchoolColor(elem sorcery.Element) *color.Color {
	switch elem {
	case sorcery.Earth:
		return t.GreenBold
	case sorcery.Fire:
		return t.RedBold
	case sorcery.Water:
		return t.LightBlueBold
	case sorcery.Wind:
		return t.YellowBold
	default:
		return t.LavenderBold
	}
}

