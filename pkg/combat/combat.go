package combat

import (
	"fmt"
	"math"
	"math/rand/v2"
	"time"

	"sneeder/pkg/enemy"
	"sneeder/pkg/player"
)

type Combat struct {
	Player *player.Player
	Enemy  *enemy.Enemy
}

type CombatResult struct {
	HP int
	XP float32
}

func IsMiss(chance float32) bool {
	return rand.Float32() > chance
}

func CalcDamage(max int, floorPct float32) int {
	min := int(math.Floor(float64(max) * float64(floorPct)))

	if min > max {
		min = max
	}
	return rand.N(max-min+1) + min
}

func (c *Combat) Run() *CombatResult {
	playerTicker := time.NewTicker(c.Player.Interval)
	playerMaxHP := c.Player.HP
	enemyTicker := time.NewTicker(c.Enemy.Interval)
	enemyMaxHP := c.Enemy.HP
	stateTicker := time.NewTicker(5 * time.Second)

	defer playerTicker.Stop()
	defer enemyTicker.Stop()

	result := &CombatResult{}

	for {
		select {
		case <-playerTicker.C:
			if IsMiss(c.Player.Chance) {
				fmt.Printf("%s Missed!\n", c.Player.Name)
			} else {
				damage := CalcDamage(c.Player.Hit, .2)
				c.Enemy.HP -= damage
				fmt.Printf("%s hit for %d!\n", c.Player.Name, damage)
			}
			if c.Enemy.HP <= 0 {
				fmt.Printf("%s defeated! You win!\n", c.Enemy.Name)
				result.HP = c.Player.HP
				result.XP = c.Enemy.XP
				return result
			}

		case <-enemyTicker.C:
			if IsMiss(c.Enemy.Chance) {
				fmt.Printf("%s Missed!\n", c.Enemy.Name)
			} else {
				damage := CalcDamage(c.Enemy.Hit, .2)
				c.Player.HP -= damage
				fmt.Printf("%s hit for %d!\n", c.Enemy.Name, damage)
			}
			if c.Player.HP <= 0 {
				fmt.Printf("%s defeated! You lose!\n", c.Player.Name)
				result.HP = max(0, c.Player.HP)
				result.XP = 0
				return result
			}
		case <-stateTicker.C:
			fmt.Printf("%s HP: %d/%d\n", c.Player.Name, c.Player.HP, playerMaxHP)
			fmt.Printf("%s HP: %d/%d\n", c.Enemy.Name, c.Enemy.HP, enemyMaxHP)
		}
	}
}
