package commands

import (
	"fmt"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"

	"discord-bot/internal/bot"
	"discord-bot/internal/ui"
)

var commandCategories = map[string]string{
	"ping": "Core",
	"menu": "Core",

	"welcome":      "Community",
	"autorole":     "Community",
	"reactionrole": "Community",
	"rules":        "Community",
	"announcement": "Community",
	"serverinfo":   "Community",
	"memberinfo":   "Community",

	"ban":      "Moderation",
	"kick":     "Moderation",
	"timeout":  "Moderation",
	"warn":     "Moderation",
	"warnings": "Moderation",
	"purge":    "Moderation",
	"modlogs":  "Moderation",

	"anime":        "Anime (AniList)",
	"manga":        "Anime (AniList)",
	"character":    "Anime (AniList)",
	"seasonal":     "Anime (AniList)",
	"schedule":     "Anime (AniList)",
	"random-anime":  "Anime (AniList)",
	"studio":        "Anime (AniList)",
	"subscribe":     "Anime (AniList)",
	"unsubscribe":   "Anime (AniList)",
	"subscriptions": "Anime (AniList)",

	"rank":         "Social & Economy",
	"leaderboard":  "Social & Economy",
	"profile":      "Social & Economy",
	"edit-profile": "Social & Economy",
	"birthday":     "Social & Economy",
	"achievements": "Social & Economy",
	"collection":   "Social & Economy",
	"rep":          "Social & Economy",
	"economy":      "Social & Economy",
	"pet":          "Social & Economy",
}

var categoryOrder = []string{
	"Core",
	"Community",
	"Moderation",
	"Anime (AniList)",
	"Social & Economy",
	"Lainnya",
}

// MenuCommand returns the /menu slash command listing all registered commands grouped by category.
func MenuCommand(registry *Registry) Command {
	return Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "menu",
			Description: "Tampilkan semua daftar slash command yang tersedia",
		},
		Cooldown: 5 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			embed := BuildMenuEmbed(registry.Definitions())
			return bot.RespondEmbed(s, i, embed, false)
		},
	}
}

// BuildMenuEmbed formats all registered slash commands into a categorized Dark Blue embed.
func BuildMenuEmbed(defs []*discordgo.ApplicationCommand) *discordgo.MessageEmbed {
	grouped := make(map[string][]string)
	for _, def := range defs {
		cat, ok := commandCategories[def.Name]
		if !ok {
			cat = "Lainnya"
		}

		subNames := make([]string, 0, len(def.Options))
		for _, opt := range def.Options {
			if opt.Type == discordgo.ApplicationCommandOptionSubCommand {
				subNames = append(subNames, opt.Name)
			}
		}

		line := fmt.Sprintf("`/%s` — %s", def.Name, def.Description)
		if len(subNames) > 0 {
			line = fmt.Sprintf("`/%s` (`%s`) — %s", def.Name, strings.Join(subNames, "|"), def.Description)
		}
		grouped[cat] = append(grouped[cat], line)
	}

	embed := ui.NewEmbed(
		"Daftar Command — Anime Community Bot",
		fmt.Sprintf("Total **%d** slash command aktif yang bisa digunakan:", len(defs)),
	)

	for _, cat := range categoryOrder {
		lines := grouped[cat]
		if len(lines) == 0 {
			continue
		}
		val := strings.Join(lines, "\n")
		if len(val) > 1020 {
			val = val[:1017] + "..."
		}
		embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{
			Name:   fmt.Sprintf("%s (%d)", cat, len(lines)),
			Value:  val,
			Inline: false,
		})
	}

	return embed
}
