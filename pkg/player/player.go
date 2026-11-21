// Package player implements the thread-safe Player actor, combat statistics,
// multi-tiered resource economies, permanent upgrade progression trees, and serialization formats.
package player

import (
	"fmt"
	"maps"
	"math"
	"math/rand/v2"
	"strings"
	"sync"
	"time"

	"sneeder/pkg/pet"
	"sneeder/pkg/sorcery"
	"sneeder/pkg/zone"
)

// LogFilterConfig controls which categories of events appear in the live log viewer.
type LogFilterConfig struct {
	ShowAutosave   bool `json:"show_autosave"`
	ShowEncounters bool `json:"show_encounters"`
	ShowEnemy      bool `json:"show_enemy"`
	ShowPet        bool `json:"show_pet"`
	ShowPlayer     bool `json:"show_player"`
	ShowRewards    bool `json:"show_rewards"`
	ShowResources  bool `json:"show_resources"`
	ShowSystem     bool `json:"show_system"`
}

// DefaultLogFilterConfig returns the default filter settings with autosave disabled to protect combat logs.
func DefaultLogFilterConfig() LogFilterConfig {
	return LogFilterConfig{
		ShowAutosave:   false, // Default false to prevent flooding early combat logs
		ShowEncounters: true,
		ShowEnemy:      true,
		ShowPet:        true,
		ShowPlayer:     true,
		ShowRewards:    true,
		ShowResources:  true,
		ShowSystem:     true,
	}
}

// LogViewerBlock defines the identifier of a data block in the modular log viewer.
type LogViewerBlock = string

const (
	BlockBars         LogViewerBlock = "bars"
	BlockLocation     LogViewerBlock = "location"
	BlockCombatStats  LogViewerBlock = "combat_stats"
	BlockSorcery      LogViewerBlock = "sorcery"
	BlockVisualizer   LogViewerBlock = "visualizer"
	BlockLogs         LogViewerBlock = "logs"
	BlockAchievements LogViewerBlock = "achievements"
	BlockSession      LogViewerBlock = "session"
	BlockResources    LogViewerBlock = "resources"
	BlockUpgrades     LogViewerBlock = "upgrades"
	BlockPet          LogViewerBlock = "pet"
	BlockAbyssal      LogViewerBlock = "abyssal"
)

// AllLogViewerBlocks contains all valid block identifiers in canonical default order.
var AllLogViewerBlocks = []string{
	BlockBars,
	BlockLocation,
	BlockLogs,
	BlockCombatStats,
	BlockSorcery,
	BlockSession,
	BlockResources,
	BlockAchievements,
	BlockUpgrades,
	BlockPet,
	BlockAbyssal,
	BlockVisualizer,
}

// LogViewerConfig controls the layout and ordering of modular blocks in the live combat Log Viewer.
type LogViewerConfig struct {
	Order      []string        `json:"order"`                 // Display order of blocks
	Enabled    map[string]bool `json:"enabled"`               // Enabled status per block
	LayoutMode string          `json:"layout_mode,omitempty"` // "auto", "stacked"
	FullWidth  map[string]bool `json:"full_width,omitempty"`  // Blocks explicitly forced to full width
}

// DefaultLogViewerConfig returns the default block layout configuration.
func DefaultLogViewerConfig() LogViewerConfig {
	return LogViewerConfig{
		Order: []string{
			BlockBars,
			BlockLocation,
			BlockLogs,
			BlockCombatStats,
			BlockSorcery,
			BlockSession,
			BlockResources,
			BlockAchievements,
			BlockUpgrades,
			BlockPet,
			BlockAbyssal,
			BlockVisualizer,
		},
		Enabled: map[string]bool{
			BlockBars:         true,
			BlockLocation:     true,
			BlockLogs:         true,
			BlockCombatStats:  true,
			BlockSorcery:      true,
			BlockSession:      true,
			BlockResources:    true,
			BlockAchievements: true,
			BlockUpgrades:     true,
			BlockPet:          true,
			BlockAbyssal:      true,
			BlockVisualizer:   true,
		},
		LayoutMode: "auto",
		FullWidth: map[string]bool{
			BlockLogs:       true,
			BlockVisualizer: true,
		},
	}
}

// Normalize ensures all standard blocks exist in Order and Enabled, repairing any missing keys.
func (cfg *LogViewerConfig) Normalize() {
	if cfg.Enabled == nil {
		cfg.Enabled = make(map[string]bool)
	}
	if cfg.FullWidth == nil {
		cfg.FullWidth = make(map[string]bool)
	}
	// Migrate legacy "sand" block key from older saves to "visualizer"
	if sandEnabled, ok := cfg.Enabled["sand"]; ok {
		if _, hasVis := cfg.Enabled[BlockVisualizer]; !hasVis {
			cfg.Enabled[BlockVisualizer] = sandEnabled
		}
		delete(cfg.Enabled, "sand")
	}
	delete(cfg.FullWidth, "sand")
	for i, b := range cfg.Order {
		if b == "sand" {
			cfg.Order[i] = BlockVisualizer
		}
	}

	if _, exists := cfg.FullWidth[BlockLogs]; !exists {
		cfg.FullWidth[BlockLogs] = true
	}
	if _, exists := cfg.FullWidth[BlockVisualizer]; !exists {
		cfg.FullWidth[BlockVisualizer] = true
	}
	if cfg.LayoutMode != "stacked" && cfg.LayoutMode != "auto" {
		cfg.LayoutMode = "auto"
	}

	present := make(map[string]bool)
	var newOrder []string
	for _, b := range cfg.Order {
		for _, valid := range AllLogViewerBlocks {
			if b == valid && !present[b] {
				present[b] = true
				newOrder = append(newOrder, b)
				break
			}
		}
	}
	// Append any missing blocks to the end of Order
	for _, valid := range AllLogViewerBlocks {
		if !present[valid] {
			newOrder = append(newOrder, valid)
			if _, exists := cfg.Enabled[valid]; !exists {
				cfg.Enabled[valid] = true
			}
		}
	}
	cfg.Order = newOrder
}

// ActiveBlocks returns the enabled block IDs in order.
func (cfg LogViewerConfig) ActiveBlocks() []string {
	cfg.Normalize()
	var active []string
	for _, b := range cfg.Order {
		if cfg.Enabled[b] {
			active = append(active, b)
		}
	}
	if len(active) == 0 {
		return []string{BlockLogs}
	}
	return active
}

// VisibleOrder returns the block order filtered by whether prestige/Abyssal content is unlocked.
func (cfg LogViewerConfig) VisibleOrder(prestigeUnlocked bool) []string {
	cfg.Normalize()
	var visible []string
	for _, b := range cfg.Order {
		if b == BlockAbyssal && !prestigeUnlocked {
			continue
		}
		visible = append(visible, b)
	}
	return visible
}

// IsFullWidth returns true if the block takes its own line across the full terminal width.
func (cfg LogViewerConfig) IsFullWidth(blockID string) bool {
	if cfg.LayoutMode == "stacked" {
		return true
	}
	if blockID == BlockLogs || blockID == BlockVisualizer {
		return true
	}
	if cfg.FullWidth != nil {
		if val, exists := cfg.FullWidth[blockID]; exists {
			return val
		}
	}
	return false
}

// Clone creates a deep copy of LogViewerConfig.
func (cfg LogViewerConfig) Clone() LogViewerConfig {
	newOrder := append([]string(nil), cfg.Order...)
	newEnabled := make(map[string]bool, len(cfg.Enabled))
	for k, v := range cfg.Enabled {
		newEnabled[k] = v
	}
	newFullWidth := make(map[string]bool, len(cfg.FullWidth))
	for k, v := range cfg.FullWidth {
		newFullWidth[k] = v
	}
	return LogViewerConfig{
		Order:      newOrder,
		Enabled:    newEnabled,
		LayoutMode: cfg.LayoutMode,
		FullWidth:  newFullWidth,
	}
}

// BaseStats holds immutable or structural player stats
type BaseStats struct {
	Name         string           `json:"name"`
	BaseInterval time.Duration    `json:"base_interval"`
	CurrentZone  zone.ID          `json:"current_zone"`
	Theme            string           `json:"theme,omitempty"`
	EmojiWidth       int              `json:"emoji_width,omitempty"` // 0: Auto, 1: 1-cell (IDE), 2: 2-cell (Terminal)
	DisableColorWave bool             `json:"disable_color_wave,omitempty"`
	LogFilters       *LogFilterConfig `json:"log_filters,omitempty"`
	LogViewer    *LogViewerConfig `json:"log_viewer,omitempty"`
}

// CombatStats holds dynamic combat attributes
type CombatStats struct {
	Level       int64         `json:"level"`
	XP          float64       `json:"xp"`
	MaxHP       int64         `json:"max_hp"`
	HP          int64         `json:"hp"`
	Hit         int64         `json:"hit"`
	Chance      float64       `json:"chance"`
	CritChance  float64       `json:"crit_chance"`
	CritDamage  float64       `json:"crit_damage"`
	Lifesteal       float64       `json:"lifesteal"`
	DoubleHit       float64       `json:"double_hit"`
	XPBonus         float64       `json:"xp_bonus,omitempty"`
	SpellPower      float64       `json:"spell_power,omitempty"`
	SpellDamage     float64       `json:"spell_damage,omitempty"`
	SpellVamp       float64       `json:"spell_vamp,omitempty"`
	ReviveDelay     time.Duration `json:"revive_delay"`
	RegenInterval   time.Duration `json:"regen_interval"`
	RegenRate       float64       `json:"regen_rate"`
	Interval        time.Duration `json:"interval"`
	IsReviving      bool          `json:"is_reviving,omitempty"`
	ReviveRemaining time.Duration `json:"revive_remaining,omitempty"`
}

// Gems tracks the player's elemental sorcery gems across the 4 schools.
type Gems struct {
	Earth int64 `json:"earth"`
	Fire  int64 `json:"fire"`
	Water int64 `json:"water"`
	Wind  int64 `json:"wind"`
}

// Total returns the cumulative count of all gems across all elements.
func (g Gems) Total() int64 {
	return g.Earth + g.Fire + g.Water + g.Wind
}

// Get returns the gem count for a specific elemental school.
func (g Gems) Get(el sorcery.Element) int64 {
	switch el {
	case sorcery.Earth:
		return g.Earth
	case sorcery.Fire:
		return g.Fire
	case sorcery.Water:
		return g.Water
	case sorcery.Wind:
		return g.Wind
	default:
		return 0
	}
}

// Resources holds dynamic currencies owned by the player
type Resources struct {
	Iron             int64 `json:"iron"`
	Silver           int64 `json:"silver"`
	Gold             int64 `json:"gold"`
	Ticket           int64 `json:"ticket"`
	NightCrystal     int64 `json:"night_crystal,omitempty"`
	CompanionCrystal int64 `json:"companion_crystal,omitempty"`
	Gems             Gems  `json:"gems"`
}

// Metadata holds character creation timestamps and cumulative playtime tracking.
type Metadata struct {
	CreatedAt  time.Time     `json:"createdAt"`
	TimePlayed time.Duration `json:"timePlayed"`
	LastSaved  time.Time     `json:"lastSaved,omitempty"`
}

// UpgradeType identifies the specific player stat upgrade being purchased.
type UpgradeType int

const (
	// UpgradeMaxHP increases maximum player health and grants an immediate heal.
	UpgradeMaxHP UpgradeType = iota + 1
	// UpgradeHit increases base attack power.
	UpgradeHit
	// UpgradeHitChance increases attack accuracy percentage.
	UpgradeHitChance
	// UpgradeSpeed reduces attack interval.
	UpgradeSpeed
	// UpgradeCritChance increases critical hit probability.
	UpgradeCritChance
	// UpgradeCritDamage increases critical strike multiplier.
	UpgradeCritDamage
	// UpgradeAutoHealer speeds up revival and increases passive health regen.
	UpgradeAutoHealer
	// UpgradeLifesteal increases the percentage of damage healed on hit.
	UpgradeLifesteal
	// UpgradeDoubleHit increases the chance for an attack to strike twice.
	UpgradeDoubleHit
	// UpgradeXPBonus increases experience gained from defeating enemies (up to +100% at Level 99).
	UpgradeXPBonus
	// UpgradeSpellPower increases sorcery strike and DoT damage as well as spell healing (up to +100% at Level 99).
	UpgradeSpellPower
	// UpgradeSpellVamp heals the player for a percentage of spell damage dealt.
	UpgradeSpellVamp
)

// UpgradeSpellDamage is an alias for UpgradeSpellPower.
const UpgradeSpellDamage = UpgradeSpellPower

// MaxUpgradeLevel defines the highest level achievable for any upgrade.
const MaxUpgradeLevel = 99

// AllUpgradeTypes contains every available player upgrade type.
var AllUpgradeTypes = []UpgradeType{
	UpgradeMaxHP,
	UpgradeHit,
	UpgradeHitChance,
	UpgradeSpeed,
	UpgradeCritChance,
	UpgradeCritDamage,
	UpgradeAutoHealer,
	UpgradeLifesteal,
	UpgradeDoubleHit,
	UpgradeXPBonus,
	UpgradeSpellPower,
	UpgradeSpellVamp,
}

// Name returns the human-readable display name of the upgrade.
func (u UpgradeType) Name() string {
	switch u {
	case UpgradeMaxHP:
		return "Max Health"
	case UpgradeHit:
		return "Hit Damage"
	case UpgradeHitChance:
		return "Hit Chance"
	case UpgradeSpeed:
		return "Attack Speed"
	case UpgradeCritChance:
		return "Crit Chance"
	case UpgradeCritDamage:
		return "Crit Damage"
	case UpgradeAutoHealer:
		return "Auto-Healer"
	case UpgradeLifesteal:
		return "Lifesteal"
	case UpgradeDoubleHit:
		return "Double Hit"
	case UpgradeXPBonus:
		return "XP Scaling"
	case UpgradeSpellPower:
		return "Spell Power"
	case UpgradeSpellVamp:
		return "Spell Vamp"
	default:
		return "Unknown"
	}
}

// UpgradeGain records a single upgrade increment granted during a ticket roll.
type UpgradeGain struct {
	Type     UpgradeType `json:"type"`
	Name     string      `json:"name"`
	NewLevel int         `json:"new_level"`
	Message  string      `json:"message"`
}

// TicketRollResult contains the outcome of redeeming a ticket for upgrade rolls.
type TicketRollResult struct {
	Success        bool          `json:"success"`
	Message        string        `json:"message"`
	NumUpgrades    int           `json:"num_upgrades"`
	IsMilestone    bool          `json:"is_milestone"`
	UpgradesGained []UpgradeGain `json:"upgrades_gained"`
}

// UpgradeLevels represents the current upgrade level achieved for each stat.
type UpgradeLevels struct {
	MaxHP       int `json:"max_hp"`
	Hit         int `json:"hit"`
	HitChance   int `json:"hit_chance"`
	Speed       int `json:"speed"`
	CritChance  int `json:"crit_chance"`
	CritDamage  int `json:"crit_damage"`
	AutoHealer  int `json:"auto_healer"`
	Lifesteal   int `json:"lifesteal"`
	DoubleHit   int `json:"double_hit"`
	XPBonus     int `json:"xp_bonus,omitempty"`
	SpellPower  int `json:"spell_power,omitempty"`
	SpellDamage int `json:"spell_damage,omitempty"`
	SpellVamp   int `json:"spell_vamp,omitempty"`
}

// Get returns the current level of a specified upgrade type.
func (u UpgradeLevels) Get(t UpgradeType) int {
	switch t {
	case UpgradeMaxHP:
		return u.MaxHP
	case UpgradeHit:
		return u.Hit
	case UpgradeHitChance:
		return u.HitChance
	case UpgradeSpeed:
		return u.Speed
	case UpgradeCritChance:
		return u.CritChance
	case UpgradeCritDamage:
		return u.CritDamage
	case UpgradeAutoHealer:
		return u.AutoHealer
	case UpgradeLifesteal:
		return u.Lifesteal
	case UpgradeDoubleHit:
		return u.DoubleHit
	case UpgradeXPBonus:
		return u.XPBonus
	case UpgradeSpellPower:
		return max(u.SpellPower, u.SpellDamage)
	case UpgradeSpellVamp:
		return u.SpellVamp
	default:
		return 0
	}
}

// TotalPurchased returns the total number of purchased upgrade levels across all 12 upgrade stats.
func (u UpgradeLevels) TotalPurchased() int {
	return u.MaxHP + u.Hit + u.HitChance + u.Speed + u.CritChance + u.CritDamage + u.AutoHealer + u.Lifesteal + u.DoubleHit + u.XPBonus + max(u.SpellPower, u.SpellDamage) + u.SpellVamp
}

// MaxPurchasable returns the maximum total upgrade levels possible (12 stats * 99 = 1188).
func (u UpgradeLevels) MaxPurchasable() int {
	return len(AllUpgradeTypes) * MaxUpgradeLevel
}

// CompletionPct calculates the percentage of total upgrades purchased (0.0 to 100.0).
func (u UpgradeLevels) CompletionPct() float64 {
	maxUpgrades := u.MaxPurchasable()
	if maxUpgrades <= 0 {
		return 0.0
	}
	return float64(u.TotalPurchased()) / float64(maxUpgrades) * 100.0
}

// UpgradeCost encapsulates the required quantities of each currency for an upgrade level.
type UpgradeCost struct {
	Iron   int64 `json:"iron"`
	Silver int64 `json:"silver"`
	Gold   int64 `json:"gold"`
	Ticket int64 `json:"ticket"`
}

// CalculateUpgradeCost determines the tiered resource cost for purchasing the next level (0-98).
func CalculateUpgradeCost(level int) UpgradeCost {
	level = max(0, level)
	if level >= MaxUpgradeLevel {
		return UpgradeCost{}
	}

	L := int64(level)

	switch {
	case level < 10:
		// Tier 1: Iron only (5 -> 194 Iron)
		return UpgradeCost{
			Iron: 5 + L*3 + L*L*2,
		}
	case level < 25:
		// Tier 2: Iron + higher Silver (238 -> 1,400 Iron | 269 -> 1,795 Silver)
		offset := L - 9
		return UpgradeCost{
			Iron:   200 + offset*35 + offset*offset*3,
			Silver: 220 + offset*45 + offset*offset*4,
		}
	case level < 50:
		// Tier 3: Heavy Iron + even more Silver (1,565 -> 6,125 Iron | 1,997 -> 8,525 Silver)
		offset := L - 24
		return UpgradeCost{
			Iron:   1500 + offset*60 + offset*offset*5,
			Silver: 1900 + offset*90 + offset*offset*7,
		}
	case level < 79:
		// Tier 4: Iron < Silver < Gold (6,640 -> 10,560 Iron | 8,986 -> 19,066 Silver | 9,728 -> 22,608 Gold)
		offset := L - 49
		return UpgradeCost{
			Iron:   6500 + offset*140,
			Silver: 8800 + offset*180 + offset*offset*6,
			Gold:   9500 + offset*220 + offset*offset*8,
		}
	default:
		// Tier 5 (Final 20%, Lvl 79-98 -> 80-99): Exponential Iron/Silver/Gold curve, no Tickets
		// (11,616 -> 71,042 Iron | 21,354 -> 183,916 Silver | 25,773 -> 310,713 Gold)
		offset := float64(L - 78)
		return UpgradeCost{
			Iron:   int64(math.Round(10560.0 * math.Pow(1.10, offset))),
			Silver: int64(math.Round(19066.0 * math.Pow(1.12, offset))),
			Gold:   int64(math.Round(22608.0 * math.Pow(1.14, offset))),
		}
	}
}

// PrestigeUpgradeType identifies a specific stat that can be endlessly improved in the Prestige system past level 99.
type PrestigeUpgradeType int

const (
	PrestigeMaxHP PrestigeUpgradeType = iota + 1
	PrestigeHit
	PrestigeSpeed
	PrestigeCritDamage
	PrestigeAutoHealer
	PrestigeLifesteal
	PrestigeDoubleHit
	PrestigeXPBonus
	PrestigeSpellPower
	PrestigeSpellVamp
)

