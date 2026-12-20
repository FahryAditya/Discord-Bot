package models

import (
	"encoding/json"
	"time"

	"github.com/uptrace/bun"
)

// Warning represents a moderator warning issued to a guild member.
type Warning struct {
	bun.BaseModel `bun:"table:warnings,alias:w"`

	ID          int64     `bun:"id,pk,autoincrement"`
	GuildID     string    `bun:"guild_id,notnull"`
	UserID      string    `bun:"user_id,notnull"`
	ModeratorID string    `bun:"moderator_id,notnull"`
	Reason      string    `bun:"reason,notnull"`
	CreatedAt   time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`
}

// ModerationLog records moderation and automated security actions.
type ModerationLog struct {
	bun.BaseModel `bun:"table:moderation_logs,alias:ml"`

	ID          int64           `bun:"id,pk,autoincrement"`
	GuildID     string          `bun:"guild_id,notnull"`
	Action      string          `bun:"action,notnull"`
	TargetID    string          `bun:"target_id,notnull"`
	ModeratorID string          `bun:"moderator_id,notnull"`
	Reason      string          `bun:"reason,notnull"`
	Metadata    json.RawMessage `bun:"metadata,type:jsonb,notnull,default:'{}'"`
	CreatedAt   time.Time       `bun:"created_at,nullzero,notnull,default:current_timestamp"`
}
