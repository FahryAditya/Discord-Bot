package moderation

import (
	"regexp"
	"strings"
	"sync"
	"time"
)

var urlRegex = regexp.MustCompile(`https?://[^\s<>]+`)

// suspiciousDomains lists common phishing / typosquatting patterns targeting Discord & gaming communities.
var suspiciousDomains = []string{
	"discrod",
	"dlscord",
	"disc0rd",
	"discord-nitro",
	"discordgift",
	"discord-gift",
	"free-nitro",
	"steamcommunuty",
	"stearnpowered",
	"steampowered-gift",
	"nitro-airdrop",
}

// SecurityGuard provides in-memory sliding-window anti-spam, anti-raid, and anti-phishing checks.
type SecurityGuard struct {
	mu           sync.Mutex
	msgWindows   map[string][]time.Time
	joinWindows  map[string][]time.Time
	raidAlerted  map[string]time.Time
	nowFunc      func() time.Time
	spamLimit    int
	spamWindow   time.Duration
	raidLimit    int
	raidWindow   time.Duration
}

// NewSecurityGuard creates a SecurityGuard with default thresholds.
func NewSecurityGuard() *SecurityGuard {
	return &SecurityGuard{
		msgWindows:  make(map[string][]time.Time),
		joinWindows: make(map[string][]time.Time),
		raidAlerted: make(map[string]time.Time),
		nowFunc:     time.Now,
		spamLimit:   5,
		spamWindow:  5 * time.Second,
		raidLimit:   8,
		raidWindow:  10 * time.Second,
	}
}

// CheckSpam returns true if the user exceeded the message rate threshold in the sliding window.
func (g *SecurityGuard) CheckSpam(guildID, userID string) bool {
	if guildID == "" || userID == "" {
		return false
	}

	now := g.nowFunc()
	cutoff := now.Add(-g.spamWindow)
	key := guildID + ":" + userID

	g.mu.Lock()
	defer g.mu.Unlock()

	timestamps := pruneTimestamps(g.msgWindows[key], cutoff)
	timestamps = append(timestamps, now)
	g.msgWindows[key] = timestamps

	return len(timestamps) > g.spamLimit
}

// CheckRaid returns true when join velocity in a guild crosses the raid threshold (at most once per minute per guild).
func (g *SecurityGuard) CheckRaid(guildID string) bool {
	if guildID == "" {
		return false
	}

	now := g.nowFunc()
	cutoff := now.Add(-g.raidWindow)

	g.mu.Lock()
	defer g.mu.Unlock()

	timestamps := pruneTimestamps(g.joinWindows[guildID], cutoff)
	timestamps = append(timestamps, now)
	g.joinWindows[guildID] = timestamps

	if len(timestamps) < g.raidLimit {
		return false
	}

	if lastAlert, ok := g.raidAlerted[guildID]; ok && now.Sub(lastAlert) < time.Minute {
		return false
	}

	g.raidAlerted[guildID] = now
	return true
}

// CheckPhishing inspects message content for known phishing/typosquatting URLs.
func (g *SecurityGuard) CheckPhishing(content string) (bool, string) {
	lower := strings.ToLower(content)
	urls := urlRegex.FindAllString(lower, -1)
	if len(urls) == 0 {
		return false, ""
	}

	for _, u := range urls {
		for _, bad := range suspiciousDomains {
			if strings.Contains(u, bad) {
				return true, bad
			}
		}
	}
	return false, ""
}

func pruneTimestamps(list []time.Time, cutoff time.Time) []time.Time {
	idx := 0
	for idx < len(list) && list[idx].Before(cutoff) {
		idx++
	}
	if idx == 0 {
		return list
	}
	return append([]time.Time(nil), list[idx:]...)
}