// PrestigeSpellDamage is an alias for PrestigeSpellPower.
const PrestigeSpellDamage = PrestigeSpellPower

// AllPrestigeUpgradeTypes contains all allowed prestige stat upgrade types.
var AllPrestigeUpgradeTypes = []PrestigeUpgradeType{
	PrestigeMaxHP,
	PrestigeHit,
	PrestigeSpeed,
	PrestigeCritDamage,
	PrestigeAutoHealer,
	PrestigeLifesteal,
	PrestigeDoubleHit,
	PrestigeXPBonus,
	PrestigeSpellPower,
	PrestigeSpellVamp,
}

// Name returns the human-readable display name for the prestige upgrade.
func (u PrestigeUpgradeType) Name() string {
	switch u {
	case PrestigeMaxHP:
		return "Max Health"
	case PrestigeHit:
		return "Hit Damage"
	case PrestigeSpeed:
		return "Attack Speed"
	case PrestigeCritDamage:
		return "Crit Damage"
	case PrestigeAutoHealer:
		return "Auto-Healer"
	case PrestigeLifesteal:
		return "Lifesteal"
	case PrestigeDoubleHit:
		return "Double Hit"
	case PrestigeXPBonus:
		return "XP Scaling"
	case PrestigeSpellPower:
		return "Spell Power"
	case PrestigeSpellVamp:
		return "Spell Vamp"
	default:
		return "Unknown"
	}
}

// PrestigeUpgrades tracks purchased levels in the endless prestige stat system.
type PrestigeUpgrades struct {
	MaxHP       int `json:"max_hp"`
	Hit         int `json:"hit"`
	Speed       int `json:"speed,omitempty"`
	CritDamage  int `json:"crit_damage"`
	AutoHealer  int `json:"auto_healer"`
	Lifesteal   int `json:"lifesteal"`
	DoubleHit   int `json:"double_hit"`
	XPBonus     int `json:"xp_bonus,omitempty"`
	SpellPower  int `json:"spell_power,omitempty"`
	SpellDamage int `json:"spell_damage,omitempty"`
	SpellVamp   int `json:"spell_vamp,omitempty"`
}

// Get returns the current prestige level for the specified stat.
func (p PrestigeUpgrades) Get(t PrestigeUpgradeType) int {
	switch t {
	case PrestigeMaxHP:
		return p.MaxHP
	case PrestigeHit:
		return p.Hit
	case PrestigeSpeed:
		return p.Speed
	case PrestigeCritDamage:
		return p.CritDamage
	case PrestigeAutoHealer:
		return p.AutoHealer
	case PrestigeLifesteal:
		return p.Lifesteal
	case PrestigeDoubleHit:
		return p.DoubleHit
	case PrestigeXPBonus:
		return p.XPBonus
	case PrestigeSpellPower:
		return max(p.SpellPower, p.SpellDamage)
	case PrestigeSpellVamp:
		return p.SpellVamp
	default:
		return 0
	}
}

// TotalPurchased returns the cumulative total of all prestige upgrades bought.
func (p PrestigeUpgrades) TotalPurchased() int {
	return p.MaxHP + p.Hit + p.Speed + p.CritDamage + p.AutoHealer + p.Lifesteal + p.DoubleHit + p.XPBonus + max(p.SpellPower, p.SpellDamage) + p.SpellVamp
}

// CalculatePrestigeUpgradeCost returns the Night Crystal (🔮) cost for advancing a prestige stat from level to level+1.
func CalculatePrestigeUpgradeCost(level int) int64 {
	level = max(0, level)
	L := int64(level + 1)
	return 40000 + L*4500 + L*L*500
}

// CalculatePrestigeSpellCost returns the elemental gem cost for transcending a spell past Level 99.
func CalculatePrestigeSpellCost(level int64) int64 {
	level = max(int64(sorcery.MaxSpellLevel), level)
	offset := level - int64(sorcery.MaxSpellLevel)
	return 500 + offset*150
}

// SpellMetaStats tracks lifetime usage, damage dealt, and healing done for an individual spell.
type SpellMetaStats struct {
	Casts       int64 `json:"casts"`
	DamageDealt int64 `json:"damage_dealt"`
	HealingDone int64 `json:"healing_done"`
}

// MetaStats tracks lifetime player achievements, combat records, resource flows, and bestiary kills.
type MetaStats struct {
	TotalXPGained          float64                   `json:"total_xp_gained"`
	TotalEnemiesDefeated   int64                     `json:"total_enemies_defeated"`
	TotalTimesFallen       int64                     `json:"total_times_fallen"`
	TotalUpgradesPurchased int64                     `json:"total_upgrades_purchased"`
	TotalDamageDealt       int64                     `json:"total_damage_dealt"`
	TotalSpellsCast        int64                     `json:"total_spells_cast"`
	TotalSpellDamageDealt  int64                     `json:"total_spell_damage_dealt"`
	TotalSpellHealingDone  int64                     `json:"total_spell_healing_done"`
	IronGained             int64                     `json:"iron_gained"`
	IronSpent              int64                     `json:"iron_spent"`
	SilverGained           int64                     `json:"silver_gained"`
	SilverSpent            int64                     `json:"silver_spent"`
	GoldGained             int64                     `json:"gold_gained"`
	GoldSpent              int64                     `json:"gold_spent"`
	TicketGained           int64                     `json:"ticket_gained"`
	TicketSpent            int64                     `json:"ticket_spent"`
	TicketsRedeemed           int64                     `json:"tickets_redeemed"`
	GemsGained                Gems                      `json:"gems_gained"`
	GemsSpent                 Gems                      `json:"gems_spent"`
	EnemyDefeats              map[string]int64          `json:"enemy_defeats"`
	SpellStats                map[string]SpellMetaStats `json:"spell_stats,omitempty"`
	AbysmStreak               int64                     `json:"abysm_streak,omitempty"`
	AbysmBestStreak           int64                     `json:"abysm_best_streak,omitempty"`
	AbysmTotalDefeats         int64                     `json:"abysm_total_defeats,omitempty"`
	NightCrystalsGained       int64                     `json:"night_crystals_gained,omitempty"`
	NightCrystalsSpent        int64                     `json:"night_crystals_spent,omitempty"`
	CompanionCrystalsGained   int64                     `json:"companion_crystals_gained,omitempty"`
	CompanionCrystalsSpent    int64                     `json:"companion_crystals_spent,omitempty"`
	PrestigeTicketsRolled     int64                     `json:"prestige_tickets_rolled,omitempty"`
	PrestigeUpgradesPurchased int64                     `json:"prestige_upgrades_purchased,omitempty"`
}

// SessionStats tracks statistics accumulated during the current play session.
type SessionStats struct {
	StartTime           time.Time `json:"start_time"`
	EnemyDefeats        int64     `json:"enemy_defeats"`
	PlayerDefeats       int64     `json:"player_defeats"`
	XPGained            float64   `json:"xp_gained"`
	IronGained          int64     `json:"iron_gained"`
	SilverGained        int64     `json:"silver_gained"`
	GoldGained          int64     `json:"gold_gained"`
	TicketsGained           int64     `json:"tickets_gained"`
	NightCrystalsGained     int64     `json:"night_crystals_gained,omitempty"`
	CompanionCrystalsGained int64     `json:"companion_crystals_gained,omitempty"`
	GemsGained              Gems      `json:"gems_gained"`
	UpgradesPurchased   int64     `json:"upgrades_purchased"`
	PetHits             int64     `json:"pet_hits,omitempty"`
	PetDamage           int64     `json:"pet_damage,omitempty"`
	PetDefeats          int64     `json:"pet_defeats,omitempty"`
}

// ZoneProgress tracks player mastery level, accumulated XP, and consecutive non-boss encounters within a specific zone.
type ZoneProgress struct {
	Level         int64   `json:"level"`
	XP            float64 `json:"xp"`
	BossPityCount int64   `json:"boss_pity_count,omitempty"`
}

// MaxZoneLevel defines the maximum achievable mastery level for any zone.
const MaxZoneLevel int64 = 99

// MaxZoneBonusPercent is the maximum percentage bonus granted to XP and resource drops (20%).
const MaxZoneBonusPercent float64 = 0.20

// MaxZoneRatMultiplier is the maximum spawn chance multiplier for Rare/Boss/Rat enemies at max zone mastery (3.0x).
const MaxZoneRatMultiplier float64 = 3.0

// BossPityThreshold is the number of consecutive non-boss encounters in a zone before a boss spawn is guaranteed.
const BossPityThreshold int64 = 250

// RequiredZoneXP returns the XP required for a zone to advance from level to level+1.
// Scales smoothly where lower levels require modest XP and higher levels require significantly more.
func RequiredZoneXP(level int64) float64 {
	if level < 1 {
		level = 1
	}
	L := float64(level)
	return math.Floor(50.0*L + 15.0*L*L + 2.0*math.Pow(L, 2.5))
}

// ZoneBonusPercent calculates the percentage increase (0.0 to 0.20) for XP and drops based on zone level (1 to 99).
// Level 1 = 0%, Level 50 = 10%, Level 99 = 20%.
func ZoneBonusPercent(level int64) float64 {
	if level <= 1 {
		return 0.0
	}
	if level >= MaxZoneLevel {
		return MaxZoneBonusPercent
	}
	return float64(level-1) / float64(MaxZoneLevel-1) * MaxZoneBonusPercent
}

// ZoneRatMultiplier calculates the multiplier (1.0x to 3.0x) for treasure rat encounter chances based on zone mastery level (1 to 99).
// Level 1 = 1.0x (base chance), Level 50 = 2.0x, Level 99 = 3.0x.
func ZoneRatMultiplier(level int64) float64 {
	if level <= 1 {
		return 1.0
	}
	if level >= MaxZoneLevel {
		return MaxZoneRatMultiplier
	}
	return 1.0 + float64(level-1)/float64(MaxZoneLevel-1)*(MaxZoneRatMultiplier-1.0)
}

// SaveData is the serialized format saved to disk
type SaveData struct {
	Base            BaseStats                   `json:"base"`
	Stats           CombatStats                 `json:"stats"`
	Resources       Resources                   `json:"resources"`
	Upgrades        UpgradeLevels               `json:"upgrades"`
	Prestige        PrestigeUpgrades            `json:"prestige,omitempty"`
	Metadata        Metadata                    `json:"metadata"`
	Meta            MetaStats                   `json:"meta"`
	ZoneProgress    map[string]ZoneProgress     `json:"zone_progress,omitempty"`
	EquippedPet     string                      `json:"equipped_pet,omitempty"`
	Pets            map[string]pet.Progress     `json:"pets,omitempty"`
	EquippedSorcery string                      `json:"equipped_sorcery,omitempty"`
	Spells          map[string]sorcery.Progress `json:"spells,omitempty"`
}

// Snapshot is an un-locked, read-only copy for UI/Autosaving/Combat ticks
type Snapshot struct {
	BaseStats
	CombatStats
	Resources
	Upgrades           UpgradeLevels
	Prestige           PrestigeUpgrades
	Metadata           Metadata
	Meta               MetaStats
	Session            SessionStats
	ZoneProgress       map[zone.ID]ZoneProgress
	EquippedPet        string
	Pets               map[string]pet.Progress
	Pet                *pet.Snapshot
	EquippedSorcery    string
	Spells             map[string]sorcery.Progress
	Sorcery            *sorcery.Snapshot
	Achievements           []AchievementStatus
	AchievementBonuses     AchievementBonuses
	ActiveSpellBuff        *ActiveSpellBuff
	SpellCooldownRemaining time.Duration
	SorceryCache           *sorcery.Cache
}

// ActiveSpellBuff captures an ephemeral temporary elemental buff during combat.
type ActiveSpellBuff struct {
	SpellID        string        `json:"spell_id"`
	SpellName      string        `json:"spell_name"`
	Icon           string        `json:"icon"`
	Description    string        `json:"description"`
	BonusCrit      float64       `json:"bonus_crit"`
	BonusCritDmg   float64       `json:"bonus_crit_dmg"`
	BonusSpeed     float64       `json:"bonus_speed"`
	BonusPetSpeed  float64       `json:"bonus_pet_speed,omitempty"`
	IsHoT          bool          `json:"is_hot,omitempty"`
	IsCrit         bool          `json:"is_crit,omitempty"`
	HealPerTick    int64         `json:"heal_per_tick,omitempty"`
	TicksRemaining int           `json:"ticks_remaining,omitempty"`
	NextTickAt     time.Time     `json:"next_tick_at,omitempty"`
	CooldownAfter  time.Duration `json:"cooldown_after,omitempty"`
	ExpiresAt      time.Time     `json:"expires_at"`
}

// TicketsUntilBonus returns how many ticket redemptions remain until the next guaranteed 3+ bonus roll.
func (s Snapshot) TicketsUntilBonus() int {
	rem := int(s.Meta.TicketsRedeemed % 5)
	return 5 - rem
}

// Player is the dynamic, thread-safe actor in memory
type Player struct {
	mu sync.RWMutex

	base            BaseStats
	stats           CombatStats
	resources       Resources
	upgrades        UpgradeLevels
	prestige        PrestigeUpgrades
	metadata        Metadata
	meta            MetaStats
	session         SessionStats
	zoneProgress    map[zone.ID]ZoneProgress
	equippedPet     string
	pets            map[string]pet.Progress
	petCache        *pet.Cache
	equippedSorcery      string
	spells               map[string]sorcery.Progress
	sorceryCache         *sorcery.Cache
	activeSpellBuff      ActiveSpellBuff
	spellCooldownSpellID string
	spellCooldownUntil   time.Time
	reviveEnd            time.Time
}

// NewPlayer constructs a brand-new player with starting default attributes and empty resources.
func NewPlayer(name string) *Player {
	defFilters := DefaultLogFilterConfig()
	defViewer := DefaultLogViewerConfig()
	return &Player{
		base: BaseStats{
			Name:         name,
			BaseInterval: 5 * time.Second,
			CurrentZone:  zone.ProsperingGrounds,
			LogFilters:   &defFilters,
			LogViewer:    &defViewer,
		},
		stats: CombatStats{
			Level:       1,
			XP:          0.0,
			MaxHP:       100,
			HP:          100,
			Hit:         15,
			Chance:      0.75,
			CritChance:  0.0,
			CritDamage:  0.20,
			Lifesteal:     0.0,
			DoubleHit:     0.0,
			ReviveDelay:   60 * time.Second,
			RegenInterval: 60 * time.Second,
			RegenRate:     0.01,
			Interval:      5 * time.Second,
		},
		resources: Resources{
			Iron:   0,
			Silver: 0,
			Gold:   0,
			Ticket: 0,
		},
		upgrades: UpgradeLevels{},
		metadata: Metadata{
			CreatedAt:  time.Now(),
			TimePlayed: 0,
		},
		meta: MetaStats{
			EnemyDefeats: make(map[string]int64),
			SpellStats:   make(map[string]SpellMetaStats),
		},
		session: SessionStats{
			StartTime: time.Now(),
		},
		zoneProgress: make(map[zone.ID]ZoneProgress),
		equippedPet:  "trusty_mouse",
		pets: map[string]pet.Progress{
			"trusty_mouse": {Level: 1, XP: 0},
		},
		equippedSorcery: "",
		spells:          make(map[string]sorcery.Progress),
	}
}

// NewPlayerFromSave reconstructs an active Player instance from deserialized save slot data.
func NewPlayerFromSave(data SaveData) *Player {
	stats := data.Stats
	if stats.MaxHP <= 0 || (stats.MaxHP == 100000 && data.Upgrades.MaxHP == 0) {
		stats.MaxHP = 100
		stats.HP = 100
	}
	if stats.Hit <= 0 || (stats.Hit == 50 && data.Upgrades.Hit == 0) {
		stats.Hit = 15
	}
	if stats.Interval <= 0 || (stats.Interval == 4*time.Second && data.Upgrades.Speed == 0) {
		stats.Interval = 5 * time.Second
	}
	if stats.Chance <= 0 {
		stats.Chance = 0.75
	}
	if stats.CritDamage <= 0 {
		stats.CritDamage = 0.20
	}
	if stats.DoubleHit < 0 {
		stats.DoubleHit = 0.0
	}
	if stats.DoubleHit > 0.15 && data.Upgrades.DoubleHit <= MaxUpgradeLevel {
		stats.DoubleHit = 0.15
	}
	if stats.DoubleHit == 0 && data.Upgrades.DoubleHit > 0 {
		stats.DoubleHit = math.Round((float64(data.Upgrades.DoubleHit)*0.15/float64(MaxUpgradeLevel))*10000) / 10000
	}
	if stats.XPBonus < 0 {
		stats.XPBonus = 0.0
	}
	if stats.XPBonus == 0 && (data.Upgrades.XPBonus > 0 || data.Prestige.XPBonus > 0) {
		baseXP := min(1.0, math.Round((float64(data.Upgrades.XPBonus)*1.0/float64(MaxUpgradeLevel))*10000)/10000)
		stats.XPBonus = math.Round((baseXP+float64(data.Prestige.XPBonus)*0.01)*10000) / 10000
	}
	if stats.SpellPower == 0 && stats.SpellDamage > 0 {
		stats.SpellPower = stats.SpellDamage
	}
	if stats.SpellDamage == 0 && stats.SpellPower > 0 {
		stats.SpellDamage = stats.SpellPower
	}
	if stats.SpellPower < 0 {
		stats.SpellPower = 0.0
		stats.SpellDamage = 0.0
	}
	spellLvl := max(data.Upgrades.SpellPower, data.Upgrades.SpellDamage)
	prestigeSpellLvl := max(data.Prestige.SpellPower, data.Prestige.SpellDamage)
	if stats.SpellPower == 0 && (spellLvl > 0 || prestigeSpellLvl > 0) {
		baseSpell := min(1.0, math.Round((float64(spellLvl)*1.0/float64(MaxUpgradeLevel))*10000)/10000)
		stats.SpellPower = math.Round((baseSpell+float64(prestigeSpellLvl)*0.01)*10000) / 10000
		stats.SpellDamage = stats.SpellPower
	}
	if stats.SpellVamp < 0 {
		stats.SpellVamp = 0.0
	}
	if stats.SpellVamp == 0 && (data.Upgrades.SpellVamp > 0 || data.Prestige.SpellVamp > 0) {
		baseVamp := min(0.20, math.Round((float64(data.Upgrades.SpellVamp)*0.20/float64(MaxUpgradeLevel))*10000)/10000)
		stats.SpellVamp = min(0.50, math.Round((baseVamp+float64(data.Prestige.SpellVamp)*0.001)*10000)/10000)
	}
	if stats.ReviveDelay <= 0 || (stats.ReviveDelay == 10*time.Second && data.Upgrades.AutoHealer == 0) {
		stats.ReviveDelay = 60 * time.Second
	}
	if stats.RegenInterval <= 0 {
		stats.RegenInterval = 60 * time.Second
	}
	if stats.RegenRate <= 0 || (stats.RegenRate == 0.02 && data.Upgrades.AutoHealer == 0) {
		stats.RegenRate = 0.01
	}

	if stats.HP <= 0 || stats.IsReviving {
		stats.HP = 0
		stats.IsReviving = true
		if stats.ReviveRemaining <= 0 {
			stats.ReviveRemaining = stats.ReviveDelay
		}
		if stats.ReviveRemaining <= 0 {
			stats.ReviveRemaining = 60 * time.Second
		}
	} else {
		stats.IsReviving = false
		stats.ReviveRemaining = 0
	}

	base := data.Base
	if base.CurrentZone == zone.Unknown {
		base.CurrentZone = zone.ProsperingGrounds
	}
	if base.BaseInterval <= 0 {
		base.BaseInterval = 5 * time.Second
	}
	if base.LogFilters == nil {
		defFilters := DefaultLogFilterConfig()
		base.LogFilters = &defFilters
	}
	if base.LogViewer == nil {
		defViewer := DefaultLogViewerConfig()
		base.LogViewer = &defViewer
	} else {
		base.LogViewer.Normalize()
	}

	meta := data.Meta
	if meta.EnemyDefeats == nil {
		meta.EnemyDefeats = make(map[string]int64)
	}
	if meta.SpellStats == nil {
		meta.SpellStats = make(map[string]SpellMetaStats)
	}

	zoneProgress := make(map[zone.ID]ZoneProgress)
	if data.ZoneProgress != nil {
		for k, v := range data.ZoneProgress {
			zID := zone.FromString(k)
			if zID != zone.Unknown {
				if v.Level <= 0 {
					v.Level = 1
				}
				if v.Level > MaxZoneLevel {
					v.Level = MaxZoneLevel
				}
				if v.Level == MaxZoneLevel {
					v.XP = 0
				}
				zoneProgress[zID] = v
			}
		}
	}

	pets := make(map[string]pet.Progress)
	if data.Pets != nil {
		for k, v := range data.Pets {
			if v.Level <= 0 {
				v.Level = 1
			}
			if v.Level > pet.MaxPetLevel && k != "chuck" {
				v.Level = pet.MaxPetLevel
			}
			pets[k] = v
		}
	}
	if _, ok := pets["trusty_mouse"]; !ok {
		pets["trusty_mouse"] = pet.Progress{Level: 1, XP: 0}
	}

	equipped := data.EquippedPet
	if equipped == "" && data.Pets == nil {
		equipped = "trusty_mouse"
	}

	spells := make(map[string]sorcery.Progress)
	if data.Spells != nil {
		for k, v := range data.Spells {
			if v.Level <= 0 && v.Unlocked {
				v.Level = 1
			}
			spells[k] = v
		}
	}

	p := &Player{
		base:            base,
		stats:           stats,
		resources:       data.Resources,
		upgrades:        data.Upgrades,
		prestige:        data.Prestige,
		metadata:        data.Metadata,
		meta:            meta,
		session: SessionStats{
			StartTime: time.Now(),
		},
		zoneProgress:    zoneProgress,
		equippedPet:     equipped,
		pets:            pets,
		equippedSorcery: data.EquippedSorcery,
		spells:          spells,
	}
	if stats.IsReviving && stats.ReviveRemaining > 0 {
		p.reviveEnd = time.Now().Add(stats.ReviveRemaining)
	}
	return p
}

