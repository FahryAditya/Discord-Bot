package social

import (
	"context"
	"fmt"
	"time"

	"github.com/bwmarrin/discordgo"

	"discord-bot/internal/bot"
	"discord-bot/internal/commands"
	"discord-bot/internal/database/models"
	"discord-bot/internal/ui"
)

func (m *Module) profileCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "profile",
			Description: "Lihat profil sosial server milik Anda atau member lain",
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionUser, Name: "user", Description: "Member target", Required: false},
			},
		},
		Cooldown: 4 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			if err := bot.Defer(s, i, false); err != nil {
				return err
			}
			target := i.Member.User
			if opt, ok := optionMap(i.ApplicationCommandData().Options)["user"]; ok {
				target = opt.UserValue(s)
			}

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			prof, err := m.profileRepo.Get(ctx, i.GuildID, target.ID)
			if err != nil {
				return err
			}
			xp, _ := m.levelRepo.GetMemberXP(ctx, i.GuildID, target.ID)
			balance, _ := m.econRepo.GetBalance(ctx, i.GuildID, target.ID)
			rep, _ := m.repRepo.GetTotal(ctx, i.GuildID, target.ID)

			level := 1
			var totalXP int64
			if xp != nil {
				level = xp.Level
				totalXP = xp.TotalXP
			}

			bio := "Belum diatur. Gunakan `/edit-profile` untuk mengisi bio."
			favAnime, favChar, title := "-", "-", "-"
			if prof != nil {
				if prof.Bio != "" {
					bio = prof.Bio
				}
				if prof.FavoriteAnime != "" {
					favAnime = prof.FavoriteAnime
				}
				if prof.FavoriteCharacter != "" {
					favChar = prof.FavoriteCharacter
				}
				if prof.EquippedTitle != "" {
					title = prof.EquippedTitle
				}
			}

			embed := ui.NewEmbed("Profil — "+target.Username, bio)
			embed.Thumbnail = &discordgo.MessageEmbedThumbnail{URL: target.AvatarURL("256")}
			embed.Fields = []*discordgo.MessageEmbedField{
				{Name: "Title", Value: title, Inline: true},
				{Name: "Level", Value: fmt.Sprintf("**%d** (`%d XP`)", level, totalXP), Inline: true},
				{Name: "Astra Coins", Value: fmt.Sprintf("`%d AC`", balance), Inline: true},
				{Name: "Reputation", Value: fmt.Sprintf("`%d`", rep), Inline: true},
				{Name: "Favorite Anime", Value: favAnime, Inline: true},
				{Name: "Favorite Character", Value: favChar, Inline: true},
			}

			return bot.RespondEmbed(s, i, embed, false)
		},
	}
}

func (m *Module) editProfileCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "edit-profile",
			Description: "Ubah bio, anime favorit, atau karakter favorit Anda di server ini",
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionString, Name: "bio", Description: "Bio singkat (maks. 250 karakter)", Required: false},
				{Type: discordgo.ApplicationCommandOptionString, Name: "favorite_anime", Description: "Anime favorit Anda", Required: false},
				{Type: discordgo.ApplicationCommandOptionString, Name: "favorite_character", Description: "Karakter favorit Anda", Required: false},
			},
		},
		Cooldown: 5 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			args := optionMap(i.ApplicationCommandData().Options)
			if len(args) == 0 {
				return bot.RespondError(s, i, "Tidak Ada Perubahan", "Isi minimal satu opsi (`bio`, `favorite_anime`, atau `favorite_character`).")
			}

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			prof, err := m.profileRepo.Get(ctx, i.GuildID, i.Member.User.ID)
			if err != nil {
				return err
			}
			if prof == nil {
				prof = &models.SocialProfile{
					GuildID: i.GuildID,
					UserID:  i.Member.User.ID,
				}
			}

			if opt, ok := args["bio"]; ok {
				bio := opt.StringValue()
				if len(bio) > 250 {
					bio = bio[:250]
				}
				prof.Bio = bio
			}
			if opt, ok := args["favorite_anime"]; ok {
				prof.FavoriteAnime = opt.StringValue()
			}
			if opt, ok := args["favorite_character"]; ok {
				prof.FavoriteCharacter = opt.StringValue()
			}

			if err := m.profileRepo.Upsert(ctx, guildName(s, i.GuildID), prof); err != nil {
				return err
			}

			return bot.RespondEmbed(s, i, ui.NewSuccessEmbed("Profil Diperbarui", "Perubahan profil server Anda telah disimpan."), true)
		},
	}
}

func (m *Module) birthdayCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "birthday",
			Description: "Atur atau lihat tanggal ulang tahun Anda di profil server",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionSubCommand,
					Name:        "set",
					Description: "Simpan tanggal ulang tahun (format YYYY-MM-DD)",
					Options: []*discordgo.ApplicationCommandOption{
						{Type: discordgo.ApplicationCommandOptionString, Name: "date", Description: "Tanggal lahir (contoh: 2002-08-17)", Required: true},
					},
				},
				{
					Type:        discordgo.ApplicationCommandOptionSubCommand,
					Name:        "profile",
					Description: "Lihat tanggal ulang tahun member",
					Options: []*discordgo.ApplicationCommandOption{
						{Type: discordgo.ApplicationCommandOptionUser, Name: "user", Description: "Member target", Required: false},
					},
				},
			},
		},
		Cooldown: 4 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			sub := i.ApplicationCommandData().Options[0]
			if err := bot.Defer(s, i, sub.Name == "set"); err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			defer cancel()

			if sub.Name == "set" {
				rawDate := optionMap(sub.Options)["date"].StringValue()
				parsed, err := time.Parse("2006-01-02", rawDate)
				if err != nil {
					return bot.RespondError(s, i, "Format Tanggal Salah", "Gunakan format `YYYY-MM-DD`, contoh: `2002-08-17`.")
				}

				prof, err := m.profileRepo.Get(ctx, i.GuildID, i.Member.User.ID)
				if err != nil {
					return err
				}
				if prof == nil {
					prof = &models.SocialProfile{GuildID: i.GuildID, UserID: i.Member.User.ID}
				}
				prof.Birthday = &parsed

				if err := m.profileRepo.Upsert(ctx, guildName(s, i.GuildID), prof); err != nil {
					return err
				}
				return bot.RespondEmbed(s, i, ui.NewSuccessEmbed("Birthday Disimpan", fmt.Sprintf("Ulang tahun Anda diatur ke **%s**.", parsed.Format("02 January 2006"))), true)
			}

			target := i.Member.User
			if opt, ok := optionMap(sub.Options)["user"]; ok {
				target = opt.UserValue(s)
			}
			prof, err := m.profileRepo.Get(ctx, i.GuildID, target.ID)
			if err != nil {
				return err
			}
			if prof == nil || prof.Birthday == nil {
				return bot.RespondEmbed(s, i, ui.NewInfoEmbed("Birthday", fmt.Sprintf("<@%s> belum mengatur tanggal ulang tahun.", target.ID)), true)
			}
			return bot.RespondEmbed(s, i, ui.NewInfoEmbed("Birthday — "+target.Username, fmt.Sprintf("Tanggal ulang tahun: **%s**", prof.Birthday.Format("02 January"))), false)
		},
	}
}
