# CLAUDE.md

## Project

Vietnamese AI Learning Platform (越南语 AI 陪练) — "XinChao"

## Tech Stack

- **Frontend:** Vue 3 + Vite + TypeScript + Element Plus + Pinia + Vue Router
- **Backend:** Go + Gin + GORM + Redis + JWT + Socket.IO
- **AI Service:** Python + FastAPI + LangChain + LangGraph + OpenAI Compatible SDK
- **Database:** PostgreSQL 16 + pgvector (vector search)
- **Deploy:** Docker Compose + Nginx reverse proxy

## Project Structure

```
xinchao/
├── web/                    # Vue 3 SPA frontend
│   ├── src/
│   │   ├── api/           # API modules (auth, chat, vocabulary, stats, membership, settings, knowledge, pronunciation, gamification, course)
│   │   ├── components/    # Shared components (AppHeader, MessageCard, PronunciationCard, FollowAlongCard)
│   │   ├── hooks/         # Composables (useChat, useAuth)
│   │   ├── views/         # Pages (Home, Login, Scenes, Chat, Vocabulary, Stats, Membership, Profile, Settings, Knowledge, DailyTasks, Course)
│   │   ├── stores/        # Pinia stores
│   │   └── router/        # Vue Router config
│   └── vite.config.ts     # Dev proxy config
├── server-go/              # Go API backend
│   ├── cmd/server/         # Entry point
│   ├── internal/
│   │   ├── auth/           # Auth (JWT, email verify, Google login)
│   │   ├── chat/           # Chat (conversation, message, AI client, Socket.IO stream)
│   │   ├── config/         # Config loader (YAML + env overrides)
│   │   ├── course/         # Course generation proxy
│   │   ├── flashcard/      # Flashcard SRS (SM-2, prebuilt decks, seed data)
│   │   ├── gamification/   # Daily tasks, achievements, points/levels
│   │   ├── grammar/        # Grammar catalog (vi/ja/en, static data + AI exercises)
│   │   ├── knowledge/      # Knowledge base (CRUD, vector search)
│   │   ├── membership/     # Membership/Stripe (Redis-cached status)
│   │   ├── memory/         # Learning profiles (long-term memory)
│   │   ├── middleware/      # Auth, CORS, rate limiter
│   │   ├── phonetics/      # Phonetics catalog (alphabet, tones, kana)
│   │   ├── pronunciation/  # Pronunciation scoring proxy
│   │   ├── settings/       # User LLM settings
│   │   ├── stats/          # Learning statistics (O(1) cumulative reads)
│   │   ├── user/           # User CRUD
│   │   └── ws/             # Socket.IO WebSocket handler
│   ├── migrations/         # SQL init scripts (001-0022)
│   └── configs/            # config.yaml
├── ai-service/             # Python AI service
│   ├── app/
│   │   ├── api/            # Routes (chat, knowledge, memory, pronunciation, course, grammar_exercise)
│   │   ├── core/           # Config + LLM factory
│   │   ├── prompts/        # System prompts
│   │   ├── schemas/        # Pydantic models
│   │   └── services/       # Business logic (openai, knowledge, pronunciation, course, memory, workflow)
│   ├── main.py             # FastAPI app
│   └── requirements.txt
├── nginx/                  # Reverse proxy config
└── docker-compose.yml      # Full stack orchestration
```

## Development

```bash
# Docker (recommended)
cp .env.example .env  # Edit secrets
docker compose up -d

# Local dev
docker compose up -d postgres redis
cd server-go && go run ./cmd/server/  # Go backend on :8080
cd web && pnpm dev                      # Vue frontend on :3000
cd ai-service && uvicorn main:app --port 8000  # Python AI on :8000
```

## Key Commands

### Frontend (web/)
```bash
pnpm install          # Install deps
pnpm dev              # Dev server (port 3000)
pnpm build            # Type-check + build (vue-tsc -b && vite build)
pnpm test             # Run frontend tests (vitest run, 53 tests)
pnpm test:watch       # Watch mode
```

### Go Backend (server-go/)
```bash
go run ./cmd/server/  # Starts on port 8080
go build ./cmd/server/
```

### Python AI Service (ai-service/)
```bash
uvicorn main:app --port 8000
```

## Current Status

Phase 1-11 completed. Full MVP + beginner learning expansion + performance pass + frontend testing + PWA + CI/CD + listening comprehension + mock exams + retention & social:

