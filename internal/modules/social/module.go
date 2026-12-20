package social

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog"
	"github.com/uptrace/bun"

	"discord-bot/internal/commands"
	"discord-bot/internal/database/repositories"
	"discord-bot/internal/modules/social/achievement"
	"discord-bot/internal/modules/social/collection"
	"discord-bot/internal/modules/social/economy"
	"discord-bot/internal/modules/social/leveling"
	"discord-bot/internal/modules/social/profile"
	"discord-bot/internal/modules/social/reputation"
	"discord-bot/internal/ui"
)

// Module coordinates all Social Module v1.0 subsystems and Discord commands.
type Module struct {
	guilds      *repositories.GuildRepository
	levelRepo   *leveling.Repository
	levelSvc    *leveling.Service
	profileRepo *profile.Repository
	achRepo     *achievement.Repository
	achEval     *achievement.Evaluator
	repRepo     *reputation.Repository
	econRepo    *economy.Repository
	colRepo     *collection.Repository
	logger      zerolog.Logger
}

// NewModule initializes the Social Module with its repositories and services.
func NewModule(db *bun.DB, guilds *repositories.GuildRepository, logger zerolog.Logger) *Module {
	levelRepo := leveling.NewRepository(db, guilds)
	profileRepo := profile.NewRepository(db, guilds)
	achRepo := achievement.NewRepository(db, guilds)
	repRepo := reputation.NewRepository(db, guilds)
	econRepo := economy.NewRepository(db, guilds)
	colRepo := collection.NewRepository(db, guilds)

	return &Module{
		guilds:      guilds,
		levelRepo:   levelRepo,
		levelSvc:    leveling.NewService(levelRepo),
		profileRepo: profileRepo,
		achRepo:     achRepo,
		achEval:     achievement.NewEvaluator(achRepo, econRepo, colRepo),
		repRepo:     repRepo,
		econRepo:    econRepo,
		colRepo:     colRepo,
		logger:      logger,
	}
}

// Commands returns all slash commands exposed by the Social Module.
func (m *Module) Commands() []commands.Command {
	return []commands.Command{
		m.rankCommand(),
		m.leaderboardCommand(),
		m.profileCommand(),
		m.editProfileCommand(),
		m.birthdayCommand(),
		m.achievementsCommand(),
		m.collectionCommand(),
		m.repCommand(),
		m.economyCommand(),
	}
}

// ProcessMessageXP awards XP for valid guild messages and evaluates achievements.
func (m *Module) ProcessMessageXP(s *discordgo.Session, msg *discordgo.MessageCreate) {
	if msg.Author == nil || msg.Author.Bot || msg.GuildID == "" {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	gName := guildName(s, msg.GuildID)
	res, err := m.levelSvc.AwardMessageXP(ctx, msg.GuildID, gName, msg.Author.ID, msg.Content)
	if err != nil {
		if err != repositories.ErrDatabaseUnavailable {
			m.logger.Warn().Err(err).Str("guild_id", msg.GuildID).Msg("failed to award message XP")
		}
		return
	}
	if !res.Awarded || res.MemberXP == nil {
		return
	}

	unlocks, err := m.achEval.Evaluate(ctx, msg.GuildID, gName, msg.Author.ID, res.MemberXP)
	if err != nil {
		m.logger.Warn().Err(err).Str("guild_id", msg.GuildID).Msg("failed to evaluate achievements")
	}

	if res.LeveledUp {
		embed := ui.NewEmbed("Level Up!", fmt.Sprintf("Selamat <@%s>, kamu naik ke **Level %d**!", msg.Author.ID, res.MemberXP.Level))
		embed.Thumbnail = &discordgo.MessageEmbedThumbnail{URL: msg.Author.AvatarURL("128")}
		if _, err := s.ChannelMessageSendEmbed(msg.ChannelID, embed); err != nil {
			m.logger.Warn().Err(err).Str("channel_id", msg.ChannelID).Msg("failed to send level-up embed")
		}
	}

	if len(unlocks.Achievements) > 0 {
		lines := make([]string, 0, len(unlocks.Achievements))
		for _, a := range unlocks.Achievements {
			lines = append(lines, fmt.Sprintf("**%s** (+%d AC)", a.Name, a.RewardCoins))
		}
		if len(unlocks.Characters) > 0 {
			for _, ch := range unlocks.Characters {
				lines = append(lines, fmt.Sprintf("Karakter Baru: **%s** (%s)", ch.Name, ch.Rarity))
			}
		}
		embed := ui.NewSuccessEmbed("Achievement Unlocked!", fmt.Sprintf("<@%s> membuka pencapaian baru:\n%s", msg.Author.ID, strings.Join(lines, "\n")))
		_, _ = s.ChannelMessageSendEmbed(msg.ChannelID, embed)
	}
}

func (m *Module) guildNow(ctx context.Context, guildID string) time.Time {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	if m.guilds != nil {
		if g, err := m.guilds.GetGuild(ctx, guildID); err == nil && g != nil && g.Timezone != "" {
			if loaded, err := time.LoadLocation(g.Timezone); err == nil {
				loc = loaded
			}
		}
	}
	if loc == nil {
		return time.Now().UTC()
	}
	return time.Now().In(loc)
}

func guildName(s *discordgo.Session, guildID string) string {
	if g, err := s.State.Guild(guildID); err == nil && g != nil {
		return g.Name
	}
	return "Server"
}

func optionMap(opts []*discordgo.ApplicationCommandInteractionDataOption) map[string]*discordgo.ApplicationCommandInteractionDataOption {
	res := make(map[string]*discordgo.ApplicationCommandInteractionDataOption, len(opts))
	for _, opt := range opts {
		res[opt.Name] = opt
	}
	return res
}
