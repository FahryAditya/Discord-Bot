package community

import (
	"fmt"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"

	"discord-bot/internal/ui"
)

func optionMap(opts []*discordgo.ApplicationCommandInteractionDataOption) map[string]*discordgo.ApplicationCommandInteractionDataOption {
	m := make(map[string]*discordgo.ApplicationCommandInteractionDataOption, len(opts))
	for _, opt := range opts {
		m[opt.Name] = opt
	}
	return m
}

func guildName(s *discordgo.Session, guildID string) string {
	if g, err := s.State.Guild(guildID); err == nil && g != nil {
		return g.Name
	}
	if g, err := s.Guild(guildID); err == nil && g != nil {
		return g.Name
	}
	return "Server"
}

// FormatTemplate replaces {user}, {username}, and {server} placeholders.
func FormatTemplate(tmpl string, user *discordgo.User, serverName string) string {
	if tmpl == "" {
		tmpl = "Selamat datang, {user} di **{server}**!"
	}
	r := strings.NewReplacer(
		"{user}", user.Mention(),
		"{username}", user.Username,
		"{server}", serverName,
	)
	return r.Replace(tmpl)
}

// BuildWelcomeEmbed constructs the Dark Blue welcome embed with the member's Discord account info.
func BuildWelcomeEmbed(user *discordgo.User, serverName, template string, joinedAt time.Time, memberCount int) *discordgo.MessageEmbed {
	embed := ui.NewEmbed("Welcome to "+serverName+"!", FormatTemplate(template, user, serverName))
	embed.Thumbnail = &discordgo.MessageEmbedThumbnail{URL: user.AvatarURL("256")}

	displayName := user.GlobalName
	if displayName == "" {
		displayName = user.Username
	}
	if joinedAt.IsZero() {
		joinedAt = time.Now().UTC()
	}

	createdAt, err := discordgo.SnowflakeTimestamp(user.ID)
	createdValue := "-"
	if err == nil {
		createdValue = fmt.Sprintf("<t:%d:D> (<t:%d:R>)", createdAt.Unix(), createdAt.Unix())
	}

	fields := []*discordgo.MessageEmbedField{
		{Name: "Username", Value: fmt.Sprintf("`@%s` (%s)", user.Username, displayName), Inline: true},
		{Name: "User ID", Value: fmt.Sprintf("`%s`", user.ID), Inline: true},
		{Name: "Akun Dibuat", Value: createdValue, Inline: false},
		{Name: "Bergabung", Value: fmt.Sprintf("<t:%d:F>", joinedAt.Unix()), Inline: true},
	}

	if memberCount > 0 {
		fields = append(fields, &discordgo.MessageEmbedField{
			Name:   "Total Member",
			Value:  fmt.Sprintf("#%d", memberCount),
			Inline: true,
		})
	}

	fields = append(fields, &discordgo.MessageEmbedField{
		Name:  "COMMUNITY INFORMATION",
		Value: "Baca peraturan server sebelum mulai berinteraksi dan nikmati komunitas anime!",
	})

	embed.Fields = fields
	embed.Footer = &discordgo.MessageEmbedFooter{
		Text: fmt.Sprintf("%s · Community System", ui.DefaultFooterText),
	}
	return embed
}

// BuildGoodbyeEmbed constructs the Dark Blue goodbye embed for a leaving member.
func BuildGoodbyeEmbed(user *discordgo.User, serverName, template string) *discordgo.MessageEmbed {
	if template == "" {
		template = "Sampai jumpa, **{username}**."
	}
	embed := ui.NewInfoEmbed("Member Left", FormatTemplate(template, user, serverName))
	embed.Thumbnail = &discordgo.MessageEmbedThumbnail{URL: user.AvatarURL("256")}
	embed.Timestamp = time.Now().UTC().Format(time.RFC3339)
	return embed
}
