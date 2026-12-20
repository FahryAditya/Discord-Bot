package models

import (
	"time"

	"github.com/uptrace/bun"
)

// SocialProfile stores per-server member profile customization.
type SocialProfile struct {
	bun.BaseModel `bun:"table:social_profiles,alias:sp"`

	GuildID           string     `bun:"guild_id,pk"`
	UserID            string     `bun:"user_id,pk"`
	Bio               string     `bun:"bio,notnull"`
	FavoriteAnime     string     `bun:"favorite_anime,notnull"`
	FavoriteCharacter string     `bun:"favorite_character,notnull"`
	EquippedTitle     string     `bun:"equipped_title,notnull"`
	Birthday          *time.Time `bun:"birthday,type:date"`
	CreatedAt         time.Time  `bun:"created_at,nullzero,notnull,default:current_timestamp"`
	UpdatedAt         time.Time  `bun:"updated_at,nullzero,notnull,default:current_timestamp"`
}

// MemberXP stores cumulative XP, level, and valid message count per guild member.
type MemberXP struct {
	bun.BaseModel `bun:"table:member_xp,alias:mx"`

	GuildID         string     `bun:"guild_id,pk"`
	UserID          string     `bun:"user_id,pk"`
	TotalXP         int64      `bun:"total_xp,notnull"`
	Level           int        `bun:"level,notnull"`
	ValidMessages   int64      `bun:"valid_messages,notnull"`
	LastMessageXPAt *time.Time `bun:"last_message_xp_at"`
	UpdatedAt       time.Time  `bun:"updated_at,nullzero,notnull,default:current_timestamp"`
}

// XPTransaction is an idempotent audit log of XP rewards.
type XPTransaction struct {
	bun.BaseModel `bun:"table:xp_transactions,alias:xt"`

	ID             int64     `bun:"id,pk,autoincrement"`
	GuildID        string    `bun:"guild_id,notnull"`
	UserID         string    `bun:"user_id,notnull"`
	Source         string    `bun:"source,notnull"`
	Amount         int64     `bun:"amount,notnull"`
	IdempotencyKey string    `bun:"idempotency_key"`
	CreatedAt      time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`
}

// Achievement defines an unlockable milestone and its rewards.
type Achievement struct {
	bun.BaseModel `bun:"table:achievements,alias:a"`

	ID             int64     `bun:"id,pk,autoincrement"`
	Code           string    `bun:"code,notnull,unique"`
	Name           string    `bun:"name,notnull"`
	Description    string    `bun:"description,notnull"`
	ConditionType  string    `bun:"condition_type,notnull"`
	ConditionValue int64     `bun:"condition_value,notnull"`
	RewardCoins    int64     `bun:"reward_coins,notnull"`
	RewardTitle    string    `bun:"reward_title,notnull"`
	IsActive       bool      `bun:"is_active,notnull"`
	CreatedAt      time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`
}

// UserAchievement records an achievement unlocked by a guild member.
type UserAchievement struct {
	bun.BaseModel `bun:"table:user_achievements,alias:ua"`

	GuildID       string    `bun:"guild_id,pk"`
	UserID        string    `bun:"user_id,pk"`
	AchievementID int64     `bun:"achievement_id,pk"`
	UnlockedAt    time.Time `bun:"unlocked_at,nullzero,notnull,default:current_timestamp"`
}

// CharacterCatalog defines collectible anime characters tied to achievements.
type CharacterCatalog struct {
	bun.BaseModel `bun:"table:character_catalog,alias:cc"`

	ID                    int64  `bun:"id,pk,autoincrement"`
	Code                  string `bun:"code,notnull,unique"`
	Name                  string `bun:"name,notnull"`
	AnimeName             string `bun:"anime_name,notnull"`
	ImageURL              string `bun:"image_url,notnull"`
	Rarity                string `bun:"rarity,notnull"`
	RequiredAchievementID *int64 `bun:"required_achievement_id"`
	IsActive              bool   `bun:"is_active,notnull"`
}

// CharacterCollection records a character unlocked by a guild member.
type CharacterCollection struct {
	bun.BaseModel `bun:"table:character_collections,alias:col"`

	GuildID     string    `bun:"guild_id,pk"`
	UserID      string    `bun:"user_id,pk"`
	CharacterID int64     `bun:"character_id,pk"`
	UnlockedAt  time.Time `bun:"unlocked_at,nullzero,notnull,default:current_timestamp"`
}

// ReputationEvent records a single daily reputation point given from one member to another.
type ReputationEvent struct {
	bun.BaseModel `bun:"table:reputation_events,alias:re"`

	ID         int64     `bun:"id,pk,autoincrement"`
	GuildID    string    `bun:"guild_id,notnull"`
	GiverID    string    `bun:"giver_id,notnull"`
	ReceiverID string    `bun:"receiver_id,notnull"`
	AwardedOn  time.Time `bun:"awarded_on,type:date,notnull"`
	CreatedAt  time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`
}

// Wallet stores Astra Coins (AC) balance per guild member.
type Wallet struct {
	bun.BaseModel `bun:"table:wallets,alias:w"`

	GuildID   string    `bun:"guild_id,pk"`
	UserID    string    `bun:"user_id,pk"`
	Balance   int64     `bun:"balance,notnull"`
	CreatedAt time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`
	UpdatedAt time.Time `bun:"updated_at,nullzero,notnull,default:current_timestamp"`
}

// EconomyTransaction is an immutable, idempotent ledger entry for Astra Coins.
type EconomyTransaction struct {
	bun.BaseModel `bun:"table:economy_transactions,alias:et"`

	ID              int64     `bun:"id,pk,autoincrement"`
	GuildID         string    `bun:"guild_id,notnull"`
	UserID          string    `bun:"user_id,notnull"`
	Amount          int64     `bun:"amount,notnull"`
	TransactionType string    `bun:"transaction_type,notnull"`
	ReferenceKey    string    `bun:"reference_key,notnull"`
	Description     string    `bun:"description,notnull"`
	CreatedAt       time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`
}

// DailyClaim records a member's daily Astra Coins claim.
type DailyClaim struct {
	bun.BaseModel `bun:"table:daily_claims,alias:dc"`

	GuildID     string    `bun:"guild_id,pk"`
	UserID      string    `bun:"user_id,pk"`
	ClaimDate   time.Time `bun:"claim_date,pk,type:date"`
	Streak      int       `bun:"streak,notnull"`
	RewardCoins int64     `bun:"reward_coins,notnull"`
	CreatedAt   time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`
}

// ShopItem represents a purchasable cosmetic profile item.
type ShopItem struct {
	bun.BaseModel `bun:"table:shop_items,alias:si"`

	ID          int64  `bun:"id,pk,autoincrement"`
	Code        string `bun:"code,notnull,unique"`
	Name        string `bun:"name,notnull"`
	Description string `bun:"description,notnull"`
	ItemType    string `bun:"item_type,notnull"`
	Price       int64  `bun:"price,notnull"`
	IsActive    bool   `bun:"is_active,notnull"`
}

// UserInventory tracks cosmetic items owned by a guild member.
type UserInventory struct {
	bun.BaseModel `bun:"table:user_inventory,alias:ui"`

	GuildID    string    `bun:"guild_id,pk"`
	UserID     string    `bun:"user_id,pk"`
	ItemID     int64     `bun:"item_id,pk"`
	Quantity   int       `bun:"quantity,notnull"`
	AcquiredAt time.Time `bun:"acquired_at,nullzero,notnull,default:current_timestamp"`
}
