// Package pet implements battle companion definitions, leveling curves,
// passive player buffs, and attack attributes.
package pet

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// MaxPetLevel defines the highest level a pet companion can reach.
const MaxPetLevel int64 = 99

// MaxUpgradeLevel defines the highest level achievable for any standard pet upgrade.
const MaxUpgradeLevel = 99

// RequiredPetXP returns the XP required for a pet to advance from level to level+1.
func RequiredPetXP(level int64) float64 {
	level = max(1, level)
	return float64(level) * 150.0
}

// UpgradeType identifies a specific pet stat upgrade.
type UpgradeType int

const (
	UpgradeAttack UpgradeType = iota + 1
	UpgradeHitChance
	UpgradeCritChance
	UpgradeCritDamage
	UpgradeSpeed
	UpgradeDoubleHit
	UpgradeHeroBuff
)

var AllPetUpgradeTypes = []UpgradeType{
	UpgradeAttack,
	UpgradeHitChance,
	UpgradeCritChance,
	UpgradeCritDamage,
	UpgradeSpeed,
	UpgradeDoubleHit,
	UpgradeHeroBuff,
}

func (u UpgradeType) Name() string {
	switch u {
	case UpgradeAttack:
		return "Attack Damage"
	case UpgradeHitChance:
		return "Hit Chance"
	case UpgradeCritChance:
		return "Crit Chance"
	case UpgradeCritDamage:
		return "Crit Damage"
	case UpgradeSpeed:
		return "Attack Speed"
	case UpgradeDoubleHit:
		return "Double Hit"
	case UpgradeHeroBuff:
		return "Hero Buff"
	default:
		return "Unknown"
	}
}

func (u UpgradeType) Icon() string {
	switch u {
	case UpgradeAttack:
		return "⚔️"
	case UpgradeHitChance:
		return "🎯"
	case UpgradeCritChance:
		return "💥"
	case UpgradeCritDamage:
		return "⚡"
	case UpgradeSpeed:
		return "⏳"
	case UpgradeDoubleHit:
		return "✨"
	case UpgradeHeroBuff:
		return "🛡️"
	default:
		return "🐾"
	}
}

func (u UpgradeType) Description() string {
	switch u {
	case UpgradeAttack:
		return "+2 Atk per level"
	case UpgradeHitChance:
		return "+0.3% Accuracy per level"
	case UpgradeCritChance:
		return "+0.3% Crit Chance per level"
	case UpgradeCritDamage:
		return "+1.0% Crit Dmg per level"
	case UpgradeSpeed:
		return "-30ms attack interval per level"
	case UpgradeDoubleHit:
		return "+0.3% Double Hit per level"
	case UpgradeHeroBuff:
		return "Amplifies companion hero buff up to +100%"
	default:
		return ""
	}
}

// PrestigeUpgradeType identifies a specific pet stat that can be endlessly upgraded in the Abyssal realm.
type PrestigeUpgradeType int

const (
	PrestigeAttack PrestigeUpgradeType = iota + 1
	PrestigeCritDamage
	PrestigeSpeed
	PrestigeDoubleHit
	PrestigeHeroBuff
)

var AllPetPrestigeUpgradeTypes = []PrestigeUpgradeType{
	PrestigeAttack,
	PrestigeCritDamage,
	PrestigeSpeed,
	PrestigeDoubleHit,
	PrestigeHeroBuff,
}

func (u PrestigeUpgradeType) Name() string {
	switch u {
	case PrestigeAttack:
		return "Attack Damage"
	case PrestigeCritDamage:
		return "Crit Damage"
	case PrestigeSpeed:
		return "Attack Speed"
	case PrestigeDoubleHit:
		return "Double Hit"
	case PrestigeHeroBuff:
		return "Hero Buff"
	default:
		return "Unknown"
	}
}

func (u PrestigeUpgradeType) Icon() string {
	switch u {
	case PrestigeAttack:
		return "⚔️"
	case PrestigeCritDamage:
		return "⚡"
	case PrestigeSpeed:
		return "⏳"
	case PrestigeDoubleHit:
		return "✨"
	case PrestigeHeroBuff:
		return "🛡️"
	default:
		return "🔮"
	}
}

