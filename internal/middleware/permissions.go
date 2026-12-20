package middleware

import (
	"github.com/bwmarrin/discordgo"

	"discord-bot/internal/ui"
)

// HasPermission checks whether the invoking guild member has the required Discord permission bit(s).
// Administrators always pass.
func HasPermission(i *discordgo.InteractionCreate, perm int64) bool {
	if i.Member == nil {
		return false
	}
	if i.Member.Permissions&discordgo.PermissionAdministrator != 0 {
		return true
	}
	return i.Member.Permissions&perm == perm
}

// RequirePermission responds with an ephemeral permission error and returns false if the member lacks perm.
func RequirePermission(s *discordgo.Session, i *discordgo.InteractionCreate, perm int64, permLabel string) bool {
	if HasPermission(i, perm) {
		return true
	}

	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Flags: discordgo.MessageFlagsEphemeral,
			Embeds: []*discordgo.MessageEmbed{
				ui.NewErrorEmbed("Akses Ditolak", "Anda memerlukan permission **"+permLabel+"** untuk menjalankan perintah ini."),
			},
		},
	})
	return false
}
