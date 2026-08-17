-- 0023_grammar_srs.sql
-- Phase 7.2: 语法 SRS 间隔重复复习
--
-- Mirrors flashcard_reviews but keyed by grammar_id (string) instead of
-- card_id (BIGINT). Each row tracks a user's SM-2 state for one grammar point.

CREATE TABLE IF NOT EXISTS grammar_reviews (
    id           BIGSERIAL PRIMARY KEY,
    user_id      BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    grammar_id   VARCHAR(100) NOT NULL,
    ease_factor  REAL NOT NULL DEFAULT 2.5,
    interval     INT NOT NULL DEFAULT 0,
    repetitions  INT NOT NULL DEFAULT 0,
    next_review  DATE NOT NULL DEFAULT CURRENT_DATE,
    last_review  TIMESTAMPTZ,
    created_at   TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(user_id, grammar_id)
);

-- Composite index for the due-query hot path: find all of a user's grammar
-- points that are due for review on or before a given date.
CREATE INDEX IF NOT EXISTS idx_grammar_reviews_due ON grammar_reviews(user_id, next_review);
