package whatsapp

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/mdp/qrterminal/v3"
	"github.com/rs/zerolog"
	"github.com/uptrace/bun"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
	_ "modernc.org/sqlite"

	"discord-bot/internal/database/models"
	"discord-bot/internal/database/repositories"
	"discord-bot/internal/modules/pet"
	"discord-bot/internal/modules/social/achievement"
	"discord-bot/internal/modules/social/collection"
	"discord-bot/internal/modules/social/economy"
	"discord-bot/internal/modules/social/leveling"
	"discord-bot/internal/modules/social/profile"
	"discord-bot/internal/modules/social/reputation"
	"discord-bot/internal/services/anilist"
	"discord-bot/internal/services/scheduler"
)

// Bot wraps a whatsmeow client and routes incoming WhatsApp text commands.
type Bot struct {
	client      *whatsmeow.Client
	prefix      string
	anilist     *anilist.Client
	logger      zerolog.Logger
	startedAt   time.Time
	hasDB       bool
	guilds      *repositories.GuildRepository
	subRepo     *repositories.SubscriptionRepository
	levelRepo   *leveling.Repository
	levelSvc    *leveling.Service
	profileRepo *profile.Repository
	achRepo     *achievement.Repository
	achEval     *achievement.Evaluator
	repRepo     *reputation.Repository
	econRepo    *economy.Repository
	colRepo     *collection.Repository
	petSvc      *pet.Service
}

// Start initializes the SQLite session store, prints a QR code if unpaired,
// and listens for WhatsApp commands until ctx is cancelled.
func Start(ctx context.Context, dbPath, prefix string, db *bun.DB, anilistClient *anilist.Client, logger zerolog.Logger) error {
	if dbPath == "" {
		dbPath = "wa_session.db"
	}
	if prefix == "" {
		prefix = "!"
	}

	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)", dbPath)
	container, err := sqlstore.New(ctx, "sqlite", dsn, waLog.Noop)
	if err != nil {
		return fmt.Errorf("init whatsapp session store: %w", err)
	}

	deviceStore, err := container.GetFirstDevice(ctx)
	if err != nil {
		return fmt.Errorf("get whatsapp device: %w", err)
	}

	guilds := repositories.NewGuildRepository(db)
	subRepo := repositories.NewSubscriptionRepository(db)
	levelRepo := leveling.NewRepository(db, guilds)
	profileRepo := profile.NewRepository(db, guilds)
	achRepo := achievement.NewRepository(db, guilds)
	repRepo := reputation.NewRepository(db, guilds)
	econRepo := economy.NewRepository(db, guilds)
	colRepo := collection.NewRepository(db, guilds)

	client := whatsmeow.NewClient(deviceStore, waLog.Noop)
	b := &Bot{
		client:      client,
		prefix:      prefix,
		anilist:     anilistClient,
		logger:      logger,
		startedAt:   time.Now(),
		hasDB:       db != nil,
		guilds:      guilds,
		subRepo:     subRepo,
		levelRepo:   levelRepo,
		levelSvc:    leveling.NewService(levelRepo),
		profileRepo: profileRepo,
		achRepo:     achRepo,
		achEval:     achievement.NewEvaluator(achRepo, econRepo, colRepo),
		repRepo:     repRepo,
		econRepo:    econRepo,
		colRepo:     colRepo,
		petSvc:      pet.NewService(db, guilds),
	}

	client.AddEventHandler(func(evt any) {
		switch v := evt.(type) {
		case *events.Message:
			b.handleMessage(ctx, v)
		case *events.Connected:
			logger.Info().Msg("whatsapp bot connected")
		}
	})

	if client.Store.ID == nil {
		qrChan, _ := client.GetQRChannel(ctx)
		if err := client.Connect(); err != nil {
			return fmt.Errorf("connect whatsapp for QR: %w", err)
		}
		for evt := range qrChan {
			if evt.Event == "code" {
				fmt.Println("\nScan QR Code berikut di WhatsApp (Perangkat Tertaut / Linked Devices):")
				qrterminal.GenerateHalfBlock(evt.Code, qrterminal.L, os.Stdout)
			} else {
				logger.Info().Str("event", evt.Event).Msg("whatsapp QR event")
			}
		}
	} else {
		if err := client.Connect(); err != nil {
			return fmt.Errorf("connect whatsapp: %w", err)
		}
	}

	logger.Info().Str("prefix", prefix).Msg("whatsapp bot is running")
	go scheduler.StartEpisodeReminder(ctx, 5*time.Minute, "whatsapp", subRepo, anilistClient,
		func(rCtx context.Context, sub models.AnimeSubscription, ep int, siteURL, coverURL string) error {
			jid, err := types.ParseJID(sub.ChannelID)
			if err != nil {
				return err
			}
			caption := fmt.Sprintf("*Episode Baru Tayang!*\n*%s* Episode *%d* sudah rilis!\n%s", sub.AnimeTitle, ep, siteURL)
			if !b.replyImageURL(rCtx, jid, nil, coverURL, caption) {
				b.reply(rCtx, jid, caption)
			}
			return nil
		},
		logger,
	)
	<-ctx.Done()

	logger.Info().Msg("shutting down whatsapp bot")
	client.Disconnect()
	return nil
}
