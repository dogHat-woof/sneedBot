// Package bootstrap initializes, hydrates, and caches static game assets
// and registries from embedded seeds for use throughout the application lifecycle.
package bootstrap

import (
	"fmt"

	"sneeder/pkg/enemy"
	"sneeder/resources"
)

// GameData holds central read-only caches for runtime game assets.
type GameData struct {
	Enemies *enemy.Cache
	// Zones *zone.Cache
	// Items *item.Cache
}

// InitGameData hydrates all static game asset registries from the embedded seeds.
func InitGameData() (*GameData, error) {
	enemyCache, err := enemy.LoadFromFS(resources.Seeds, "seeds/enemy.json")
	if err != nil {
		return nil, fmt.Errorf("failed to initialize enemy cache: %w", err)
	}

	return &GameData{
		Enemies: enemyCache,
	}, nil
}