// --- Thread-Safe Methods ---

// AddPlayTime safely increments the total time played
func (p *Player) AddPlayTime(delta time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.metadata.TimePlayed += delta
}

// SetLastSaved safely sets the timestamp when the character was saved to disk.
func (p *Player) SetLastSaved(t time.Time) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.metadata.LastSaved = t
}

// LastSaved returns the timestamp when the character was saved to disk.
func (p *Player) LastSaved() time.Time {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.metadata.LastSaved
}

// ResetSessionStats clears current session counters and resets the session start timer.
func (p *Player) ResetSessionStats() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.session = SessionStats{
		StartTime: time.Now(),
	}
}

// SessionStats returns a point-in-time copy of current session statistics.
func (p *Player) SessionStats() SessionStats {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.session
}

// Snapshot grabs an atomic point-in-time copy of the player's full state
func (p *Player) Snapshot() Snapshot {
	p.mu.RLock()
	defer p.mu.RUnlock()
	stats := p.stats
	stats.XP = max(0, stats.XP)
	stats.HP = max(0, stats.HP)
	if stats.IsReviving && !p.reviveEnd.IsZero() {
		stats.ReviveRemaining = max(0, time.Until(p.reviveEnd))
	}

	metaCopy := p.meta
	metaCopy.EnemyDefeats = maps.Clone(p.meta.EnemyDefeats)
	if p.meta.SpellStats != nil {
		metaCopy.SpellStats = maps.Clone(p.meta.SpellStats)
	} else {
		metaCopy.SpellStats = make(map[string]SpellMetaStats)
	}

	var zpCopy map[zone.ID]ZoneProgress
	if p.zoneProgress != nil {
		zpCopy = maps.Clone(p.zoneProgress)
	} else {
		zpCopy = make(map[zone.ID]ZoneProgress)
	}

	var petsCopy map[string]pet.Progress
	if p.pets != nil {
		petsCopy = maps.Clone(p.pets)
	} else {
		petsCopy = make(map[string]pet.Progress)
	}

	var spellsCopy map[string]sorcery.Progress
	if p.spells != nil {
		spellsCopy = maps.Clone(p.spells)
	} else {
		spellsCopy = make(map[string]sorcery.Progress)
	}

	var petSnap *pet.Snapshot
	if p.equippedPet != "" && p.petCache != nil {
		if petTmpl, ok := p.petCache.Get(p.equippedPet); ok {
			prog := petsCopy[p.equippedPet]
			if prog.Level <= 0 {
				prog.Level = 1
			}
			snap := petTmpl.Snapshot(prog)
			petSnap = &snap

			// Apply passive companion buffs to player effective combat stats
			stats.Hit += snap.BuffHit
			stats.Chance = min(1.0, stats.Chance+snap.BuffChance)
			stats.CritChance = min(1.0, stats.CritChance+snap.BuffCritChance)
			stats.CritDamage += snap.BuffCritDamage
			stats.DoubleHit = min(1.0, stats.DoubleHit+snap.BuffDoubleHit)
			if snap.BuffHPPct > 0 {
				stats.MaxHP = int64(math.Round(float64(stats.MaxHP) * (1.0 + snap.BuffHPPct)))
			}
		}
	}

	achStatuses, achBonuses := EvaluateAchievements(metaCopy, Snapshot{
		BaseStats:   p.base,
		CombatStats: stats,
		Upgrades:    p.upgrades,
		Meta:        metaCopy,
		EquippedPet: p.equippedPet,
		Pets:        petsCopy,
		Pet:         petSnap,
	})

	if achBonuses.AttackPct > 0 {
		stats.Hit = int64(math.Round(float64(stats.Hit) * (1.0 + achBonuses.AttackPct)))
	}
	if achBonuses.HPPct > 0 {
		effectiveMax := int64(math.Round(float64(stats.MaxHP) * (1.0 + achBonuses.HPPct)))
		if stats.HP >= stats.MaxHP {
			stats.HP = effectiveMax
		} else {
			stats.HP = min(effectiveMax, stats.HP)
		}
		stats.MaxHP = effectiveMax
	}
	if achBonuses.CritChance > 0 {
		stats.CritChance = min(1.0, stats.CritChance+achBonuses.CritChance)
	}
	if achBonuses.CritDamage > 0 {
		stats.CritDamage += achBonuses.CritDamage
		stats.CritDamage = math.Round(stats.CritDamage*10000) / 10000
	}
	if achBonuses.DoubleHit > 0 {
		stats.DoubleHit = min(1.0, stats.DoubleHit+achBonuses.DoubleHit)
	}
	if achBonuses.SpellPowerPct > 0 {
		stats.SpellPower += achBonuses.SpellPowerPct
	}
	if achBonuses.PetDamagePct > 0 && petSnap != nil {
		petSnap.Hit = int64(math.Round(float64(petSnap.Hit) * (1.0 + achBonuses.PetDamagePct)))
	}
	stats.SpellDamage = stats.SpellPower
	stats.SpellVamp = p.stats.SpellVamp

	var sorcerySnap *sorcery.Snapshot
	if p.equippedSorcery != "" && p.sorceryCache != nil {
		if spellTmpl, ok := p.sorceryCache.Get(p.equippedSorcery); ok {
			prog := spellsCopy[p.equippedSorcery]
			if prog.Level <= 0 && prog.Unlocked {
				prog.Level = 1
			}
			snap := spellTmpl.SnapshotWithBonus(prog, stats.SpellPower)
			sorcerySnap = &snap
		}
	}

	baseCopy := p.base
	if p.base.LogFilters != nil {
		lfCopy := *p.base.LogFilters
		baseCopy.LogFilters = &lfCopy
	}
	if p.base.LogViewer != nil {
		lvCopy := p.base.LogViewer.Clone()
		baseCopy.LogViewer = &lvCopy
	} else {
		def := DefaultLogFilterConfig()
		baseCopy.LogFilters = &def
	}
	if p.base.LogViewer != nil {
		lvCopy := p.base.LogViewer.Clone()
		baseCopy.LogViewer = &lvCopy
	} else {
		def := DefaultLogViewerConfig()
		baseCopy.LogViewer = &def
	}

	now := time.Now()
	var activeBuff *ActiveSpellBuff
	if p.activeSpellBuff.SpellID != "" {
		if p.activeSpellBuff.IsHoT {
			if p.activeSpellBuff.TicksRemaining > 0 && now.Before(p.activeSpellBuff.ExpiresAt.Add(2*time.Second)) {
				cpy := p.activeSpellBuff
				activeBuff = &cpy
			}
		} else if now.Before(p.activeSpellBuff.ExpiresAt) {
			cpy := p.activeSpellBuff
			activeBuff = &cpy
		}
	}

	var spellCooldownRem time.Duration
	if sorcerySnap != nil {
		if activeBuff != nil && activeBuff.SpellID == sorcerySnap.ID {
			// Cooldown does not start until the active buff is over
			spellCooldownRem = sorcerySnap.Interval
		} else if p.spellCooldownSpellID == sorcerySnap.ID && !p.spellCooldownUntil.IsZero() {
			rem := p.spellCooldownUntil.Sub(now)
			if rem > 0 {
				spellCooldownRem = min(rem, sorcerySnap.Interval)
			}
		} else {
			spellCooldownRem = sorcerySnap.Interval
		}
	}

	return Snapshot{
		BaseStats:              baseCopy,
		CombatStats:            stats,
		Resources:              p.resources,
		Upgrades:               p.upgrades,
		Prestige:               p.prestige,
		Metadata:               p.metadata,
		Meta:                   metaCopy,
		Session:                p.session,
		ZoneProgress:           zpCopy,
		EquippedPet:            p.equippedPet,
		Pets:                   petsCopy,
		Pet:                    petSnap,
		EquippedSorcery:        p.equippedSorcery,
		Spells:                 spellsCopy,
		Sorcery:                sorcerySnap,
		Achievements:           achStatuses,
		AchievementBonuses:     achBonuses,
		ActiveSpellBuff:        activeBuff,
		SpellCooldownRemaining: spellCooldownRem,
		SorceryCache:           p.sorceryCache,
	}
}

// SaveData grabs an atomic serializable export of player state
func (p *Player) SaveData() SaveData {
	p.mu.RLock()
	defer p.mu.RUnlock()

	baseCopy := p.base
	if p.base.LogFilters != nil {
		lfCopy := *p.base.LogFilters
		baseCopy.LogFilters = &lfCopy
	}
	if p.base.LogViewer != nil {
		lvCopy := p.base.LogViewer.Clone()
		baseCopy.LogViewer = &lvCopy
	}

	metaCopy := p.meta
	metaCopy.EnemyDefeats = maps.Clone(p.meta.EnemyDefeats)
	if p.meta.SpellStats != nil {
		metaCopy.SpellStats = maps.Clone(p.meta.SpellStats)
	} else {
		metaCopy.SpellStats = make(map[string]SpellMetaStats)
	}

	var zp map[string]ZoneProgress
	if len(p.zoneProgress) > 0 {
		zp = make(map[string]ZoneProgress, len(p.zoneProgress))
		for k, v := range p.zoneProgress {
			if k != zone.Unknown {
				zp[k.Key()] = v
			}
		}
	}

	var petsCopy map[string]pet.Progress
	if len(p.pets) > 0 {
		petsCopy = maps.Clone(p.pets)
	}

	var spellsCopy map[string]sorcery.Progress
	if len(p.spells) > 0 {
		spellsCopy = maps.Clone(p.spells)
	}

	stats := p.stats
	if stats.IsReviving && !p.reviveEnd.IsZero() {
		stats.ReviveRemaining = max(0, time.Until(p.reviveEnd))
	}

	return SaveData{
		Base:            p.base,
		Stats:           stats,
		Resources:       p.resources,
		Upgrades:        p.upgrades,
		Prestige:        p.prestige,
		Metadata:        p.metadata,
		Meta:            metaCopy,
		ZoneProgress:    zp,
		EquippedPet:     p.equippedPet,
		Pets:            petsCopy,
		EquippedSorcery: p.equippedSorcery,
		Spells:          spellsCopy,
	}
}

// CurrentZone safely retrieves the player's active zone
func (p *Player) CurrentZone() zone.ID {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.base.CurrentZone == zone.Unknown {
		return zone.ProsperingGrounds
	}
	return p.base.CurrentZone
}

// SetZone attempts to move the player to a target zone, enforcing boss-defeat and prestige unlock requirements.
func (p *Player) SetZone(zID zone.ID) (bool, string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	info, ok := zone.GetZoneInfo(zID)
	if !ok {
		return false, "Unknown zone"
	}

	if zID == zone.EnigmaticAbysm {
		if p.upgrades.TotalPurchased() < p.upgrades.MaxPurchasable() {
			return false, "Enigmatic Abysm requires all core upgrades at Level 99!"
		}
		if p.stats.Level < info.MinLevel {
			return false, fmt.Sprintf("Requires Level %d to enter %s (Currently Level %d)", info.MinLevel, info.Name, p.stats.Level)
		}
	} else if info.UnlockBossID != "" {
		if p.meta.EnemyDefeats == nil || p.meta.EnemyDefeats[info.UnlockBossID] <= 0 {
			return false, fmt.Sprintf("Defeat %s to unlock %s!", info.UnlockBossName, info.Name)
		}
	}

	if p.base.CurrentZone == zID {
		return false, "You are already in " + info.Name
	}

	p.base.CurrentZone = zID
	return true, "Traveled to " + info.Name + "!"
}

// GetTheme safely retrieves the player's persisted theme preference
func (p *Player) GetTheme() string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.base.Theme
}

// SetTheme safely updates the player's persisted theme preference
func (p *Player) SetTheme(theme string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.base.Theme = theme
}

// GetEmojiWidth safely retrieves the player's persisted emoji width preference (0: Auto, 1: 1-cell, 2: 2-cell)
func (p *Player) GetEmojiWidth() int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.base.EmojiWidth
}

// IsColorWaveEnabled reports whether the animated color wave effect is enabled.
func (p *Player) IsColorWaveEnabled() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return !p.base.DisableColorWave
}

// SetColorWaveEnabled updates the persisted animated color wave preference.
func (p *Player) SetColorWaveEnabled(enabled bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.base.DisableColorWave = !enabled
}

// ToggleColorWave flips the animated color wave preference and returns the new enabled state.
func (p *Player) ToggleColorWave() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.base.DisableColorWave = !p.base.DisableColorWave
	return !p.base.DisableColorWave
}

// IsColorWaveEnabled reports whether the animated color wave effect is enabled in this snapshot.
func (s Snapshot) IsColorWaveEnabled() bool {
	return !s.DisableColorWave
}

// SetEmojiWidth safely updates the player's persisted emoji width preference
func (p *Player) SetEmojiWidth(w int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if w < 0 || w > 2 {
		w = 0
	}
	p.base.EmojiWidth = w
}

// CycleEmojiWidth cycles through 0 (Auto) -> 1 (1-Cell) -> 2 (2-Cell)
func (p *Player) CycleEmojiWidth() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	switch p.base.EmojiWidth {
	case 0:
		p.base.EmojiWidth = 1
	case 1:
		p.base.EmojiWidth = 2
	default:
		p.base.EmojiWidth = 0
	}
	return p.base.EmojiWidth
}

// LogFilters returns the active log filter settings, returning defaults if unset.
func (p *Player) LogFilters() LogFilterConfig {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.base.LogFilters == nil {
		return DefaultLogFilterConfig()
	}
	return *p.base.LogFilters
}

// SetLogFilters updates the active log filter settings.
func (p *Player) SetLogFilters(cfg LogFilterConfig) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.base.LogFilters = &cfg
}

// ToggleLogFilter toggles a specific log filter category and returns the updated configuration.
func (p *Player) ToggleLogFilter(category string) LogFilterConfig {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.base.LogFilters == nil {
		def := DefaultLogFilterConfig()
		p.base.LogFilters = &def
	}
	switch strings.ToLower(category) {
	case "autosave":
		p.base.LogFilters.ShowAutosave = !p.base.LogFilters.ShowAutosave
	case "encounter", "encounters":
		p.base.LogFilters.ShowEncounters = !p.base.LogFilters.ShowEncounters
	case "enemy":
		p.base.LogFilters.ShowEnemy = !p.base.LogFilters.ShowEnemy
	case "pet":
		p.base.LogFilters.ShowPet = !p.base.LogFilters.ShowPet
	case "player":
		p.base.LogFilters.ShowPlayer = !p.base.LogFilters.ShowPlayer
	case "rewards":
		p.base.LogFilters.ShowRewards = !p.base.LogFilters.ShowRewards
	case "resources", "resource", "loot":
		p.base.LogFilters.ShowResources = !p.base.LogFilters.ShowResources
	case "system":
		p.base.LogFilters.ShowSystem = !p.base.LogFilters.ShowSystem
	}
	return *p.base.LogFilters
}

// LogFilters returns the active log filter settings for this snapshot.
func (s Snapshot) LogFilters() LogFilterConfig {
	if s.BaseStats.LogFilters == nil {
		return DefaultLogFilterConfig()
	}
	return *s.BaseStats.LogFilters
}

// LogViewerConfig returns the active log viewer layout configuration.
func (p *Player) LogViewerConfig() LogViewerConfig {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.base.LogViewer == nil {
		return DefaultLogViewerConfig()
	}
	cfg := p.base.LogViewer.Clone()
	cfg.Normalize()
	return cfg
}

// SetLogViewerConfig updates the active log viewer layout configuration.
func (p *Player) SetLogViewerConfig(cfg LogViewerConfig) {
	p.mu.Lock()
	defer p.mu.Unlock()
	cfg.Normalize()
	p.base.LogViewer = &cfg
}

// ToggleLogViewerBlock toggles the enabled state of a modular block.
func (p *Player) ToggleLogViewerBlock(blockID string) LogViewerConfig {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.base.LogViewer == nil {
		def := DefaultLogViewerConfig()
		p.base.LogViewer = &def
	}
	p.base.LogViewer.Normalize()
	curr := p.base.LogViewer.Enabled[blockID]
	p.base.LogViewer.Enabled[blockID] = !curr

	// If all blocks become disabled, re-enable the logs block
	hasEnabled := false
	for _, en := range p.base.LogViewer.Enabled {
		if en {
			hasEnabled = true
			break
		}
	}
	if !hasEnabled {
		p.base.LogViewer.Enabled[BlockLogs] = true
	}
	return p.base.LogViewer.Clone()
}

// ToggleLogViewerBlockWidth toggles whether a block takes its own full-width line or pairs side-by-side.
func (p *Player) ToggleLogViewerBlockWidth(blockID string) LogViewerConfig {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.base.LogViewer == nil {
		def := DefaultLogViewerConfig()
		p.base.LogViewer = &def
	}
	p.base.LogViewer.Normalize()
	if blockID == BlockLogs || blockID == BlockVisualizer {
		// Logs and Clash Visualizer are strictly full-width
		return p.base.LogViewer.Clone()
	}
	curr := false
	if p.base.LogViewer.FullWidth != nil {
		if val, exists := p.base.LogViewer.FullWidth[blockID]; exists {
			curr = val
		}
	}
	p.base.LogViewer.FullWidth[blockID] = !curr
	return p.base.LogViewer.Clone()
}

