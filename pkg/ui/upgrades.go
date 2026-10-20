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
		parts = append(parts, t.IronBold.Sprintf("⛏️ %d Iron", cost.Iron))
	}
	if cost.Silver > 0 {
		parts = append(parts, t.SilverBold.Sprintf("🪙 %d Silver", cost.Silver))
	}
	if cost.Gold > 0 {
		parts = append(parts, t.GoldBold.Sprintf("👑 %d Gold", cost.Gold))
	}
	if cost.Ticket > 0 {
		parts = append(parts, t.TicketBold.Sprintf("🎟️ %d Ticket", cost.Ticket))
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
		parts = append(parts, t.IronBold.Sprintf("⛏️ %s", formatCompactNumber(cost.Iron)))
	}
	if cost.Silver > 0 {
		parts = append(parts, t.SilverBold.Sprintf("🪙 %s", formatCompactNumber(cost.Silver)))
	}
	if cost.Gold > 0 {
		parts = append(parts, t.GoldBold.Sprintf("👑 %s", formatCompactNumber(cost.Gold)))
	}
	if cost.Ticket > 0 {
		parts = append(parts, t.TicketBold.Sprintf("🎟️ %s", formatCompactNumber(cost.Ticket)))
	}

	if len(parts) == 0 {
		return t.Hint.Sprint("Free")
	}
	return strings.Join(parts, "  ")
}

