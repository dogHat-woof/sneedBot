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
	return Snapshot{
		BaseStats:   p.base,
		CombatStats: p.stats,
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

// AddXP safely applies gains
func (p *Player) AddXP(xp float64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.stats.XP += xp
}

// BuyMaxHPUpgrade allows spending XP on permanent stats
func (p *Player) BuyMaxHPUpgrade(cost float64, hpBonus int64) bool {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.stats.XP < cost {
		return false
	}

	p.stats.XP -= cost
	p.stats.MaxHP += hpBonus
	p.stats.HP += hpBonus
	return true
}
