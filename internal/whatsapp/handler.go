package whatsapp

import (
	"context"
	"errors"
	"fmt"
	"runtime/debug"
	"strings"
	"time"

	waProto "go.mau.fi/whatsmeow/binary/proto"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"

	"discord-bot/internal/database/models"
	"discord-bot/internal/modules/anime"
	"discord-bot/internal/services/anilist"
)

func (b *Bot) handleMessage(ctx context.Context, evt *events.Message) {
	if evt.Info.IsFromMe || evt.Info.Chat.User == "status" {
		return
	}

	defer func() {
		if r := recover(); r != nil {
			b.logger.Error().
				Interface("panic", r).
				Bytes("stack", debug.Stack()).
				Str("chat", evt.Info.Chat.String()).
				Msg("recovered from panic in whatsapp handler")
			b.replyQuoted(ctx, evt, "*Eksekusi Gagal*\nTerjadi kesalahan internal saat memproses perintah ini. Silakan coba lagi.")
		}
	}()

	text := extractText(evt)
	if !strings.HasPrefix(text, b.prefix) {
		b.processMessageXP(ctx, evt, text)
		return
	}

	body := strings.TrimSpace(strings.TrimPrefix(text, b.prefix))
	if body == "" {
		return
	}

	parts := strings.SplitN(body, " ", 2)
	cmd := strings.ToLower(parts[0])
	arg := ""
	if len(parts) > 1 {
		arg = strings.TrimSpace(parts[1])
	}

	var reply string
	switch cmd {
	case "ping":
		reply = b.pingText()
	case "menu", "help":
		reply = b.menuText()
	case "anime":
		reply = b.handleMedia(ctx, evt, "ANIME", arg)
	case "manga":
		reply = b.handleMedia(ctx, evt, "MANGA", arg)
	case "character":
		reply = b.handleCharacter(ctx, evt, arg)
	case "seasonal":
		reply = b.handleSeasonal(ctx)
	case "schedule":
		reply = b.handleSchedule(ctx)
	case "random-anime":
		reply = b.handleRandomAnime(ctx, evt, arg)
	case "studio":
		reply = b.handleStudio(ctx, arg)
	case "sticker":
		reply = b.handleSticker(ctx, evt)
	case "subscribe":
		reply = b.handleSubscribe(ctx, evt, arg)
	case "unsubscribe":
		reply = b.handleUnsubscribe(ctx, evt, arg)
	case "subscriptions":
		reply = b.handleSubscriptions(ctx, evt)
	case "rank":
		reply = b.handleRank(ctx, evt)
	case "leaderboard":
		reply = b.handleLeaderboard(ctx, evt)
	case "profile":
		reply = b.handleProfile(ctx, evt)
	case "edit-profile":
		reply = b.handleEditProfile(ctx, evt, arg)
	case "birthday":
		reply = b.handleBirthday(ctx, evt, arg)
	case "achievements":
		reply = b.handleAchievements(ctx, evt)
	case "collection":
		reply = b.handleCollection(ctx, evt)
	case "rep":
		reply = b.handleRep(ctx, evt, arg)
	case "economy":
		reply = b.handleEconomy(ctx, evt, arg)
	case "pet":
		reply = b.handlePet(ctx, evt, arg)
	default:
		return
	}

	if reply != "" {
		b.replyQuoted(ctx, evt, reply)
	}
}

func (b *Bot) pingText() string {
	dbStatus := "Belum terhubung"
	if b.hasDB {
		dbStatus = "Terhubung (PostgreSQL)"
	}
	uptime := time.Since(b.startedAt).Round(time.Second)
	return fmt.Sprintf("*Pong! Anime Community Bot (WhatsApp)*\n\n• Status: *Aktif*\n• Uptime: `%s`\n• Database: *%s*\n• Prefix: `%s`\n\nKetik *%smenu* untuk melihat semua perintah.",
		uptime, dbStatus, b.prefix, b.prefix)
}

func extractText(evt *events.Message) string {
	if evt.Message == nil {
		return ""
	}
	if conv := evt.Message.GetConversation(); conv != "" {
		return conv
	}
	if ext := evt.Message.GetExtendedTextMessage(); ext != nil {
		return ext.GetText()
	}
	if img := evt.Message.GetImageMessage(); img != nil {
		return img.GetCaption()
	}
	return ""
}

func buildReplyContext(evt *events.Message) *waProto.ContextInfo {
	if evt == nil {
		return nil
	}
	return &waProto.ContextInfo{
		StanzaID:      proto.String(evt.Info.ID),
		Participant:   proto.String(evt.Info.Sender.ToNonAD().String()),
		QuotedMessage: evt.Message,
	}
}

func (b *Bot) replyQuoted(ctx context.Context, evt *events.Message, text string) {
	sendCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	_, err := b.client.SendMessage(sendCtx, evt.Info.Chat, &waProto.Message{
		ExtendedTextMessage: &waProto.ExtendedTextMessage{
			Text:        proto.String(text),
			ContextInfo: buildReplyContext(evt),
		},
	})
	if err != nil {
		b.logger.Warn().Err(err).Str("chat", evt.Info.Chat.String()).Msg("failed to send quoted whatsapp reply")
	}
}

