package anime

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"

	"discord-bot/internal/commands"
	"discord-bot/internal/services/anilist"
	"discord-bot/internal/ui"
)

func optionMap(opts []*discordgo.ApplicationCommandInteractionDataOption) map[string]*discordgo.ApplicationCommandInteractionDataOption {
	m := make(map[string]*discordgo.ApplicationCommandInteractionDataOption, len(opts))
	for _, opt := range opts {
		m[opt.Name] = opt
	}
	return m
}

func (m *Module) animeCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "anime",
			Description: "Cari informasi anime di AniList",
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionString, Name: "title", Description: "Judul anime", Required: true},
			},
		},
		Cooldown: 4 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			if err := deferResponse(s, i); err != nil {
				return err
			}
			query := optionMap(i.ApplicationCommandData().Options)["title"].StringValue()

			ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			defer cancel()

			res, err := m.client.SearchMedia(ctx, "ANIME", query)
			if err != nil {
				if errors.Is(err, anilist.ErrNotFound) {
					return editEmbed(s, i, ui.NewInfoEmbed("Anime Tidak Ditemukan", fmt.Sprintf("Tidak ada hasil untuk `%s`.", query)))
				}
				return err
			}

			return editEmbed(s, i, buildMediaEmbed(res, "Anime"))
		},
	}
}

func (m *Module) mangaCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "manga",
			Description: "Cari informasi manga di AniList",
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionString, Name: "title", Description: "Judul manga", Required: true},
			},
		},
		Cooldown: 4 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			if err := deferResponse(s, i); err != nil {
				return err
			}
			query := optionMap(i.ApplicationCommandData().Options)["title"].StringValue()

			ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			defer cancel()

			res, err := m.client.SearchMedia(ctx, "MANGA", query)
			if err != nil {
				if errors.Is(err, anilist.ErrNotFound) {
					return editEmbed(s, i, ui.NewInfoEmbed("Manga Tidak Ditemukan", fmt.Sprintf("Tidak ada hasil untuk `%s`.", query)))
				}
				return err
			}

			return editEmbed(s, i, buildMediaEmbed(res, "Manga"))
		},
	}
}

func (m *Module) characterCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "character",
			Description: "Cari profil karakter anime/manga di AniList",
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionString, Name: "name", Description: "Nama karakter", Required: true},
			},
		},
		Cooldown: 4 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			if err := deferResponse(s, i); err != nil {
				return err
			}
			query := optionMap(i.ApplicationCommandData().Options)["name"].StringValue()

			ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			defer cancel()

			char, err := m.client.SearchCharacter(ctx, query)
			if err != nil {
				if errors.Is(err, anilist.ErrNotFound) {
					return editEmbed(s, i, ui.NewInfoEmbed("Karakter Tidak Ditemukan", fmt.Sprintf("Tidak ada hasil untuk `%s`.", query)))
				}
				return err
			}

			embed := ui.NewEmbed(char.Name.Full, CleanSynopsis(char.Description, 420))
			embed.URL = char.SiteURL
			if char.Image.Large != "" {
				embed.Thumbnail = &discordgo.MessageEmbedThumbnail{URL: char.Image.Large}
			}

			appearances := make([]string, 0, len(char.Media.Nodes))
			for _, node := range char.Media.Nodes {
				appearances = append(appearances, fmt.Sprintf("• %s (%s)", node.Title.DisplayTitle(), node.Type))
			}
			appText := "-"
			if len(appearances) > 0 {
				appText = strings.Join(appearances, "\n")
			}

			embed.Fields = []*discordgo.MessageEmbedField{
				{Name: "Native Name", Value: fallbackStr(char.Name.Native, "-"), Inline: true},
				{Name: "Favorites", Value: fmt.Sprintf("%d", char.Favourites), Inline: true},
				{Name: "Muncul Di", Value: appText, Inline: false},
			}
			embed.Footer = &discordgo.MessageEmbedFooter{Text: ui.DefaultFooterText + " · AniList Character"}

			return editEmbed(s, i, embed)
		},
	}
}

func (m *Module) seasonalCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "seasonal",
			Description: "Lihat daftar anime populer musim ini atau musim tertentu",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "season",
					Description: "Musim (WINTER, SPRING, SUMMER, FALL)",
					Required:    false,
					Choices: []*discordgo.ApplicationCommandOptionChoice{
						{Name: "Winter", Value: "WINTER"},
						{Name: "Spring", Value: "SPRING"},
						{Name: "Summer", Value: "SUMMER"},
						{Name: "Fall", Value: "FALL"},
					},
				},
				{Type: discordgo.ApplicationCommandOptionInteger, Name: "year", Description: "Tahun rilis", Required: false},
			},
		},
		Cooldown: 5 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			if err := deferResponse(s, i); err != nil {
				return err
			}

			season, year := anilist.CurrentSeason(time.Now())
			args := optionMap(i.ApplicationCommandData().Options)
			if opt, ok := args["season"]; ok && opt.StringValue() != "" {
				season = opt.StringValue()
			}
			if opt, ok := args["year"]; ok && opt.IntValue() > 1950 {
				year = int(opt.IntValue())
			}

			ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			defer cancel()

			list, err := m.client.SeasonalAnime(ctx, season, year, 10)
			if err != nil {
				return err
			}
			if len(list) == 0 {
				return editEmbed(s, i, ui.NewInfoEmbed("Seasonal Anime", fmt.Sprintf("Tidak ada data untuk %s %d.", season, year)))
			}

			lines := make([]string, 0, len(list))
			for idx, item := range list {
				score := "N/A"
				if item.AverageScore > 0 {
					score = fmt.Sprintf("%d%%", item.AverageScore)
				}
				lines = append(lines, fmt.Sprintf("**%d.** [%s](%s) · `%s` · Score: **%s**",
					idx+1, item.Title.DisplayTitle(), item.SiteURL, fallbackStr(item.Format, "-"), score))
			}

			embed := ui.NewEmbed(fmt.Sprintf("Seasonal Anime — %s %d", season, year), strings.Join(lines, "\n"))
			embed.Footer = &discordgo.MessageEmbedFooter{Text: ui.DefaultFooterText + " · AniList Seasonal"}
			return editEmbed(s, i, embed)
		},
	}
}

