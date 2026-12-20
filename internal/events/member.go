package events

import (
	"context"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog"

	"discord-bot/internal/database/models"
	"discord-bot/internal/database/repositories"
	"discord-bot/internal/modules/community"
	"discord-bot/internal/modules/moderation"
)

// NewMemberAddHandler handles welcome embeds, autorole assignment, and anti-raid detection.
func NewMemberAddHandler(
	communityRepo *repositories.CommunityRepository,
	modModule *moderation.Module,
	logger zerolog.Logger,
) func(s *discordgo.Session, m *discordgo.GuildMemberAdd) {
	return func(s *discordgo.Session, m *discordgo.GuildMemberAdd) {
		if m.User == nil || m.User.Bot {
			return
		}

		if modModule != nil && modModule.Security().CheckRaid(m.GuildID) {
			logger.Warn().Str("guild_id", m.GuildID).Msg("anti-raid threshold triggered")
			modModule.RecordAndNotify(s, m.GuildID, "ANTI_RAID", m.User.ID, "SYSTEM",
				"Lonjakan member bergabung terdeteksi dalam waktu singkat.", nil)
		}

		var ws *models.WelcomeSetting
		if communityRepo != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			loaded, err := communityRepo.GetWelcomeSettings(ctx, m.GuildID)
			if err == nil {
				ws = loaded
			}
		}

		if ws != nil && ws.AutoroleID != "" {
			if err := s.GuildMemberRoleAdd(m.GuildID, m.User.ID, ws.AutoroleID); err != nil {
				logger.Warn().Err(err).Str("guild_id", m.GuildID).Str("role_id", ws.AutoroleID).Msg("failed to assign autorole")
			}
		}

		serverName := "Server"
		var memberCount int
		var systemChannelID string
		if g, err := s.State.Guild(m.GuildID); err == nil && g != nil {
			serverName = g.Name
			memberCount = g.MemberCount
			systemChannelID = g.SystemChannelID
		} else if g, err := s.Guild(m.GuildID); err == nil && g != nil {
			serverName = g.Name
			memberCount = g.ApproximateMemberCount
			systemChannelID = g.SystemChannelID
		}

		var targetChannelID, tmpl string
		if ws != nil {
			if ws.Enabled && ws.ChannelID != "" {
				targetChannelID = ws.ChannelID
				tmpl = ws.Message
			}
		} else if systemChannelID != "" {
			// Auto-welcome fallback to the server's System Channel if /welcome setup has not been run yet.
			targetChannelID = systemChannelID
		}

		if targetChannelID == "" {
			return
		}

		embed := community.BuildWelcomeEmbed(m.User, serverName, tmpl, m.JoinedAt, memberCount)
		if _, err := s.ChannelMessageSendEmbed(targetChannelID, embed); err != nil {
			logger.Warn().Err(err).Str("channel_id", targetChannelID).Msg("failed to send welcome embed")
		}
	}
}

// NewMemberRemoveHandler sends a goodbye embed when configured for the guild.
func NewMemberRemoveHandler(communityRepo *repositories.CommunityRepository, logger zerolog.Logger) func(s *discordgo.Session, m *discordgo.GuildMemberRemove) {
	return func(s *discordgo.Session, m *discordgo.GuildMemberRemove) {
		if m.User == nil || m.User.Bot || communityRepo == nil {
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		ws, err := communityRepo.GetWelcomeSettings(ctx, m.GuildID)
		if err != nil || ws == nil || !ws.GoodbyeEnabled || ws.GoodbyeChannelID == "" {
			return
		}

		serverName := "Server"
		if g, err := s.State.Guild(m.GuildID); err == nil && g != nil {
			serverName = g.Name
		}

		embed := community.BuildGoodbyeEmbed(m.User, serverName, ws.GoodbyeMessage)
		if _, err := s.ChannelMessageSendEmbed(ws.GoodbyeChannelID, embed); err != nil {
			logger.Warn().Err(err).Str("channel_id", ws.GoodbyeChannelID).Msg("failed to send goodbye embed")
		}
	}
}
