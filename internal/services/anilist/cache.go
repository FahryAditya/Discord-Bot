package anilist

import (
	"sync"
	"time"
)

type cacheItem struct {
	value     any
	expiresAt time.Time
}

// ttlCache provides a bounded in-memory TTL cache to reduce AniList API calls.
type ttlCache struct {
	mu      sync.RWMutex
	items   map[string]cacheItem
	maxSize int
	nowFunc func() time.Time
}

func newTTLCache(maxSize int) *ttlCache {
	if maxSize <= 0 {
		maxSize = 256
	}
	return &ttlCache{
		items:   make(map[string]cacheItem),
		maxSize: maxSize,
		nowFunc: time.Now,
	}
}

func (c *ttlCache) Get(key string) (any, bool) {
	now := c.nowFunc()
	c.mu.RLock()
	item, ok := c.items[key]
	c.mu.RUnlock()
	if !ok || !now.Before(item.expiresAt) {
		return nil, false
	}
	return item.value, true
}

func (c *ttlCache) Set(key string, val any, ttl time.Duration) {
	if ttl <= 0 {
		return
	}
	now := c.nowFunc()
	c.mu.Lock()
	defer c.mu.Unlock()

	if len(c.items) >= c.maxSize {
		for k, it := range c.items {
			if !now.Before(it.expiresAt) {
				delete(c.items, k)
			}
		}
		// If still full, clear oldest-arbitrary entry to keep memory bounded.
		if len(c.items) >= c.maxSize {
			for k := range c.items {
				delete(c.items, k)
				break
			}
		}
	}

	c.items[key] = cacheItem{
		value:     val,
		expiresAt: now.Add(ttl),
	}
}