func (m *Module) scheduleCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "schedule",
			Description: "Lihat jadwal tayang episode anime dalam 24 jam ke depan",
		},
		Cooldown: 5 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			if err := deferResponse(s, i); err != nil {
				return err
			}

			ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			defer cancel()

			items, err := m.client.UpcomingSchedule(ctx, 24*3600, 10)
			if err != nil {
				return err
			}
			if len(items) == 0 {
				return editEmbed(s, i, ui.NewInfoEmbed("Jadwal Tayang Anime", "Belum ada episode baru yang dijadwalkan dalam 24 jam ke depan."))
			}

			lines := make([]string, 0, len(items))
			for _, item := range items {
				lines = append(lines, fmt.Sprintf("• [%s](%s) — **Ep %d** (<t:%d:R>)",
					item.Media.Title.DisplayTitle(), item.Media.SiteURL, item.Episode, item.AiringAt))
			}

			embed := ui.NewEmbed("Jadwal Tayang 24 Jam Ke Depan", strings.Join(lines, "\n"))
			embed.Footer = &discordgo.MessageEmbedFooter{Text: ui.DefaultFooterText + " · AniList Schedule"}
			return editEmbed(s, i, embed)
		},
	}
}

func (m *Module) randomAnimeCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "random-anime",
			Description: "Rekomendasi anime acak dari AniList",
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionString, Name: "genre", Description: "Filter genre (contoh: Action, Romance, Fantasy)", Required: false},
			},
		},
		Cooldown: 5 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			if err := deferResponse(s, i); err != nil {
				return err
			}

			var genre string
			if opt, ok := optionMap(i.ApplicationCommandData().Options)["genre"]; ok {
				genre = opt.StringValue()
			}

			ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			defer cancel()

			res, err := m.client.RandomAnime(ctx, genre)
			if err != nil {
				if errors.Is(err, anilist.ErrNotFound) {
					return editEmbed(s, i, ui.NewInfoEmbed("Anime Tidak Ditemukan", fmt.Sprintf("Tidak ada anime ditemukan untuk genre `%s`.", genre)))
				}
				return err
			}

			return editEmbed(s, i, buildMediaEmbed(res, "Random Pick"))
		},
	}
}

func (m *Module) studioCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "studio",
			Description: "Cari studio animasi dan karya populernya di AniList",
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionString, Name: "name", Description: "Nama studio (contoh: Kyoto Animation, MAPPA, ufotable)", Required: true},
			},
		},
		Cooldown: 4 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			if err := deferResponse(s, i); err != nil {
				return err
			}
			query := optionMap(i.ApplicationCommandData().Options)["name"].StringValue()

			ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			defer cancel()

			studio, err := m.client.SearchStudio(ctx, query)
			if err != nil {
				if errors.Is(err, anilist.ErrNotFound) {
					return editEmbed(s, i, ui.NewInfoEmbed("Studio Tidak Ditemukan", fmt.Sprintf("Tidak ada hasil untuk `%s`.", query)))
				}
				return err
			}

			works := make([]string, 0, len(studio.Media.Nodes))
			for idx, work := range studio.Media.Nodes {
				score := "N/A"
				if work.AverageScore > 0 {
					score = fmt.Sprintf("%d%%", work.AverageScore)
				}
				works = append(works, fmt.Sprintf("**%d.** [%s](%s) (%d) · Score: **%s**",
					idx+1, work.Title.DisplayTitle(), work.SiteURL, work.SeasonYear, score))
			}

			desc := "Belum ada daftar karya."
			if len(works) > 0 {
				desc = "**Karya Populer:**\n" + strings.Join(works, "\n")
			}

			embed := ui.NewEmbed("Studio — "+studio.Name, desc)
			embed.URL = studio.SiteURL
			embed.Fields = []*discordgo.MessageEmbedField{
				{Name: "Favorites", Value: fmt.Sprintf("%d", studio.Favourites), Inline: true},
			}
			embed.Footer = &discordgo.MessageEmbedFooter{Text: ui.DefaultFooterText + " · AniList Studio"}
			return editEmbed(s, i, embed)
		},
	}
}
