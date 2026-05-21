CREATE TABLE IF NOT EXISTS learning_profiles (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL UNIQUE,
    summary TEXT DEFAULT '',
    strengths TEXT DEFAULT '',
    weaknesses TEXT DEFAULT '',
    updated_at TIMESTAMP DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_learning_profiles_user_id ON learning_profiles(user_id);