func (b *Bot) reply(ctx context.Context, chat types.JID, text string) {
	sendCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	_, err := b.client.SendMessage(sendCtx, chat, &waProto.Message{
		Conversation: proto.String(text),
	})
	if err != nil {
		b.logger.Warn().Err(err).Str("chat", chat.String()).Msg("failed to send whatsapp reply")
	}
}

func (b *Bot) menuText() string {
	const tmpl = `*Anime Community Bot — WhatsApp Menu*

• *{p}ping* — Cek status bot
• *{p}menu* — Tampilkan daftar perintah
• *{p}anime <judul>* — Cari informasi anime
• *{p}manga <judul>* — Cari informasi manga
• *{p}character <nama>* — Cari profil karakter
• *{p}seasonal* — Anime populer musim ini
• *{p}schedule* — Jadwal tayang 24 jam ke depan
• *{p}random-anime [genre]* — Rekomendasi anime acak
• *{p}studio <nama>* — Cari studio animasi
• *{p}subscribe <judul>* / *{p}unsubscribe* — Reminder episode baru
• *{p}subscriptions* — Daftar langganan episode
• *{p}sticker* — Ubah gambar jadi stiker WhatsApp

*Social & Economy:*
• *{p}rank* / *{p}leaderboard* — Level & peringkat XP
• *{p}profile* / *{p}edit-profile* — Profil & bio
• *{p}birthday* — Atur/lihat ulang tahun
• *{p}achievements* / *{p}collection* — Pencapaian & koleksi
• *{p}rep* — Reputasi harian
• *{p}economy* — Astra Coins, daily, shop, inventory
• *{p}pet* — Pelihara Rakun virtual (adopt/feed/play/scavenge)`

	return strings.ReplaceAll(tmpl, "{p}", b.prefix)
}

func (b *Bot) handleMedia(ctx context.Context, evt *events.Message, mediaType, query string) string {
	if query == "" {
		return fmt.Sprintf("Gunakan: `%s%s <judul>`", b.prefix, strings.ToLower(mediaType))
	}
	qCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()

	m, err := b.anilist.SearchMedia(qCtx, mediaType, query)
	if err != nil {
		if errors.Is(err, anilist.ErrNotFound) {
			return fmt.Sprintf("Tidak ditemukan hasil untuk *%s*.", query)
		}
		b.logger.Error().Err(err).Str("type", mediaType).Str("query", query).Msg("wa SearchMedia failed")
		return "*Eksekusi Gagal*\nGagal mengambil data dari AniList. Coba beberapa saat lagi."
	}

	caption := fmt.Sprintf("*%s*\nFormat: %s | Score: %d%% | Status: %s\nGenres: %s\n\n%s\n\n%s",
		m.Title.DisplayTitle(), m.Format, m.AverageScore, m.Status,
		strings.Join(m.Genres, ", "), anime.CleanSynopsis(m.Description, 300), m.SiteURL)
	if b.replyImageURL(ctx, evt.Info.Chat, evt, m.CoverImage.Large, caption) {
		return ""
	}
	return caption
}

func (b *Bot) handleCharacter(ctx context.Context, evt *events.Message, query string) string {
	if query == "" {
		return fmt.Sprintf("Gunakan: `%scharacter <nama>`", b.prefix)
	}
	qCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()

	ch, err := b.anilist.SearchCharacter(qCtx, query)
	if err != nil {
		if errors.Is(err, anilist.ErrNotFound) {
			return fmt.Sprintf("Karakter *%s* tidak ditemukan.", query)
		}
		b.logger.Error().Err(err).Str("query", query).Msg("wa SearchCharacter failed")
		return "*Eksekusi Gagal*\nGagal mengambil data karakter dari AniList. Coba beberapa saat lagi."
	}

	caption := fmt.Sprintf("*%s* (%s)\nFavorites: %d\n\n%s\n\n%s",
		ch.Name.Full, ch.Name.Native, ch.Favourites, anime.CleanSynopsis(ch.Description, 300), ch.SiteURL)
	if b.replyImageURL(ctx, evt.Info.Chat, evt, ch.Image.Large, caption) {
		return ""
	}
	return caption
}

func (b *Bot) handleSeasonal(ctx context.Context) string {
	qCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()

	season, year := anilist.CurrentSeason(time.Now())
	list, err := b.anilist.SeasonalAnime(qCtx, season, year, 8)
	if err != nil || len(list) == 0 {
		return "Gagal mengambil daftar anime seasonal."
	}

	lines := []string{fmt.Sprintf("*Seasonal Anime — %s %d*", season, year)}
	for idx, item := range list {
		lines = append(lines, fmt.Sprintf("%d. %s (%d%%)", idx+1, item.Title.DisplayTitle(), item.AverageScore))
	}
	return strings.Join(lines, "\n")
}

