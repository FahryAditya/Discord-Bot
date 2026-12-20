package anime

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/bwmarrin/discordgo"

	"discord-bot/internal/services/anilist"
	"discord-bot/internal/ui"
)

var (
	htmlTagRegex = regexp.MustCompile(`<[^>]+>`)
	spoilerRegex = regexp.MustCompile(`~!.*?!~`)
)

// CleanSynopsis strips AniList HTML/spoiler tags and truncates to maxLen characters.
func CleanSynopsis(raw string, maxLen int) string {
	if raw == "" {
		return "Sinopsis tidak tersedia."
	}

	cleaned := strings.ReplaceAll(raw, "<br>", "\n")
	cleaned = strings.ReplaceAll(cleaned, "<br/>", "\n")
	cleaned = strings.ReplaceAll(cleaned, "<br />", "\n")
	cleaned = htmlTagRegex.ReplaceAllString(cleaned, "")
	cleaned = spoilerRegex.ReplaceAllString(cleaned, "[Spoiler]")
	cleaned = strings.TrimSpace(cleaned)

	if maxLen > 0 && len(cleaned) > maxLen {
		return strings.TrimSpace(cleaned[:maxLen-3]) + "..."
	}
	return cleaned
}

func deferResponse(s *discordgo.Session, i *discordgo.InteractionCreate) error {
	return s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
	})
}

func editEmbed(s *discordgo.Session, i *discordgo.InteractionCreate, embed *discordgo.MessageEmbed) error {
	_, err := s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
		Embeds: &[]*discordgo.MessageEmbed{embed},
	})
	return err
}

func buildMediaEmbed(m *anilist.Media, label string) *discordgo.MessageEmbed {
	title := m.Title.DisplayTitle()
	embed := ui.NewEmbed(title, CleanSynopsis(m.Description, 420))
	embed.URL = m.SiteURL
	if m.CoverImage.Large != "" {
		embed.Thumbnail = &discordgo.MessageEmbedThumbnail{URL: m.CoverImage.Large}
	}

	score := "N/A"
	if m.AverageScore > 0 {
		score = fmt.Sprintf("%d%%", m.AverageScore)
	}

	countLabel, countVal := "Episodes", "?"
	if m.Type == "MANGA" {
		countLabel = "Chapters"
		if m.Chapters > 0 {
			countVal = fmt.Sprintf("%d", m.Chapters)
		}
	} else if m.Episodes > 0 {
		countVal = fmt.Sprintf("%d", m.Episodes)
	}

	genres := "Tidak ada"
	if len(m.Genres) > 0 {
		genres = strings.Join(m.Genres, ", ")
	}

	embed.Fields = []*discordgo.MessageEmbedField{
		{Name: "Format", Value: fallbackStr(m.Format, "-"), Inline: true},
		{Name: "Score", Value: score, Inline: true},
		{Name: countLabel, Value: countVal, Inline: true},
		{Name: "Status", Value: fallbackStr(m.Status, "-"), Inline: true},
		{Name: "Genres", Value: genres, Inline: false},
	}

	if m.Type != "MANGA" && len(m.Studios.Nodes) > 0 {
		embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{
			Name:   "Studio",
			Value:  m.Studios.Nodes[0].Name,
			Inline: true,
		})
	}

	embed.Footer = &discordgo.MessageEmbedFooter{
		Text: fmt.Sprintf("%s · AniList %s", ui.DefaultFooterText, label),
	}
	return embed
}

func fallbackStr(v, fb string) string {
	if strings.TrimSpace(v) == "" {
		return fb
	}
	return v
}
