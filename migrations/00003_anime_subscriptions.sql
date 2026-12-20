-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS anime_subscriptions (
    id                 BIGSERIAL PRIMARY KEY,
    platform           VARCHAR(20) NOT NULL DEFAULT 'discord',
    target_id          TEXT NOT NULL,
    channel_id         TEXT NOT NULL,
    anime_id           INTEGER NOT NULL,
    anime_title        TEXT NOT NULL,
    last_notified_ep   INTEGER NOT NULL DEFAULT 0,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (platform, channel_id, anime_id)
);

CREATE INDEX IF NOT EXISTS idx_anime_subs_anime_id ON anime_subscriptions (anime_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS anime_subscriptions;
-- +goose StatementEnd
