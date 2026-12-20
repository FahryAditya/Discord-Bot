package events

import (
	"fmt"

	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog"

	"discord-bot/internal/modules/moderation"
	"discord-bot/internal/modules/social"
)

// NewMessageHandler runs anti-phishing, anti-spam, and Social XP evaluation on guild messages.
func NewMessageHandler(modModule *moderation.Module, socialMod *social.Module, logger zerolog.Logger) func(s *discordgo.Session, m *discordgo.MessageCreate) {
	return func(s *discordgo.Session, m *discordgo.MessageCreate) {
		if m.Author == nil || m.Author.Bot || m.GuildID == "" {
			return
		}

		if modModule != nil {
			guard := modModule.Security()

			if isPhishing, pattern := guard.CheckPhishing(m.Content); isPhishing {
				if err := s.ChannelMessageDelete(m.ChannelID, m.ID); err != nil {
					logger.Warn().Err(err).Str("message_id", m.ID).Msg("failed to delete phishing message")
				}
				modModule.RecordAndNotify(s, m.GuildID, "ANTI_PHISHING", m.Author.ID, "SYSTEM",
					fmt.Sprintf("Pesan berisi indikasi tautan phishing (`%s`) dihapus otomatis.", pattern),
					map[string]any{"channel_id": m.ChannelID, "pattern": pattern})
				return
			}

			if guard.CheckSpam(m.GuildID, m.Author.ID) {
				if err := s.ChannelMessageDelete(m.ChannelID, m.ID); err != nil {
					logger.Warn().Err(err).Str("message_id", m.ID).Msg("failed to delete spam message")
				}
				modModule.RecordAndNotify(s, m.GuildID, "ANTI_SPAM", m.Author.ID, "SYSTEM",
					"Pesan terdeteksi sebagai spam (melebihi batas kecepatan kirim).",
					map[string]any{"channel_id": m.ChannelID})
				return
			}
		}

		if socialMod != nil {
			socialMod.ProcessMessageXP(s, m)
		}
	}
}
