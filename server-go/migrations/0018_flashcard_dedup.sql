-- Unique constraint on flashcard_cards so SeedCard can dedup in a single
-- INSERT ... ON CONFLICT DO NOTHING round-trip instead of SELECT-then-INSERT
-- (two round-trips with a race window between the check and the write).
--
-- A card is considered a duplicate within a deck if it has the same front_text.
-- Back-text differences are treated as a variant of the same card rather than
-- a distinct entry, since the SRS review state is keyed by card identity.

-- Deduplicate existing rows first, keeping the earliest-created card per
-- (deck_id, front_text). Without this, the unique index creation would fail.
DELETE FROM flashcard_cards
WHERE id NOT IN (
    SELECT min_id
    FROM (
        SELECT MIN(id) AS min_id
        FROM flashcard_cards
        GROUP BY deck_id, front_text
    ) t
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_cards_deck_front
    ON flashcard_cards (deck_id, front_text);
