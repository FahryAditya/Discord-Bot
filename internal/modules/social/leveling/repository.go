package leveling

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/uptrace/bun"

	"discord-bot/internal/database"
	"discord-bot/internal/database/models"
	"discord-bot/internal/database/repositories"
)

// Repository manages member XP and leaderboard persistence.
type Repository struct {
	db     *bun.DB
	guilds *repositories.GuildRepository
}

// NewRepository creates a leveling Repository.
func NewRepository(db *bun.DB, guilds *repositories.GuildRepository) *Repository {
	return &Repository{db: db, guilds: guilds}
}

// GetMemberXP returns a member's XP record, or (nil, nil) if none exists.
func (r *Repository) GetMemberXP(ctx context.Context, guildID, userID string) (*models.MemberXP, error) {
	if r.db == nil {
		return nil, repositories.ErrDatabaseUnavailable
	}

	m := new(models.MemberXP)
	err := r.db.NewSelect().Model(m).Where("guild_id = ? AND user_id = ?", guildID, userID).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return m, err
}

// AwardXP atomically grants XP (and optionally increments valid_messages) inside a transaction.
func (r *Repository) AwardXP(ctx context.Context, guildID, guildName, userID, source string, amount int64, isValidMessage bool, idempotencyKey string) (*models.MemberXP, bool, error) {
	if r.db == nil {
		return nil, false, repositories.ErrDatabaseUnavailable
	}
	if err := r.guilds.EnsureGuild(ctx, guildID, guildName); err != nil {
		return nil, false, err
	}

	var updated *models.MemberXP
	var leveledUp bool

	err := database.RunInTx(ctx, r.db, func(ctx context.Context, tx bun.Tx) error {
		if idempotencyKey != "" {
			txEntry := &models.XPTransaction{
				GuildID:        guildID,
				UserID:         userID,
				Source:         source,
				Amount:         amount,
				IdempotencyKey: idempotencyKey,
			}
			res, err := tx.NewInsert().Model(txEntry).On("CONFLICT (guild_id, user_id, idempotency_key) DO NOTHING").Exec(ctx)
			if err != nil {
				return err
			}
			if rows, _ := res.RowsAffected(); rows == 0 {
				// Duplicate idempotent award; return existing state without modifying XP.
				existing := new(models.MemberXP)
				err := tx.NewSelect().Model(existing).Where("guild_id = ? AND user_id = ?", guildID, userID).Scan(ctx)
				if err != nil && !errors.Is(err, sql.ErrNoRows) {
					return err
				}
				updated = existing
				return nil
			}
		} else {
			_, err := tx.NewInsert().Model(&models.XPTransaction{
				GuildID: guildID,
				UserID:  userID,
				Source:  source,
				Amount:  amount,
			}).Exec(ctx)
			if err != nil {
				return err
			}
		}

		now := time.Now().UTC()
		cur := new(models.MemberXP)
		err := tx.NewSelect().Model(cur).Where("guild_id = ? AND user_id = ?", guildID, userID).For("UPDATE").Scan(ctx)
		if errors.Is(err, sql.ErrNoRows) {
			cur = &models.MemberXP{
				GuildID: guildID,
				UserID:  userID,
				Level:   1,
			}
		} else if err != nil {
			return err
		}

		oldLevel := cur.Level
		cur.TotalXP += amount
		if cur.TotalXP < 0 {
			cur.TotalXP = 0
		}
		cur.Level = int(LevelFromXP(cur.TotalXP))
		if isValidMessage {
			cur.ValidMessages++
			cur.LastMessageXPAt = &now
		}
		cur.UpdatedAt = now
		leveledUp = cur.Level > oldLevel

		_, err = tx.NewInsert().
			Model(cur).
			On("CONFLICT (guild_id, user_id) DO UPDATE").
			Set("total_xp = EXCLUDED.total_xp").
			Set("level = EXCLUDED.level").
			Set("valid_messages = EXCLUDED.valid_messages").
			Set("last_message_xp_at = EXCLUDED.last_message_xp_at").
			Set("updated_at = EXCLUDED.updated_at").
			Exec(ctx)
		if err != nil {
			return err
		}

		updated = cur
		return nil
	})

	return updated, leveledUp, err
}

// Leaderboard returns top members by total_xp for a guild.
func (r *Repository) Leaderboard(ctx context.Context, guildID string, limit, offset int) ([]models.MemberXP, error) {
	if r.db == nil {
		return nil, repositories.ErrDatabaseUnavailable
	}
	if limit <= 0 || limit > 25 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}

	var rows []models.MemberXP
	err := r.db.NewSelect().
		Model(&rows).
		Where("guild_id = ?", guildID).
		Order("total_xp DESC", "updated_at ASC").
		Limit(int64(limit)).
		Offset(int64(offset)).
		Scan(ctx)
	return rows, err
}
