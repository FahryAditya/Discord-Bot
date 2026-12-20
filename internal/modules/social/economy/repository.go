package economy

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/uptrace/bun"

	"discord-bot/internal/database"
	"discord-bot/internal/database/models"
	"discord-bot/internal/database/repositories"
)

// ErrInsufficientFunds is returned when a wallet balance cannot cover a purchase.
var ErrInsufficientFunds = errors.New("insufficient Astra Coins balance")

// Repository manages Astra Coins (AC) wallets, ledgers, daily claims, shop, and inventory.
type Repository struct {
	db     *bun.DB
	guilds *repositories.GuildRepository
}

// NewRepository creates an economy Repository.
func NewRepository(db *bun.DB, guilds *repositories.GuildRepository) *Repository {
	return &Repository{db: db, guilds: guilds}
}

// GetBalance returns a member's Astra Coins balance in a guild.
func (r *Repository) GetBalance(ctx context.Context, guildID, userID string) (int64, error) {
	if r.db == nil {
		return 0, repositories.ErrDatabaseUnavailable
	}

	w := new(models.Wallet)
	err := r.db.NewSelect().Model(w).Where("guild_id = ? AND user_id = ?", guildID, userID).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return w.Balance, nil
}

// Credit atomically adds Astra Coins with idempotency protection via reference_key.
func (r *Repository) Credit(ctx context.Context, guildID, guildName, userID string, amount int64, txType, referenceKey, description string) (int64, error) {
	if r.db == nil {
		return 0, repositories.ErrDatabaseUnavailable
	}
	if err := r.guilds.EnsureGuild(ctx, guildID, guildName); err != nil {
		return 0, err
	}

	var newBalance int64
	err := database.RunInTx(ctx, r.db, func(ctx context.Context, tx bun.Tx) error {
		res, err := tx.NewInsert().
			Model(&models.EconomyTransaction{
				GuildID:         guildID,
				UserID:          userID,
				Amount:          amount,
				TransactionType: txType,
				ReferenceKey:    referenceKey,
				Description:     description,
			}).
			On("CONFLICT (guild_id, user_id, reference_key) DO NOTHING").
			Exec(ctx)
		if err != nil {
			return err
		}
		if rows, _ := res.RowsAffected(); rows == 0 {
			w := new(models.Wallet)
			err := tx.NewSelect().Model(w).Where("guild_id = ? AND user_id = ?", guildID, userID).Scan(ctx)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			newBalance = w.Balance
			return nil
		}

		now := time.Now().UTC()
		w := &models.Wallet{
			GuildID:   guildID,
			UserID:    userID,
			Balance:   amount,
			UpdatedAt: now,
		}
		_, err = tx.NewInsert().
			Model(w).
			On("CONFLICT (guild_id, user_id) DO UPDATE").
			Set("balance = w.balance + EXCLUDED.balance, updated_at = EXCLUDED.updated_at").
			Returning("balance").
			Exec(ctx, &newBalance)
		return err
	})
	return newBalance, err
}

// Debit atomically subtracts Astra Coins from an existing wallet using FOR UPDATE locking.
// Never inserts a negative balance row (safe for CHECK (balance >= 0)).
func (r *Repository) Debit(ctx context.Context, guildID, guildName, userID string, amount int64, txType, referenceKey, description string) (int64, error) {
	if r.db == nil {
		return 0, repositories.ErrDatabaseUnavailable
	}
	if amount <= 0 {
		return 0, fmt.Errorf("debit amount must be positive")
	}
	if err := r.guilds.EnsureGuild(ctx, guildID, guildName); err != nil {
		return 0, err
	}

	var newBalance int64
	err := database.RunInTx(ctx, r.db, func(ctx context.Context, tx bun.Tx) error {
		w := new(models.Wallet)
		err := tx.NewSelect().Model(w).Where("guild_id = ? AND user_id = ?", guildID, userID).For("UPDATE").Scan(ctx)
		if errors.Is(err, sql.ErrNoRows) || w.Balance < amount {
			return ErrInsufficientFunds
		}
		if err != nil {
			return err
		}

		res, err := tx.NewInsert().
			Model(&models.EconomyTransaction{
				GuildID:         guildID,
				UserID:          userID,
				Amount:          -amount,
				TransactionType: txType,
				ReferenceKey:    referenceKey,
				Description:     description,
			}).
			On("CONFLICT (guild_id, user_id, reference_key) DO NOTHING").
			Exec(ctx)
		if err != nil {
			return err
		}
		if rows, _ := res.RowsAffected(); rows == 0 {
			newBalance = w.Balance
			return nil
		}

		w.Balance -= amount
		w.UpdatedAt = time.Now().UTC()
		if _, err := tx.NewUpdate().Model(w).Column("balance", "updated_at").WherePK().Exec(ctx); err != nil {
			return err
		}
		newBalance = w.Balance
		return nil
	})
	return newBalance, err
}

