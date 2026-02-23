-- Enable required extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS vector;

-- Players
CREATE TABLE IF NOT EXISTS players (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    username    TEXT NOT NULL UNIQUE,
    rating      INT NOT NULL DEFAULT 0,
    title       TEXT,
    country     TEXT,
    metadata    JSONB NOT NULL DEFAULT '{}',
    -- Generated column (PostgreSQL 17 feature)
    display_name TEXT GENERATED ALWAYS AS (
        CASE WHEN title IS NOT NULL THEN title || ' ' || username ELSE username END
    ) STORED,
    joined_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_players_rating ON players(rating DESC);
CREATE INDEX idx_players_metadata ON players USING gin(metadata);

-- Matches
CREATE TABLE IF NOT EXISTS matches (
    id           UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    chess_url    TEXT UNIQUE,
    white_player TEXT NOT NULL,
    black_player TEXT NOT NULL,
    result       TEXT NOT NULL,
    opening      TEXT,
    moves        INT NOT NULL DEFAULT 0,
    time_class   TEXT,
    rated        BOOLEAN NOT NULL DEFAULT true,
    pgn          TEXT,
    played_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_matches_white ON matches(white_player);
CREATE INDEX idx_matches_black ON matches(black_player);
CREATE INDEX idx_matches_played_at ON matches(played_at DESC);

-- Player composition embeddings (pgvector)
CREATE TABLE IF NOT EXISTS player_embeddings (
    id            UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    player_id     UUID NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    embedding     vector(768) NOT NULL,
    model_version TEXT NOT NULL DEFAULT 'text-embedding-004',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- HNSW index for fast approximate nearest-neighbour search
-- Better than IVFFlat for < 1M vectors
CREATE INDEX idx_player_embeddings_hnsw ON player_embeddings
USING hnsw (embedding vector_cosine_ops)
WITH (m = 16, ef_construction = 64);

-- Match insights (AI analysis output)
CREATE TABLE IF NOT EXISTS match_insights (
    id               UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    match_id         UUID REFERENCES matches(id) ON DELETE CASCADE,
    player_username  TEXT NOT NULL,
    strengths        TEXT[] NOT NULL DEFAULT '{}',
    weaknesses       TEXT[] NOT NULL DEFAULT '{}',
    opening_mastery  NUMERIC(4,3) NOT NULL DEFAULT 0 CHECK (opening_mastery BETWEEN 0 AND 1),
    endgame_rating   NUMERIC(4,3) NOT NULL DEFAULT 0 CHECK (endgame_rating BETWEEN 0 AND 1),
    aggression_index NUMERIC(4,3) NOT NULL DEFAULT 0 CHECK (aggression_index BETWEEN 0 AND 1),
    confidence_score NUMERIC(4,3) NOT NULL DEFAULT 0 CHECK (confidence_score BETWEEN 0 AND 1),
    generated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_insights_player ON match_insights(player_username);
CREATE INDEX idx_insights_generated_at ON match_insights(generated_at DESC);

-- Leaderboard (materialized from player stats)
CREATE TABLE IF NOT EXISTS leaderboard (
    username     TEXT PRIMARY KEY,
    rating       INT NOT NULL DEFAULT 0,
    score        NUMERIC(10,4) NOT NULL DEFAULT 0,
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
