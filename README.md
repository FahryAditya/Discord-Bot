# Anime Community Bot (Go)

Bot Discord komunitas anime yang modular, hemat RAM, dan siap deploy ke **Railway** dengan database **Supabase (PostgreSQL)**.

## Fitur Terpasang (Phase 1–4)

- **Phase 1 — Foundation:** `zerolog` structured logging, Dark Blue embed UI, cooldown & panic-recovery middleware, graceful shutdown.
- **Phase 2 — Database & Infrastructure:** Koneksi PostgreSQL (Supabase) + Bun ORM + Goose embedded migrations + `Dockerfile` & `railway.toml`.
- **Phase 3 — Community Management:** `/welcome` (`setup`, `goodbye`, `test`), `/autorole`, `/reactionrole` (tombol role), `/rules`, `/announcement`, `/serverinfo`, `/memberinfo`.
- **Phase 4 — Moderation & Security:** `/ban`, `/kick`, `/timeout`, `/warn`, `/warnings` (`list`, `clear`), `/purge`, `/modlogs` (`setup`, `recent`), serta AutoMod (Anti-Spam, Anti-Raid, Anti-Phishing).
- **Phase 5 — Anime Integration (AniList GraphQL):** `/anime`, `/manga`, `/character`, `/seasonal`, `/schedule`, `/random-anime`, `/studio` dengan TTL cache.
- **Phase 6 — Social Module v1.0:** Progressive XP (`MessageCreate` 60s cooldown), `/rank`, `/leaderboard`, `/profile`, `/edit-profile`, `/birthday`, `/achievements`, `/collection`, `/rep` (`give`, `profile`, `leaderboard`), dan `/economy` (`balance`, `daily`, `shop`, `buy`, `inventory`, `history`).

## Persiapan & Menjalankan Bot (WSL)

1. Salin `.env.example` menjadi `.env`:
   ```bash
   cp .env.example .env
   ```
2. Isi variabel di `.env`:
   - `DISCORD_BOT_TOKEN` dari [Discord Developer Portal](https://discord.com/developers/applications)
   - `DISCORD_GUILD_ID` (opsional, untuk sinkronisasi slash command instan saat dev)
   - `DATABASE_URL` (connection string PostgreSQL dari Supabase; gunakan Session Pooler atau Direct URL dengan `sslmode=require`)
3. Di **Discord Developer Portal → Bot → Privileged Gateway Intents**, aktifkan:
   - **Server Members Intent** (untuk welcome, autorole, anti-raid)
   - **Message Content Intent** (untuk anti-spam & anti-phishing)
4. Jalankan bot:
   ```bash
   go run ./cmd/bot
   ```
5. Jalankan unit tests:
   ```bash
   go test -v ./...
   ```
