package enemy

import "time"

type Enemy struct {
	Name  string
	Level int
	XP    float32

	HP       int
	Hit      int
	Chance   float32
	Interval time.Duration
}

func InitTestEnemy() *Enemy {
	enemy := &Enemy{
		Name:  "test-enemy",
		Level: 1,
		XP:    2.5,

		HP:       100000,
		Hit:      50,
		Chance:   .75,
		Interval: 450 * time.Millisecond,
	}
	return enemy
}
