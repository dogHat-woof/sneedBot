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

// Get safely retrieves a single enemy template by ID
func (c *Cache) Get(id string) (*Enemy, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	e, ok := c.all[id]
	return e, ok
}

// All returns a shallow copy map of all loaded enemies (Thread-Safe)
func (c *Cache) All() map[string]*Enemy {
	c.mu.RLock()
	defer c.mu.RUnlock()
	copied := make(map[string]*Enemy, len(c.all))
	for k, v := range c.all {
		copied[k] = v
	}
	return copied
}

func (c *Cache) GetByZone(zID zone.ID) []*Enemy {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.zoneEnemies[zID]
}
