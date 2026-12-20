package whatsapp

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.mau.fi/whatsmeow/types/events"

	"discord-bot/internal/database/models"
	"discord-bot/internal/modules/pet"
	"discord-bot/internal/modules/social/economy"
)

func (b *Bot) handlePet(ctx context.Context, evt *events.Message, arg string) string {
	parts := strings.Fields(arg)
	if len(parts) == 0 {
		p := b.prefix
		return fmt.Sprintf(`*Pet Rakun Menu*
• *%spet adopt [nama]* — Adopsi Rakun pertama (gratis)
• *%spet status* — Lihat status & mood Rakun
• *%spet feed* — Beri makan (-20 AC)
• *%spet play* — Ajak main (-20 Energi)
• *%spet sleep* — Istirahatkan (+50 Energi)
• *%spet scavenge* — Berburu koin (+15-45 AC)
• *%spet rename <nama>* — Ganti nama Rakun
• *%spet leaderboard* — Top 10 Rakun tertinggi`, p, p, p, p, p, p, p, p)
	}

	sub := strings.ToLower(parts[0])
	rest := ""
	if len(parts) > 1 {
		rest = strings.Join(parts[1:], " ")
	}

	guildID, guildName, userID, _ := waContextIDs(evt)
	qCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	switch sub {
	case "adopt":
		p, err := b.petSvc.Adopt(qCtx, guildID, guildName, userID, rest)
		if err != nil {
			if errors.Is(err, pet.ErrAlreadyPet) {
				return "Anda sudah mengadopsi Rakun di chat ini! Gunakan `!pet status`."
			}
			return b.dbErrMsg(err)
		}
		return formatPetText(p, "*Rakun Berhasil Diadopsi!*")

	case "status":
		p, err := b.petSvc.Status(qCtx, guildID, userID)
		if err != nil {
			return b.waPetErr(err)
		}
		return formatPetText(p, "*Status Rakun*")

	case "feed":
		p, lvlUp, err := b.petSvc.Feed(qCtx, guildID, guildName, userID)
		if err != nil {
			return b.waPetErr(err)
		}
		header := fmt.Sprintf("*%s Kenyang! (-%d AC)*", p.Name, pet.FeedCostAC)
		if lvlUp {
			header += fmt.Sprintf("\nLevel Up ke *Lv %d*!", p.Level)
		}
		return formatPetText(p, header)

	case "play":
		p, lvlUp, err := b.petSvc.Play(qCtx, guildID, userID)
		if err != nil {
			return b.waPetErr(err)
		}
		header := fmt.Sprintf("*Bermain dengan %s!*", p.Name)
		if lvlUp {
			header += fmt.Sprintf("\nLevel Up ke *Lv %d*!", p.Level)
		}
		return formatPetText(p, header)

	case "sleep":
		p, err := b.petSvc.Sleep(qCtx, guildID, userID)
		if err != nil {
			return b.waPetErr(err)
		}
		return formatPetText(p, fmt.Sprintf("*%s Sedang Istirahat (+50 Energi)*", p.Name))

	case "scavenge":
		p, reward, lvlUp, err := b.petSvc.Scavenge(qCtx, guildID, guildName, userID)
		if err != nil {
			return b.waPetErr(err)
		}
		header := fmt.Sprintf("*%s Menemukan +%d AC!*", p.Name, reward)
		if lvlUp {
			header += fmt.Sprintf("\nLevel Up ke *Lv %d*!", p.Level)
		}
		return formatPetText(p, header)

	case "rename":
		if rest == "" {
			return fmt.Sprintf("Gunakan: `%spet rename <nama_baru>`", b.prefix)
		}
		p, err := b.petSvc.Rename(qCtx, guildID, userID, rest)
		if err != nil {
			return b.waPetErr(err)
		}
		return fmt.Sprintf("Nama Rakun Anda sekarang *%s*!", p.Name)

	case "leaderboard":
		rows, err := b.petSvc.Leaderboard(qCtx, guildID, 10)
		if err != nil {
			return b.dbErrMsg(err)
		}
		if len(rows) == 0 {
			return "Belum ada Rakun di chat ini. Adopsi dengan `!pet adopt`!"
		}
		lines := []string{"*Rakun Leaderboard*"}
		for idx, r := range rows {
			lines = append(lines, fmt.Sprintf("#%d *%s* (+%s) — %s · Lv %d (%d XP)", idx+1, r.Name, r.UserID, pet.StageName(r.Level), r.Level, r.XP))
		}
		return strings.Join(lines, "\n")

	default:
		return fmt.Sprintf("Subcommand tidak dikenal. Ketik `%spet` untuk melihat daftar perintah.", b.prefix)
	}
}

func formatPetText(p *models.UserPet, header string) string {
	return fmt.Sprintf("%s\nNama: *%s* (%s)\nMood: *%s*\nLevel: *%d* (`%d/%d XP`)\nHunger: `%d/100` | Happiness: `%d/100` | Energy: `%d/100`",
		header, p.Name, pet.StageName(p.Level), pet.MoodLabel(p.Hunger, p.Happiness, p.Energy),
		p.Level, p.XP, pet.PetXPRequired(p.Level), p.Hunger, p.Happiness, p.Energy)
}

func (b *Bot) waPetErr(err error) string {
	var cdErr pet.CooldownError
	switch {
	case errors.Is(err, pet.ErrNoPet):
		return "Anda belum punya Rakun! Adopsi dulu dengan `!pet adopt`."
	case errors.Is(err, pet.ErrNotEnoughEgy):
		return "Energi Rakun tidak cukup! Gunakan `!pet sleep` dulu."
	case errors.Is(err, economy.ErrInsufficientFunds):
		return fmt.Sprintf("Butuh *%d AC* untuk memberi makan Rakun.", pet.FeedCostAC)
	case errors.As(err, &cdErr):
		return fmt.Sprintf("Rakun sedang istirahat, %s.", cdErr.Error())
	default:
		return b.dbErrMsg(err)
	}
}
