-- Sort-covering composite indexes for list queries that filter by a foreign key
-- and ORDER BY a timestamp / sort column. Without the sort column as the second
-- index column, PostgreSQL must filesort after the index filter. These mirror
-- the indexes added by migration 0017 for conversations / messages / vocabulary.

-- ListCardsByDeck: WHERE deck_id = ? ORDER BY sort_order ASC, id ASC
-- The existing idx_cards_deck (deck_id) and idx_cards_deck_front
-- (deck_id, front_text) cover the filter but not the sort, so opening a deck
-- with many cards forces a filesort on every page load.
CREATE INDEX IF NOT EXISTS idx_cards_deck_sort
    ON flashcard_cards (deck_id, sort_order, id);

-- GetAchievements: WHERE user_id = ? ORDER BY earned_at DESC
-- The unique constraint UNIQUE(user_id, badge_type) already creates an index
-- that satisfies the filter, but not the sort. A user with many achievements
-- (e.g. long-tenure learners) would otherwise sort a growing row set on every
-- DailyTasks page load.
CREATE INDEX IF NOT EXISTS idx_achievements_user_earned
    ON achievements (user_id, earned_at DESC);

-- ListSourcesByUser: WHERE user_id = ? ORDER BY created_at DESC
-- idx_knowledge_sources_user_id (user_id) covers the filter only. The sort
-- covering index lets PostgreSQL return the most-recently-added knowledge
-- sources without a separate sort step.
CREATE INDEX IF NOT EXISTS idx_knowledge_sources_user_created
    ON knowledge_sources (user_id, created_at DESC);
