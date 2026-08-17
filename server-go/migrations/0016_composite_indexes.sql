-- Composite index for the flashcard GetDueCards query, which filters by
-- (user_id, deck_id) and orders by next_review ASC. The existing
-- idx_reviews_deck (user_id, deck_id) and idx_reviews_next (user_id, next_review)
-- each cover only part of the predicate, forcing PostgreSQL to filter then sort.
-- This three-column index satisfies the WHERE and ORDER BY in a single scan.
CREATE INDEX IF NOT EXISTS idx_reviews_due
    ON flashcard_reviews (user_id, deck_id, next_review);

-- Composite index for the CreateVocabularyFull dedup lookup, which checks
-- (user_id, vietnamese, japanese, english). Migration 0014 added
-- idx_vocabulary_dedup (user_id, vietnamese, chinese_text) for the simpler
-- CreateVocabulary path, but the four-column lookup had no covering index.
CREATE INDEX IF NOT EXISTS idx_vocabulary_dedup_full
    ON vocabulary (user_id, vietnamese, japanese, english);
