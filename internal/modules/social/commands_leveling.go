package social

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"

	"discord-bot/internal/bot"
	"discord-bot/internal/commands"
	"discord-bot/internal/modules/social/leveling"
	"discord-bot/internal/ui"
)

func (m *Module) rankCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "rank",
			Description: "Lihat level dan progres XP Anda atau member lain di server ini",
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionUser, Name: "user", Description: "Member yang ingin dilihat", Required: false},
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

			xp, err := m.levelRepo.GetMemberXP(ctx, i.GuildID, target.ID)
			if err != nil {
				return err
			}

			var totalXP, validMsgs int64
			level := int64(1)
			if xp != nil {
				totalXP = xp.TotalXP
				validMsgs = xp.ValidMessages
				level = int64(xp.Level)
			}

			cur, req := leveling.Progress(totalXP)
			embed := ui.NewEmbed("Rank — "+target.Username, fmt.Sprintf("Progres level <@%s> di **%s**", target.ID, guildName(s, i.GuildID)))
			embed.Thumbnail = &discordgo.MessageEmbedThumbnail{URL: target.AvatarURL("256")}
			embed.Fields = []*discordgo.MessageEmbedField{
				{Name: "Level", Value: fmt.Sprintf("**%d**", level), Inline: true},
				{Name: "Progress XP", Value: fmt.Sprintf("`%d / %d`", cur, req), Inline: true},
				{Name: "Total XP", Value: fmt.Sprintf("`%d`", totalXP), Inline: true},
				{Name: "Pesan Valid", Value: fmt.Sprintf("`%d`", validMsgs), Inline: true},
			}

			return bot.RespondEmbed(s, i, embed, false)
		},
	}
}

func (m *Module) leaderboardCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "leaderboard",
			Description: "Lihat top 10 member berdasarkan XP di server ini",
		},
		Cooldown: 5 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			if err := bot.Defer(s, i, false); err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			defer cancel()

			rows, err := m.levelRepo.Leaderboard(ctx, i.GuildID, 10, 0)
			if err != nil {
				return err
			}
			if len(rows) == 0 {
				return bot.RespondEmbed(s, i, ui.NewInfoEmbed("Leaderboard XP", "Belum ada aktivitas XP tercatat di server ini."), false)
			}

			lines := make([]string, 0, len(rows))
			for idx, r := range rows {
				lines = append(lines, fmt.Sprintf("**#%d** <@%s> — Level **%d** (`%d XP`)", idx+1, r.UserID, r.Level, r.TotalXP))
			}

			embed := ui.NewEmbed("Leaderboard XP — "+guildName(s, i.GuildID), strings.Join(lines, "\n"))
			return bot.RespondEmbed(s, i, embed, false)
		},
	}
}
