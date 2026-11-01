// top.go formats the covert Unix top-like monitor displaying session statistics
// and the real-time combat battle process table.

package ui

import (
	"fmt"
	"strings"
	"time"

	"sneeder/pkg/combat"
	"sneeder/pkg/enemy"
	"sneeder/pkg/game"
	"sneeder/pkg/player"
	"sneeder/pkg/renderer"
	"sneeder/pkg/zone"
)

// FormatCovertTopMenu formats an authentic Unix top-style process monitor screen.
// It presents current play-session statistics in the system header and maps
// the active combat battle and recent combat events to the active process table.
func (t *Theme) FormatCovertTopMenu(
	termWidth, termHeight int,
	pSnap player.Snapshot,
	recentLogs []game.LogEvent,
	activeEnemy *enemy.Snapshot,
) string {
	termWidth = max(40, termWidth)
	termHeight = max(10, termHeight)

	sess := pSnap.Session
	startTime := sess.StartTime
	if startTime.IsZero() {
		startTime = time.Now()
	}
	uptime := max(0, time.Since(startTime))
	upSecs := int(uptime.Seconds())
	upHours := upSecs / 3600
	upMins := (upSecs % 3600) / 60
	upRemSecs := upSecs % 60
	uptimeStr := fmt.Sprintf("%02d:%02d:%02d", upHours, upMins, upRemSecs)
	nowStr := time.Now().Format("15:04:05")

	totalProcs := sess.EnemyDefeats + sess.PlayerDefeats + sess.UpgradesPurchased + 2

	var sb LineBuilder

	// Line 1: Processes count & uptime clock
	line1Left := fmt.Sprintf("Processes: %d total, %d defeated, %d fallen, %d upgrades", totalProcs, sess.EnemyDefeats, sess.PlayerDefeats, sess.UpgradesPurchased)
	line1Right := fmt.Sprintf("up %s  %s", uptimeStr, nowStr)
	var line1 string
	if len(line1Left)+len(line1Right)+2 <= termWidth {
		spaces := termWidth - len(line1Left) - len(line1Right)
		line1 = line1Left + strings.Repeat(" ", spaces) + line1Right
	} else {
		line1 = line1Left + "  " + line1Right
	}
	sb.WriteLine(truncateToWidth(line1, termWidth))

	// Line 2: Load Avg & CPU usage
	uptimeMin := max(0.016, uptime.Minutes())
	uptimeSec := max(1.0, uptime.Seconds())
	load1 := float64(sess.EnemyDefeats) / uptimeMin
	load2 := sess.XPGained / uptimeSec
	load3 := float64(sess.IronGained+sess.SilverGained+sess.GoldGained) / uptimeMin

	var atkPerSec float64
	if pSnap.Interval > 0 {
		atkPerSec = 1.0 / pSnap.Interval.Seconds()
	}
	userCPU := min(95.0, max(2.5, atkPerSec*12.0))
	sysCPU := 2.5
	idleCPU := max(0.0, 100.0-userCPU-sysCPU)
	line2 := fmt.Sprintf("Load Avg: %.2f, %.2f, %.2f  CPU usage: %.1f%% user, %.1f%% sys, %.1f%% idle", load1, load2, load3, userCPU, sysCPU, idleCPU)
	sb.WriteLine(truncateToWidth(line2, termWidth))

	// Line 3: SharedLibs (Session Resources Gained)
	line3 := fmt.Sprintf("SharedLibs: %d Iron, %d Silver, %d Gold, %d Tickets gained.", sess.IronGained, sess.SilverGained, sess.GoldGained, sess.TicketsGained)
	sb.WriteLine(truncateToWidth(line3, termWidth))

	// Line 4: MemRegions (Upgrades, XP, Zone)
	zoneName := "Unknown"
	if zInfo, ok := zone.GetZoneInfo(pSnap.CurrentZone); ok {
		zoneName = stripEmojis(zInfo.Name)
	}
	line4 := fmt.Sprintf("MemRegions: %d upgrades bought, %.1f XP gained, Zone: %s.", sess.UpgradesPurchased, sess.XPGained, zoneName)
	sb.WriteLine(truncateToWidth(line4, termWidth))

	// Line 5: PhysMem (Player Health, Combat attributes, Auto-Healer)
	hpPct := float64(pSnap.HP) / float64(max(1, pSnap.MaxHP)) * 100.0
	line5 := fmt.Sprintf("PhysMem: %d/%d HP (%.1f%%), %d base hit, %.1f%% crit, %v auto-heal.", pSnap.HP, pSnap.MaxHP, hpPct, pSnap.Hit, pSnap.CritChance*100.0, pSnap.RegenInterval)
	sb.WriteLine(truncateToWidth(line5, termWidth))

	// Line 6: Commands hint
	line6 := "Commands: [c] clear session stats, [q/b/esc] exit"
	sb.WriteLine(truncateToWidth(line6, termWidth))

	// Line 7: Blank separator
	sb.WriteByte('\n')

	// Line 8: Table Header (Reverse Video)
	colHdr := fmt.Sprintf("%5s %-12s %5s %5s %9s  %-8s  %s", "PID", "COMMAND", "%CPU", "%MEM", "TIME", "STATE", "ACTION / COMBAT EVENT")
	if renderer.VisibleLen(colHdr) < termWidth {
		colHdr += strings.Repeat(" ", termWidth-renderer.VisibleLen(colHdr))
	} else if renderer.VisibleLen(colHdr) > termWidth {
		colHdr = truncateToWidth(colHdr, termWidth)
	}
	sb.WriteLine("\033[7m" + colHdr + "\033[0m")

	// Process Rows: Available height
	availableRows := max(2, termHeight-8)

	// Row 1: Player
	playDuration := pSnap.Metadata.TimePlayed
	playSecs := int(playDuration.Seconds())
	playTimeStr := fmt.Sprintf("%d:%02d.%02d", playSecs/60, playSecs%60, (playDuration.Milliseconds()%1000)/10)
	playerState := "running"
	if pSnap.HP <= 0 {
		playerState = "sleeping"
	}
	pName := stripEmojis(pSnap.Name)
	if len(pName) > 12 {
		pName = pName[:12]
	}
	playerAction := fmt.Sprintf("HP: %d/%d (Hit: %d, Crit: %.0f%%, Lifesteal: %.0f%%, Double: %.1f%%)", pSnap.HP, pSnap.MaxHP, pSnap.Hit, pSnap.CritChance*100.0, pSnap.Lifesteal*100.0, pSnap.DoubleHit*100.0)
	playerRow := fmt.Sprintf("%5d %-12s %5.1f %5.1f %9s  %-8s  %s", 1001, pName, userCPU, hpPct, playTimeStr, playerState, playerAction)
	sb.WriteLine(truncateToWidth(playerRow, termWidth))

	// Row 2: Active Enemy (or Idle Spawner)
	var enemyRow string
	if activeEnemy != nil {
		eHPPct := float64(activeEnemy.CurrentHP) / float64(max(1, activeEnemy.MaxHP)) * 100.0
		eState := "running"
		if activeEnemy.CurrentHP <= 0 {
			eState = "zombie"
		}
		eName := stripEmojis(activeEnemy.Name)
		if len(eName) > 12 {
			eName = eName[:12]
		}
		eAction := fmt.Sprintf("HP: %d/%d (Hit: %d, Crit: %.0f%%, Reward: %d Fe)", activeEnemy.CurrentHP, activeEnemy.MaxHP, activeEnemy.Hit, activeEnemy.CritChance*100.0, activeEnemy.Iron)
		enemyRow = fmt.Sprintf("%5d %-12s %5.1f %5.1f %9s  %-8s  %s", 2001, eName, 10.0, eHPPct, "0:01.20", eState, eAction)
	} else {
		enemyRow = fmt.Sprintf("%5d %-12s %5.1f %5.1f %9s  %-8s  Awaiting next encounter in %s...", 2000, "[spawner]", 0.0, 0.0, "0:00.00", "sleeping", zoneName)
	}
	sb.WriteLine(truncateToWidth(enemyRow, termWidth))

	// Remaining Rows: Recent combat logs
	logSlots := availableRows - 2
	var logsToRender []game.LogEvent
	if len(recentLogs) > logSlots {
		logsToRender = recentLogs[len(recentLogs)-logSlots:]
	} else {
		logsToRender = recentLogs
	}

	for i, evt := range logsToRender {
		pid := 3000 + (i % 1000)
		cmd := "combat"
		cpu := 0.1
		mem := 0.1
		state := "running"

		if evt.CombatEvent != nil {
			ce := evt.CombatEvent
			switch ce.Type {
			case combat.EventHit:
				if ce.HitData != nil {
					cmd = ce.HitData.AttackerName
					if ce.HitData.IsCrit {
						cpu = 8.4
					} else {
						cpu = 3.2
					}
					mem = min(99.9, max(0.1, float64(ce.HitData.TargetHP)/float64(max(1, pSnap.MaxHP))*100.0))
				} else {
					cpu = 3.0
				}
				state = "running"
			case combat.EventMiss:
				if ce.HitData != nil {
					cmd = ce.HitData.AttackerName
				}
				cpu = 0.5
				state = "sleeping"
			case combat.EventVictory:
				cpu = 1.0
				state = "exit_0"
			case combat.EventDefeat:
				cpu = 0.0
				state = "killed"
			case combat.EventZoneLevelUp:
				cpu = 5.0
				cmd = "zone_mastery"
				state = "lvl_up"
			case combat.EventPetLevelUp:
				cpu = 4.0
				cmd = "pet_daemon"
				state = "lvl_up"
			case combat.EventResource:
				cpu = 0.8
				cmd = "loot_daemon"
				state = "drop"
			case combat.EventSorcery:
				cpu = 6.5
				if ce.SorceryData != nil && ce.SorceryData.CasterName != "" {
					cmd = ce.SorceryData.CasterName
					if ce.SorceryData.TargetHP > 0 {
						mem = min(99.9, max(0.1, float64(ce.SorceryData.TargetHP)/float64(max(1, pSnap.MaxHP))*100.0))
					}
				} else {
					cmd = "sorcery_d"
				}
				state = "magic"
			case combat.EventStatusTick:
				cpu = 2.0
				if ce.SorceryData != nil && ce.SorceryData.CasterName != "" {
					cmd = ce.SorceryData.CasterName
					if ce.SorceryData.TargetHP > 0 {
						mem = min(99.9, max(0.1, float64(ce.SorceryData.TargetHP)/float64(max(1, pSnap.MaxHP))*100.0))
					}
				} else {
					cmd = "status_d"
				}
				state = "tick"
			case combat.EventEncounter:
				cpu = 1.0
				if ce.HitData != nil && ce.HitData.TargetName != "" {
					cmd = ce.HitData.TargetName
				} else {
					cmd = "spawn_d"
				}
				state = "spawn"
			}
		} else {
			if strings.Contains(evt.SystemMsg, "Auto-Healer") || strings.Contains(evt.SystemMsg, "regen") {
				cmd = "auto_healer"
				state = "sleeping"
			} else if strings.Contains(evt.SystemMsg, "Entering") {
				cmd = "zone_daemon"
				state = "running"
			} else {
				cmd = "sneed_d"
				state = "running"
			}
		}

		cmd = stripEmojis(cmd)
		if len(cmd) > 12 {
			cmd = cmd[:12]
		}
		var action string
		if evt.CombatEvent != nil && evt.CombatEvent.Type == combat.EventMiss {
			attacker := ""
			if evt.CombatEvent.HitData != nil && evt.CombatEvent.HitData.AttackerName != "" {
				attacker = evt.CombatEvent.HitData.AttackerName
			} else if strings.HasSuffix(evt.CombatEvent.Message, " missed!") {
				attacker = strings.TrimSuffix(evt.CombatEvent.Message, " missed!")
			}
			attacker = stripEmojis(attacker)
			isDouble := evt.CombatEvent.HitData != nil && evt.CombatEvent.HitData.IsDoubleHit
			if attacker != "" {
				if isDouble {
					action = fmt.Sprintf("[%s] [DOUBLE] missed!", attacker)
				} else {
					action = fmt.Sprintf("[%s] missed!", attacker)
				}
			} else {
				action = stripEmojis(game.FormatLogEvent(evt))
			}
		} else {
			action = stripEmojis(game.FormatLogEvent(evt))
		}
		row := fmt.Sprintf("%5d %-12s %5.1f %5.1f %9s  %-8s  %s", pid, cmd, cpu, mem, "0:00.05", state, action)
		sb.WriteLine(truncateToWidth(row, termWidth))
	}

	return sb.String()
}

