// Package ui provides ANSI color theming, styled layout building, responsive badge packing,
// modular stacked log viewer blocks, and menu formatters for the sneedBot terminal user interface.
package ui

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/fatih/color"

	"sneeder/pkg/enemy"
	"sneeder/pkg/player"
	"sneeder/pkg/renderer"
	"sneeder/pkg/sorcery"
	"sneeder/pkg/visualizer"
	"sneeder/pkg/zone"
	"sneeder/resources"
)

var (
	seedEnemyCacheOnce sync.Once
	seedEnemyCache     *enemy.Cache

	// Static fallback zone enemy lists matching seeds/enemy.json to guarantee discovery
	// stats are always accurate even without filesystem reads.
	fallbackZoneEnemies = map[zone.ID][]string{
		zone.ProsperingGrounds: {"piglet", "bird", "snake", "hedgehog", "fox", "briar_boar", "golden_stag", "treasure_rat_prospering_grounds", "boss_meadow_colossus"},
		zone.Grasslands:        {"goblin_scout", "meadow_slime", "plains_stalker", "dire_wolf", "razorwing_harpy", "thunderhoof_stallion", "treasure_rat_grasslands", "boss_grasslands_zephyr_chieftain"},
		zone.Forest:            {"goblin_scout", "dire_wolf", "thorn_weaver", "forest_bandit", "sprout_treant", "briar_stalker", "corrupted_dryad", "treasure_rat_forest", "boss_forest_ancient"},
		zone.Dungeon:           {"sprout_treant", "mire_leech", "cave_bat", "skeleton_warrior", "stone_golem", "cursed_templar", "treasure_rat_dungeon", "boss_dungeon_crypt_lord"},
		zone.Arena:             {"stone_golem", "pit_fighter", "arena_gladiator", "war_hound", "crimson_executioner", "arena_champion", "treasure_rat_arena", "boss_arena_ignis"},
		zone.CosmosCanyon:      {"undead_villager", "mean_ghost", "specter", "basilisk", "risen_golem", "starlight_valkyrie", "treasure_rat_cosmos_canyon", "boss_canyon_stellar_drake"},
		zone.PolarDesert:       {"dune_dingo", "snow_fox", "ice_wolf", "retired_saluki", "forsaken_bandit", "frostbite_mammoth", "treasure_rat_polar_desert", "boss_polar_sovereign"},
		zone.CoralJungle:       {"sea_horse", "sea_pig", "sea_cow", "sea_lion", "october", "reef_leviathan", "treasure_rat_coral_jungle", "boss_coral_abyssal_kraken"},
		zone.SusurrousCave:     {"whispering_cultist", "void_acolyte", "wizard", "sage_enjoyer", "stolas_disciple", "eldritch_arbiter", "treasure_rat_susurrous_cave", "boss_susurrous_archmage"},
	}
)

func getSeedEnemyCache() *enemy.Cache {
	seedEnemyCacheOnce.Do(func() {
		if ec, err := enemy.LoadFromFS(resources.Seeds, "seeds/enemy.json"); err == nil {
			seedEnemyCache = ec
		}
	})
	return seedEnemyCache
}

// GetZoneEnemyDiscovery returns the count of discovered enemies, total enemy species,
// and percentage discovered for a specific zone.
func GetZoneEnemyDiscovery(zID zone.ID, enemyDefeats map[string]int64, optCache ...*enemy.Cache) (discovered int, total int, pct float64) {
	var ec *enemy.Cache
	if len(optCache) > 0 && optCache[0] != nil {
		ec = optCache[0]
	}
	if ec == nil {
		ec = getSeedEnemyCache()
	}

	if ec != nil {
		zoneEnemies := ec.GetByZone(zID)
		total = len(zoneEnemies)
		for _, e := range zoneEnemies {
			if enemyDefeats != nil && enemyDefeats[e.ID] > 0 {
				discovered++
			}
		}
	} else if list, ok := fallbackZoneEnemies[zID]; ok {
		total = len(list)
		for _, id := range list {
			if enemyDefeats != nil && enemyDefeats[id] > 0 {
				discovered++
			}
		}
	}

	if total > 0 {
		pct = (float64(discovered) / float64(total)) * 100.0
	}
	return discovered, total, pct
}

// renderProgressBar renders a styled visual gauge like [████████░░░░] of target length.
func (t *Theme) renderProgressBar(pct float64, barWidth int, filledColor *color.Color, emptyColor *color.Color) string {
	if barWidth <= 0 {
		return ""
	}
	pct = max(0.0, min(1.0, pct))
	filledCount := int(math.Round(pct * float64(barWidth)))
	emptyCount := barWidth - filledCount
	if filledCount < 0 {
		filledCount = 0
	}
	if emptyCount < 0 {
		emptyCount = 0
	}
	var filled, empty string
	if filledCount < len(filledBarCache) {
		filled = filledBarCache[filledCount]
	} else {
		filled = strings.Repeat("█", filledCount)
	}
	if emptyCount < len(emptyBarCache) {
		empty = emptyBarCache[emptyCount]
	} else {
		empty = strings.Repeat("░", emptyCount)
	}
	return filledColor.Sprint(filled) + emptyColor.Sprint(empty)
}

// FrameBlock frames a titled card with neat borders, centering the title and padding each inner line to targetWidth.
// An optional border color can be passed to give specific menus unique box border styling.
func (t *Theme) FrameBlock(title string, lines []string, targetWidth int, height int, borderClr ...*color.Color) []string {
	bColor := t.Text
	if len(borderClr) > 0 && borderClr[0] != nil {
		bColor = borderClr[0]
	}

	if targetWidth < 12 {
		targetWidth = 12
	}
	innerWidth := targetWidth - 4
	if innerWidth < 1 {
		innerWidth = 1
	}

	// Flatten any multi-line elements defensively only if embedded newlines are present
	hasNewline := false
	for _, l := range lines {
		if strings.Contains(l, "\n") {
			hasNewline = true
			break
		}
	}
	if hasNewline {
		var flatLines []string
		for _, l := range lines {
			if strings.Contains(l, "\n") {
				parts := strings.Split(l, "\n")
				flatLines = append(flatLines, parts...)
			} else {
				flatLines = append(flatLines, l)
			}
		}
		lines = flatLines
	}

	// Header: ┌── Title ──┐ (centered)
	if renderer.VS16EmojiWidth() == 1 || renderer.ExtAEmojiWidth() == 1 {
		for _, prefix := range []string{"🎟️ ", "⚔️ ", "⛏️ ", "🗡️ ", "❤️ ", "👁️ ", "🏖️ ", "🗺️ ", "🌪️ ", "☄️ ", "🎖️ ", "⚠️ ", "🎛️ ", "🪙 ", "🪨 "} {
			if strings.HasPrefix(title, prefix) {
				title = prefix[:len(prefix)-1] + "  " + title[len(prefix):]
				break
			}
		}
	}
	titleVisible := renderer.VisibleLen(title)
	if titleVisible > targetWidth-6 {
		title = renderer.TruncateVisible(title, max(1, targetWidth-6))
		titleVisible = renderer.VisibleLen(title)
	}
	totalDashes := max(0, targetWidth-titleVisible-4)
	leftDashes := totalDashes / 2
	rightDashes := totalDashes - leftDashes
	topBorder := bColor.Sprint("┌") + bColor.Sprint(getDashes(leftDashes)) + " " + title + " " + bColor.Sprint(getDashes(rightDashes)) + bColor.Sprint("┐")

	// Inner content
	contentHeight := max(max(1, height-2), len(lines))
	res := make([]string, 0, contentHeight+2)
	res = append(res, topBorder)

	leftBorder := bColor.Sprint("│ ")
	rightBorder := bColor.Sprint(" │")

	for i := 0; i < contentHeight; i++ {
		var content string
		if i < len(lines) {
			content = lines[i]
		}
		visLen := renderer.VisibleLen(content)
		if visLen > innerWidth {
			content = renderer.TruncateVisible(content, innerWidth)
			visLen = renderer.VisibleLen(content)
		}
		padding := getSpaces(innerWidth - visLen)
		res = append(res, leftBorder+content+padding+rightBorder)
	}

	// Bottom: └──────────────────────┘
	bottomBorder := bColor.Sprint("└") + bColor.Sprint(getDashes(targetWidth-2)) + bColor.Sprint("┘")
	res = append(res, bottomBorder)

	return res
}

