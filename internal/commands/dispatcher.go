package commands

import (
	"fmt"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog"

	"discord-bot/internal/bot"
	"discord-bot/internal/middleware"
	"discord-bot/internal/ui"
)

// Dispatcher routes slash command interactions through middleware and logs execution.
type Dispatcher struct {
	registry  *Registry
	cooldowns *middleware.CooldownTracker
	logger    zerolog.Logger
}

// NewDispatcher creates a Dispatcher backed by the given Registry and CooldownTracker.
func NewDispatcher(registry *Registry, cooldowns *middleware.CooldownTracker, logger zerolog.Logger) *Dispatcher {
	return &Dispatcher{
		registry:  registry,
		cooldowns: cooldowns,
		logger:    logger,
	}
}

// Dispatch handles an incoming ApplicationCommand interaction.
func (d *Dispatcher) Dispatch(s *discordgo.Session, i *discordgo.InteractionCreate) {
	name := i.ApplicationCommandData().Name
	cmd, ok := d.registry.Get(name)
	if !ok {
		d.logger.Warn().Str("command", name).Msg("received unknown slash command")
		return
	}

	userID := bot.InteractionUserID(i)
	if d.cooldowns != nil && cmd.Cooldown > 0 {
		if allowed, remaining := d.cooldowns.Allow(userID, name, cmd.Cooldown); !allowed {
			embed := ui.NewInfoEmbed(
				"Cooldown Aktif",
				fmt.Sprintf("Tunggu **%.1f detik** sebelum menggunakan `/%s` lagi.", remaining.Seconds(), name),
			)
			if err := bot.RespondEmbed(s, i, embed, true); err != nil {
				d.logger.Error().Err(err).Str("command", name).Msg("failed to send cooldown response")
			}
			return
		}
	}

	start := time.Now()
	middleware.Recover(d.logger, name, s, i, func() {
		if err := cmd.Handler(s, i); err != nil {
			d.logger.Error().
				Err(err).
				Str("command", name).
				Str("user_id", userID).
				Str("guild_id", i.GuildID).
				Msg("command execution failed")

			_ = bot.RespondError(s, i, "Perintah Gagal", "Terjadi kendala saat memproses perintah ini.")
			return
		}

		d.logger.Info().
			Str("command", name).
			Str("user_id", userID).
			Str("guild_id", i.GuildID).
			Dur("duration", time.Since(start)).
			Msg("command executed")
	})
}
