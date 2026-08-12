-- Cumulative all-time counters on the subscription row for O(1) total-stats
-- lookups. Previously GetTotalStats did a SUM(...) over the entire
-- learning_stats history on every chat message (memory trigger) and stats
-- page load. These columns are incremented alongside the daily counters.

ALTER TABLE subscriptions
    ADD COLUMN IF NOT EXISTS total_messages_all BIGINT DEFAULT 0,
    ADD COLUMN IF NOT EXISTS total_convs_all    BIGINT DEFAULT 0,
    ADD COLUMN IF NOT EXISTS total_vocab_all    BIGINT DEFAULT 0;