// RenderBarsBlock generates the content lines for the Vitality & Combat Bars block.
func (t *Theme) RenderBarsBlock(innerWidth int, pSnap player.Snapshot, activeEnemy *enemy.Snapshot) []string {
	barWidth := max(5, min(12, (innerWidth-20)/2))

	// 1. Player HP
	maxHP := max(int64(1), pSnap.MaxHP)
	hpPct := float64(pSnap.HP) / float64(maxHP)
	var hpColor *color.Color
	if hpPct > 0.5 {
		hpColor = t.GreenBold
	} else if hpPct > 0.25 {
		hpColor = t.YellowBold
	} else {
		hpColor = t.RedBold
	}
	hpGauge := t.renderProgressBar(hpPct, barWidth, hpColor, t.Grey)
	lvlBadge := t.TextBold.Sprintf("Lvl %d", pSnap.Level)

	hpFull := fmt.Sprintf("%s • HP: [%s] %d/%d (%d%%)", lvlBadge, hpGauge, pSnap.HP, maxHP, int(hpPct*100))
	hpCompactNum := fmt.Sprintf("%s • HP: [%s] %s/%s (%d%%)", lvlBadge, hpGauge, renderer.FormatCompactNumber(pSnap.HP), renderer.FormatCompactNumber(maxHP), int(hpPct*100))
	hpNoPct := fmt.Sprintf("%s • HP: [%s] %d/%d", lvlBadge, hpGauge, pSnap.HP, maxHP)
	hpCompactNoPct := fmt.Sprintf("%s • HP: [%s] %s/%s", lvlBadge, hpGauge, renderer.FormatCompactNumber(pSnap.HP), renderer.FormatCompactNumber(maxHP))

	var hpText string
	if renderer.VisibleLen(hpFull) <= innerWidth {
		hpText = hpFull
	} else if renderer.VisibleLen(hpCompactNum) <= innerWidth {
		hpText = hpCompactNum
	} else if renderer.VisibleLen(hpNoPct) <= innerWidth {
		hpText = hpNoPct
	} else {
		hpText = hpCompactNoPct
	}

	// 2. Player XP
	reqXP := int64(player.RequiredXP(pSnap.Level))
	xpPct := float64(pSnap.XP) / float64(max(int64(1), reqXP))
	xpGauge := t.renderProgressBar(xpPct, barWidth, t.LightPurpleBold, t.Grey)

	xpFull := fmt.Sprintf("XP: [%s] %d/%d (%d%%)", xpGauge, int64(pSnap.XP), reqXP, int(xpPct*100))
	xpCompactNum := fmt.Sprintf("XP: [%s] %s/%s (%d%%)", xpGauge, renderer.FormatCompactNumber(int64(pSnap.XP)), renderer.FormatCompactNumber(reqXP), int(xpPct*100))
	xpNoPct := fmt.Sprintf("XP: [%s] %d/%d", xpGauge, int64(pSnap.XP), reqXP)
	xpCompactNoPct := fmt.Sprintf("XP: [%s] %s/%s", xpGauge, renderer.FormatCompactNumber(int64(pSnap.XP)), renderer.FormatCompactNumber(reqXP))

	var xpText string
	if renderer.VisibleLen(xpFull) <= innerWidth {
		xpText = xpFull
	} else if renderer.VisibleLen(xpCompactNum) <= innerWidth {
		xpText = xpCompactNum
	} else if renderer.VisibleLen(xpNoPct) <= innerWidth {
		xpText = xpNoPct
	} else {
		xpText = xpCompactNoPct
	}

	// 3. Enemy HP / Status
	var foeText string
	if activeEnemy != nil && activeEnemy.CurrentHP > 0 {
		eMaxHP := max(int64(1), activeEnemy.MaxHP)
		ePct := float64(activeEnemy.CurrentHP) / float64(eMaxHP)
		ePctInt := int(ePct * 100)

		foePrefix := fmt.Sprintf("Foe: %s ", t.MonsterBold.Sprint(activeEnemy.Name))
		prefixLen := renderer.VisibleLen(foePrefix)

		// Suffix options from most detailed to most compact
		suffixPct := fmt.Sprintf(" %d/%d (%d%%)", activeEnemy.CurrentHP, eMaxHP, ePctInt)
		suffixPctComp := fmt.Sprintf(" %s/%s (%d%%)", renderer.FormatCompactNumber(activeEnemy.CurrentHP), renderer.FormatCompactNumber(eMaxHP), ePctInt)
		suffixShort := fmt.Sprintf(" %d/%d", activeEnemy.CurrentHP, eMaxHP)
		suffixShortComp := fmt.Sprintf(" %s/%s", renderer.FormatCompactNumber(activeEnemy.CurrentHP), renderer.FormatCompactNumber(eMaxHP))

		neededPct := prefixLen + 2 + renderer.VisibleLen(suffixPct)
		neededPctComp := prefixLen + 2 + renderer.VisibleLen(suffixPctComp)
		neededShort := prefixLen + 2 + renderer.VisibleLen(suffixShort)
		neededShortComp := prefixLen + 2 + renderer.VisibleLen(suffixShortComp)

		if innerWidth >= 34 && neededPct+3 <= innerWidth {
			foeBarWidth := min(barWidth, innerWidth-neededPct)
			eGauge := t.renderProgressBar(ePct, foeBarWidth, t.MonsterBold, t.Grey)
			foeText = fmt.Sprintf("Foe: %s [%s]%s", t.MonsterBold.Sprint(activeEnemy.Name), eGauge, suffixPct)
		} else if innerWidth >= 32 && neededPctComp+3 <= innerWidth {
			foeBarWidth := min(barWidth, innerWidth-neededPctComp)
			eGauge := t.renderProgressBar(ePct, foeBarWidth, t.MonsterBold, t.Grey)
			foeText = fmt.Sprintf("Foe: %s [%s]%s", t.MonsterBold.Sprint(activeEnemy.Name), eGauge, suffixPctComp)
		} else if neededShort+3 <= innerWidth {
			foeBarWidth := min(barWidth, innerWidth-neededShort)
			eGauge := t.renderProgressBar(ePct, foeBarWidth, t.MonsterBold, t.Grey)
			foeText = fmt.Sprintf("Foe: %s [%s]%s", t.MonsterBold.Sprint(activeEnemy.Name), eGauge, suffixShort)
		} else if neededShortComp+3 <= innerWidth {
			foeBarWidth := min(barWidth, innerWidth-neededShortComp)
			eGauge := t.renderProgressBar(ePct, foeBarWidth, t.MonsterBold, t.Grey)
			foeText = fmt.Sprintf("Foe: %s [%s]%s", t.MonsterBold.Sprint(activeEnemy.Name), eGauge, suffixShortComp)
		} else {
			// Very narrow width or very long enemy name: truncate enemy name to preserve bar and HP values
			shortLen := renderer.VisibleLen(suffixShortComp)
			maxNameLen := max(4, innerWidth-5-2-3-shortLen) // "Foe: " (5) + "[]" (2) + bar (3) + suffix
			truncatedName := renderer.TruncateVisible(activeEnemy.Name, maxNameLen)
			prefixTrunc := fmt.Sprintf("Foe: %s ", t.MonsterBold.Sprint(truncatedName))
			foeBarWidth := max(3, innerWidth-renderer.VisibleLen(prefixTrunc)-2-shortLen)
			eGauge := t.renderProgressBar(ePct, foeBarWidth, t.MonsterBold, t.Grey)
			foeText = fmt.Sprintf("%s[%s]%s", prefixTrunc, eGauge, suffixShortComp)
		}
	} else {
		if innerWidth < 34 {
			foeText = t.Hint.Sprint("Foe: ⚔️ Awaiting next encounter")
		} else {
			foeText = t.Hint.Sprint("Foe: ⚔️ Awaiting next encounter...")
		}
	}

	return []string{hpText, xpText, foeText}
}

// RenderLocationBlock generates the content lines for the Location & Zone Mastery block.
func (t *Theme) RenderLocationBlock(innerWidth int, pSnap player.Snapshot) []string {
	zInfo, _ := zone.GetZoneInfo(pSnap.CurrentZone)
	zName := zInfo.Name
	if zName == "" {
		zName = pSnap.CurrentZone.String()
	}

	discovered, total, pct := GetZoneEnemyDiscovery(pSnap.CurrentZone, pSnap.Meta.EnemyDefeats, t.EnemyCache)

	var discTag string
	if discovered == total && total > 0 {
		discTag = t.GoldBold.Sprintf("%d/%d 100%%", discovered, total)
	} else if discovered > 0 {
		discTag = t.Success.Sprintf("%d/%d %.0f%%", discovered, total, pct)
	} else {
		discTag = t.Hint.Sprintf("%d/%d 0%%", discovered, total)
	}

	var line1 string
	if innerWidth < 34 {
		if discovered == total && total > 0 {
			line1 = fmt.Sprintf("Zone: %s (%s)", t.TextBold.Sprint(zName), t.GoldBold.Sprintf("%d/%d", discovered, total))
		} else {
			line1 = fmt.Sprintf("Zone: %s (%d/%d)", t.TextBold.Sprint(zName), discovered, total)
		}
	} else {
		line1 = fmt.Sprintf("Zone: %s (%s)", t.TextBold.Sprint(zName), discTag)
	}

	zm := pSnap.GetZoneProgress(pSnap.CurrentZone)
	buffPct := player.ZoneBonusPercent(zm.Level) * 100.0
	var line2 string
	if innerWidth < 38 {
		line2 = fmt.Sprintf("Mastery: %s (+%.1f%% Buff)", t.GoldBold.Sprintf("Lvl %d/99", zm.Level), buffPct)
	} else {
		line2 = fmt.Sprintf("Mastery: %s (+%.1f%% XP & Drops)", t.GoldBold.Sprintf("Level %d/99", zm.Level), buffPct)
	}

	barWidth := max(5, min(14, (innerWidth-22)/2))
	reqXP := int64(player.RequiredZoneXP(zm.Level))
	zmPct := 0.0
	if reqXP > 0 {
		zmPct = zm.XP / float64(reqXP)
	}
	zmGauge := t.renderProgressBar(zmPct, barWidth, t.GoldBold, t.Grey)

	// Boss Pity Danger indicator (Green < 100, Yellow 100-199, Red >= 200)
	pity := zm.BossPityCount
	if pity < 0 {
		pity = 0
	}
	pityCap := player.BossPityThreshold
	dangerIcon := "🟢"
	dangerLabel := "Low"
	dangerColor := t.GreenBold
	if pity >= 200 {
		dangerIcon = "🔴"
		dangerColor = t.RedBold
		if pity >= pityCap {
			dangerLabel = "MAX"
		} else {
			dangerLabel = "High"
		}
	} else if pity >= 100 {
		dangerIcon = "🟡"
		dangerLabel = "Mid"
		dangerColor = t.YellowBold
	}

	pityVal := dangerColor.Sprintf("%d/%d", pity, pityCap)
	pityLabelVal := dangerColor.Sprintf("%s %d/%d", dangerLabel, pity, pityCap)
	pctVal := int(zmPct * 100)

	// Pick the richest Line 3 format that fits cleanly within innerWidth
	compactBar := t.renderProgressBar(zmPct, max(3, min(6, barWidth)), t.GoldBold, t.Grey)
	tinyBar := t.renderProgressBar(zmPct, 3, t.GoldBold, t.Grey)
	candidates := []string{
		fmt.Sprintf("Prog: [%s] %d/%d (%d%%) • Danger: %s %s", zmGauge, int64(zm.XP), reqXP, pctVal, dangerIcon, pityLabelVal),
		fmt.Sprintf("Prog: [%s] %s/%s • Danger: %s %s", compactBar, renderer.FormatCompactNumber(int64(zm.XP)), renderer.FormatCompactNumber(reqXP), dangerIcon, pityVal),
		fmt.Sprintf("Prog: [%s] %d%% • Danger: %s %s", tinyBar, pctVal, dangerIcon, pityVal),
		fmt.Sprintf("Prog: [%s] %d%% • %s %s", tinyBar, pctVal, dangerIcon, pityVal),
	}
	line3 := candidates[len(candidates)-1]
	for _, cand := range candidates {
		if renderer.VisibleLen(cand) <= innerWidth {
			line3 = cand
			break
		}
	}

	return []string{line1, line2, line3}
}

