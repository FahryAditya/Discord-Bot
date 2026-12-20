package social

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"

	"discord-bot/internal/bot"
	"discord-bot/internal/commands"
	"discord-bot/internal/ui"
)

func (m *Module) achievementsCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "achievements",
			Description: "Lihat daftar achievement dan status pencapaian Anda",
		},
		Cooldown: 5 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			defs, err := m.achRepo.ListActive(ctx)
			if err != nil {
				return err
			}
			unlocks, err := m.achRepo.ListUserUnlocks(ctx, i.GuildID, i.Member.User.ID)
			if err != nil {
				return err
			}

			unlockedMap := make(map[int64]bool, len(unlocks))
			for _, u := range unlocks {
				unlockedMap[u.AchievementID] = true
			}

			lines := make([]string, 0, len(defs))
			for _, d := range defs {
				status := "[ ]"
				if unlockedMap[d.ID] {
					status = "[Unlocked]"
				}
				lines = append(lines, fmt.Sprintf("%s **%s** — %s (`+%d AC`)", status, d.Name, d.Description, d.RewardCoins))
			}

			embed := ui.NewEmbed("Achievements — "+i.Member.User.Username, strings.Join(lines, "\n"))
			return bot.RespondEmbed(s, i, embed, true)
		},
	}
}

func (m *Module) collectionCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "collection",
			Description: "Lihat koleksi karakter anime yang sudah Anda buka dari achievement",
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionUser, Name: "user", Description: "Member target", Required: false},
			},
		},
		Cooldown: 5 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			target := i.Member.User
			if opt, ok := optionMap(i.ApplicationCommandData().Options)["user"]; ok {
				target = opt.UserValue(s)
			}

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			chars, err := m.colRepo.ListUserCollection(ctx, i.GuildID, target.ID)
			if err != nil {
				return err
			}
			if len(chars) == 0 {
				return bot.RespondEmbed(s, i, ui.NewInfoEmbed("Character Collection", fmt.Sprintf("<@%s> belum membuka karakter apa pun. Capai achievement untuk membuka karakter!", target.ID)), false)
			}

			lines := make([]string, 0, len(chars))
			for _, ch := range chars {
				lines = append(lines, fmt.Sprintf("• **%s** (*%s*) — `%s`", ch.Name, ch.AnimeName, ch.Rarity))
			}

			embed := ui.NewEmbed("Koleksi Karakter — "+target.Username, strings.Join(lines, "\n"))
			return bot.RespondEmbed(s, i, embed, false)
		},
	}
}

func (m *Module) repCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "rep",
			Description: "Sistem reputasi harian antar member",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionSubCommand,
					Name:        "give",
					Description: "Berikan +1 reputasi ke member lain (1x per hari)",
					Options: []*discordgo.ApplicationCommandOption{
						{Type: discordgo.ApplicationCommandOptionUser, Name: "user", Description: "Member penerima", Required: true},
					},
				},
				{
					Type:        discordgo.ApplicationCommandOptionSubCommand,
					Name:        "profile",
					Description: "Lihat total reputasi member",
					Options: []*discordgo.ApplicationCommandOption{
						{Type: discordgo.ApplicationCommandOptionUser, Name: "user", Description: "Member target", Required: false},
					},
				},
				{
					Type:        discordgo.ApplicationCommandOptionSubCommand,
					Name:        "leaderboard",
					Description: "Lihat top 10 member dengan reputasi tertinggi",
				},
			},
		},
		Cooldown: 4 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			sub := i.ApplicationCommandData().Options[0]
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			switch sub.Name {
			case "give":
				target := optionMap(sub.Options)["user"].UserValue(s)
				if target.ID == i.Member.User.ID {
					return bot.RespondError(s, i, "Tidak Diizinkan", "Anda tidak bisa memberi reputasi kepada diri sendiri.")
				}
				if target.Bot {
					return bot.RespondError(s, i, "Tidak Diizinkan", "Anda tidak bisa memberi reputasi kepada bot.")
				}

				now := m.guildNow(ctx, i.GuildID)
				awardedOn := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
				if err := m.repRepo.Give(ctx, i.GuildID, guildName(s, i.GuildID), i.Member.User.ID, target.ID, awardedOn); err != nil {
					if strings.Contains(strings.ToLower(err.Error()), "duplicate") || strings.Contains(err.Error(), "23505") {
						return bot.RespondError(s, i, "Batas Harian Tercapai", "Anda sudah memberikan reputasi hari ini. Coba lagi besok!")
					}
					return err
				}

				return bot.RespondEmbed(s, i, ui.NewSuccessEmbed("Reputasi Diberikan", fmt.Sprintf("<@%s> memberikan **+1 Reputasi** kepada <@%s>!", i.Member.User.ID, target.ID)), false)

			case "profile":
				target := i.Member.User
				if opt, ok := optionMap(sub.Options)["user"]; ok {
					target = opt.UserValue(s)
				}
				total, err := m.repRepo.GetTotal(ctx, i.GuildID, target.ID)
				if err != nil {
					return err
				}
				return bot.RespondEmbed(s, i, ui.NewInfoEmbed("Reputasi — "+target.Username, fmt.Sprintf("<@%s> memiliki total **%d** poin reputasi.", target.ID, total)), false)

			case "leaderboard":
				rows, err := m.repRepo.Leaderboard(ctx, i.GuildID, 10)
				if err != nil {
					return err
				}
				if len(rows) == 0 {
					return bot.RespondEmbed(s, i, ui.NewInfoEmbed("Reputation Leaderboard", "Belum ada reputasi tercatat di server ini."), false)
				}
				lines := make([]string, 0, len(rows))
				for idx, r := range rows {
					lines = append(lines, fmt.Sprintf("**#%d** <@%s> — **%d** rep", idx+1, r.UserID, r.Total))
				}
				return bot.RespondEmbed(s, i, ui.NewEmbed("Reputation Leaderboard", strings.Join(lines, "\n")), false)
			}
			return nil
		},
	}
}