var (
	upgradeMenuKeys   = []string{"↑/↓", "→ / 1-9", "R", "Esc", "qa"}
	upgradeMenuLabels = []string{"Select", "Buy Upgrade", "Roll Ticket", "Back to Logs", "Quit"}
)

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
	if termHeight == 0 || termHeight >= 32 {
		sb.WriteLine(t.formatASCIIBlockCenter(sneedBotLogo(), termWidth))
		sb.WriteByte('\n')
	}
	sb.WriteLine(t.formatTextCenter(t.FormatRainbow(version), termWidth))
	sb.WriteByte('\n')

	boxWidth := min(termWidth, 88)
	if termWidth >= 80 {
		boxWidth = min(termWidth-4, 88)
	}
	if boxWidth < 40 {
		boxWidth = termWidth
	}
	innerWidth := boxWidth - 4

	// Treasury & Status Card (unique box format for upgrades menu)
	if pSnap.Name != "" {
		reqXP := int64(player.RequiredXP(pSnap.Level))
		line1 := fmt.Sprintf("%s  •  %s  •  %s",
			t.TextBold.Sprintf("Lvl %d", pSnap.Level),
			t.MaxHPBold.Sprintf("HP %d/%d", pSnap.HP, pSnap.MaxHP),
			t.XPBold.Sprintf("XP %d/%d", int64(pSnap.XP), reqXP),
		)
		var line2 string
		if innerWidth < 68 {
			line2 = fmt.Sprintf("%s  %s  %s  %s",
				t.IronBold.Sprintf("⛏️ %d", pSnap.Iron),
				t.SilverBold.Sprintf("🪙 %d", pSnap.Silver),
				t.GoldBold.Sprintf("👑 %d", pSnap.Gold),
				t.TicketBold.Sprintf("🎟️ %d", pSnap.Ticket),
			)
		} else {
			line2 = fmt.Sprintf("%s    •    %s    •    %s    •    %s",
				t.IronBold.Sprintf("⛏️ %d Iron", pSnap.Iron),
				t.SilverBold.Sprintf("🪙 %d Silver", pSnap.Silver),
				t.GoldBold.Sprintf("👑 %d Gold", pSnap.Gold),
				t.TicketBold.Sprintf("🎟️ %d Tickets", pSnap.Ticket),
			)
		}
		treasuryCard := t.FrameBlock("💰 Available Currencies & Vigor", []string{line1, line2}, boxWidth, 4, t.GoldBold)
		for _, l := range treasuryCard {
			sb.WriteLine(t.formatTextCenter(l, termWidth))
		}
		sb.WriteByte('\n')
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

	var upgradeRows []string
	for i, it := range items {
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

		fullCost := t.FormatCost(it.Cost, it.Level, it.MaxLevel)
		compactCost := t.FormatCostCompact(it.Cost, it.Level, it.MaxLevel)

		leftFull := fmt.Sprintf("%s%s %s %s %s %s ", cursor, keyBadge, t.TextBold.Sprint(nameBadge), lvlBadge, statBadge, t.Pipe)
		leftCompact := fmt.Sprintf("%s%s %s %s %s ", cursor, keyBadge, t.TextBold.Sprint(nameBadge), lvlBadge, t.Pipe)

		buyLen := renderer.VisibleLen(buyBadge)
		fullCostLen := renderer.VisibleLen(fullCost)
		compactCostLen := renderer.VisibleLen(compactCost)

		var leftSide string
		var costBadge string

		// Select layout tier based on available space to guarantee buy button is never clipped
		if innerWidth >= 54 && renderer.VisibleLen(leftFull)+2+buyLen+fullCostLen <= innerWidth {
			leftSide = leftFull
			costBadge = fullCost
		} else if innerWidth >= 54 && renderer.VisibleLen(leftFull)+2+buyLen+compactCostLen <= innerWidth {
			leftSide = leftFull
			costBadge = compactCost
		} else if renderer.VisibleLen(leftCompact)+2+buyLen+fullCostLen <= innerWidth {
			leftSide = leftCompact
			costBadge = fullCost
		} else if renderer.VisibleLen(leftCompact)+2+buyLen+compactCostLen <= innerWidth {
			leftSide = leftCompact
			costBadge = compactCost
		} else if renderer.VisibleLen(leftCompact)+compactCostLen <= innerWidth {
			leftSide = leftCompact
			costBadge = compactCost
			buyBadge = ""
		} else {
			leftSide = leftCompact
			costBadge = compactCost
		}

		leftPlusCost := leftSide + costBadge
		used := renderer.VisibleLen(leftPlusCost)
		curBuyLen := renderer.VisibleLen(buyBadge)

		var row string
		if buyBadge != "" && used+2+curBuyLen <= innerWidth {
			spaces := getSpaces(innerWidth - used - curBuyLen)
			row = leftPlusCost + spaces + buyBadge
		} else if buyBadge != "" && used+1+curBuyLen <= innerWidth {
			spaces := getSpaces(innerWidth - used - curBuyLen)
			row = leftPlusCost + spaces + buyBadge
		} else if buyBadge != "" && used+curBuyLen <= innerWidth {
			row = leftPlusCost + buyBadge
		} else if used <= innerWidth {
			row = leftPlusCost
		} else {
			row = renderer.TruncateVisible(leftPlusCost, innerWidth)
		}
		upgradeRows = append(upgradeRows, row)
	}

	upgradeCard := t.FrameBlock("🔨 Permanent Upgrades", upgradeRows, boxWidth, len(upgradeRows)+2, t.GoldBold)
	for _, l := range upgradeCard {
		sb.WriteLine(t.formatTextCenter(l, termWidth))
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
	ticketCostBadge := t.TicketBold.Sprintf("1 🎟️ (%d)", pSnap.Ticket)

	ticketLine1 := fmt.Sprintf("%s %s %s %s %s %s",
		ticketKeyBadge,
		t.TextBold.Sprint("Roll Ticket"),
		t.Pipe,
		ticketCostBadge,
		t.Pipe,
		bonusDesc,
	)
	ticketLine2 := t.AltText.Sprint("1-5 Upgrades (5 is rare)")

	ticketCard := t.FrameBlock("🎟️ Lucky Ticket Redemption", []string{ticketLine1, ticketLine2}, boxWidth, 4, t.GoldBold)
	for _, l := range ticketCard {
		sb.WriteLine(t.formatTextCenter(l, termWidth))
	}

	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(upgradeMenuKeys, upgradeMenuLabels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))

	if statusMsg != "" {
		sb.WriteLine(t.FormatStatusMessage(statusMsg, termWidth))
	} else {
		sb.WriteLine(t.formatTextCenter(t.Hint.Sprint("Enter 1-9 to buy upgrade, [R] to roll ticket, [↑/↓] select, [→] buy, or [Esc] Back to Logs"), termWidth))
	}
	sb.WriteString(t.inputFormatter(">>"))

	return strings.TrimRight(sb.String(), "\r\n")
}