// formatAchievementDisplayName returns a clean, recognizable name that fits within maxW,
// preferring natural abbreviations over arbitrary mid-word character truncation.
func formatAchievementDisplayName(name string, maxW int) string {
	if renderer.VisibleLen(name) <= maxW {
		return name
	}
	abbrevs := map[string][]string{
		"Master Artisan":   {"M. Artisan", "Artisan"},
		"Titan's Vigor":    {"Titan Vigor", "Titan's Vig.", "Titan"},
		"Grand Devastator": {"G. Devastator", "Devastator"},
		"Iron Prospector":  {"Iron Prosp.", "Prospector"},
		"Silver Merchant":  {"Silver Merc.", "Merchant"},
		"Bestiary Scholar": {"Bestiary Sch.", "Scholar"},
	}
	if candidates, ok := abbrevs[name]; ok {
		for _, cand := range candidates {
			if renderer.VisibleLen(cand) <= maxW {
				return cand
			}
		}
	}
	return renderer.TruncateVisible(name, maxW)
}

// RenderAchievementsBlock generates content lines for the Closest Achievements block.
func (t *Theme) RenderAchievementsBlock(innerWidth int, pSnap player.Snapshot) []string {
	statuses := pSnap.Achievements
	if len(statuses) == 0 {
		statuses, _ = player.EvaluateAchievements(pSnap.Meta, pSnap)
	}

	type achCandidate struct {
		name     string
		icon     string
		nextLvl  int
		pct      float64
		buffDesc string
	}

	var candidates []achCandidate
	for _, st := range statuses {
		if st.CurrentLevel >= st.MaxLevel {
			continue
		}
		candidates = append(candidates, achCandidate{
			name:     st.Name,
			icon:     st.Icon,
			nextLvl:  st.CurrentLevel + 1,
			pct:      st.ProgressPct,
			buffDesc: st.BuffDesc,
		})
	}

	slices.SortFunc(candidates, func(a, b achCandidate) int {
		if a.pct > b.pct {
			return -1
		} else if a.pct < b.pct {
			return 1
		}
		return 0
	})

	useFullSuffix := innerWidth >= 38
	suffixLen := 14 // " 100% (Lvl 99)" is 14 cells
	if !useFullSuffix {
		suffixLen = 9 // " 100% L99" is 9 cells
	}

	// Non-name non-bar cells:
	// Icon (2) + Space (1) + Space+[ (2) + ] (1) + suffixLen
	nonNameBar := 6 + suffixLen
	available := innerWidth - nonNameBar

	// Allocate space between name (max 16) and bar (min 5, max 12)
	nameWidth := min(16, max(11, available-8))
	barWidth := min(12, max(5, available-nameWidth))

	// Rebalance if extra columns remain
	if rem := innerWidth - (nonNameBar + nameWidth + barWidth); rem > 0 {
		if nameWidth < 16 {
			add := min(rem, 16-nameWidth)
			nameWidth += add
			rem -= add
		}
		if rem > 0 && barWidth < 12 {
			barWidth = min(12, barWidth+rem)
		}
	}

	var lines []string
	for i := 0; i < 3 && i < len(candidates); i++ {
		c := candidates[i]
		gauge := t.renderProgressBar(c.pct, barWidth, t.YellowBold, t.Grey)

		// Icon alignment: ensure 1-cell VS-16 symbols (e.g. ❤️, ⚔️, ⛏️, 🎟️) have trailing padding in 1-cell terminals
		dispIcon := c.icon
		if renderer.VS16EmojiWidth() == 1 && renderer.VisibleLen(dispIcon) == 1 {
			dispIcon += " "
		}

		nameStr := formatAchievementDisplayName(c.name, nameWidth)
		var line string
		if !useFullSuffix {
			line = fmt.Sprintf("%s %s [%s] %d%% L%d",
				dispIcon,
				t.TextBold.Sprint(padRight(nameStr, nameWidth)),
				gauge,
				int(c.pct*100),
				c.nextLvl,
			)
		} else {
			line = fmt.Sprintf("%s %s [%s] %d%% (Lvl %d)",
				dispIcon,
				t.TextBold.Sprint(padRight(nameStr, nameWidth)),
				gauge,
				int(c.pct*100),
				c.nextLvl,
			)
		}
		lines = append(lines, line)
	}

	if len(lines) == 0 {
		lines = []string{
			t.GoldBold.Sprint("★ All Achievements Maxed!"),
			t.Hint.Sprint("Permanent statistical mastery achieved."),
			t.Hint.Sprint("Congratulations, Legend!"),
		}
	}

	for len(lines) < 3 {
		lines = append(lines, "")
	}

	return lines
}

// RenderSessionBlock generates content lines for the Current Session Overview block.
func (t *Theme) RenderSessionBlock(innerWidth int, pSnap player.Snapshot, sess player.SessionStats) []string {
	duration := time.Duration(0)
	if !sess.StartTime.IsZero() {
		duration = time.Since(sess.StartTime)
	}
	mins := int(duration.Minutes())
	secs := int(duration.Seconds()) % 60
	hours := mins / 60
	mins %= 60

	timeStr := fmt.Sprintf("%02dm %02ds", mins, secs)
	if hours > 0 {
		timeStr = fmt.Sprintf("%dh %02dm", hours, mins)
	}

	var line1 string
	if innerWidth < 38 {
		line1 = fmt.Sprintf("%s  •  Slain: %s  •  Falls: %s",
			t.TextBold.Sprint(timeStr),
			t.Combat.Sprintf("%d", sess.EnemyDefeats),
			t.Error.Sprintf("%d", sess.PlayerDefeats),
		)
	} else {
		line1 = fmt.Sprintf("Time: %s  •  Slain: %s  •  Falls: %s",
			t.TextBold.Sprint(timeStr),
			t.Combat.Sprintf("%d", sess.EnemyDefeats),
			t.Error.Sprintf("%d", sess.PlayerDefeats),
		)
	}

	var line2 string
	ironIcon := padIcon("⛏️")
	silverIcon := padIcon("🪙")
	goldIcon := padIcon("👑")
	ticketIcon := padIcon("🎟️")

	ironLoot := t.IronBold.Sprintf("%s%d", ironIcon, sess.IronGained)
	silverLoot := t.SilverBold.Sprintf("%s%d", silverIcon, sess.SilverGained)
	goldLoot := t.GoldBold.Sprintf("%s%d", goldIcon, sess.GoldGained)
	ticketLoot := t.TicketBold.Sprintf("%s%d", ticketIcon, sess.TicketsGained)

	ironLootComp := t.IronBold.Sprintf("%s%s", ironIcon, renderer.FormatCompactNumber(sess.IronGained))
	silverLootComp := t.SilverBold.Sprintf("%s%s", silverIcon, renderer.FormatCompactNumber(sess.SilverGained))
	goldLootComp := t.GoldBold.Sprintf("%s%s", goldIcon, renderer.FormatCompactNumber(sess.GoldGained))
	ticketLootComp := t.TicketBold.Sprintf("%s%s", ticketIcon, renderer.FormatCompactNumber(sess.TicketsGained))

	var fullItems, compItems []string
	fullItems = append(fullItems, ironLoot, silverLoot, goldLoot, ticketLoot)
	compItems = append(compItems, ironLootComp, silverLootComp, goldLootComp, ticketLootComp)

	if sess.NightCrystalsGained > 0 {
		crystIcon := padIcon("🔮")
		fullItems = append(fullItems, t.PurpleBold.Sprintf("%s%d", crystIcon, sess.NightCrystalsGained))
		compItems = append(compItems, t.PurpleBold.Sprintf("%s%s", crystIcon, renderer.FormatCompactNumber(sess.NightCrystalsGained)))
	}
	if sess.CompanionCrystalsGained > 0 {
		compCrystIcon := padIcon("💎")
		fullItems = append(fullItems, t.PetBold.Sprintf("%s%d", compCrystIcon, sess.CompanionCrystalsGained))
		compItems = append(compItems, t.PetBold.Sprintf("%s%s", compCrystIcon, renderer.FormatCompactNumber(sess.CompanionCrystalsGained)))
	}

	line2Full := "Loot: " + strings.Join(fullItems, "  ")
	line2Tight := "Loot: " + strings.Join(fullItems, " ")
	line2Comp := "Loot: " + strings.Join(compItems, "  ")
	line2TightComp := "Loot: " + strings.Join(compItems, " ")

	if renderer.VisibleLen(line2Full) <= innerWidth {
		line2 = line2Full
	} else if renderer.VisibleLen(line2Tight) <= innerWidth {
		line2 = line2Tight
	} else if renderer.VisibleLen(line2Comp) <= innerWidth {
		line2 = line2Comp
	} else {
		line2 = line2TightComp
	}

	petName := ""
	if pSnap.Pet != nil && pSnap.Pet.Name != "" {
		petName = pSnap.Pet.Name
	} else if pSnap.EquippedPet != "" {
		words := strings.Split(pSnap.EquippedPet, "_")
		for i, w := range words {
			if len(w) > 0 {
				words[i] = strings.ToUpper(w[:1]) + strings.ToLower(w[1:])
			}
		}
		petName = strings.Join(words, " ")
	}

	xpFull := fmt.Sprintf("XP Gained: %s", t.XPBold.Sprintf("+%.0f", sess.XPGained))
	xpShort := fmt.Sprintf("XP: %s", t.XPBold.Sprintf("+%.0f", sess.XPGained))
	xpComp := fmt.Sprintf("XP: %s", t.XPBold.Sprintf("+%s", renderer.FormatCompactNumberFloat(sess.XPGained)))

	petStatus := ""
	if petName != "" {
		petStatus = fmt.Sprintf(" • Pet: %s", t.PetBold.Sprint(petName))
	}

	var xpStr string
	if renderer.VisibleLen(xpFull+petStatus) <= innerWidth {
		xpStr = xpFull
	} else if renderer.VisibleLen(xpShort+petStatus) <= innerWidth {
		xpStr = xpShort
	} else {
		xpStr = xpComp
	}
	line3 := xpStr + petStatus

	return []string{line1, line2, line3}
}

