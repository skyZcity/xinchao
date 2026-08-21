-- Migration 0025: retention & social features (Phase 10).
--
-- user_streak_freezes — "连续学习冻结卡". A user spends points to acquire a
-- freeze; when their streak would otherwise break due to a missed day, an
-- unused freeze covering that date is consumed to preserve the streak.
--
-- weekly_challenges — "每周挑战". User-defined weekly goals (e.g. "review 50
-- cards this week") with a point reward claimed on completion. One active
-- challenge per (user_id, week_start).
--
-- friendships — "好友系统". Directed friend requests with status tracking
-- (pending → accepted). Mutual friendships are represented as two rows.

CREATE TABLE IF NOT EXISTS user_streak_freezes (
    id           BIGSERIAL   PRIMARY KEY,
    user_id      BIGINT      NOT NULL,
    freeze_date  DATE        NOT NULL,   -- the calendar date this freeze protects
    used         BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, freeze_date) WHERE (NOT used)
);

CREATE INDEX idx_streak_freezes_user ON user_streak_freezes (user_id, freeze_date DESC);

CREATE TABLE IF NOT EXISTS weekly_challenges (
    id            BIGSERIAL   PRIMARY KEY,
    user_id       BIGINT      NOT NULL,
    challenge_type VARCHAR(50) NOT NULL,  -- e.g. review_cards, send_messages, learn_grammar
    target        INTEGER     NOT NULL,
    reward        INTEGER     NOT NULL DEFAULT 0,
    week_start    DATE        NOT NULL,
    week_end      DATE        NOT NULL,
    progress      INTEGER     NOT NULL DEFAULT 0,
    completed     BOOLEAN     NOT NULL DEFAULT FALSE,
    claimed       BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, week_start, challenge_type)
);

CREATE INDEX idx_weekly_challenges_user ON weekly_challenges (user_id, week_start DESC);

CREATE TABLE IF NOT EXISTS friendships (
    id           BIGSERIAL   PRIMARY KEY,
    requester_id BIGINT      NOT NULL,
    addressee_id BIGINT      NOT NULL,
    status       VARCHAR(20) NOT NULL DEFAULT 'pending',  -- pending | accepted
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (requester_id, addressee_id)
);

CREATE INDEX idx_friendships_requester ON friendships (requester_id);
CREATE INDEX idx_friendships_addressee ON friendships (addressee_id);
-- Index for looking up mutual (accepted) friendships of a user.
CREATE INDEX idx_friendships_mutual_user ON friendships (addressee_id) WHERE status = 'accepted';
