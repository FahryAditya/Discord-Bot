package achievement

import (
	"context"

	"github.com/uptrace/bun"

	"discord-bot/internal/database/models"
	"discord-bot/internal/database/repositories"
)

// Repository manages achievement definitions and user unlocks.
type Repository struct {
	db     *bun.DB
	guilds *repositories.GuildRepository
}

// NewRepository creates an achievement Repository.
func NewRepository(db *bun.DB, guilds *repositories.GuildRepository) *Repository {
	return &Repository{db: db, guilds: guilds}
}

// ListActive returns all active achievement definitions.
func (r *Repository) ListActive(ctx context.Context) ([]models.Achievement, error) {
	if r.db == nil {
		return nil, repositories.ErrDatabaseUnavailable
	}

	var list []models.Achievement
	err := r.db.NewSelect().Model(&list).Where("is_active = TRUE").Order("id ASC").Scan(ctx)
	return list, err
}

// ListUserUnlocks returns achievement IDs unlocked by a member in a guild.
func (r *Repository) ListUserUnlocks(ctx context.Context, guildID, userID string) ([]models.UserAchievement, error) {
	if r.db == nil {
		return nil, repositories.ErrDatabaseUnavailable
	}

	var unlocks []models.UserAchievement
	err := r.db.NewSelect().
		Model(&unlocks).
		Where("guild_id = ? AND user_id = ?", guildID, userID).
		Order("unlocked_at ASC").
		Scan(ctx)
	return unlocks, err
}

// Unlock records an achievement unlock idempotently. Returns true if newly unlocked.
func (r *Repository) Unlock(ctx context.Context, guildID, guildName, userID string, achievementID int64) (bool, error) {
	if r.db == nil {
		return false, repositories.ErrDatabaseUnavailable
	}
	if err := r.guilds.EnsureGuild(ctx, guildID, guildName); err != nil {
		return false, err
	}

	res, err := r.db.NewInsert().
		Model(&models.UserAchievement{
			GuildID:       guildID,
			UserID:        userID,
			AchievementID: achievementID,
		}).
		On("CONFLICT (guild_id, user_id, achievement_id) DO NOTHING").
		Exec(ctx)
	if err != nil {
		return false, err
	}
	rows, _ := res.RowsAffected()
	return rows > 0, nil
}