// RenderResourcesBlock generates content lines for the Total Resources block.
func (t *Theme) RenderResourcesBlock(innerWidth int, pSnap player.Snapshot) []string {
	ironIcon := padIcon("⛏️")
	silverIcon := padIcon("🪙")
	goldIcon := padIcon("👑")
	ticketIcon := padIcon("🎟️")
	crystIcon := padIcon("🔮")

	ironNum := pSnap.Iron
	silverNum := pSnap.Silver
	goldNum := pSnap.Gold
	ticketNum := pSnap.Ticket
	crystNum := pSnap.NightCrystal
	hasPrestige := pSnap.HasPrestigeUnlocked() || crystNum > 0

	ironComp := renderer.FormatCompactNumber(ironNum)
	silverComp := renderer.FormatCompactNumber(silverNum)
	goldComp := renderer.FormatCompactNumber(goldNum)
	ticketComp := renderer.FormatCompactNumber(ticketNum)
	crystComp := renderer.FormatCompactNumber(crystNum)

	// Line 1: Iron & Silver progressive fallback
	l1FullWide := fmt.Sprintf("%s    •    %s", t.IronBold.Sprintf("%s%d Iron", ironIcon, ironNum), t.SilverBold.Sprintf("%s%d Silver", silverIcon, silverNum))
	l1FullTight := fmt.Sprintf("%s   %s", t.IronBold.Sprintf("%s%d Iron", ironIcon, ironNum), t.SilverBold.Sprintf("%s%d Silver", silverIcon, silverNum))
	l1CompWide := fmt.Sprintf("%s    •    %s", t.IronBold.Sprintf("%s%s Iron", ironIcon, ironComp), t.SilverBold.Sprintf("%s%s Silver", silverIcon, silverComp))
	l1CompTight := fmt.Sprintf("%s   %s", t.IronBold.Sprintf("%s%s Iron", ironIcon, ironComp), t.SilverBold.Sprintf("%s%s Silver", silverIcon, silverComp))
	l1NoWordsWide := fmt.Sprintf("%s    •    %s", t.IronBold.Sprintf("%s%s", ironIcon, ironComp), t.SilverBold.Sprintf("%s%s", silverIcon, silverComp))
	l1NoWordsTight := fmt.Sprintf("%s   %s", t.IronBold.Sprintf("%s%s", ironIcon, ironComp), t.SilverBold.Sprintf("%s%s", silverIcon, silverComp))

	var line1 string
	if renderer.VisibleLen(l1FullWide) <= innerWidth {
		line1 = l1FullWide
	} else if renderer.VisibleLen(l1FullTight) <= innerWidth {
		line1 = l1FullTight
	} else if renderer.VisibleLen(l1CompWide) <= innerWidth {
		line1 = l1CompWide
	} else if renderer.VisibleLen(l1CompTight) <= innerWidth {
		line1 = l1CompTight
	} else if renderer.VisibleLen(l1NoWordsWide) <= innerWidth {
		line1 = l1NoWordsWide
	} else {
		line1 = l1NoWordsTight
	}

	// Line 2: Gold, Tickets, Companion Crystals & optional Night Crystals progressive fallback
	compIcon := padIcon("💎")
	compNum := pSnap.CompanionCrystal
	compComp := renderer.FormatCompactNumber(compNum)

	var l2FullItems, l2CompItems, l2NoWordsItems []string
	l2FullItems = append(l2FullItems, t.GoldBold.Sprintf("%s%d Gold", goldIcon, goldNum), t.TicketBold.Sprintf("%s%d Tickets", ticketIcon, ticketNum))
	l2CompItems = append(l2CompItems, t.GoldBold.Sprintf("%s%s Gold", goldIcon, goldComp), t.TicketBold.Sprintf("%s%s Tickets", ticketIcon, ticketComp))
	l2NoWordsItems = append(l2NoWordsItems, t.GoldBold.Sprintf("%s%s", goldIcon, goldComp), t.TicketBold.Sprintf("%s%s", ticketIcon, ticketComp))

	if compNum > 0 {
		l2FullItems = append(l2FullItems, t.PetBold.Sprintf("%s%d Crystals", compIcon, compNum))
		l2CompItems = append(l2CompItems, t.PetBold.Sprintf("%s%s Crystals", compIcon, compComp))
		l2NoWordsItems = append(l2NoWordsItems, t.PetBold.Sprintf("%s%s", compIcon, compComp))
	}
	if hasPrestige {
		l2FullItems = append(l2FullItems, t.PurpleBold.Sprintf("%s%d Crystals", crystIcon, crystNum))
		l2CompItems = append(l2CompItems, t.PurpleBold.Sprintf("%s%s Crystals", crystIcon, crystComp))
		l2NoWordsItems = append(l2NoWordsItems, t.PurpleBold.Sprintf("%s%s", crystIcon, crystComp))
	}

	sepWide := "   •   "
	sepTight := "  "
	if len(l2FullItems) == 2 {
		sepWide = "    •    "
		sepTight = "   "
	}

	l2FullWide := strings.Join(l2FullItems, sepWide)
	l2FullTight := strings.Join(l2FullItems, sepTight)
	l2CompWide := strings.Join(l2CompItems, sepWide)
	l2CompTight := strings.Join(l2CompItems, sepTight)
	l2NoWordsWide := strings.Join(l2NoWordsItems, sepWide)
	l2NoWordsTight := strings.Join(l2NoWordsItems, sepTight)

	var line2 string
	if renderer.VisibleLen(l2FullWide) <= innerWidth {
		line2 = l2FullWide
	} else if renderer.VisibleLen(l2FullTight) <= innerWidth {
		line2 = l2FullTight
	} else if renderer.VisibleLen(l2CompWide) <= innerWidth {
		line2 = l2CompWide
	} else if renderer.VisibleLen(l2CompTight) <= innerWidth {
		line2 = l2CompTight
	} else if renderer.VisibleLen(l2NoWordsWide) <= innerWidth {
		line2 = l2NoWordsWide
	} else {
		line2 = l2NoWordsTight
	}

	// Line 3: Gems or Lifetime Iron
	var line3 string
	gemsTotal := pSnap.Gems.Total()
	if gemsTotal > 0 {
		windIcon := padIcon("🌪️")
		gemsFull := fmt.Sprintf("Gems: %s %s %s %s",
			t.GreenBold.Sprintf("🪨%d", pSnap.Gems.Earth),
			t.RedBold.Sprintf("🔥%d", pSnap.Gems.Fire),
			t.LightBlueBold.Sprintf("💧%d", pSnap.Gems.Water),
			t.YellowBold.Sprintf("%s%d", windIcon, pSnap.Gems.Wind),
		)
		gemsComp := fmt.Sprintf("Gems: %s %s %s %s",
			t.GreenBold.Sprintf("🪨%s", renderer.FormatCompactNumber(pSnap.Gems.Earth)),
			t.RedBold.Sprintf("🔥%s", renderer.FormatCompactNumber(pSnap.Gems.Fire)),
			t.LightBlueBold.Sprintf("💧%s", renderer.FormatCompactNumber(pSnap.Gems.Water)),
			t.YellowBold.Sprintf("%s%s", windIcon, renderer.FormatCompactNumber(pSnap.Gems.Wind)),
		)
		if renderer.VisibleLen(gemsFull) <= innerWidth {
			line3 = gemsFull
		} else {
			line3 = gemsComp
		}
	} else {
		lifeFull := t.Hint.Sprintf("Lifetime Iron Earned: %s%d", ironIcon, pSnap.Meta.IronGained)
		lifeShort := t.Hint.Sprintf("Lifetime Iron: %s%d", ironIcon, pSnap.Meta.IronGained)
		lifeComp := t.Hint.Sprintf("Lifetime Iron: %s%s", ironIcon, renderer.FormatCompactNumber(pSnap.Meta.IronGained))

		if renderer.VisibleLen(lifeFull) <= innerWidth {
			line3 = lifeFull
		} else if renderer.VisibleLen(lifeShort) <= innerWidth {
			line3 = lifeShort
		} else {
			line3 = lifeComp
		}
	}

	return []string{line1, line2, line3}
}

// ClosestUpgradeCandidate holds information about an upgrade for progress evaluation.
type ClosestUpgradeCandidate struct {
	Name         string
	Level        int
	MaxLevel     int
	Cost         player.UpgradeCost
	Pct          float64
	CanBuy       bool
	IsAbyssal    bool
	CrystalsCost int64
}