// MoveLogViewerBlock shifts a block up (towards index 0) or down (towards end of stack) among visible blocks.
func (p *Player) MoveLogViewerBlock(blockID string, up bool) LogViewerConfig {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.base.LogViewer == nil {
		def := DefaultLogViewerConfig()
		p.base.LogViewer = &def
	}
	p.base.LogViewer.Normalize()

	prestigeUnlocked := p.hasPrestigeUnlockedLocked()
	visible := p.base.LogViewer.VisibleOrder(prestigeUnlocked)

	visIdx := -1
	for i, b := range visible {
		if b == blockID {
			visIdx = i
			break
		}
	}
	if visIdx == -1 {
		return p.base.LogViewer.Clone()
	}

	var targetID string
	if up && visIdx > 0 {
		targetID = visible[visIdx-1]
	} else if !up && visIdx < len(visible)-1 {
		targetID = visible[visIdx+1]
	}
	if targetID == "" {
		return p.base.LogViewer.Clone()
	}

	// Swap blockID and targetID in Order
	idxA, idxB := -1, -1
	for i, b := range p.base.LogViewer.Order {
		if b == blockID {
			idxA = i
		} else if b == targetID {
			idxB = i
		}
	}
	if idxA != -1 && idxB != -1 {
		p.base.LogViewer.Order[idxA], p.base.LogViewer.Order[idxB] = p.base.LogViewer.Order[idxB], p.base.LogViewer.Order[idxA]
	}

	return p.base.LogViewer.Clone()
}

// CycleLogViewerLayoutMode toggles between "auto" and "stacked" layout modes.
func (p *Player) CycleLogViewerLayoutMode() LogViewerConfig {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.base.LogViewer == nil {
		def := DefaultLogViewerConfig()
		p.base.LogViewer = &def
	}
	p.base.LogViewer.Normalize()
	if p.base.LogViewer.LayoutMode == "stacked" {
		p.base.LogViewer.LayoutMode = "auto"
	} else {
		p.base.LogViewer.LayoutMode = "stacked"
	}
	return p.base.LogViewer.Clone()
}

// LogViewerConfig returns the log viewer layout configuration for this snapshot.
func (s Snapshot) LogViewerConfig() LogViewerConfig {
	if s.LogViewer == nil {
		return DefaultLogViewerConfig()
	}
	cfg := s.LogViewer.Clone()
	cfg.Normalize()
	return cfg
}

// effectiveMaxHPLocked computes the effective max HP including lifetime achievements while holding p.mu.
func (p *Player) effectiveMaxHPLocked() int64 {
	baseMax := p.stats.MaxHP
	if p.equippedPet != "" && p.petCache != nil {
		if petTmpl, ok := p.petCache.Get(p.equippedPet); ok {
			prog := p.pets[p.equippedPet]
			snap := petTmpl.Snapshot(prog)
			if snap.BuffHPPct > 0 {
				baseMax = int64(math.Round(float64(baseMax) * (1.0 + snap.BuffHPPct)))
			}
		}
	}
	achLvl := CalculateAchievementLevel(p.meta.TotalXPGained, MaxAchievementLevel, AllAchievements[1].ReqFunc)
	if achLvl > 0 {
		bonus := AllAchievements[1].BonusFunc(achLvl)
		return int64(math.Round(float64(baseMax) * (1.0 + bonus)))
	}
	return baseMax
}

// effectiveCritLocked computes effective crit chance and crit damage while holding p.mu.
func (p *Player) effectiveCritLocked() (float64, float64) {
	chance := p.stats.CritChance
	dmg := p.stats.CritDamage

	if p.equippedPet != "" && p.petCache != nil {
		if petTmpl, ok := p.petCache.Get(p.equippedPet); ok {
			prog := p.pets[p.equippedPet]
			snap := petTmpl.Snapshot(prog)
			chance = min(1.0, chance+snap.BuffCritChance)
			dmg += snap.BuffCritDamage
		}
	}

	artisanLvl := CalculateAchievementLevel(float64(p.meta.TotalUpgradesPurchased), MaxAchievementLevel, AllAchievements[2].ReqFunc)
	if artisanLvl > 0 {
		chance = min(1.0, chance+AllAchievements[2].BonusFunc(artisanLvl))
	}

	devastatorLvl := CalculateAchievementLevel(float64(p.meta.TotalDamageDealt), MaxAchievementLevel, AllAchievements[3].ReqFunc)
	if devastatorLvl > 0 {
		dmg += AllAchievements[3].BonusFunc(devastatorLvl)
		dmg = math.Round(dmg*10000) / 10000
	}

	if p.activeSpellBuff.BonusCrit > 0 {
		chance = min(1.0, chance+p.activeSpellBuff.BonusCrit)
	}
	if p.activeSpellBuff.BonusCritDmg > 0 {
		dmg += p.activeSpellBuff.BonusCritDmg
	}

	return chance, dmg
}

// ModifyHP safely adjusts health and returns the updated HP
func (p *Player) ModifyHP(delta int64) int64 {
	p.mu.Lock()
	defer p.mu.Unlock()

	effMax := p.effectiveMaxHPLocked()
	p.stats.HP = max(0, min(effMax, p.stats.HP+delta))
	return p.stats.HP
}

// RecordEnemyDefeat safely increments lifetime kill count for an enemy
func (p *Player) RecordEnemyDefeat(enemyID string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.meta.TotalEnemiesDefeated++
	p.session.EnemyDefeats++
	if p.meta.EnemyDefeats == nil {
		p.meta.EnemyDefeats = make(map[string]int64)
	}
	p.meta.EnemyDefeats[enemyID]++
}

// RecordDamageDealt safely increments the player's lifetime total damage dealt
func (p *Player) RecordDamageDealt(damage int64) {
	if damage <= 0 {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()

	p.meta.TotalDamageDealt += damage
}

// RecordSpellCast safely increments lifetime spell cast count for a spell.
func (p *Player) RecordSpellCast(spellID string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.recordSpellCastLocked(spellID)
}

func (p *Player) recordSpellCastLocked(spellID string) {
	if p.meta.SpellStats == nil {
		p.meta.SpellStats = make(map[string]SpellMetaStats)
	}
	st := p.meta.SpellStats[spellID]
	st.Casts++
	p.meta.SpellStats[spellID] = st
	p.meta.TotalSpellsCast++
}

// RecordSpellDamage safely increments lifetime damage dealt by a spell.
func (p *Player) RecordSpellDamage(spellID string, damage int64) {
	if damage <= 0 {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.recordSpellDamageLocked(spellID, damage)
}

func (p *Player) recordSpellDamageLocked(spellID string, damage int64) {
	if p.meta.SpellStats == nil {
		p.meta.SpellStats = make(map[string]SpellMetaStats)
	}
	st := p.meta.SpellStats[spellID]
	st.DamageDealt += damage
	p.meta.SpellStats[spellID] = st
	p.meta.TotalSpellDamageDealt += damage
}

// RecordSpellHealing safely increments lifetime healing done by a spell.
func (p *Player) RecordSpellHealing(spellID string, heal int64) {
	if heal <= 0 {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.recordSpellHealingLocked(spellID, heal)
}

func (p *Player) recordSpellHealingLocked(spellID string, heal int64) {
	if p.meta.SpellStats == nil {
		p.meta.SpellStats = make(map[string]SpellMetaStats)
	}
	st := p.meta.SpellStats[spellID]
	st.HealingDone += heal
	p.meta.SpellStats[spellID] = st
	p.meta.TotalSpellHealingDone += heal
}

// RecordPlayerDefeat safely increments the player's total deaths and enters revival state
func (p *Player) RecordPlayerDefeat() {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.meta.TotalTimesFallen++
	p.session.PlayerDefeats++
	p.meta.AbysmStreak = 0
	p.stats.HP = 0
	p.stats.IsReviving = true
	delay := p.stats.ReviveDelay
	if delay <= 0 {
		delay = 60 * time.Second
	}
	p.stats.ReviveRemaining = delay
	p.reviveEnd = time.Now().Add(delay)
	p.resetSpellCooldownLocked(p.equippedSorcery)
}

// IsReviving reports whether the player is currently fainted and awaiting revival.
func (p *Player) IsReviving() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.stats.IsReviving || p.stats.HP <= 0
}

// ReviveRemaining returns the remaining duration before revival completes.
func (p *Player) ReviveRemaining() time.Duration {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if !p.stats.IsReviving && p.stats.HP > 0 {
		return 0
	}
	if !p.reviveEnd.IsZero() {
		return max(0, time.Until(p.reviveEnd))
	}
	if p.stats.ReviveRemaining > 0 {
		return p.stats.ReviveRemaining
	}
	if p.stats.ReviveDelay > 0 {
		return p.stats.ReviveDelay
	}
	return 60 * time.Second
}

// SetReviving updates the player's revival state and remaining duration.
func (p *Player) SetReviving(reviving bool, remaining time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.stats.IsReviving = reviving
	if reviving {
		if remaining <= 0 {
			if p.stats.ReviveDelay > 0 {
				remaining = p.stats.ReviveDelay
			} else {
				remaining = 60 * time.Second
			}
		}
		p.stats.ReviveRemaining = remaining
		p.reviveEnd = time.Now().Add(remaining)
		p.stats.HP = 0
	} else {
		p.stats.ReviveRemaining = 0
		p.reviveEnd = time.Time{}
	}
}

// SetReviveRemaining updates just the remaining revival duration without changing reviving state.
func (p *Player) SetReviveRemaining(remaining time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	remaining = max(0, remaining)
	p.stats.ReviveRemaining = remaining
	if remaining > 0 {
		p.stats.IsReviving = true
		p.reviveEnd = time.Now().Add(remaining)
		p.stats.HP = 0
	} else {
		p.stats.IsReviving = false
		p.reviveEnd = time.Time{}
	}
}

// AddIron safely increments iron currency and tracks lifetime iron gained
func (p *Player) AddIron(amount int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.resources.Iron += amount
	if amount > 0 {
		p.meta.IronGained += amount
		p.session.IronGained += amount
	}
}

// AddSilver safely increments silver currency and tracks lifetime silver gained
func (p *Player) AddSilver(amount int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.resources.Silver += amount
	if amount > 0 {
		p.meta.SilverGained += amount
		p.session.SilverGained += amount
	}
}

// AddGold safely increments gold currency and tracks lifetime gold gained
func (p *Player) AddGold(amount int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.resources.Gold += amount
	if amount > 0 {
		p.meta.GoldGained += amount
		p.session.GoldGained += amount
	}
}

// AddTicket safely increments ticket currency and tracks lifetime tickets gained
func (p *Player) AddTicket(amount int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.resources.Ticket += amount
	if amount > 0 {
		p.meta.TicketGained += amount
		p.session.TicketsGained += amount
	}
}

// AddGems safely increments elemental gems and tracks lifetime and session gems gained.
func (p *Player) AddGems(g Gems) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.resources.Gems.Earth += g.Earth
	p.resources.Gems.Fire += g.Fire
	p.resources.Gems.Water += g.Water
	p.resources.Gems.Wind += g.Wind

	p.meta.GemsGained.Earth += g.Earth
	p.meta.GemsGained.Fire += g.Fire
	p.meta.GemsGained.Water += g.Water
	p.meta.GemsGained.Wind += g.Wind

	p.session.GemsGained.Earth += g.Earth
	p.session.GemsGained.Fire += g.Fire
	p.session.GemsGained.Water += g.Water
	p.session.GemsGained.Wind += g.Wind
}

// AddGemsByElement safely adds a count of an elemental gem.
func (p *Player) AddGemsByElement(el sorcery.Element, count int64) {
	if count <= 0 {
		return
	}
	var g Gems
	switch el {
	case sorcery.Earth:
		g.Earth = count
	case sorcery.Fire:
		g.Fire = count
	case sorcery.Water:
		g.Water = count
	case sorcery.Wind:
		g.Wind = count
	}
	p.AddGems(g)
}

// RequiredXP calculates the XP needed to advance to the next level.
// Levels 1-10 are gentle and linear to let early progression flow smoothly,
// while levels 11+ transition smoothly into a steep exponential polynomial curve
// so reaching and exceeding Level 99 takes sustained dedication.
func RequiredXP(level int64) float64 {
	if level <= 1 {
		return 100.0
	}
	if level <= 10 {
		return math.Round(100.0 + 80.0*float64(level-1) + 15.0*float64((level-1)*(level-1)))
	}
	// Level 11+: scales steeply from level 10 anchor (~2035) with (level/10)^2.5
	baseLvl10 := 2035.0
	factor := math.Pow(float64(level)/10.0, 2.5)
	return math.Round(baseLvl10 * factor)
}

// AddXP safely applies gains and handles automatic level progression
func (p *Player) AddXP(xp float64) (leveledUp bool) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if xp < 0 {
		xp = 0
	}
	p.stats.XP += xp
	p.meta.TotalXPGained += xp
	p.session.XPGained += xp
	for {
		req := RequiredXP(p.stats.Level)
		if p.stats.XP < req {
			break
		}
		p.stats.XP -= req
		p.stats.Level++
		// Bonus upon level up: increase MaxHP and restore HP
		p.stats.MaxHP += 25
		p.stats.HP = p.effectiveMaxHPLocked()
		p.resources.Ticket++
		p.meta.TicketGained++
		p.session.TicketsGained++
		leveledUp = true
	}
	if p.stats.XP < 0 {
		p.stats.XP = 0
	}
	return leveledUp
}

// GetZoneProgress returns the mastery progress for a given zone. Defaults to Level 1, 0 XP if unvisited.
func (p *Player) GetZoneProgress(id zone.ID) ZoneProgress {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.zoneProgress == nil {
		return ZoneProgress{Level: 1, XP: 0.0}
	}
	prog, ok := p.zoneProgress[id]
	if !ok || prog.Level <= 0 {
		return ZoneProgress{Level: 1, XP: 0.0}
	}
	return prog
}

// ZoneBonus returns the current percentage bonus (0.0 to 0.20) for the given zone.
func (p *Player) ZoneBonus(id zone.ID) float64 {
	return ZoneBonusPercent(p.GetZoneProgress(id).Level)
}

// ZoneRatMultiplier returns the rare/boss/treasure rat encounter chance multiplier (1.0 to 3.0) for the given zone.
func (p *Player) ZoneRatMultiplier(id zone.ID) float64 {
	return ZoneRatMultiplier(p.GetZoneProgress(id).Level)
}

// BossPityCount returns the number of consecutive non-boss encounters in the given zone.
func (p *Player) BossPityCount(id zone.ID) int64 {
	return p.GetZoneProgress(id).BossPityCount
}

// RecordZoneEncounter updates the consecutive non-boss encounter counter for a zone.
// If isBoss is true, the counter resets to 0; otherwise it increments by 1.
func (p *Player) RecordZoneEncounter(zID zone.ID, isBoss bool) int64 {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.zoneProgress == nil {
		p.zoneProgress = make(map[zone.ID]ZoneProgress)
	}
	prog := p.zoneProgress[zID]
	if prog.Level <= 0 {
		prog.Level = 1
	}
	if isBoss {
		prog.BossPityCount = 0
	} else {
		prog.BossPityCount++
	}
	p.zoneProgress[zID] = prog
	return prog.BossPityCount
}

// AddZoneXP awards base XP to the specified zone, leveling it up if threshold is reached.
// Returns whether the zone leveled up, its previous level, and its new level.
func (p *Player) AddZoneXP(zID zone.ID, xp float64) (leveledUp bool, oldLvl, newLvl int64) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.zoneProgress == nil {
		p.zoneProgress = make(map[zone.ID]ZoneProgress)
	}

	prog := p.zoneProgress[zID]
	if prog.Level <= 0 {
		prog.Level = 1
	}

	oldLvl = prog.Level
	if prog.Level >= MaxZoneLevel {
		prog.Level = MaxZoneLevel
		prog.XP = 0
		p.zoneProgress[zID] = prog
		return false, oldLvl, MaxZoneLevel
	}

	if xp <= 0 {
		return false, oldLvl, oldLvl
	}

	prog.XP += xp
	for prog.Level < MaxZoneLevel {
		req := RequiredZoneXP(prog.Level)
		if prog.XP < req {
			break
		}
		prog.XP -= req
		prog.Level++
		leveledUp = true
	}

	if prog.Level >= MaxZoneLevel {
		prog.Level = MaxZoneLevel
		prog.XP = 0
	}

	p.zoneProgress[zID] = prog
	return leveledUp, oldLvl, prog.Level
}

// GetZoneProgress returns the mastery progress for a given zone from a point-in-time snapshot.
func (s Snapshot) GetZoneProgress(id zone.ID) ZoneProgress {
	if s.ZoneProgress == nil {
		return ZoneProgress{Level: 1, XP: 0.0}
	}
	prog, ok := s.ZoneProgress[id]
	if !ok || prog.Level <= 0 {
		return ZoneProgress{Level: 1, XP: 0.0}
	}
	return prog
}

// ZoneBonus returns the current percentage bonus (0.0 to 0.20) for the given zone from a snapshot.
func (s Snapshot) ZoneBonus(id zone.ID) float64 {
	return ZoneBonusPercent(s.GetZoneProgress(id).Level)
}

// ZoneRatMultiplier returns the treasure rat encounter chance multiplier (1.0 to 3.0) for the given zone from a snapshot.
func (s Snapshot) ZoneRatMultiplier(id zone.ID) float64 {
	return ZoneRatMultiplier(s.GetZoneProgress(id).Level)
}

// SetPetCache sets the central pet companion template cache.
func (p *Player) SetPetCache(cache *pet.Cache) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.petCache = cache
}

// PetCache returns the active pet template cache.
func (p *Player) PetCache() *pet.Cache {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.petCache
}

// EquippedPetID returns the unique ID of the currently equipped pet companion, or empty string.
func (p *Player) EquippedPetID() string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.equippedPet
}

// EquipPet equips a pet companion by ID, ensuring only one pet is equipped at a time.
func (p *Player) EquipPet(petID string, bestiaryPct float64) (bool, string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if petID == "" || petID == "none" {
		p.equippedPet = ""
		p.session.PetHits = 0
		p.session.PetDamage = 0
		p.session.PetDefeats = 0
		return true, "Unequipped companion."
	}

	if p.petCache == nil {
		if p.equippedPet != petID {
			p.session.PetHits = 0
			p.session.PetDamage = 0
			p.session.PetDefeats = 0
		}
		p.equippedPet = petID
		return true, "Companion equipped."
	}

	tmpl, ok := p.petCache.Get(petID)
	if !ok {
		return false, "Unknown pet companion."
	}

	// Check if unlocked
	customUnlocked := false
	if p.pets != nil {
		_, customUnlocked = p.pets[petID]
	}
	if !tmpl.IsUnlocked(bestiaryPct, customUnlocked) {
		return false, fmt.Sprintf("This companion is locked! Requires %.0f%% Bestiary completion.", tmpl.UnlockPercent)
	}

	if p.pets == nil {
		p.pets = make(map[string]pet.Progress)
	}
	if _, exists := p.pets[petID]; !exists {
		p.pets[petID] = pet.Progress{Level: 1, XP: 0}
	}

	if p.equippedPet != petID {
		p.session.PetHits = 0
		p.session.PetDamage = 0
		p.session.PetDefeats = 0
	}
	p.equippedPet = petID
	return true, fmt.Sprintf("Equipped %s! (%s)", tmpl.Name, tmpl.BuffSummary())
}

// UnequipPet removes the currently active equipped pet.
func (p *Player) UnequipPet() (bool, string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.equippedPet == "" {
		return false, "No pet companion is currently equipped."
	}
	p.equippedPet = ""
	p.session.PetHits = 0
	p.session.PetDamage = 0
	p.session.PetDefeats = 0
	return true, "Unequipped companion."
}

// RecordPetHit records an attack hit and damage dealt by the equipped pet companion in the current session.
func (p *Player) RecordPetHit(damage int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.session.PetHits++
	p.session.PetDamage += damage
}

// RecordPetDefeat records an enemy defeat landed or assisted by the pet companion in the current session.
func (p *Player) RecordPetDefeat() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.session.PetDefeats++
}

// GetPetProgress safely returns progress for a specific pet companion.
func (p *Player) GetPetProgress(petID string) pet.Progress {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.pets == nil {
		return pet.Progress{Level: 1, XP: 0}
	}
	prog, ok := p.pets[petID]
	if !ok || prog.Level <= 0 {
		return pet.Progress{Level: 1, XP: 0}
	}
	return prog
}