func truncateToWidth(s string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	if renderer.VisibleLen(s) <= maxWidth {
		return s
	}
	if maxWidth <= 3 {
		return renderer.TruncateVisible(s, maxWidth)
	}
	truncated := renderer.TruncateVisible(s, maxWidth-3)
	if strings.HasSuffix(truncated, "\033[0m") {
		return truncated[:len(truncated)-4] + "..." + "\033[0m"
	}
	return truncated + "..."
}

// stripEmojis removes all Unicode emoji glyphs, pictographs, and variation selector sequences
// from a string, ensuring the covert Unix top monitor remains authentic terminal text.
func stripEmojis(s string) string {
	var sb strings.Builder
	sb.Grow(len(s))
	for _, r := range s {
		if isEmojiRune(r) {
			continue
		}
		sb.WriteRune(r)
	}
	res := strings.TrimSpace(sb.String())
	for strings.Contains(res, "   ") {
		res = strings.ReplaceAll(res, "   ", "  ")
	}
	return res
}

func isEmojiRune(r rune) bool {
	if r == 0xFE0E || r == 0xFE0F || r == 0x200D {
		return true
	}
	if (r >= 0x1F000 && r <= 0x1FAFF) ||
		(r >= 0x2600 && r <= 0x27BF) ||
		(r >= 0x2300 && r <= 0x23FF) ||
		(r >= 0x2B50 && r <= 0x2B55) ||
		r == 0x203C || r == 0x2049 {
		return true
	}
	return false
}
