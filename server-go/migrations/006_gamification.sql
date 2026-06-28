CREATE TABLE IF NOT EXISTS daily_tasks (
    id          BIGSERIAL PRIMARY KEY,
    user_id     BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    task_date   DATE NOT NULL DEFAULT CURRENT_DATE,
    task_type   VARCHAR(50) NOT NULL,
    target      INT NOT NULL DEFAULT 1,
    progress    INT NOT NULL DEFAULT 0,
    completed   BOOLEAN NOT NULL DEFAULT FALSE,
    reward      INT NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(user_id, task_date, task_type)
);

CREATE INDEX IF NOT EXISTS idx_daily_tasks_user_date ON daily_tasks(user_id, task_date);

CREATE TABLE IF NOT EXISTS achievements (
    id          BIGSERIAL PRIMARY KEY,
    user_id     BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    badge_type  VARCHAR(50) NOT NULL,
    badge_name  VARCHAR(100) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    earned_at   TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(user_id, badge_type)
);

CREATE INDEX IF NOT EXISTS idx_achievements_user_id ON achievements(user_id);

CREATE TABLE IF NOT EXISTS user_points (
    user_id     BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    total_points INT NOT NULL DEFAULT 0,
    level        INT NOT NULL DEFAULT 1,
    updated_at   TIMESTAMPTZ DEFAULT NOW()
);
