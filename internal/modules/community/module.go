package community

import (
	"github.com/rs/zerolog"

	"discord-bot/internal/commands"
	"discord-bot/internal/database/repositories"
)

// Module implements Phase 3 Community Management commands and interactions.
type Module struct {
	repo   *repositories.CommunityRepository
	logger zerolog.Logger
}

// NewModule creates a Community Module.
func NewModule(repo *repositories.CommunityRepository, logger zerolog.Logger) *Module {
	return &Module{
		repo:   repo,
		logger: logger,
	}
}

// Commands returns all slash commands exposed by the Community module.
func (m *Module) Commands() []commands.Command {
	return []commands.Command{
		m.welcomeCommand(),
		m.autoroleCommand(),
		m.reactionRoleCommand(),
		m.rulesCommand(),
		m.announcementCommand(),
		m.serverInfoCommand(),
		m.memberInfoCommand(),
	}
}
