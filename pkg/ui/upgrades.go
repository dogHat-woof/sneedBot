// upgrades.go formats the permanent stat upgrades menu, displaying tiered costs,
// current levels, stat progression deltas, and purchase statuses.

package ui

import (
	"fmt"
	"math"
	"strings"
	"time"

	"sneeder/pkg/player"
	"sneeder/pkg/renderer"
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
		parts = append(parts, t.GreyBold.Sprintf("⛏️ %d Iron", cost.Iron))
	}
	if cost.Silver > 0 {
		parts = append(parts, t.SilverBold.Sprintf("🪙 %d Silver", cost.Silver))
	}
	if cost.Gold > 0 {
		parts = append(parts, t.GoldBold.Sprintf("👑 %d Gold", cost.Gold))
	}
	if cost.Ticket > 0 {
		parts = append(parts, t.LootBold.Sprintf("🎟️ %d Ticket", cost.Ticket))
	}

	if len(parts) == 0 {
		return t.Hint.Sprint("Free")
	}
	return strings.Join(parts, "  ")
}

// FormatUpgradesMenu returns a formatted string block of the upgrades menu
func (t *Theme) FormatUpgradesMenu(version string, termWidth int, statusMsg string, pSnap player.Snapshot) string {
	keys := []string{"1-9", "R", "L", "Z", "S", "P", "C", "H", "Esc"}
	labels := []string{"Buy Upgrade", "Roll Ticket", "Logs", "Zones", "Stats", "Pets", "Themes", "Help", "Back"}

	var sb LineBuilder

	// Header
	sb.WriteLine(t.formatASCIIBlockCenter(sneedBotLogo(), termWidth))
	sb.WriteByte('\n')
	sb.WriteLine(t.formatTextCenter(t.FormatRainbow(version), termWidth))
	sb.WriteByte('\n')

	// Player Status Bar
	if pSnap.Name != "" {
		sb.WriteString(t.FormatPlayerSummaryBlock(pSnap, termWidth))
		sb.WriteByte('\n')
	}

	// Upgrades Section Header
	sb.WriteLine(t.formatRainbowHeader("Permanent Upgrades", termWidth))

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

	// Prepare rows and calculate padding for center alignment
	type formattedRow struct {
		left string
		cost string
	}
	var rows []formattedRow
	maxWidth := 0

	// Dynamically compute the maximum stat column width so pipes always align
	maxStatLen := 10
	for _, it := range items {
		if l := renderer.VisibleLen(it.CurrentStat); l > maxStatLen {
			maxStatLen = l
		}
	}

	for _, it := range items {
		keyBadge := t.OpenBracket + t.ID.Sprint(it.Key) + t.CloseBracket
		nameBadge := padRight(it.Name, 13)
		lvlBadge := t.Hint.Sprintf("Lvl %2d/%d", it.Level, it.MaxLevel)
		statBadge := t.TextBold.Sprint(padRight(it.CurrentStat, maxStatLen))
		costBadge := t.FormatCost(it.Cost, it.Level, it.MaxLevel)

		leftSide := fmt.Sprintf("%s %s %s %s %s ", keyBadge, t.TextBold.Sprint(nameBadge), lvlBadge, statBadge, t.Pipe)
		rowWidth := renderer.VisibleLen(leftSide) + renderer.VisibleLen(costBadge)
		if rowWidth > maxWidth {
			maxWidth = rowWidth
		}
		rows = append(rows, formattedRow{left: leftSide, cost: costBadge})
	}

	leftPaddingLen := max(0, (termWidth-maxWidth)/2)
	leftIndent := strings.Repeat(" ", leftPaddingLen)

	for _, r := range rows {
		sb.WriteLine(leftIndent + r.left + r.cost)
	}

	// Ticket Redemption Banner / Option
	redeemedCount := pSnap.Meta.TicketsRedeemed
	progressInCycle := int(redeemedCount % 5)

	var bonusDesc string
	if progressInCycle == 4 {
		bonusDesc = t.GoldBold.Sprint("★ 3+ BONUS NEXT! (4/5)")
	} else {
		bonusDesc = t.Hint.Sprintf("3+ Bonus: %d/5", progressInCycle)
	}

	ticketKeyBadge := t.OpenBracket + t.ID.Sprint("R") + t.CloseBracket
	ticketCostBadge := t.LootBold.Sprintf("1 🎟️ (%d)", pSnap.Ticket)

	var ticketLine string
	if termWidth >= 75 {
		ticketLine = fmt.Sprintf("%s %s %s %s %s %s %s %s",
			ticketKeyBadge,
			t.TextBold.Sprint("Roll Ticket"),
			t.Pipe,
			ticketCostBadge,
			t.Pipe,
			t.AltText.Sprint("1-5 Upgrades (5 is rare)"),
			t.Pipe,
			bonusDesc,
		)
	} else {
		ticketLine = fmt.Sprintf("%s %s %s %s %s %s",
			ticketKeyBadge,
			t.TextBold.Sprint("Roll Ticket"),
			t.Pipe,
			ticketCostBadge,
			t.Pipe,
			bonusDesc,
		)
	}

	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(ticketLine, termWidth))
	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(keys, labels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Enter 1-9 to buy upgrade, [R] to roll ticket"), termWidth))
	}
	sb.WriteString(t.inputFormatter(">>"))

	return strings.TrimRight(sb.String(), "\r\n")
}
