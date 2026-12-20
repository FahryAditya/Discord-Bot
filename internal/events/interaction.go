package events

import (
	"github.com/bwmarrin/discordgo"

	"discord-bot/internal/commands"
	"discord-bot/internal/modules/community"
)

// NewInteractionHandler routes Discord slash commands and component interactions.
func NewInteractionHandler(dispatcher *commands.Dispatcher, communityMod *community.Module) func(s *discordgo.Session, i *discordgo.InteractionCreate) {
	return func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		switch i.Type {
		case discordgo.InteractionApplicationCommand:
			dispatcher.Dispatch(s, i)
		case discordgo.InteractionMessageComponent:
			if communityMod != nil && communityMod.HandleComponent(s, i) {
				return
			}
		}
	}
}
