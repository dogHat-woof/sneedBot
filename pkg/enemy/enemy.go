package enemy

import (
	"time"

	"sneeder/pkg/zone"
)

// Identity holds static identification data
type Identity struct {
	ID    string    `json:"id"`
	Name  string    `json:"name"`
	Zones []zone.ID `json:"zones"`
}

// BaseStats holds static combat properties from template
type BaseStats struct {
	Level    int64         `json:"level"`
	XP       float64       `json:"xp"`
	Silver   int64         `json:"silver,omitempty"`
	MaxHP    int64         `json:"max_hp"`
	Hit      int64         `json:"hit"`
	Chance   float64       `json:"chance"`
	Interval time.Duration `json:"interval"`
}

// Enemy is the immutable cached template (never mutated during combat)
type Enemy struct {
	Identity
	BaseStats
}

// Instance is a active runtime enemy spawned for a specific combat session
type Instance struct {
	*Enemy          // Embedded reference to static template data
	CurrentHP int64 // Ephemeral state for this single fight
}

// NewInstance spawns a fresh combat entity from a cached template
func (e *Enemy) NewInstance() *Instance {
	return &Instance{
		Enemy:     e,
		CurrentHP: e.MaxHP,
	}
}

// Snapshot converts active Instance state into a flat read-only struct for combat processing
type Snapshot struct {
	ID        string
	Name      string
	CurrentHP int64
	MaxHP     int64
	Hit       int64
	Chance    float64
	Interval  time.Duration
	XP        float64
	Silver    int64
}

func (ei *Instance) Snapshot() Snapshot {
	return Snapshot{
		ID:        ei.ID,
		Name:      ei.Name,
		CurrentHP: ei.CurrentHP,
		MaxHP:     ei.MaxHP,
		Hit:       ei.Hit,
		Chance:    ei.Chance,
		Interval:  ei.Interval,
		XP:        ei.XP,
		Silver:    ei.Silver,
	}
}
