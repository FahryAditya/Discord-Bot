package repositories

import (
	"context"
	"encoding/json"

	"github.com/uptrace/bun"

	"discord-bot/internal/database/models"
)

// ModerationRepository persists warnings and moderation audit logs.
type ModerationRepository struct {
	db     *bun.DB
	guilds *GuildRepository
}

// NewModerationRepository creates a ModerationRepository.
func NewModerationRepository(db *bun.DB, guilds *GuildRepository) *ModerationRepository {
	return &ModerationRepository{db: db, guilds: guilds}
}

// AddWarning records a warning for a user.
func (r *ModerationRepository) AddWarning(ctx context.Context, guildName string, w *models.Warning) error {
	if r.db == nil {
		return ErrDatabaseUnavailable
	}

	if err := r.guilds.EnsureGuild(ctx, w.GuildID, guildName); err != nil {
		return err
	}

	_, err := r.db.NewInsert().Model(w).Exec(ctx)
	return err
}

// ListWarnings returns recent warnings for a user in a guild.
func (r *ModerationRepository) ListWarnings(ctx context.Context, guildID, userID string, limit int) ([]models.Warning, error) {
	if r.db == nil {
		return nil, ErrDatabaseUnavailable
	}

	if limit <= 0 {
		limit = 20
	}

	var warnings []models.Warning
	err := r.db.NewSelect().
		Model(&warnings).
		Where("guild_id = ? AND user_id = ?", guildID, userID).
		Order("created_at DESC").
		Limit(int64(limit)).
		Scan(ctx)
	return warnings, err
}

// ClearWarnings deletes all warnings for a user in a guild and returns the deleted count.
func (r *ModerationRepository) ClearWarnings(ctx context.Context, guildID, userID string) (int64, error) {
	if r.db == nil {
		return 0, ErrDatabaseUnavailable
	}

	res, err := r.db.NewDelete().
		Model((*models.Warning)(nil)).
		Where("guild_id = ? AND user_id = ?", guildID, userID).
		Exec(ctx)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// AddModLog records a moderation or security event.
func (r *ModerationRepository) AddModLog(ctx context.Context, guildName string, entry *models.ModerationLog) error {
	if r.db == nil {
		return ErrDatabaseUnavailable
	}

	if err := r.guilds.EnsureGuild(ctx, entry.GuildID, guildName); err != nil {
		return err
	}

	if len(entry.Metadata) == 0 {
		entry.Metadata = json.RawMessage(`{}`)
	}

	_, err := r.db.NewInsert().Model(entry).Exec(ctx)
	return err
}

// ListModLogs returns recent moderation logs for a guild.
func (r *ModerationRepository) ListModLogs(ctx context.Context, guildID string, limit int) ([]models.ModerationLog, error) {
	if r.db == nil {
		return nil, ErrDatabaseUnavailable
	}

	if limit <= 0 {
		limit = 10
	}

	var logs []models.ModerationLog
	err := r.db.NewSelect().
		Model(&logs).
		Where("guild_id = ?", guildID).
		Order("created_at DESC").
		Limit(int64(limit)).
		Scan(ctx)
	return logs, err
}
