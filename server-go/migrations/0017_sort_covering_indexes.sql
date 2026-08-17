-- Sort-covering composite indexes for the three list queries that filter by a
-- foreign/user key and then ORDER BY a timestamp. Without the timestamp as the
-- second index column, PostgreSQL must filesort after the index filter.
--
-- ListConversationsByUser: WHERE user_id = ? ORDER BY updated_at DESC LIMIT ?
CREATE INDEX IF NOT EXISTS idx_conversations_user_updated
    ON conversations (user_id, updated_at);

-- GetMessagesByConversation: WHERE conversation_id = ? ORDER BY created_at DESC LIMIT ?
CREATE INDEX IF NOT EXISTS idx_messages_conv_created
    ON messages (conversation_id, created_at);

-- ListVocabularyByUser: WHERE user_id = ? ORDER BY created_at DESC LIMIT ?
-- idx_vocabulary_user_id covers the filter but not the sort; the dedup index
-- (user_id, vietnamese, japanese, english) does not help chronological listing.
CREATE INDEX IF NOT EXISTS idx_vocabulary_user_created
    ON vocabulary (user_id, created_at);
