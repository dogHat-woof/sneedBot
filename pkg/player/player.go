package player

import "time"

type Player struct {
	Name  string
	Level int
	XP    float32

	HP       int
	Hit      int
	Chance   float32
	Interval time.Duration
}

func NewPlayer(name string) *Player {
	player := &Player{
		Name:  name,
		Level: 1,
		XP:    0.0,

		HP:       100000,
		Hit:      50,
		Chance:   .75,
		Interval: 250 * time.Millisecond,
	}
	return player
}
