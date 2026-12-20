package models

import (
	"time"

	"github.com/uptrace/bun"
)

// UserPet stores a member's virtual pet (default species: raccoon / rakun).
type UserPet struct {
	bun.BaseModel `bun:"table:user_pets,alias:up"`

	GuildID       string     `bun:"guild_id,pk"`
	UserID        string     `bun:"user_id,pk"`
	Species       string     `bun:"species,notnull,default:'raccoon'"`
	Name          string     `bun:"name,notnull"`
	Level         int        `bun:"level,notnull,default:1"`
	XP            int64      `bun:"xp,notnull,default:0"`
	Hunger        int        `bun:"hunger,notnull,default:80"`
	Happiness     int        `bun:"happiness,notnull,default:80"`
	Energy        int        `bun:"energy,notnull,default:80"`
	LastFedAt     *time.Time `bun:"last_fed_at"`
	LastPlayedAt  *time.Time `bun:"last_played_at"`
	LastSleptAt   *time.Time `bun:"last_slept_at"`
	LastScavenged *time.Time `bun:"last_scavenged_at"`
	CreatedAt     time.Time  `bun:"created_at,nullzero,notnull,default:current_timestamp"`
	UpdatedAt     time.Time  `bun:"updated_at,nullzero,notnull,default:current_timestamp"`
}
