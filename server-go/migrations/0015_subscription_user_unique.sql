-- Make subscriptions unique per user so the hot-path GetOrCreate can use an
-- atomic UPSERT instead of a racy SELECT-then-INSERT. First remove any rows
-- duplicated by the old racy path, keeping the earliest row per user.

DELETE FROM subscriptions
WHERE id NOT IN (
    SELECT min_id
    FROM (
        SELECT MIN(id) AS min_id
        FROM subscriptions
        GROUP BY user_id
    ) t
);

-- Replace the non-unique index from 001_init.sql with a unique one.
DROP INDEX IF EXISTS idx_subscriptions_user_id;
CREATE UNIQUE INDEX idx_subscriptions_user_id ON subscriptions (user_id);
