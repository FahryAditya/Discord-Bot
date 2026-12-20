package moderation

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"

	"discord-bot/internal/bot"
	"discord-bot/internal/commands"
	"discord-bot/internal/database/models"
	"discord-bot/internal/middleware"
	"discord-bot/internal/ui"
)

func optionMap(opts []*discordgo.ApplicationCommandInteractionDataOption) map[string]*discordgo.ApplicationCommandInteractionDataOption {
	m := make(map[string]*discordgo.ApplicationCommandInteractionDataOption, len(opts))
	for _, opt := range opts {
		m[opt.Name] = opt
	}
	return m
}

func guildName(s *discordgo.Session, guildID string) string {
	if g, err := s.State.Guild(guildID); err == nil && g != nil {
		return g.Name
	}
	return "Server"
}

func (m *Module) validateTarget(s *discordgo.Session, i *discordgo.InteractionCreate, target *discordgo.User) bool {
	if target.ID == i.Member.User.ID {
		_ = bot.RespondError(s, i, "Tidak Diizinkan", "Anda tidak dapat menindak diri sendiri.")
		return false
	}
	if s.State != nil && s.State.User != nil && target.ID == s.State.User.ID {
		_ = bot.RespondError(s, i, "Tidak Diizinkan", "Anda tidak dapat menindak bot.")
		return false
	}
	return true
}

func (m *Module) banCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "ban",
			Description: "Ban member dari server",
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionUser, Name: "user", Description: "Member yang akan di-ban", Required: true},
				{Type: discordgo.ApplicationCommandOptionString, Name: "reason", Description: "Alasan ban", Required: false},
				{Type: discordgo.ApplicationCommandOptionInteger, Name: "delete_days", Description: "Hapus riwayat pesan (0-7 hari)", Required: false},
			},
		},
		Cooldown: 3 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			if !middleware.RequirePermission(s, i, discordgo.PermissionBanMembers, "Ban Members") {
				return nil
			}
			args := optionMap(i.ApplicationCommandData().Options)
			target := args["user"].UserValue(s)
			if !m.validateTarget(s, i, target) {
				return nil
			}

			reason := "Tidak ada alasan diberikan"
			if opt, ok := args["reason"]; ok && opt.StringValue() != "" {
				reason = opt.StringValue()
			}
			deleteDays := 0
			if opt, ok := args["delete_days"]; ok {
				v := int(opt.IntValue())
				if v >= 0 && v <= 7 {
					deleteDays = v
				}
			}

			if err := s.GuildBanCreateWithReason(i.GuildID, target.ID, reason, deleteDays); err != nil {
				return err
			}

			m.RecordAndNotify(s, i.GuildID, "BAN", target.ID, i.Member.User.ID, reason, map[string]any{"delete_days": deleteDays})
			return bot.RespondEmbed(s, i, ui.NewSuccessEmbed("Member Di-Ban", fmt.Sprintf("<@%s> telah di-ban.\n**Alasan:** %s", target.ID, reason)), false)
		},
	}
}

func (m *Module) kickCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "kick",
			Description: "Keluarkan member dari server",
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionUser, Name: "user", Description: "Member yang akan di-kick", Required: true},
				{Type: discordgo.ApplicationCommandOptionString, Name: "reason", Description: "Alasan kick", Required: false},
			},
		},
		Cooldown: 3 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			if !middleware.RequirePermission(s, i, discordgo.PermissionKickMembers, "Kick Members") {
				return nil
			}
			args := optionMap(i.ApplicationCommandData().Options)
			target := args["user"].UserValue(s)
			if !m.validateTarget(s, i, target) {
				return nil
			}

			reason := "Tidak ada alasan diberikan"
			if opt, ok := args["reason"]; ok && opt.StringValue() != "" {
				reason = opt.StringValue()
			}

			if err := s.GuildMemberDeleteWithReason(i.GuildID, target.ID, reason); err != nil {
				return err
			}

			m.RecordAndNotify(s, i.GuildID, "KICK", target.ID, i.Member.User.ID, reason, nil)
			return bot.RespondEmbed(s, i, ui.NewSuccessEmbed("Member Di-Kick", fmt.Sprintf("<@%s> telah dikeluarkan.\n**Alasan:** %s", target.ID, reason)), false)
		},
	}
}

