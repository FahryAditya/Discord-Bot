package whatsapp

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.mau.fi/whatsmeow/types/events"

	"discord-bot/internal/database/models"
	"discord-bot/internal/database/repositories"
	"discord-bot/internal/modules/social/economy"
	"discord-bot/internal/modules/social/leveling"
)

func waContextIDs(evt *events.Message) (guildID, guildName, userID, displayName string) {
	guildID = "wa:" + evt.Info.Chat.String()
	guildName = "WhatsApp"
	if evt.Info.IsGroup {
		guildName = "WhatsApp Group"
	}
	userID = evt.Info.Sender.User
	displayName = evt.Info.PushName
	if displayName == "" {
		displayName = userID
	}
	return guildID, guildName, userID, displayName
}

func (b *Bot) processMessageXP(ctx context.Context, evt *events.Message, text string) {
	guildID, guildName, userID, displayName := waContextIDs(evt)
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	res, err := b.levelSvc.AwardMessageXP(qCtx, guildID, guildName, userID, text)
	if err != nil || !res.Awarded || res.MemberXP == nil {
		return
	}

	unlocks, _ := b.achEval.Evaluate(qCtx, guildID, guildName, userID, res.MemberXP)

	if res.LeveledUp {
		b.reply(ctx, evt.Info.Chat, fmt.Sprintf("*Level Up!*\nSelamat *%s*, kamu naik ke *Level %d*!", displayName, res.MemberXP.Level))
	}
	if len(unlocks.Achievements) > 0 {
		lines := []string{fmt.Sprintf("*Achievement Unlocked!* (%s)", displayName)}
		for _, a := range unlocks.Achievements {
			lines = append(lines, fmt.Sprintf("• *%s* (+%d AC)", a.Name, a.RewardCoins))
		}
		for _, ch := range unlocks.Characters {
			lines = append(lines, fmt.Sprintf("• Karakter Baru: *%s* (%s)", ch.Name, ch.Rarity))
		}
		b.reply(ctx, evt.Info.Chat, strings.Join(lines, "\n"))
	}
}

func (b *Bot) handleRank(ctx context.Context, evt *events.Message) string {
	guildID, _, userID, displayName := waContextIDs(evt)
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	xp, err := b.levelRepo.GetMemberXP(qCtx, guildID, userID)
	if err != nil {
		return b.dbErrMsg(err)
	}

	var totalXP, validMsgs int64
	level := int64(1)
	if xp != nil {
		totalXP = xp.TotalXP
		validMsgs = xp.ValidMessages
		level = int64(xp.Level)
	}
	cur, req := leveling.Progress(totalXP)

	return fmt.Sprintf("*Rank — %s*\nLevel: *%d*\nProgress XP: %d / %d\nTotal XP: %d\nPesan Valid: %d",
		displayName, level, cur, req, totalXP, validMsgs)
}

func (b *Bot) handleLeaderboard(ctx context.Context, evt *events.Message) string {
	guildID, _, _, _ := waContextIDs(evt)
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := b.levelRepo.Leaderboard(qCtx, guildID, 10, 0)
	if err != nil {
		return b.dbErrMsg(err)
	}
	if len(rows) == 0 {
		return "Belum ada aktivitas XP tercatat di chat ini."
	}

	lines := []string{"*Leaderboard XP*"}
	for idx, r := range rows {
		lines = append(lines, fmt.Sprintf("#%d +%s — Level %d (%d XP)", idx+1, r.UserID, r.Level, r.TotalXP))
	}
	return strings.Join(lines, "\n")
}

