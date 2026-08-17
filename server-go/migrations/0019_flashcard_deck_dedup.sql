-- Partial unique index on flashcard_decks for prebuilt decks so SeedDeck can
-- dedup in a single INSERT ... ON CONFLICT DO NOTHING round-trip instead of
-- SELECT-then-INSERT (two round-trips with a race window between check and write).
--
-- Only prebuilt decks are constrained — user-created decks may share titles
-- across languages or even within the same language, so the uniqueness is
-- scoped to is_prebuilt = TRUE.

-- Deduplicate existing prebuilt rows first, keeping the earliest per
-- (language, title). Without this the unique index creation would fail.
DELETE FROM flashcard_decks
WHERE is_prebuilt = TRUE
  AND id NOT IN (
    SELECT min_id
    FROM (
        SELECT MIN(id) AS min_id
        FROM flashcard_decks
        WHERE is_prebuilt = TRUE
        GROUP BY language, title
    ) t
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_decks_prebuilt_unique
    ON flashcard_decks (language, title)
    WHERE is_prebuilt = TRUE;
