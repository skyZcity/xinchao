-- Learning stats table for daily aggregation

CREATE TABLE learning_stats (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id),
    stat_date DATE NOT NULL,
    conversation_count INT DEFAULT 0,
    message_count INT DEFAULT 0,
    vocabulary_count INT DEFAULT 0,
    streak_days INT DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, stat_date)
);

CREATE INDEX idx_learning_stats_user_date ON learning_stats(user_id, stat_date DESC);

-- Add message tracking to subscriptions for rate limiting
ALTER TABLE subscriptions ADD COLUMN IF NOT EXISTS messages_today INT DEFAULT 0;
ALTER TABLE subscriptions ADD COLUMN IF NOT EXISTS last_message_date DATE;