func (b *Bot) handleProfile(ctx context.Context, evt *events.Message) string {
	guildID, _, userID, displayName := waContextIDs(evt)
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	prof, err := b.profileRepo.Get(qCtx, guildID, userID)
	if err != nil {
		return b.dbErrMsg(err)
	}
	xp, _ := b.levelRepo.GetMemberXP(qCtx, guildID, userID)
	bal, _ := b.econRepo.GetBalance(qCtx, guildID, userID)
	rep, _ := b.repRepo.GetTotal(qCtx, guildID, userID)

	level := 1
	var totalXP int64
	if xp != nil {
		level = xp.Level
		totalXP = xp.TotalXP
	}

	bio, favAnime, favChar, title := "Belum diatur", "-", "-", "-"
	if prof != nil {
		if prof.Bio != "" {
			bio = prof.Bio
		}
		if prof.FavoriteAnime != "" {
			favAnime = prof.FavoriteAnime
		}
		if prof.FavoriteCharacter != "" {
			favChar = prof.FavoriteCharacter
		}
		if prof.EquippedTitle != "" {
			title = prof.EquippedTitle
		}
	}

	return fmt.Sprintf("*Profil — %s*\nBio: %s\nTitle: %s\nLevel: %d (%d XP)\nAstra Coins: %d AC\nReputation: %d\nFavorite Anime: %s\nFavorite Character: %s",
		displayName, bio, title, level, totalXP, bal, rep, favAnime, favChar)
}

func (b *Bot) handleEditProfile(ctx context.Context, evt *events.Message, arg string) string {
	parts := strings.SplitN(strings.TrimSpace(arg), " ", 2)
	if len(parts) < 2 || strings.TrimSpace(parts[1]) == "" {
		return fmt.Sprintf("Gunakan: `%sedit-profile <bio|anime|character> <nilai>`", b.prefix)
	}

	field := strings.ToLower(parts[0])
	val := strings.TrimSpace(parts[1])
	guildID, guildName, userID, _ := waContextIDs(evt)

	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	prof, err := b.profileRepo.Get(qCtx, guildID, userID)
	if err != nil {
		return b.dbErrMsg(err)
	}
	if prof == nil {
		prof = &models.SocialProfile{GuildID: guildID, UserID: userID}
	}

	switch field {
	case "bio":
		if len(val) > 250 {
			val = val[:250]
		}
		prof.Bio = val
	case "anime":
		prof.FavoriteAnime = val
	case "character":
		prof.FavoriteCharacter = val
	default:
		return fmt.Sprintf("Field tidak dikenal. Pilih: `bio`, `anime`, atau `character`.")
	}

	if err := b.profileRepo.Upsert(qCtx, guildName, prof); err != nil {
		return b.dbErrMsg(err)
	}
	return "Profil berhasil diperbarui!"
}

func (b *Bot) handleBirthday(ctx context.Context, evt *events.Message, arg string) string {
	parts := strings.Fields(arg)
	guildID, guildName, userID, displayName := waContextIDs(evt)
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if len(parts) >= 2 && strings.ToLower(parts[0]) == "set" {
		parsed, err := time.Parse("2006-01-02", parts[1])
		if err != nil {
			return fmt.Sprintf("Format tanggal salah. Gunakan `%sbirthday set YYYY-MM-DD` (contoh: `2002-08-17`).", b.prefix)
		}
		prof, err := b.profileRepo.Get(qCtx, guildID, userID)
		if err != nil {
			return b.dbErrMsg(err)
		}
		if prof == nil {
			prof = &models.SocialProfile{GuildID: guildID, UserID: userID}
		}
		prof.Birthday = &parsed
		if err := b.profileRepo.Upsert(qCtx, guildName, prof); err != nil {
			return b.dbErrMsg(err)
		}
		return fmt.Sprintf("Birthday *%s* disimpan: *%s*", displayName, parsed.Format("02 January 2006"))
	}

	prof, err := b.profileRepo.Get(qCtx, guildID, userID)
	if err != nil {
		return b.dbErrMsg(err)
	}
	if prof == nil || prof.Birthday == nil {
		return fmt.Sprintf("Birthday belum diatur. Gunakan `%sbirthday set YYYY-MM-DD`.", b.prefix)
	}
	return fmt.Sprintf("Birthday *%s*: *%s*", displayName, prof.Birthday.Format("02 January"))
}