func (m *Module) timeoutCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "timeout",
			Description: "Berikan timeout sementara ke member",
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionUser, Name: "user", Description: "Member target", Required: true},
				{Type: discordgo.ApplicationCommandOptionInteger, Name: "minutes", Description: "Durasi timeout dalam menit (1-40320)", Required: true},
				{Type: discordgo.ApplicationCommandOptionString, Name: "reason", Description: "Alasan timeout", Required: false},
			},
		},
		Cooldown: 3 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			if !middleware.RequirePermission(s, i, discordgo.PermissionModerateMembers, "Moderate Members") {
				return nil
			}
			args := optionMap(i.ApplicationCommandData().Options)
			target := args["user"].UserValue(s)
			if !m.validateTarget(s, i, target) {
				return nil
			}

			minutes := args["minutes"].IntValue()
			if minutes < 1 || minutes > 40320 {
				return bot.RespondError(s, i, "Durasi Tidak Valid", "Durasi timeout harus antara 1 hingga 40320 menit (28 hari).")
			}

			reason := "Tidak ada alasan diberikan"
			if opt, ok := args["reason"]; ok && opt.StringValue() != "" {
				reason = opt.StringValue()
			}

			until := time.Now().UTC().Add(time.Duration(minutes) * time.Minute)
			if err := s.GuildMemberTimeout(i.GuildID, target.ID, &until); err != nil {
				return err
			}

			m.RecordAndNotify(s, i.GuildID, "TIMEOUT", target.ID, i.Member.User.ID, reason, map[string]any{"minutes": minutes})
			return bot.RespondEmbed(s, i, ui.NewSuccessEmbed("Timeout Diterapkan", fmt.Sprintf("<@%s> di-timeout selama **%d menit**.\n**Alasan:** %s", target.ID, minutes, reason)), false)
		},
	}
}

func (m *Module) warnCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "warn",
			Description: "Berikan peringatan resmi kepada member",
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionUser, Name: "user", Description: "Member yang diperingatkan", Required: true},
				{Type: discordgo.ApplicationCommandOptionString, Name: "reason", Description: "Alasan peringatan", Required: true},
			},
		},
		Cooldown: 3 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			if !middleware.RequirePermission(s, i, discordgo.PermissionModerateMembers, "Moderate Members") {
				return nil
			}
			args := optionMap(i.ApplicationCommandData().Options)
			target := args["user"].UserValue(s)
			if !m.validateTarget(s, i, target) {
				return nil
			}

			reason := args["reason"].StringValue()
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			if err := m.repo.AddWarning(ctx, guildName(s, i.GuildID), &models.Warning{
				GuildID:     i.GuildID,
				UserID:      target.ID,
				ModeratorID: i.Member.User.ID,
				Reason:      reason,
			}); err != nil {
				return err
			}

			m.RecordAndNotify(s, i.GuildID, "WARN", target.ID, i.Member.User.ID, reason, nil)
			return bot.RespondEmbed(s, i, ui.NewSuccessEmbed("Peringatan Dicatat", fmt.Sprintf("<@%s> menerima peringatan.\n**Alasan:** %s", target.ID, reason)), false)
		},
	}
}

func (m *Module) warningsCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "warnings",
			Description: "Lihat atau hapus riwayat peringatan member",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionSubCommand,
					Name:        "list",
					Description: "Lihat daftar peringatan member",
					Options: []*discordgo.ApplicationCommandOption{
						{Type: discordgo.ApplicationCommandOptionUser, Name: "user", Description: "Member target", Required: true},
					},
				},
				{
					Type:        discordgo.ApplicationCommandOptionSubCommand,
					Name:        "clear",
					Description: "Hapus semua peringatan member",
					Options: []*discordgo.ApplicationCommandOption{
						{Type: discordgo.ApplicationCommandOptionUser, Name: "user", Description: "Member target", Required: true},
					},
				},
			},
		},
		Cooldown: 3 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			if !middleware.RequirePermission(s, i, discordgo.PermissionModerateMembers, "Moderate Members") {
				return nil
			}

			sub := i.ApplicationCommandData().Options[0]
			target := optionMap(sub.Options)["user"].UserValue(s)

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			if sub.Name == "clear" {
				deleted, err := m.repo.ClearWarnings(ctx, i.GuildID, target.ID)
				if err != nil {
					return err
				}
				m.RecordAndNotify(s, i.GuildID, "WARNINGS_CLEAR", target.ID, i.Member.User.ID, fmt.Sprintf("Cleared %d warning(s)", deleted), nil)
				return bot.RespondEmbed(s, i, ui.NewSuccessEmbed("Warnings Dihapus", fmt.Sprintf("**%d** peringatan milik <@%s> telah dihapus.", deleted, target.ID)), true)
			}

			list, err := m.repo.ListWarnings(ctx, i.GuildID, target.ID, 15)
			if err != nil {
				return err
			}
			if len(list) == 0 {
				return bot.RespondEmbed(s, i, ui.NewInfoEmbed("Riwayat Peringatan", fmt.Sprintf("<@%s> tidak memiliki peringatan.", target.ID)), true)
			}

			lines := make([]string, 0, len(list))
			for idx, w := range list {
				lines = append(lines, fmt.Sprintf("**%d.** %s — oleh <@%s> (<t:%d:R>)", idx+1, w.Reason, w.ModeratorID, w.CreatedAt.Unix()))
			}

			embed := ui.NewEmbed("Riwayat Peringatan — "+target.Username, strings.Join(lines, "\n"))
			return bot.RespondEmbed(s, i, embed, true)
		},
	}
}

