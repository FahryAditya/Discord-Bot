package community

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"

	"discord-bot/internal/bot"
	"discord-bot/internal/commands"
	"discord-bot/internal/database/models"
	"discord-bot/internal/middleware"
	"discord-bot/internal/ui"
)

const reactionRolePrefix = "rr:"

func (m *Module) reactionRoleCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "reactionrole",
			Description: "Buat tombol self-assign role di channel",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionRole,
					Name:        "role",
					Description: "Role yang akan diberikan/dicabut",
					Required:    true,
				},
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "label",
					Description: "Teks pada tombol role",
					Required:    true,
				},
				{
					Type:        discordgo.ApplicationCommandOptionChannel,
					Name:        "channel",
					Description: "Channel tujuan panel role (default: channel saat ini)",
					Required:    false,
				},
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "description",
					Description: "Deskripsi panel role",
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
			role := args["role"].RoleValue(s, i.GuildID)
			label := args["label"].StringValue()

			channelID := i.ChannelID
			if chOpt, ok := args["channel"]; ok {
				channelID = chOpt.ChannelValue(s).ID
			}

			desc := fmt.Sprintf("Klik tombol di bawah untuk mengambil atau melepas role <@&%s>.", role.ID)
			if dOpt, ok := args["description"]; ok && dOpt.StringValue() != "" {
				desc = dOpt.StringValue()
			}

			panelEmbed := ui.NewEmbed("Self-Assign Role", desc)
			msg, err := s.ChannelMessageSendComplex(channelID, &discordgo.MessageSend{
				Embeds: []*discordgo.MessageEmbed{panelEmbed},
				Components: []discordgo.MessageComponent{
					discordgo.ActionsRow{
						Components: []discordgo.MessageComponent{
							discordgo.Button{
								Label:    label,
								Style:    discordgo.PrimaryButton,
								CustomID: reactionRolePrefix + role.ID,
							},
						},
					},
				},
			})
			if err != nil {
				return err
			}

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			rr := &models.ReactionRole{
				GuildID:   i.GuildID,
				ChannelID: channelID,
				MessageID: msg.ID,
				RoleID:    role.ID,
				Label:     label,
			}
			if err := m.repo.UpsertReactionRole(ctx, guildName(s, i.GuildID), rr); err != nil {
				return err
			}

			return bot.RespondEmbed(s, i, ui.NewSuccessEmbed("Reaction Role Dibuat", fmt.Sprintf("Panel role <@&%s> dikirim ke <#%s>.", role.ID, channelID)), true)
		},
	}
}

// HandleComponent handles button clicks for reaction roles (prefix "rr:<roleID>").
func (m *Module) HandleComponent(s *discordgo.Session, i *discordgo.InteractionCreate) bool {
	customID := i.MessageComponentData().CustomID
	if !strings.HasPrefix(customID, reactionRolePrefix) {
		return false
	}

	roleID := strings.TrimPrefix(customID, reactionRolePrefix)
	if i.Member == nil || roleID == "" {
		return true
	}

	hasRole := false
	for _, r := range i.Member.Roles {
		if r == roleID {
			hasRole = true
			break
		}
	}

	var actionErr error
	var title, msg string
	if hasRole {
		actionErr = s.GuildMemberRoleRemove(i.GuildID, i.Member.User.ID, roleID)
		title = "Role Dilepas"
		msg = fmt.Sprintf("Role <@&%s> telah dilepas dari profil Anda.", roleID)
	} else {
		actionErr = s.GuildMemberRoleAdd(i.GuildID, i.Member.User.ID, roleID)
		title = "Role Ditambahkan"
		msg = fmt.Sprintf("Role <@&%s> telah ditambahkan ke profil Anda.", roleID)
	}

	if actionErr != nil {
		m.logger.Error().Err(actionErr).Str("role_id", roleID).Msg("failed to toggle reaction role")
		_ = bot.RespondError(s, i, "Gagal Mengubah Role", "Pastikan posisi role bot lebih tinggi dari role target.")
		return true
	}

	_ = bot.RespondEmbed(s, i, ui.NewSuccessEmbed(title, msg), true)
	return true
}