- **Auth**: Email verification code, Google OAuth, JWT
- **AI Chat**: 6 scenes, Socket.IO streaming, structured JSON, LangGraph workflow; parallel context lookups (profile/LLM/RAG/history)
- **RAG Knowledge Base**: pgvector, embedding generation + caching, knowledge management UI, integrated into chat flow; streaming PDF/URL uploads
- **Flashcard SRS**: SM-2 scheduling (single-round-trip UPSERT), prebuilt decks (vi/ja/en ~1800 cards), due-card banner, deck stats
- **Grammar Learning**: vi/ja/en catalog (110 points), AI-generated practice exercises (fill-blank/sentence-build/error-correction) with 1h cache, verb conjugation reference
- **Phonetics / Beginner**: Vietnamese alphabet + 6 tones, Japanese kana (hiragana/katakana), English IPA; kana memory-match game
- **Japanese Learning Center**: learning path, JLPT levels, vocab deck progress, verb conjugation, games
- **Learn Portal**: `/learn` hub aggregating alphabet/grammar/flashcard/Japanese modules; **unified learning path** (`GET /api/learn/path`) with cross-module progress, next-step recommendation, today's todo, and AI weak-point detection
- **Learning Features**: Vocabulary, stats (O(1) cumulative reads), learning profiles, auto-correction
- **Membership**: Free/Pro plans, Stripe checkout, message limits; Redis-cached status (5 min TTL, write-invalidated)
- **Pronunciation**: Whisper transcription, pronunciation scoring, recording UI, voice follow-along; streaming audio proxy
- **Listening Comprehension**: deterministic exercise generator (`internal/listening/generator.go`, zero LLM calls) from grammar/flashcard catalog; multiple-choice + dictation types; `/learn/listening` page with TTS playback, scoring, and progress; `GET /api/listening/:lang/exercise`
- **Mock Exams (JLPT/VSTEP)**: deterministic question generator (`internal/mockexam/generator.go`, zero LLM calls) from grammar/flashcard catalog; 4 sections (vocab/grammar/reading/listening); timed exam page with question palette, mark-for-review, countdown timer; auto-scoring with per-section breakdown, weak-point analysis (< 60%), and 错题本 (wrong-answer notebook persisted to DB); gamification `take_mock_exam` action wired.
- **Gamification**: Daily tasks (single-round-trip upsert + atomic increment-and-complete), achievements (batch award, async re-evaluation after every action), points/levels; **all** user actions wired (chat messages, vocabulary, conversations, flashcards, grammar, alphabet)
- **Retention & Social**: streak-freeze cards (50 pts, consumed to bridge gap days via `social.Service.GetEffectiveStreak` — satisfies `gamification.StreakReader` so badges reflect freeze usage); weekly challenges (custom targets synced from `daily_stats`, claimable reward); directed friendship (pending→accepted, two rows = mutual); friends leaderboard ranked by points/level/streak; `internal/social/` package; `GET/POST /api/social/*`; `migration 0025`
- **AI Course Generation**: Auto-create lessons by topic (cached)
- **User LLM Settings**: Custom API Key/Base URL/Model per user
- **Docker Deployment**: 5 services + nginx reverse proxy
- **Perf**: connection pool tuning, dedicated proxy http clients, rate-limiter lock sharding, membership Redis cache, batch SRS/stats ops, streaming multipart uploads, LLM retry+timeout
- **Frontend Testing**: vitest + jsdom + @vue/test-utils; 53 tests across furigana/audio/i18n modules; browser API mocks (speechSynthesis/Audio/URL) in `test/setup.ts`
- **PWA Offline**: vite-plugin-pwa (workbox generateSW, 83 precached assets); IndexedDB data cache (`src/utils/offline.ts`) for flashcards/grammar with 5-min TTL; offline fallback page
- **CI/CD**: GitHub Actions (`.github/workflows/ci.yml` + `release.yml`); lint → test → build for Go/Python/Vue; multi-arch Docker push on semver tag; pnpm store + Buildx registry cache

## Architecture Notes

- **Socket.IO streaming**: Go backend proxies AI responses via Socket.IO to frontend. Path: `/ws/chat`
- **Config layering**: YAML config → env var overrides. `AI_SERVICE_URL` takes precedence
- **LangGraph workflow**: `build_context → invoke_llm → handle_response`
- **RAG integration**: Knowledge chunks injected into system prompt during chat
- **Pronunciation scoring**: Whisper transcription + text similarity comparison
- **Flashcard SRS**: SM-2 algorithm inlined in a single SQL UPSERT (repository.SubmitReview); prebuilt decks seeded at startup from `internal/flashcard/seed_*.go`; due cards queried via composite index `(user_id, deck_id, next_review)`
- **Grammar catalog**: Static data in `internal/grammar/*_data.go` (vi/ja/en, 110 points), indexed by `(lang, ID)` at init; AI exercise generation proxied to Python service with 1h in-memory cache keyed by grammar point + examples
- **Phonetics catalog**: Static alphabet/tones/kana data in `internal/phonetics/*_data.go`, kana indexed by Group at init

## API Routes

