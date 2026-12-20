package anime

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"

	"discord-bot/internal/bot"
	"discord-bot/internal/commands"
	"discord-bot/internal/database/models"
	"discord-bot/internal/services/anilist"
	"discord-bot/internal/ui"
)

func (m *Module) subscribeCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "subscribe",
			Description: "Langganan notifikasi episode baru anime di channel ini",
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionString, Name: "title", Description: "Judul anime yang ingin dipantau", Required: true},
			},
		},
		Cooldown: 4 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			if err := bot.Defer(s, i, true); err != nil {
				return err
			}
			query := optionMap(i.ApplicationCommandData().Options)["title"].StringValue()

			ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			defer cancel()

			res, err := m.client.SearchMedia(ctx, "ANIME", query)
			if err != nil {
				if errors.Is(err, anilist.ErrNotFound) {
					return bot.RespondEmbed(s, i, ui.NewInfoEmbed("Anime Tidak Ditemukan", fmt.Sprintf("Tidak ada hasil untuk `%s`.", query)), true)
				}
				return err
			}

			latestEp, _, _, _ := m.client.LatestAiredEpisode(ctx, res.ID)
			sub := &models.AnimeSubscription{
				Platform:       "discord",
				TargetID:       i.GuildID,
				ChannelID:      i.ChannelID,
				AnimeID:        res.ID,
				AnimeTitle:     res.Title.DisplayTitle(),
				LastNotifiedEp: latestEp,
			}
			if err := m.subRepo.Subscribe(ctx, sub); err != nil {
				return err
			}

			return bot.RespondEmbed(s, i, ui.NewSuccessEmbed("Subscription Aktif",
				fmt.Sprintf("Notifikasi episode baru **%s** akan dikirim ke <#%s>.", res.Title.DisplayTitle(), i.ChannelID)), true)
		},
	}
}

func (m *Module) unsubscribeCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "unsubscribe",
			Description: "Berhenti langganan notifikasi episode anime di channel ini",
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionString, Name: "title", Description: "Judul anime", Required: true},
			},
		},
		Cooldown: 4 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			if err := bot.Defer(s, i, true); err != nil {
				return err
			}
			query := optionMap(i.ApplicationCommandData().Options)["title"].StringValue()

			ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			defer cancel()

			res, err := m.client.SearchMedia(ctx, "ANIME", query)
			if err != nil {
				return bot.RespondError(s, i, "Anime Tidak Ditemukan", fmt.Sprintf("Tidak ada hasil untuk `%s`.", query))
			}

			removed, err := m.subRepo.Unsubscribe(ctx, "discord", i.ChannelID, res.ID)
			if err != nil {
				return err
			}
			if removed == 0 {
				return bot.RespondEmbed(s, i, ui.NewInfoEmbed("Tidak Terdaftar", fmt.Sprintf("**%s** belum terdaftar di channel ini.", res.Title.DisplayTitle())), true)
			}
			return bot.RespondEmbed(s, i, ui.NewSuccessEmbed("Subscription Dihapus", fmt.Sprintf("Berhenti memantau **%s** di <#%s>.", res.Title.DisplayTitle(), i.ChannelID)), true)
		},
	}
}

func (m *Module) subscriptionsCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "subscriptions",
			Description: "Lihat daftar anime yang dipantau di channel ini",
		},
		Cooldown: 4 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			if err := bot.Defer(s, i, true); err != nil {
				return err
			}

			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()

			subs, err := m.subRepo.ListByChannel(ctx, "discord", i.ChannelID)
			if err != nil {
				return err
			}
			if len(subs) == 0 {
				return bot.RespondEmbed(s, i, ui.NewInfoEmbed("Anime Subscriptions", "Belum ada anime yang dipantau di channel ini. Gunakan `/subscribe`."), true)
			}

			lines := make([]string, 0, len(subs))
			for _, sub := range subs {
				lines = append(lines, fmt.Sprintf("• **%s** (last ep: %d)", sub.AnimeTitle, sub.LastNotifiedEp))
			}
			return bot.RespondEmbed(s, i, ui.NewEmbed("Anime Subscriptions", strings.Join(lines, "\n")), true)
		},
	}
}
