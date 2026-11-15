// upgrades.go formats the permanent stat upgrades menu, displaying tiered costs,
// current levels, stat progression deltas, and purchase statuses.

package ui

import (
	"fmt"
	"math"
	"strings"
	"sync"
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
	// leftFullLen: cursor (2) + name (13) + space (1) + lvl (9) + space (1) + stat (maxStatLen) + space (1) + pipe (1) + space (1)
	leftFullLen := 29 + maxStatLen
	// leftCompactLen: without stat badge
	leftCompactLen := 28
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

// formatUpgradesTabBar renders the navigation bar for Upgrades > [Prestige] > Sorcery.
// Prestige only appears when unlocked.
func (t *Theme) formatUpgradesTabBar(activeTab int, termWidth int, hasPrestige ...bool) string {
	type tabEntry struct {
		fullTitle string
		shortName string
	}
	withPrestige := len(hasPrestige) > 0 && hasPrestige[0]

	var tabs []tabEntry
	if withPrestige {
		tabs = []tabEntry{
			{"Permanent Upgrades", "Upgrades"},
			{"Abyssal Prestige", "Prestige"},
			{"Sorcery Spellbook", "Sorcery"},
		}
	} else {
		tabs = []tabEntry{
			{"Permanent Upgrades", "Upgrades"},
			{"Sorcery Spellbook", "Sorcery"},
		}
	}

	buildParts := func(useShort bool) []string {
		var p []string
		for idx, tab := range tabs {
			isActive := idx == activeTab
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
	if termWidth >= 110 {
		sep = "    "
	}

	fullParts := buildParts(false)
	fullLine := strings.Join(fullParts, sep)
	if renderer.VisibleLen(fullLine) <= termWidth {
		return t.formatTextCenter(fullLine, termWidth)
	}

	fullLineCompactSep := strings.Join(fullParts, "  ")
	if renderer.VisibleLen(fullLineCompactSep) <= termWidth {
		return t.formatTextCenter(fullLineCompactSep, termWidth)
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

var (
	upgradeMenuKeys    = []string{"Tab", "↑/↓", "→", "Esc", "qa"}
	upgradeMenuLabels  = []string{"Tabs", "Select", "Upgrade", "Back to Logs", "Quit"}
	prestigeMenuKeys   = []string{"Tab", "↑/↓", "→", "Esc", "qa"}
	prestigeMenuLabels = []string{"Tabs", "Select", "Upgrade", "Back to Logs", "Quit"}
	sorceryMenuKeys    = []string{"Tab", "↑/↓", "→", "Enter", "Esc", "qa"}
	sorceryMenuLabels  = []string{"Tabs", "Select", "Upgrade", "Unlock / Equip", "Back to Logs", "Quit"}
	casinoMenuKeys     = []string{"Tab", "↑/↓", "→", "Esc", "qa"}
	casinoMenuLabels   = []string{"Tabs", "Select", "Roll", "Back to Logs", "Quit"}
	smelterMenuKeys    = []string{"Tab", "↑/↓", "→", "Esc", "qa"}
	smelterMenuLabels  = []string{"Tabs", "Select", "Smelt", "Back to Logs", "Quit"}

	paginationMu         sync.RWMutex
	lastPageStarts       []int
	lastCurPage          int
	lastTotalPages       int
)

// paginatedBlock represents a discrete visual box or row-chunk covering selectable indices [startIdx, endIdx].
type paginatedBlock struct {
	lines    []string
	startIdx int
	endIdx   int
}

func (t *Theme) centerCardBlock(card []string, termWidth, startIdx, endIdx int) paginatedBlock {
	centered := make([]string, len(card))
	for i, l := range card {
		centered[i] = t.formatTextCenter(l, termWidth)
	}
	return paginatedBlock{
		lines:    centered,
		startIdx: startIdx,
		endIdx:   endIdx,
	}
}

func setPaginationState(curPage, totalPages int, pageStarts []int) {
	paginationMu.Lock()
	defer paginationMu.Unlock()
	lastCurPage = curPage
	lastTotalPages = totalPages
	lastPageStarts = append([]int(nil), pageStarts...)
}

// StepPage jumps selectedIdx to the first item of the next (+1) or previous (-1) page
// based on the most recently rendered menu's pagination layout.
func (t *Theme) StepPage(selectedIdx, deltaPage, maxIdx int) int {
	paginationMu.RLock()
	starts := append([]int(nil), lastPageStarts...)
	cp := lastCurPage
	tp := lastTotalPages
	paginationMu.RUnlock()

	if tp <= 1 || len(starts) <= 1 {
		return selectedIdx
	}
	targetPage := max(0, min(len(starts)-1, cp+deltaPage))
	if targetPage == cp {
		return selectedIdx
	}
	return max(0, min(maxIdx, starts[targetPage]))
}

// paginateBlocks groups consecutive blocks into pages that fit within availLines
// (always placing at least 1 block on each page as the minimum floor), and returns the page containing selectedIdx.
func paginateBlocks(blocks []paginatedBlock, selectedIdx, availLines int) (activeBlocks []paginatedBlock, curPage, totalPages int) {
	if len(blocks) == 0 {
		setPaginationState(0, 1, []int{0})
		return nil, 0, 1
	}
	if availLines <= 0 {
		setPaginationState(0, 1, []int{max(0, blocks[0].startIdx)})
		return blocks, 0, 1
	}

	var pages [][]paginatedBlock
	var pageStarts []int
	i := 0
	for i < len(blocks) {
		cur := []paginatedBlock{blocks[i]}
		curH := len(blocks[i].lines)
		pStart := max(0, blocks[i].startIdx)
		i++
		for i < len(blocks) {
			nextH := 1 + len(blocks[i].lines) // 1 blank line between stacked boxes
			if curH+nextH <= availLines {
				cur = append(cur, blocks[i])
				curH += nextH
				i++
			} else {
				break
			}
		}
		pages = append(pages, cur)
		pageStarts = append(pageStarts, pStart)
	}

	totalPages = len(pages)
	curPage = 0
	for pIdx, pBlocks := range pages {
		minIdx := pBlocks[0].startIdx
		maxIdx := pBlocks[len(pBlocks)-1].endIdx
		if selectedIdx >= minIdx && selectedIdx <= maxIdx {
			curPage = pIdx
			break
		}
		if selectedIdx > maxIdx {
			curPage = pIdx
		}
	}

	setPaginationState(curPage, totalPages, pageStarts)
	return pages[curPage], curPage, totalPages
}

func injectPageKey(keys, labels []string, curPage, totalPages int) ([]string, []string) {
	if totalPages <= 1 {
		return keys, labels
	}
	outKeys := make([]string, 0, len(keys)+1)
	outLabels := make([]string, 0, len(labels)+1)
	inserted := false
	for i := range keys {
		outKeys = append(outKeys, keys[i])
		outLabels = append(outLabels, labels[i])
		if !inserted && keys[i] == "↑/↓" {
			outKeys = append(outKeys, "N/P")
			outLabels = append(outLabels, fmt.Sprintf("Page %d/%d", curPage+1, totalPages))
			inserted = true
		}
	}
	if !inserted {
		outKeys = append(outKeys, "N/P")
		outLabels = append(outLabels, fmt.Sprintf("Page %d/%d", curPage+1, totalPages))
	}
	return outKeys, outLabels
}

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

	leftFull := fmt.Sprintf("%s%s %s %s %s ", cursor, t.TextBold.Sprint(nameBadge), lvlBadge, statBadge, t.Pipe)
	leftCompact := fmt.Sprintf("%s%s %s %s ", cursor, t.TextBold.Sprint(nameBadge), lvlBadge, t.Pipe)

	buyLen := renderer.VisibleLen(buyBadge)
	effectiveCostLen := layout.MaxCostLen
	if l := renderer.VisibleLen(costBadge); l > effectiveCostLen {
		effectiveCostLen = l
	}

	var leftSide string

	// Select layout tier based on available space to guarantee buy button is never clipped.
	// Using effectiveCostLen ensures uniform left-side padding and alignment across all rows in the group.
	if innerWidth >= 50 && renderer.VisibleLen(leftFull)+2+buyLen+effectiveCostLen <= innerWidth {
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
		{
			Key:         "10",
			Name:        "XP Scaling",
			Level:       pSnap.Upgrades.XPBonus,
			MaxLevel:    player.MaxUpgradeLevel,
			CurrentStat: fmt.Sprintf("+%.1f%%", pSnap.XPBonus*100),
			Cost:        player.CalculateUpgradeCost(pSnap.Upgrades.XPBonus),
		},
		{
			Key:         "11",
			Name:        "Spell Power",
			Level:       pSnap.Upgrades.SpellPower,
			MaxLevel:    player.MaxUpgradeLevel,
			CurrentStat: fmt.Sprintf("+%.1f%%", pSnap.SpellPower*100),
			Cost:        player.CalculateUpgradeCost(pSnap.Upgrades.SpellPower),
		},
		{
			Key:         "12",
			Name:        "Spell Vamp",
			Level:       pSnap.Upgrades.SpellVamp,
			MaxLevel:    player.MaxUpgradeLevel,
			CurrentStat: fmt.Sprintf("%.1f%%", pSnap.SpellVamp*100),
			Cost:        player.CalculateUpgradeCost(pSnap.Upgrades.SpellVamp),
		},
	}

	// Dynamically compute the maximum stat column width
	maxStatLen := 10
	for _, it := range items {
		if l := renderer.VisibleLen(it.CurrentStat); l > maxStatLen {
			maxStatLen = l
		}
	}

	usedTopLines := strings.Count(sb.String(), "\n")
	availLines := 0
	if termHeight > 0 {
		availLines = max(6, termHeight-usedTopLines-6)
	}

	var blocks []paginatedBlock
	if useSideBySide {
		colWidthA := (boxWidth - 2) / 2
		colWidthB := boxWidth - 2 - colWidthA
		targetInner := min(colWidthA-4, colWidthB-4)
		layout := t.ComputeCostLayout(items, targetInner, maxStatLen)

		half := (len(items) + 1) / 2 // Items 1-6 on Left, 7-12 on Right
		var rowsA, rowsB []string
		for i := 0; i < half; i++ {
			rowsA = append(rowsA, t.renderUpgradeRow(items[i], i, selectedIdx, pSnap, colWidthA-4, maxStatLen, layout))
		}
		for i := half; i < len(items); i++ {
			rowsB = append(rowsB, t.renderUpgradeRow(items[i], i, selectedIdx, pSnap, colWidthB-4, maxStatLen, layout))
		}

		cardHeight := max(len(rowsA), len(rowsB)) + 2
		cardA := t.FrameBlock("🔨 Core Attributes", rowsA, colWidthA, cardHeight, t.GoldBold)
		cardB := t.FrameBlock("⚡ Combat Masteries", rowsB, colWidthB, cardHeight, t.GoldBold)
		blocks = append(blocks, paginatedBlock{
			lines:    t.renderSideBySideCards(cardA, cardB, colWidthA, colWidthB, termWidth),
			startIdx: 0,
			endIdx:   len(items) - 1,
		})

		smelterRows := t.buildNormalSmelterLines(pSnap, selectedIdx, len(items), colWidthA-4)
		casinoRows := t.buildNormalCasinoLines(pSnap, selectedIdx, len(items)+2, colWidthB-4)
		subHeight := max(len(smelterRows), len(casinoRows)) + 2
		smeltCard := t.FrameBlock("🔥 The Smelter", smelterRows, colWidthA, subHeight, t.RedBold)
		casinoCard := t.FrameBlock(fmt.Sprintf("%sThe Lucky Casino", padIcon("🎰")), casinoRows, colWidthB, subHeight, t.GoldBold)
		blocks = append(blocks, paginatedBlock{
			lines:    t.renderSideBySideCards(smeltCard, casinoCard, colWidthA, colWidthB, termWidth),
			startIdx: len(items),
			endIdx:   len(items) + 3,
		})
	} else {
		layout := t.ComputeCostLayout(items, innerWidth, maxStatLen)
		var upgradeRows []string
		for i, it := range items {
			upgradeRows = append(upgradeRows, t.renderUpgradeRow(it, i, selectedIdx, pSnap, innerWidth, maxStatLen, layout))
		}

		if availLines <= 0 || len(upgradeRows)+2 <= availLines {
			upgradeCard := t.FrameBlock("🔨 Permanent Upgrades", upgradeRows, boxWidth, len(upgradeRows)+2, t.GoldBold)
			blocks = append(blocks, t.centerCardBlock(upgradeCard, termWidth, 0, len(items)-1))
		} else {
			chunkSize := max(4, availLines-2)
			for start := 0; start < len(upgradeRows); start += chunkSize {
				end := min(len(upgradeRows), start+chunkSize)
				slice := upgradeRows[start:end]
				upgradeCard := t.FrameBlock("🔨 Permanent Upgrades", slice, boxWidth, len(slice)+2, t.GoldBold)
				blocks = append(blocks, t.centerCardBlock(upgradeCard, termWidth, start, end-1))
			}
		}

		smelterRows := t.buildNormalSmelterLines(pSnap, selectedIdx, len(items), innerWidth)
		smeltCard := t.FrameBlock("🔥 The Smelter", smelterRows, boxWidth, len(smelterRows)+2, t.RedBold)
		blocks = append(blocks, t.centerCardBlock(smeltCard, termWidth, len(items), len(items)+1))

		casinoRows := t.buildNormalCasinoLines(pSnap, selectedIdx, len(items)+2, innerWidth)
		casinoCard := t.FrameBlock(fmt.Sprintf("%sThe Lucky Casino", padIcon("🎰")), casinoRows, boxWidth, len(casinoRows)+2, t.GoldBold)
		blocks = append(blocks, t.centerCardBlock(casinoCard, termWidth, len(items)+2, len(items)+3))
	}

	activeBlocks, curPage, totalPages := paginateBlocks(blocks, selectedIdx, availLines)
	for bIdx, b := range activeBlocks {
		if bIdx > 0 {
			sb.WriteByte('\n')
		}
		for _, l := range b.lines {
			sb.WriteLine(l)
		}
	}

	keys, labels := injectPageKey(upgradeMenuKeys, upgradeMenuLabels, curPage, totalPages)
	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(keys, labels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else if totalPages > 1 {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprintf("Page %d/%d • Use [↑/↓] select, [N/P] next/prev page, [→] buy/smelt/roll, or [Tab] switch tabs", curPage+1, totalPages), termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Use [↑/↓] to select upgrade/smelter/casino, [→] to buy/smelt/roll, [Tab] to switch tabs, or [Esc] Back"), termWidth))
	}
	sb.WriteByte('\n')

	return strings.TrimRight(sb.String(), "\r\n")
}

// buildNormalSmelterLines renders the 50%-resource Smelter box rows for the Permanent Upgrades menu.
func (t *Theme) buildNormalSmelterLines(pSnap player.Snapshot, selectedIdx, baseIdx, innerWidth int) []string {
	type smeltOpt struct {
		name   string
		cost   string
		yield  string
		afford bool
	}

	ironDump := pSnap.Iron / 2
	silverYield := ironDump / 100
	silverDump := pSnap.Silver / 2
	goldYield := silverDump / 100

	ironCostStr := t.IronBold.Sprintf("⛏️ 50%% (%s)", formatCompactNumber(ironDump))
	var ironYieldStr string
	if silverYield > 0 {
		ironYieldStr = t.SilverBold.Sprintf("🪙 +%s Silver", formatCompactNumber(silverYield))
	} else {
		ironYieldStr = t.Hint.Sprint("🪙 Need 200 ⛏️")
	}

	silverCostStr := t.SilverBold.Sprintf("🪙 50%% (%s)", formatCompactNumber(silverDump))
	var goldYieldStr string
	if goldYield > 0 {
		goldYieldStr = t.GoldBold.Sprintf("👑 +%s Gold", formatCompactNumber(goldYield))
	} else {
		goldYieldStr = t.Hint.Sprint("👑 Need 200 🪙")
	}

	opts := []smeltOpt{
		{
			name:   "Smelt 50% Iron",
			cost:   ironCostStr,
			yield:  ironYieldStr,
			afford: silverYield > 0,
		},
		{
			name:   "Smelt 50% Silver",
			cost:   silverCostStr,
			yield:  goldYieldStr,
			afford: goldYield > 0,
		},
	}

	var rows []string
	hdr := t.Hint.Sprint("Dump 50% of current ore at 100:1 exchange rate")
	for _, wl := range wrapStyledLine(hdr, innerWidth) {
		rows = append(rows, t.formatTextCenter(wl, innerWidth))
	}
	rows = append(rows, "")

	for i, opt := range opts {
		idx := baseIdx + i
		cursor := "  "
		if idx == selectedIdx {
			cursor = t.GoldBold.Sprint("► ")
		}

		nameStr := padRight(opt.name, 16)
		var actionBadge string
		if opt.afford {
			if idx == selectedIdx {
				actionBadge = t.Highlight.Sprint("[ Smelt → ]")
			} else {
				actionBadge = t.GreenBold.Sprint("[ Smelt → ]")
			}
		} else {
			actionBadge = t.Hint.Sprint("[ Smelt → ]")
		}

		leftFull := fmt.Sprintf("%s%s %s %s %s %s", cursor, t.TextBold.Sprint(nameStr), t.Pipe, opt.cost, t.Hint.Sprint("➔"), opt.yield)
		leftCompact := fmt.Sprintf("%s%s %s %s", cursor, t.TextBold.Sprint(nameStr), t.Hint.Sprint("➔"), opt.yield)

		actLen := renderer.VisibleLen(actionBadge)
		var left string
		if renderer.VisibleLen(leftFull)+2+actLen <= innerWidth {
			left = leftFull
		} else if renderer.VisibleLen(leftCompact)+2+actLen <= innerWidth {
			left = leftCompact
		} else {
			left = leftFull
		}

		used := renderer.VisibleLen(left)
		if used+2+actLen <= innerWidth {
			spaces := getSpaces(innerWidth - used - actLen)
			rows = append(rows, left+spaces+actionBadge)
		} else if used <= innerWidth {
			rows = append(rows, left)
		} else {
			rows = append(rows, renderer.TruncateVisible(left, innerWidth))
		}
	}

	return rows
}

// buildNormalCasinoLines renders The Lucky Casino box rows for the Permanent Upgrades menu.
func (t *Theme) buildNormalCasinoLines(pSnap player.Snapshot, selectedIdx, baseIdx, innerWidth int) []string {
	redeemedCount := pSnap.Meta.TicketsRedeemed
	progressInCycle := int(redeemedCount % 5)
	var bonusDesc string
	if progressInCycle == 4 {
		bonusDesc = t.GoldBold.Sprint("★ 3+ BONUS NEXT! (4/5)")
	} else {
		bonusDesc = t.Hint.Sprintf("3+ Bonus: %d/5", progressInCycle)
	}

	headerLine1 := fmt.Sprintf("%s  •  %s",
		t.TicketBold.Sprintf("%s%d Tickets Available", padIcon("🎟️"), pSnap.Ticket),
		bonusDesc,
	)
	headerLine2 := t.AltText.Sprint("0-5 Permanent Upgrades per ticket (5 is rare). Every 5th ticket guarantees 3+ upgrades!")

	type casinoOpt struct {
		name   string
		cost   string
		desc   string
		afford bool
	}

	options := []casinoOpt{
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

	var rows []string
	rows = append(rows, t.formatTextCenter(headerLine1, innerWidth))
	for _, wl := range wrapStyledLine(headerLine2, innerWidth) {
		rows = append(rows, t.formatTextCenter(wl, innerWidth))
	}

	for i, opt := range options {
		idx := baseIdx + i
		cursor := "  "
		if idx == selectedIdx {
			cursor = t.GoldBold.Sprint("► ")
		}

		nameStr := padRight(opt.name, 15)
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

		leftFull := fmt.Sprintf("%s%s %s %s %s %s", cursor, t.TextBold.Sprint(nameStr), t.Pipe, opt.cost, t.Pipe, opt.desc)
		leftCompact := fmt.Sprintf("%s%s %s %s", cursor, t.TextBold.Sprint(nameStr), t.Pipe, opt.cost)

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
			rows = append(rows, left+spaces+actionBadge)
		} else if used <= innerWidth {
			rows = append(rows, left)
		} else {
			rows = append(rows, renderer.TruncateVisible(left, innerWidth))
		}
	}

	return rows
}

// FormatSorceryMenu returns a formatted string block of the Sorcery spellbook menu,
// displaying elemental gem pouch, active focus, spell progression, and upgrade costs.
func (t *Theme) FormatSorceryMenu(version string, termWidth int, statusMsg string, pSnap player.Snapshot, allSpells []*sorcery.Spell, selectedIdx int, termHeight int) string {
	var sb LineBuilder
	sb.Grow(4096)

	// Header
	sb.WriteLine(t.FormatSubmenuTopBar(version, termWidth, pSnap, termHeight))
	sb.WriteByte('\n')

	// Tab Bar (Tab index 1 without prestige, 2 with prestige)
	sorceryTabIdx := 1
	if pSnap.HasPrestigeUnlocked() {
		sorceryTabIdx = 2
	}
	sb.WriteLine(t.formatUpgradesTabBar(sorceryTabIdx, termWidth, pSnap.HasPrestigeUnlocked()))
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

	usedTopLines := strings.Count(sb.String(), "\n")

	// 2. Spell Rows (grouped per spell for height-aware pagination)
	spellEntries := make([][]string, len(allSpells))
	for i, sp := range allSpells {
		cursor := "  "
		if i == selectedIdx {
			cursor = t.GoldBold.Sprint("► ")
		}

		prog := pSnap.GetSorceryProgress(sp.ID)
		isEquipped := pSnap.EquippedSorcery == sp.ID

		var nameBadge string
		if innerWidth < 64 {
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
		if innerWidth < 64 {
			schoolBadge = schoolColor.Sprint(sp.School.String())
		} else {
			schoolBadge = schoolColor.Sprint(padRight(sp.School.String(), 6))
		}

		gemIcon := padIcon(sp.School.Icon())

		var statusBadge string
		var costBadge string

		lvlBadge := t.Hint.Sprintf("Lvl %2d/99", prog.Level)
		if prog.Unlocked {
			lvlBadge = t.Success.Sprintf("Lvl %2d/99", prog.Level)
		}

		var actionBadgeFull, actionBadgeCompact string
		var upBadgeFull, upBadgeCompact string
		var equipBadgeFull, equipBadgeCompact string

		if !prog.Unlocked {
			statusBadge = t.Hint.Sprint("[ LOCKED ]")
			if innerWidth < 50 {
				costBadge = schoolColor.Sprintf("%d", sp.UnlockCost)
			} else if innerWidth < 62 {
				costBadge = schoolColor.Sprintf("%d %s", sp.UnlockCost, gemIcon)
			} else if innerWidth < 76 {
				costBadge = schoolColor.Sprintf("%d %sGems", sp.UnlockCost, gemIcon)
			} else {
				costBadge = schoolColor.Sprintf("Unlock: %d %sGems", sp.UnlockCost, gemIcon)
			}
			if gems.Get(sp.School) >= sp.UnlockCost {
				actionBadgeFull = t.GreenBold.Sprint("[ Enter: Unlock ]")
				actionBadgeCompact = t.GreenBold.Sprint("[ Unlock ]")
			} else {
				actionBadgeFull = t.Hint.Sprint("[ Enter: Unlock ]")
				actionBadgeCompact = t.Hint.Sprint("[ Unlock ]")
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
				if innerWidth < 50 {
					costBadge = schoolColor.Sprintf("Next: %d", upCost)
				} else if innerWidth < 62 {
					costBadge = schoolColor.Sprintf("Next: %d %s", upCost, gemIcon)
				} else {
					costBadge = schoolColor.Sprintf("Next: %d %sGems", upCost, gemIcon)
				}
				if gems.Get(sp.School) >= upCost {
					upBadgeFull = t.GreenBold.Sprint("[ Upgrade → ]")
					upBadgeCompact = t.GreenBold.Sprint("[ Upgrade ]")
				} else {
					upBadgeFull = t.Hint.Sprint("[ Upgrade → ]")
					upBadgeCompact = t.Hint.Sprint("[ Upgrade ]")
				}
			}

			if isEquipped {
				equipBadgeFull = t.AltTextBold.Sprint("[ Enter: Unequip ]")
				equipBadgeCompact = t.AltTextBold.Sprint("[ Unequip ]")
			} else {
				equipBadgeFull = t.GoldBold.Sprint("[ Enter: Equip ]")
				equipBadgeCompact = t.GoldBold.Sprint("[ Equip ]")
			}

			if upBadgeFull != "" {
				actionBadgeFull = upBadgeFull + " " + equipBadgeFull
				actionBadgeCompact = upBadgeFull + " " + equipBadgeCompact
			} else {
				actionBadgeFull = equipBadgeFull
				actionBadgeCompact = equipBadgeCompact
			}
		}

		snapItem := sp.SnapshotWithBonus(prog, pSnap.SpellDamage)
		effectDesc := snapItem.EffectDesc

		// Line 1: Cursor + Name + School + Level + Status + Cost + Action
		line1Left := fmt.Sprintf("%s%s %s %s %s %s ", cursor, t.TextBold.Sprint(nameBadge), schoolBadge, lvlBadge, statusBadge, t.Pipe)
		line1 := line1Left + costBadge
		used1 := renderer.VisibleLen(line1)

		chosenAction := ""
		if actionBadgeFull != "" && used1+2+renderer.VisibleLen(actionBadgeFull) <= innerWidth {
			chosenAction = actionBadgeFull
		} else if actionBadgeCompact != "" && used1+2+renderer.VisibleLen(actionBadgeCompact) <= innerWidth {
			chosenAction = actionBadgeCompact
		} else if upBadgeCompact != "" && equipBadgeCompact != "" && used1+2+renderer.VisibleLen(upBadgeCompact+" "+equipBadgeCompact) <= innerWidth {
			chosenAction = upBadgeCompact + " " + equipBadgeCompact
		} else if upBadgeFull != "" && used1+2+renderer.VisibleLen(upBadgeFull) <= innerWidth {
			chosenAction = upBadgeFull
		} else if upBadgeCompact != "" && used1+2+renderer.VisibleLen(upBadgeCompact) <= innerWidth {
			chosenAction = upBadgeCompact
		} else if equipBadgeCompact != "" && used1+2+renderer.VisibleLen(equipBadgeCompact) <= innerWidth {
			chosenAction = equipBadgeCompact
		}

		if chosenAction != "" {
			spaces := getSpaces(innerWidth - used1 - renderer.VisibleLen(chosenAction))
			line1 = line1 + spaces + chosenAction
		} else if used1 > innerWidth && innerWidth < 65 {
			line1Left = fmt.Sprintf("%s%s %s %s %s ", cursor, t.TextBold.Sprint(nameBadge), lvlBadge, statusBadge, t.Pipe)
			line1 = line1Left + costBadge
		}

		// Line 2+: Indented cooldown and effect description with responsive comma/word wrapping
		effectLines := t.formatSpellEffectLines(snapItem.Interval, effectDesc, innerWidth)
		entry := make([]string, 0, 1+len(effectLines))
		entry = append(entry, line1)
		entry = append(entry, effectLines...)
		spellEntries[i] = entry
	}

	type spellPageRange struct {
		start int
		end   int
	}
	var pages []spellPageRange
	var pageStarts []int
	if termHeight <= 0 || len(spellEntries) == 0 {
		pages = []spellPageRange{{0, max(0, len(spellEntries)-1)}}
		pageStarts = []int{0}
	} else {
		availCardLines := max(7, termHeight-usedTopLines-6)
		availInner := max(5, availCardLines-2) // minimum 5 inner lines (at least 2 spells per page)
		i := 0
		for i < len(spellEntries) {
			start := i
			curH := len(spellEntries[i])
			i++
			for i < len(spellEntries) {
				nextH := 1 + len(spellEntries[i])
				if curH+nextH <= availInner {
					curH += nextH
					i++
				} else {
					break
				}
			}
			pages = append(pages, spellPageRange{start, i - 1})
			pageStarts = append(pageStarts, start)
		}
	}

	totalPages := len(pages)
	curPage := 0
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

	var spellRows []string
	if len(spellEntries) > 0 {
		pr := pages[curPage]
		for i := pr.start; i <= pr.end; i++ {
			spellRows = append(spellRows, spellEntries[i]...)
			if i < pr.end {
				spellRows = append(spellRows, "")
			}
		}
	}

	spellTitle := "📖 Elemental Spellbook"
	if totalPages > 1 {
		spellTitle = fmt.Sprintf("📖 Elemental Spellbook (Page %d/%d)", curPage+1, totalPages)
	}
	spellCard := t.FrameBlock(spellTitle, spellRows, boxWidth, len(spellRows)+2, t.LavenderBold)
	for _, l := range spellCard {
		sb.WriteLine(t.formatTextCenter(l, termWidth))
	}

	keys, labels := injectPageKey(sorceryMenuKeys, sorceryMenuLabels, curPage, totalPages)
	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(keys, labels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else if totalPages > 1 {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprintf("Page %d/%d • Use [↑/↓] select, [N/P] next/prev page, [→] upgrade, [Enter] unlock/equip, or [Tab] tabs", curPage+1, totalPages), termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Use [↑/↓] to select spell, [→] to upgrade, [Enter] to unlock/equip, [Tab] to switch tabs, or [Esc] Back"), termWidth))
	}
	sb.WriteByte('\n')

	return strings.TrimRight(sb.String(), "\r\n")
}

// FormatCasinoMenu renders the dedicated Casino ticket roll interface,
// theming it as The Lucky Casino in standard mode and The Abyssal Casino when prestige is unlocked.
func (t *Theme) FormatCasinoMenu(version string, termWidth int, statusMsg string, pSnap player.Snapshot, selectedIdx int, optArgs ...int) string {
	termHeight := 0
	if len(optArgs) > 0 {
		termHeight = optArgs[0]
	}

	var sb LineBuilder
	sb.Grow(4096)

	// Header
	sb.WriteLine(t.FormatSubmenuTopBar(version, termWidth, pSnap, termHeight))
	sb.WriteByte('\n')

	isAbyssal := pSnap.HasPrestigeUnlocked()
	casinoTabIdx := 2
	if isAbyssal {
		casinoTabIdx = 3
	}

	// Tab Bar
	sb.WriteLine(t.formatUpgradesTabBar(casinoTabIdx, termWidth, isAbyssal))
	sb.WriteByte('\n')

	boxWidth := min(termWidth-4, 92)
	if termWidth < 88 {
		boxWidth = min(termWidth, 88)
	}
	if boxWidth < 40 {
		boxWidth = termWidth
	}
	innerWidth := max(10, boxWidth-4)

	// Treasury Card
	if pSnap.Name != "" {
		var treasuryCard []string
		if isAbyssal {
			treasuryCard = t.formatPrestigeTreasuryCard(pSnap, boxWidth, termWidth)
		} else {
			treasuryCard = t.formatTreasuryCard(pSnap, boxWidth, termWidth)
		}
		for _, l := range treasuryCard {
			sb.WriteLine(t.formatTextCenter(l, termWidth))
		}
		if len(treasuryCard) > 0 {
			sb.WriteByte('\n')
		}
	}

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

	if isAbyssal {
		cardTitle = fmt.Sprintf("%sThe Abyssal Casino", padIcon("🔮"))
		borderColor = t.PurpleBold
		cursorColor = t.PurpleBold

		headerLine1 = fmt.Sprintf("%s  •  %s %s",
			t.TicketBold.Sprintf("%s%d Tickets Available", padIcon("🎟️"), pSnap.Ticket),
			t.PurpleBold.Sprint("10% Success"),
			t.Hint.Sprint("/ 90% Fizzle"),
		)
		headerLine2 = t.Hint.Sprint("10% chance per ticket grants 1 random Abyssal Mastery upgrade; 90% chance yields nothing.")
		sectionHdr = t.PurpleBold.Sprint("── 🔮 Abyssal Ticket Rolls ──")

		allCostStr := t.TicketBold.Sprintf("%sAll (%d) Tickets", padIcon("🎟️"), pSnap.Ticket)
		if innerWidth < 64 {
			allCostStr = t.TicketBold.Sprintf("%sAll (%d)", padIcon("🎟️"), pSnap.Ticket)
		}

		options = []casinoOption{
			{
				name:   "Roll 1 Ticket",
				cost:   t.TicketBold.Sprintf("%s1 Ticket", padIcon("🎟️")),
				desc:   t.AltText.Sprint("10% Abyssal Mastery / 90% Fizzle"),
				afford: pSnap.Ticket >= 1,
			},
			{
				name:   "Roll ALL Tickets",
				cost:   allCostStr,
				desc:   t.AltText.Sprint("Roll all available tickets at 10% odds"),
				afford: pSnap.Ticket >= 1,
			},
		}
	} else {
		cardTitle = fmt.Sprintf("%sThe Lucky Casino", padIcon("🎰"))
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
		headerLine2 = t.AltText.Sprint("0-5 Permanent Upgrades per ticket (5 is rare). Every 5th ticket guarantees 3+ upgrades!")
		sectionHdr = t.GoldBold.Sprint("── 🎟️ Lucky Ticket Rolls ──")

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
				desc:   t.AltText.Sprint("5 Rolls (★ 3+ Milestone Guaranteed!)"),
				afford: pSnap.Ticket >= 5,
			},
		}
	}

	var casinoRows []string
	casinoRows = append(casinoRows, t.formatTextCenter(headerLine1, innerWidth))
	for _, wl := range wrapStyledLine(headerLine2, innerWidth) {
		casinoRows = append(casinoRows, t.formatTextCenter(wl, innerWidth))
	}
	casinoRows = append(casinoRows, "")
	casinoRows = append(casinoRows, sectionHdr)

	for idx, opt := range options {
		cursor := "  "
		if idx == selectedIdx {
			cursor = cursorColor.Sprint("► ")
		}

		nameStr := padRight(opt.name, 16)
		costStr := opt.cost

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

	casinoCard := t.FrameBlock(cardTitle, casinoRows, boxWidth, len(casinoRows)+2, borderColor)
	for _, l := range casinoCard {
		sb.WriteLine(t.formatTextCenter(l, termWidth))
	}

	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(casinoMenuKeys, casinoMenuLabels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Use [↑/↓] to select roll option, [→] to roll tickets, [Tab] to switch tabs, or [Esc] Back to Logs"), termWidth))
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

	// Tab Bar (Tab index 3 without prestige, 4 with prestige)
	smelterTabIdx := 3
	if pSnap.HasPrestigeUnlocked() {
		smelterTabIdx = 4
	}
	sb.WriteLine(t.formatUpgradesTabBar(smelterTabIdx, termWidth, pSnap.HasPrestigeUnlocked()))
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
		name   string
		cost   string
		yield  string
		afford bool
	}

	maxSilverYield := pSnap.Iron / 100
	maxIronForSilver := maxSilverYield * 100
	maxGoldYield := pSnap.Silver / 100
	maxSilverForGold := maxGoldYield * 100

	options := []smeltOption{
		{
			name:   "Smelt 1 Silver",
			cost:   t.IronBold.Sprint("⛏️ 100 Iron"),
			yield:  t.SilverBold.Sprint("🪙 1 Silver"),
			afford: pSnap.Iron >= 100,
		},
		{
			name:   "Smelt 10 Silver",
			cost:   t.IronBold.Sprint("⛏️ 1,000 Iron"),
			yield:  t.SilverBold.Sprint("🪙 10 Silver"),
			afford: pSnap.Iron >= 1000,
		},
		{
			name:   "Smelt 100 Silver",
			cost:   t.IronBold.Sprint("⛏️ 10,000 Iron"),
			yield:  t.SilverBold.Sprint("🪙 100 Silver"),
			afford: pSnap.Iron >= 10000,
		},
		{
			name:   "Smelt Max Silver",
			cost:   t.IronBold.Sprintf("⛏️ %s Iron", formatCompactNumber(maxIronForSilver)),
			yield:  t.SilverBold.Sprintf("🪙 +%s Silver", formatCompactNumber(maxSilverYield)),
			afford: maxSilverYield > 0,
		},
		{
			name:   "Smelt 1 Gold",
			cost:   t.SilverBold.Sprint("🪙 100 Silver"),
			yield:  t.GoldBold.Sprint("👑 1 Gold"),
			afford: pSnap.Silver >= 100,
		},
		{
			name:   "Smelt 10 Gold",
			cost:   t.SilverBold.Sprint("🪙 1,000 Silver"),
			yield:  t.GoldBold.Sprint("👑 10 Gold"),
			afford: pSnap.Silver >= 1000,
		},
		{
			name:   "Smelt Max Gold",
			cost:   t.SilverBold.Sprintf("🪙 %s Silver", formatCompactNumber(maxSilverForGold)),
			yield:  t.GoldBold.Sprintf("👑 +%s Gold", formatCompactNumber(maxGoldYield)),
			afford: maxGoldYield > 0,
		},
	}

	totalAbysmCrystals := (pSnap.Iron / 50000) + (pSnap.Silver / 10000) + (pSnap.Gold / 50)
	if pSnap.HasPrestigeUnlocked() {
		options = append(options, smeltOption{
			name:   "Smelt ALL to 🔮",
			cost:   t.Hint.Sprint("All Iron, Silver, Gold"),
			yield:  t.PurpleBold.Sprintf("🔮 +%d Crystals", totalAbysmCrystals),
			afford: totalAbysmCrystals > 0,
		})
	}

	var smelterRows []string

	formatRecipeRow := func(idx int, opt smeltOption) string {
		cursor := "  "
		if idx == selectedIdx {
			cursor = t.GoldBold.Sprint("► ")
		}

		nameStr := opt.name
		if innerWidth >= 64 {
			nameStr = padRight(opt.name, 18)
		}

		var actionBadge string
		if opt.afford {
			if strings.Contains(opt.name, "Max") || strings.Contains(opt.name, "ALL") {
				actionBadge = t.GreenBold.Sprint("[ Smelt All → ]")
			} else {
				actionBadge = t.GreenBold.Sprint("[ Smelt → ]")
			}
		} else {
			actionBadge = t.Hint.Sprint("[ Insufficient ]")
		}

		left := fmt.Sprintf("%s%s  %s  %s  %s",
			cursor,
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
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Use [↑/↓] to select recipe, [→] to smelt, [Tab] to switch tabs, or [Esc] Back"), termWidth))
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

// FormatPrestigeMenu renders the Abyssal Prestige interface, featuring endless stat masteries
// and spell transcendence past Level 99.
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

	// Tab Bar (Active tab 1 = 2nd tab: Abyssal Prestige)
	sb.WriteLine(t.formatUpgradesTabBar(1, termWidth, true))
	sb.WriteByte('\n')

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
		{
			Key:         "8",
			Type:        player.PrestigeXPBonus,
			Name:        "XP Scaling",
			Level:       pSnap.Prestige.XPBonus,
			CurrentStat: fmt.Sprintf("+%.1f%%", float64(pSnap.Prestige.XPBonus)*1.0),
			Cost:        player.CalculatePrestigeUpgradeCost(pSnap.Prestige.XPBonus),
		},
		{
			Key:         "9",
			Type:        player.PrestigeSpellPower,
			Name:        "Spell Power",
			Level:       pSnap.Prestige.SpellPower,
			CurrentStat: fmt.Sprintf("+%.1f%%", float64(pSnap.Prestige.SpellPower)*1.0),
			Cost:        player.CalculatePrestigeUpgradeCost(pSnap.Prestige.SpellPower),
		},
		{
			Key:         "10",
			Type:        player.PrestigeSpellVamp,
			Name:        "Spell Vamp",
			Level:       pSnap.Prestige.SpellVamp,
			CurrentStat: fmt.Sprintf("+%.2f%%", float64(pSnap.Prestige.SpellVamp)*0.1),
			Cost:        player.CalculatePrestigeUpgradeCost(pSnap.Prestige.SpellVamp),
		},
	}

	// All sorceries are eligible for prestige transcendence past 99
	transSpells := allSpells

	// Compute dynamic column widths for Abyssal Masteries so pipes and costs align and never clip
	maxMasteryNameLen := 12
	maxMasteryLvlLen := 5
	maxMasteryStatLen := 8
	maxMasteryCostLen := 1
	for _, it := range items {
		if l := len(it.Name); l > maxMasteryNameLen {
			maxMasteryNameLen = l
		}
		if l := len(fmt.Sprintf("Lvl %d", it.Level)); l > maxMasteryLvlLen {
			maxMasteryLvlLen = l
		}
		if l := renderer.VisibleLen(it.CurrentStat); l > maxMasteryStatLen {
			maxMasteryStatLen = l
		}
		if l := len(formatCompactNumber(it.Cost)); l > maxMasteryCostLen {
			maxMasteryCostLen = l
		}
	}

	// Compute dynamic column widths for Sorcery Transcendence
	maxSpellNameLen := 14
	maxSpellLvlLen := 6
	maxSpellCostLen := 1
	for _, sp := range transSpells {
		if l := len(sp.Name); l > maxSpellNameLen {
			maxSpellNameLen = l
		}
		prog := pSnap.GetSorceryProgress(sp.ID)
		lvlStr := fmt.Sprintf("Lvl %d", prog.Level)
		if prog.Level < sorcery.MaxSpellLevel {
			lvlStr = fmt.Sprintf("Lvl %d/99", prog.Level)
		}
		if l := len(lvlStr); l > maxSpellLvlLen {
			maxSpellLvlLen = l
		}
		cost := player.CalculatePrestigeSpellCost(prog.Level)
		if l := len(formatCompactNumber(cost)); l > maxSpellCostLen {
			maxSpellCostLen = l
		}
	}

	// Calculate minimum inner widths required to display full rows without cutting off costs
	crystIconLen := renderer.VisibleLen(padIcon("🔮"))
	reqMasteryFull := 2 + maxMasteryNameLen + 1 + maxMasteryLvlLen + 1 + maxMasteryStatLen + 3 + crystIconLen + maxMasteryCostLen
	reqSpellFull := 2 + 2 + maxSpellNameLen + 1 + maxSpellLvlLen + 3 + 2 + maxSpellCostLen

	sideBoxWidth := min(termWidth-2, 136+max(0, termWidth-136)/2)
	sideColA := (sideBoxWidth - 2) / 2
	sideColB := sideBoxWidth - 2 - sideColA
	useSideBySide := termWidth >= 100 && (sideColA-4 >= reqMasteryFull) && (sideColB-4 >= reqSpellFull)

	boxWidth := min(termWidth-4, 88)
	if useSideBySide {
		boxWidth = sideBoxWidth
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

	renderPrestigeRow := func(it PrestigeDisplayItem, idx int, innerWidth int) string {
		cursor := "  "
		if idx == selectedIdx {
			cursor = t.PurpleBold.Sprint("► ")
		}

		nameBadge := padRight(it.Name, maxMasteryNameLen)
		lvlBadge := t.Hint.Sprint(padRight(fmt.Sprintf("Lvl %d", it.Level), maxMasteryLvlLen))
		statBadge := t.TextBold.Sprint(padRight(it.CurrentStat, maxMasteryStatLen))

		canAfford := pSnap.NightCrystal >= it.Cost
		var buyBadge string
		if canAfford {
			if idx == selectedIdx {
				buyBadge = t.Highlight.Sprint("[ Upgrade → ]")
			} else {
				buyBadge = t.GreenBold.Sprint("[ Upgrade → ]")
			}
		} else {
			buyBadge = t.Hint.Sprint("[ Upgrade → ]")
		}

		costStr := fmt.Sprintf("%*s", maxMasteryCostLen, formatCompactNumber(it.Cost))
		costBadge := t.PurpleBold.Sprintf("%s%s", padIcon("🔮"), costStr)

		leftFull := fmt.Sprintf("%s%s %s %s %s %s", cursor, t.TextBold.Sprint(nameBadge), lvlBadge, statBadge, t.Pipe, costBadge)
		leftCompact := fmt.Sprintf("%s%s %s %s %s", cursor, t.TextBold.Sprint(nameBadge), lvlBadge, t.Pipe, costBadge)

		var left string
		if renderer.VisibleLen(leftFull) <= innerWidth {
			left = leftFull
		} else {
			left = leftCompact
		}

		used := renderer.VisibleLen(left)
		buyLen := renderer.VisibleLen(buyBadge)
		if used+2+buyLen <= innerWidth {
			spaces := getSpaces(innerWidth - used - buyLen)
			return left + spaces + buyBadge
		}
		return left
	}

	renderSpellTransRow := func(sp *sorcery.Spell, idx int, innerWidth int) string {
		cursor := "  "
		if idx+len(items) == selectedIdx {
			cursor = t.PurpleBold.Sprint("► ")
		}
		prog := pSnap.GetSorceryProgress(sp.ID)
		lvlRaw := fmt.Sprintf("Lvl %d", prog.Level)
		if prog.Level < sorcery.MaxSpellLevel {
			lvlRaw = fmt.Sprintf("Lvl %d/99", prog.Level)
		}
		lvlStr := padRight(lvlRaw, maxSpellLvlLen)

		nameBadge := padRight(sp.Name, maxSpellNameLen)
		schoolColor := t.GetSchoolColor(sp.School)
		iconSchool := schoolColor.Sprintf("%s%s", padIcon(sp.School.Icon()), nameBadge)

		cost := player.CalculatePrestigeSpellCost(prog.Level)
		playerGems := pSnap.Gems.Get(sp.School)
		canAfford := prog.Level >= sorcery.MaxSpellLevel && playerGems >= cost

		var actionBadge string
		if prog.Level < sorcery.MaxSpellLevel {
			actionBadge = t.Hint.Sprint("[ Req Lvl 99 ]")
		} else if canAfford {
			if idx+len(items) == selectedIdx {
				actionBadge = t.Highlight.Sprint("[ Upgrade → ]")
			} else {
				actionBadge = t.GreenBold.Sprint("[ Upgrade → ]")
			}
		} else {
			actionBadge = t.Hint.Sprint("[ Upgrade → ]")
		}

		costNumStr := fmt.Sprintf("%*s", maxSpellCostLen, formatCompactNumber(cost))
		costStr := schoolColor.Sprintf("%s%s", padIcon(sp.School.Icon()), costNumStr)
		left := fmt.Sprintf("%s%s %s %s %s", cursor, iconSchool, t.Hint.Sprint(lvlStr), t.Pipe, costStr)

		used := renderer.VisibleLen(left)
		actLen := renderer.VisibleLen(actionBadge)
		if used+2+actLen <= innerWidth {
			spaces := getSpaces(innerWidth - used - actLen)
			return left + spaces + actionBadge
		}
		return left
	}

	baseSmelterIdx := len(items) + len(transSpells)
	baseCasinoIdx := baseSmelterIdx + 3

	usedTopLines := strings.Count(sb.String(), "\n")
	availLines := 0
	if termHeight > 0 {
		availLines = max(6, termHeight-usedTopLines-6)
	}

	var blocks []paginatedBlock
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
		cardA := t.FrameBlock("🔮 Abyssal Masteries", rowsA, colWidthA, cardHeight, t.PurpleBold)
		cardB := t.FrameBlock("⚡ Sorcery Transcendence (Past 99)", rowsB, colWidthB, cardHeight, t.PurpleBold)
		blocks = append(blocks, paginatedBlock{
			lines:    t.renderSideBySideCards(cardA, cardB, colWidthA, colWidthB, termWidth),
			startIdx: 0,
			endIdx:   max(0, baseSmelterIdx-1),
		})

		smelterRows := t.buildAbyssalSmelterLines(pSnap, selectedIdx, baseSmelterIdx, colWidthA-4)
		casinoRows := t.buildAbyssalCasinoLines(pSnap, selectedIdx, baseCasinoIdx, colWidthB-4)
		subHeight := max(len(smelterRows), len(casinoRows)) + 2
		smeltCard := t.FrameBlock("🔮 Abyssal Smelter", smelterRows, colWidthA, subHeight, t.PurpleBold)
		casinoCard := t.FrameBlock(fmt.Sprintf("%sThe Abyssal Casino", padIcon("🔮")), casinoRows, colWidthB, subHeight, t.PurpleBold)
		blocks = append(blocks, paginatedBlock{
			lines:    t.renderSideBySideCards(smeltCard, casinoCard, colWidthA, colWidthB, termWidth),
			startIdx: baseSmelterIdx,
			endIdx:   baseCasinoIdx + 1,
		})
	} else {
		var combinedRows []string
		combinedRows = append(combinedRows, t.PurpleBold.Sprint("── 🔮 Abyssal Masteries ──"))
		var masteryRows []string
		for i, it := range items {
			r := renderPrestigeRow(it, i, boxWidth-4)
			combinedRows = append(combinedRows, r)
			masteryRows = append(masteryRows, r)
		}
		combinedRows = append(combinedRows, "")
		combinedRows = append(combinedRows, t.PurpleBold.Sprint("── ⚡ Sorcery Transcendence (Past 99) ──"))
		var spellTransRows []string
		for i, sp := range transSpells {
			r := renderSpellTransRow(sp, i, boxWidth-4)
			combinedRows = append(combinedRows, r)
			spellTransRows = append(spellTransRows, r)
		}

		if availLines <= 0 || len(combinedRows)+2 <= availLines {
			card := t.FrameBlock("🔮 Abyssal Prestige & Transcendence", combinedRows, boxWidth, len(combinedRows)+2, t.PurpleBold)
			blocks = append(blocks, t.centerCardBlock(card, termWidth, 0, max(0, baseSmelterIdx-1)))
		} else {
			chunkSize := max(4, availLines-2)
			for start := 0; start < len(masteryRows); start += chunkSize {
				end := min(len(masteryRows), start+chunkSize)
				slice := masteryRows[start:end]
				card := t.FrameBlock("🔮 Abyssal Masteries", slice, boxWidth, len(slice)+2, t.PurpleBold)
				blocks = append(blocks, t.centerCardBlock(card, termWidth, start, end-1))
			}
			for start := 0; start < len(spellTransRows); start += chunkSize {
				end := min(len(spellTransRows), start+chunkSize)
				slice := spellTransRows[start:end]
				card := t.FrameBlock("⚡ Sorcery Transcendence (Past 99)", slice, boxWidth, len(slice)+2, t.PurpleBold)
				blocks = append(blocks, t.centerCardBlock(card, termWidth, len(items)+start, len(items)+end-1))
			}
		}

		smelterRows := t.buildAbyssalSmelterLines(pSnap, selectedIdx, baseSmelterIdx, boxWidth-4)
		smeltCard := t.FrameBlock("🔮 Abyssal Smelter", smelterRows, boxWidth, len(smelterRows)+2, t.PurpleBold)
		blocks = append(blocks, t.centerCardBlock(smeltCard, termWidth, baseSmelterIdx, baseSmelterIdx+2))

		casinoRows := t.buildAbyssalCasinoLines(pSnap, selectedIdx, baseCasinoIdx, boxWidth-4)
		casinoCard := t.FrameBlock(fmt.Sprintf("%sThe Abyssal Casino", padIcon("🔮")), casinoRows, boxWidth, len(casinoRows)+2, t.PurpleBold)
		blocks = append(blocks, t.centerCardBlock(casinoCard, termWidth, baseCasinoIdx, baseCasinoIdx+1))
	}

	activeBlocks, curPage, totalPages := paginateBlocks(blocks, selectedIdx, availLines)
	for bIdx, b := range activeBlocks {
		if bIdx > 0 {
			sb.WriteByte('\n')
		}
		for _, l := range b.lines {
			sb.WriteLine(l)
		}
	}

	keys, labels := injectPageKey(prestigeMenuKeys, prestigeMenuLabels, curPage, totalPages)
	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(keys, labels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else if totalPages > 1 {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprintf("Page %d/%d • Use [↑/↓] select, [N/P] next/prev page, [→] upgrade/smelt/roll, or [Tab] switch tabs", curPage+1, totalPages), termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Use [↑/↓] to select mastery/spell/smelter/casino, [→] to upgrade/smelt/roll, [Tab] to switch tabs, or [Esc] Back"), termWidth))
	}
	sb.WriteByte('\n')

	return strings.TrimRight(sb.String(), "\r\n")
}

// buildAbyssalSmelterLines renders the 3 50%-resource Smelter rows for the Abyssal Prestige menu.
func (t *Theme) buildAbyssalSmelterLines(pSnap player.Snapshot, selectedIdx, baseIdx, innerWidth int) []string {
	type smeltOpt struct {
		name   string
		cost   string
		yield  string
		afford bool
	}

	ironDump := pSnap.Iron / 2
	ironCrystals := ironDump / 50000
	silverDump := pSnap.Silver / 2
	silverCrystals := silverDump / 10000
	goldDump := pSnap.Gold / 2
	goldCrystals := goldDump / 50

	var ironYieldStr, silverYieldStr, goldYieldStr string
	if ironCrystals > 0 {
		ironYieldStr = t.PurpleBold.Sprintf("%s+%s 🔮", padIcon("🔮"), formatCompactNumber(ironCrystals))
	} else {
		ironYieldStr = t.Hint.Sprint("Need 100k ⛏️")
	}
	if silverCrystals > 0 {
		silverYieldStr = t.PurpleBold.Sprintf("%s+%s 🔮", padIcon("🔮"), formatCompactNumber(silverCrystals))
	} else {
		silverYieldStr = t.Hint.Sprint("Need 20k 🪙")
	}
	if goldCrystals > 0 {
		goldYieldStr = t.PurpleBold.Sprintf("%s+%s 🔮", padIcon("🔮"), formatCompactNumber(goldCrystals))
	} else {
		goldYieldStr = t.Hint.Sprint("Need 100 👑")
	}

	opts := []smeltOpt{
		{
			name:   "Smelt 50% Iron",
			cost:   t.IronBold.Sprintf("⛏️ 50%% (%s)", formatCompactNumber(ironDump)),
			yield:  ironYieldStr,
			afford: ironCrystals > 0,
		},
		{
			name:   "Smelt 50% Silver",
			cost:   t.SilverBold.Sprintf("🪙 50%% (%s)", formatCompactNumber(silverDump)),
			yield:  silverYieldStr,
			afford: silverCrystals > 0,
		},
		{
			name:   "Smelt 50% Gold",
			cost:   t.GoldBold.Sprintf("👑 50%% (%s)", formatCompactNumber(goldDump)),
			yield:  goldYieldStr,
			afford: goldCrystals > 0,
		},
	}

	var rows []string
	hdr := t.Hint.Sprint("Dump 50% of legacy ores into Night Crystals (50k ⛏️ / 10k 🪙 / 50 👑 ➔ 1 🔮)")
	for _, wl := range wrapStyledLine(hdr, innerWidth) {
		rows = append(rows, t.formatTextCenter(wl, innerWidth))
	}
	rows = append(rows, "")

	for i, opt := range opts {
		idx := baseIdx + i
		cursor := "  "
		if idx == selectedIdx {
			cursor = t.PurpleBold.Sprint("► ")
		}

		nameStr := padRight(opt.name, 16)
		var actionBadge string
		if opt.afford {
			if idx == selectedIdx {
				actionBadge = t.Highlight.Sprint("[ Smelt → ]")
			} else {
				actionBadge = t.GreenBold.Sprint("[ Smelt → ]")
			}
		} else {
			actionBadge = t.Hint.Sprint("[ Smelt → ]")
		}

		leftFull := fmt.Sprintf("%s%s %s %s %s %s", cursor, t.TextBold.Sprint(nameStr), t.Pipe, opt.cost, t.Hint.Sprint("➔"), opt.yield)
		leftCompact := fmt.Sprintf("%s%s %s %s", cursor, t.TextBold.Sprint(nameStr), t.Hint.Sprint("➔"), opt.yield)

		actLen := renderer.VisibleLen(actionBadge)
		var left string
		if renderer.VisibleLen(leftFull)+2+actLen <= innerWidth {
			left = leftFull
		} else if renderer.VisibleLen(leftCompact)+2+actLen <= innerWidth {
			left = leftCompact
		} else {
			left = leftFull
		}

		used := renderer.VisibleLen(left)
		if used+2+actLen <= innerWidth {
			spaces := getSpaces(innerWidth - used - actLen)
			rows = append(rows, left+spaces+actionBadge)
		} else if used <= innerWidth {
			rows = append(rows, left)
		} else {
			rows = append(rows, renderer.TruncateVisible(left, innerWidth))
		}
	}

	return rows
}

// buildAbyssalCasinoLines renders The Abyssal Casino box rows for the Abyssal Prestige menu.
func (t *Theme) buildAbyssalCasinoLines(pSnap player.Snapshot, selectedIdx, baseIdx, innerWidth int) []string {
	headerLine1 := fmt.Sprintf("%s  •  %s %s",
		t.TicketBold.Sprintf("%s%d Tickets Available", padIcon("🎟️"), pSnap.Ticket),
		t.PurpleBold.Sprint("10% Success"),
		t.Hint.Sprint("/ 90% Fizzle"),
	)
	headerLine2 := t.Hint.Sprint("10% chance per ticket grants 1 random Abyssal Mastery upgrade; 90% chance yields nothing.")

	allCostStr := t.TicketBold.Sprintf("%sAll (%d) Tickets", padIcon("🎟️"), pSnap.Ticket)
	if innerWidth < 64 {
		allCostStr = t.TicketBold.Sprintf("%sAll (%d)", padIcon("🎟️"), pSnap.Ticket)
	}

	type casinoOpt struct {
		name   string
		cost   string
		desc   string
		afford bool
	}

	options := []casinoOpt{
		{
			name:   "Roll 1 Ticket",
			cost:   t.TicketBold.Sprintf("%s1 Ticket", padIcon("🎟️")),
			desc:   t.AltText.Sprint("10% Abyssal Mastery / 90% Fizzle"),
			afford: pSnap.Ticket >= 1,
		},
		{
			name:   "Roll ALL Tickets",
			cost:   allCostStr,
			desc:   t.AltText.Sprint("Roll all available tickets at 10% odds"),
			afford: pSnap.Ticket >= 1,
		},
	}

	var rows []string
	rows = append(rows, t.formatTextCenter(headerLine1, innerWidth))
	for _, wl := range wrapStyledLine(headerLine2, innerWidth) {
		rows = append(rows, t.formatTextCenter(wl, innerWidth))
	}

	for i, opt := range options {
		idx := baseIdx + i
		cursor := "  "
		if idx == selectedIdx {
			cursor = t.PurpleBold.Sprint("► ")
		}

		nameStr := padRight(opt.name, 16)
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

		leftFull := fmt.Sprintf("%s%s %s %s %s %s", cursor, t.TextBold.Sprint(nameStr), t.Pipe, opt.cost, t.Pipe, opt.desc)
		leftCompact := fmt.Sprintf("%s%s %s %s", cursor, t.TextBold.Sprint(nameStr), t.Pipe, opt.cost)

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
			rows = append(rows, left+spaces+actionBadge)
		} else if used <= innerWidth {
			rows = append(rows, left)
		} else {
			rows = append(rows, renderer.TruncateVisible(left, innerWidth))
		}
	}

	return rows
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

