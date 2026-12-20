package pet

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/uptrace/bun"

	"discord-bot/internal/database/models"
	"discord-bot/internal/database/repositories"
	"discord-bot/internal/modules/social/economy"
)

const (
	FeedCostAC      = int64(20)
	FeedCooldown    = 5 * time.Minute
	PlayCooldown    = 5 * time.Minute
	SleepCooldown   = 10 * time.Minute
	ScavengeCool    = 30 * time.Minute
	ScavengeMinAC   = 15
	ScavengeMaxAC   = 45
	DefaultPetName  = "Rocky"
)

var (
	ErrNoPet        = errors.New("belum memiliki Rakun")
	ErrAlreadyPet   = errors.New("sudah memiliki Rakun")
	ErrNotEnoughEgy = errors.New("energi Rakun tidak cukup")
)

// CooldownError indicates an action is still cooling down.
type CooldownError struct {
	Remaining time.Duration
}

func (e CooldownError) Error() string {
	return fmt.Sprintf("tunggu %s lagi", e.Remaining.Round(time.Second))
}

// Service implements Rakun virtual pet actions.
type Service struct {
	repo    *Repository
	econ    *economy.Repository
	nowFunc func() time.Time
}

// NewService creates a pet Service backed by PostgreSQL and economy.Repository.
func NewService(db *bun.DB, guilds *repositories.GuildRepository) *Service {
	return &Service{
		repo:    NewRepository(db, guilds),
		econ:    economy.NewRepository(db, guilds),
		nowFunc: func() time.Time { return time.Now().UTC() },
	}
}

// Adopt creates a new Baby Rakun for the member.
func (s *Service) Adopt(ctx context.Context, guildID, guildName, userID, name string) (*models.UserPet, error) {
	existing, err := s.repo.Get(ctx, guildID, userID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrAlreadyPet
	}

	name = sanitizeName(name)
	pet := &models.UserPet{
		GuildID:   guildID,
		UserID:    userID,
		Species:   "raccoon",
		Name:      name,
		Level:     1,
		XP:        0,
		Hunger:    80,
		Happiness: 80,
		Energy:    80,
	}
	if err := s.repo.Create(ctx, guildName, pet); err != nil {
		return nil, err
	}
	return pet, nil
}

// Status returns the member's pet with lazy decay applied.
func (s *Service) Status(ctx context.Context, guildID, userID string) (*models.UserPet, error) {
	pet, err := s.repo.Get(ctx, guildID, userID)
	if err != nil {
		return nil, err
	}
	if pet == nil {
		return nil, ErrNoPet
	}
	ApplyDecay(pet, s.nowFunc())
	return pet, nil
}

// Feed feeds the Rakun (-20 AC, +30 hunger, +10 happiness, +15 pet XP).
func (s *Service) Feed(ctx context.Context, guildID, guildName, userID string) (*models.UserPet, bool, error) {
	pet, err := s.Status(ctx, guildID, userID)
	if err != nil {
		return nil, false, err
	}
	now := s.nowFunc()
	if rem := checkCooldown(pet.LastFedAt, FeedCooldown, now); rem > 0 {
		return nil, false, CooldownError{Remaining: rem}
	}

	// Deduct 20 AC safely via Debit (never inserts a negative balance row).
	refKey := fmt.Sprintf("pet-feed:%d", now.UnixNano())
	if _, err := s.econ.Debit(ctx, guildID, guildName, userID, FeedCostAC, "PET_FEED", refKey, "Memberi makan "+pet.Name); err != nil {
		return nil, false, err
	}

	pet.Hunger = clampStat(pet.Hunger + 30)
	pet.Happiness = clampStat(pet.Happiness + 10)
	pet.LastFedAt = &now
	leveledUp := AddPetXP(pet, 15)

	if err := s.repo.Save(ctx, pet); err != nil {
		return nil, false, err
	}
	return pet, leveledUp, nil
}

