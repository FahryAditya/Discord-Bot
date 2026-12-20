-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS user_pets (
    guild_id         TEXT NOT NULL REFERENCES guilds(id) ON DELETE CASCADE,
    user_id          TEXT NOT NULL,
    species          VARCHAR(40) NOT NULL DEFAULT 'raccoon',
    name             VARCHAR(32) NOT NULL,
    level            INTEGER NOT NULL DEFAULT 1,
    xp               BIGINT NOT NULL DEFAULT 0,
    hunger           INTEGER NOT NULL DEFAULT 80,
    happiness        INTEGER NOT NULL DEFAULT 80,
    energy           INTEGER NOT NULL DEFAULT 80,
    last_fed_at      TIMESTAMPTZ,
    last_played_at   TIMESTAMPTZ,
    last_slept_at    TIMESTAMPTZ,
    last_scavenged_at TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (guild_id, user_id),
    CHECK (level >= 1),
    CHECK (xp >= 0),
    CHECK (hunger BETWEEN 0 AND 100),
    CHECK (happiness BETWEEN 0 AND 100),
    CHECK (energy BETWEEN 0 AND 100)
);

CREATE INDEX IF NOT EXISTS idx_user_pets_leaderboard
ON user_pets (guild_id, level DESC, xp DESC);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS user_pets;
-- +goose StatementEnd
