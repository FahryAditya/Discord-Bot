package bot

import (
	"fmt"

	"github.com/bwmarrin/discordgo"
)

// SyncCommands bulk-overwrites slash commands for the configured guild (or globally if empty).
func (c *Client) SyncCommands(defs []*discordgo.ApplicationCommand) error {
	if c.session.State == nil || c.session.State.User == nil {
		return fmt.Errorf("discord session user is not ready")
	}

	registered, err := c.session.ApplicationCommandBulkOverwrite(
		c.session.State.User.ID,
		c.cfg.GuildID,
		defs,
	)
	if err != nil {
		return fmt.Errorf("bulk overwrite slash commands: %w", err)
	}

	scope := "global"
	if c.cfg.GuildID != "" {
		scope = "guild:" + c.cfg.GuildID
	}

	c.logger.Info().
		Int("count", len(registered)).
		Str("scope", scope).
		Msg("synced slash commands")

	return nil
}
