package community

import (
	"strings"
	"testing"
	"time"

	"github.com/bwmarrin/discordgo"
)

func TestBuildWelcomeEmbed(t *testing.T) {
	user := &discordgo.User{
		ID:         "1572909668928327750",
		Username:   "kirito_id",
		GlobalName: "Kirito",
	}
	joined := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)

	embed := BuildWelcomeEmbed(user, "Anime Sanctuary", "", joined, 42)
	if !strings.Contains(embed.Title, "Anime Sanctuary") {
		t.Fatalf("expected server name in title, got %q", embed.Title)
	}
	if len(embed.Fields) < 5 {
		t.Fatalf("expected account info fields, got %d", len(embed.Fields))
	}
	if !strings.Contains(embed.Fields[0].Value, "@kirito_id") || !strings.Contains(embed.Fields[0].Value, "Kirito") {
		t.Fatalf("expected username & global name in first field, got %q", embed.Fields[0].Value)
	}
	if !strings.Contains(embed.Fields[1].Value, user.ID) {
		t.Fatalf("expected user ID in second field, got %q", embed.Fields[1].Value)
	}
}
