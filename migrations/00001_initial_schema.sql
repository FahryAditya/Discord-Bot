-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS guilds (
    id                 TEXT PRIMARY KEY,
    name               TEXT NOT NULL DEFAULT '',
    mod_log_channel_id TEXT NOT NULL DEFAULT '',
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS welcome_settings (
    guild_id           TEXT PRIMARY KEY REFERENCES guilds(id) ON DELETE CASCADE,
    enabled            BOOLEAN NOT NULL DEFAULT FALSE,
    channel_id         TEXT NOT NULL DEFAULT '',
    message            TEXT NOT NULL DEFAULT 'Selamat datang, {user} di **{server}**!',
    goodbye_enabled    BOOLEAN NOT NULL DEFAULT FALSE,
    goodbye_channel_id TEXT NOT NULL DEFAULT '',
    goodbye_message    TEXT NOT NULL DEFAULT 'Sampai jumpa, **{username}**.',
    autorole_id        TEXT NOT NULL DEFAULT '',
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);


CREATE TABLE IF NOT EXISTS reaction_roles (
    id         BIGSERIAL PRIMARY KEY,
    guild_id   TEXT NOT NULL REFERENCES guilds(id) ON DELETE CASCADE,
    channel_id TEXT NOT NULL,
    message_id TEXT NOT NULL DEFAULT '',
    role_id    TEXT NOT NULL,
    label      TEXT NOT NULL,
    emoji      TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (guild_id, role_id)
);

CREATE TABLE IF NOT EXISTS warnings (
    id           BIGSERIAL PRIMARY KEY,
    guild_id     TEXT NOT NULL REFERENCES guilds(id) ON DELETE CASCADE,
    user_id      TEXT NOT NULL,
    moderator_id TEXT NOT NULL,
    reason       TEXT NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_warnings_guild_user ON warnings (guild_id, user_id);

CREATE TABLE IF NOT EXISTS moderation_logs (
    id           BIGSERIAL PRIMARY KEY,
    guild_id     TEXT NOT NULL REFERENCES guilds(id) ON DELETE CASCADE,
    action       TEXT NOT NULL,
    target_id    TEXT NOT NULL DEFAULT '',
    moderator_id TEXT NOT NULL,
    reason       TEXT NOT NULL DEFAULT '',
    metadata     JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_moderation_logs_guild_created ON moderation_logs (guild_id, created_at DESC);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS moderation_logs;
DROP TABLE IF EXISTS warnings;
DROP TABLE IF EXISTS reaction_roles;
DROP TABLE IF EXISTS welcome_settings;
DROP TABLE IF EXISTS guilds;
-- +goose StatementEnd
