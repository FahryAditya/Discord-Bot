package reputation

import (
	"context"
	"time"

	"github.com/uptrace/bun"

	"discord-bot/internal/database/models"
	"discord-bot/internal/database/repositories"
)

// LeaderboardRow represents a member's total reputation in a guild.
type LeaderboardRow struct {
	UserID string `bun:"receiver_id"`
	Total  int64  `bun:"total"`
}

// Repository manages daily reputation events.
type Repository struct {
	db     *bun.DB
	guilds *repositories.GuildRepository
}

// NewRepository creates a reputation Repository.
func NewRepository(db *bun.DB, guilds *repositories.GuildRepository) *Repository {
	return &Repository{db: db, guilds: guilds}
}

// Give records a daily reputation point. Enforces one-per-day via PostgreSQL unique constraint.
func (r *Repository) Give(ctx context.Context, guildID, guildName, giverID, receiverID string, awardedOn time.Time) error {
	if r.db == nil {
		return repositories.ErrDatabaseUnavailable
	}
	if err := r.guilds.EnsureGuild(ctx, guildID, guildName); err != nil {
		return err
	}

	_, err := r.db.NewInsert().Model(&models.ReputationEvent{
		GuildID:    guildID,
		GiverID:    giverID,
		ReceiverID: receiverID,
		AwardedOn:  awardedOn,
	}).Exec(ctx)
	return err
}

// GetTotal counts total reputation points received by a member in a guild.
func (r *Repository) GetTotal(ctx context.Context, guildID, userID string) (int64, error) {
	if r.db == nil {
		return 0, repositories.ErrDatabaseUnavailable
	}

	count, err := r.db.NewSelect().
		Model((*models.ReputationEvent)(nil)).
		Where("guild_id = ? AND receiver_id = ?", guildID, userID).
		Count(ctx)
	return int64(count), err
}

// Leaderboard returns top members by total reputation in a guild.
func (r *Repository) Leaderboard(ctx context.Context, guildID string, limit int) ([]LeaderboardRow, error) {
	if r.db == nil {
		return nil, repositories.ErrDatabaseUnavailable
	}
	if limit <= 0 || limit > 25 {
		limit = 10
	}

	var rows []LeaderboardRow
	err := r.db.NewSelect().
		TableExpr("reputation_events").
		Column("receiver_id").
		ColumnExpr("COUNT(*) AS total").
		Where("guild_id = ?", guildID).
		Group("receiver_id").
		OrderExpr("total DESC").
		Limit(int64(limit)).
		Scan(ctx, &rows)
	return rows, err
}
