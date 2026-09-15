package main

import (
	"context"
	"fmt"
	"time"

	"sneeder/pkg/combat"
	"sneeder/pkg/logger"
)

func (nf *Sneed) startCombat(enemyID string, ring *logger.RingBuffer) {
	// 1. Fetch enemy template from cache and spawn a dynamic Instance
	enemyTemplate := nf.Cache.Enemies.All()[enemyID]
	if enemyTemplate == nil {
		nf.Logger.Error("Enemy not found in cache", "id", enemyID)
		return
	}
	enemyInstance := enemyTemplate.NewInstance()

	// 2. Create a buffered channel for combat events
	events := make(chan combat.CombatEvent, 100)

	// 3. Instantiate and start combat session
	session := combat.NewSession(nf.Player, enemyInstance, events)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	nf.Logger.Info("Starting background combat", "player", nf.Player.Snapshot().Name, "enemy", enemyInstance.Name)
	session.RunBackground(ctx)

	// 4. Consume events from channel until combat finishes (events channel closes)
	for event := range events {
		switch event.Type {
		case combat.EventHit:
			logMsg := fmt.Sprintf("[%s -> %s] Hit for %d dmg! (Lifesteal: %d)",
				event.HitData.AttackerName,
				event.HitData.TargetName,
				event.HitData.DamageDealt,
				event.HitData.Lifesteal,
			)
			fmt.Println(logMsg)
			if ring != nil {
				ring.Append(logMsg)
			}

		case combat.EventMiss:
			logMsg := fmt.Sprintf("[%s] Missed target!", event.Message)
			fmt.Println(logMsg)
			if ring != nil {
				ring.Append(logMsg)
			}

		case combat.EventVictory, combat.EventDefeat:
			fmt.Printf("=== Combat Ended: %s ===\n", event.Message)
			if ring != nil {
				ring.Append(event.Message)
			}
		}
	}
}
