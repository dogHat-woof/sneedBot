package main

import (
	"fmt"

	"sneeder/pkg/combat"
	"sneeder/pkg/enemy"
	"sneeder/pkg/player"
)

type Sneed struct {
	Player *player.Player
}

func initSneed() *Sneed {
	return &Sneed{
		player.NewPlayer("sneedEr"),
	}
}

func initEnemy() *enemy.Enemy {
	return enemy.InitTestEnemy()
}

func (s *Sneed) printDetails() {
	fmt.Println("Name: ", s.Player.Name)
	fmt.Println("Level:", s.Player.Level)
	fmt.Println("XP:   ", s.Player.XP)
	fmt.Println("HP:   ", s.Player.HP)
	fmt.Println("Hit:  ", s.Player.Hit)
	fmt.Println("Interval:", s.Player.Interval)
}

func (s *Sneed) combat(enemy *enemy.Enemy) {
	state := combat.Combat{
		Player: s.Player,
		Enemy:  enemy,
	}
	result := state.Run()

	if result.XP > 0 {
		s.Player.XP += result.XP
		fmt.Printf("%s gained %.2f XP!\n", s.Player.Name, result.XP)
	}
}

func main() {
	fmt.Println("starting sneeder")
	s := initSneed()
	s.printDetails()

	e := initEnemy()

	fmt.Printf("Starting combat with %s\n", e.Name)
	s.combat(e)
}