func (u PrestigeUpgradeType) Description() string {
	switch u {
	case PrestigeAttack:
		return "+3 Atk per level"
	case PrestigeCritDamage:
		return "+2.0% Crit Dmg per level"
	case PrestigeSpeed:
		return "-10ms attack interval per level"
	case PrestigeDoubleHit:
		return "+0.5% Double Hit per level"
	case PrestigeHeroBuff:
		return "+1.0% Hero Buff per level"
	default:
		return ""
	}
}

// Upgrades tracks levels for the 7 core companion empowerments (0-99).
type Upgrades struct {
	Attack     int `json:"attack"`
	HitChance  int `json:"hit_chance"`
	CritChance int `json:"crit_chance"`
	CritDamage int `json:"crit_damage"`
	Speed      int `json:"speed"`
	DoubleHit  int `json:"double_hit"`
	HeroBuff   int `json:"hero_buff"`
}

func (u Upgrades) Get(t UpgradeType) int {
	switch t {
	case UpgradeAttack:
		return u.Attack
	case UpgradeHitChance:
		return u.HitChance
	case UpgradeCritChance:
		return u.CritChance
	case UpgradeCritDamage:
		return u.CritDamage
	case UpgradeSpeed:
		return u.Speed
	case UpgradeDoubleHit:
		return u.DoubleHit
	case UpgradeHeroBuff:
		return u.HeroBuff
	default:
		return 0
	}
}

func (u *Upgrades) Set(t UpgradeType, val int) {
	switch t {
	case UpgradeAttack:
		u.Attack = val
	case UpgradeHitChance:
		u.HitChance = val
	case UpgradeCritChance:
		u.CritChance = val
	case UpgradeCritDamage:
		u.CritDamage = val
	case UpgradeSpeed:
		u.Speed = val
	case UpgradeDoubleHit:
		u.DoubleHit = val
	case UpgradeHeroBuff:
		u.HeroBuff = val
	}
}

// PrestigeUpgrades tracks endless masteries past Level 99 in the Abyssal realm.
type PrestigeUpgrades struct {
	Attack     int `json:"attack"`
	CritDamage int `json:"crit_damage"`
	Speed      int `json:"speed"`
	DoubleHit  int `json:"double_hit"`
	HeroBuff   int `json:"hero_buff"`
}

func (u PrestigeUpgrades) Get(t PrestigeUpgradeType) int {
	switch t {
	case PrestigeAttack:
		return u.Attack
	case PrestigeCritDamage:
		return u.CritDamage
	case PrestigeSpeed:
		return u.Speed
	case PrestigeDoubleHit:
		return u.DoubleHit
	case PrestigeHeroBuff:
		return u.HeroBuff
	default:
		return 0
	}
}

func (u *PrestigeUpgrades) Set(t PrestigeUpgradeType, val int) {
	switch t {
	case PrestigeAttack:
		u.Attack = val
	case PrestigeCritDamage:
		u.CritDamage = val
	case PrestigeSpeed:
		u.Speed = val
	case PrestigeDoubleHit:
		u.DoubleHit = val
	case PrestigeHeroBuff:
		u.HeroBuff = val
	}
}

// CalculatePetUpgradeCost returns Companion Crystals (💎) cost for level to level+1.
func CalculatePetUpgradeCost(level int) int64 {
	level = max(0, level)
	if level >= MaxUpgradeLevel {
		return 0
	}
	L := int64(level)
	return 3 + L*3 + (L*L)/10
}

// CalculatePetPrestigeUpgradeCost returns Night Crystals (🔮) cost for prestige level to level+1.
func CalculatePetPrestigeUpgradeCost(level int) int64 {
	level = max(0, level)
	L := int64(level + 1)
	return 40000 + L*4500 + L*L*500
}