func (b *Bot) handleSchedule(ctx context.Context) string {
	qCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()

	items, err := b.anilist.UpcomingSchedule(qCtx, 24*3600, 8)
	if err != nil || len(items) == 0 {
		return "Belum ada jadwal tayang dalam 24 jam ke depan."
	}

	lines := []string{"*Jadwal Tayang 24 Jam Ke Depan*"}
	for _, item := range items {
		t := time.Unix(item.AiringAt, 0).Local().Format("15:04")
		lines = append(lines, fmt.Sprintf("• %s — Ep %d (%s)", item.Media.Title.DisplayTitle(), item.Episode, t))
	}
	return strings.Join(lines, "\n")
}

func (b *Bot) handleRandomAnime(ctx context.Context, evt *events.Message, genre string) string {
	qCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()

	m, err := b.anilist.RandomAnime(qCtx, genre)
	if err != nil {
		return "Tidak ada anime acak yang cocok."
	}
	caption := fmt.Sprintf("*Random Pick: %s*\nScore: %d%% | Genres: %s\n\n%s\n\n%s",
		m.Title.DisplayTitle(), m.AverageScore, strings.Join(m.Genres, ", "), anime.CleanSynopsis(m.Description, 280), m.SiteURL)
	if b.replyImageURL(ctx, evt.Info.Chat, evt, m.CoverImage.Large, caption) {
		return ""
	}
	return caption
}

func (b *Bot) handleSubscribe(ctx context.Context, evt *events.Message, query string) string {
	if query == "" {
		return fmt.Sprintf("Gunakan: `%ssubscribe <judul_anime>`", b.prefix)
	}
	qCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()

	res, err := b.anilist.SearchMedia(qCtx, "ANIME", query)
	if err != nil {
		if errors.Is(err, anilist.ErrNotFound) {
			return fmt.Sprintf("Anime *%s* tidak ditemukan.", query)
		}
		return "Gagal mencari anime di AniList."
	}
	latestEp, _, _, _ := b.anilist.LatestAiredEpisode(qCtx, res.ID)
	err = b.subRepo.Subscribe(qCtx, &models.AnimeSubscription{
		Platform:       "whatsapp",
		TargetID:       evt.Info.Chat.String(),
		ChannelID:      evt.Info.Chat.String(),
		AnimeID:        res.ID,
		AnimeTitle:     res.Title.DisplayTitle(),
		LastNotifiedEp: latestEp,
	})
	if err != nil {
		return b.dbErrMsg(err)
	}
	return fmt.Sprintf("Reminder episode baru aktif untuk *%s*!", res.Title.DisplayTitle())
}

func (b *Bot) handleUnsubscribe(ctx context.Context, evt *events.Message, query string) string {
	if query == "" {
		return fmt.Sprintf("Gunakan: `%sunsubscribe <judul_anime>`", b.prefix)
	}
	qCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()

	res, err := b.anilist.SearchMedia(qCtx, "ANIME", query)
	if err != nil {
		return fmt.Sprintf("Anime *%s* tidak ditemukan.", query)
	}
	removed, err := b.subRepo.Unsubscribe(qCtx, "whatsapp", evt.Info.Chat.String(), res.ID)
	if err != nil {
		return b.dbErrMsg(err)
	}
	if removed == 0 {
		return fmt.Sprintf("*%s* belum terdaftar di chat ini.", res.Title.DisplayTitle())
	}
	return fmt.Sprintf("Berhenti memantau episode baru *%s*.", res.Title.DisplayTitle())
}

func (b *Bot) handleSubscriptions(ctx context.Context, evt *events.Message) string {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	subs, err := b.subRepo.ListByChannel(qCtx, "whatsapp", evt.Info.Chat.String())
	if err != nil {
		return b.dbErrMsg(err)
	}
	if len(subs) == 0 {
		return fmt.Sprintf("Belum ada anime yang dipantau. Gunakan `%ssubscribe <judul>`.", b.prefix)
	}
	lines := []string{"*Daftar Reminder Anime*"}
	for _, sub := range subs {
		lines = append(lines, fmt.Sprintf("• *%s* (last ep: %d)", sub.AnimeTitle, sub.LastNotifiedEp))
	}
	return strings.Join(lines, "\n")
}

func (b *Bot) handleStudio(ctx context.Context, query string) string {
	if query == "" {
		return fmt.Sprintf("Gunakan: `%sstudio <nama>`", b.prefix)
	}
	qCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()

	st, err := b.anilist.SearchStudio(qCtx, query)
	if err != nil {
		if errors.Is(err, anilist.ErrNotFound) {
			return fmt.Sprintf("Studio *%s* tidak ditemukan.", query)
		}
		return "Gagal mengambil data studio."
	}

	lines := []string{fmt.Sprintf("*Studio: %s* (Favorites: %d)", st.Name, st.Favourites)}
	for idx, w := range st.Media.Nodes {
		lines = append(lines, fmt.Sprintf("%d. %s (%d)", idx+1, w.Title.DisplayTitle(), w.SeasonYear))
	}
	return strings.Join(lines, "\n")
}