// AddEquippedPetXP awards XP to the currently active equipped companion.
func (p *Player) AddEquippedPetXP(xp float64) (leveledUp bool, petName string, newLevel int64) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.equippedPet == "" || xp <= 0 {
		return false, "", 0
	}

	if p.pets == nil {
		p.pets = make(map[string]pet.Progress)
	}

	prog := p.pets[p.equippedPet]
	if prog.Level <= 0 {
		prog.Level = 1
	}

	petName = p.equippedPet
	if p.petCache != nil {
		if tmpl, ok := p.petCache.Get(p.equippedPet); ok {
			petName = tmpl.Name
		}
	}

	isChuck := p.equippedPet == "chuck"
	if !isChuck && prog.Level >= pet.MaxPetLevel {
		prog.Level = pet.MaxPetLevel
		prog.XP = 0
		p.pets[p.equippedPet] = prog
		return false, petName, pet.MaxPetLevel
	}

	prog.XP += xp
	for isChuck || prog.Level < pet.MaxPetLevel {
		req := pet.RequiredPetXP(prog.Level)
		if prog.XP < req {
			break
		}
		prog.XP -= req
		prog.Level++
		leveledUp = true
	}

	if !isChuck && prog.Level >= pet.MaxPetLevel {
		prog.Level = pet.MaxPetLevel
		prog.XP = 0
	}

	p.pets[p.equippedPet] = prog
	return leveledUp, petName, prog.Level
}

// SetSorceryCache configures the sorcery definitions cache.
func (p *Player) SetSorceryCache(cache *sorcery.Cache) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.sorceryCache = cache
	if p.equippedSorcery != "" && p.spellCooldownSpellID != p.equippedSorcery {
		p.resetSpellCooldownLocked(p.equippedSorcery)
	}
}

// resetSpellCooldownLocked resets active spell buffs and initializes cooldown for spellID.
// Caller must hold p.mu.Lock().
func (p *Player) resetSpellCooldownLocked(spellID string) {
	p.activeSpellBuff = ActiveSpellBuff{}
	if spellID == "" || p.sorceryCache == nil {
		p.spellCooldownSpellID = ""
		p.spellCooldownUntil = time.Time{}
		return
	}
	spellTmpl, ok := p.sorceryCache.Get(spellID)
	if !ok {
		p.spellCooldownSpellID = ""
		p.spellCooldownUntil = time.Time{}
		return
	}
	var prog sorcery.Progress
	if p.spells != nil {
		prog = p.spells[spellID]
	}
	if prog.Level <= 0 && prog.Unlocked {
		prog.Level = 1
	}
	snap := spellTmpl.Snapshot(prog)
	p.spellCooldownSpellID = spellID
	p.spellCooldownUntil = time.Now().Add(snap.Interval)
}

// SorceryCache returns the configured sorcery registry.
func (p *Player) SorceryCache() *sorcery.Cache {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.sorceryCache
}

// EquippedSorceryID returns the ID of the currently equipped sorcery, or empty string.
func (p *Player) EquippedSorceryID() string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.equippedSorcery
}

// EquipSorcery equips an unlocked sorcery spell by ID.
func (p *Player) EquipSorcery(spellID string) (bool, string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if spellID == "" || spellID == "none" {
		p.equippedSorcery = ""
		p.resetSpellCooldownLocked("")
		return true, "Unequipped sorcery."
	}

	if p.spells == nil {
		p.spells = make(map[string]sorcery.Progress)
	}

	prog, exists := p.spells[spellID]
	if !exists || !prog.Unlocked {
		return false, "This sorcery has not been unlocked yet!"
	}

	if p.equippedSorcery != spellID || p.spellCooldownSpellID != spellID {
		p.equippedSorcery = spellID
		p.resetSpellCooldownLocked(spellID)
	}
	name := spellID
	if p.sorceryCache != nil {
		if sp, ok := p.sorceryCache.Get(spellID); ok {
			name = sp.Name
		}
	}
	return true, fmt.Sprintf("Equipped %s!", name)
}

// UnequipSorcery removes the currently active equipped sorcery.
func (p *Player) UnequipSorcery() (bool, string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.equippedSorcery == "" {
		return false, "No sorcery is currently equipped."
	}
	p.equippedSorcery = ""
	p.resetSpellCooldownLocked("")
	return true, "Unequipped sorcery."
}

// GetSorceryProgress safely returns progress for a specific sorcery spell.
func (p *Player) GetSorceryProgress(spellID string) sorcery.Progress {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.spells == nil {
		return sorcery.Progress{Level: 0, Unlocked: false}
	}
	return p.spells[spellID]
}

// UnlockSorcery unlocks a sorcery spell using the required elemental gems.
func (p *Player) UnlockSorcery(spellID string) (bool, string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.sorceryCache == nil {
		return false, "Sorcery registry unavailable."
	}
	spell, ok := p.sorceryCache.Get(spellID)
	if !ok {
		return false, "Unknown spell."
	}

	if p.spells == nil {
		p.spells = make(map[string]sorcery.Progress)
	}
	prog := p.spells[spellID]
	if prog.Unlocked {
		return false, "Sorcery is already unlocked."
	}

	cost := spell.UnlockCost
	playerGems := p.resources.Gems.Get(spell.School)
	if playerGems < cost {
		return false, fmt.Sprintf("Requires %d %s Gems (You have %d)", cost, spell.School, playerGems)
	}

	switch spell.School {
	case sorcery.Earth:
		p.resources.Gems.Earth -= cost
		p.meta.GemsSpent.Earth += cost
	case sorcery.Fire:
		p.resources.Gems.Fire -= cost
		p.meta.GemsSpent.Fire += cost
	case sorcery.Water:
		p.resources.Gems.Water -= cost
		p.meta.GemsSpent.Water += cost
	case sorcery.Wind:
		p.resources.Gems.Wind -= cost
		p.meta.GemsSpent.Wind += cost
	}

	prog.Unlocked = true
	prog.Level = 1
	p.spells[spellID] = prog

	// Automatically equip if nothing is equipped
	if p.equippedSorcery == "" {
		p.equippedSorcery = spellID
		p.resetSpellCooldownLocked(spellID)
	}

	return true, fmt.Sprintf("Unlocked %s!", spell.Name)
}

// UpgradeSorcery increases a spell's level up to MaxSpellLevel (99) using gems.
func (p *Player) UpgradeSorcery(spellID string) (bool, string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.sorceryCache == nil {
		return false, "Sorcery registry unavailable."
	}
	spell, ok := p.sorceryCache.Get(spellID)
	if !ok {
		return false, "Unknown spell."
	}

	if p.spells == nil {
		p.spells = make(map[string]sorcery.Progress)
	}
	prog := p.spells[spellID]
	if !prog.Unlocked {
		return false, "Sorcery must be unlocked first."
	}
	if prog.Level >= sorcery.MaxSpellLevel {
		return false, "Sorcery is already at maximum level (99)!"
	}

	cost := spell.UpgradeCost(prog.Level)
	playerGems := p.resources.Gems.Get(spell.School)
	if playerGems < cost {
		return false, fmt.Sprintf("Requires %d %s Gems to upgrade to Lv %d (You have %d)", cost, spell.School, prog.Level+1, playerGems)
	}

	switch spell.School {
	case sorcery.Earth:
		p.resources.Gems.Earth -= cost
		p.meta.GemsSpent.Earth += cost
	case sorcery.Fire:
		p.resources.Gems.Fire -= cost
		p.meta.GemsSpent.Fire += cost
	case sorcery.Water:
		p.resources.Gems.Water -= cost
		p.meta.GemsSpent.Water += cost
	case sorcery.Wind:
		p.resources.Gems.Wind -= cost
		p.meta.GemsSpent.Wind += cost
	}

	prog.Level++
	p.spells[spellID] = prog

	if p.equippedSorcery == spellID && p.spellCooldownSpellID == spellID {
		snap := spell.Snapshot(prog)
		now := time.Now()
		if p.activeSpellBuff.SpellID == spellID {
			p.activeSpellBuff.CooldownAfter = snap.Interval
			p.spellCooldownUntil = p.activeSpellBuff.ExpiresAt.Add(snap.Interval)
		} else if !p.spellCooldownUntil.IsZero() && p.spellCooldownUntil.Sub(now) > snap.Interval {
			p.spellCooldownUntil = now.Add(snap.Interval)
		}
	}

	return true, fmt.Sprintf("Upgraded %s to Lv %d!", spell.Name, prog.Level)
}

// SetActiveSpellBuff applies an active temporary spell buff to the player during combat.
func (p *Player) SetActiveSpellBuff(buff ActiveSpellBuff) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.activeSpellBuff = buff
	if buff.CooldownAfter > 0 && !buff.ExpiresAt.IsZero() {
		p.spellCooldownSpellID = buff.SpellID
		p.spellCooldownUntil = buff.ExpiresAt.Add(buff.CooldownAfter)
	}
}

// ClearActiveSpellBuff removes any active temporary spell buff from the player.
func (p *Player) ClearActiveSpellBuff() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.activeSpellBuff.CooldownAfter > 0 {
		p.spellCooldownUntil = time.Now().Add(p.activeSpellBuff.CooldownAfter)
	}
	p.activeSpellBuff = ActiveSpellBuff{}
}

// ActiveSpellBuff returns a copy of the active spell buff if still active, or nil if none/expired.
func (p *Player) ActiveSpellBuff() *ActiveSpellBuff {
	p.mu.RLock()
	defer p.mu.RUnlock()
	now := time.Now()
	if p.activeSpellBuff.SpellID != "" {
		if p.activeSpellBuff.IsHoT {
			if p.activeSpellBuff.TicksRemaining > 0 && now.Before(p.activeSpellBuff.ExpiresAt.Add(2*time.Second)) {
				cpy := p.activeSpellBuff
				return &cpy
			}
		} else if now.Before(p.activeSpellBuff.ExpiresAt) {
			cpy := p.activeSpellBuff
			return &cpy
		}
	}
	return nil
}

// EnsureSpellCooldownInitialized ensures the player's equipped sorcery cooldown timer is initialized
// without resetting an already-running cooldown across monster encounters.
func (p *Player) EnsureSpellCooldownInitialized() time.Duration {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.equippedSorcery == "" || p.sorceryCache == nil {
		p.spellCooldownSpellID = ""
		p.spellCooldownUntil = time.Time{}
		return 0
	}
	spellTmpl, ok := p.sorceryCache.Get(p.equippedSorcery)
	if !ok {
		return 0
	}
	var prog sorcery.Progress
	if p.spells != nil {
		prog = p.spells[p.equippedSorcery]
	}
	if !prog.Unlocked {
		return 0
	}
	if prog.Level <= 0 {
		prog.Level = 1
	}
	sorc := spellTmpl.Snapshot(prog)
	if p.spellCooldownSpellID != sorc.ID || p.spellCooldownUntil.IsZero() {
		p.spellCooldownSpellID = sorc.ID
		p.spellCooldownUntil = time.Now().Add(sorc.Interval)
	}
	return sorc.Interval
}

// TickSpellState processes active player spell buffs (HoT ticks and buff expirations).
// For buff spells, cooldown does not start until the buff expires.
func (p *Player) TickSpellState(now time.Time) (hoTTick *ActiveSpellBuff, buffExpired bool) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.activeSpellBuff.SpellID == "" {
		return nil, false
	}

	if p.activeSpellBuff.IsHoT {
		if p.activeSpellBuff.TicksRemaining <= 0 {
			if p.activeSpellBuff.CooldownAfter > 0 {
				p.spellCooldownUntil = now.Add(p.activeSpellBuff.CooldownAfter)
			}
			p.activeSpellBuff = ActiveSpellBuff{}
			return nil, true
		}
		if !now.Before(p.activeSpellBuff.NextTickAt) {
			critChance, critDamage := p.effectiveCritLocked()
			healAmount := p.activeSpellBuff.HealPerTick
			isCrit := false
			if critChance > 0 && rand.Float64() < critChance {
				isCrit = true
				bonus := int64(math.Round(float64(healAmount) * critDamage))
				if bonus < 1 && critDamage > 0 && healAmount > 0 {
					bonus = 1
				}
				healAmount += bonus
			}

			if p.stats.HP > 0 && !p.stats.IsReviving {
				effMax := p.effectiveMaxHPLocked()
				p.stats.HP = max(0, min(effMax, p.stats.HP+healAmount))
				p.recordSpellHealingLocked(p.activeSpellBuff.SpellID, healAmount)
			}
			tickCopy := p.activeSpellBuff
			tickCopy.HealPerTick = healAmount
			tickCopy.IsCrit = isCrit
			hoTTick = &tickCopy

			p.activeSpellBuff.TicksRemaining--
			if p.activeSpellBuff.TicksRemaining > 0 {
				next := p.activeSpellBuff.NextTickAt.Add(1 * time.Second)
				if now.After(next) {
					next = now.Add(1 * time.Second)
				}
				p.activeSpellBuff.NextTickAt = next
				p.activeSpellBuff.ExpiresAt = next.Add(time.Duration(p.activeSpellBuff.TicksRemaining-1) * time.Second)
				if p.activeSpellBuff.CooldownAfter > 0 {
					p.spellCooldownUntil = p.activeSpellBuff.ExpiresAt.Add(p.activeSpellBuff.CooldownAfter)
				}
			} else {
				// HoT buff has finished its final tick; start cooldown now!
				if p.activeSpellBuff.CooldownAfter > 0 {
					p.spellCooldownUntil = now.Add(p.activeSpellBuff.CooldownAfter)
				}
				p.activeSpellBuff = ActiveSpellBuff{}
				buffExpired = true
			}
		}
		return hoTTick, buffExpired
	}

	// Non-HoT temporary stat buff (Speed / Crit)
	if !now.Before(p.activeSpellBuff.ExpiresAt) {
		if p.activeSpellBuff.CooldownAfter > 0 {
			p.spellCooldownUntil = p.activeSpellBuff.ExpiresAt.Add(p.activeSpellBuff.CooldownAfter)
			if p.spellCooldownUntil.Before(now) {
				p.spellCooldownUntil = now.Add(p.activeSpellBuff.CooldownAfter)
			}
		}
		p.activeSpellBuff = ActiveSpellBuff{}
		return nil, true
	}

	return nil, false
}

func (p *Player) effectiveSpellPowerLocked() float64 {
	bonus := max(p.stats.SpellPower, p.stats.SpellDamage)
	_, achBonuses := EvaluateAchievements(p.meta, Snapshot{BaseStats: p.base, CombatStats: p.stats, Upgrades: p.upgrades, Meta: p.meta})
	return bonus + achBonuses.SpellPowerPct
}

// TryTriggerSpell checks if the player's equipped spell cooldown has completed (and no buff is active).
// If ready, it activates any associated player buff and schedules the next cooldown (starting after buff expiry for buff spells).
func (p *Player) TryTriggerSpell(now time.Time) (*sorcery.Snapshot, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.stats.HP <= 0 || p.stats.IsReviving || p.equippedSorcery == "" || p.sorceryCache == nil {
		return nil, false
	}
	spellTmpl, ok := p.sorceryCache.Get(p.equippedSorcery)
	if !ok {
		return nil, false
	}
	var prog sorcery.Progress
	if p.spells != nil {
		prog = p.spells[p.equippedSorcery]
	}
	if !prog.Unlocked {
		return nil, false
	}
	if prog.Level <= 0 {
		prog.Level = 1
	}
	sorc := spellTmpl.SnapshotWithBonus(prog, p.effectiveSpellPowerLocked())
	if sorc.Interval <= 0 {
		return nil, false
	}

	if p.spellCooldownSpellID != sorc.ID || p.spellCooldownUntil.IsZero() {
		p.spellCooldownSpellID = sorc.ID
		p.spellCooldownUntil = now.Add(sorc.Interval)
		return nil, false
	}

	// If a buff is currently active, the spell cannot trigger and its cooldown hasn't started yet
	if p.activeSpellBuff.SpellID != "" {
		if p.activeSpellBuff.IsHoT && p.activeSpellBuff.TicksRemaining > 0 {
			return nil, false
		}
		if !p.activeSpellBuff.IsHoT && now.Before(p.activeSpellBuff.ExpiresAt) {
			return nil, false
		}
	}

	if now.Before(p.spellCooldownUntil) {
		return nil, false
	}

	// Spell is ready to cast!
	if sorc.Heal > 0 && sorc.IsHoT && sorc.HealTicks > 0 {
		buffDur := time.Duration(sorc.HealTicks) * time.Second
		expiresAt := now.Add(buffDur)
		p.activeSpellBuff = ActiveSpellBuff{
			SpellID:        sorc.ID,
			SpellName:      sorc.Name,
			Icon:           sorc.Icon,
			Description:    fmt.Sprintf("+%d HP/s", sorc.Heal),
			IsHoT:          true,
			HealPerTick:    sorc.Heal,
			TicksRemaining: sorc.HealTicks,
			NextTickAt:     now.Add(1 * time.Second),
			CooldownAfter:  sorc.Interval,
			ExpiresAt:      expiresAt,
		}
		p.spellCooldownUntil = expiresAt.Add(sorc.Interval)
	} else if sorc.BuffDuration > 0 && sorc.BuffSpeed > 0 {
		expiresAt := now.Add(sorc.BuffDuration)
		p.activeSpellBuff = ActiveSpellBuff{
			SpellID:       sorc.ID,
			SpellName:     sorc.Name,
			Icon:          sorc.Icon,
			Description:   fmt.Sprintf("+%.0f%% Speed", sorc.BuffSpeed*100),
			BonusSpeed:    sorc.BuffSpeed,
			CooldownAfter: sorc.Interval,
			ExpiresAt:     expiresAt,
		}
		p.spellCooldownUntil = expiresAt.Add(sorc.Interval)
	} else if sorc.BuffDuration > 0 && sorc.BuffPetSpeed > 0 {
		expiresAt := now.Add(sorc.BuffDuration)
		p.activeSpellBuff = ActiveSpellBuff{
			SpellID:       sorc.ID,
			SpellName:     sorc.Name,
			Icon:          sorc.Icon,
			Description:   fmt.Sprintf("+%.0f%% Pet Speed", sorc.BuffPetSpeed*100),
			BonusPetSpeed: sorc.BuffPetSpeed,
			CooldownAfter: sorc.Interval,
			ExpiresAt:     expiresAt,
		}
		p.spellCooldownUntil = expiresAt.Add(sorc.Interval)
	} else if sorc.BuffDuration > 0 && (sorc.BuffCritChance > 0 || sorc.BuffCritDamage > 0) {
		var buffParts []string
		if sorc.BuffCritChance > 0 {
			buffParts = append(buffParts, fmt.Sprintf("+%.0f%% Crit", sorc.BuffCritChance*100))
		}
		if sorc.BuffCritDamage > 0 {
			buffParts = append(buffParts, fmt.Sprintf("+%.0f%% Crit Dmg", sorc.BuffCritDamage*100))
		}
		buffDesc := strings.Join(buffParts, " / ")
		expiresAt := now.Add(sorc.BuffDuration)
		p.activeSpellBuff = ActiveSpellBuff{
			SpellID:       sorc.ID,
			SpellName:     sorc.Name,
			Icon:          sorc.Icon,
			Description:   buffDesc,
			BonusCrit:     sorc.BuffCritChance,
			BonusCritDmg:  sorc.BuffCritDamage,
			CooldownAfter: sorc.Interval,
			ExpiresAt:     expiresAt,
		}
		p.spellCooldownUntil = expiresAt.Add(sorc.Interval)
	} else {
		p.spellCooldownUntil = now.Add(sorc.Interval)
	}

	p.recordSpellCastLocked(sorc.ID)
	return &sorc, true
}