// Pet defines the template attributes, unlock conditions, and passive player bonuses for a companion.
type Pet struct {
	ID             string        `json:"id"`
	Name           string        `json:"name"`
	Description    string        `json:"description"`
	UnlockPercent  float64       `json:"unlock_percent"`
	BaseHit        int64         `json:"base_hit"`
	HitPerLevel    int64         `json:"hit_per_level"`
	Chance         float64       `json:"chance"`
	CritChance     float64       `json:"crit_chance"`
	CritDamage     float64       `json:"crit_damage"`
	DoubleHit      float64       `json:"double_hit"`
	Interval       time.Duration `json:"interval"`
	BuffHit        int64         `json:"buff_hit"`
	BuffChance     float64       `json:"buff_chance"`
	BuffCritChance float64       `json:"buff_crit_chance"`
	BuffCritDamage float64       `json:"buff_crit_damage"`
	BuffDoubleHit  float64       `json:"buff_double_hit"`
	BuffHPPct      float64       `json:"buff_hp_pct,omitempty"`
}

// EffectiveHit calculates the pet's current attack power based on its level.
func (p *Pet) EffectiveHit(level int64) int64 {
	level = max(1, level)
	return p.BaseHit + (level-1)*p.HitPerLevel
}

// IsUnlocked returns whether this pet is available based on bestiary percentage or custom unlocks.
func (p *Pet) IsUnlocked(bestiaryPct float64, customUnlocked bool) bool {
	if p.ID == "trusty_mouse" || p.UnlockPercent <= 0 || customUnlocked {
		return true
	}
	return bestiaryPct >= p.UnlockPercent
}

// BuffSummary produces a readable description of the passive bonuses granted to the player.
func (p *Pet) BuffSummary() string {
	return FormatBuffSummary(p.BuffHit, p.BuffChance, p.BuffCritChance, p.BuffCritDamage, p.BuffDoubleHit, p.BuffHPPct)
}

// FormatBuffSummary formats pet passive buffs into a readable description.
func FormatBuffSummary(hit int64, chance, critChance, critDamage, doubleHit, hpPct float64) string {
	var parts []string
	if hit > 0 {
		parts = append(parts, fmt.Sprintf("+%d Atk", hit))
	}
	if chance > 0 {
		parts = append(parts, fmt.Sprintf("+%.1f%% Hit", chance*100))
	}
	if critChance > 0 {
		parts = append(parts, fmt.Sprintf("+%.1f%% Crit", critChance*100))
	}
	if critDamage > 0 {
		parts = append(parts, fmt.Sprintf("+%.1f%% Crit Dmg", critDamage*100))
	}
	if doubleHit > 0 {
		parts = append(parts, fmt.Sprintf("+%.1f%% Double Hit", doubleHit*100))
	}
	if hpPct > 0 {
		parts = append(parts, fmt.Sprintf("+%.1f%% HP", hpPct*100))
	}
	if len(parts) == 0 {
		return "No Player Buffs"
	}
	return strings.Join(parts, ", ")
}

// Progress tracks player progress for a specific pet companion.
type Progress struct {
	Level    int64            `json:"level"`
	XP       float64          `json:"xp"`
	Upgrades Upgrades         `json:"upgrades"`
	Prestige PrestigeUpgrades `json:"prestige,omitempty"`
}

func (p Progress) TotalUpgradesPurchased() int {
	return p.Upgrades.Attack + p.Upgrades.HitChance + p.Upgrades.CritChance +
		p.Upgrades.CritDamage + p.Upgrades.Speed + p.Upgrades.DoubleHit + p.Upgrades.HeroBuff
}

func (p Progress) MaxUpgrades() int {
	return len(AllPetUpgradeTypes) * MaxUpgradeLevel
}

func (p Progress) UpgradePct() float64 {
	maxU := p.MaxUpgrades()
	if maxU <= 0 {
		return 0
	}
	return float64(p.TotalUpgradesPurchased()) / float64(maxU)
}

func (p Progress) IsMaxed() bool {
	return p.Upgrades.Attack >= MaxUpgradeLevel &&
		p.Upgrades.HitChance >= MaxUpgradeLevel &&
		p.Upgrades.CritChance >= MaxUpgradeLevel &&
		p.Upgrades.CritDamage >= MaxUpgradeLevel &&
		p.Upgrades.Speed >= MaxUpgradeLevel &&
		p.Upgrades.DoubleHit >= MaxUpgradeLevel &&
		p.Upgrades.HeroBuff >= MaxUpgradeLevel
}

