package community

import (
	"context"
	"fmt"
	"time"

	"github.com/bwmarrin/discordgo"

	"discord-bot/internal/bot"
	"discord-bot/internal/commands"
	"discord-bot/internal/database/models"
	"discord-bot/internal/database/repositories"
	"discord-bot/internal/middleware"
	"discord-bot/internal/ui"
)

func (m *Module) welcomeCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "welcome",
			Description: "Kelola pesan welcome & goodbye server",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionSubCommand,
					Name:        "setup",
					Description: "Atur channel dan pesan welcome",
					Options: []*discordgo.ApplicationCommandOption{
						{
							Type:        discordgo.ApplicationCommandOptionChannel,
							Name:        "channel",
							Description: "Channel tujuan pesan welcome",
							Required:    true,
						},
						{
							Type:        discordgo.ApplicationCommandOptionString,
							Name:        "message",
							Description: "Pesan welcome (placeholder: {user}, {username}, {server})",
							Required:    false,
						},
						{
							Type:        discordgo.ApplicationCommandOptionBoolean,
							Name:        "enabled",
							Description: "Aktifkan welcome message (default: true)",
							Required:    false,
						},
					},
				},
				{
					Type:        discordgo.ApplicationCommandOptionSubCommand,
					Name:        "goodbye",
					Description: "Atur channel dan pesan goodbye",
					Options: []*discordgo.ApplicationCommandOption{
						{
							Type:        discordgo.ApplicationCommandOptionChannel,
							Name:        "channel",
							Description: "Channel tujuan pesan goodbye",
							Required:    true,
						},
						{
							Type:        discordgo.ApplicationCommandOptionString,
							Name:        "message",
							Description: "Pesan goodbye (placeholder: {username}, {server})",
							Required:    false,
						},
						{
							Type:        discordgo.ApplicationCommandOptionBoolean,
							Name:        "enabled",
							Description: "Aktifkan goodbye message (default: true)",
							Required:    false,
						},
					},
				},
				{
					Type:        discordgo.ApplicationCommandOptionSubCommand,
					Name:        "test",
					Description: "Uji tampilan welcome embed di channel saat ini",
				},
			},
		},
		Cooldown: 5 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			if !middleware.RequirePermission(s, i, discordgo.PermissionManageGuild, "Manage Server") {
				return nil
			}

			sub := i.ApplicationCommandData().Options[0]
			if err := bot.Defer(s, i, sub.Name != "test"); err != nil {
				return err
			}
			switch sub.Name {
			case "setup":
				return m.handleWelcomeSetup(s, i, sub.Options)
			case "goodbye":
				return m.handleGoodbyeSetup(s, i, sub.Options)
			case "test":
				return m.handleWelcomeTest(s, i)
			}
			return nil
		},
	}
}

func (m *Module) handleWelcomeSetup(s *discordgo.Session, i *discordgo.InteractionCreate, opts []*discordgo.ApplicationCommandInteractionDataOption) error {
	args := optionMap(opts)
	ch := args["channel"].ChannelValue(s)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	ws, err := m.repo.GetWelcomeSettings(ctx, i.GuildID)
	if err != nil {
		return err
	}
	if ws == nil {
		ws = &models.WelcomeSetting{
			GuildID: i.GuildID,
			Message: "Selamat datang, {user} di **{server}**!",
		}
	}

	ws.ChannelID = ch.ID
	ws.Enabled = true
	if opt, ok := args["enabled"]; ok {
		ws.Enabled = opt.BoolValue()
	}
	if opt, ok := args["message"]; ok && opt.StringValue() != "" {
		ws.Message = opt.StringValue()
	}

	if err := m.repo.UpsertWelcomeSettings(ctx, guildName(s, i.GuildID), ws); err != nil {
		return err
	}

	status := "Aktif"
	if !ws.Enabled {
		status = "Nonaktif"
	}

	embed := ui.NewSuccessEmbed("Welcome Disimpan", fmt.Sprintf("Channel: <#%s>\nStatus: **%s**\nPesan: %s", ws.ChannelID, status, ws.Message))
	return bot.RespondEmbed(s, i, embed, true)
}

func (m *Module) handleGoodbyeSetup(s *discordgo.Session, i *discordgo.InteractionCreate, opts []*discordgo.ApplicationCommandInteractionDataOption) error {
	args := optionMap(opts)
	ch := args["channel"].ChannelValue(s)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	ws, err := m.repo.GetWelcomeSettings(ctx, i.GuildID)
	if err != nil {
		return err
	}
	if ws == nil {
		ws = &models.WelcomeSetting{
			GuildID:        i.GuildID,
			GoodbyeMessage: "Sampai jumpa, **{username}**.",
		}
	}

	ws.GoodbyeChannelID = ch.ID
	ws.GoodbyeEnabled = true
	if opt, ok := args["enabled"]; ok {
		ws.GoodbyeEnabled = opt.BoolValue()
	}
	if opt, ok := args["message"]; ok && opt.StringValue() != "" {
		ws.GoodbyeMessage = opt.StringValue()
	}

	if err := m.repo.UpsertWelcomeSettings(ctx, guildName(s, i.GuildID), ws); err != nil {
		return err
	}

	embed := ui.NewSuccessEmbed("Goodbye Disimpan", fmt.Sprintf("Channel: <#%s>\nPesan: %s", ws.GoodbyeChannelID, ws.GoodbyeMessage))
	return bot.RespondEmbed(s, i, embed, true)
}

func (m *Module) handleWelcomeTest(s *discordgo.Session, i *discordgo.InteractionCreate) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tmpl := "Selamat datang, {user} di **{server}**!"
	ws, err := m.repo.GetWelcomeSettings(ctx, i.GuildID)
	if err == nil && ws != nil && ws.Message != "" {
		tmpl = ws.Message
	}

	user := i.Member.User
	var memberCount int
	if g, err := s.State.Guild(i.GuildID); err == nil && g != nil {
		memberCount = g.MemberCount
	}
	embed := BuildWelcomeEmbed(user, guildName(s, i.GuildID), tmpl, i.Member.JoinedAt, memberCount)
	return bot.RespondEmbed(s, i, embed, false)
}

func (m *Module) autoroleCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "autorole",
			Description: "Atur role otomatis untuk member baru",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionRole,
					Name:        "role",
					Description: "Role yang diberikan saat bergabung (kosongkan untuk menonaktifkan)",
					Required:    false,
				},
			},
		},
		Cooldown: 5 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			if !middleware.RequirePermission(s, i, discordgo.PermissionManageRoles, "Manage Roles") {
				return nil
			}

			args := optionMap(i.ApplicationCommandData().Options)

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			ws, err := m.repo.GetWelcomeSettings(ctx, i.GuildID)
			if err != nil {
				return err
			}
			if ws == nil {
				ws = &models.WelcomeSetting{GuildID: i.GuildID}
			}

			var desc string
			if opt, ok := args["role"]; ok {
				role := opt.RoleValue(s, i.GuildID)
				ws.AutoroleID = role.ID
				desc = fmt.Sprintf("Autorole diatur ke <@&%s>.", role.ID)
			} else {
				ws.AutoroleID = ""
				desc = "Autorole dinonaktifkan."
			}

			if err := m.repo.UpsertWelcomeSettings(ctx, guildName(s, i.GuildID), ws); err != nil {
				if err == repositories.ErrDatabaseUnavailable {
					return err
				}
				return err
			}

			return bot.RespondEmbed(s, i, ui.NewSuccessEmbed("Autorole Diperbarui", desc), true)
		},
	}
}