// FindClosestUpgrade evaluates all permanent upgrades and returns the one closest to purchase.
func FindClosestUpgrade(pSnap player.Snapshot) (ClosestUpgradeCandidate, bool) {
	type itemDef struct {
		name     string
		level    int
		maxLevel int
	}

	upgrades := []itemDef{
		{"Max Health", pSnap.Upgrades.MaxHP, player.MaxUpgradeLevel},
		{"Hit Damage", pSnap.Upgrades.Hit, player.MaxUpgradeLevel},
		{"Hit Chance", pSnap.Upgrades.HitChance, player.MaxUpgradeLevel},
		{"Attack Speed", pSnap.Upgrades.Speed, player.MaxUpgradeLevel},
		{"Crit Chance", pSnap.Upgrades.CritChance, player.MaxUpgradeLevel},
		{"Crit Damage", pSnap.Upgrades.CritDamage, player.MaxUpgradeLevel},
		{"Auto-Healer", pSnap.Upgrades.AutoHealer, player.MaxUpgradeLevel},
		{"Lifesteal", pSnap.Upgrades.Lifesteal, player.MaxUpgradeLevel},
		{"Double Hit", pSnap.Upgrades.DoubleHit, player.MaxUpgradeLevel},
		{"XP Scaling", pSnap.Upgrades.XPBonus, player.MaxUpgradeLevel},
		{"Spell Power", pSnap.Upgrades.SpellPower, player.MaxUpgradeLevel},
		{"Spell Vamp", pSnap.Upgrades.SpellVamp, player.MaxUpgradeLevel},
	}

	var best ClosestUpgradeCandidate
	hasBest := false

	for _, ug := range upgrades {
		if ug.level >= ug.maxLevel {
			continue
		}
		cost := player.CalculateUpgradeCost(ug.level)
		canBuy := pSnap.Iron >= cost.Iron &&
			pSnap.Silver >= cost.Silver &&
			pSnap.Gold >= cost.Gold &&
			pSnap.Ticket >= cost.Ticket

		var pct float64
		if canBuy {
			pct = 1.0
		} else {
			minRatio := 1.0
			if cost.Iron > 0 {
				r := float64(pSnap.Iron) / float64(cost.Iron)
				if r < minRatio {
					minRatio = r
				}
			}
			if cost.Silver > 0 {
				r := float64(pSnap.Silver) / float64(cost.Silver)
				if r < minRatio {
					minRatio = r
				}
			}
			if cost.Gold > 0 {
				r := float64(pSnap.Gold) / float64(cost.Gold)
				if r < minRatio {
					minRatio = r
				}
			}
			if cost.Ticket > 0 {
				r := float64(pSnap.Ticket) / float64(cost.Ticket)
				if r < minRatio {
					minRatio = r
				}
			}
			pct = math.Max(0.0, math.Min(0.99, minRatio))
		}

		c := ClosestUpgradeCandidate{
			Name:     ug.name,
			Level:    ug.level,
			MaxLevel: ug.maxLevel,
			Cost:     cost,
			Pct:      pct,
			CanBuy:   canBuy,
		}

		if !hasBest {
			best = c
			hasBest = true
			continue
		}

		better := false
		if c.CanBuy && !best.CanBuy {
			better = true
		} else if c.CanBuy && best.CanBuy {
			if c.Cost.Iron < best.Cost.Iron {
				better = true
			}
		} else if !c.CanBuy && !best.CanBuy {
			if c.Pct > best.Pct {
				better = true
			}
		}

		if better {
			best = c
		}
	}

	// Rollover to Abyssal Masteries when all core upgrades are maxed
	if !hasBest && pSnap.HasPrestigeUnlocked() {
		abyssalDefs := []struct {
			name  string
			level int
		}{
			{"Max Health", pSnap.Prestige.MaxHP},
			{"Hit Damage", pSnap.Prestige.Hit},
			{"Crit Damage", pSnap.Prestige.CritDamage},
			{"Auto-Healer", pSnap.Prestige.AutoHealer},
			{"Lifesteal", pSnap.Prestige.Lifesteal},
			{"Double Hit", pSnap.Prestige.DoubleHit},
			{"Attack Speed", pSnap.Prestige.Speed},
			{"XP Scaling", pSnap.Prestige.XPBonus},
			{"Spell Power", pSnap.Prestige.SpellPower},
			{"Spell Vamp", pSnap.Prestige.SpellVamp},
		}

		for _, ug := range abyssalDefs {
			cost := player.CalculatePrestigeUpgradeCost(ug.level)
			canBuy := pSnap.NightCrystal >= cost
			pct := 1.0
			if !canBuy && cost > 0 {
				pct = math.Max(0.0, math.Min(0.99, float64(pSnap.NightCrystal)/float64(cost)))
			}

			c := ClosestUpgradeCandidate{
				Name:         ug.name,
				Level:        ug.level,
				MaxLevel:     999999,
				Pct:          pct,
				CanBuy:       canBuy,
				IsAbyssal:    true,
				CrystalsCost: cost,
			}

			if !hasBest {
				best = c
				hasBest = true
				continue
			}

			better := false
			if c.CanBuy && !best.CanBuy {
				better = true
			} else if c.CanBuy && best.CanBuy {
				if c.CrystalsCost < best.CrystalsCost {
					better = true
				}
			} else if !c.CanBuy && !best.CanBuy {
				if c.Pct > best.Pct {
					better = true
				}
			}
			if better {
				best = c
			}
		}
	}

	return best, hasBest
}

// RenderClosestUpgradeBlock generates content lines for the Closest Upgrade block.
func (t *Theme) RenderClosestUpgradeBlock(innerWidth int, pSnap player.Snapshot) []string {
	best, ok := FindClosestUpgrade(pSnap)
	if !ok {
		return []string{
			t.GoldBold.Sprintf("%sAll Upgrades Maxed!", padIcon("★")),
			t.Hint.Sprint("Permanent power at 100% capacity."),
			t.Hint.Sprint("Legendary strength achieved."),
		}
	}

	if best.IsAbyssal {
		var line1 string
		if best.CanBuy {
			if innerWidth < 36 {
				line1 = fmt.Sprintf("Next: %s %s", t.PurpleBold.Sprintf("🔮 %s L%d", best.Name, best.Level+1), t.Success.Sprintf("%sREADY", padIcon("★")))
			} else {
				line1 = fmt.Sprintf("Next: %s  %s", t.PurpleBold.Sprintf("🔮 %s (Lvl %d)", best.Name, best.Level+1), t.Success.Sprintf("%sREADY TO BUY!", padIcon("★")))
			}
		} else {
			if innerWidth < 36 {
				line1 = fmt.Sprintf("Next: %s", t.PurpleBold.Sprintf("🔮 %s L%d", best.Name, best.Level+1))
			} else {
				line1 = fmt.Sprintf("Next: %s", t.PurpleBold.Sprintf("🔮 %s (Lvl %d)", best.Name, best.Level+1))
			}
		}

		barWidth := max(5, min(12, (innerWidth-22)/2))
		gaugeColor := t.PurpleBold
		if best.CanBuy {
			gaugeColor = t.GreenBold
		}
		gauge := t.renderProgressBar(best.Pct, barWidth, gaugeColor, t.Grey)
		line2 := fmt.Sprintf("Prog: [%s] %d%%", gauge, int(best.Pct*100))

		costComp := renderer.FormatCompactNumber(best.CrystalsCost)
		line3 := fmt.Sprintf("Cost: %s", t.PurpleBold.Sprintf("🔮 %s Night Crystals", costComp))
		return []string{line1, line2, line3}
	}

	var line1 string
	if best.CanBuy {
		if innerWidth < 36 {
			line1 = fmt.Sprintf("Next: %s %s", t.TextBold.Sprintf("%s L%d", best.Name, best.Level+1), t.Success.Sprintf("%sREADY", padIcon("★")))
		} else {
			line1 = fmt.Sprintf("Next: %s  %s", t.TextBold.Sprintf("%s (Lvl %d)", best.Name, best.Level+1), t.Success.Sprintf("%sREADY TO BUY!", padIcon("★")))
		}
	} else {
		if innerWidth < 36 {
			line1 = fmt.Sprintf("Next: %s", t.TextBold.Sprintf("%s L%d", best.Name, best.Level+1))
		} else {
			line1 = fmt.Sprintf("Next: %s", t.TextBold.Sprintf("%s (Lvl %d)", best.Name, best.Level+1))
		}
	}

	barWidth := max(5, min(12, (innerWidth-22)/2))
	var gaugeColor *color.Color
	if best.CanBuy {
		gaugeColor = t.GreenBold
	} else if best.Pct > 0.5 {
		gaugeColor = t.YellowBold
	} else {
		gaugeColor = t.LightPurpleBold
	}
	gauge := t.renderProgressBar(best.Pct, barWidth, gaugeColor, t.Grey)
	line2 := fmt.Sprintf("Prog: [%s] %d%%", gauge, int(best.Pct*100))

	costStr := t.FormatCost(best.Cost, best.Level, best.MaxLevel)
	line3 := fmt.Sprintf("Cost: %s", costStr)

	return []string{line1, line2, line3}
}

