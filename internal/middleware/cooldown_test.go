package middleware

import (
	"testing"
	"time"
)

func TestCooldownTracker_Allow(t *testing.T) {
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	tracker := NewCooldownTracker()
	tracker.nowFunc = func() time.Time { return now }

	allowed, rem := tracker.Allow("user1", "ping", 5*time.Second)
	if !allowed || rem != 0 {
		t.Fatalf("expected first call allowed, got allowed=%v rem=%v", allowed, rem)
	}

	// Same user, same command within cooldown should be blocked.
	now = now.Add(2 * time.Second)
	allowed, rem = tracker.Allow("user1", "ping", 5*time.Second)
	if allowed || rem != 3*time.Second {
		t.Fatalf("expected blocked with 3s remaining, got allowed=%v rem=%v", allowed, rem)
	}

	// Different user should be allowed.
	allowed, rem = tracker.Allow("user2", "ping", 5*time.Second)
	if !allowed || rem != 0 {
		t.Fatalf("expected user2 allowed, got allowed=%v rem=%v", allowed, rem)
	}

	// After cooldown expires, user1 should be allowed again.
	now = now.Add(3 * time.Second)
	allowed, rem = tracker.Allow("user1", "ping", 5*time.Second)
	if !allowed || rem != 0 {
		t.Fatalf("expected user1 allowed after expiry, got allowed=%v rem=%v", allowed, rem)
	}
}