func (b *Bot) handleAchievements(ctx context.Context, evt *events.Message) string {
	guildID, _, userID, displayName := waContextIDs(evt)
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	defs, err := b.achRepo.ListActive(qCtx)
	if err != nil {
		return b.dbErrMsg(err)
	}
	unlocks, err := b.achRepo.ListUserUnlocks(qCtx, guildID, userID)
	if err != nil {
		return b.dbErrMsg(err)
	}

	unlockedMap := make(map[int64]bool, len(unlocks))
	for _, u := range unlocks {
		unlockedMap[u.AchievementID] = true
	}

	lines := []string{fmt.Sprintf("*Achievements — %s*", displayName)}
	for _, d := range defs {
		mark := "[ ]"
		if unlockedMap[d.ID] {
			mark = "[Unlocked]"
		}
		lines = append(lines, fmt.Sprintf("%s *%s* — %s (+%d AC)", mark, d.Name, d.Description, d.RewardCoins))
	}
	return strings.Join(lines, "\n")
}

func (b *Bot) handleCollection(ctx context.Context, evt *events.Message) string {
	guildID, _, userID, displayName := waContextIDs(evt)
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	chars, err := b.colRepo.ListUserCollection(qCtx, guildID, userID)
	if err != nil {
		return b.dbErrMsg(err)
	}
	if len(chars) == 0 {
		return "Belum ada karakter terbuka. Capai achievement untuk membuka karakter!"
	}

	lines := []string{fmt.Sprintf("*Koleksi Karakter — %s*", displayName)}
	for _, ch := range chars {
		lines = append(lines, fmt.Sprintf("• *%s* (%s) — %s", ch.Name, ch.AnimeName, ch.Rarity))
	}
	return strings.Join(lines, "\n")
}

func (b *Bot) handleRep(ctx context.Context, evt *events.Message, arg string) string {
	parts := strings.Fields(arg)
	if len(parts) == 0 {
		return fmt.Sprintf("Gunakan:\n• `%srep give <nomor/tag>`\n• `%srep profile`\n• `%srep leaderboard`", b.prefix, b.prefix, b.prefix)
	}

	guildID, guildName, userID, displayName := waContextIDs(evt)
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	switch strings.ToLower(parts[0]) {
	case "give":
		if len(parts) < 2 {
			return fmt.Sprintf("Gunakan: `%srep give <nomor>`", b.prefix)
		}
		target := strings.TrimPrefix(parts[1], "@")
		if target == userID {
			return "Tidak bisa memberi reputasi kepada diri sendiri."
		}
		now := time.Now().In(time.FixedZone("WIB", 7*3600))
		awardedOn := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
		if err := b.repRepo.Give(qCtx, guildID, guildName, userID, target, awardedOn); err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "duplicate") || strings.Contains(err.Error(), "23505") {
				return "Anda sudah memberikan reputasi hari ini. Coba lagi besok!"
			}
			return b.dbErrMsg(err)
		}
		return fmt.Sprintf("*+1 Reputasi* diberikan oleh *%s* kepada +%s!", displayName, target)

	case "profile":
		total, err := b.repRepo.GetTotal(qCtx, guildID, userID)
		if err != nil {
			return b.dbErrMsg(err)
		}
		return fmt.Sprintf("Total reputasi *%s*: *%d* poin.", displayName, total)

	case "leaderboard":
		rows, err := b.repRepo.Leaderboard(qCtx, guildID, 10)
		if err != nil {
			return b.dbErrMsg(err)
		}
		if len(rows) == 0 {
			return "Belum ada reputasi tercatat di chat ini."
		}
		lines := []string{"*Reputation Leaderboard*"}
		for idx, r := range rows {
			lines = append(lines, fmt.Sprintf("#%d +%s — %d rep", idx+1, r.UserID, r.Total))
		}
		return strings.Join(lines, "\n")
	default:
		return fmt.Sprintf("Subcommand tidak dikenal. Gunakan `give`, `profile`, atau `leaderboard`.")
	}
}

