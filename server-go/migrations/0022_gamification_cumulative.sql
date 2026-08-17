-- Phase 7.1: gamification cumulative counters for achievement badges.
-- These columns live on the subscriptions row alongside the existing
-- total_messages_all / total_convs_all / total_vocab_all, keeping every
-- all-time counter in one O(1) read.

ALTER TABLE subscriptions
  ADD COLUMN IF NOT EXISTS total_cards_reviewed  BIGINT NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS total_grammar_points  BIGINT NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS total_decks_completed BIGINT NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS alphabet_completed_vi BOOLEAN NOT NULL DEFAULT FALSE,
  ADD COLUMN IF NOT EXISTS alphabet_completed_ja BOOLEAN NOT NULL DEFAULT FALSE;

-- Track which grammar points a user has learned (distinct-count for the
-- grammar_10 / grammar_30 badges). A grammar point is counted once per user.
CREATE TABLE IF NOT EXISTS user_grammar_progress (
  user_id    BIGINT      NOT NULL,
  grammar_id TEXT        NOT NULL,
  learned_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (user_id, grammar_id)
);
CREATE INDEX IF NOT EXISTS idx_user_grammar_progress_user
  ON user_grammar_progress (user_id);

-- Track which flashcard decks a user has completed (all cards reviewed at
-- least once) for the deck_complete_3 badge.
CREATE TABLE IF NOT EXISTS user_deck_completions (
  user_id    BIGINT      NOT NULL,
  deck_id    BIGINT      NOT NULL,
  completed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (user_id, deck_id)
);
