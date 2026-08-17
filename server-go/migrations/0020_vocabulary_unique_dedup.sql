-- Unique indexes for vocabulary dedup so the repository can collapse the
-- SELECT-then-INSERT (two round-trips with a race window that creates dupes)
-- into a single INSERT ... ON CONFLICT DO NOTHING + re-read.
--
-- The simple auto-save path (CreateVocabulary) dedups on
-- (user_id, vietnamese, chinese_text); the full path (CreateVocabularyFull)
-- dedups on (user_id, vietnamese, japanese, english). Existing non-unique
-- indexes idx_vocabulary_dedup / idx_vocabulary_dedup_full remain for the
-- pre-check reads that still happen during the transition; the unique indexes
-- below are what ON CONFLICT targets.
--
-- Partial WHERE clauses exclude rows with empty dedup keys so two different
-- words that both lack, e.g., a japanese field don't collide on the unique
-- index. If duplicate rows already exist for a given key, this migration will
-- fail at CREATE UNIQUE INDEX — clean them up first.
CREATE UNIQUE INDEX IF NOT EXISTS idx_vocabulary_dedup_unique
    ON vocabulary (user_id, vietnamese, chinese_text)
    WHERE chinese_text IS DISTINCT FROM '';

CREATE UNIQUE INDEX IF NOT EXISTS idx_vocabulary_dedup_full_unique
    ON vocabulary (user_id, vietnamese, japanese, english)
    WHERE japanese IS DISTINCT FROM '' AND english IS DISTINCT FROM '';
