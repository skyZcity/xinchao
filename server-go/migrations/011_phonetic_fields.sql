-- Add phonetic annotation columns to flashcard_cards
ALTER TABLE flashcard_cards
    ADD COLUMN IF NOT EXISTS ipa       VARCHAR(300) DEFAULT '',
    ADD COLUMN IF NOT EXISTS furigana  VARCHAR(500) DEFAULT '',
    ADD COLUMN IF NOT EXISTS pinyin    VARCHAR(300) DEFAULT '';
