-- Add example_translation column to flashcard_cards
ALTER TABLE flashcard_cards
    ADD COLUMN IF NOT EXISTS example_translation VARCHAR(500) DEFAULT '';