// ListShopItems returns all active cosmetic items in the shop.
func (r *Repository) ListShopItems(ctx context.Context) ([]models.ShopItem, error) {
	if r.db == nil {
		return nil, repositories.ErrDatabaseUnavailable
	}

	var items []models.ShopItem
	err := r.db.NewSelect().Model(&items).Where("is_active = TRUE").Order("price ASC, id ASC").Scan(ctx)
	return items, err
}

// ListHistory returns recent Astra Coins transactions for a guild member.
func (r *Repository) ListHistory(ctx context.Context, guildID, userID string, limit int) ([]models.EconomyTransaction, error) {
	if r.db == nil {
		return nil, repositories.ErrDatabaseUnavailable
	}
	if limit <= 0 || limit > 25 {
		limit = 10
	}

	var rows []models.EconomyTransaction
	err := r.db.NewSelect().
		Model(&rows).
		Where("guild_id = ? AND user_id = ?", guildID, userID).
		Order("created_at DESC").
		Limit(int64(limit)).
		Scan(ctx)
	return rows, err
}

// Purchase atomically locks the wallet, checks balance, deducts price, adds inventory, and records ledger.
func (r *Repository) Purchase(ctx context.Context, guildID, guildName, userID, itemCode, referenceKey string) (*models.ShopItem, int64, error) {
	if r.db == nil {
		return nil, 0, repositories.ErrDatabaseUnavailable
	}
	if err := r.guilds.EnsureGuild(ctx, guildID, guildName); err != nil {
		return nil, 0, err
	}

	var purchased *models.ShopItem
	var remaining int64

	err := database.RunInTx(ctx, r.db, func(ctx context.Context, tx bun.Tx) error {
		item := new(models.ShopItem)
		if err := tx.NewSelect().Model(item).Where("code = ? AND is_active = TRUE", itemCode).Scan(ctx); err != nil {
			return err
		}

		w := new(models.Wallet)
		err := tx.NewSelect().Model(w).Where("guild_id = ? AND user_id = ?", guildID, userID).For("UPDATE").Scan(ctx)
		if errors.Is(err, sql.ErrNoRows) || w.Balance < item.Price {
			return ErrInsufficientFunds
		}
		if err != nil {
			return err
		}

		w.Balance -= item.Price
		w.UpdatedAt = time.Now().UTC()
		if _, err := tx.NewUpdate().Model(w).Column("balance", "updated_at").WherePK().Exec(ctx); err != nil {
			return err
		}

		if _, err := tx.NewInsert().
			Model(&models.UserInventory{
				GuildID:  guildID,
				UserID:   userID,
				ItemID:   item.ID,
				Quantity: 1,
			}).
			On("CONFLICT (guild_id, user_id, item_id) DO UPDATE").
			Set("quantity = ui.quantity + 1").
			Exec(ctx); err != nil {
			return err
		}

		if _, err := tx.NewInsert().Model(&models.EconomyTransaction{
			GuildID:         guildID,
			UserID:          userID,
			Amount:          -item.Price,
			TransactionType: "PURCHASE",
			ReferenceKey:    referenceKey,
			Description:     "Purchased " + item.Name,
		}).Exec(ctx); err != nil {
			return err
		}

		purchased = item
		remaining = w.Balance
		return nil
	})

	return purchased, remaining, err
}

