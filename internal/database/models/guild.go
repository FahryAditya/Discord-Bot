package models

import (
	"time"

	"github.com/uptrace/bun"
)

// Guild stores per-server configuration. Discord Snowflake IDs are stored as strings.
type Guild struct {
	bun.BaseModel `bun:"table:guilds,alias:g"`

	ID              string    `bun:"id,pk"`
	Name            string    `bun:"name,notnull"`
	ModLogChannelID string    `bun:"mod_log_channel_id,notnull"`
	Timezone        string    `bun:"timezone,notnull,default:'Asia/Jakarta'"`
	CreatedAt       time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`
	UpdatedAt       time.Time `bun:"updated_at,nullzero,notnull,default:current_timestamp"`
}
