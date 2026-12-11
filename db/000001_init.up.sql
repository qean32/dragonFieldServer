-- categories
CREATE TABLE IF NOT EXISTS categories (
    id   SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_categories_name ON categories (name);

-- sub_categories
CREATE TABLE IF NOT EXISTS sub_categories (
    id          SERIAL PRIMARY KEY,
    name        VARCHAR(255) NOT NULL,
    category_id INTEGER      NOT NULL REFERENCES categories (id) ON DELETE CASCADE ON UPDATE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_sub_categories_category_id ON sub_categories (category_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_sub_categories_category_name ON sub_categories (category_id, name);

-- users
CREATE TABLE IF NOT EXISTS users (
    id            SERIAL PRIMARY KEY,
    name          VARCHAR(255) NOT NULL,
    email         VARCHAR(255) NOT NULL,
    bio           TEXT         NOT NULL DEFAULT '',
    role          VARCHAR(32)  NOT NULL DEFAULT 'user',
    reset_token   VARCHAR(64),
    password_hash VARCHAR(255) NOT NULL,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email       ON users (email);
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_reset_token ON users (reset_token) WHERE reset_token IS NOT NULL;
CREATE INDEX        IF NOT EXISTS idx_users_role        ON users (role);

-- tags
CREATE TABLE IF NOT EXISTS tags (
    id   SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_tags_name ON tags (name);

-- stats
CREATE TABLE IF NOT EXISTS stats (
    id          SERIAL PRIMARY KEY,
    name        VARCHAR(255) NOT NULL,
    description TEXT         NOT NULL DEFAULT '',
    formula     TEXT         NOT NULL DEFAULT ''
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_stats_name ON stats (name);

-- stat_kits
CREATE TABLE IF NOT EXISTS stat_kits (
    id   SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_stat_kits_name ON stat_kits (name);

-- statkit_stats (many2many)
CREATE TABLE IF NOT EXISTS statkit_stats (
    stat_kit_id INTEGER NOT NULL REFERENCES stat_kits (id) ON DELETE CASCADE,
    stat_id     INTEGER NOT NULL REFERENCES stats      (id) ON DELETE CASCADE,
    PRIMARY KEY (stat_kit_id, stat_id)
);
CREATE INDEX IF NOT EXISTS idx_statkit_stats_stat_id ON statkit_stats (stat_id);

-- cards
CREATE TABLE IF NOT EXISTS cards (
    id              SERIAL PRIMARY KEY,
    category_id     INTEGER      NOT NULL REFERENCES categories (id)     ON DELETE RESTRICT ON UPDATE CASCADE,
    sub_category_id INTEGER      NOT NULL REFERENCES sub_categories (id) ON DELETE RESTRICT ON UPDATE CASCADE,
    author_id       INTEGER      NOT NULL REFERENCES users (id)          ON DELETE RESTRICT ON UPDATE CASCADE,
    stat_kit_id     INTEGER               REFERENCES stat_kits (id)      ON DELETE SET NULL ON UPDATE CASCADE,
    attributes      JSONB        NOT NULL DEFAULT '{}'::jsonb,
    name            VARCHAR(255) NOT NULL,
    subtitle        VARCHAR(255) NOT NULL DEFAULT '',
    description     TEXT         NOT NULL DEFAULT '',
    label           VARCHAR(255) NOT NULL DEFAULT '',
    gallery         JSONB        NOT NULL DEFAULT '[]'::jsonb,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_cards_category_id     ON cards (category_id);
CREATE INDEX IF NOT EXISTS idx_cards_sub_category_id ON cards (sub_category_id);
CREATE INDEX IF NOT EXISTS idx_cards_author_id       ON cards (author_id);
CREATE INDEX IF NOT EXISTS idx_cards_stat_kit_id     ON cards (stat_kit_id);
CREATE INDEX IF NOT EXISTS idx_cards_created_at      ON cards (created_at DESC);

-- card_tags (many2many)
CREATE TABLE IF NOT EXISTS card_tags (
    card_id INTEGER NOT NULL REFERENCES cards (id) ON DELETE CASCADE,
    tag_id  INTEGER NOT NULL REFERENCES tags  (id) ON DELETE CASCADE,
    PRIMARY KEY (card_id, tag_id)
);
CREATE INDEX IF NOT EXISTS idx_card_tags_tag_id ON card_tags (tag_id);

-- card_related (many2many self-reference)
CREATE TABLE IF NOT EXISTS card_related (
    card_id    INTEGER NOT NULL REFERENCES cards (id) ON DELETE CASCADE,
    related_id INTEGER NOT NULL REFERENCES cards (id) ON DELETE CASCADE,
    PRIMARY KEY (card_id, related_id),
    CONSTRAINT chk_card_related_not_self CHECK (card_id <> related_id)
);
CREATE INDEX IF NOT EXISTS idx_card_related_related_id ON card_related (related_id);

-- comments
CREATE TABLE IF NOT EXISTS comments (
    id         SERIAL PRIMARY KEY,
    author_id  INTEGER     NOT NULL REFERENCES users (id) ON DELETE RESTRICT ON UPDATE CASCADE,
    card_id    INTEGER     NOT NULL REFERENCES cards (id) ON DELETE CASCADE  ON UPDATE CASCADE,
    message    TEXT        NOT NULL,
    files      JSONB       NOT NULL DEFAULT '[]'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_comments_author_id  ON comments (author_id);
CREATE INDEX IF NOT EXISTS idx_comments_card_id    ON comments (card_id);
CREATE INDEX IF NOT EXISTS idx_comments_created_at ON comments (created_at DESC);

-- refresh_tokens
CREATE TABLE IF NOT EXISTS refresh_tokens (
    id          SERIAL PRIMARY KEY,
    user_id     INTEGER      NOT NULL REFERENCES users (id) ON DELETE CASCADE ON UPDATE CASCADE,
    token_hash  VARCHAR(64)  NOT NULL,
    family      VARCHAR(36)  NOT NULL,
    expires_at  TIMESTAMPTZ  NOT NULL,
    revoked_at  TIMESTAMPTZ,
    replaced_by VARCHAR(64)  NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_refresh_tokens_token_hash  ON refresh_tokens (token_hash);
CREATE INDEX        IF NOT EXISTS idx_refresh_tokens_user_id     ON refresh_tokens (user_id);
CREATE INDEX        IF NOT EXISTS idx_refresh_tokens_expires_at  ON refresh_tokens (expires_at);
CREATE INDEX        IF NOT EXISTS idx_refresh_tokens_family_revoked ON refresh_tokens (family, revoked_at);