// InventoryItemView joins user_inventory with shop_items for display.
type InventoryItemView struct {
	Code     string `bun:"code"`
	Name     string `bun:"name"`
	ItemType string `bun:"item_type"`
	Quantity int    `bun:"quantity"`
}

// ClaimDaily atomically records a daily claim, updates streak, credits Astra Coins, and writes ledger.
func (r *Repository) ClaimDaily(ctx context.Context, guildID, guildName, userID string, claimDate time.Time, baseReward int64) (streak int, reward int64, balance int64, alreadyClaimed bool, err error) {
	if r.db == nil {
		return 0, 0, 0, false, repositories.ErrDatabaseUnavailable
	}
	if err := r.guilds.EnsureGuild(ctx, guildID, guildName); err != nil {
		return 0, 0, 0, false, err
	}

	dateOnly := time.Date(claimDate.Year(), claimDate.Month(), claimDate.Day(), 0, 0, 0, 0, time.UTC)
	yesterday := dateOnly.AddDate(0, 0, -1)

	err = database.RunInTx(ctx, r.db, func(ctx context.Context, tx bun.Tx) error {
		prev := new(models.DailyClaim)
		prevErr := tx.NewSelect().Model(prev).Where("guild_id = ? AND user_id = ? AND claim_date = ?", guildID, userID, yesterday).Scan(ctx)
		streak = 1
		if prevErr == nil {
			streak = prev.Streak + 1
		}

		// Small streak bonus capped at +50 AC.
		bonus := int64((streak - 1) * 10)
		if bonus > 50 {
			bonus = 50
		}
		reward = baseReward + bonus

		res, err := tx.NewInsert().
			Model(&models.DailyClaim{
				GuildID:     guildID,
				UserID:      userID,
				ClaimDate:   dateOnly,
				Streak:      streak,
				RewardCoins: reward,
			}).
			On("CONFLICT (guild_id, user_id, claim_date) DO NOTHING").
			Exec(ctx)
		if err != nil {
			return err
		}
		if rows, _ := res.RowsAffected(); rows == 0 {
			alreadyClaimed = true
			return nil
		}

		refKey := fmt.Sprintf("daily:%s", dateOnly.Format("2006-01-02"))
		if _, err := tx.NewInsert().Model(&models.EconomyTransaction{
			GuildID:         guildID,
			UserID:          userID,
			Amount:          reward,
			TransactionType: "DAILY",
			ReferenceKey:    refKey,
			Description:     fmt.Sprintf("Daily reward (streak %d)", streak),
		}).Exec(ctx); err != nil {
			return err
		}

		now := time.Now().UTC()
		_, err = tx.NewInsert().
			Model(&models.Wallet{
				GuildID:   guildID,
				UserID:    userID,
				Balance:   reward,
				UpdatedAt: now,
			}).
			On("CONFLICT (guild_id, user_id) DO UPDATE").
			Set("balance = w.balance + EXCLUDED.balance, updated_at = EXCLUDED.updated_at").
			Returning("balance").
			Exec(ctx, &balance)
		return err
	})

	return streak, reward, balance, alreadyClaimed, err
}

// ListInventory returns all items owned by a guild member.
func (r *Repository) ListInventory(ctx context.Context, guildID, userID string) ([]InventoryItemView, error) {
	if r.db == nil {
		return nil, repositories.ErrDatabaseUnavailable
	}

	var items []InventoryItemView
	err := r.db.NewSelect().
		TableExpr("user_inventory AS ui").
		Column("si.code", "si.name", "si.item_type", "ui.quantity").
		Join("JOIN shop_items AS si ON si.id = ui.item_id").
		Where("ui.guild_id = ? AND ui.user_id = ?", guildID, userID).
		Order("ui.acquired_at DESC").
		Scan(ctx, &items)
	return items, err
}
