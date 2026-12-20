package pet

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
	"discord-bot/internal/modules/social/economy"
	"discord-bot/internal/ui"
)

// Command returns the /pet slash command for Discord.
func Command(svc *Service) commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "pet",
			Description: "Pelihara Rakun virtual Anda di server ini",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionSubCommand,
					Name:        "adopt",
					Description: "Adopsi Rakun pertama Anda (gratis)",
					Options: []*discordgo.ApplicationCommandOption{
						{Type: discordgo.ApplicationCommandOptionString, Name: "name", Description: "Nama Rakun (maks. 24 karakter)", Required: false},
					},
				},
				{Type: discordgo.ApplicationCommandOptionSubCommand, Name: "status", Description: "Lihat status dan mood Rakun Anda"},
				{Type: discordgo.ApplicationCommandOptionSubCommand, Name: "feed", Description: "Beri makan Rakun (-20 AC)"},
				{Type: discordgo.ApplicationCommandOptionSubCommand, Name: "play", Description: "Ajak main Rakun (-20 Energi)"},
				{Type: discordgo.ApplicationCommandOptionSubCommand, Name: "sleep", Description: "Istirahatkan Rakun (+50 Energi)"},
				{Type: discordgo.ApplicationCommandOptionSubCommand, Name: "scavenge", Description: "Kirim Rakun berburu koin (+15-45 AC)"},
				{
					Type:        discordgo.ApplicationCommandOptionSubCommand,
					Name:        "rename",
					Description: "Ganti nama Rakun Anda",
					Options: []*discordgo.ApplicationCommandOption{
						{Type: discordgo.ApplicationCommandOptionString, Name: "name", Description: "Nama baru Rakun", Required: true},
					},
				},
				{Type: discordgo.ApplicationCommandOptionSubCommand, Name: "leaderboard", Description: "Lihat top 10 Rakun tertinggi di server"},
			},
		},
		Cooldown: 3 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			sub := i.ApplicationCommandData().Options[0]
			if err := bot.Defer(s, i, false); err != nil {
				return err
			}

			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()

			userID := i.Member.User.ID
			gName := "Server"
			if g, err := s.State.Guild(i.GuildID); err == nil && g != nil {
				gName = g.Name
			}

			switch sub.Name {
			case "adopt":
				name := DefaultPetName
				if len(sub.Options) > 0 {
					name = sub.Options[0].StringValue()
				}
				p, err := svc.Adopt(ctx, i.GuildID, gName, userID, name)
				if err != nil {
					if errors.Is(err, ErrAlreadyPet) {
						return bot.RespondError(s, i, "Sudah Punya Rakun", "Anda sudah mengadopsi Rakun di server ini! Gunakan `/pet status`.")
					}
					return err
				}
				return bot.RespondEmbed(s, i, buildPetEmbed(p, "Rakun Diadopsi!"), false)

			case "status":
				p, err := svc.Status(ctx, i.GuildID, userID)
				if err != nil {
					return handlePetErr(s, i, err)
				}
				return bot.RespondEmbed(s, i, buildPetEmbed(p, "Status Rakun"), false)

			case "feed":
				p, lvlUp, err := svc.Feed(ctx, i.GuildID, gName, userID)
				if err != nil {
					return handlePetErr(s, i, err)
				}
				title := fmt.Sprintf("%s Kenyang! (-%d AC)", p.Name, FeedCostAC)
				if lvlUp {
					title += fmt.Sprintf(" · Level Up ke Lv %d!", p.Level)
				}
				return bot.RespondEmbed(s, i, buildPetEmbed(p, title), false)

			case "play":
				p, lvlUp, err := svc.Play(ctx, i.GuildID, userID)
				if err != nil {
					return handlePetErr(s, i, err)
				}
				title := fmt.Sprintf("Bermain dengan %s!", p.Name)
				if lvlUp {
					title += fmt.Sprintf(" · Level Up ke Lv %d!", p.Level)
				}
				return bot.RespondEmbed(s, i, buildPetEmbed(p, title), false)

			case "sleep":
				p, err := svc.Sleep(ctx, i.GuildID, userID)
				if err != nil {
					return handlePetErr(s, i, err)
				}
				return bot.RespondEmbed(s, i, buildPetEmbed(p, fmt.Sprintf("%s Beristirahat (+50 Energi)", p.Name)), false)

			case "scavenge":
				p, reward, lvlUp, err := svc.Scavenge(ctx, i.GuildID, gName, userID)
				if err != nil {
					return handlePetErr(s, i, err)
				}
				title := fmt.Sprintf("%s Menemukan +%d AC!", p.Name, reward)
				if lvlUp {
					title += fmt.Sprintf(" · Level Up ke Lv %d!", p.Level)
				}
				return bot.RespondEmbed(s, i, buildPetEmbed(p, title), false)

			case "rename":
				newName := sub.Options[0].StringValue()
				p, err := svc.Rename(ctx, i.GuildID, userID, newName)
				if err != nil {
					return handlePetErr(s, i, err)
				}
				return bot.RespondEmbed(s, i, ui.NewSuccessEmbed("Nama Diperbarui", fmt.Sprintf("Nama Rakun Anda sekarang **%s**.", p.Name)), false)

			case "leaderboard":
				rows, err := svc.Leaderboard(ctx, i.GuildID, 10)
				if err != nil {
					return err
				}
				if len(rows) == 0 {
					return bot.RespondEmbed(s, i, ui.NewInfoEmbed("Rakun Leaderboard", "Belum ada Rakun di server ini. Adopsi dengan `/pet adopt`!"), false)
				}
				lines := make([]string, 0, len(rows))
				for idx, r := range rows {
					lines = append(lines, fmt.Sprintf("**#%d** **%s** (<@%s>) — %s · Lv **%d** (`%d XP`)", idx+1, r.Name, r.UserID, StageName(r.Level), r.Level, r.XP))
				}
				return bot.RespondEmbed(s, i, ui.NewEmbed("Rakun Leaderboard", strings.Join(lines, "\n")), false)
			}
			return nil
		},
	}
}

