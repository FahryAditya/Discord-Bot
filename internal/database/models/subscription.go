package models

import (
	"time"

	"github.com/uptrace/bun"
)

// AnimeSubscription tracks an anime airing notification subscription for Discord or WhatsApp.
type AnimeSubscription struct {
	bun.BaseModel `bun:"table:anime_subscriptions,alias:asub"`

	ID             int64     `bun:"id,pk,autoincrement"`
	Platform       string    `bun:"platform,notnull"`
	TargetID       string    `bun:"target_id,notnull"`
	ChannelID      string    `bun:"channel_id,notnull"`
	AnimeID        int       `bun:"anime_id,notnull"`
	AnimeTitle     string    `bun:"anime_title,notnull"`
	LastNotifiedEp int       `bun:"last_notified_ep,notnull"`
	CreatedAt      time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`
}