// RenderCombatStatsBlock generates content lines for the real-time Combat Stats block.
func (t *Theme) RenderCombatStatsBlock(innerWidth int, pSnap player.Snapshot) []string {
	baseInterval := pSnap.Interval
	effectiveInterval := baseInterval
	isSpeedBuffed := false
	if pSnap.ActiveSpellBuff != nil && pSnap.ActiveSpellBuff.BonusSpeed > 0 {
		isSpeedBuffed = true
		target := time.Duration(float64(baseInterval) * (1.0 - pSnap.ActiveSpellBuff.BonusSpeed))
		if target < 50*time.Millisecond {
			target = 50 * time.Millisecond
		}
		effectiveInterval = target
	}

	baseCritChance := pSnap.CritChance
	baseCritDamage := pSnap.CritDamage
	effectiveCritChance := baseCritChance
	effectiveCritDamage := baseCritDamage
	isCritBuffed := false
	if pSnap.ActiveSpellBuff != nil && (pSnap.ActiveSpellBuff.BonusCrit > 0 || pSnap.ActiveSpellBuff.BonusCritDmg > 0) {
		isCritBuffed = true
		effectiveCritChance = min(1.0, baseCritChance+pSnap.ActiveSpellBuff.BonusCrit)
		effectiveCritDamage = baseCritDamage + pSnap.ActiveSpellBuff.BonusCritDmg
	}

	// Line 1: Attack Damage & Attack Interval (Speed)
	dmgBadge := t.Combat.Sprintf("%d Hit", pSnap.Hit)
	var spdBadge string
	if isSpeedBuffed {
		spdBadge = t.YellowBold.Sprintf("%.2fs (⚡+%.0f%%)", effectiveInterval.Seconds(), pSnap.ActiveSpellBuff.BonusSpeed*100)
	} else {
		spdBadge = t.TextBold.Sprintf("%.2fs", effectiveInterval.Seconds())
	}

	var line1 string
	if isSpeedBuffed {
		if innerWidth < 42 {
			line1 = fmt.Sprintf("Atk: %s  •  Interval: %s", dmgBadge, spdBadge)
		} else {
			line1 = fmt.Sprintf("Attack: %s  •  Interval: %s", dmgBadge, spdBadge)
		}
	} else {
		if innerWidth < 38 {
			line1 = fmt.Sprintf("Atk: %s  •  Interval: %s", dmgBadge, spdBadge)
		} else {
			line1 = fmt.Sprintf("Attack: %s  •  Interval: %s", dmgBadge, spdBadge)
		}
	}

	// Line 2: Crit Chance & Crit Damage + Double Hit
	critMult := 1.0 + effectiveCritDamage
	var critBadge string
	if isCritBuffed {
		critBadge = t.YellowBold.Sprintf("%.1f%% (x%.2f)", effectiveCritChance*100, critMult)
	} else {
		critBadge = t.CritHit.Sprintf("%.1f%% (x%.2f)", effectiveCritChance*100, critMult)
	}
	dblBadge := t.DoubleHitBold.Sprintf("%.1f%%", pSnap.DoubleHit*100)

	var line2 string
	if innerWidth < 34 {
		line2 = fmt.Sprintf("Crit: %s", critBadge)
	} else if innerWidth < 38 {
		line2 = fmt.Sprintf("Crit: %s • Dbl: %s", critBadge, dblBadge)
	} else {
		line2 = fmt.Sprintf("Crit: %s  •  Double: %s", critBadge, dblBadge)
	}

	// Line 3: Current Spell Buff
	var line3 string
	if pSnap.ActiveSpellBuff != nil {
		buff := pSnap.ActiveSpellBuff
		rem := max(0, time.Until(buff.ExpiresAt).Round(100*time.Millisecond))
		name := buff.SpellName
		if innerWidth < 34 {
			line3 = fmt.Sprintf("Buff: %s%s", padIcon(buff.Icon), t.YellowBold.Sprint(buff.Description))
		} else if innerWidth < 46 {
			line3 = fmt.Sprintf("Buff: %s%s (%.1fs)", padIcon(buff.Icon), t.YellowBold.Sprint(name), rem.Seconds())
		} else {
			line3 = fmt.Sprintf("Buff: %s%s (%s, %.1fs)", padIcon(buff.Icon), t.YellowBold.Sprint(name), t.TextBold.Sprint(buff.Description), rem.Seconds())
		}
	} else {
		line3 = fmt.Sprintf("Buff: %s", t.Hint.Sprint("None (Ready)"))
	}

	lines := []string{line1, line2, line3}
	for i := range lines {
		if renderer.VisibleLen(lines[i]) > innerWidth {
			lines[i] = renderer.TruncateVisible(lines[i], innerWidth)
		}
	}
	return lines
}

// ClosestSpellUpgradeCandidate holds details for the next closest spell upgrade or unlock.
type ClosestSpellUpgradeCandidate struct {
	SpellID    string
	Name       string
	School     sorcery.Element
	Icon       string
	CurrentLvl int64
	NextLvl    int64
	Cost       int64
	PlayerGems int64
	Pct        float64
	CanBuy     bool
	IsUnlock   bool
}

// FindClosestSpellUpgrade finds the next closest sorcery spell unlock or level upgrade.
func FindClosestSpellUpgrade(pSnap player.Snapshot) (ClosestSpellUpgradeCandidate, bool) {
	var spells []*sorcery.Spell
	if pSnap.SorceryCache != nil {
		spells = pSnap.SorceryCache.All()
	} else {
		spells = sorcery.DefaultSpells()
	}
	if len(spells) == 0 {
		return ClosestSpellUpgradeCandidate{}, false
	}

	var best ClosestSpellUpgradeCandidate
	hasBest := false

	for _, s := range spells {
		prog := pSnap.GetSorceryProgress(s.ID)
		playerGems := pSnap.Gems.Get(s.School)

		var cost int64
		var currentLvl, nextLvl int64
		var isUnlock bool

		if !prog.Unlocked {
			isUnlock = true
			currentLvl = 0
			nextLvl = 1
			cost = s.UnlockCost
		} else {
			if prog.Level >= sorcery.MaxSpellLevel {
				continue // Maxed out at 99
			}
			isUnlock = false
			currentLvl = max(1, prog.Level)
			nextLvl = currentLvl + 1
			cost = s.UpgradeCost(currentLvl)
		}

		canBuy := playerGems >= cost
		pct := 0.0
		if cost > 0 {
			if canBuy {
				pct = 1.0
			} else {
				pct = math.Max(0.0, math.Min(0.99, float64(playerGems)/float64(cost)))
			}
		}

		c := ClosestSpellUpgradeCandidate{
			SpellID:    s.ID,
			Name:       s.Name,
			School:     s.School,
			Icon:       s.Icon,
			CurrentLvl: currentLvl,
			NextLvl:    nextLvl,
			Cost:       cost,
			PlayerGems: playerGems,
			Pct:        pct,
			CanBuy:     canBuy,
			IsUnlock:   isUnlock,
		}

		if !hasBest {
			best = c
			hasBest = true
			continue
		}

		better := false
		if c.CanBuy && !best.CanBuy {
			better = true
		} else if c.CanBuy && best.CanBuy {
			if c.SpellID == pSnap.EquippedSorcery && best.SpellID != pSnap.EquippedSorcery {
				better = true
			} else if best.SpellID == pSnap.EquippedSorcery {
				better = false
			} else if !c.IsUnlock && best.IsUnlock {
				better = true
			} else if c.IsUnlock && !best.IsUnlock {
				better = false
			} else if c.Cost < best.Cost {
				better = true
			}
		} else if !c.CanBuy && !best.CanBuy {
			if c.SpellID == pSnap.EquippedSorcery && c.Pct >= 0.5 && best.SpellID != pSnap.EquippedSorcery {
				better = true
			} else if c.Pct > best.Pct {
				better = true
			} else if c.Pct == best.Pct && c.Cost < best.Cost {
				better = true
			}
		}

		if better {
			best = c
		}
	}

	return best, hasBest
}

// RenderSorceryBlock generates content lines for the Equipped Sorcery & Next Upgrade block.
func (t *Theme) RenderSorceryBlock(innerWidth int, pSnap player.Snapshot) []string {
	// Line 1: Equipped Spell & Level
	var line1 string
	if pSnap.Sorcery != nil {
		sorc := pSnap.Sorcery
		lvlBadge := t.GoldBold.Sprintf("Lvl %d/99", sorc.Level)
		nameBadge := t.TextBold.Sprint(sorc.Name)
		if innerWidth < 34 {
			line1 = fmt.Sprintf("Spell: %s%s", padIcon(sorc.Icon), lvlBadge)
		} else if innerWidth < 38 {
			line1 = fmt.Sprintf("Spell: %s%s %s", padIcon(sorc.Icon), nameBadge, lvlBadge)
		} else {
			line1 = fmt.Sprintf("Equipped: %s%s (%s)", padIcon(sorc.Icon), nameBadge, lvlBadge)
		}
	} else {
		line1 = fmt.Sprintf("Spell: %s", t.Hint.Sprint("None Equipped"))
	}

	// Line 2: Cooldown Interval & Effect Summary
	var line2 string
	if pSnap.Sorcery != nil {
		sorc := pSnap.Sorcery
		cdRem := sorc.Interval
		if pSnap.ActiveSpellBuff != nil && pSnap.ActiveSpellBuff.SpellID == sorc.ID {
			cdRem = sorc.Interval
		} else if pSnap.SpellCooldownRemaining > 0 {
			cdRem = pSnap.SpellCooldownRemaining
		}
		remSec := int(math.Ceil(cdRem.Seconds()))
		maxSec := int(math.Round(sorc.Interval.Seconds()))
		if maxSec > 0 && remSec > maxSec {
			remSec = maxSec
		}
		if remSec < 1 {
			remSec = 1
		}
		cdStr := fmt.Sprintf("%ds", remSec)
		effSummary := sorc.EffectDesc
		if innerWidth < 34 {
			line2 = fmt.Sprintf("CD: %s • %s", t.LavenderBold.Sprint(cdStr), t.Hint.Sprint(effSummary))
		} else if innerWidth < 40 {
			line2 = fmt.Sprintf("CD: %s  •  %s", t.LavenderBold.Sprint(cdStr), t.Hint.Sprint(effSummary))
		} else {
			line2 = fmt.Sprintf("Cooldown: %s  •  %s", t.LavenderBold.Sprint(cdStr), t.Hint.Sprint(effSummary))
		}
	} else {
		line2 = t.Hint.Sprint("Equip magic in [U]pgrades -> [Tab] Sorcery")
	}

	// Line 3: Next Closest Spell Upgrade
	var line3 string
	best, ok := FindClosestSpellUpgrade(pSnap)
	if !ok {
		line3 = t.GoldBold.Sprint("★ All Sorcery Spells Maxed (99/99)!")
	} else {
		barWidth := max(4, min(8, (innerWidth-22)/2))
		var gaugeColor *color.Color
		if best.CanBuy {
			gaugeColor = t.GreenBold
		} else if best.Pct > 0.5 {
			gaugeColor = t.YellowBold
		} else {
			gaugeColor = t.LightPurpleBold
		}
		gauge := t.renderProgressBar(best.Pct, barWidth, gaugeColor, t.Grey)

		gemIcon := best.School.Icon()
		if best.CanBuy {
			tag := t.Success.Sprintf("%sREADY", padIcon("★"))
			if best.IsUnlock {
				tag = t.Success.Sprintf("%sUNLOCK", padIcon("★"))
			}
			if innerWidth < 34 {
				line3 = fmt.Sprintf("Next: %s%s %s", padIcon(best.Icon), fmt.Sprintf("L%d", best.NextLvl), tag)
			} else if innerWidth < 40 {
				line3 = fmt.Sprintf("Next: %s%s %s (%d%s)", padIcon(best.Icon), fmt.Sprintf("L%d", best.NextLvl), tag, best.Cost, padIcon(gemIcon))
			} else {
				line3 = fmt.Sprintf("Next: %s%s %s (%d %sGems)", padIcon(best.Icon), t.TextBold.Sprintf("%s L%d", best.Name, best.NextLvl), tag, best.Cost, padIcon(gemIcon))
			}
		} else {
			if innerWidth < 34 {
				line3 = fmt.Sprintf("Next: %s%s [%s] %d%%", padIcon(best.Icon), fmt.Sprintf("L%d", best.NextLvl), gauge, int(best.Pct*100))
			} else if innerWidth < 40 {
				line3 = fmt.Sprintf("Next: %s%s [%s] %d%% (%d/%d%s)", padIcon(best.Icon), fmt.Sprintf("L%d", best.NextLvl), gauge, int(best.Pct*100), best.PlayerGems, best.Cost, padIcon(gemIcon))
			} else {
				line3 = fmt.Sprintf("Next: %s%s [%s] %d%% (%d/%d %sGems)", padIcon(best.Icon), t.TextBold.Sprintf("%s L%d", best.Name, best.NextLvl), gauge, int(best.Pct*100), best.PlayerGems, best.Cost, padIcon(gemIcon))
			}
		}
	}

	lines := []string{line1, line2, line3}
	for i := range lines {
		if renderer.VisibleLen(lines[i]) > innerWidth {
			lines[i] = renderer.TruncateVisible(lines[i], innerWidth)
		}
	}
	return lines
}

