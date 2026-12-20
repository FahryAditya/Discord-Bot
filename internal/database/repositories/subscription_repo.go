package repositories

import (
	"context"

	"github.com/uptrace/bun"

	"discord-bot/internal/database/models"
)

// SubscriptionRepository manages anime episode notification subscriptions.
type SubscriptionRepository struct {
	db *bun.DB
}

// NewSubscriptionRepository creates a SubscriptionRepository.
func NewSubscriptionRepository(db *bun.DB) *SubscriptionRepository {
	return &SubscriptionRepository{db: db}
}

// Subscribe adds or updates an anime subscription for a channel/chat.
func (r *SubscriptionRepository) Subscribe(ctx context.Context, sub *models.AnimeSubscription) error {
	if r.db == nil {
		return ErrDatabaseUnavailable
	}

	_, err := r.db.NewInsert().
		Model(sub).
		On("CONFLICT (platform, channel_id, anime_id) DO UPDATE").
		Set("anime_title = EXCLUDED.anime_title, target_id = EXCLUDED.target_id").
		Exec(ctx)
	return err
}

// Unsubscribe removes a subscription by platform, channel, and anime ID.
func (r *SubscriptionRepository) Unsubscribe(ctx context.Context, platform, channelID string, animeID int) (int64, error) {
	if r.db == nil {
		return 0, ErrDatabaseUnavailable
	}

	res, err := r.db.NewDelete().
		Model((*models.AnimeSubscription)(nil)).
		Where("platform = ? AND channel_id = ? AND anime_id = ?", platform, channelID, animeID).
		Exec(ctx)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// ListByChannel returns subscriptions for a specific Discord channel or WhatsApp chat.
func (r *SubscriptionRepository) ListByChannel(ctx context.Context, platform, channelID string) ([]models.AnimeSubscription, error) {
	if r.db == nil {
		return nil, ErrDatabaseUnavailable
	}

	var rows []models.AnimeSubscription
	err := r.db.NewSelect().
		Model(&rows).
		Where("platform = ? AND channel_id = ?", platform, channelID).
		Order("created_at DESC").
		Scan(ctx)
	return rows, err
}

// ListByPlatform returns all subscriptions for a platform (for the scheduler).
func (r *SubscriptionRepository) ListByPlatform(ctx context.Context, platform string) ([]models.AnimeSubscription, error) {
	if r.db == nil {
		return nil, ErrDatabaseUnavailable
	}

	var rows []models.AnimeSubscription
	err := r.db.NewSelect().
		Model(&rows).
		Where("platform = ?", platform).
		Scan(ctx)
	return rows, err
}

// MarkNotified updates last_notified_ep after sending an episode alert.
func (r *SubscriptionRepository) MarkNotified(ctx context.Context, id int64, episode int) error {
	if r.db == nil {
		return ErrDatabaseUnavailable
	}

	_, err := r.db.NewUpdate().
		Model((*models.AnimeSubscription)(nil)).
		Set("last_notified_ep = ?", episode).
		Where("id = ?", id).
		Exec(ctx)
	return err
}
