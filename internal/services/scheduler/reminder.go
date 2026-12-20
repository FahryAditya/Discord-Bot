package scheduler

import (
	"context"
	"time"

	"github.com/rs/zerolog"

	"discord-bot/internal/database/models"
	"discord-bot/internal/database/repositories"
	"discord-bot/internal/services/anilist"
)

// NotifyFunc delivers a newly aired episode notification for a subscription.
type NotifyFunc func(ctx context.Context, sub models.AnimeSubscription, episode int, siteURL, coverURL string) error

// StartEpisodeReminder periodically checks AniList for newly aired episodes of subscribed anime.
func StartEpisodeReminder(
	ctx context.Context,
	interval time.Duration,
	platform string,
	subRepo *repositories.SubscriptionRepository,
	anilistClient *anilist.Client,
	notify NotifyFunc,
	logger zerolog.Logger,
) {
	if subRepo == nil || anilistClient == nil || notify == nil {
		return
	}
	if interval < time.Minute {
		interval = 5 * time.Minute
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			checkSubscriptions(ctx, platform, subRepo, anilistClient, notify, logger)
		}
	}
}

func checkSubscriptions(
	ctx context.Context,
	platform string,
	subRepo *repositories.SubscriptionRepository,
	anilistClient *anilist.Client,
	notify NotifyFunc,
	logger zerolog.Logger,
) {
	qCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	subs, err := subRepo.ListByPlatform(qCtx, platform)
	cancel()
	if err != nil {
		if err != repositories.ErrDatabaseUnavailable {
			logger.Warn().Err(err).Str("platform", platform).Msg("failed to list anime subscriptions")
		}
		return
	}

	for _, sub := range subs {
		epCtx, epCancel := context.WithTimeout(ctx, 10*time.Second)
		latestEp, siteURL, coverURL, err := anilistClient.LatestAiredEpisode(epCtx, sub.AnimeID)
		epCancel()
		if err != nil || latestEp <= sub.LastNotifiedEp {
			continue
		}

		// Notify only if a previous baseline episode existed, or silently initialize baseline.
		if sub.LastNotifiedEp > 0 {
			if err := notify(ctx, sub, latestEp, siteURL, coverURL); err != nil {
				logger.Warn().Err(err).Int64("sub_id", sub.ID).Msg("failed to send episode reminder")
				continue
			}
		}

		mCtx, mCancel := context.WithTimeout(ctx, 5*time.Second)
		_ = subRepo.MarkNotified(mCtx, sub.ID, latestEp)
		mCancel()
	}
}
