package main

import "fmt"

func (nf *Sneed) test() {
	// check length of enemy cache
	fmt.Printf("Enemies Loaded: %d\n", len(nf.Cache.Enemies.All()))
	// check actual enemies
	fmt.Println("~~Enemies~~")
	for _, enemy := range nf.Cache.Enemies.All() {
		fmt.Printf("%+v\n", enemy)
	}
	// check character load
	snap := nf.Player.Snapshot()
	fmt.Printf("~~Character Info~~\n%+v\n%+v\n", snap.BaseStats, snap.CombatStats)
}
