// cache.go provides a thread-safe registry and indexing cache for enemy templates,
// enabling fast lookups by enemy ID and dynamic pooling by world zone.

package enemy

import (
	"cmp"
	"embed"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"sync"

	"sneeder/pkg/zone"
)

// Cache holds in-memory maps of enemies indexed by unique ID and world zones.
type Cache struct {
	mu          sync.RWMutex
	all         map[string]*Enemy
	zoneEnemies map[zone.ID][]*Enemy
}

// LoadFromFS reads and parses enemy definitions from an embedded filesystem path.
func LoadFromFS(fs embed.FS, path string) (*Cache, error) {
	file, err := fs.Open(path)
	if err != nil {
		return nil, fmt.Errorf("unable to read embedded enemy file %s: %w", path, err)
	}
	defer func() { _ = file.Close() }()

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
	return maps.Clone(c.all)
}

// GetByZone returns a slice of enemy templates residing within a specific world zone.
func (c *Cache) GetByZone(zID zone.ID) []*Enemy {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.zoneEnemies[zID]
}