func (m *Module) purgeCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "purge",
			Description: "Hapus beberapa pesan sekaligus di channel ini",
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionInteger, Name: "amount", Description: "Jumlah pesan yang dihapus (1-100)", Required: true},
			},
		},
		Cooldown: 5 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			if !middleware.RequirePermission(s, i, discordgo.PermissionManageMessages, "Manage Messages") {
				return nil
			}
			amount := int(optionMap(i.ApplicationCommandData().Options)["amount"].IntValue())
			if amount < 1 || amount > 100 {
				return bot.RespondError(s, i, "Jumlah Tidak Valid", "Jumlah pesan harus antara 1 hingga 100.")
			}

			msgs, err := s.ChannelMessages(i.ChannelID, amount, "", "", "")
			if err != nil {
				return err
			}

			ids := make([]string, 0, len(msgs))
			cutoff := time.Now().Add(-14 * 24 * time.Hour)
			for _, msg := range msgs {
				if msg.Timestamp.After(cutoff) {
					ids = append(ids, msg.ID)
				}
			}

			if len(ids) > 0 {
				if err := s.ChannelMessagesBulkDelete(i.ChannelID, ids); err != nil {
					return err
				}
			}

			m.RecordAndNotify(s, i.GuildID, "PURGE", "", i.Member.User.ID, fmt.Sprintf("Deleted %d messages in <#%s>", len(ids), i.ChannelID), map[string]any{"channel_id": i.ChannelID, "count": len(ids)})
			return bot.RespondEmbed(s, i, ui.NewSuccessEmbed("Pesan Dihapus", fmt.Sprintf("Berhasil menghapus **%d** pesan.", len(ids))), true)
		},
	}
}

func (m *Module) modLogsCommand() commands.Command {
	return commands.Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "modlogs",
			Description: "Atur channel mod-log atau lihat log moderasi terbaru",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionSubCommand,
					Name:        "setup",
					Description: "Atur channel tujuan audit log moderasi",
					Options: []*discordgo.ApplicationCommandOption{
						{Type: discordgo.ApplicationCommandOptionChannel, Name: "channel", Description: "Channel mod-log", Required: true},
					},
				},
				{
					Type:        discordgo.ApplicationCommandOptionSubCommand,
					Name:        "recent",
					Description: "Tampilkan 10 aktivitas moderasi terbaru",
				},
			},
		},
		Cooldown: 5 * time.Second,
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) error {
			if !middleware.RequirePermission(s, i, discordgo.PermissionManageGuild, "Manage Server") {
				return nil
			}

			sub := i.ApplicationCommandData().Options[0]
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			if sub.Name == "setup" {
				ch := optionMap(sub.Options)["channel"].ChannelValue(s)
				if err := m.guildRepo.SetModLogChannel(ctx, i.GuildID, guildName(s, i.GuildID), ch.ID); err != nil {
					return err
				}
				return bot.RespondEmbed(s, i, ui.NewSuccessEmbed("Mod-Log Diatur", fmt.Sprintf("Audit log moderasi akan dikirim ke <#%s>.", ch.ID)), true)
			}

			logs, err := m.repo.ListModLogs(ctx, i.GuildID, 10)
			if err != nil {
				return err
			}
			if len(logs) == 0 {
				return bot.RespondEmbed(s, i, ui.NewInfoEmbed("Moderation Logs", "Belum ada catatan moderasi."), true)
			}

			lines := make([]string, 0, len(logs))
			for _, entry := range logs {
				lines = append(lines, fmt.Sprintf("`[%s]` Target: %s · Mod: %s — %s (<t:%d:R>)",
					entry.Action, formatUserRef(entry.TargetID), formatUserRef(entry.ModeratorID), entry.Reason, entry.CreatedAt.Unix()))
			}

			return bot.RespondEmbed(s, i, ui.NewEmbed("Moderation Logs Terbaru", strings.Join(lines, "\n")), true)
		},
	}
}
