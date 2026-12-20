-- +goose Up
-- +goose StatementBegin
ALTER TABLE guilds
    ADD COLUMN IF NOT EXISTS timezone TEXT NOT NULL DEFAULT 'Asia/Jakarta';

CREATE TABLE IF NOT EXISTS social_profiles (
    guild_id           TEXT NOT NULL REFERENCES guilds(id) ON DELETE CASCADE,
    user_id            TEXT NOT NULL,
    bio                VARCHAR(250) NOT NULL DEFAULT '',
    favorite_anime     TEXT NOT NULL DEFAULT '',
    favorite_character TEXT NOT NULL DEFAULT '',
    equipped_title     TEXT NOT NULL DEFAULT '',
    birthday           DATE,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (guild_id, user_id)
);

CREATE TABLE IF NOT EXISTS member_xp (
    guild_id           TEXT NOT NULL REFERENCES guilds(id) ON DELETE CASCADE,
    user_id            TEXT NOT NULL,
    total_xp           BIGINT NOT NULL DEFAULT 0,
    level              INTEGER NOT NULL DEFAULT 1,
    valid_messages     BIGINT NOT NULL DEFAULT 0,
    last_message_xp_at TIMESTAMPTZ,
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (guild_id, user_id),
    CHECK (total_xp >= 0),
    CHECK (level >= 1),
    CHECK (valid_messages >= 0)
);

CREATE INDEX IF NOT EXISTS idx_xp_leaderboard ON member_xp (guild_id, total_xp DESC);

CREATE TABLE IF NOT EXISTS xp_transactions (
    id              BIGSERIAL PRIMARY KEY,
    guild_id        TEXT NOT NULL REFERENCES guilds(id) ON DELETE CASCADE,
    user_id         TEXT NOT NULL,
    source          VARCHAR(40) NOT NULL,
    amount          BIGINT NOT NULL,
    idempotency_key TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (guild_id, user_id, idempotency_key)
);

