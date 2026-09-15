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

// Snapshot is an un-locked, read-only copy for UI/Autosaving/Combat ticks
type Snapshot struct {
	BaseStats
	CombatStats
}

// Player is the dynamic, thread-safe actor in memory
type Player struct {
	mu sync.RWMutex

	base  BaseStats
	stats CombatStats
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
			Interval: 4 * time.Second, // manually declared need to create stat helper
		},
	}
}

// --- Thread-Safe Methods ---

// Snapshot grabs an atomic point-in-time copy of the player's full state
func (p *Player) Snapshot() Snapshot {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return Snapshot{
		BaseStats:   p.base,
		CombatStats: p.stats,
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

// AddXP safely applies gains
func (p *Player) AddXP(xp float64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.stats.XP += xp
}

// UpgradeMaxHP allows spending XP on permanent stats
func (p *Player) BuyMaxHPUpgrade(cost float64, hpBonus int64) bool {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.stats.XP < cost {
		return false // Insufficient funds
	}

	p.stats.XP -= cost
	p.stats.MaxHP += hpBonus
	p.stats.HP += hpBonus // Instantly gain max health boost
	return true
}
