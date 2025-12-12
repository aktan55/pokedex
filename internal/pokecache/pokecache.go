package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	mu      sync.Mutex
	entries map[string]cacheEntry
}
type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) Cache {
	ticker := time.NewTicker(interval)

	entries := make(map[string]cacheEntry)
	cache := Cache{entries: entries}
	go func() {
		for range ticker.C {
			cache.reapLoop(interval)
		}
	}()
	return cache
}

func (c Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[key] = cacheEntry{createdAt: time.Now(), val: val}
}

func (c Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cache, ok := c.entries[key]
	if !ok {
		return nil, false
	}
	return cache.val, true
}

func (c Cache) reapLoop(interval time.Duration) {
	c.mu.Lock()
	for key, entry := range c.entries {
		diff := time.Since(entry.createdAt)
		if time.Duration(diff.Nanoseconds()) > interval {
			delete(c.entries, key)
		}
	}
	c.mu.Unlock()
}
