package achievement

import (
	"context"
	"fmt"

	"discord-bot/internal/database/models"
	"discord-bot/internal/modules/social/collection"
	"discord-bot/internal/modules/social/economy"
)

// UnlockSummary describes newly unlocked achievements and characters.
type UnlockSummary struct {
	Achievements []models.Achievement
	Characters   []models.CharacterCatalog
}

// Evaluator checks member progress against active achievements and grants rewards.
type Evaluator struct {
	repo       *Repository
	economy    *economy.Repository
	collection *collection.Repository
}

// NewEvaluator creates an achievement Evaluator.
func NewEvaluator(repo *Repository, econ *economy.Repository, col *collection.Repository) *Evaluator {
	return &Evaluator{
		repo:       repo,
		economy:    econ,
		collection: col,
	}
}

// Evaluate checks all active achievements for a member and unlocks any newly satisfied ones.
func (e *Evaluator) Evaluate(ctx context.Context, guildID, guildName, userID string, xp *models.MemberXP) (UnlockSummary, error) {
	var summary UnlockSummary
	if e.repo == nil || xp == nil {
		return summary, nil
	}

	defs, err := e.repo.ListActive(ctx)
	if err != nil {
		return summary, err
	}

	existing, err := e.repo.ListUserUnlocks(ctx, guildID, userID)
	if err != nil {
		return summary, err
	}
	unlockedSet := make(map[int64]bool, len(existing))
	for _, u := range existing {
		unlockedSet[u.AchievementID] = true
	}

	for _, def := range defs {
		if unlockedSet[def.ID] {
			continue
		}
		if !meetsCondition(def, xp) {
			continue
		}

		newlyUnlocked, err := e.repo.Unlock(ctx, guildID, guildName, userID, def.ID)
		if err != nil || !newlyUnlocked {
			continue
		}

		summary.Achievements = append(summary.Achievements, def)

		if def.RewardCoins > 0 && e.economy != nil {
			refKey := fmt.Sprintf("achievement:%s", def.Code)
			_, _ = e.economy.Credit(ctx, guildID, guildName, userID, def.RewardCoins, "ACHIEVEMENT", refKey, "Achievement: "+def.Name)
		}

		if e.collection != nil {
			chars, err := e.collection.UnlockByAchievement(ctx, guildID, guildName, userID, def.ID)
			if err == nil && len(chars) > 0 {
				summary.Characters = append(summary.Characters, chars...)
			}
		}
	}

	return summary, nil
}

func meetsCondition(def models.Achievement, xp *models.MemberXP) bool {
	switch def.ConditionType {
	case "valid_messages":
		return xp.ValidMessages >= def.ConditionValue
	case "level":
		return int64(xp.Level) >= def.ConditionValue
	case "total_xp":
		return xp.TotalXP >= def.ConditionValue
	default:
		return false
	}
}
