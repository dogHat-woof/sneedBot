// Package bootstrap initializes, hydrates, and caches static game assets
// and registries from embedded seeds for use throughout the application lifecycle.
package bootstrap

import (
	"fmt"

	"sneeder/pkg/enemy"
	"sneeder/pkg/pet"
	"sneeder/pkg/sorcery"
	"sneeder/resources"
)

// GameData holds central read-only caches for runtime game assets.
type GameData struct {
	Enemies   *enemy.Cache
	Pets      *pet.Cache
	Sorceries *sorcery.Cache
}

// InitGameData hydrates all static game asset registries from the embedded seeds.
func InitGameData() (*GameData, error) {
	enemyCache, err := enemy.LoadFromFS(resources.Seeds, "seeds/enemy.json")
	if err != nil {
		return nil, fmt.Errorf("failed to initialize enemy cache: %w", err)
	}

	petCache, err := pet.LoadFromFS(resources.Seeds, "seeds/pet.json")
	if err != nil {
		return nil, fmt.Errorf("failed to initialize pet cache: %w", err)
	}

	sorceryCache, err := sorcery.LoadFromFS(resources.Seeds, "seeds/sorcery.json")
	if err != nil {
		sorceryCache = sorcery.NewCache(sorcery.DefaultSpells())
	}

	return &GameData{
		Enemies:   enemyCache,
		Pets:      petCache,
		Sorceries: sorceryCache,
	}, nil
}