// RenderLogsBlock formats the live combat logs inside a framed container.
func (t *Theme) RenderLogsBlock(targetWidth int, targetHeight int, logs []string) []string {
	contentHeight := max(1, targetHeight-2)
	startIdx := max(0, len(logs)-contentHeight)
	visibleLogs := logs[startIdx:]

	var contentLines []string
	if len(visibleLogs) == 0 {
		contentLines = []string{t.Hint.Sprint("⚔️ Waiting for combat events...")}
	} else {
		contentLines = visibleLogs
	}

	return t.FrameBlock("📜 Live Combat Logs", contentLines, targetWidth, targetHeight)
}

// isCompactBlock returns true if the block ID represents a fixed-height compact info card.
func isCompactBlock(id string) bool {
	return id == player.BlockBars ||
		id == player.BlockLocation ||
		id == player.BlockCombatStats ||
		id == player.BlockSorcery ||
		id == player.BlockAchievements ||
		id == player.BlockSession ||
		id == player.BlockResources ||
		id == player.BlockUpgrades ||
		id == player.BlockPet ||
		id == player.BlockAbyssal
}

// blockTitle returns the user-facing title for a block ID.
func blockTitle(id string) string {
	switch id {
	case player.BlockBars:
		return "📊 Vitality & Combat"
	case player.BlockLocation:
		return "🧭 Current Location"
	case player.BlockCombatStats:
		return "⚔️ Combat Stats"
	case player.BlockSorcery:
		return "📖 Elemental Sorcery"
	case player.BlockVisualizer:
		return "💥 Clash Visualizer"
	case player.BlockAchievements:
		return "🏆 Closest Achievements"
	case player.BlockSession:
		return "🕒 Session Overview"
	case player.BlockResources:
		return "💰 Total Resources"
	case player.BlockUpgrades:
		return "⚡ Closest Upgrade"
	case player.BlockPet:
		return "🐾 Companion Pet Stats"
	case player.BlockAbyssal:
		return "🔮 Abyssal Realm"
	case player.BlockLogs:
		return "📜 Live Combat Logs"
	default:
		return id
	}
}

// ClosestAbyssalCandidate holds information about an Abyssal Mastery upgrade candidate.
type ClosestAbyssalCandidate struct {
	Name  string
	Level int
	Cost  int64
	Pct   float64
}

func findClosestAbyssalMastery(pSnap player.Snapshot) (ClosestAbyssalCandidate, bool) {
	abyssalDefs := []struct {
		name  string
		level int
	}{
		{"Max Health", pSnap.Prestige.MaxHP},
		{"Hit Damage", pSnap.Prestige.Hit},
		{"Crit Damage", pSnap.Prestige.CritDamage},
		{"Auto-Healer", pSnap.Prestige.AutoHealer},
		{"Lifesteal", pSnap.Prestige.Lifesteal},
		{"Double Hit", pSnap.Prestige.DoubleHit},
		{"Attack Speed", pSnap.Prestige.Speed},
		{"XP Scaling", pSnap.Prestige.XPBonus},
		{"Spell Power", pSnap.Prestige.SpellPower},
		{"Spell Vamp", pSnap.Prestige.SpellVamp},
	}

	var best ClosestAbyssalCandidate
	hasBest := false

	for _, ug := range abyssalDefs {
		cost := player.CalculatePrestigeUpgradeCost(ug.level)
		pct := 1.0
		if pSnap.NightCrystal < cost && cost > 0 {
			pct = math.Max(0.0, math.Min(0.99, float64(pSnap.NightCrystal)/float64(cost)))
		}

		c := ClosestAbyssalCandidate{
			Name:  ug.name,
			Level: ug.level,
			Cost:  cost,
			Pct:   pct,
		}

		if !hasBest {
			best = c
			hasBest = true
			continue
		}

		canBuyC := pSnap.NightCrystal >= c.Cost
		canBuyB := pSnap.NightCrystal >= best.Cost
		better := false
		if canBuyC && !canBuyB {
			better = true
		} else if canBuyC && canBuyB {
			if c.Cost < best.Cost {
				better = true
			}
		} else if !canBuyC && !canBuyB {
			if c.Pct > best.Pct {
				better = true
			}
		}

		if better {
			best = c
		}
	}

	return best, hasBest
}

// RenderPetBlock generates content lines for the Companion Pet Stats block.
func (t *Theme) RenderPetBlock(innerWidth int, pSnap player.Snapshot, sess player.SessionStats) []string {
	if pSnap.Pet == nil {
		l1 := t.Hint.Sprint("🐾 Companion: None Equipped")
		l2 := t.Hint.Sprint("Equip a pet in Bestiary ([B])")
		l3 := t.Hint.Sprint("Gain passive buffs and companion attacks")
		return []string{l1, l2, l3}
	}

	petSnap := pSnap.Pet
	barWidth := max(5, min(12, (innerWidth-22)/2))

	// Line 1: Pet Name, Level, XP Gauge
	lvlBadge := t.TextBold.Sprintf("Lvl %d", petSnap.Level)
	reqXP := max(1.0, petSnap.ReqXP)
	xpPct := min(1.0, max(0.0, petSnap.XP/reqXP))
	xpGauge := t.renderProgressBar(xpPct, barWidth, t.PetBold, t.Grey)

	nameLen := 14
	if innerWidth < 34 {
		nameLen = 10
	}
	petNameTrunc := renderer.TruncateVisible(petSnap.Name, nameLen)

	curXPComp := renderer.FormatCompactNumberFloat(petSnap.XP)
	reqXPComp := renderer.FormatCompactNumberFloat(reqXP)
	l1Full := fmt.Sprintf("🐾 %s %s [%s] %s/%s (%d%%)", t.PetBold.Sprint(petNameTrunc), lvlBadge, xpGauge, curXPComp, reqXPComp, int(xpPct*100))
	l1Tight := fmt.Sprintf("🐾 %s %s [%s] %d%%", t.PetBold.Sprint(petNameTrunc), lvlBadge, xpGauge, int(xpPct*100))
	var line1 string
	if renderer.VisibleLen(l1Full) <= innerWidth {
		line1 = l1Full
	} else {
		line1 = l1Tight
	}

	// Line 2: Session Performance (Hits, Dmg, Kills)
	hitsComp := renderer.FormatCompactNumber(sess.PetHits)
	dmgComp := renderer.FormatCompactNumber(sess.PetDamage)
	killsComp := renderer.FormatCompactNumber(sess.PetDefeats)

	l2Full := fmt.Sprintf("Session: %s %s • %s %s • %s %s",
		t.GoldBold.Sprintf("%s hits", hitsComp),
		t.Pipe,
		t.RedBold.Sprintf("%s dmg", dmgComp),
		t.Pipe,
		t.MonsterBold.Sprintf("%s kills", killsComp),
		t.Pipe,
	)
	l2Tight := fmt.Sprintf("Session: %s hits • %s dmg • %s kills",
		t.GoldBold.Sprint(hitsComp),
		t.RedBold.Sprint(dmgComp),
		t.MonsterBold.Sprint(killsComp),
	)
	var line2 string
	if renderer.VisibleLen(l2Full) <= innerWidth {
		line2 = l2Full
	} else {
		line2 = l2Tight
	}

	// Line 3: Active Buffs
	buffStr := petSnap.BuffDesc
	if buffStr == "" || strings.HasPrefix(buffStr, "No Player Buffs") {
		buffStr = "No Player Buffs"
	}
	maxBuffLen := max(10, innerWidth-9)
	line3 := fmt.Sprintf("Buffs: %s", t.TextBold.Sprint(renderer.TruncateVisible(buffStr, maxBuffLen)))

	return []string{line1, line2, line3}
}

