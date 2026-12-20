package commands

import (
	"fmt"
	"time"

	"github.com/bwmarrin/discordgo"

	"discord-bot/internal/bot"
	"discord-bot/internal/ui"
)

// PingCommand returns the /ping slash command with Dark Blue embed output.
func PingCommand(startedAt time.Time) Command {
	return Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "ping",
			Description: "Cek status bot, latency WebSocket, dan uptime",
		},
		Cooldown: 3 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			latency := s.HeartbeatLatency().Round(time.Millisecond)
			uptime := time.Since(startedAt).Round(time.Second)

			embed := ui.NewEmbed("Status Bot", "Bot aktif dan siap melayani komunitas anime.")
			embed.Fields = []*discordgo.MessageEmbedField{
				{
					Name:   "Gateway Latency",
					Value:  fmt.Sprintf("`%s`", latency),
					Inline: true,
				},
				{
					Name:   "Uptime",
					Value:  fmt.Sprintf("`%s`", uptime),
					Inline: true,
				},
			}

			return bot.RespondEmbed(s, i, embed, false)
		},
	}
}
