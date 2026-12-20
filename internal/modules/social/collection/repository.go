package collection

import (
	"context"

	"github.com/uptrace/bun"

	"discord-bot/internal/database/models"
	"discord-bot/internal/database/repositories"
)

// Repository manages achievement-unlocked anime character collections.
type Repository struct {
	db     *bun.DB
	guilds *repositories.GuildRepository
}

// NewRepository creates a collection Repository.
func NewRepository(db *bun.DB, guilds *repositories.GuildRepository) *Repository {
	return &Repository{db: db, guilds: guilds}
}

// ListCatalog returns all active characters in the catalog.
func (r *Repository) ListCatalog(ctx context.Context) ([]models.CharacterCatalog, error) {
	if r.db == nil {
		return nil, repositories.ErrDatabaseUnavailable
	}

	var chars []models.CharacterCatalog
	err := r.db.NewSelect().Model(&chars).Where("is_active = TRUE").Order("id ASC").Scan(ctx)
	return chars, err
}

// UnlockByAchievement unlocks any characters tied to achievementID for the member.
func (r *Repository) UnlockByAchievement(ctx context.Context, guildID, guildName, userID string, achievementID int64) ([]models.CharacterCatalog, error) {
	if r.db == nil {
		return nil, repositories.ErrDatabaseUnavailable
	}
	if err := r.guilds.EnsureGuild(ctx, guildID, guildName); err != nil {
		return nil, err
	}

	var chars []models.CharacterCatalog
	if err := r.db.NewSelect().
		Model(&chars).
		Where("required_achievement_id = ? AND is_active = TRUE", achievementID).
		Scan(ctx); err != nil {
		return nil, err
	}

	unlocked := make([]models.CharacterCatalog, 0, len(chars))
	for _, ch := range chars {
		res, err := r.db.NewInsert().
			Model(&models.CharacterCollection{
				GuildID:     guildID,
				UserID:      userID,
				CharacterID: ch.ID,
			}).
			On("CONFLICT (guild_id, user_id, character_id) DO NOTHING").
			Exec(ctx)
		if err != nil {
			return unlocked, err
		}
		if rows, _ := res.RowsAffected(); rows > 0 {
			unlocked = append(unlocked, ch)
		}
	}

	return unlocked, nil
}

// ListUserCollection returns all characters unlocked by a member in a guild.
func (r *Repository) ListUserCollection(ctx context.Context, guildID, userID string) ([]models.CharacterCatalog, error) {
	if r.db == nil {
		return nil, repositories.ErrDatabaseUnavailable
	}

	var chars []models.CharacterCatalog
	err := r.db.NewSelect().
		TableExpr("character_collections AS col").
		ColumnExpr("cc.*").
		Join("JOIN character_catalog AS cc ON cc.id = col.character_id").
		Where("col.guild_id = ? AND col.user_id = ?", guildID, userID).
		Order("col.unlocked_at DESC").
		Scan(ctx, &chars)
	return chars, err
}
