package moderation

import (
	"testing"
	"time"
)

func TestSecurityGuard_CheckSpam(t *testing.T) {
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	guard := NewSecurityGuard()
	guard.nowFunc = func() time.Time { return now }

	for i := 0; i < 5; i++ {
		if guard.CheckSpam("g1", "u1") {
			t.Fatalf("message %d should not trigger spam", i+1)
		}
	}

	// 6th message within 5s should trigger spam.
	if !guard.CheckSpam("g1", "u1") {
		t.Fatalf("expected 6th message within window to trigger spam")
	}

	// After window expires, should reset.
	now = now.Add(6 * time.Second)
	if guard.CheckSpam("g1", "u1") {
		t.Fatalf("expected spam window to reset after 6s")
	}
}

func TestSecurityGuard_CheckRaid(t *testing.T) {
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	guard := NewSecurityGuard()
	guard.nowFunc = func() time.Time { return now }

	for i := 0; i < 7; i++ {
		if guard.CheckRaid("g1") {
			t.Fatalf("join %d should not trigger raid alert", i+1)
		}
	}

	if !guard.CheckRaid("g1") {
		t.Fatalf("expected 8th join within 10s to trigger raid alert")
	}

	// Subsequent join immediately after should be suppressed by 1-minute alert cooldown.
	if guard.CheckRaid("g1") {
		t.Fatalf("expected raid alert cooldown to suppress duplicate alert")
	}
}

func TestSecurityGuard_CheckPhishing(t *testing.T) {
	guard := NewSecurityGuard()

	if bad, _ := guard.CheckPhishing("Halo semua, ayo nonton anime bareng di https://anilist.co"); bad {
		t.Fatalf("legitimate URL should not be flagged")
	}

	bad, match := guard.CheckPhishing("Claim free nitro now! https://discord-nitro.example.com/gift")
	if !bad || match == "" {
		t.Fatalf("expected phishing URL to be flagged")
	}
}
