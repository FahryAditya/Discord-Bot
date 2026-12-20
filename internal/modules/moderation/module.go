package moderation

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog"

	"discord-bot/internal/commands"
	"discord-bot/internal/database/models"
	"discord-bot/internal/database/repositories"
	"discord-bot/internal/ui"
)

// Module implements Phase 4 Moderation & Security commands and guards.
type Module struct {
	repo      *repositories.ModerationRepository
	guildRepo *repositories.GuildRepository
	security  *SecurityGuard
	logger    zerolog.Logger
}

// NewModule creates a Moderation Module.
func NewModule(repo *repositories.ModerationRepository, guildRepo *repositories.GuildRepository, logger zerolog.Logger) *Module {
	return &Module{
		repo:      repo,
		guildRepo: guildRepo,
		security:  NewSecurityGuard(),
		logger:    logger,
	}
}

// Commands returns all slash commands exposed by the Moderation module.
func (m *Module) Commands() []commands.Command {
	return []commands.Command{
		m.banCommand(),
		m.kickCommand(),
		m.timeoutCommand(),
		m.warnCommand(),
		m.warningsCommand(),
		m.purgeCommand(),
		m.modLogsCommand(),
	}
}

// Security returns the module's SecurityGuard for Gateway event handlers.
func (m *Module) Security() *SecurityGuard {
	return m.security
}

// RecordAndNotify persists a moderation log entry and forwards an embed to the guild's mod-log channel if configured.
func (m *Module) RecordAndNotify(s *discordgo.Session, guildID, action, targetID, moderatorID, reason string, meta map[string]any) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	gName := "Server"
	if g, err := s.State.Guild(guildID); err == nil && g != nil {
		gName = g.Name
	}

	rawMeta := json.RawMessage(`{}`)
	if len(meta) > 0 {
		if b, err := json.Marshal(meta); err == nil {
			rawMeta = b
		}
	}

	if m.repo != nil {
		err := m.repo.AddModLog(ctx, gName, &models.ModerationLog{
			GuildID:     guildID,
			Action:      action,
			TargetID:    targetID,
			ModeratorID: moderatorID,
			Reason:      reason,
			Metadata:    rawMeta,
		})
		if err != nil {
			m.logger.Warn().Err(err).Str("action", action).Msg("failed to persist moderation log")
		}
	}

	if m.guildRepo == nil {
		return
	}

	guildCfg, err := m.guildRepo.GetGuild(ctx, guildID)
	if err != nil || guildCfg == nil || guildCfg.ModLogChannelID == "" {
		return
	}

	embed := ui.NewEmbed("Moderation Log — "+action, "")
	embed.Color = ui.ColorNavy
	embed.Fields = []*discordgo.MessageEmbedField{
		{Name: "Target", Value: formatUserRef(targetID), Inline: true},
		{Name: "Moderator", Value: formatUserRef(moderatorID), Inline: true},
		{Name: "Alasan", Value: reason, Inline: false},
	}

	if _, err := s.ChannelMessageSendEmbed(guildCfg.ModLogChannelID, embed); err != nil {
		m.logger.Warn().Err(err).Str("channel_id", guildCfg.ModLogChannelID).Msg("failed to post mod-log embed")
	}
}

func formatUserRef(id string) string {
	if id == "" {
		return "-"
	}
	if id == "SYSTEM" {
		return "System (AutoMod)"
	}
	return fmt.Sprintf("<@%s> (`%s`)", id, id)
}
