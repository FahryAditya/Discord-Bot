package community

import (
	"fmt"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"

	"discord-bot/internal/bot"
	"discord-bot/internal/commands"
	"discord-bot/internal/middleware"
	"discord-bot/internal/ui"
)

func (m *Module) rulesCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "rules",
			Description: "Kirim panel peraturan komunitas anime",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionChannel,
					Name:        "channel",
					Description: "Channel tujuan (default: channel saat ini)",
					Required:    false,
				},
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "custom",
					Description: "Isi peraturan custom (pisahkan baris dengan |)",
					Required:    false,
				},
			},
		},
		Cooldown: 5 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			if !middleware.RequirePermission(s, i, discordgo.PermissionManageGuild, "Manage Server") {
				return nil
			}

			args := optionMap(i.ApplicationCommandData().Options)
			channelID := i.ChannelID
			if chOpt, ok := args["channel"]; ok {
				channelID = chOpt.ChannelValue(s).ID
			}

			body := strings.Join([]string{
				"1. Hormati sesama anggota dan hindari ujaran kebencian.",
				"2. Dilarang spam, promosi tanpa izin, atau menyebarkan tautan phishing.",
				"3. Gunakan tag spoiler untuk membahas episode/chapter terbaru.",
				"4. Ikuti topik masing-masing channel dan patuhi arahan moderator.",
			}, "\n")

			if cOpt, ok := args["custom"]; ok && cOpt.StringValue() != "" {
				body = strings.ReplaceAll(cOpt.StringValue(), "|", "\n")
			}

			embed := ui.NewEmbed("Peraturan Komunitas — "+guildName(s, i.GuildID), body)
			if _, err := s.ChannelMessageSendEmbed(channelID, embed); err != nil {
				return err
			}

			return bot.RespondEmbed(s, i, ui.NewSuccessEmbed("Peraturan Dikirim", fmt.Sprintf("Panel peraturan dikirim ke <#%s>.", channelID)), true)
		},
	}
}

func (m *Module) announcementCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "announcement",
			Description: "Kirim pengumuman resmi server dengan tema Dark Blue",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "title",
					Description: "Judul pengumuman",
					Required:    true,
				},
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "message",
					Description: "Isi pengumuman",
					Required:    true,
				},
				{
					Type:        discordgo.ApplicationCommandOptionChannel,
					Name:        "channel",
					Description: "Channel tujuan (default: channel saat ini)",
					Required:    false,
				},
				{
					Type:        discordgo.ApplicationCommandOptionRole,
					Name:        "mention_role",
					Description: "Role yang akan di-mention (opsional)",
					Required:    false,
				},
			},
		},
		Cooldown: 5 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			if !middleware.RequirePermission(s, i, discordgo.PermissionManageGuild, "Manage Server") {
				return nil
			}

			args := optionMap(i.ApplicationCommandData().Options)
			title := args["title"].StringValue()
			msg := args["message"].StringValue()

			channelID := i.ChannelID
			if chOpt, ok := args["channel"]; ok {
				channelID = chOpt.ChannelValue(s).ID
			}

			var content string
			if roleOpt, ok := args["mention_role"]; ok {
				role := roleOpt.RoleValue(s, i.GuildID)
				content = fmt.Sprintf("<@&%s>", role.ID)
			}

			embed := ui.NewEmbed(title, msg)
			embed.Author = &discordgo.MessageEmbedAuthor{
				Name:    i.Member.User.Username,
				IconURL: i.Member.User.AvatarURL("128"),
			}

			if _, err := s.ChannelMessageSendComplex(channelID, &discordgo.MessageSend{
				Content: content,
				Embeds:  []*discordgo.MessageEmbed{embed},
			}); err != nil {
				return err
			}

			return bot.RespondEmbed(s, i, ui.NewSuccessEmbed("Pengumuman Terkirim", fmt.Sprintf("Pengumuman dikirim ke <#%s>.", channelID)), true)
		},
	}
}

func (m *Module) serverInfoCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "serverinfo",
			Description: "Tampilkan informasi lengkap server saat ini",
		},
		Cooldown: 5 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			g, err := s.Guild(i.GuildID)
			if err != nil {
				return err
			}

			createdAt, _ := discordgo.SnowflakeTimestamp(g.ID)
			embed := ui.NewEmbed(g.Name, "Informasi Server Komunitas")
			if g.IconURL("256") != "" {
				embed.Thumbnail = &discordgo.MessageEmbedThumbnail{URL: g.IconURL("256")}
			}
			embed.Fields = []*discordgo.MessageEmbedField{
				{Name: "Server ID", Value: fmt.Sprintf("`%s`", g.ID), Inline: true},
				{Name: "Owner", Value: fmt.Sprintf("<@%s>", g.OwnerID), Inline: true},
				{Name: "Boost Tier", Value: fmt.Sprintf("Tier %d (%d boosts)", g.PremiumTier, g.PremiumSubscriptionCount), Inline: true},
				{Name: "Roles", Value: fmt.Sprintf("%d", len(g.Roles)), Inline: true},
				{Name: "Dibuat Pada", Value: fmt.Sprintf("<t:%d:D>", createdAt.Unix()), Inline: true},
			}

			return bot.RespondEmbed(s, i, embed, false)
		},
	}
}

func (m *Module) memberInfoCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "memberinfo",
			Description: "Tampilkan informasi profil member",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionUser,
					Name:        "user",
					Description: "Member yang ingin dilihat (default: diri sendiri)",
					Required:    false,
				},
			},
		},
		Cooldown: 5 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			targetUser := i.Member.User
			if opt, ok := optionMap(i.ApplicationCommandData().Options)["user"]; ok {
				targetUser = opt.UserValue(s)
			}

			member, err := s.GuildMember(i.GuildID, targetUser.ID)
			if err != nil {
				return err
			}

			createdAt, _ := discordgo.SnowflakeTimestamp(targetUser.ID)
			roleMentions := make([]string, 0, len(member.Roles))
			for _, rID := range member.Roles {
				roleMentions = append(roleMentions, fmt.Sprintf("<@&%s>", rID))
			}
			rolesText := "Tidak ada"
			if len(roleMentions) > 0 {
				rolesText = strings.Join(roleMentions, " ")
			}

			embed := ui.NewEmbed("Profil Member — "+targetUser.Username, fmt.Sprintf("<@%s>", targetUser.ID))
			embed.Thumbnail = &discordgo.MessageEmbedThumbnail{URL: targetUser.AvatarURL("256")}
			embed.Fields = []*discordgo.MessageEmbedField{
				{Name: "User ID", Value: fmt.Sprintf("`%s`", targetUser.ID), Inline: true},
				{Name: "Akun Dibuat", Value: fmt.Sprintf("<t:%d:D>", createdAt.Unix()), Inline: true},
				{Name: "Bergabung", Value: fmt.Sprintf("<t:%d:R>", member.JoinedAt.Unix()), Inline: true},
				{Name: fmt.Sprintf("Roles (%d)", len(member.Roles)), Value: rolesText, Inline: false},
			}

			return bot.RespondEmbed(s, i, embed, false)
		},
	}
}
