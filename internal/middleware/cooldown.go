package middleware

import (
	"fmt"
	"sync"
	"time"
)

// CooldownTracker enforces per-user, per-command rate limits in memory.
type CooldownTracker struct {
	mu      sync.Mutex
	entries map[string]time.Time
	nowFunc func() time.Time
}

// NewCooldownTracker creates a new CooldownTracker.
func NewCooldownTracker() *CooldownTracker {
	return &CooldownTracker{
		entries: make(map[string]time.Time),
		nowFunc: time.Now,
	}
}

// Allow checks if a user can invoke a command and records the cooldown window.
// Returns (true, 0) if allowed, or (false, remainingDuration) if still cooling down.
func (c *CooldownTracker) Allow(userID, commandName string, cooldown time.Duration) (bool, time.Duration) {
	if cooldown <= 0 || userID == "" || commandName == "" {
		return true, 0
	}

	now := c.nowFunc()
	key := fmt.Sprintf("%s:%s", userID, commandName)

	c.mu.Lock()
	defer c.mu.Unlock()

	if expiresAt, ok := c.entries[key]; ok {
		if now.Before(expiresAt) {
			return false, expiresAt.Sub(now)
		}
		delete(c.entries, key)
	}

	// Opportunistically prune expired entries if map grows to keep RAM bounded.
	if len(c.entries) >= 1024 {
		for k, exp := range c.entries {
			if !now.Before(exp) {
				delete(c.entries, k)
			}
		}
	}

	c.entries[key] = now.Add(cooldown)
	return true, 0
}