CREATE TABLE IF NOT EXISTS achievements (
    id              BIGSERIAL PRIMARY KEY,
    code            VARCHAR(80) UNIQUE NOT NULL,
    name            VARCHAR(100) NOT NULL,
    description     TEXT NOT NULL DEFAULT '',
    condition_type  VARCHAR(50) NOT NULL,
    condition_value BIGINT NOT NULL,
    reward_coins    BIGINT NOT NULL DEFAULT 0,
    reward_title    TEXT NOT NULL DEFAULT '',
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS user_achievements (
    guild_id       TEXT NOT NULL REFERENCES guilds(id) ON DELETE CASCADE,
    user_id        TEXT NOT NULL,
    achievement_id BIGINT NOT NULL REFERENCES achievements(id) ON DELETE CASCADE,
    unlocked_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (guild_id, user_id, achievement_id)
);

CREATE TABLE IF NOT EXISTS character_catalog (
    id                      BIGSERIAL PRIMARY KEY,
    code                    VARCHAR(100) UNIQUE NOT NULL,
    name                    VARCHAR(150) NOT NULL,
    anime_name              VARCHAR(150) NOT NULL,
    image_url               TEXT NOT NULL DEFAULT '',
    rarity                  VARCHAR(30) NOT NULL,
    required_achievement_id BIGINT REFERENCES achievements(id) ON DELETE SET NULL,
    is_active               BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE IF NOT EXISTS character_collections (
    guild_id     TEXT NOT NULL REFERENCES guilds(id) ON DELETE CASCADE,
    user_id      TEXT NOT NULL,
    character_id BIGINT NOT NULL REFERENCES character_catalog(id) ON DELETE CASCADE,
    unlocked_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (guild_id, user_id, character_id)
);

CREATE TABLE IF NOT EXISTS reputation_events (
    id          BIGSERIAL PRIMARY KEY,
    guild_id    TEXT NOT NULL REFERENCES guilds(id) ON DELETE CASCADE,
    giver_id    TEXT NOT NULL,
    receiver_id TEXT NOT NULL,
    awarded_on  DATE NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (giver_id <> receiver_id),
    UNIQUE (guild_id, giver_id, awarded_on)
);

CREATE INDEX IF NOT EXISTS idx_rep_receiver ON reputation_events (guild_id, receiver_id);

CREATE TABLE IF NOT EXISTS wallets (
    guild_id   TEXT NOT NULL REFERENCES guilds(id) ON DELETE CASCADE,
    user_id    TEXT NOT NULL,
    balance    BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (guild_id, user_id),
    CHECK (balance >= 0)
);

CREATE TABLE IF NOT EXISTS economy_transactions (
    id               BIGSERIAL PRIMARY KEY,
    guild_id         TEXT NOT NULL REFERENCES guilds(id) ON DELETE CASCADE,
    user_id          TEXT NOT NULL,
    amount           BIGINT NOT NULL,
    transaction_type VARCHAR(40) NOT NULL,
    reference_key    TEXT NOT NULL,
    description      TEXT NOT NULL DEFAULT '',
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (guild_id, user_id, reference_key)
);

CREATE INDEX IF NOT EXISTS idx_economy_history ON economy_transactions (guild_id, user_id, created_at DESC);

CREATE TABLE IF NOT EXISTS daily_claims (
    guild_id     TEXT NOT NULL REFERENCES guilds(id) ON DELETE CASCADE,
    user_id      TEXT NOT NULL,
    claim_date   DATE NOT NULL,
    streak       INTEGER NOT NULL DEFAULT 1,
    reward_coins BIGINT NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (guild_id, user_id, claim_date)
);

CREATE TABLE IF NOT EXISTS shop_items (
    id          BIGSERIAL PRIMARY KEY,
    code        VARCHAR(80) UNIQUE NOT NULL,
    name        VARCHAR(120) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    item_type   VARCHAR(40) NOT NULL,
    price       BIGINT NOT NULL,
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    CHECK (price >= 0)
);

CREATE TABLE IF NOT EXISTS user_inventory (
    guild_id    TEXT NOT NULL REFERENCES guilds(id) ON DELETE CASCADE,
    user_id     TEXT NOT NULL,
    item_id     BIGINT NOT NULL REFERENCES shop_items(id) ON DELETE CASCADE,
    quantity    INTEGER NOT NULL DEFAULT 1,
    acquired_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (guild_id, user_id, item_id),
    CHECK (quantity > 0)
);

-- Seed initial achievements
INSERT INTO achievements (code, name, description, condition_type, condition_value, reward_coins, reward_title)
VALUES
    ('first_contact', 'First Contact', 'Kirim pesan valid pertama di server.', 'valid_messages', 1, 50, ''),
    ('active_member', 'Active Member', 'Kirim 100 pesan valid di server.', 'valid_messages', 100, 150, 'Active Member'),
    ('anime_enthusiast', 'Anime Enthusiast', 'Capai Level 10 di server.', 'level', 10, 250, 'Anime Enthusiast'),
    ('veteran', 'Veteran', 'Capai Level 25 di server.', 'level', 25, 400, 'Veteran'),
    ('community_legend', 'Community Legend', 'Capai Level 50 di server.', 'level', 50, 500, 'Community Legend')
ON CONFLICT (code) DO NOTHING;

-- Seed initial achievement-unlocked character catalog
INSERT INTO character_catalog (code, name, anime_name, rarity, required_achievement_id)
SELECT 'frieren', 'Frieren', 'Sousou no Frieren', 'SSR', id FROM achievements WHERE code = 'anime_enthusiast'
ON CONFLICT (code) DO NOTHING;

INSERT INTO character_catalog (code, name, anime_name, rarity, required_achievement_id)
SELECT 'gojo_satoru', 'Satoru Gojo', 'Jujutsu Kaisen', 'Epic', id FROM achievements WHERE code = 'veteran'
ON CONFLICT (code) DO NOTHING;

INSERT INTO character_catalog (code, name, anime_name, rarity, required_achievement_id)
SELECT 'anya_forger', 'Anya Forger', 'SPY x FAMILY', 'Rare', id FROM achievements WHERE code = 'active_member'
ON CONFLICT (code) DO NOTHING;

-- Seed initial cosmetic shop items
INSERT INTO shop_items (code, name, description, item_type, price)
VALUES
    ('theme_midnight', 'Midnight Blue Theme', 'Tema profil Dark Blue eksklusif.', 'profile_theme', 250),
    ('title_otaku_elite', 'Otaku Elite Title', 'Gelar khusus untuk profil server Anda.', 'title', 400),
    ('badge_astra_star', 'Astra Star Badge', 'Badge kosmetik bintang Astra.', 'badge', 300)
ON CONFLICT (code) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS user_inventory;
DROP TABLE IF EXISTS shop_items;
DROP TABLE IF EXISTS daily_claims;
DROP TABLE IF EXISTS economy_transactions;
DROP TABLE IF EXISTS wallets;
DROP TABLE IF EXISTS reputation_events;
DROP TABLE IF EXISTS character_collections;
DROP TABLE IF EXISTS character_catalog;
DROP TABLE IF EXISTS user_achievements;
DROP TABLE IF EXISTS achievements;
DROP TABLE IF EXISTS xp_transactions;
DROP TABLE IF EXISTS member_xp;
DROP TABLE IF EXISTS social_profiles;
ALTER TABLE guilds DROP COLUMN IF EXISTS timezone;
-- +goose StatementEnd
