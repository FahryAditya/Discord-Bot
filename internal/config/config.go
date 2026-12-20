package config

import (
	"errors"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds the runtime configuration for the Discord bot.
type Config struct {
	DiscordToken string
	GuildID      string
	AppEnv       string
	LogLevel     string
	DatabaseURL  string
	DirectURL    string
}

// Load reads environment variables (and an optional .env file) into Config.
func Load() (*Config, error) {
	// Ignore missing .env so Railway/production environments using injected env vars work seamlessly.
	_ = godotenv.Load()

	token := strings.TrimSpace(os.Getenv("DISCORD_BOT_TOKEN"))
	if token == "" {
		return nil, errors.New("DISCORD_BOT_TOKEN is required")
	}

	appEnv := strings.TrimSpace(os.Getenv("APP_ENV"))
	if appEnv == "" {
		appEnv = "development"
	}

	logLevel := strings.TrimSpace(os.Getenv("LOG_LEVEL"))
	if logLevel == "" {
		logLevel = "info"
	}

	directURL := strings.TrimSpace(os.Getenv("DIRECT_URL"))
	if directURL == "" {
		directURL = strings.TrimSpace(os.Getenv("DATABASE_URL_UNPOOLED"))
	}

	return &Config{
		DiscordToken: token,
		GuildID:      strings.TrimSpace(os.Getenv("DISCORD_GUILD_ID")),
		AppEnv:       appEnv,
		LogLevel:     logLevel,
		DatabaseURL:  strings.TrimSpace(os.Getenv("DATABASE_URL")),
		DirectURL:    directURL,
	}, nil
}

// IsDevelopment reports whether the bot is running in development mode.
func (c *Config) IsDevelopment() bool {
	return strings.EqualFold(c.AppEnv, "development")
}
