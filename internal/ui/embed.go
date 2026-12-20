package ui

import (
	"time"

	"github.com/bwmarrin/discordgo"
)

// NewEmbed creates a Discord embed styled with the default Dark Blue theme.
func NewEmbed(title, description string) *discordgo.MessageEmbed {
	return &discordgo.MessageEmbed{
		Title:       title,
		Description: description,
		Color:       ColorRoyalBlue,
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
		Footer: &discordgo.MessageEmbedFooter{
			Text: DefaultFooterText,
		},
	}
}

// NewInfoEmbed creates an informational embed with the Sky Blue accent.
func NewInfoEmbed(title, description string) *discordgo.MessageEmbed {
	e := NewEmbed(title, description)
	e.Color = ColorSkyBlue
	return e
}

// NewSuccessEmbed creates a success embed.
func NewSuccessEmbed(title, description string) *discordgo.MessageEmbed {
	e := NewEmbed(title, description)
	e.Color = ColorSuccess
	return e
}

// NewErrorEmbed creates an error embed.
func NewErrorEmbed(title, description string) *discordgo.MessageEmbed {
	e := NewEmbed(title, description)
	e.Color = ColorError
	return e
}
