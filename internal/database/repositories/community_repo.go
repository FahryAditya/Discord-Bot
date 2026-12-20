package repositories

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/uptrace/bun"

	"discord-bot/internal/database/models"
)

// CommunityRepository manages welcome, autorole, and reaction role records.
type CommunityRepository struct {
	db     *bun.DB
	guilds *GuildRepository
}

// NewCommunityRepository creates a CommunityRepository.
func NewCommunityRepository(db *bun.DB, guilds *GuildRepository) *CommunityRepository {
	return &CommunityRepository{db: db, guilds: guilds}
}

// GetWelcomeSettings fetches welcome/autorole settings for a guild. Returns (nil, nil) if unset.
func (r *CommunityRepository) GetWelcomeSettings(ctx context.Context, guildID string) (*models.WelcomeSetting, error) {
	if r.db == nil {
		return nil, ErrDatabaseUnavailable
	}

	ws := new(models.WelcomeSetting)
	err := r.db.NewSelect().Model(ws).Where("guild_id = ?", guildID).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return ws, nil
}

// UpsertWelcomeSettings creates or updates welcome/autorole settings for a guild.
func (r *CommunityRepository) UpsertWelcomeSettings(ctx context.Context, guildName string, ws *models.WelcomeSetting) error {
	if r.db == nil {
		return ErrDatabaseUnavailable
	}

	if err := r.guilds.EnsureGuild(ctx, ws.GuildID, guildName); err != nil {
		return err
	}

	ws.UpdatedAt = time.Now().UTC()
	_, err := r.db.NewInsert().
		Model(ws).
		On("CONFLICT (guild_id) DO UPDATE").
		Set("enabled = EXCLUDED.enabled").
		Set("channel_id = EXCLUDED.channel_id").
		Set("message = EXCLUDED.message").
		Set("goodbye_enabled = EXCLUDED.goodbye_enabled").
		Set("goodbye_channel_id = EXCLUDED.goodbye_channel_id").
		Set("goodbye_message = EXCLUDED.goodbye_message").
		Set("autorole_id = EXCLUDED.autorole_id").
		Set("updated_at = EXCLUDED.updated_at").
		Exec(ctx)
	return err
}

// UpsertReactionRole saves a button-based reaction role mapping.
func (r *CommunityRepository) UpsertReactionRole(ctx context.Context, guildName string, rr *models.ReactionRole) error {
	if r.db == nil {
		return ErrDatabaseUnavailable
	}

	if err := r.guilds.EnsureGuild(ctx, rr.GuildID, guildName); err != nil {
		return err
	}

	_, err := r.db.NewInsert().
		Model(rr).
		On("CONFLICT (guild_id, role_id) DO UPDATE").
		Set("channel_id = EXCLUDED.channel_id").
		Set("message_id = EXCLUDED.message_id").
		Set("label = EXCLUDED.label").
		Set("emoji = EXCLUDED.emoji").
		Exec(ctx)
	return err
}

// ListReactionRoles returns all reaction roles configured in a guild.
func (r *CommunityRepository) ListReactionRoles(ctx context.Context, guildID string) ([]models.ReactionRole, error) {
	if r.db == nil {
		return nil, ErrDatabaseUnavailable
	}

	var roles []models.ReactionRole
	err := r.db.NewSelect().
		Model(&roles).
		Where("guild_id = ?", guildID).
		Order("id ASC").
		Scan(ctx)
	return roles, err
}

// DeleteReactionRole removes a reaction role mapping by guild and role ID.
func (r *CommunityRepository) DeleteReactionRole(ctx context.Context, guildID, roleID string) error {
	if r.db == nil {
		return ErrDatabaseUnavailable
	}

	_, err := r.db.NewDelete().
		Model((*models.ReactionRole)(nil)).
		Where("guild_id = ? AND role_id = ?", guildID, roleID).
		Exec(ctx)
	return err
}
