package leveling

import (
	"context"
	"math/rand"
	"strings"
	"sync"
	"time"

	"discord-bot/internal/database/models"
)

const (
	messageXPCooldown = 60 * time.Second
	minMessageLength  = 5
)

// XPResult summarizes the outcome of a message XP evaluation.
type XPResult struct {
	Awarded   bool
	Amount    int64
	MemberXP  *models.MemberXP
	LeveledUp bool
}

// Service handles message XP validation, cooldowns, and rank queries.
type Service struct {
	repo      *Repository
	mu        sync.Mutex
	cooldowns map[string]time.Time
	nowFunc   func() time.Time
}

// NewService creates a leveling Service.
func NewService(repo *Repository) *Service {
	return &Service{
		repo:      repo,
		cooldowns: make(map[string]time.Time),
		nowFunc:   time.Now,
	}
}

// IsValidMessage checks whether a message qualifies for XP (non-empty, >= 5 chars).
func IsValidMessage(content string) bool {
	return len(strings.TrimSpace(content)) >= minMessageLength
}

// AwardMessageXP validates cooldown & content, then grants 15-25 XP atomically.
func (s *Service) AwardMessageXP(ctx context.Context, guildID, guildName, userID, content string) (XPResult, error) {
	if !IsValidMessage(content) || s.repo == nil {
		return XPResult{}, nil
	}

	now := s.nowFunc()
	key := guildID + ":" + userID

	s.mu.Lock()
	if nextAllowed, ok := s.cooldowns[key]; ok && now.Before(nextAllowed) {
		s.mu.Unlock()
		return XPResult{}, nil
	}
	if len(s.cooldowns) >= 2048 {
		for k, exp := range s.cooldowns {
			if !now.Before(exp) {
				delete(s.cooldowns, k)
			}
		}
	}
	s.cooldowns[key] = now.Add(messageXPCooldown)
	s.mu.Unlock()

	amount := int64(15 + rand.Intn(11)) // 15..25 XP
	updated, leveledUp, err := s.repo.AwardXP(ctx, guildID, guildName, userID, "MESSAGE", amount, true, "")
	if err != nil {
		return XPResult{}, err
	}

	return XPResult{
		Awarded:   true,
		Amount:    amount,
		MemberXP:  updated,
		LeveledUp: leveledUp,
	}, nil
}