// Snapshot captures an immutable point-in-time state of an equipped pet for combat and UI rendering.
type Snapshot struct {
	ID             string           `json:"id"`
	Name           string           `json:"name"`
	Description    string           `json:"description"`
	Level          int64            `json:"level"`
	XP             float64          `json:"xp"`
	ReqXP          float64          `json:"req_xp"`
	Hit            int64            `json:"hit"`
	Chance         float64          `json:"chance"`
	CritChance     float64          `json:"crit_chance"`
	CritDamage     float64          `json:"crit_damage"`
	DoubleHit      float64          `json:"double_hit"`
	Interval       time.Duration    `json:"interval"`
	BuffHit        int64            `json:"buff_hit"`
	BuffChance     float64          `json:"buff_chance"`
	BuffCritChance float64          `json:"buff_crit_chance"`
	BuffCritDamage float64          `json:"buff_crit_damage"`
	BuffDoubleHit  float64          `json:"buff_double_hit"`
	BuffHPPct      float64          `json:"buff_hp_pct,omitempty"`
	BuffDesc       string           `json:"buff_desc"`
	Upgrades       Upgrades         `json:"upgrades"`
	Prestige       PrestigeUpgrades `json:"prestige,omitempty"`
}

// Snapshot creates a point-in-time Snapshot from the Pet template and user Progress.
func (p *Pet) Snapshot(prog Progress) Snapshot {
	lvl := max(1, prog.Level)
	if p.ID != "chuck" {
		lvl = min(MaxPetLevel, lvl)
	}

	// Hero buff multiplier: up to +100% boost at level 99 of standard upgrades, plus prestige bonus
	buffBonusPct := float64(prog.Upgrades.HeroBuff) / float64(MaxUpgradeLevel)
	if prog.Prestige.HeroBuff > 0 {
		buffBonusPct += float64(prog.Prestige.HeroBuff) * 0.01
	}
	buffMult := 1.0 + buffBonusPct

	effBuffHit := int64(math.Round(float64(p.BuffHit) * buffMult))
	effBuffChance := p.BuffChance * buffMult
	effBuffCritChance := p.BuffCritChance * buffMult
	effBuffCritDamage := p.BuffCritDamage * buffMult
	effBuffDoubleHit := p.BuffDoubleHit * buffMult
	effBuffHPPct := p.BuffHPPct * buffMult

	baseHit := p.EffectiveHit(lvl)
	effHit := baseHit + int64(prog.Upgrades.Attack)*2 + int64(prog.Prestige.Attack)*3

	effChance := min(1.0, p.Chance+float64(prog.Upgrades.HitChance)*0.003)
	effCritChance := min(1.0, p.CritChance+float64(prog.Upgrades.CritChance)*0.003)
	effCritDamage := p.CritDamage + float64(prog.Upgrades.CritDamage)*0.01 + float64(prog.Prestige.CritDamage)*0.02

	intervalReduction := time.Duration(prog.Upgrades.Speed)*30*time.Millisecond + time.Duration(prog.Prestige.Speed)*10*time.Millisecond
	minInterval := min(p.Interval, 500*time.Millisecond)
	effInterval := max(minInterval, p.Interval-intervalReduction)

	effDoubleHit := min(1.0, p.DoubleHit+float64(prog.Upgrades.DoubleHit)*0.003+float64(prog.Prestige.DoubleHit)*0.005)

	buffDesc := FormatBuffSummary(effBuffHit, effBuffChance, effBuffCritChance, effBuffCritDamage, effBuffDoubleHit, effBuffHPPct)

	return Snapshot{
		ID:             p.ID,
		Name:           p.Name,
		Description:    p.Description,
		Level:          lvl,
		XP:             prog.XP,
		ReqXP:          RequiredPetXP(lvl),
		Hit:            effHit,
		Chance:         effChance,
		CritChance:     effCritChance,
		CritDamage:     effCritDamage,
		DoubleHit:      effDoubleHit,
		Interval:       effInterval,
		BuffHit:        effBuffHit,
		BuffChance:     effBuffChance,
		BuffCritChance: effBuffCritChance,
		BuffCritDamage: effBuffCritDamage,
		BuffDoubleHit:  effBuffDoubleHit,
		BuffHPPct:      effBuffHPPct,
		BuffDesc:       buffDesc,
		Upgrades:       prog.Upgrades,
		Prestige:       prog.Prestige,
	}
}
