package player

import (
	"sync"
	"time"
)

// BaseStats holds immutable or structural player stats
type BaseStats struct {
	Name         string        `json:"name"`
	BaseInterval time.Duration `json:"base_interval"`
}

// CombatStats holds dynamic combat attributes
type CombatStats struct {
	Level    int64         `json:"level"`
	XP       float64       `json:"xp"`
	MaxHP    int64         `json:"max_hp"`
	HP       int64         `json:"hp"`
	Hit      int64         `json:"hit"`
	Chance   float64       `json:"chance"`
	Interval time.Duration `json:"interval"`
}

// Resources holds dynamic currencies owned by the player
type Resources struct {
	Silver int64 `json:"silver"`
	Ticket int64 `json:"ticket"`
}

type Metadata struct {
	CreatedAt  time.Time     `json:"createdAt"`
	TimePlayed time.Duration `json:"timePlayed"`
}

// SaveData is the serialized format saved to disk
type SaveData struct {
	Base      BaseStats   `json:"base"`
	Stats     CombatStats `json:"stats"`
	Resources Resources   `json:"resources"`
	Metadata  Metadata    `json:"metadata"`
}

// Snapshot is an un-locked, read-only copy for UI/Autosaving/Combat ticks
type Snapshot struct {
	BaseStats
	CombatStats
	Resources
}

// Player is the dynamic, thread-safe actor in memory
type Player struct {
	mu sync.RWMutex

	base      BaseStats
	stats     CombatStats
	resources Resources
	metadata  Metadata
}

func NewPlayer(name string) *Player {
	return &Player{
		base: BaseStats{
			Name:         name,
			BaseInterval: 250 * time.Millisecond,
		},
		stats: CombatStats{
			Level:    1,
			XP:       0.0,
			MaxHP:    100000,
			HP:       100000,
			Hit:      50,
			Chance:   0.75,
			Interval: 4 * time.Second,
		},
		resources: Resources{
			Silver: 0,
			Ticket: 0,
		},
		metadata: Metadata{
			CreatedAt:  time.Now(),
			TimePlayed: 0,
		},
	}
}

func NewPlayerFromSave(data SaveData) *Player {
	return &Player{
		base:      data.Base,
		stats:     data.Stats,
		resources: data.Resources,
		metadata:  data.Metadata,
	}
}

// --- Thread-Safe Methods ---

// AddPlayTime safely increments the total time played
func (p *Player) AddPlayTime(delta time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.metadata.TimePlayed += delta
}

// Snapshot grabs an atomic point-in-time copy of the player's full state
func (p *Player) Snapshot() Snapshot {
	p.mu.RLock()
	defer p.mu.RUnlock()
	stats := p.stats
	if stats.XP < 0 {
		stats.XP = 0
	}
	if stats.HP < 0 {
		stats.HP = 0
	}
	return Snapshot{
		BaseStats:   p.base,
		CombatStats: stats,
		Resources:   p.resources,
	}
}

// SaveData grabs an atomic serializable export of player state
func (p *Player) SaveData() SaveData {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return SaveData{
		Base:      p.base,
		Stats:     p.stats,
		Resources: p.resources,
		Metadata:  p.metadata,
	}
}

// ModifyHP safely adjusts health and returns the updated HP
func (p *Player) ModifyHP(delta int64) int64 {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.stats.HP += delta
	if p.stats.HP > p.stats.MaxHP {
		p.stats.HP = p.stats.MaxHP
	} else if p.stats.HP < 0 {
		p.stats.HP = 0
	}
	return p.stats.HP
}

// AddSilver safely increments silver currency
func (p *Player) AddSilver(amount int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.resources.Silver += amount
}

// AddTicket safely increments ticket currency
func (p *Player) AddTicket(amount int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.resources.Ticket += amount
}

// RequiredXP calculates the XP needed to advance to the next level
func RequiredXP(level int64) float64 {
	if level < 1 {
		level = 1
	}
	return float64(level) * 100.0
}

// AddXP safely applies gains and handles automatic level progression
func (p *Player) AddXP(xp float64) (leveledUp bool) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if xp < 0 {
		xp = 0
	}
	p.stats.XP += xp
	for {
		req := RequiredXP(p.stats.Level)
		if p.stats.XP < req {
			break
		}
		p.stats.XP -= req
		p.stats.Level++
		// Bonus upon level up: increase MaxHP and restore HP
		p.stats.MaxHP += 10
		p.stats.HP = p.stats.MaxHP
		p.resources.Ticket++
		leveledUp = true
	}
	if p.stats.XP < 0 {
		p.stats.XP = 0
	}
	return leveledUp
}

// BuyMaxHPUpgrade allows spending XP on permanent stats
func (p *Player) BuyMaxHPUpgrade(cost float64, hpBonus int64) bool {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.stats.XP < cost {
		return false
	}

	p.stats.XP -= cost
	if p.stats.XP < 0 {
		p.stats.XP = 0
	}
	p.stats.MaxHP += hpBonus
	p.stats.HP += hpBonus
	return true
}

// BuyHitUpgrade allows spending Silver to permanently increase attack power
func (p *Player) BuyHitUpgrade(silverCost int64, hitBonus int64) bool {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.resources.Silver < silverCost {
		return false
	}

	p.resources.Silver -= silverCost
	p.stats.Hit += hitBonus
	return true
}

// BuySpeedUpgrade allows spending Silver to reduce attack interval (capped at min 50ms)
func (p *Player) BuySpeedUpgrade(silverCost int64, reduction time.Duration) bool {
	p.mu.Lock()
	defer p.mu.Unlock()

	const minInterval = 50 * time.Millisecond
	if p.resources.Silver < silverCost || p.stats.Interval <= minInterval {
		return false
	}

	p.resources.Silver -= silverCost
	p.stats.Interval -= reduction
	if p.stats.Interval < minInterval {
		p.stats.Interval = minInterval
	}
	return true
}

// BuyMaxHPUpgradeSilver allows spending Silver to increase MaxHP
func (p *Player) BuyMaxHPUpgradeSilver(silverCost int64, hpBonus int64) bool {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.resources.Silver < silverCost {
		return false
	}

	p.resources.Silver -= silverCost
	p.stats.MaxHP += hpBonus
	p.stats.HP += hpBonus
	return true
}
