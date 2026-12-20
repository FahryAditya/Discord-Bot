package pet

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/uptrace/bun"

	"discord-bot/internal/database/models"
	"discord-bot/internal/database/repositories"
)

// Repository manages virtual pet persistence in PostgreSQL.
type Repository struct {
	db     *bun.DB
	guilds *repositories.GuildRepository
}

// NewRepository creates a pet Repository.
func NewRepository(db *bun.DB, guilds *repositories.GuildRepository) *Repository {
	return &Repository{db: db, guilds: guilds}
}

// Get retrieves a member's pet in a guild. Returns (nil, nil) if not adopted yet.
func (r *Repository) Get(ctx context.Context, guildID, userID string) (*models.UserPet, error) {
	if r.db == nil {
		return nil, repositories.ErrDatabaseUnavailable
	}
	p := new(models.UserPet)
	err := r.db.NewSelect().Model(p).Where("guild_id = ? AND user_id = ?", guildID, userID).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return p, err
}

// Create inserts a newly adopted pet.
func (r *Repository) Create(ctx context.Context, guildName string, p *models.UserPet) error {
	if r.db == nil {
		return repositories.ErrDatabaseUnavailable
	}
	if err := r.guilds.EnsureGuild(ctx, p.GuildID, guildName); err != nil {
		return err
	}
	now := time.Now().UTC()
	p.CreatedAt = now
	p.UpdatedAt = now
	_, err := r.db.NewInsert().Model(p).Exec(ctx)
	return err
}

// Save updates a pet's stats and metadata.
func (r *Repository) Save(ctx context.Context, p *models.UserPet) error {
	if r.db == nil {
		return repositories.ErrDatabaseUnavailable
	}
	p.UpdatedAt = time.Now().UTC()
	_, err := r.db.NewUpdate().Model(p).WherePK().Exec(ctx)
	return err
}

// Leaderboard returns top pets by level and XP in a guild.
func (r *Repository) Leaderboard(ctx context.Context, guildID string, limit int) ([]models.UserPet, error) {
	if r.db == nil {
		return nil, repositories.ErrDatabaseUnavailable
	}
	if limit <= 0 || limit > 20 {
		limit = 10
	}
	var rows []models.UserPet
	err := r.db.NewSelect().
		Model(&rows).
		Where("guild_id = ?", guildID).
		Order("level DESC", "xp DESC").
		Limit(int64(limit)).
		Scan(ctx)
	return rows, err
}