// BestiaryCompletionPct calculates the ratio of unique discovered foes to total known foes.
func (s Snapshot) BestiaryCompletionPct(totalEnemies int) float64 {
	if totalEnemies <= 0 {
		return 0.0
	}
	discovered := 0
	for _, count := range s.Meta.EnemyDefeats {
		if count > 0 {
			discovered++
		}
	}
	return float64(discovered) / float64(totalEnemies) * 100.0
}

// PetCompletionCount calculates how many companions are unlocked given all pet templates and bestiary percent.
// Chuck is explicitly excluded so endgame prestige content does not alter base 100% completion.
func (s Snapshot) PetCompletionCount(allPets []*pet.Pet, bestiaryPct float64) (unlocked int, total int, pct float64) {
	for _, p := range allPets {
		if p.ID == "chuck" {
			continue
		}
		total++
		if s.HasUnlockedPet(p.ID, bestiaryPct, p) {
			unlocked++
		}
	}
	if total == 0 {
		return 0, 0, 0.0
	}
	pct = float64(unlocked) / float64(total) * 100.0
	return unlocked, total, pct
}

// AchievementCompletion returns the total earned ranks, max achievable ranks, and completion percentage.
func (s Snapshot) AchievementCompletion() (totalRanks int, maxRanks int, pct float64) {
	statuses, _ := EvaluateAchievements(s.Meta, s)
	maxRanks = len(statuses) * MaxAchievementLevel
	for _, st := range statuses {
		totalRanks += st.CurrentLevel
	}
	if maxRanks > 0 {
		pct = float64(totalRanks) / float64(maxRanks) * 100.0
	}
	return totalRanks, maxRanks, pct
}

// SorceryCompletion calculates the unlocked and upgraded spell levels compared to max achievable (99 * totalSpells).
func (s Snapshot) SorceryCompletion(allSpells []*sorcery.Spell) (totalLevels int, maxLevels int, pct float64) {
	maxLevels = len(allSpells) * int(sorcery.MaxSpellLevel)
	if maxLevels == 0 {
		return 0, 0, 0.0
	}
	for _, sp := range allSpells {
		if prog, ok := s.Spells[sp.ID]; ok && prog.Unlocked {
			lvl := prog.Level
			if lvl > sorcery.MaxSpellLevel {
				lvl = sorcery.MaxSpellLevel
			}
			totalLevels += int(lvl)
		}
	}
	pct = float64(totalLevels) / float64(maxLevels) * 100.0
	return totalLevels, maxLevels, pct
}

// TotalGameCompletionPct computes the average completion percentage across all 5 game activities:
// Bestiary, Pet Companions, Sorcery Magic, Lifetime Achievements, and Permanent Upgrades.
func (s Snapshot) TotalGameCompletionPct(bestiaryPct, petPct, sorceryPct, achPct, upgradePct float64) float64 {
	total := (bestiaryPct + petPct + sorceryPct + achPct + upgradePct) / 5.0
	return math.Min(100.0, math.Max(0.0, total))
}

// CalculateSaveDataCompletion calculates the Total Game Completion % directly from serialized SaveData.
func CalculateSaveDataCompletion(data SaveData, enemyCount int, allPets []*pet.Pet, allSpells []*sorcery.Spell) float64 {
	p := NewPlayerFromSave(data)
	snap := p.Snapshot()

	bestiaryPct := snap.BestiaryCompletionPct(enemyCount)
	_, _, petPct := snap.PetCompletionCount(allPets, bestiaryPct)
	if len(allSpells) == 0 {
		allSpells = sorcery.DefaultSpells()
	}
	_, _, sorceryPct := snap.SorceryCompletion(allSpells)
	_, _, achPct := snap.AchievementCompletion()
	upgradePct := snap.Upgrades.CompletionPct()

	return snap.TotalGameCompletionPct(bestiaryPct, petPct, sorceryPct, achPct, upgradePct)
}

// GetSorceryProgress returns progress for a specific sorcery from the snapshot.
func (s Snapshot) GetSorceryProgress(spellID string) sorcery.Progress {
	if s.Spells == nil {
		return sorcery.Progress{Level: 0, Unlocked: false}
	}
	return s.Spells[spellID]
}

// GetPetProgress returns progress for a specific pet from the snapshot.
func (s Snapshot) GetPetProgress(petID string) pet.Progress {
	if s.Pets == nil {
		return pet.Progress{Level: 1, XP: 0}
	}
	prog, ok := s.Pets[petID]
	if !ok || prog.Level <= 0 {
		return pet.Progress{Level: 1, XP: 0}
	}
	return prog
}

// HasUnlockedPet checks if the pet is unlocked according to the snapshot.
func (s Snapshot) HasUnlockedPet(petID string, bestiaryPct float64, tmpl *pet.Pet) bool {
	if petID == "trusty_mouse" {
		return true
	}
	if petID == "chuck" {
		return s.HasPrestigeUnlocked()
	}
	if tmpl != nil && tmpl.IsUnlocked(bestiaryPct, false) {
		return true
	}
	if s.Pets != nil {
		if _, ok := s.Pets[petID]; ok {
			return true
		}
	}
	return false
}

// applyUpgradeLocked applies a single level increment to the specified upgrade.
// Caller MUST hold p.mu write lock.
func (p *Player) applyUpgradeLocked(u UpgradeType) (bool, string) {
	currentLvl := p.upgrades.Get(u)
	if currentLvl >= MaxUpgradeLevel {
		return false, fmt.Sprintf("%s is already at maximum level (%d)!", u.Name(), MaxUpgradeLevel)
	}

	switch u {
	case UpgradeMaxHP:
		p.upgrades.MaxHP++
		p.stats.MaxHP += 75
		p.stats.HP = min(p.effectiveMaxHPLocked(), p.stats.HP+75)
		return true, fmt.Sprintf("Max HP upgraded to Level %d! (+75 HP)", p.upgrades.MaxHP)

	case UpgradeHit:
		p.upgrades.Hit++
		p.stats.Hit += 2
		return true, fmt.Sprintf("Hit upgraded to Level %d! (+2 Atk)", p.upgrades.Hit)

	case UpgradeHitChance:
		p.upgrades.HitChance++
		p.stats.Chance = min(0.9975, p.stats.Chance+0.0025)
		p.stats.Chance = math.Round(p.stats.Chance*10000) / 10000
		return true, fmt.Sprintf("Hit Chance upgraded to Level %d! (%.1f%%)", p.upgrades.HitChance, p.stats.Chance*100)

	case UpgradeSpeed:
		p.upgrades.Speed++
		const minInterval = 1200 * time.Millisecond
		p.stats.Interval = max(minInterval, p.stats.Interval-36*time.Millisecond)
		return true, fmt.Sprintf("Attack Speed upgraded to Level %d! (%v interval)", p.upgrades.Speed, p.stats.Interval)

	case UpgradeCritChance:
		p.upgrades.CritChance++
		p.stats.CritChance = min(1.0, p.stats.CritChance+0.005)
		p.stats.CritChance = math.Round(p.stats.CritChance*10000) / 10000
		return true, fmt.Sprintf("Crit Chance upgraded to Level %d! (%.1f%%)", p.upgrades.CritChance, p.stats.CritChance*100)

	case UpgradeCritDamage:
		p.upgrades.CritDamage++
		p.stats.CritDamage += 0.01
		p.stats.CritDamage = math.Round(p.stats.CritDamage*10000) / 10000
		return true, fmt.Sprintf("Crit Damage upgraded to Level %d! (+%.0f%%)", p.upgrades.CritDamage, p.stats.CritDamage*100)

	case UpgradeAutoHealer:
		p.upgrades.AutoHealer++
		const minInterval = 10 * time.Second
		p.stats.ReviveDelay = max(minInterval, p.stats.ReviveDelay-500*time.Millisecond)
		p.stats.RegenInterval = max(minInterval, p.stats.RegenInterval-500*time.Millisecond)
		p.stats.RegenRate += 0.001
		p.stats.RegenRate = math.Round(p.stats.RegenRate*10000) / 10000
		return true, fmt.Sprintf("Auto-Healer upgraded to Level %d! (%v interval, %.1f%% heal)", p.upgrades.AutoHealer, p.stats.ReviveDelay, p.stats.RegenRate*100)

	case UpgradeLifesteal:
		p.upgrades.Lifesteal++
		p.stats.Lifesteal = min(0.20, p.stats.Lifesteal+0.002)
		p.stats.Lifesteal = math.Round(p.stats.Lifesteal*10000) / 10000
		return true, fmt.Sprintf("Lifesteal upgraded to Level %d! (%.1f%%)", p.upgrades.Lifesteal, p.stats.Lifesteal*100)

	case UpgradeDoubleHit:
		p.upgrades.DoubleHit++
		p.stats.DoubleHit = min(0.15, math.Round((float64(p.upgrades.DoubleHit)*0.15/float64(MaxUpgradeLevel))*10000)/10000)
		return true, fmt.Sprintf("Double Hit upgraded to Level %d! (%.1f%%)", p.upgrades.DoubleHit, p.stats.DoubleHit*100)

	case UpgradeXPBonus:
		p.upgrades.XPBonus++
		baseXP := min(1.0, math.Round((float64(p.upgrades.XPBonus)*1.0/float64(MaxUpgradeLevel))*10000)/10000)
		p.stats.XPBonus = math.Round((baseXP+float64(p.prestige.XPBonus)*0.01)*10000) / 10000
		return true, fmt.Sprintf("XP Scaling upgraded to Level %d! (+%.1f%% XP)", p.upgrades.XPBonus, p.stats.XPBonus*100)

	case UpgradeSpellPower:
		p.upgrades.SpellPower++
		p.upgrades.SpellDamage = p.upgrades.SpellPower
		baseSpell := min(1.0, math.Round((float64(p.upgrades.SpellPower)*1.0/float64(MaxUpgradeLevel))*10000)/10000)
		prestigeSpell := max(p.prestige.SpellPower, p.prestige.SpellDamage)
		p.stats.SpellPower = math.Round((baseSpell+float64(prestigeSpell)*0.01)*10000) / 10000
		p.stats.SpellDamage = p.stats.SpellPower
		return true, fmt.Sprintf("Spell Power upgraded to Level %d! (+%.1f%% Power)", p.upgrades.SpellPower, p.stats.SpellPower*100)

	case UpgradeSpellVamp:
		p.upgrades.SpellVamp++
		baseVamp := min(0.20, math.Round((float64(p.upgrades.SpellVamp)*0.20/float64(MaxUpgradeLevel))*10000)/10000)
		p.stats.SpellVamp = min(0.50, math.Round((baseVamp+float64(p.prestige.SpellVamp)*0.001)*10000)/10000)
		return true, fmt.Sprintf("Spell Vamp upgraded to Level %d! (%.1f%%)", p.upgrades.SpellVamp, p.stats.SpellVamp*100)

	default:
		return false, "Unknown upgrade type"
	}
}

// getAvailableUpgradesLocked returns all upgrade types that have not yet reached MaxUpgradeLevel.
// Caller MUST hold p.mu read or write lock.
func (p *Player) getAvailableUpgradesLocked() []UpgradeType {
	var available []UpgradeType
	for _, u := range AllUpgradeTypes {
		if p.upgrades.Get(u) < MaxUpgradeLevel {
			available = append(available, u)
		}
	}
	return available
}

// BuyUpgrade attempts to purchase the next level of the specified upgrade in a thread-safe manner.
func (p *Player) BuyUpgrade(u UpgradeType) (bool, string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	currentLvl := p.upgrades.Get(u)
	if currentLvl >= MaxUpgradeLevel {
		return false, "Upgrade is already at maximum level (99)!"
	}

	cost := CalculateUpgradeCost(currentLvl)

	if p.resources.Iron < cost.Iron ||
		p.resources.Silver < cost.Silver ||
		p.resources.Gold < cost.Gold ||
		p.resources.Ticket < cost.Ticket {
		return false, "Insufficient resources!"
	}

	p.resources.Iron -= cost.Iron
	p.resources.Silver -= cost.Silver
	p.resources.Gold -= cost.Gold
	p.resources.Ticket -= cost.Ticket

	p.meta.IronSpent += cost.Iron
	p.meta.SilverSpent += cost.Silver
	p.meta.GoldSpent += cost.Gold
	p.meta.TicketSpent += cost.Ticket
	p.meta.TotalUpgradesPurchased++
	p.session.UpgradesPurchased++

	return p.applyUpgradeLocked(u)
}

// RollTicketUpgradeCount determines the number of upgrades granted by a single ticket roll.
// If isMilestone is true (every 5th ticket spent), guarantees at least 3 or more upgrades (3-5).
// Otherwise, grants 0-5 upgrades with 0 having the highest chance (just barely above 1) and 5 being extremely rare (0.5%).
func RollTicketUpgradeCount(isMilestone bool) int {
	r := rand.Float64()
	if isMilestone {
		// Guaranteed 3 or more: 3 (75%), 4 (22%), 5 (3%)
		switch {
		case r < 0.75:
			return 3
		case r < 0.97:
			return 4
		default:
			return 5
		}
	}

	// Normal roll: 0-5 upgrades, with 0 having the highest chance (barely edging out 1), and 5 extremely rare (0.5%)
	// 0: 38% (0.000 -> 0.380)
	// 1: 36% (0.380 -> 0.740)
	// 2: 17% (0.740 -> 0.910)
	// 3: 6.5% (0.910 -> 0.975)
	// 4: 2.0% (0.975 -> 0.995)
	// 5: 0.5% (0.995 -> 1.000)
	switch {
	case r < 0.38:
		return 0
	case r < 0.74:
		return 1
	case r < 0.91:
		return 2
	case r < 0.975:
		return 3
	case r < 0.995:
		return 4
	default:
		return 5
	}
}

// RedeemTicket spends 1 ticket to roll for 1-5 upgrades (with 5 being extremely rare).
// Every 5th ticket spent guarantees at least 3 or more upgrades.
// Upgrades can be any available upgrade, with repeats allowed.
func (p *Player) RedeemTicket() (TicketRollResult, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.resources.Ticket < 1 {
		return TicketRollResult{
			Success: false,
			Message: "Insufficient tickets! You need at least 1 🎟️ to roll.",
		}, fmt.Errorf("insufficient tickets")
	}

	available := p.getAvailableUpgradesLocked()
	if len(available) == 0 {
		return TicketRollResult{
			Success: false,
			Message: "All upgrades are already at maximum level (99)!",
		}, fmt.Errorf("all upgrades maxed")
	}

	// Deduct ticket and track expenditure
	p.resources.Ticket--
	p.meta.TicketSpent++
	p.meta.TicketsRedeemed++

	isMilestone := (p.meta.TicketsRedeemed % 5 == 0)
	numUpgrades := RollTicketUpgradeCount(isMilestone)

	var gains []UpgradeGain
	for range numUpgrades {
		available = p.getAvailableUpgradesLocked()
		if len(available) == 0 {
			break
		}
		// Pick random available upgrade (repeats allowed)
		pick := available[rand.N(len(available))]
		ok, msg := p.applyUpgradeLocked(pick)
		if ok {
			p.meta.TotalUpgradesPurchased++
			p.session.UpgradesPurchased++
			gains = append(gains, UpgradeGain{
				Type:     pick,
				Name:     pick.Name(),
				NewLevel: p.upgrades.Get(pick),
				Message:  msg,
			})
		}
	}

	var resultMsg string
	if isMilestone {
		resultMsg = fmt.Sprintf("Milestone bonus roll! Granted %d upgrades.", len(gains))
	} else if len(gains) == 0 {
		resultMsg = "Ticket roll granted no upgrades."
	} else {
		resultMsg = fmt.Sprintf("Ticket roll granted %d upgrade(s).", len(gains))
	}

	return TicketRollResult{
		Success:        true,
		Message:        resultMsg,
		NumUpgrades:    len(gains),
		IsMilestone:    isMilestone,
		UpgradesGained: gains,
	}, nil
}

// RedeemTickets spends multiple tickets in sequence, respecting the 5th-ticket milestone bonus.
func (p *Player) RedeemTickets(count int) ([]TicketRollResult, error) {
	if count <= 0 {
		return nil, fmt.Errorf("invalid ticket count: must be greater than 0")
	}

	p.mu.Lock()
	if p.resources.Ticket < int64(count) {
		p.mu.Unlock()
		return nil, fmt.Errorf("insufficient tickets! You have %d 🎟️, need %d", p.resources.Ticket, count)
	}
	p.mu.Unlock()

	var results []TicketRollResult
	for range count {
		res, err := p.RedeemTicket()
		if err != nil {
			return results, err
		}
		results = append(results, res)
	}
	return results, nil
}

// TicketsUntilBonus returns the number of tickets needed to trigger the next 3+ milestone bonus.
func (p *Player) TicketsUntilBonus() int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	rem := int(p.meta.TicketsRedeemed % 5)
	return 5 - rem
}

// SmeltIronToSilver converts iron into silver at a 100:1 ratio.
func (p *Player) SmeltIronToSilver(silverAmount int64) (bool, string) {
	if silverAmount <= 0 {
		return false, "Invalid smelt amount! Must smelt at least 1 Silver."
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	ironCost := silverAmount * 100
	if p.resources.Iron < ironCost {
		return false, fmt.Sprintf("Insufficient Iron! You have %d ⛏️, need %d", p.resources.Iron, ironCost)
	}

	p.resources.Iron -= ironCost
	p.meta.IronSpent += ironCost
	p.resources.Silver += silverAmount
	p.meta.SilverGained += silverAmount
	p.session.SilverGained += silverAmount

	return true, fmt.Sprintf("Smelted %d Iron into %d Silver! (100:1)", ironCost, silverAmount)
}

// SmeltMaxIronToSilver converts as much iron as possible into silver at a 100:1 ratio.
func (p *Player) SmeltMaxIronToSilver() (bool, string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	maxSilver := p.resources.Iron / 100
	if maxSilver <= 0 {
		return false, fmt.Sprintf("Insufficient Iron! You have %d ⛏️, need at least 100 to smelt 1 Silver.", p.resources.Iron)
	}

	ironCost := maxSilver * 100
	p.resources.Iron -= ironCost
	p.meta.IronSpent += ironCost
	p.resources.Silver += maxSilver
	p.meta.SilverGained += maxSilver
	p.session.SilverGained += maxSilver

	return true, fmt.Sprintf("Smelted %d Iron into %d Silver! (100:1)", ironCost, maxSilver)
}

// SmeltSilverToGold converts silver into gold at a 100:1 ratio.
func (p *Player) SmeltSilverToGold(goldAmount int64) (bool, string) {
	if goldAmount <= 0 {
		return false, "Invalid smelt amount! Must smelt at least 1 Gold."
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	silverCost := goldAmount * 100
	if p.resources.Silver < silverCost {
		return false, fmt.Sprintf("Insufficient Silver! You have %d 🪙, need %d", p.resources.Silver, silverCost)
	}

	p.resources.Silver -= silverCost
	p.meta.SilverSpent += silverCost
	p.resources.Gold += goldAmount
	p.meta.GoldGained += goldAmount
	p.session.GoldGained += goldAmount

	return true, fmt.Sprintf("Smelted %d Silver into %d Gold! (100:1)", silverCost, goldAmount)
}

// SmeltMaxSilverToGold converts as much silver as possible into gold at a 100:1 ratio.
func (p *Player) SmeltMaxSilverToGold() (bool, string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	maxGold := p.resources.Silver / 100
	if maxGold <= 0 {
		return false, fmt.Sprintf("Insufficient Silver! You have %d 🪙, need at least 100 to smelt 1 Gold.", p.resources.Silver)
	}

	silverCost := maxGold * 100
	p.resources.Silver -= silverCost
	p.meta.SilverSpent += silverCost
	p.resources.Gold += maxGold
	p.meta.GoldGained += maxGold
	p.session.GoldGained += maxGold

	return true, fmt.Sprintf("Smelted %d Silver into %d Gold! (100:1)", silverCost, maxGold)
}

// SmeltHalfIronToSilver dumps 50% of current Iron into Silver at a 100:1 ratio.
func (p *Player) SmeltHalfIronToSilver() (bool, string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	dump := p.resources.Iron / 2
	silverGain := dump / 100
	if silverGain <= 0 {
		return false, fmt.Sprintf("Insufficient Iron! Need at least 200 ⛏️ so 50%% yields 1 Silver (Have %d ⛏️).", p.resources.Iron)
	}

	p.resources.Iron -= dump
	p.meta.IronSpent += dump
	p.resources.Silver += silverGain
	p.meta.SilverGained += silverGain
	p.session.SilverGained += silverGain

	return true, fmt.Sprintf("Smelted 50%% Iron (%d ⛏️) into %d 🪙 Silver! (100:1)", dump, silverGain)
}

// SmeltHalfSilverToGold dumps 50% of current Silver into Gold at a 100:1 ratio.
func (p *Player) SmeltHalfSilverToGold() (bool, string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	dump := p.resources.Silver / 2
	goldGain := dump / 100
	if goldGain <= 0 {
		return false, fmt.Sprintf("Insufficient Silver! Need at least 200 🪙 so 50%% yields 1 Gold (Have %d 🪙).", p.resources.Silver)
	}

	p.resources.Silver -= dump
	p.meta.SilverSpent += dump
	p.resources.Gold += goldGain
	p.meta.GoldGained += goldGain
	p.session.GoldGained += goldGain

	return true, fmt.Sprintf("Smelted 50%% Silver (%d 🪙) into %d 🟡 Gold! (100:1)", dump, goldGain)
}

// HasPrestigeUnlocked checks whether all 12 base upgrades have reached MaxUpgradeLevel (99).
func (s Snapshot) HasPrestigeUnlocked() bool {
	return s.Upgrades.TotalPurchased() >= s.Upgrades.MaxPurchasable()
}

// IsEquippedPetMaxed checks whether the active equipped companion has maxed all 7 upgrades at Level 99.
func (s Snapshot) IsEquippedPetMaxed() bool {
	if s.EquippedPet == "" {
		return false
	}
	prog := s.GetPetProgress(s.EquippedPet)
	return prog.IsMaxed()
}

// HasPrestigeUnlocked checks whether all 12 base upgrades have reached MaxUpgradeLevel (99).
func (p *Player) HasPrestigeUnlocked() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.hasPrestigeUnlockedLocked()
}

// IsEquippedPetMaxed checks whether the active equipped companion has maxed all 7 upgrades at Level 99.
func (p *Player) IsEquippedPetMaxed() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.equippedPet == "" {
		return false
	}
	prog := p.pets[p.equippedPet]
	return prog.IsMaxed()
}