// Play plays with the Rakun (-20 energy, +25 happiness, +20 pet XP).
func (s *Service) Play(ctx context.Context, guildID, userID string) (*models.UserPet, bool, error) {
	pet, err := s.Status(ctx, guildID, userID)
	if err != nil {
		return nil, false, err
	}
	now := s.nowFunc()
	if rem := checkCooldown(pet.LastPlayedAt, PlayCooldown, now); rem > 0 {
		return nil, false, CooldownError{Remaining: rem}
	}
	if pet.Energy < 20 {
		return nil, false, ErrNotEnoughEgy
	}

	pet.Energy = clampStat(pet.Energy - 20)
	pet.Happiness = clampStat(pet.Happiness + 25)
	pet.LastPlayedAt = &now
	leveledUp := AddPetXP(pet, 20)

	if err := s.repo.Save(ctx, pet); err != nil {
		return nil, false, err
	}
	return pet, leveledUp, nil
}

// Sleep rests the Rakun (+50 energy, +5 happiness).
func (s *Service) Sleep(ctx context.Context, guildID, userID string) (*models.UserPet, error) {
	pet, err := s.Status(ctx, guildID, userID)
	if err != nil {
		return nil, err
	}
	now := s.nowFunc()
	if rem := checkCooldown(pet.LastSleptAt, SleepCooldown, now); rem > 0 {
		return nil, CooldownError{Remaining: rem}
	}

	pet.Energy = clampStat(pet.Energy + 50)
	pet.Happiness = clampStat(pet.Happiness + 5)
	pet.LastSleptAt = &now

	if err := s.repo.Save(ctx, pet); err != nil {
		return nil, err
	}
	return pet, nil
}

// Scavenge sends the Rakun scavenging for shiny items/coins (+15..45 AC, +10 pet XP, -25 energy).
func (s *Service) Scavenge(ctx context.Context, guildID, guildName, userID string) (*models.UserPet, int64, bool, error) {
	pet, err := s.Status(ctx, guildID, userID)
	if err != nil {
		return nil, 0, false, err
	}
	now := s.nowFunc()
	if rem := checkCooldown(pet.LastScavenged, ScavengeCool, now); rem > 0 {
		return nil, 0, false, CooldownError{Remaining: rem}
	}
	if pet.Energy < 25 {
		return nil, 0, false, ErrNotEnoughEgy
	}

	reward := int64(ScavengeMinAC + rand.Intn(ScavengeMaxAC-ScavengeMinAC+1))
	refKey := fmt.Sprintf("pet-scavenge:%d", now.UnixNano())
	if _, err := s.econ.Credit(ctx, guildID, guildName, userID, reward, "PET_SCAVENGE", refKey, pet.Name+" scavenge reward"); err != nil {
		return nil, 0, false, err
	}

	pet.Energy = clampStat(pet.Energy - 25)
	pet.LastScavenged = &now
	leveledUp := AddPetXP(pet, 10)

	if err := s.repo.Save(ctx, pet); err != nil {
		return nil, 0, false, err
	}
	return pet, reward, leveledUp, nil
}

// Rename changes the Rakun's name.
func (s *Service) Rename(ctx context.Context, guildID, userID, newName string) (*models.UserPet, error) {
	pet, err := s.Status(ctx, guildID, userID)
	if err != nil {
		return nil, err
	}
	pet.Name = sanitizeName(newName)
	if err := s.repo.Save(ctx, pet); err != nil {
		return nil, err
	}
	return pet, nil
}

// Leaderboard returns top Rakun pets in a guild.
func (s *Service) Leaderboard(ctx context.Context, guildID string, limit int) ([]models.UserPet, error) {
	return s.repo.Leaderboard(ctx, guildID, limit)
}

func checkCooldown(last *time.Time, cd time.Duration, now time.Time) time.Duration {
	if last == nil {
		return 0
	}
	next := last.Add(cd)
	if now.Before(next) {
		return next.Sub(now)
	}
	return 0
}

func sanitizeName(raw string) string {
	n := strings.TrimSpace(raw)
	if n == "" {
		return DefaultPetName
	}
	runes := []rune(n)
	if len(runes) > 24 {
		n = string(runes[:24])
	}
	return n
}
