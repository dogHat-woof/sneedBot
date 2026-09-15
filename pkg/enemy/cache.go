package enemy

import (
	"cmp"
	"embed"
	"encoding/json"
	"fmt"
	"slices"
	"sync"

	"sneeder/pkg/zone"
)

type Cache struct {
	mu          sync.RWMutex
	all         map[string]*Enemy
	zoneEnemies map[zone.ID][]*Enemy
}

func LoadFromFS(fs embed.FS, path string) (*Cache, error) {
	file, err := fs.Open(path)
	if err != nil {
		return nil, fmt.Errorf("unable to read embedded enemy file %s: %w", path, err)
	}
	defer file.Close()

	var rawEnemies []*Enemy
	if err := json.NewDecoder(file).Decode(&rawEnemies); err != nil {
		return nil, fmt.Errorf("failed parsing enemy json: %w", err)
	}

	cache := &Cache{
		all:         make(map[string]*Enemy, len(rawEnemies)),
		zoneEnemies: make(map[zone.ID][]*Enemy),
	}

	for _, e := range rawEnemies {
		cache.all[e.ID] = e
		for _, zID := range e.Zones {
			cache.zoneEnemies[zID] = append(cache.zoneEnemies[zID], e)
		}
	}

	for zID := range cache.zoneEnemies {
		slices.SortFunc(cache.zoneEnemies[zID], func(a, b *Enemy) int {
			return cmp.Compare(a.ID, b.ID)
		})
	}

	return cache, nil
}

func (c *Cache) All() map[string]*Enemy {
	return c.all
}

func (c *Cache) GetByZone(zID zone.ID) []*Enemy {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.zoneEnemies[zID]
}
