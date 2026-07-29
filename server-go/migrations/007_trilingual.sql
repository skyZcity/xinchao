-- 007_trilingual.sql
-- Phase 7: 三语对照支持 + 场景扩充

-- vocabulary 表新增日语和英语字段
ALTER TABLE vocabulary ADD COLUMN IF NOT EXISTS japanese TEXT DEFAULT '';
ALTER TABLE vocabulary ADD COLUMN IF NOT EXISTS english TEXT DEFAULT '';
ALTER TABLE vocabulary ADD COLUMN IF NOT EXISTS pronunciation_ja TEXT DEFAULT '';
ALTER TABLE vocabulary ADD COLUMN IF NOT EXISTS pronunciation_en TEXT DEFAULT '';

-- conversations 表新增主语言字段（vi/ja/en）
ALTER TABLE conversations ADD COLUMN IF NOT EXISTS target_language VARCHAR(10) DEFAULT 'vi';
