-- Migration 0024: mock exam sessions + wrong-answer notebook (错题本).
--
-- mock_exam_sessions stores one row per exam attempt. section_scores is a JSONB
-- object keyed by section name ("vocab" | "grammar" | "reading" | "listening")
-- holding "{correct}:{total}" so the results page can render a per-section
-- breakdown without re-scoring.
--
-- mock_exam_wrong_answers is the 错题本: every question a user got wrong is
-- recorded with its source (a grammar point ID or flashcard ID) so the results
-- page can surface "generate targeted flashcards" and so future review flows
-- can pull from it. ON CONFLICT (session_id, question_id) keeps a single submit
-- idempotent.

CREATE TABLE IF NOT EXISTS mock_exam_sessions (
    id              BIGSERIAL   PRIMARY KEY,
    user_id         BIGINT      NOT NULL,
    exam_type       VARCHAR(20) NOT NULL,   -- "jlpt" | "vstep"
    level           VARCHAR(10) NOT NULL,   -- "N5" | "N4" | "A2" | "B1"
    language        VARCHAR(2)  NOT NULL,   -- "ja" | "vi"
    total_questions INTEGER     NOT NULL DEFAULT 0,
    correct_count   INTEGER     NOT NULL DEFAULT 0,
    started_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    submitted_at    TIMESTAMPTZ,
    section_scores  JSONB       NOT NULL DEFAULT '{}',
    status          VARCHAR(20) NOT NULL DEFAULT 'in_progress'
);

CREATE INDEX idx_mock_exam_sessions_user ON mock_exam_sessions (user_id, submitted_at DESC);

CREATE TABLE IF NOT EXISTS mock_exam_wrong_answers (
    id            BIGSERIAL   PRIMARY KEY,
    user_id       BIGINT      NOT NULL,
    session_id    BIGINT      NOT NULL REFERENCES mock_exam_sessions(id) ON DELETE CASCADE,
    question_id   VARCHAR(100) NOT NULL,
    question_type VARCHAR(20) NOT NULL,   -- "vocab" | "grammar" | "reading" | "listening"
    source_id     VARCHAR(100),           -- grammar point ID or flashcard deck:card_id
    correct_answer TEXT        NOT NULL,
    user_answer   TEXT        NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_mock_exam_wrong_user  ON mock_exam_wrong_answers (user_id, created_at DESC);
CREATE INDEX idx_mock_exam_wrong_src   ON mock_exam_wrong_answers (user_id, source_id) WHERE source_id IS NOT NULL;
