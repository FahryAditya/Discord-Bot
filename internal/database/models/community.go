package models

import (
	"time"

	"github.com/uptrace/bun"
)

// WelcomeSetting stores welcome, goodbye, and autorole configuration per guild.
type WelcomeSetting struct {
	bun.BaseModel `bun:"table:welcome_settings,alias:ws"`

	GuildID          string    `bun:"guild_id,pk"`
	Enabled          bool      `bun:"enabled,notnull"`
	ChannelID        string    `bun:"channel_id,notnull"`
	Message          string    `bun:"message,notnull"`
	GoodbyeEnabled   bool      `bun:"goodbye_enabled,notnull"`
	GoodbyeChannelID string    `bun:"goodbye_channel_id,notnull"`
	GoodbyeMessage   string    `bun:"goodbye_message,notnull"`
	AutoroleID       string    `bun:"autorole_id,notnull"`
	UpdatedAt        time.Time `bun:"updated_at,nullzero,notnull,default:current_timestamp"`
}

// ReactionRole maps a button-based role panel entry to a Discord role.
type ReactionRole struct {
	bun.BaseModel `bun:"table:reaction_roles,alias:rr"`

	ID        int64     `bun:"id,pk,autoincrement"`
	GuildID   string    `bun:"guild_id,notnull"`
	ChannelID string    `bun:"channel_id,notnull"`
	MessageID string    `bun:"message_id,notnull"`
	RoleID    string    `bun:"role_id,notnull"`
	Label     string    `bun:"label,notnull"`
	Emoji     string    `bun:"emoji,notnull"`
	CreatedAt time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`
}
