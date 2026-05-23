-- ============================================================
--  SigmaCards — initial schema
--  PostgreSQL 15+
-- ============================================================

CREATE EXTENSION IF NOT EXISTS pgcrypto;   -- gen_random_uuid()
CREATE EXTENSION IF NOT EXISTS pg_trgm;    -- trigram index for LIKE-search

-- ────────────────────────────────────────────────────────────
--  users
-- ────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS users (
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    username      TEXT        NOT NULL,
    email         TEXT        NOT NULL,
    password_hash TEXT        NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at    TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email
    ON users (email) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_users_deleted_at
    ON users (deleted_at);

-- ────────────────────────────────────────────────────────────
--  refresh_sessions
-- ────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS refresh_sessions (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash  TEXT        NOT NULL UNIQUE,
    user_agent  TEXT,
    ip_address  TEXT,
    expires_at  TIMESTAMPTZ NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_refresh_sessions_user_id
    ON refresh_sessions (user_id);

CREATE INDEX IF NOT EXISTS idx_refresh_sessions_expires_at
    ON refresh_sessions (expires_at);

-- ────────────────────────────────────────────────────────────
--  decks
-- ────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS decks (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    title       TEXT        NOT NULL,
    description TEXT,
    status      TEXT        NOT NULL DEFAULT 'private', -- 'private' | 'public'
    version     INT         NOT NULL DEFAULT 1,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at  TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_decks_user_id
    ON decks (user_id) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_decks_deleted_at
    ON decks (deleted_at);

-- ────────────────────────────────────────────────────────────
--  flashcards
-- ────────────────────────────────────────────────────────────
-- content JSONB structure:
--   { "front": [Block], "back": [Block] }
--   Block = { "id": str, "type": "text"|"image",
--             "content": str, "meta": {} }
CREATE TABLE IF NOT EXISTS flashcards (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    deck_id      UUID        NOT NULL REFERENCES decks (id) ON DELETE CASCADE,
    source_id    UUID,                             -- optional link to images table
    content      JSONB       NOT NULL,
    position     INT         NOT NULL DEFAULT 0,
    is_suspended BOOLEAN     NOT NULL DEFAULT false,
    version      INT         NOT NULL DEFAULT 1,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at   TIMESTAMPTZ,
    search_vector TSVECTOR                         -- populated by trigger below
);

CREATE INDEX IF NOT EXISTS idx_flashcards_deck_id
    ON flashcards (deck_id) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_flashcards_deleted_at
    ON flashcards (deleted_at);

CREATE INDEX IF NOT EXISTS idx_flashcards_search_vector
    ON flashcards USING GIN (search_vector);

CREATE INDEX IF NOT EXISTS idx_flashcards_content
    ON flashcards USING GIN (content);

-- Trigger: keep search_vector in sync with text blocks inside content JSONB.
-- Extracts all "content" string values from front[] and back[] block arrays.
CREATE OR REPLACE FUNCTION flashcards_search_vector_update()
RETURNS TRIGGER AS $$
DECLARE
    front_text TEXT;
    back_text  TEXT;
BEGIN
    SELECT string_agg(elem->>'content', ' ')
      INTO front_text
      FROM jsonb_array_elements(NEW.content->'front') AS elem
     WHERE elem->>'type' = 'text';

    SELECT string_agg(elem->>'content', ' ')
      INTO back_text
      FROM jsonb_array_elements(NEW.content->'back') AS elem
     WHERE elem->>'type' = 'text';

    NEW.search_vector :=
        setweight(to_tsvector('russian', coalesce(front_text, '')), 'A') ||
        setweight(to_tsvector('russian', coalesce(back_text,  '')), 'B') ||
        setweight(to_tsvector('english', coalesce(front_text, '')), 'A') ||
        setweight(to_tsvector('english', coalesce(back_text,  '')), 'B');

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER flashcards_search_vector_trigger
    BEFORE INSERT OR UPDATE OF content
    ON flashcards
    FOR EACH ROW
    EXECUTE FUNCTION flashcards_search_vector_update();

-- ────────────────────────────────────────────────────────────
--  user_cards  (FSRS v6 state per user × card pair)
-- ────────────────────────────────────────────────────────────
-- state:  0 = New | 1 = Learning | 2 = Review | 3 = Relearning
-- rating: 1 = Again | 2 = Hard | 3 = Good | 4 = Easy
CREATE TABLE IF NOT EXISTS user_cards (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID        NOT NULL REFERENCES users     (id) ON DELETE CASCADE,
    card_id     UUID        NOT NULL REFERENCES flashcards(id) ON DELETE CASCADE,
    state       INT         NOT NULL DEFAULT 0,
    stability   FLOAT       NOT NULL DEFAULT 0,
    difficulty  FLOAT       NOT NULL DEFAULT 0,
    reps        INT         NOT NULL DEFAULT 0,
    lapses      INT         NOT NULL DEFAULT 0,
    next_review TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_review TIMESTAMPTZ,
    version     INT         NOT NULL DEFAULT 1,
    UNIQUE (user_id, card_id)
);

-- composite index: fetching due cards for a user ordered by next_review
CREATE INDEX IF NOT EXISTS idx_user_cards_next_review
    ON user_cards (user_id, next_review)
    WHERE next_review IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_user_cards_user_id
    ON user_cards (user_id);

-- ────────────────────────────────────────────────────────────
--  review_logs  (append-only history; never updated)
-- ────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS review_logs (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID        NOT NULL,
    card_id      UUID        NOT NULL,
    user_card_id UUID        NOT NULL,
    rating       INT         NOT NULL,   -- 1..4
    duration_ms  INT         NOT NULL DEFAULT 0,
    state        INT         NOT NULL,
    stability    FLOAT       NOT NULL,
    difficulty   FLOAT       NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_review_logs_user_id
    ON review_logs (user_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_review_logs_card_id
    ON review_logs (card_id);

CREATE INDEX IF NOT EXISTS idx_review_logs_user_card_id
    ON review_logs (user_card_id);

-- ────────────────────────────────────────────────────────────
--  generations  (ML card-generation job tracker)
-- ────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS generations (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    deck_id         UUID        REFERENCES decks (id) ON DELETE SET NULL,
    requested_count INT         NOT NULL DEFAULT 0,
    generated_count INT         NOT NULL DEFAULT 0,
    is_stopped      BOOLEAN     NOT NULL DEFAULT false,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at    TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_generations_user_id
    ON generations (user_id);

-- ────────────────────────────────────────────────────────────
--  generation_cards  (many-to-many: generation ↔ flashcard)
-- ────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS generation_cards (
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    generation_id UUID        NOT NULL REFERENCES generations(id) ON DELETE CASCADE,
    card_id       UUID        NOT NULL REFERENCES flashcards (id) ON DELETE CASCADE,
    position      INT         NOT NULL DEFAULT 0,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_generation_cards_generation_id
    ON generation_cards (generation_id);

-- ────────────────────────────────────────────────────────────
--  images  (uploaded files stored in MinIO / RustFS)
-- ────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS images (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    object_name  TEXT        NOT NULL,   -- path in object storage
    content_type TEXT        NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_images_user_id
    ON images (user_id);

CREATE UNIQUE INDEX IF NOT EXISTS idx_images_object_name
    ON images (object_name);