func (b *Bot) handleEconomy(ctx context.Context, evt *events.Message, arg string) string {
	parts := strings.Fields(arg)
	if len(parts) == 0 {
		return fmt.Sprintf("Gunakan:\n• `%seconomy balance`\n• `%seconomy daily`\n• `%seconomy shop`\n• `%seconomy buy <kode>`\n• `%seconomy inventory`\n• `%seconomy history`", b.prefix, b.prefix, b.prefix, b.prefix, b.prefix, b.prefix)
	}

	guildID, guildName, userID, displayName := waContextIDs(evt)
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	switch strings.ToLower(parts[0]) {
	case "balance":
		bal, err := b.econRepo.GetBalance(qCtx, guildID, userID)
		if err != nil {
			return b.dbErrMsg(err)
		}
		return fmt.Sprintf("Saldo Astra Coins *%s*: *%d AC*", displayName, bal)

	case "daily":
		now := time.Now().In(time.FixedZone("WIB", 7*3600))
		streak, reward, bal, already, err := b.econRepo.ClaimDaily(qCtx, guildID, guildName, userID, now, 100)
		if err != nil {
			return b.dbErrMsg(err)
		}
		if already {
			return "Anda sudah mengklaim daily reward hari ini. Kembali lagi besok!"
		}
		_, _, _ = b.levelRepo.AwardXP(qCtx, guildID, guildName, userID, "DAILY", 50, false, fmt.Sprintf("daily:%s", now.Format("2006-01-02")))
		return fmt.Sprintf("*Daily Reward Diklaim!*\n+%d AC & +50 XP\nStreak: %d hari\nSaldo sekarang: *%d AC*", reward, streak, bal)

	case "shop":
		items, err := b.econRepo.ListShopItems(qCtx)
		if err != nil {
			return b.dbErrMsg(err)
		}
		if len(items) == 0 {
			return "Belum ada item tersedia di shop."
		}
		lines := []string{"*Astra Shop*"}
		for _, it := range items {
			lines = append(lines, fmt.Sprintf("• `%s` — *%s* (%d AC)\n  %s", it.Code, it.Name, it.Price, it.Description))
		}
		return strings.Join(lines, "\n")

	case "buy":
		if len(parts) < 2 {
			return fmt.Sprintf("Gunakan: `%seconomy buy <kode_item>`", b.prefix)
		}
		code := parts[1]
		refKey := fmt.Sprintf("wa-buy:%s:%s", code, evt.Info.ID)
		item, rem, err := b.econRepo.Purchase(qCtx, guildID, guildName, userID, code, refKey)
		if err != nil {
			if errors.Is(err, economy.ErrInsufficientFunds) {
				return "Saldo Astra Coins Anda belum mencukupi."
			}
			return b.dbErrMsg(err)
		}
		return fmt.Sprintf("Berhasil membeli *%s* (%d AC)!\nSisa saldo: *%d AC*", item.Name, item.Price, rem)

	case "inventory":
		items, err := b.econRepo.ListInventory(qCtx, guildID, userID)
		if err != nil {
			return b.dbErrMsg(err)
		}
		if len(items) == 0 {
			return "Inventory Anda masih kosong."
		}
		lines := []string{fmt.Sprintf("*Inventory — %s*", displayName)}
		for _, it := range items {
			lines = append(lines, fmt.Sprintf("• *%s* (%s) ×%d", it.Name, it.ItemType, it.Quantity))
		}
		return strings.Join(lines, "\n")

	case "history":
		rows, err := b.econRepo.ListHistory(qCtx, guildID, userID, 10)
		if err != nil {
			return b.dbErrMsg(err)
		}
		if len(rows) == 0 {
			return "Belum ada riwayat transaksi Astra Coins."
		}
		lines := []string{"*Riwayat Astra Coins*"}
		for _, tx := range rows {
			sign := "+"
			if tx.Amount < 0 {
				sign = ""
			}
			lines = append(lines, fmt.Sprintf("%s%d AC [%s] — %s", sign, tx.Amount, tx.TransactionType, tx.Description))
		}
		return strings.Join(lines, "\n")

	default:
		return "Subcommand tidak dikenal. Gunakan `balance`, `daily`, `shop`, `buy`, `inventory`, atau `history`."
	}
}

func (b *Bot) dbErrMsg(err error) string {
	if errors.Is(err, repositories.ErrDatabaseUnavailable) {
		return "Database belum dikonfigurasi (`DATABASE_URL` kosong)."
	}
	b.logger.Error().Err(err).Msg("whatsapp database error")
	return fmt.Sprintf("Terjadi kendala saat mengakses database: `%v`", err)
}
