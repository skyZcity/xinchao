-- Composite index for vocabulary dedup lookups.
-- CreateVocabulary (auto-save from chat correction) checks
-- (user_id, vietnamese, chinese_text) on every corrected message; without
-- this index PostgreSQL scans all of the user's vocabulary entries.

CREATE INDEX IF NOT EXISTS idx_vocabulary_dedup
    ON vocabulary (user_id, vietnamese, chinese_text);
