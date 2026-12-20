package anime

import (
	"github.com/rs/zerolog"

	"discord-bot/internal/commands"
	"discord-bot/internal/database/repositories"
	"discord-bot/internal/services/anilist"
)

// Module implements Phase 5 Anime Database commands backed by AniList GraphQL.
type Module struct {
	client  *anilist.Client
	subRepo *repositories.SubscriptionRepository
	logger  zerolog.Logger
}

// NewModule creates an Anime Module.
func NewModule(client *anilist.Client, subRepo *repositories.SubscriptionRepository, logger zerolog.Logger) *Module {
	return &Module{
		client:  client,
		subRepo: subRepo,
		logger:  logger,
	}
}

// Commands returns all slash commands exposed by the Anime module.
func (m *Module) Commands() []commands.Command {
	return []commands.Command{
		m.animeCommand(),
		m.mangaCommand(),
		m.characterCommand(),
		m.seasonalCommand(),
		m.scheduleCommand(),
		m.randomAnimeCommand(),
		m.studioCommand(),
		m.subscribeCommand(),
		m.unsubscribeCommand(),
		m.subscriptionsCommand(),
	}
}
