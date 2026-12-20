package whatsapp

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"go.mau.fi/whatsmeow"
	waProto "go.mau.fi/whatsmeow/binary/proto"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

func (b *Bot) replyImageURL(ctx context.Context, chat types.JID, quoted *events.Message, imageURL, caption string) bool {
	if imageURL == "" {
		return false
	}

	dlCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(dlCtx, http.MethodGet, imageURL, nil)
	if err != nil {
		return false
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		if resp != nil {
			_ = resp.Body.Close()
		}
		return false
	}
	defer func() { _ = resp.Body.Close() }()

	data, err := io.ReadAll(io.LimitReader(resp.Body, 5<<20))
	if err != nil || len(data) == 0 {
		return false
	}

	mimeType := http.DetectContentType(data)
	uploaded, err := b.client.Upload(dlCtx, data, whatsmeow.MediaImage)
	if err != nil {
		b.logger.Warn().Err(err).Msg("failed to upload whatsapp image")
		return false
	}

	_, err = b.client.SendMessage(dlCtx, chat, &waProto.Message{
		ImageMessage: &waProto.ImageMessage{
			Caption:       proto.String(caption),
			Mimetype:      proto.String(mimeType),
			URL:           proto.String(uploaded.URL),
			DirectPath:    proto.String(uploaded.DirectPath),
			MediaKey:      uploaded.MediaKey,
			FileEncSHA256: uploaded.FileEncSHA256,
			FileSHA256:    uploaded.FileSHA256,
			FileLength:    proto.Uint64(uint64(len(data))),
			ContextInfo:   buildReplyContext(quoted),
		},
	})
	if err != nil {
		b.logger.Warn().Err(err).Msg("failed to send whatsapp image")
		return false
	}
	return true
}

func (b *Bot) handleSticker(ctx context.Context, evt *events.Message) string {
	var imgMsg *waProto.ImageMessage
	if evt.Message != nil {
		imgMsg = evt.Message.GetImageMessage()
	}
	if imgMsg == nil {
		return fmt.Sprintf("Kirim gambar dengan caption `%ssticker` untuk mengubahnya menjadi stiker.", b.prefix)
	}

	cwebpPath, cwebpErr := exec.LookPath("cwebp")
	ffmpegPath, ffmpegErr := exec.LookPath("ffmpeg")
	if cwebpErr != nil && ffmpegErr != nil {
		return "Konversi stiker membutuhkan `cwebp` atau `ffmpeg`. Jalankan: `sudo apt install -y webp`."
	}

	dlCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	raw, err := b.client.Download(dlCtx, imgMsg)
	if err != nil {
		b.logger.Warn().Err(err).Msg("failed to download image for sticker")
		return "Gagal mengunduh gambar dari WhatsApp."
	}

	tmpDir, err := os.MkdirTemp("", "wa-sticker-*")
	if err != nil {
		return "Gagal menyiapkan file sementara untuk stiker."
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	inPath := filepath.Join(tmpDir, "input.img")
	outPath := filepath.Join(tmpDir, "output.webp")
	if err := os.WriteFile(inPath, raw, 0o600); err != nil {
		return "Gagal menulis gambar sementara."
	}

	var cmd *exec.Cmd
	if cwebpErr == nil {
		cmd = exec.CommandContext(dlCtx, cwebpPath, "-q", "80", "-resize", "512", "512", inPath, "-o", outPath)
	} else {
		cmd = exec.CommandContext(dlCtx, ffmpegPath, "-y", "-i", inPath, "-vf", "scale=512:512:force_original_aspect_ratio=decrease", "-lossless", "0", "-q:v", "80", outPath)
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		b.logger.Warn().Err(err).Bytes("output", out).Msg("sticker conversion failed")
		return "Gagal mengonversi gambar menjadi stiker WebP."
	}

	webpData, err := os.ReadFile(outPath)
	if err != nil {
		return "Gagal membaca hasil stiker WebP."
	}

	uploaded, err := b.client.Upload(dlCtx, webpData, whatsmeow.MediaImage)
	if err != nil {
		return "Gagal mengunggah stiker ke WhatsApp."
	}

	_, err = b.client.SendMessage(dlCtx, evt.Info.Chat, &waProto.Message{
		StickerMessage: &waProto.StickerMessage{
			URL:           proto.String(uploaded.URL),
			DirectPath:    proto.String(uploaded.DirectPath),
			MediaKey:      uploaded.MediaKey,
			Mimetype:      proto.String("image/webp"),
			FileEncSHA256: uploaded.FileEncSHA256,
			FileSHA256:    uploaded.FileSHA256,
			FileLength:    proto.Uint64(uint64(len(webpData))),
			ContextInfo:   buildReplyContext(evt),
		},
	})
	if err != nil {
		b.logger.Warn().Err(err).Msg("failed to send whatsapp sticker")
		return "Gagal mengirim stiker ke chat."
	}
	return ""
}
