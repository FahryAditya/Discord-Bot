package profile

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/uptrace/bun"

	"discord-bot/internal/database/models"
	"discord-bot/internal/database/repositories"
)

// Repository manages per-server social profiles.
type Repository struct {
	db     *bun.DB
	guilds *repositories.GuildRepository
}

// NewRepository creates a profile Repository.
func NewRepository(db *bun.DB, guilds *repositories.GuildRepository) *Repository {
	return &Repository{db: db, guilds: guilds}
}

// Get fetches a member's profile in a guild. Returns (nil, nil) if not created yet.
func (r *Repository) Get(ctx context.Context, guildID, userID string) (*models.SocialProfile, error) {
	if r.db == nil {
		return nil, repositories.ErrDatabaseUnavailable
	}

	p := new(models.SocialProfile)
	err := r.db.NewSelect().Model(p).Where("guild_id = ? AND user_id = ?", guildID, userID).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return p, err
}

// Upsert creates or updates a member's social profile in a guild.
func (r *Repository) Upsert(ctx context.Context, guildName string, p *models.SocialProfile) error {
	if r.db == nil {
		return repositories.ErrDatabaseUnavailable
	}
	if err := r.guilds.EnsureGuild(ctx, p.GuildID, guildName); err != nil {
		return err
	}

	p.UpdatedAt = time.Now().UTC()
	_, err := r.db.NewInsert().
		Model(p).
		On("CONFLICT (guild_id, user_id) DO UPDATE").
		Set("bio = EXCLUDED.bio").
		Set("favorite_anime = EXCLUDED.favorite_anime").
		Set("favorite_character = EXCLUDED.favorite_character").
		Set("equipped_title = EXCLUDED.equipped_title").
		Set("birthday = EXCLUDED.birthday").
		Set("updated_at = EXCLUDED.updated_at").
		Exec(ctx)
	return err
}
