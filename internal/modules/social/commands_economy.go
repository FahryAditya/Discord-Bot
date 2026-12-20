package social

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"

	"discord-bot/internal/bot"
	"discord-bot/internal/commands"
	"discord-bot/internal/modules/social/economy"
	"discord-bot/internal/ui"
)

func (m *Module) economyCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "economy",
			Description: "Kelola Astra Coins (AC), daily reward, shop, dan inventory",
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionSubCommand, Name: "balance", Description: "Cek saldo Astra Coins Anda"},
				{Type: discordgo.ApplicationCommandOptionSubCommand, Name: "daily", Description: "Klaim Astra Coins harian (+100 AC + streak bonus)"},
				{Type: discordgo.ApplicationCommandOptionSubCommand, Name: "shop", Description: "Lihat daftar item kosmetik di shop"},
				{
					Type:        discordgo.ApplicationCommandOptionSubCommand,
					Name:        "buy",
					Description: "Beli item kosmetik menggunakan Astra Coins",
					Options: []*discordgo.ApplicationCommandOption{
						{Type: discordgo.ApplicationCommandOptionString, Name: "code", Description: "Kode item (lihat di /economy shop)", Required: true},
					},
				},
				{Type: discordgo.ApplicationCommandOptionSubCommand, Name: "inventory", Description: "Lihat item yang Anda miliki"},
				{Type: discordgo.ApplicationCommandOptionSubCommand, Name: "history", Description: "Lihat 10 transaksi Astra Coins terbaru"},
			},
		},
		Cooldown: 4 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			sub := i.ApplicationCommandData().Options[0]
			ephemeral := sub.Name != "daily"
			if err := bot.Defer(s, i, ephemeral); err != nil {
				return err
			}

			ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			defer cancel()

			userID := i.Member.User.ID
			gName := guildName(s, i.GuildID)

			switch sub.Name {
			case "balance":
				bal, err := m.econRepo.GetBalance(ctx, i.GuildID, userID)
				if err != nil {
					return err
				}
				return bot.RespondEmbed(s, i, ui.NewEmbed("Astra Coins Balance", fmt.Sprintf("Saldo Anda saat ini: **%d AC**", bal)), true)

			case "daily":
				now := m.guildNow(ctx, i.GuildID)
				streak, reward, bal, already, err := m.econRepo.ClaimDaily(ctx, i.GuildID, gName, userID, now, 100)
				if err != nil {
					return err
				}
				if already {
					return bot.RespondEmbed(s, i, ui.NewInfoEmbed("Daily Sudah Diklaim", "Anda sudah mengklaim daily reward hari ini. Kembali lagi besok!"), true)
				}
				// Daily claim also grants +50 XP per specification.
				_, _, _ = m.levelRepo.AwardXP(ctx, i.GuildID, gName, userID, "DAILY", 50, false, fmt.Sprintf("daily:%s", now.Format("2006-01-02")))

				return bot.RespondEmbed(s, i, ui.NewSuccessEmbed("Daily Reward Diklaim!",
					fmt.Sprintf("Anda mendapatkan **+%d AC** dan **+50 XP**!\nStreak: **%d hari**\nSaldo sekarang: **%d AC**", reward, streak, bal)), false)

			case "shop":
				items, err := m.econRepo.ListShopItems(ctx)
				if err != nil {
					return err
				}
				if len(items) == 0 {
					return bot.RespondEmbed(s, i, ui.NewInfoEmbed("Astra Shop", "Belum ada item tersedia di shop."), true)
				}
				lines := make([]string, 0, len(items))
				for _, it := range items {
					lines = append(lines, fmt.Sprintf("• `%s` — **%s** (`%d AC`)\n  %s", it.Code, it.Name, it.Price, it.Description))
				}
				return bot.RespondEmbed(s, i, ui.NewEmbed("Astra Shop", strings.Join(lines, "\n")), true)

			case "buy":
				code := optionMap(sub.Options)["code"].StringValue()
				refKey := fmt.Sprintf("buy:%s:%s", code, i.ID)
				item, rem, err := m.econRepo.Purchase(ctx, i.GuildID, gName, userID, code, refKey)
				if err != nil {
					if errors.Is(err, economy.ErrInsufficientFunds) {
						return bot.RespondError(s, i, "Saldo Tidak Cukup", "Astra Coins Anda belum mencukupi untuk membeli item ini.")
					}
					return err
				}
				return bot.RespondEmbed(s, i, ui.NewSuccessEmbed("Pembelian Berhasil", fmt.Sprintf("Anda membeli **%s** (`%d AC`).\nSisa saldo: **%d AC**", item.Name, item.Price, rem)), true)

			case "inventory":
				items, err := m.econRepo.ListInventory(ctx, i.GuildID, userID)
				if err != nil {
					return err
				}
				if len(items) == 0 {
					return bot.RespondEmbed(s, i, ui.NewInfoEmbed("Inventory", "Inventory Anda masih kosong."), true)
				}
				lines := make([]string, 0, len(items))
				for _, it := range items {
					lines = append(lines, fmt.Sprintf("• **%s** (`%s`) ×%d", it.Name, it.ItemType, it.Quantity))
				}
				return bot.RespondEmbed(s, i, ui.NewEmbed("Inventory — "+i.Member.User.Username, strings.Join(lines, "\n")), true)

			case "history":
				rows, err := m.econRepo.ListHistory(ctx, i.GuildID, userID, 10)
				if err != nil {
					return err
				}
				if len(rows) == 0 {
					return bot.RespondEmbed(s, i, ui.NewInfoEmbed("Riwayat Transaksi", "Belum ada transaksi Astra Coins."), true)
				}
				lines := make([]string, 0, len(rows))
				for _, tx := range rows {
					sign := "+"
					if tx.Amount < 0 {
						sign = ""
					}
					lines = append(lines, fmt.Sprintf("`%s%d AC` [%s] — %s (<t:%d:R>)", sign, tx.Amount, tx.TransactionType, tx.Description, tx.CreatedAt.Unix()))
				}
				return bot.RespondEmbed(s, i, ui.NewEmbed("Riwayat Astra Coins", strings.Join(lines, "\n")), true)
			}
			return nil
		},
	}
}
