-- 0001_init.sql
-- Core schema for users, games, moves and statistics.
-- Designed to support future multiplayer (nullable opponent fields, indexes).

CREATE EXTENSION IF NOT EXISTS "pgcrypto";
CREATE EXTENSION IF NOT EXISTS "citext";

CREATE TABLE IF NOT EXISTS users (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email              CITEXT,
    display_name       TEXT        NOT NULL,
    avatar_url         TEXT        NOT NULL DEFAULT '',
    provider           TEXT        NOT NULL DEFAULT 'email',
    password_hash      TEXT        NOT NULL DEFAULT '',
    preferred_color    TEXT        NOT NULL DEFAULT 'white',
    default_difficulty TEXT        NOT NULL DEFAULT 'intermediate',
    theme              TEXT        NOT NULL DEFAULT 'system',
    notifications_on   BOOLEAN     NOT NULL DEFAULT TRUE,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS users_email_unique
    ON users (email) WHERE email IS NOT NULL;

CREATE TABLE IF NOT EXISTS games (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID        REFERENCES users (id) ON DELETE CASCADE,
    human_color     TEXT        NOT NULL,
    difficulty      TEXT        NOT NULL,
    status          TEXT        NOT NULL DEFAULT 'active',
    result          TEXT        NOT NULL DEFAULT 'in_progress',
    fen             TEXT        NOT NULL,
    pgn             TEXT        NOT NULL DEFAULT '',
    move_count      INTEGER     NOT NULL DEFAULT 0,
    turn_color      TEXT        NOT NULL DEFAULT 'white',
    in_check        BOOLEAN     NOT NULL DEFAULT FALSE,
    captured_by_you TEXT[]      NOT NULL DEFAULT '{}',
    captured_by_ai  TEXT[]      NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at    TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS games_user_id_idx     ON games (user_id);
CREATE INDEX IF NOT EXISTS games_status_idx      ON games (status);
CREATE INDEX IF NOT EXISTS games_created_at_idx  ON games (created_at DESC);

CREATE TABLE IF NOT EXISTS moves (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    game_id      UUID        NOT NULL REFERENCES games (id) ON DELETE CASCADE,
    ply          INTEGER     NOT NULL,
    color        TEXT        NOT NULL,
    uci          TEXT        NOT NULL,
    san          TEXT        NOT NULL,
    fen_after    TEXT        NOT NULL,
    is_capture   BOOLEAN     NOT NULL DEFAULT FALSE,
    is_check     BOOLEAN     NOT NULL DEFAULT FALSE,
    is_by_engine BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (game_id, ply)
);

CREATE INDEX IF NOT EXISTS moves_game_id_idx ON moves (game_id, ply);

CREATE TABLE IF NOT EXISTS statistics (
    user_id          UUID PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    games_played     INTEGER     NOT NULL DEFAULT 0,
    wins             INTEGER     NOT NULL DEFAULT 0,
    losses           INTEGER     NOT NULL DEFAULT 0,
    draws            INTEGER     NOT NULL DEFAULT 0,
    avg_duration_sec INTEGER     NOT NULL DEFAULT 0,
    favorite_opening TEXT        NOT NULL DEFAULT '',
    current_streak   INTEGER     NOT NULL DEFAULT 0,
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS refresh_tokens (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash TEXT        NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked    BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS refresh_tokens_user_idx ON refresh_tokens (user_id);
CREATE INDEX IF NOT EXISTS refresh_tokens_hash_idx ON refresh_tokens (token_hash);
