package app

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog"
	"github.com/uptrace/bun"

	"discord-bot/internal/bot"
	"discord-bot/internal/commands"
	"discord-bot/internal/config"
	"discord-bot/internal/database"
	"discord-bot/internal/database/models"
	"discord-bot/internal/database/repositories"
	"discord-bot/internal/events"
	"discord-bot/internal/middleware"
	"discord-bot/internal/modules/anime"
	"discord-bot/internal/modules/community"
	"discord-bot/internal/modules/moderation"
	"discord-bot/internal/modules/pet"
	"discord-bot/internal/modules/social"
	"discord-bot/internal/services/anilist"
	"discord-bot/internal/services/scheduler"
	"discord-bot/internal/ui"
)

// App coordinates the lifecycle of all bot subsystems.
type App struct {
	cfg      *config.Config
	logger   zerolog.Logger
	db       *bun.DB
	client   *bot.Client
	registry *commands.Registry
	subRepo  *repositories.SubscriptionRepository
	anilist  *anilist.Client
}

// New initializes logging, optional database + migrations, modules, and the Discord client.
func New(cfg *config.Config) (*App, error) {
	logger := newLogger(cfg)

	var db *bun.DB
	if cfg.DatabaseURL != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		// Prefer unpooled/direct URL (Supabase port 5432 / Neon DATABASE_URL_UNPOOLED) for Goose migrations.
		if cfg.DirectURL != "" && cfg.DirectURL != cfg.DatabaseURL {
			migDB, err := database.Connect(ctx, cfg.DirectURL, logger)
			if err != nil {
				return nil, err
			}
			err = database.RunMigrations(ctx, migDB, logger)
			_ = migDB.Close()
			if err != nil {
				return nil, err
			}
		}

		var err error
		db, err = database.Connect(ctx, cfg.DatabaseURL, logger)
		if err != nil {
			return nil, err
		}

		if cfg.DirectURL == "" || cfg.DirectURL == cfg.DatabaseURL {
			if err := database.RunMigrations(ctx, db, logger); err != nil {
				_ = db.Close()
				return nil, err
			}
		}
	} else {
		logger.Warn().Msg("DATABASE_URL is not set; running without persistent storage (DB-backed commands will return an error)")
	}

	client, err := bot.NewClient(cfg, logger)
	if err != nil {
		if db != nil {
			_ = db.Close()
		}
		return nil, err
	}

	guildRepo := repositories.NewGuildRepository(db)
	communityRepo := repositories.NewCommunityRepository(db, guildRepo)
	modRepo := repositories.NewModerationRepository(db, guildRepo)
	subRepo := repositories.NewSubscriptionRepository(db)
	anilistClient := anilist.NewClient()

	communityMod := community.NewModule(communityRepo, logger)
	modMod := moderation.NewModule(modRepo, guildRepo, logger)
	animeMod := anime.NewModule(anilistClient, subRepo, logger)
	socialMod := social.NewModule(db, guildRepo, logger)
	petSvc := pet.NewService(db, guildRepo)

	registry := commands.NewRegistry()
	registry.Register(commands.PingCommand(client.StartedAt()))
	registry.Register(communityMod.Commands()...)
	registry.Register(modMod.Commands()...)
	registry.Register(animeMod.Commands()...)
	registry.Register(socialMod.Commands()...)
	registry.Register(pet.Command(petSvc))
	registry.Register(commands.MenuCommand(registry))

	cooldowns := middleware.NewCooldownTracker()
	dispatcher := commands.NewDispatcher(registry, cooldowns, logger)

	client.AddHandler(events.NewReadyHandler(logger))
	client.AddHandler(events.NewInteractionHandler(dispatcher, communityMod))
	client.AddHandler(events.NewMemberAddHandler(communityRepo, modMod, logger))
	client.AddHandler(events.NewMemberRemoveHandler(communityRepo, logger))
	client.AddHandler(events.NewMessageHandler(modMod, socialMod, logger))

	return &App{
		cfg:      cfg,
		logger:   logger,
		db:       db,
		client:   client,
		registry: registry,
		subRepo:  subRepo,
		anilist:  anilistClient,
	}, nil
}

// Run opens the Discord connection, syncs slash commands, and waits until ctx is cancelled.
func (a *App) Run(ctx context.Context) error {
	if err := a.client.Open(); err != nil {
		return err
	}

	if err := a.client.SyncCommands(a.registry.Definitions()); err != nil {
		_ = a.client.Close()
		return err
	}

	a.logger.Info().Msg("anime community bot is running")

	go scheduler.StartEpisodeReminder(ctx, 5*time.Minute, "discord", a.subRepo, a.anilist,
		func(_ context.Context, sub models.AnimeSubscription, ep int, siteURL, coverURL string) error {
			embed := ui.NewEmbed("Episode Baru Tayang!", fmt.Sprintf("**%s** Episode **%d** sudah tayang!", sub.AnimeTitle, ep))
			embed.URL = siteURL
			if coverURL != "" {
				embed.Thumbnail = &discordgo.MessageEmbedThumbnail{URL: coverURL}
			}
			_, err := a.client.Session().ChannelMessageSendEmbed(sub.ChannelID, embed)
			return err
		},
		a.logger,
	)

	<-ctx.Done()

	a.logger.Info().Msg("shutting down gracefully")
	closeErr := a.client.Close()
	if a.db != nil {
		if err := a.db.Close(); err != nil && closeErr == nil {
			closeErr = err
		}
	}
	return closeErr
}

func newLogger(cfg *config.Config) zerolog.Logger {
	level, err := zerolog.ParseLevel(strings.ToLower(cfg.LogLevel))
	if err != nil {
		level = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(level)

	if cfg.IsDevelopment() {
		writer := zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: time.Kitchen,
		}
		return zerolog.New(writer).With().Timestamp().Logger()
	}

	return zerolog.New(os.Stdout).With().Timestamp().Logger()
}
