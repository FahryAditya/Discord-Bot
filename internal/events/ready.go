package events

import (
	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog"
)

// NewReadyHandler logs gateway connection details when the bot becomes ready.
func NewReadyHandler(logger zerolog.Logger) func(s *discordgo.Session, r *discordgo.Ready) {
	return func(s *discordgo.Session, r *discordgo.Ready) {
		logger.Info().
			Str("username", r.User.Username).
			Str("user_id", r.User.ID).
			Int("guilds", len(r.Guilds)).
			Msg("discord gateway ready")
	}
}
