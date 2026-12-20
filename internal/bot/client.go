package bot

import (
	"fmt"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog"

	"discord-bot/internal/config"
)

// Client wraps the DiscordGo session and tracks lifecycle metadata.
type Client struct {
	session   *discordgo.Session
	cfg       *config.Config
	logger    zerolog.Logger
	startedAt time.Time
}

// NewClient initializes a DiscordGo session with minimal required intents.
func NewClient(cfg *config.Config, logger zerolog.Logger) (*Client, error) {
	session, err := discordgo.New("Bot " + cfg.DiscordToken)
	if err != nil {
		return nil, fmt.Errorf("create discord session: %w", err)
	}

	// Intents needed for slash commands, welcome/autorole/anti-raid, and anti-spam/anti-phishing.
	session.Identify.Intents = discordgo.IntentsGuilds |
		discordgo.IntentsGuildMembers |
		discordgo.IntentsGuildMessages |
		discordgo.IntentsMessageContent

	return &Client{
		session:   session,
		cfg:       cfg,
		logger:    logger,
		startedAt: time.Now(),
	}, nil
}

// Session returns the underlying DiscordGo session.
func (c *Client) Session() *discordgo.Session {
	return c.session
}

// AddHandler registers an event handler on the DiscordGo session.
func (c *Client) AddHandler(handler any) {
	c.session.AddHandler(handler)
}

// Open establishes the Discord Gateway WebSocket connection.
func (c *Client) Open() error {
	if err := c.session.Open(); err != nil {
		return fmt.Errorf("open discord gateway: %w", err)
	}
	return nil
}

// Close gracefully closes the Discord Gateway session.
func (c *Client) Close() error {
	return c.session.Close()
}

// Uptime returns the duration since the client was initialized.
func (c *Client) Uptime() time.Duration {
	return time.Since(c.startedAt)
}

// StartedAt returns the initialization timestamp.
func (c *Client) StartedAt() time.Time {
	return c.startedAt
}
