package repositories

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/uptrace/bun"

	"discord-bot/internal/database/models"
)

// GuildRepository manages guild-level configuration in PostgreSQL.
type GuildRepository struct {
	db *bun.DB
}

// NewGuildRepository creates a GuildRepository.
func NewGuildRepository(db *bun.DB) *GuildRepository {
	return &GuildRepository{db: db}
}

// EnsureGuild inserts a guild record if it does not already exist, updating its name.
func (r *GuildRepository) EnsureGuild(ctx context.Context, guildID, name string) error {
	if r.db == nil {
		return ErrDatabaseUnavailable
	}

	g := &models.Guild{
		ID:        guildID,
		Name:      name,
		UpdatedAt: time.Now().UTC(),
	}

	_, err := r.db.NewInsert().
		Model(g).
		On("CONFLICT (id) DO UPDATE").
		Set("name = EXCLUDED.name, updated_at = EXCLUDED.updated_at").
		Exec(ctx)
	return err
}

// GetGuild retrieves a guild by its Snowflake ID. Returns (nil, nil) if not found.
func (r *GuildRepository) GetGuild(ctx context.Context, guildID string) (*models.Guild, error) {
	if r.db == nil {
		return nil, ErrDatabaseUnavailable
	}

	g := new(models.Guild)
	err := r.db.NewSelect().Model(g).Where("id = ?", guildID).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return g, nil
}

// SetModLogChannel updates the moderation log channel for a guild.
func (r *GuildRepository) SetModLogChannel(ctx context.Context, guildID, guildName, channelID string) error {
	if r.db == nil {
		return ErrDatabaseUnavailable
	}

	g := &models.Guild{
		ID:              guildID,
		Name:            guildName,
		ModLogChannelID: channelID,
		UpdatedAt:       time.Now().UTC(),
	}

	_, err := r.db.NewInsert().
		Model(g).
		On("CONFLICT (id) DO UPDATE").
		Set("name = EXCLUDED.name, mod_log_channel_id = EXCLUDED.mod_log_channel_id, updated_at = EXCLUDED.updated_at").
		Exec(ctx)
	return err
}
