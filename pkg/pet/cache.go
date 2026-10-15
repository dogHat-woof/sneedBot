// cache.go provides a thread-safe registry and indexing cache for pet companion templates.
package pet

import (
	"embed"
	"encoding/json"
	"fmt"
	"slices"
	"sync"
)

// Cache holds in-memory maps and ordered lists of pet companion templates.
type Cache struct {
	mu   sync.RWMutex
	all  []*Pet
	byID map[string]*Pet
}

// LoadFromFS reads and parses pet companion definitions from an embedded filesystem path.
func LoadFromFS(fs embed.FS, path string) (*Cache, error) {
	file, err := fs.Open(path)
	if err != nil {
		return nil, fmt.Errorf("unable to read embedded pet file %s: %w", path, err)
	}
	defer func() { _ = file.Close() }()

	var rawPets []*Pet
	if err := json.NewDecoder(file).Decode(&rawPets); err != nil {
		return nil, fmt.Errorf("failed parsing pet json: %w", err)
	}

	cache := &Cache{
		all:  rawPets,
		byID: make(map[string]*Pet, len(rawPets)),
	}

	for _, p := range rawPets {
		cache.byID[p.ID] = p
	}

	return cache, nil
}

// NewCache creates an in-memory Cache directly from a slice of Pet templates.
func NewCache(pets []*Pet) *Cache {
	c := &Cache{
		all:  pets,
		byID: make(map[string]*Pet, len(pets)),
	}
	for _, p := range pets {
		c.byID[p.ID] = p
	}
	return c
}

// Get safely retrieves a single pet template by unique ID.
func (c *Cache) Get(id string) (*Pet, bool) {
	if c == nil {
		return nil, false
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	p, ok := c.byID[id]
	return p, ok
}

// All safely returns a copy of all loaded pet templates in defined order.
func (c *Cache) All() []*Pet {
	if c == nil {
		return nil
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	return slices.Clone(c.all)
}