// RenderAbyssalBlock generates content lines for the Abyssal Realm & Masteries block.
func (t *Theme) RenderAbyssalBlock(innerWidth int, pSnap player.Snapshot) []string {
	crystals := pSnap.NightCrystal
	crystComp := renderer.FormatCompactNumber(crystals)

	// Line 1: Night Crystals Treasury & Abysm Streak
	streak := pSnap.Meta.AbysmStreak
	l1Full := fmt.Sprintf("🔮 Night Crystals: %s   •   Streak: %s",
		t.PurpleBold.Sprint(crystComp),
		t.GoldBold.Sprintf("%d wins", streak),
	)
	l1Tight := fmt.Sprintf("🔮 Crystals: %s • Streak: %s",
		t.PurpleBold.Sprint(crystComp),
		t.GoldBold.Sprintf("%d", streak),
	)
	var line1 string
	if renderer.VisibleLen(l1Full) <= innerWidth {
		line1 = l1Full
	} else {
		line1 = l1Tight
	}

	// Line 2: Enigmatic Abysm Lifetime Progress
	abysmDefeats := pSnap.Meta.AbysmTotalDefeats
	defeatsComp := renderer.FormatCompactNumber(abysmDefeats)
	l2Full := fmt.Sprintf("Enigmatic Abysm: %s foes vanquished", t.MonsterBold.Sprint(defeatsComp))
	l2Tight := fmt.Sprintf("Abysm: %s defeats", t.MonsterBold.Sprint(defeatsComp))
	var line2 string
	if renderer.VisibleLen(l2Full) <= innerWidth {
		line2 = l2Full
	} else {
		line2 = l2Tight
	}

	// Line 3: Closest Abyssal Mastery / Transcendence
	cand, hasCand := findClosestAbyssalMastery(pSnap)
	var line3 string
	if hasCand {
		costComp := renderer.FormatCompactNumber(cand.Cost)
		l3Full := fmt.Sprintf("Mastery: %s (Lvl %d) • Cost: %s 🔮",
			t.TextBold.Sprint(cand.Name),
			cand.Level,
			t.PurpleBold.Sprint(costComp),
		)
		l3Tight := fmt.Sprintf("%s: %s 🔮",
			t.TextBold.Sprint(cand.Name),
			t.PurpleBold.Sprint(costComp),
		)
		if renderer.VisibleLen(l3Full) <= innerWidth {
			line3 = l3Full
		} else {
			line3 = l3Tight
		}
	} else if pSnap.HasPrestigeUnlocked() {
		line3 = t.PurpleBold.Sprint("🔮 Abyssal Masteries Available in [4] Prestige")
	} else {
		line3 = t.Hint.Sprint("Abyssal Realm unlocks at Level 99 Upgrades")
	}

	return []string{line1, line2, line3}
}

var (
	modularLogKeys   = []string{"U", "Z", "S", "P", "C", "V", "H", "qa"}
	modularLogLabels = []string{"Upgrades", "Zones", "Stats", "Pets", "Config", "Visualizer", "Help", "Quit"}
)

// FormatModularLogViewer renders the complete log viewer with stacked, modular, adaptive data blocks.
func (t *Theme) FormatModularLogViewer(
	version string,
	termWidth, termHeight int,
	logs []string,
	pSnap player.Snapshot,
	activeEnemy *enemy.Snapshot,
	sess player.SessionStats,
	optVis ...*visualizer.Visualizer,
) string {
	var sb LineBuilder
	sb.Grow(4096)

	vis := t.Visualizer
	if len(optVis) > 0 && optVis[0] != nil {
		vis = optVis[0]
	}

	// Header
	if termHeight == 0 || termHeight >= 30 {
		sb.WriteLine(t.formatASCIIBlockCenter(sneedBotLogo(), termWidth))
		sb.WriteByte('\n')
	}
	sb.WriteLine(t.formatTextCenter(t.FormatRainbow(version), termWidth))
	sb.WriteByte('\n')

	// Calculate static overhead: logo (6) + version (2) + spacing (1) + footer (4) + margin (1)
	staticHeight := 7
	if termHeight >= 30 || termHeight == 0 {
		staticHeight = 14
	}
	availHeight := max(6, termHeight-staticHeight)

	cfg := pSnap.LogViewerConfig()
	activeBlocks := cfg.ActiveBlocks()
	if !pSnap.HasPrestigeUnlocked() {
		var filtered []string
		for _, b := range activeBlocks {
			if b == player.BlockAbyssal {
				continue
			}
			filtered = append(filtered, b)
		}
		activeBlocks = filtered
	}

	// Determine grouping of blocks into rows
	type blockRow struct {
		isSideBySide bool
		blockA       string
		blockB       string
		isLogs       bool
	}

	var rows []blockRow
	allowSideBySide := cfg.LayoutMode != "stacked" && termWidth >= 78

	for i := 0; i < len(activeBlocks); {
		curr := activeBlocks[i]
		if curr == player.BlockLogs {
			rows = append(rows, blockRow{isLogs: true, blockA: curr})
			i++
			continue
		}

		if cfg.IsFullWidth(curr) {
			rows = append(rows, blockRow{blockA: curr})
			i++
			continue
		}

		if allowSideBySide && isCompactBlock(curr) && i+1 < len(activeBlocks) && isCompactBlock(activeBlocks[i+1]) && !cfg.IsFullWidth(activeBlocks[i+1]) {
			rows = append(rows, blockRow{
				isSideBySide: true,
				blockA:       curr,
				blockB:       activeBlocks[i+1],
			})
			i += 2
			continue
		}

		rows = append(rows, blockRow{blockA: curr})
		i++
	}

	// Height allocation
	// Each compact card row requires 5 lines (header, 3 content, footer)
	const compactRowHeight = 5
	const minLogsHeight = 5

	hasLogs := false
	for _, r := range rows {
		if r.isLogs {
			hasLogs = true
			break
		}
	}

	if termHeight > 0 && hasLogs {
		maxCompactHeight := max(0, availHeight-minLogsHeight)
		maxCompactRows := maxCompactHeight / compactRowHeight

		var filteredRows []blockRow
		compactCount := 0
		for _, r := range rows {
			if r.isLogs {
				filteredRows = append(filteredRows, r)
			} else if compactCount < maxCompactRows {
				filteredRows = append(filteredRows, r)
				compactCount++
			}
		}
		rows = filteredRows
	}

	compactRowCount := 0
	hasLogs = false
	for _, r := range rows {
		if r.isLogs {
			hasLogs = true
		} else {
			compactRowCount++
		}
	}

	compactTotalHeight := compactRowCount * compactRowHeight
	logsHeight := 0
	if hasLogs {
		logsHeight = max(minLogsHeight, availHeight-compactTotalHeight)
	}

	// Content generator helper for a compact block
	getContent := func(id string, innerW int) (string, []string) {
		switch id {
		case player.BlockBars:
			return blockTitle(id), t.RenderBarsBlock(innerW, pSnap, activeEnemy)
		case player.BlockLocation:
			return blockTitle(id), t.RenderLocationBlock(innerW, pSnap)
		case player.BlockCombatStats:
			return blockTitle(id), t.RenderCombatStatsBlock(innerW, pSnap)
		case player.BlockSorcery:
			return blockTitle(id), t.RenderSorceryBlock(innerW, pSnap)
		case player.BlockVisualizer:
			return blockTitle(id), t.RenderVisualizerBlock(innerW, vis)
		case player.BlockAchievements:
			return blockTitle(id), t.RenderAchievementsBlock(innerW, pSnap)
		case player.BlockSession:
			return blockTitle(id), t.RenderSessionBlock(innerW, pSnap, sess)
		case player.BlockResources:
			return blockTitle(id), t.RenderResourcesBlock(innerW, pSnap)
		case player.BlockUpgrades:
			return blockTitle(id), t.RenderClosestUpgradeBlock(innerW, pSnap)
		case player.BlockPet:
			return blockTitle(id), t.RenderPetBlock(innerW, pSnap, sess)
		case player.BlockAbyssal:
			return blockTitle(id), t.RenderAbyssalBlock(innerW, pSnap)
		default:
			return id, []string{"", "", ""}
		}
	}

	// Render each row
	for _, r := range rows {
		if r.isLogs {
			framedLogs := t.RenderLogsBlock(termWidth, logsHeight, logs)
			for _, line := range framedLogs {
				sb.WriteLine(line)
			}
			continue
		}

		if r.isSideBySide {
			wA := (termWidth - 2) / 2
			wB := termWidth - 2 - wA

			titleA, linesA := getContent(r.blockA, wA-4)
			titleB, linesB := getContent(r.blockB, wB-4)

			cardA := t.FrameBlock(titleA, linesA, wA, compactRowHeight)
			cardB := t.FrameBlock(titleB, linesB, wB, compactRowHeight)

			for lineIdx := 0; lineIdx < compactRowHeight; lineIdx++ {
				lA := ""
				if lineIdx < len(cardA) {
					lA = cardA[lineIdx]
				}
				lB := ""
				if lineIdx < len(cardB) {
					lB = cardB[lineIdx]
				}
				sb.WriteLine(lA + "  " + lB)
			}
			continue
		}

		// Single full-width compact block
		title, lines := getContent(r.blockA, termWidth-4)
		card := t.FrameBlock(title, lines, termWidth, compactRowHeight)
		for _, line := range card {
			sb.WriteLine(line)
		}
	}

	// Footer
	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteLine(t.formatTextCenter(t.menuRowFormatter(modularLogKeys, modularLogLabels, termWidth), termWidth))
	sb.WriteLine(t.formatDelim(termWidth))
	sb.WriteByte('\n')

	return strings.TrimRight(sb.String(), "\r\n")
}
