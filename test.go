package main

import "fmt"

func (nf *Sneed) playerCacheTest() {
	// check current character cache
	snap := nf.Player.Snapshot()
	fmt.Printf("~~Character Info~~\n%+v\n%+v\n", snap.BaseStats, snap.CombatStats)
}

func (nf *Sneed) gameCacheTest() {
	// check length of enemy cache
	fmt.Printf("Enemies Loaded: %d\n", len(nf.Cache.Enemies.All()))
	// check for actual enemy data cache
	fmt.Println("~~Enemies~~")
	for _, enemy := range nf.Cache.Enemies.All() {
		fmt.Printf("%+v\n", enemy)
	}
}
