-- 012_vocabulary_phonetics.sql
-- Add furigana and pinyin annotation columns to vocabulary

ALTER TABLE vocabulary
    ADD COLUMN IF NOT EXISTS furigana TEXT DEFAULT '',
    ADD COLUMN IF NOT EXISTS pinyin   TEXT DEFAULT '';
