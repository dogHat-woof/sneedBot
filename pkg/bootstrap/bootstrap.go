package bootstrap

import (
	"fmt"

	"sneeder/pkg/enemy"
	"sneeder/resources"
)

type GameData struct {
	Enemies *enemy.Cache
	// Zones *zone.Cache
	// Items *item.Cache
}

func InitGameData() (*GameData, error) {
	enemyCache, err := enemy.LoadFromFS(resources.Seeds, "seeds/enemy.json")
	if err != nil {
		return nil, fmt.Errorf("failed to initialize enemy cache: %w", err)
	}

	return &GameData{
		Enemies: enemyCache,
	}, nil
}
