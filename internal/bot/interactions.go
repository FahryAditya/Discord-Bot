package bot

import (
	"github.com/bwmarrin/discordgo"

	"discord-bot/internal/ui"
)

// Defer acknowledges an interaction immediately ("thinking...") so slow DB/API calls
// never hit Discord's 3-second interaction timeout.
func Defer(s *discordgo.Session, i *discordgo.InteractionCreate, ephemeral bool) error {
	var flags discordgo.MessageFlags
	if ephemeral {
		flags = discordgo.MessageFlagsEphemeral
	}

	return s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Flags: flags,
		},
	})
}

// RespondEmbed sends an embed response to a Discord interaction,
// falling back to editing a deferred response if already acknowledged.
func RespondEmbed(s *discordgo.Session, i *discordgo.InteractionCreate, embed *discordgo.MessageEmbed, ephemeral bool) error {
	var flags discordgo.MessageFlags
	if ephemeral {
		flags = discordgo.MessageFlagsEphemeral
	}

	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Flags:  flags,
			Embeds: []*discordgo.MessageEmbed{embed},
		},
	})
	if err != nil {
		_, editErr := s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
			Embeds: &[]*discordgo.MessageEmbed{embed},
		})
		if editErr == nil {
			return nil
		}
	}
	return err
}

// RespondError sends a standardized ephemeral error embed to the user,
// falling back to editing a deferred response if already acknowledged.
func RespondError(s *discordgo.Session, i *discordgo.InteractionCreate, title, description string) error {
	return RespondEmbed(s, i, ui.NewErrorEmbed(title, description), true)
}

// InteractionUserID safely extracts the invoking user's Snowflake ID from guild or DM interactions.
func InteractionUserID(i *discordgo.InteractionCreate) string {
	if i.Member != nil && i.Member.User != nil {
		return i.Member.User.ID
	}
	if i.User != nil {
		return i.User.ID
	}
	return ""
}
