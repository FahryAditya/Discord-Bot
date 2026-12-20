package middleware

import (
	"runtime/debug"

	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog"

	"discord-bot/internal/ui"
)

// Recover wraps an interaction handler to catch panics without crashing the bot.
func Recover(logger zerolog.Logger, commandName string, s *discordgo.Session, i *discordgo.InteractionCreate, fn func()) {
	defer func() {
		if r := recover(); r != nil {
			logger.Error().
				Str("command", commandName).
				Interface("panic", r).
				Bytes("stack", debug.Stack()).
				Msg("recovered from panic in command handler")

			_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Flags: discordgo.MessageFlagsEphemeral,
					Embeds: []*discordgo.MessageEmbed{
						ui.NewErrorEmbed("Terjadi Kesalahan", "Maaf, terjadi kesalahan internal saat menjalankan perintah ini."),
					},
				},
			})
		}
	}()

	fn()
}