// CompanionCrystals returns current Companion Crystal balance thread-safely.
func (p *Player) CompanionCrystals() int64 {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.resources.CompanionCrystal
}

// AddCompanionCrystals deposits Companion Crystals into the player's treasury.
func (p *Player) AddCompanionCrystals(n int64) {
	if n <= 0 {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.resources.CompanionCrystal += n
	p.meta.CompanionCrystalsGained += n
	p.session.CompanionCrystalsGained += n
}

// SpendCompanionCrystals deducts Companion Crystals if sufficient balance exists.
func (p *Player) SpendCompanionCrystals(n int64) bool {
	if n <= 0 {
		return true
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.resources.CompanionCrystal < n {
		return false
	}
	p.resources.CompanionCrystal -= n
	p.meta.CompanionCrystalsSpent += n
	return true
}

// BuyPetUpgrade advances one of the 7 core empowerments for the currently equipped pet.
func (p *Player) BuyPetUpgrade(u pet.UpgradeType) (bool, string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.equippedPet == "" {
		return false, "No companion equipped! Equip a pet first."
	}
	if p.pets == nil {
		p.pets = make(map[string]pet.Progress)
	}

	prog := p.pets[p.equippedPet]
	curLvl := prog.Upgrades.Get(u)
	if curLvl >= pet.MaxUpgradeLevel {
		return false, fmt.Sprintf("%s is already at maximum level (%d)!", u.Name(), pet.MaxUpgradeLevel)
	}

	cost := pet.CalculatePetUpgradeCost(curLvl)
	if p.resources.CompanionCrystal < cost {
		return false, fmt.Sprintf("Requires %d 💎 Companion Crystals (You have %d)", cost, p.resources.CompanionCrystal)
	}

	p.resources.CompanionCrystal -= cost
	p.meta.CompanionCrystalsSpent += cost

	prog.Upgrades.Set(u, curLvl+1)
	p.pets[p.equippedPet] = prog

	petName := p.equippedPet
	if p.petCache != nil {
		if tmpl, ok := p.petCache.Get(p.equippedPet); ok {
			petName = tmpl.Name
		}
	}

	return true, fmt.Sprintf("Empowered %s's %s to Level %d! (Spent %d 💎)", petName, u.Name(), curLvl+1, cost)
}

// BuyPetPrestigeUpgrade advances an endless Abyssal mastery for a fully maxed equipped companion.
func (p *Player) BuyPetPrestigeUpgrade(u pet.PrestigeUpgradeType) (bool, string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.equippedPet == "" {
		return false, "No companion equipped! Equip a pet first."
	}
	if p.pets == nil {
		p.pets = make(map[string]pet.Progress)
	}

	prog := p.pets[p.equippedPet]
	if !prog.IsMaxed() {
		return false, "Abyssal Pet Masteries require all 7 base empowerments to reach Level 99!"
	}

	curLvl := prog.Prestige.Get(u)
	cost := pet.CalculatePetPrestigeUpgradeCost(curLvl)
	if p.resources.NightCrystal < cost {
		return false, fmt.Sprintf("Requires %d 🔮 Night Crystals (You have %d)", cost, p.resources.NightCrystal)
	}

	p.resources.NightCrystal -= cost
	p.meta.NightCrystalsSpent += cost

	prog.Prestige.Set(u, curLvl+1)
	p.pets[p.equippedPet] = prog

	petName := p.equippedPet
	if p.petCache != nil {
		if tmpl, ok := p.petCache.Get(p.equippedPet); ok {
			petName = tmpl.Name
		}
	}

	return true, fmt.Sprintf("✦ Abyssal Surge! Upgraded %s's %s to Mastery Lvl %d! (Spent %d 🔮)", petName, u.Name(), curLvl+1, cost)
}

// SmeltAllCompanionCrystalsToNightCrystals converts all Companion Crystals into Night Crystals at an extreme conversion rate (5000:1).
func (p *Player) SmeltAllCompanionCrystalsToNightCrystals() (int64, string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.equippedPet == "" {
		return 0, "No companion equipped! Equip a maxed pet first."
	}
	prog := p.pets[p.equippedPet]
	if !prog.IsMaxed() {
		return 0, "Abyssal Smelting requires your active companion to be fully maxed (all 7 upgrades at Level 99)!"
	}

	const exchangeRate = int64(5000)
	crystals := p.resources.CompanionCrystal / exchangeRate
	if crystals <= 0 {
		return 0, fmt.Sprintf("Insufficient Companion Crystals: requires at least %d 💎 to smelt Night Crystals (You have %d 💎).",
			exchangeRate, p.resources.CompanionCrystal)
	}

	spent := p.resources.CompanionCrystal
	p.resources.CompanionCrystal = 0
	p.meta.CompanionCrystalsSpent += spent
	p.resources.NightCrystal += crystals
	p.meta.NightCrystalsGained += crystals
	p.session.NightCrystalsGained += crystals

	return crystals, fmt.Sprintf("Smelted ALL Companion Crystals (%d 💎) into %d 🔮 Night Crystals! (Exchange Rate: %d:1)",
		spent, crystals, exchangeRate)
}

// SmeltHalfCompanionCrystalsToNightCrystals dumps 50% of current Companion Crystals into Night Crystals at a 5,000:1 ratio.
func (p *Player) SmeltHalfCompanionCrystalsToNightCrystals() (int64, string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.equippedPet == "" {
		return 0, "No companion equipped! Equip a maxed pet first."
	}
	prog := p.pets[p.equippedPet]
	if !prog.IsMaxed() {
		return 0, "Abyssal Smelting requires your active companion to be fully maxed (all 7 upgrades at Level 99)!"
	}

	const exchangeRate = int64(5000)
	dump := p.resources.CompanionCrystal / 2
	crystals := dump / exchangeRate
	if crystals <= 0 {
		return 0, fmt.Sprintf("Insufficient Companion Crystals: need at least %d 💎 so 50%% yields 1 🔮 (Have %d 💎).",
			exchangeRate*2, p.resources.CompanionCrystal)
	}

	p.resources.CompanionCrystal -= dump
	p.meta.CompanionCrystalsSpent += dump
	p.resources.NightCrystal += crystals
	p.meta.NightCrystalsGained += crystals
	p.session.NightCrystalsGained += crystals

	return crystals, fmt.Sprintf("Smelted 50%% Companion Crystals (%d 💎) into %d 🔮 Night Crystals! (5,000:1)",
		dump, crystals)
}

// RedeemPetTicket rolls 1 lucky ticket in the Pet Casino, granting 0-5 pet upgrades (or 10% Abyssal mastery if maxed).
func (p *Player) RedeemPetTicket() (TicketRollResult, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.resources.Ticket < 1 {
		return TicketRollResult{
			Success: false,
			Message: "Insufficient tickets! You need at least 1 🎟️ to roll.",
		}, fmt.Errorf("insufficient tickets")
	}

	if p.equippedPet == "" {
		return TicketRollResult{
			Success: false,
			Message: "No companion equipped! Equip a pet to roll pet empowerments.",
		}, fmt.Errorf("no companion equipped")
	}

	if p.pets == nil {
		p.pets = make(map[string]pet.Progress)
	}
	prog := p.pets[p.equippedPet]

	petName := p.equippedPet
	if p.petCache != nil {
		if tmpl, ok := p.petCache.Get(p.equippedPet); ok {
			petName = tmpl.Name
		}
	}

	// Abyssal Pet Casino when pet is fully maxed:
	if prog.IsMaxed() {
		p.resources.Ticket--
		p.meta.TicketSpent++
		p.meta.TicketsRedeemed++
		p.meta.PrestigeTicketsRolled++

		if rand.Float64() >= 0.10 {
			return TicketRollResult{
				Success:     false,
				Message:     fmt.Sprintf("The abyssal companion energies fizzled for %s... no mastery gained (90%% fizzle rate).", petName),
				NumUpgrades: 0,
			}, nil
		}

		prestigeTypes := pet.AllPetPrestigeUpgradeTypes
		chosen := prestigeTypes[rand.IntN(len(prestigeTypes))]
		curLvl := prog.Prestige.Get(chosen) + 1
		prog.Prestige.Set(chosen, curLvl)
		p.pets[p.equippedPet] = prog

		gain := UpgradeGain{
			Name:     chosen.Name(),
			NewLevel: curLvl,
			Message:  fmt.Sprintf("%s upgraded to Lvl %d", chosen.Name(), curLvl),
		}

		return TicketRollResult{
			Success:        true,
			Message:        fmt.Sprintf("✦ Abyssal Pet Surge! Upgraded %s's %s to Mastery Lvl %d!", petName, chosen.Name(), curLvl),
			NumUpgrades:    1,
			UpgradesGained: []UpgradeGain{gain},
		}, nil
	}

	// Normal Pet Casino:
	var available []pet.UpgradeType
	for _, u := range pet.AllPetUpgradeTypes {
		if prog.Upgrades.Get(u) < pet.MaxUpgradeLevel {
			available = append(available, u)
		}
	}
	if len(available) == 0 {
		return TicketRollResult{
			Success: false,
			Message: fmt.Sprintf("%s is already fully empowered (all 7 upgrades at Level 99)!", petName),
		}, fmt.Errorf("pet maxed")
	}

	p.resources.Ticket--
	p.meta.TicketSpent++
	p.meta.TicketsRedeemed++

	isMilestone := (p.meta.TicketsRedeemed % 5 == 0)
	numUpgrades := RollTicketUpgradeCount(isMilestone)

	var gains []UpgradeGain
	for range numUpgrades {
		available = available[:0]
		for _, u := range pet.AllPetUpgradeTypes {
			if prog.Upgrades.Get(u) < pet.MaxUpgradeLevel {
				available = append(available, u)
			}
		}
		if len(available) == 0 {
			break
		}
		pick := available[rand.IntN(len(available))]
		newLevel := prog.Upgrades.Get(pick) + 1
		prog.Upgrades.Set(pick, newLevel)
		p.pets[p.equippedPet] = prog

		gains = append(gains, UpgradeGain{
			Name:     pick.Name(),
			NewLevel: newLevel,
			Message:  fmt.Sprintf("%s upgraded to Lvl %d", pick.Name(), newLevel),
		})
	}

	var resultMsg string
	if isMilestone {
		resultMsg = fmt.Sprintf("Milestone bonus roll! Granted %d %s empowerments.", len(gains), petName)
	} else if len(gains) == 0 {
		resultMsg = fmt.Sprintf("Ticket roll granted no empowerments for %s.", petName)
	} else {
		resultMsg = fmt.Sprintf("Ticket roll granted %d %s empowerment(s).", len(gains), petName)
	}

	return TicketRollResult{
		Success:        true,
		Message:        resultMsg,
		NumUpgrades:    len(gains),
		IsMilestone:    isMilestone,
		UpgradesGained: gains,
	}, nil
}

// RedeemPetTickets redeems multiple tickets in sequence in the Pet Casino.
func (p *Player) RedeemPetTickets(count int) ([]TicketRollResult, error) {
	if count <= 0 {
		return nil, fmt.Errorf("invalid ticket count: must be greater than 0")
	}

	p.mu.Lock()
	if p.resources.Ticket < int64(count) {
		p.mu.Unlock()
		return nil, fmt.Errorf("insufficient tickets! You have %d 🎟️, need %d", p.resources.Ticket, count)
	}
	p.mu.Unlock()

	var results []TicketRollResult
	for range count {
		res, err := p.RedeemPetTicket()
		if err != nil {
			return results, err
		}
		results = append(results, res)
	}
	return results, nil
}

// RollAllPetPrestigeTickets redeems all tickets at once in the Abyssal Pet Casino.
func (p *Player) RollAllPetPrestigeTickets() TicketRollResult {
	p.mu.Lock()
	defer p.mu.Unlock()

	tickets := p.resources.Ticket
	if tickets <= 0 {
		return TicketRollResult{
			Success: false,
			Message: "No lucky tickets available to roll!",
		}
	}

	if p.equippedPet == "" {
		return TicketRollResult{
			Success: false,
			Message: "No companion equipped! Equip a maxed pet first.",
		}
	}

	prog := p.pets[p.equippedPet]
	if !prog.IsMaxed() {
		return TicketRollResult{
			Success: false,
			Message: "Roll All is only available for fully maxed Abyssal companions!",
		}
	}

	p.resources.Ticket = 0
	p.meta.TicketSpent += tickets
	p.meta.TicketsRedeemed += tickets
	p.meta.PrestigeTicketsRolled += tickets

	var gained []UpgradeGain
	counts := make(map[pet.PrestigeUpgradeType]int)
	for i := int64(0); i < tickets; i++ {
		if rand.Float64() < 0.10 {
			chosen := pet.AllPetPrestigeUpgradeTypes[rand.IntN(len(pet.AllPetPrestigeUpgradeTypes))]
			curLvl := prog.Prestige.Get(chosen) + 1
			prog.Prestige.Set(chosen, curLvl)
			counts[chosen]++
			gained = append(gained, UpgradeGain{
				Name:     chosen.Name(),
				NewLevel: curLvl,
				Message:  fmt.Sprintf("%s upgraded to Lvl %d", chosen.Name(), curLvl),
			})
		}
	}
	p.pets[p.equippedPet] = prog

	petName := p.equippedPet
	if p.petCache != nil {
		if tmpl, ok := p.petCache.Get(p.equippedPet); ok {
			petName = tmpl.Name
		}
	}

	if len(gained) == 0 {
		return TicketRollResult{
			Success:     false,
			Message:     fmt.Sprintf("Rolled %d tickets: All abyssal energies for %s fizzled (90%% fizzle rate).", tickets, petName),
			NumUpgrades: 0,
		}
	}

	var parts []string
	for _, u := range pet.AllPetPrestigeUpgradeTypes {
		if cnt, ok := counts[u]; ok && cnt > 0 {
			parts = append(parts, fmt.Sprintf("%s +%d (Lvl %d)", u.Name(), cnt, prog.Prestige.Get(u)))
		}
	}
	details := strings.Join(parts, ", ")

	return TicketRollResult{
		Success:        true,
		Message:        fmt.Sprintf("✦ Abyssal Surge! Spent %d tickets and gained %d %s Masteries: %s", tickets, len(gained), petName, details),
		NumUpgrades:    len(gained),
		UpgradesGained: gained,
	}
}

func (p *Player) hasPrestigeUnlockedLocked() bool {
	return p.upgrades.TotalPurchased() >= p.upgrades.MaxPurchasable()
}

// NightCrystals returns current Night Crystal balance thread-safely.
func (p *Player) NightCrystals() int64 {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.resources.NightCrystal
}

// AddNightCrystals deposits Night Crystals into the player's treasury.
func (p *Player) AddNightCrystals(n int64) {
	if n <= 0 {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.resources.NightCrystal += n
	p.meta.NightCrystalsGained += n
	p.session.NightCrystalsGained += n
}

// SpendNightCrystals deducts Night Crystals if sufficient balance exists.
func (p *Player) SpendNightCrystals(n int64) bool {
	if n <= 0 {
		return true
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.resources.NightCrystal < n {
		return false
	}
	p.resources.NightCrystal -= n
	p.meta.NightCrystalsSpent += n
	return true
}

// AbysmStreak safely returns the current streak of defeated foes in Enigmatic Abysm without reviving.
func (p *Player) AbysmStreak() int64 {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.meta.AbysmStreak
}

// RecordAbysmWin increments the consecutive streak and lifetime defeat counters in Enigmatic Abysm.
func (p *Player) RecordAbysmWin() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.meta.AbysmStreak++
	p.meta.AbysmTotalDefeats++
	if p.meta.AbysmStreak > p.meta.AbysmBestStreak {
		p.meta.AbysmBestStreak = p.meta.AbysmStreak
	}
}

// ResetAbysmStreak resets the consecutive streak in Enigmatic Abysm to 0 upon player defeat.
func (p *Player) ResetAbysmStreak() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.meta.AbysmStreak = 0
}

// BuyPrestigeUpgrade attempts to purchase a prestige stat upgrade using Night Crystals (🔮).
func (p *Player) BuyPrestigeUpgrade(u PrestigeUpgradeType) (bool, string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if !p.hasPrestigeUnlockedLocked() {
		return false, "Prestige requires all 12 base upgrades to reach Level 99!"
	}

	curLvl := p.prestige.Get(u)
	cost := CalculatePrestigeUpgradeCost(curLvl)
	if p.resources.NightCrystal < cost {
		return false, fmt.Sprintf("Requires %d 🔮 Night Crystals (You have %d)", cost, p.resources.NightCrystal)
	}

	p.resources.NightCrystal -= cost
	p.meta.NightCrystalsSpent += cost
	p.meta.PrestigeUpgradesPurchased++

	ok, msg := p.applyPrestigeUpgradeLocked(u)
	return ok, msg
}

// applyPrestigeUpgradeLocked applies a single level increment to the specified prestige stat.
// Caller MUST hold p.mu write lock.
func (p *Player) applyPrestigeUpgradeLocked(u PrestigeUpgradeType) (bool, string) {
	switch u {
	case PrestigeMaxHP:
		p.prestige.MaxHP++
		p.stats.MaxHP += 150
		p.stats.HP = min(p.effectiveMaxHPLocked(), p.stats.HP+150)
		return true, fmt.Sprintf("Prestige Max HP upgraded to Level %d! (+150 HP)", p.prestige.MaxHP)

	case PrestigeHit:
		p.prestige.Hit++
		p.stats.Hit += 3
		return true, fmt.Sprintf("Prestige Hit upgraded to Level %d! (+3 Atk)", p.prestige.Hit)

	case PrestigeSpeed:
		p.prestige.Speed++
		const minPrestigeInterval = 400 * time.Millisecond
		p.stats.Interval = max(minPrestigeInterval, p.stats.Interval-10*time.Millisecond)
		return true, fmt.Sprintf("Prestige Attack Speed upgraded to Level %d! (%v interval)", p.prestige.Speed, p.stats.Interval)

	case PrestigeCritDamage:
		p.prestige.CritDamage++
		p.stats.CritDamage += 0.02
		p.stats.CritDamage = math.Round(p.stats.CritDamage*10000) / 10000
		return true, fmt.Sprintf("Prestige Crit Damage upgraded to Level %d! (+2.0%%)", p.prestige.CritDamage)

	case PrestigeAutoHealer:
		// Auto-Healer in Prestige only increases % heal, never reducing revive/heal intervals
		p.prestige.AutoHealer++
		p.stats.RegenRate += 0.002
		p.stats.RegenRate = math.Round(p.stats.RegenRate*10000) / 10000
		return true, fmt.Sprintf("Prestige Auto-Healer upgraded to Level %d! (+0.2%% heal)", p.prestige.AutoHealer)

	case PrestigeLifesteal:
		p.prestige.Lifesteal++
		p.stats.Lifesteal = min(0.50, p.stats.Lifesteal+0.001)
		p.stats.Lifesteal = math.Round(p.stats.Lifesteal*10000) / 10000
		return true, fmt.Sprintf("Prestige Lifesteal upgraded to Level %d! (%.2f%%)", p.prestige.Lifesteal, p.stats.Lifesteal*100)

	case PrestigeDoubleHit:
		p.prestige.DoubleHit++
		p.stats.DoubleHit = min(1.0, p.stats.DoubleHit+0.005)
		p.stats.DoubleHit = math.Round(p.stats.DoubleHit*10000) / 10000
		return true, fmt.Sprintf("Prestige Double Hit upgraded to Level %d! (%.1f%%)", p.prestige.DoubleHit, p.stats.DoubleHit*100)

	case PrestigeXPBonus:
		p.prestige.XPBonus++
		p.stats.XPBonus = math.Round((p.stats.XPBonus+0.01)*10000) / 10000
		return true, fmt.Sprintf("Prestige XP Scaling upgraded to Level %d! (+%.1f%% XP)", p.prestige.XPBonus, float64(p.prestige.XPBonus)*1.0)

	case PrestigeSpellPower:
		p.prestige.SpellPower++
		p.prestige.SpellDamage = p.prestige.SpellPower
		p.stats.SpellPower = math.Round((p.stats.SpellPower+0.01)*10000) / 10000
		p.stats.SpellDamage = p.stats.SpellPower
		return true, fmt.Sprintf("Prestige Spell Power upgraded to Level %d! (+%.1f%% Power)", p.prestige.SpellPower, float64(p.prestige.SpellPower)*1.0)

	case PrestigeSpellVamp:
		p.prestige.SpellVamp++
		p.stats.SpellVamp = min(0.50, math.Round((p.stats.SpellVamp+0.001)*10000)/10000)
		return true, fmt.Sprintf("Prestige Spell Vamp upgraded to Level %d! (%.2f%%)", p.prestige.SpellVamp, p.stats.SpellVamp*100)

	default:
		return false, "Unknown prestige upgrade type"
	}
}

// RollPrestigeTicket redeems 1 ticket in the Prestige system with a 10/90 split:
// 10% grants 1 upgrade to a random prestige stat; 90% gives nothing.
func (p *Player) RollPrestigeTicket() TicketRollResult {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.resources.Ticket <= 0 {
		return TicketRollResult{
			Success: false,
			Message: "No lucky tickets available to roll!",
		}
	}

	p.resources.Ticket--
	p.meta.TicketSpent++
	p.meta.TicketsRedeemed++
	p.meta.PrestigeTicketsRolled++

	// 10/90 split: 10% gives 1 prestige upgrade, 90% gives nothing
	if rand.Float64() >= 0.10 {
		return TicketRollResult{
			Success:     false,
			Message:     "The abyssal energies fizzled... no prestige upgrade gained (90% fizzle rate).",
			NumUpgrades: 0,
		}
	}

	types := AllPrestigeUpgradeTypes
	chosen := types[rand.IntN(len(types))]
	ok, msg := p.applyPrestigeUpgradeLocked(chosen)
	if !ok {
		return TicketRollResult{Success: false, Message: msg}
	}
	p.meta.PrestigeUpgradesPurchased++

	gain := UpgradeGain{
		Type:     UpgradeType(chosen),
		Name:     chosen.Name(),
		NewLevel: p.prestige.Get(chosen),
		Message:  msg,
	}

	return TicketRollResult{
		Success:        true,
		Message:        fmt.Sprintf("✦ Abyssal Surge! Upgraded %s to Prestige Lvl %d!", chosen.Name(), gain.NewLevel),
		NumUpgrades:    1,
		UpgradesGained: []UpgradeGain{gain},
	}
}

// RollAllPrestigeTickets redeems all available lucky tickets at once in the Prestige system,
// rolling each with a 10% chance to grant 1 random prestige mastery upgrade.
func (p *Player) RollAllPrestigeTickets() TicketRollResult {
	p.mu.Lock()
	defer p.mu.Unlock()

	tickets := p.resources.Ticket
	if tickets <= 0 {
		return TicketRollResult{
			Success: false,
			Message: "No lucky tickets available to roll!",
		}
	}

	p.resources.Ticket = 0
	p.meta.TicketSpent += tickets
	p.meta.TicketsRedeemed += tickets
	p.meta.PrestigeTicketsRolled += tickets

	var gained []UpgradeGain
	counts := make(map[PrestigeUpgradeType]int)
	for i := int64(0); i < tickets; i++ {
		if rand.Float64() < 0.10 {
			chosen := AllPrestigeUpgradeTypes[rand.IntN(len(AllPrestigeUpgradeTypes))]
			ok, msg := p.applyPrestigeUpgradeLocked(chosen)
			if ok {
				p.meta.PrestigeUpgradesPurchased++
				counts[chosen]++
				gained = append(gained, UpgradeGain{
					Type:     UpgradeType(chosen),
					Name:     chosen.Name(),
					NewLevel: p.prestige.Get(chosen),
					Message:  msg,
				})
			}
		}
	}

	if len(gained) == 0 {
		return TicketRollResult{
			Success:     false,
			Message:     fmt.Sprintf("Rolled %d tickets: All abyssal energies fizzled (90%% fizzle rate).", tickets),
			NumUpgrades: 0,
		}
	}

	var parts []string
	for _, u := range AllPrestigeUpgradeTypes {
		if cnt, ok := counts[u]; ok && cnt > 0 {
			parts = append(parts, fmt.Sprintf("%s +%d (Lvl %d)", u.Name(), cnt, p.prestige.Get(u)))
		}
	}
	details := strings.Join(parts, ", ")

	return TicketRollResult{
		Success:        true,
		Message:        fmt.Sprintf("✦ Abyssal Surge! Spent %d tickets and gained %d Upgrades: %s", tickets, len(gained), details),
		NumUpgrades:    len(gained),
		UpgradesGained: gained,
	}
}

// UpgradePrestigeSorcery advances a spell past Level 99 using elemental gems.
// Damage, healing, and buff potencies scale upward while intervals remain fixed.
func (p *Player) UpgradePrestigeSorcery(spellID string) (bool, string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if !p.hasPrestigeUnlockedLocked() {
		return false, "Sorcery Transcendence requires all 12 base upgrades at Level 99!"
	}

	if p.sorceryCache == nil {
		return false, "Sorcery registry unavailable."
	}
	spell, ok := p.sorceryCache.Get(spellID)
	if !ok {
		return false, "Unknown spell."
	}

	if p.spells == nil {
		p.spells = make(map[string]sorcery.Progress)
	}
	prog := p.spells[spellID]
	if !prog.Unlocked {
		return false, "Sorcery must be unlocked first."
	}
	if prog.Level < sorcery.MaxSpellLevel {
		return false, fmt.Sprintf("Spell must reach Level %d in base Sorcery before Prestige Transcendence!", sorcery.MaxSpellLevel)
	}

	cost := CalculatePrestigeSpellCost(prog.Level)
	playerGems := p.resources.Gems.Get(spell.School)
	if playerGems < cost {
		return false, fmt.Sprintf("Requires %d %s Gems to transcend to Lv %d (You have %d)", cost, spell.School, prog.Level+1, playerGems)
	}

	switch spell.School {
	case sorcery.Earth:
		p.resources.Gems.Earth -= cost
		p.meta.GemsSpent.Earth += cost
	case sorcery.Fire:
		p.resources.Gems.Fire -= cost
		p.meta.GemsSpent.Fire += cost
	case sorcery.Water:
		p.resources.Gems.Water -= cost
		p.meta.GemsSpent.Water += cost
	case sorcery.Wind:
		p.resources.Gems.Wind -= cost
		p.meta.GemsSpent.Wind += cost
	}

	prog.Level++
	p.spells[spellID] = prog

	var gainDesc string
	if spell.DamagePerLevel > 0 {
		gainDesc = fmt.Sprintf("+%d Dmg", spell.DamagePerLevel)
	}
	if spell.HealPerLevel > 0 {
		if gainDesc != "" {
			gainDesc += ", "
		}
		gainDesc += fmt.Sprintf("+%d Heal", spell.HealPerLevel)
	}
	if spell.DoTPerLevel > 0 {
		if gainDesc != "" {
			gainDesc += ", "
		}
		gainDesc += fmt.Sprintf("+%d DoT", spell.DoTPerLevel)
	}
	if spell.BuffSpeed > 0 {
		if gainDesc != "" {
			gainDesc += ", "
		}
		gainDesc += "+0.2% Speed"
	}
	if spell.BuffPetSpeed > 0 {
		if gainDesc != "" {
			gainDesc += ", "
		}
		gainDesc += "+0.2% Pet Speed"
	}
	if spell.BuffCritChance > 0 {
		if gainDesc != "" {
			gainDesc += ", "
		}
		gainDesc += "+0.2% Crit"
	}
	if spell.BuffCritDamage > 0 {
		if gainDesc != "" {
			gainDesc += ", "
		}
		gainDesc += "+0.5% Crit Dmg"
	}
	if spell.SlowEnemy > 0 {
		if gainDesc != "" {
			gainDesc += ", "
		}
		gainDesc += "+0.2% Slow"
	}
	if gainDesc == "" {
		gainDesc = "+Power"
	}

	return true, fmt.Sprintf("Transcended %s to Lv %d! (%s)", spell.Name, prog.Level, gainDesc)
}

// SmeltAllToNightCrystals converts all Iron, Silver, and Gold into Night Crystals at an intentionally steep conversion rate.
// Rate: 50,000 Iron = 1 🔮, 10,000 Silver = 1 🔮, 50 Gold = 1 🔮.
func (p *Player) SmeltAllToNightCrystals() (int64, string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if !p.hasPrestigeUnlockedLocked() {
		return 0, "Abyssal Smelting requires all 12 base upgrades at Level 99!"
	}

	crystalsFromIron := p.resources.Iron / 50000
	crystalsFromSilver := p.resources.Silver / 10000
	crystalsFromGold := p.resources.Gold / 50
	totalCrystals := crystalsFromIron + crystalsFromSilver + crystalsFromGold

	if totalCrystals <= 0 {
		return 0, "Insufficient materials: requires at least 50k Iron, 10k Silver, or 50 Gold to smelt Night Crystals."
	}

	ironSpent := p.resources.Iron
	silverSpent := p.resources.Silver
	goldSpent := p.resources.Gold

	p.resources.Iron = 0
	p.resources.Silver = 0
	p.resources.Gold = 0
	p.resources.NightCrystal += totalCrystals
	p.meta.NightCrystalsGained += totalCrystals
	p.session.NightCrystalsGained += totalCrystals

	p.meta.IronSpent += ironSpent
	p.meta.SilverSpent += silverSpent
	p.meta.GoldSpent += goldSpent

	return totalCrystals, fmt.Sprintf("Smelted ALL legacy resources into %d 🔮 Night Crystals! (Drained %d Iron, %d Silver, %d Gold)",
		totalCrystals, ironSpent, silverSpent, goldSpent)
}

// SmeltHalfIronToNightCrystals dumps 50% of current Iron into Night Crystals at a 50,000:1 ratio.
func (p *Player) SmeltHalfIronToNightCrystals() (int64, string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if !p.hasPrestigeUnlockedLocked() {
		return 0, "Abyssal Smelting requires all 12 base upgrades at Level 99!"
	}

	dump := p.resources.Iron / 2
	crystals := dump / 50000
	if crystals <= 0 {
		return 0, fmt.Sprintf("Insufficient Iron: need at least 100,000 ⛏️ so 50%% yields 1 🔮 (Have %d ⛏️).", p.resources.Iron)
	}

	p.resources.Iron -= dump
	p.meta.IronSpent += dump
	p.resources.NightCrystal += crystals
	p.meta.NightCrystalsGained += crystals
	p.session.NightCrystalsGained += crystals

	return crystals, fmt.Sprintf("Smelted 50%% Iron (%d ⛏️) into %d 🔮 Night Crystals! (50,000:1)", dump, crystals)
}

// SmeltHalfSilverToNightCrystals dumps 50% of current Silver into Night Crystals at a 10,000:1 ratio.
func (p *Player) SmeltHalfSilverToNightCrystals() (int64, string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if !p.hasPrestigeUnlockedLocked() {
		return 0, "Abyssal Smelting requires all 12 base upgrades at Level 99!"
	}

	dump := p.resources.Silver / 2
	crystals := dump / 10000
	if crystals <= 0 {
		return 0, fmt.Sprintf("Insufficient Silver: need at least 20,000 🪙 so 50%% yields 1 🔮 (Have %d 🪙).", p.resources.Silver)
	}

	p.resources.Silver -= dump
	p.meta.SilverSpent += dump
	p.resources.NightCrystal += crystals
	p.meta.NightCrystalsGained += crystals
	p.session.NightCrystalsGained += crystals

	return crystals, fmt.Sprintf("Smelted 50%% Silver (%d 🪙) into %d 🔮 Night Crystals! (10,000:1)", dump, crystals)
}

// SmeltHalfGoldToNightCrystals dumps 50% of current Gold into Night Crystals at a 50:1 ratio.
func (p *Player) SmeltHalfGoldToNightCrystals() (int64, string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if !p.hasPrestigeUnlockedLocked() {
		return 0, "Abyssal Smelting requires all 12 base upgrades at Level 99!"
	}

	dump := p.resources.Gold / 2
	crystals := dump / 50
	if crystals <= 0 {
		return 0, fmt.Sprintf("Insufficient Gold: need at least 100 🟡 so 50%% yields 1 🔮 (Have %d 🟡).", p.resources.Gold)
	}

	p.resources.Gold -= dump
	p.meta.GoldSpent += dump
	p.resources.NightCrystal += crystals
	p.meta.NightCrystalsGained += crystals
	p.session.NightCrystalsGained += crystals

	return crystals, fmt.Sprintf("Smelted 50%% Gold (%d 🟡) into %d 🔮 Night Crystals! (50:1)", dump, crystals)
}

// CreateMaxedTestHero instantiates a fully maximized test player with all 9 upgrades at Level 99,
// unlocked Abysm zone, Chuck pet, transcended materials, and spells.
func CreateMaxedTestHero(name string) *Player {
	if name == "" {
		name = "Transcended Sneed"
	}
	p := NewPlayer(name)
	p.mu.Lock()
	defer p.mu.Unlock()

	p.stats.Level = 99
	p.stats.XP = 0

	// Set all 12 base upgrades to 99
	p.upgrades = UpgradeLevels{
		MaxHP:       99,
		Hit:         99,
		HitChance:   99,
		Speed:       99,
		CritChance:  99,
		CritDamage:  99,
		AutoHealer:  99,
		Lifesteal:   99,
		DoubleHit:   99,
		XPBonus:     99,
		SpellPower:  99,
		SpellDamage: 99,
		SpellVamp:   99,
	}

	// Calculate base stats with 99 upgrades (using muted 1-99 scaling and robust HP)
	p.stats.MaxHP = 100 + 98*25 + 99*75
	p.stats.HP = p.effectiveMaxHPLocked()
	p.stats.Hit = 15 + 99*2
	p.stats.Chance = min(0.9975, 0.75+99*0.0025)
	p.stats.Interval = max(1200*time.Millisecond, 5*time.Second-99*36*time.Millisecond)
	p.stats.CritChance = min(1.0, 0.05+99*0.005)
	p.stats.CritDamage = 0.20 + 99*0.01
	p.stats.ReviveDelay = 10 * time.Second
	p.stats.RegenInterval = 10 * time.Second
	p.stats.RegenRate = 0.01 + 99*0.001
	p.stats.Lifesteal = 0.20
	p.stats.DoubleHit = 0.15
	p.stats.XPBonus = 1.0
	p.stats.SpellPower = 1.0
	p.stats.SpellDamage = 1.0
	p.stats.SpellVamp = 0.20

	// Populate meta stats so all lifetime achievements are properly maxed (Level 99)
	defeatsMap := make(map[string]int64)
	for i := 1; i <= 60; i++ {
		defeatsMap[fmt.Sprintf("foe_%d", i)] = 500
	}
	for _, z := range zone.AllZones {
		if z.UnlockBossID != "" {
			defeatsMap[z.UnlockBossID] = 50
		}
	}
	defeatsMap["boss_susurrous_archmage"] = 50
	p.meta = MetaStats{
		TotalEnemiesDefeated:   500000,
		TotalXPGained:          50000000.0,
		TotalUpgradesPurchased: int64(len(AllUpgradeTypes) * MaxUpgradeLevel),
		TotalDamageDealt:       25000000,
		TotalSpellDamageDealt:  10000000,
		TotalSpellHealingDone:  5000000,
		IronGained:              5000000,
		SilverGained:            2000000,
		GoldGained:              50000,
		CompanionCrystalsGained: 500000,
		CompanionCrystalsSpent:  350000,
		TicketsRedeemed:         1000,
		TotalSpellsCast:         50000,
		EnemyDefeats:            defeatsMap,
	}

	// Generous resources for testing
	p.resources = Resources{
		Iron:             250000,
		Silver:           50000,
		Gold:             250,
		Ticket:           50,
		NightCrystal:     500,
		CompanionCrystal: 50000,
		Gems: Gems{
			Earth: 2500,
			Fire:  2500,
			Water: 2500,
			Wind:  2500,
		},
	}

	// Unlock all default spells at level 99
	for _, sp := range sorcery.DefaultSpells() {
		p.spells[sp.ID] = sorcery.Progress{
			Unlocked: true,
			Level:    99,
		}
	}
	p.equippedSorcery = "fire_pyroclasm"

	// Equip fully maxed Trusty Mouse pet with all 7 empowerments at Level 99
	maxPetUpgrades := pet.Upgrades{
		Attack:     99,
		HitChance:  99,
		CritChance: 99,
		CritDamage: 99,
		Speed:      99,
		DoubleHit:  99,
		HeroBuff:   99,
	}
	p.pets["trusty_mouse"] = pet.Progress{
		Level:    99,
		XP:       0,
		Upgrades: maxPetUpgrades,
	}
	p.pets["chuck"] = pet.Progress{
		Level:    99,
		XP:       0,
		Upgrades: maxPetUpgrades,
	}
	p.equippedPet = "trusty_mouse"

	// Set zone to Enigmatic Abysm
	p.base.CurrentZone = zone.EnigmaticAbysm

	// Max zone mastery for other zones
	for _, z := range zone.AllZones {
		p.zoneProgress[z.ID] = ZoneProgress{
			Level: 99,
			XP:    0,
		}
	}

	return p
}

