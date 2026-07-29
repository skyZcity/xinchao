-- 009_beginner_learning.sql
-- Phase 8: 入门学习系统 — 单词卡 SRS 间隔重复

-- 单词卡卡组（预置卡组 user_id 为 NULL，用户自建卡组关联 user_id）
CREATE TABLE IF NOT EXISTS flashcard_decks (
    id          BIGSERIAL PRIMARY KEY,
    user_id     BIGINT REFERENCES users(id) ON DELETE CASCADE,
    title       VARCHAR(200) NOT NULL,
    language    VARCHAR(2) NOT NULL CHECK (language IN ('vi','ja','en')),
    description TEXT DEFAULT '',
    is_prebuilt BOOLEAN DEFAULT FALSE,
    sort_order  INT DEFAULT 0,
    created_at  TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_decks_lang ON flashcard_decks(language);
CREATE INDEX IF NOT EXISTS idx_decks_user ON flashcard_decks(user_id);

-- 单词卡条目
CREATE TABLE IF NOT EXISTS flashcard_cards (
    id               BIGSERIAL PRIMARY KEY,
    deck_id          BIGINT NOT NULL REFERENCES flashcard_decks(id) ON DELETE CASCADE,
    front_text       VARCHAR(500) NOT NULL,
    back_text        VARCHAR(500) NOT NULL,
    pronunciation    VARCHAR(300) DEFAULT '',
    example_sentence VARCHAR(500) DEFAULT '',
    sort_order       INT DEFAULT 0,
    created_at       TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_cards_deck ON flashcard_cards(deck_id);

-- SRS 复习状态（每个用户对每张卡片的记忆状态）
CREATE TABLE IF NOT EXISTS flashcard_reviews (
    id           BIGSERIAL PRIMARY KEY,
    user_id      BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    card_id      BIGINT NOT NULL REFERENCES flashcard_cards(id) ON DELETE CASCADE,
    deck_id      BIGINT NOT NULL REFERENCES flashcard_decks(id) ON DELETE CASCADE,
    ease_factor  REAL NOT NULL DEFAULT 2.5,
    interval     INT NOT NULL DEFAULT 0,
    repetitions  INT NOT NULL DEFAULT 0,
    next_review  DATE NOT NULL DEFAULT CURRENT_DATE,
    last_review  TIMESTAMPTZ,
    created_at   TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(user_id, card_id)
);
CREATE INDEX IF NOT EXISTS idx_reviews_next ON flashcard_reviews(user_id, next_review);
CREATE INDEX IF NOT EXISTS idx_reviews_deck ON flashcard_reviews(user_id, deck_id);