| Group | Routes |
|-------|--------|
| Auth | POST /api/auth/login, /google, /verify |
| User | GET/PUT /api/user/profile |
| Chat | POST /api/chat/session, /send; GET /api/chat/conversation/:id, /conversations |
| Vocabulary | GET/POST /api/vocabulary |
| Stats | GET /api/stats/summary, /daily |
| Membership | GET /api/membership; POST /api/membership/checkout, /webhook |
| Memory | GET /api/memory/profile |
| Settings | GET/PUT /api/settings/llm |
| Knowledge | CRUD /api/knowledge/sources; POST /api/knowledge/import, /search |
| Pronunciation | POST /api/pronunciation/score, /evaluate |
| Gamification | GET /api/gamification/tasks, /achievements, /points |
| Course | POST /api/course/generate |
| **Grammar** | GET /api/grammar/:lang/points, /:id; POST /api/grammar/:lang/exercises |
| **Phonetics** | GET /api/phonetics/:lang/alphabet, /tones; GET /api/phonetics/ja/kana/:script |
| **Flashcard** | GET /api/flashcard/decks, /review; GET /api/flashcard/decks/:id/cards, /stats; POST /api/flashcard/review, /seed, /decks/:id/add-from-vocabulary; DELETE /api/flashcard/reset |
| **Learn Path** | GET /api/learn/path (cross-module progress + weak-point recommendations) |
| **Listening** | GET /api/listening/:lang/exercise (multiple_choice / dictation, deterministic generation) |
| **Mock Exam** | GET /api/mockexam/catalog, /history, /wrong; POST /api/mockexam/start, /:session_id/section/:section, /:session_id/submit |
| **Social** | POST /api/social/freeze, /weekly-challenge, /friends/request, /friends/accept, /friends/decline; GET /api/social/freezes, /weekly-challenges, /friends/requests, /friends, /leaderboard |
| WebSocket | GET/POST /ws/chat (Socket.IO) |

## Database Migrations

| File | Tables |
|------|--------|
| 001_init.sql | users, conversations, messages, vocabulary, subscriptions |
| 002_learning_stats.sql | learning_stats, daily_stats |
| 003_learning_profiles.sql | learning_profiles |
| 004_user_llm_settings.sql | user_llm_settings |
| 005_knowledge_base.sql | knowledge_sources, knowledge_chunks (pgvector) |
| 006_gamification.sql | daily_tasks, achievements, user_points |
| 007_trilingual.sql | vocabulary (chinese_text, japanese readings), scenes |
| 008_wechat_login.sql | users (wechat fields) |
| 009_beginner_learning.sql | flashcard_decks, flashcard_cards, flashcard_reviews |
| 010_example_translation.sql | vocabulary example_sentence, example_translation |
| 011_phonetic_fields.sql | vocabulary phonetic fields (pronunciation, IPA, furigana, pinyin) |
| 012_vocabulary_phonetics.sql | vocabulary phonetics column polish |
| 013_cumulative_stats.sql | subscriptions cumulative counters (total_messages_all etc.) |
| 014_vocabulary_dedup_index.sql | idx_vocabulary_dedup (user_id, chinese_text) |
| 015_subscription_user_unique.sql | UNIQUE(subscription.user_id) |
| 016_composite_indexes.sql | idx_reviews_due (flashcard GetDueCards), idx_vocabulary_dedup_full |
| 017_sort_covering_indexes.sql | idx_conversations_user_updated, idx_messages_conv_created, idx_vocabulary_user_created |
| 018_flashcard_dedup.sql | UNIQUE(flashcard_cards.deck_id, front_text) + existing-row dedup |
| 019_flashcard_deck_dedup.sql | UNIQUE(flashcard_decks.language, title) WHERE is_prebuilt + dedup |
| 020_vocabulary_unique_dedup.sql | UNIQUE vocabulary dedup indexes (partial WHERE non-empty) |
| 021_list_sort_indexes.sql | idx_cards_deck_sort, idx_achievements_user_earned |
| 022_gamification_cumulative.sql | subscriptions cumulative columns (cards/grammar/decks/alphabet), user_grammar_progress, user_deck_completions |
| 023_grammar_srs.sql | user_grammar_reviews (grammar SM-2 scheduling) |
| 024_mock_exam.sql | mock_exam_sessions (JSONB section_scores), mock_exam_wrong_answers |
| 025_retention_social.sql | user_streak_freezes (partial UNIQUE unused), weekly_challenges, friendships |

## Gotchas

- `config.yaml` has hardcoded IP for local dev — override via env vars
- Go backend reads `configs/config.yaml` from working directory
- Python service uses `.env` via `python-dotenv`
- PostgreSQL init scripts run from `server-go/migrations/` on first container start
- Browser SpeechSynthesis for TTS (quality varies by browser)
- pgvector image: `pgvector/pgvector:pg16`
- Flashcard prebuilt decks auto-seed on server startup (log: "Seeded N pre-built flashcard decks"); manual re-seed via `POST /api/flashcard/seed`
- Grammar `RelatedIDs` are static cross-references within each language's catalog — a dangling ref causes a 404 on the related-points nav (audited, all 110 resolve)
- Migration 0020 creates partial UNIQUE indexes on vocabulary; if duplicate rows exist for a key the migration fails — clean dupes first on an existing DB
- Migration 0022 adds cumulative counter columns to `subscriptions` plus `user_grammar_progress` / `user_deck_completions` tracking tables; run on existing databases before the new build ships
- Migration 0025 adds `user_streak_freezes` / `weekly_challenges` / `friendships`; run on existing databases before the new build ships
- Achievement badges are re-evaluated asynchronously after every `RecordAction` call (background goroutine); a badge may appear a moment after the triggering action, and `ON CONFLICT DO NOTHING` makes concurrent duplicate awards safe
