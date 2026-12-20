package commands

import (
	"testing"
	"time"

	"github.com/bwmarrin/discordgo"
)

func TestRegistry_RegisterAndLookup(t *testing.T) {
	reg := NewRegistry()
	ping := PingCommand(time.Now())
	reg.Register(ping)

	// Duplicate registration of the same command name should overwrite, not duplicate in Definitions().
	updatedPing := Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "ping",
			Description: "Updated ping",
		},
		Handler: ping.Handler,
	}
	reg.Register(updatedPing)

	defs := reg.Definitions()
	if len(defs) != 1 {
		t.Fatalf("expected 1 definition, got %d", len(defs))
	}
	if defs[0].Description != "Updated ping" {
		t.Fatalf("expected updated description, got %q", defs[0].Description)
	}

	got, ok := reg.Get("ping")
	if !ok || got.Definition.Name != "ping" {
		t.Fatalf("expected to find ping command")
	}

	reg.Register(MenuCommand(reg))
	embed := BuildMenuEmbed(reg.Definitions())
	if len(embed.Fields) == 0 {
		t.Fatalf("expected menu embed to contain category fields")
	}
}
