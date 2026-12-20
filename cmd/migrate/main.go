package main

import (
	"context"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/rs/zerolog"

	"discord-bot/internal/database"
)

func main() {
	_ = godotenv.Load()
	logger := zerolog.New(zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.Kitchen}).With().Timestamp().Logger()

	dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	directURL := strings.TrimSpace(os.Getenv("DIRECT_URL"))
	if directURL == "" {
		directURL = strings.TrimSpace(os.Getenv("DATABASE_URL_UNPOOLED"))
	}

	if dbURL == "" && directURL == "" {
		logger.Fatal().Msg("DATABASE_URL or DIRECT_URL/DATABASE_URL_UNPOOLED is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	migDSN := directURL
	if migDSN == "" {
		migDSN = dbURL
	}

	migDB, err := database.Connect(ctx, migDSN, logger)
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to connect migration database")
	}
	if err := database.RunMigrations(ctx, migDB, logger); err != nil {
		_ = migDB.Close()
		logger.Fatal().Err(err).Msg("failed to run migrations")
	}
	_ = migDB.Close()

	if dbURL != "" && dbURL != migDSN {
		poolDB, err := database.Connect(ctx, dbURL, logger)
		if err != nil {
			logger.Fatal().Err(err).Msg("failed to connect pooled DATABASE_URL")
		}
		_ = poolDB.Close()
	}

	logger.Info().Msg("database connection and migrations verified")
}