func buildPetEmbed(p *models.UserPet, title string) *discordgo.MessageEmbed {
	embed := ui.NewEmbed(title, fmt.Sprintf("**%s** — *%s* (Mood: **%s**)", p.Name, StageName(p.Level), MoodLabel(p.Hunger, p.Happiness, p.Energy)))
	embed.Fields = []*discordgo.MessageEmbedField{
		{Name: "Level", Value: fmt.Sprintf("**%d** (`%d/%d XP`)", p.Level, p.XP, PetXPRequired(p.Level)), Inline: true},
		{Name: "Hunger", Value: fmt.Sprintf("`%d/100`", p.Hunger), Inline: true},
		{Name: "Happiness", Value: fmt.Sprintf("`%d/100`", p.Happiness), Inline: true},
		{Name: "Energy", Value: fmt.Sprintf("`%d/100`", p.Energy), Inline: true},
	}
	return embed
}

func handlePetErr(s *discordgo.Session, i *discordgo.InteractionCreate, err error) error {
	var cdErr CooldownError
	switch {
	case errors.Is(err, ErrNoPet):
		return bot.RespondError(s, i, "Belum Punya Rakun", "Adopsi Rakun dulu dengan `/pet adopt`.")
	case errors.Is(err, ErrNotEnoughEgy):
		return bot.RespondError(s, i, "Rakun Lelah", "Energi Rakun tidak cukup! Gunakan `/pet sleep` dulu.")
	case errors.Is(err, economy.ErrInsufficientFunds):
		return bot.RespondError(s, i, "Saldo Tidak Cukup", fmt.Sprintf("Butuh **%d AC** untuk memberi makan Rakun.", FeedCostAC))
	case errors.As(err, &cdErr):
		return bot.RespondEmbed(s, i, ui.NewInfoEmbed("Cooldown Aktif", fmt.Sprintf("Rakun sedang istirahat, %s.", cdErr.Error())), true)
	default:
		return err
	}
}
